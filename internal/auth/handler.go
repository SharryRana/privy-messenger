package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Revoker is implemented by the WebSocket hub to forcibly close connections.
type Revoker interface {
	RevokeUser(userID uuid.UUID)
}

// Handler serves all /auth/* endpoints.
type Handler struct {
	svc     *Service
	revoker Revoker // may be nil before WebSocket hub is initialised
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// SetRevoker wires the WebSocket hub after it is created.
func (h *Handler) SetRevoker(r Revoker) { h.revoker = r }

// RegisterRoutes attaches auth endpoints to the provided group.
func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	auth := rg.Group("/auth")
	auth.POST("/register", h.Register)
	auth.POST("/login", h.Login)
	auth.POST("/refresh", h.Refresh)

	protected := auth.Group("", authMiddleware)
	protected.POST("/logout", h.Logout)
	protected.POST("/logout-all", h.LogoutAll)
}

// Register handles POST /api/v1/auth/register
func (h *Handler) Register(c *gin.Context) {
	var body struct {
		Email           *string `json:"email"`
		Phone           *string `json:"phone"`
		Username        *string `json:"username"`
		Password        string  `json:"password"`
		DisplayName     string  `json:"display_name"`
		DeviceName      string  `json:"device_name"`
		Platform        string  `json:"platform"`
		DevicePublicKey string  `json:"device_public_key"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}

	pair, err := h.svc.Register(c.Request.Context(), RegisterInput{
		Email:           body.Email,
		Phone:           body.Phone,
		Username:        body.Username,
		Password:        body.Password,
		DisplayName:     body.DisplayName,
		DeviceName:      body.DeviceName,
		Platform:        body.Platform,
		DevicePublicKey: body.DevicePublicKey,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": tokenResponse(pair)})
}

// Login handles POST /api/v1/auth/login
func (h *Handler) Login(c *gin.Context) {
	var body struct {
		Email           *string `json:"email"`
		Phone           *string `json:"phone"`
		Username        *string `json:"username"`
		Password        string  `json:"password"`
		DeviceName      string  `json:"device_name"`
		Platform        string  `json:"platform"`
		DevicePublicKey string  `json:"device_public_key"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}

	ua := c.GetHeader("User-Agent")
	pair, err := h.svc.Login(c.Request.Context(), LoginInput{
		Email:           body.Email,
		Phone:           body.Phone,
		Username:        body.Username,
		Password:        body.Password,
		DeviceName:      body.DeviceName,
		Platform:        body.Platform,
		DevicePublicKey: body.DevicePublicKey,
		UserAgent:       &ua,
	})
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tokenResponse(pair)})
}

// Refresh handles POST /api/v1/auth/refresh
func (h *Handler) Refresh(c *gin.Context) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || strings.TrimSpace(body.RefreshToken) == "" {
		apiError(c, http.StatusBadRequest, "invalid_request", "refresh_token is required.")
		return
	}

	pair, err := h.svc.Refresh(c.Request.Context(), body.RefreshToken)
	if err != nil {
		h.handleError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": tokenResponse(pair)})
}

// Logout handles POST /api/v1/auth/logout
func (h *Handler) Logout(c *gin.Context) {
	actor := MustGetActor(c)
	if err := h.svc.Logout(c.Request.Context(), actor); err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not logout.")
		return
	}
	// Push session.revoked to any open WebSocket for this user.
	if h.revoker != nil {
		h.revoker.RevokeUser(actor.UserID)
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "logged out"}})
}

// LogoutAll handles POST /api/v1/auth/logout-all
func (h *Handler) LogoutAll(c *gin.Context) {
	actor := MustGetActor(c)
	if err := h.svc.LogoutAll(c.Request.Context(), actor); err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not logout all sessions.")
		return
	}
	if h.revoker != nil {
		h.revoker.RevokeUser(actor.UserID)
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "all sessions revoked"}})
}

// ── helpers ───────────────────────────────────────────────────────────────────

func tokenResponse(p *TokenPair) gin.H {
	return gin.H{
		"access_token":  p.AccessToken,
		"refresh_token": p.RefreshToken,
		"expires_in":    p.ExpiresIn,
		"user_id":       p.UserID,
		"device_id":     p.DeviceID,
		"session_id":    p.SessionID,
	}
}

func (h *Handler) handleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		apiError(c, http.StatusUnauthorized, "invalid_credentials", "Invalid credentials.")
	case errors.Is(err, ErrAccountDisabled):
		apiError(c, http.StatusForbidden, "account_disabled", "Account is disabled.")
	case errors.Is(err, ErrConflict):
		apiError(c, http.StatusConflict, "conflict", "Account with this identity already exists.")
	case errors.Is(err, ErrValidation):
		apiError(c, http.StatusBadRequest, "invalid_request", err.Error())
	case errors.Is(err, ErrTokenInvalid), errors.Is(err, ErrTokenExpired):
		apiError(c, http.StatusUnauthorized, "token_invalid", "Token is invalid or expired.")
	case errors.Is(err, ErrReuseDetected):
		apiError(c, http.StatusUnauthorized, "session_revoked", "Suspicious token reuse detected. All sessions revoked.")
	default:
		reqID, _ := c.Get("request_id")
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{"code": "internal_error", "message": "An unexpected error occurred.", "request_id": reqID},
		})
	}
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}

// ParseUUID is exported for use by other packages (e.g. websocket).
func ParseUUID(s string) (uuid.UUID, error) {
	return uuid.Parse(s)
}
