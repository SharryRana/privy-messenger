package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/privatemessenger/backend/internal/config"
	"github.com/privatemessenger/backend/internal/notifications"
	"github.com/privatemessenger/backend/internal/outbox"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	cfg, err := config.Load()
	if err != nil {
		logger.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.Database.URL)
	if err != nil {
		logger.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()

	outboxRepo := outbox.NewRepository(pool)
	worker := outbox.NewWorker(outboxRepo, logger)

	// Register push notification handler.
	notifRepo := notifications.NewPostgresRepository(pool)
	fcm := notifications.NewFCMProvider(cfg.FCM.CredentialsFile, logger)
	notifSvc := notifications.NewService(notifRepo, fcm, logger)

	worker.Register(outbox.EventPushNotify, func(ctx context.Context, payload json.RawMessage) error {
		var p struct {
			UserID string `json:"user_id"`
			Title  string `json:"title"`
			Body   string `json:"body"`
		}
		if err := json.Unmarshal(payload, &p); err != nil {
			return err
		}
		uid, err := uuid.Parse(p.UserID)
		if err != nil {
			return err
		}
		notifSvc.NotifyUser(ctx, uid, notifications.Payload{Title: p.Title, Body: p.Body})
		return nil
	})

	logger.Info("worker starting")
	worker.Run(ctx)
}
