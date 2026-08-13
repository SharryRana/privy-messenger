package sessions

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves /api/v1/sessions
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	sessions := rg.Group("/sessions", authMiddleware)
	sessions.GET("", h.List)
	sessions.DELETE("/:session_id", h.Revoke)
}

func (h *Handler) List(c *gin.Context) {
	actor := auth.MustGetActor(c)
	list, err := h.svc.List(c.Request.Context(), actor.UserID)
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not list sessions.")
		return
	}
	items := make([]gin.H, len(list))
	for i, s := range list {
		items[i] = gin.H{
			"id":           s.ID,
			"device_id":    s.DeviceID,
			"expires_at":   s.ExpiresAt,
			"revoked_at":   s.RevokedAt,
			"created_at":   s.CreatedAt,
			"last_used_at": s.LastUsedAt,
			"user_agent":   s.UserAgent,
		}
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) Revoke(c *gin.Context) {
	actor := auth.MustGetActor(c)
	sessionID, err := uuid.Parse(c.Param("session_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid session ID.")
		return
	}
	if err := h.svc.Revoke(c.Request.Context(), sessionID, actor.UserID); err != nil {
		if errors.Is(err, ErrNotFound) {
			apiError(c, http.StatusNotFound, "session_not_found", "Session not found.")
			return
		}
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not revoke session.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "session revoked"}})
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
