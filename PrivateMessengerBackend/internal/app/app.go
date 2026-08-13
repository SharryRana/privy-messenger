package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/privatemessenger/backend/internal/audit"
	"github.com/privatemessenger/backend/internal/auth"
	"github.com/privatemessenger/backend/internal/blocking"
	"github.com/privatemessenger/backend/internal/config"
	"github.com/privatemessenger/backend/internal/conversations"
	"github.com/privatemessenger/backend/internal/crypto"
	"github.com/privatemessenger/backend/internal/devices"
	"github.com/privatemessenger/backend/internal/health"
	"github.com/privatemessenger/backend/internal/media"
	"github.com/privatemessenger/backend/internal/messages"
	"github.com/privatemessenger/backend/internal/notifications"
	"github.com/privatemessenger/backend/internal/presence"
	"github.com/privatemessenger/backend/internal/sessions"
	"github.com/privatemessenger/backend/internal/typing"
	"github.com/privatemessenger/backend/internal/users"
	"github.com/privatemessenger/backend/internal/websocket"
	"golang.org/x/time/rate"
)

// App owns the HTTP server and all infrastructure dependencies.
type App struct {
	cfg    *config.Config
	logger *slog.Logger
	deps   *dependencies
	server *http.Server
	// module handlers
	authHandler    *auth.Handler
	userHandler    *users.Handler
	deviceHandler  *devices.Handler
	sessionHandler *sessions.Handler
	convHandler    *conversations.Handler
	msgHandler     *messages.Handler
	cryptoHandler  *crypto.Handler
	mediaHandler   *media.Handler
	notifHandler   *notifications.Handler
	blockHandler   *blocking.Handler
	wsHandler      *websocket.Handler
}

// New initialises all dependencies, wires the router, and prepares the server.
func New(cfg *config.Config, logger *slog.Logger) (*App, error) {
	deps, err := initDependencies(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("init dependencies: %w", err)
	}

	a := &App{
		cfg:    cfg,
		logger: logger,
		deps:   deps,
	}

	a.wireModules()

	a.server = &http.Server{
		Addr:         cfg.HTTP.Addr,
		Handler:      a.buildRouter(),
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
		IdleTimeout:  cfg.HTTP.IdleTimeout,
	}

	return a, nil
}

// wireModules constructs all domain services and handlers using explicit DI.
func (a *App) wireModules() {
	db := a.deps.db
	rdb := a.deps.redis
	cfg := a.cfg

	// Infrastructure
	auditRepo := audit.NewPostgresRepository(db)
	auditSvc := audit.NewService(auditRepo)

	// Auth
	authRepo := auth.NewPostgresRepository(db)
	authSvc := auth.NewService(authRepo, auditSvc, &cfg.Auth)
	a.authHandler = auth.NewHandler(authSvc)

	// Users
	userRepo := users.NewPostgresRepository(db)
	userSvc := users.NewService(userRepo)
	a.userHandler = users.NewHandler(userSvc)

	// Devices
	deviceRepo := devices.NewPostgresRepository(db)
	deviceSvc := devices.NewService(deviceRepo, auditSvc)
	a.deviceHandler = devices.NewHandler(deviceSvc)

	// Sessions
	sessionRepo := sessions.NewPostgresRepository(db)
	sessionSvc := sessions.NewService(sessionRepo, auditSvc)
	a.sessionHandler = sessions.NewHandler(sessionSvc)

	// Blocking
	blockRepo := blocking.NewPostgresRepository(db)
	blockSvc := blocking.NewService(blockRepo)

	// Conversations
	convRepo := conversations.NewPostgresRepository(db)
	convSvc := conversations.NewService(convRepo)
	a.convHandler = conversations.NewHandler(convSvc, blockSvc)

	// Messages
	msgRepo := messages.NewPostgresRepository(db)
	msgSvc := messages.NewService(msgRepo, convRepo)
	a.msgHandler = messages.NewHandler(msgSvc)

	// Crypto (E2EE key bundles)
	cryptoRepo := crypto.NewPostgresRepository(db)
	cryptoSvc := crypto.NewService(cryptoRepo)
	a.cryptoHandler = crypto.NewHandler(cryptoSvc)

	// Realtime (typing, presence, WebSocket)
	typSvc := typing.NewService(rdb, a.logger)
	presSvc := presence.NewService(rdb, a.logger)
	hub := websocket.NewHub(a.logger)
	// Wire hub as revoker so logout pushes session.revoked to open WebSockets.
	a.authHandler.SetRevoker(hub)
	a.wsHandler = websocket.NewHandler(hub, msgSvc, typSvc, presSvc, &cfg.Auth, a.logger)
	// Media — use real S3/R2 adapter when credentials are configured.
	mediaRepo := media.NewPostgresRepository(db)
	var storageAdapter media.StorageAdapter
	if cfg.S3.AccessKey != "" && cfg.S3.SecretKey != "" {
		s3Adapter, err := media.NewS3StorageAdapter(&cfg.S3)
		if err != nil {
			a.logger.Warn("S3 adapter init failed, using noop", "error", err)
			storageAdapter = media.NewNoopStorageAdapter()
		} else {
			storageAdapter = s3Adapter
			a.logger.Info("S3 storage adapter active", "bucket", cfg.S3.Bucket, "endpoint", cfg.S3.Endpoint)
		}
	} else {
		a.logger.Warn("S3 credentials not configured, media uploads will use noop adapter")
		storageAdapter = media.NewNoopStorageAdapter()
	}
	mediaSvc := media.NewService(mediaRepo, storageAdapter)
	a.mediaHandler = media.NewHandler(mediaSvc)

	// Notifications
	notifRepo := notifications.NewPostgresRepository(db)
	fcm := notifications.NewFCMProvider(cfg.FCM.CredentialsFile, a.logger)
	notifSvc := notifications.NewService(notifRepo, fcm, a.logger)
	a.notifHandler = notifications.NewHandler(notifSvc)

	// Blocking handler
	a.blockHandler = blocking.NewHandler(blockSvc)
}

// Run starts the HTTP server and blocks until ctx is cancelled, then shuts down.
func (a *App) Run(ctx context.Context) error {
	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("HTTP server listening", "addr", a.cfg.HTTP.Addr, "env", a.cfg.AppEnv)
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- fmt.Errorf("http server: %w", err)
		}
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		a.logger.Info("shutdown signal received")
		return a.shutdown()
	}
}

func (a *App) buildRouter() http.Handler {
	if a.cfg.AppEnv == "production" || a.cfg.AppEnv == "staging" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(recoveryMiddleware(a.logger))
	r.Use(requestIDMiddleware())
	r.Use(SecurityHeadersMiddleware())
	r.Use(loggingMiddleware(a.logger))
	r.Use(metricsMiddleware())

	// Health (unauthenticated, not rate-limited)
	healthHandler := health.NewHandler(a.deps.db, a.deps.redis)
	r.GET("/health/live", healthHandler.Live)
	r.GET("/health/ready", healthHandler.Ready)
	RegisterMetricsRoute(r)

	// WebSocket (auth inside handler)
	a.wsHandler.RegisterRoutes(r)

	// API v1
	authMW := auth.Middleware(&a.cfg.Auth)
	v1 := r.Group("/api/v1")

	// Strict rate limit on auth endpoints (5 req/s, burst 10) to resist brute-force.
	authGroup := v1.Group("", RateLimitMiddleware(rate.Limit(5), 10))
	a.authHandler.RegisterRoutes(authGroup, authMW)

	// Standard rate limit for all other endpoints.
	api := v1.Group("", RateLimitMiddleware(rate.Limit(20), 40))
	a.userHandler.RegisterRoutes(api, authMW)
	a.deviceHandler.RegisterRoutes(api, authMW)
	a.sessionHandler.RegisterRoutes(api, authMW)
	a.convHandler.RegisterRoutes(api, authMW)
	a.msgHandler.RegisterRoutes(api, authMW)
	a.cryptoHandler.RegisterRoutes(api, authMW)
	a.mediaHandler.RegisterRoutes(api, authMW)
	a.notifHandler.RegisterRoutes(api, authMW)
	a.blockHandler.RegisterRoutes(api, authMW)

	return r
}
