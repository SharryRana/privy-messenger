package devices

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves /api/v1/devices
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	devices := rg.Group("/devices", authMiddleware)
	devices.GET("", h.List)
	devices.DELETE("/:device_id", h.Revoke)
}

func (h *Handler) List(c *gin.Context) {
	actor := auth.MustGetActor(c)
	list, err := h.svc.List(c.Request.Context(), actor.UserID)
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not list devices.")
		return
	}
	items := make([]gin.H, len(list))
	for i, d := range list {
		items[i] = toResponse(d)
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

func (h *Handler) Revoke(c *gin.Context) {
	actor := auth.MustGetActor(c)
	deviceID, err := uuid.Parse(c.Param("device_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid device ID.")
		return
	}
	if err := h.svc.Revoke(c.Request.Context(), deviceID, actor.UserID); err != nil {
		if errors.Is(err, ErrNotFound) {
			apiError(c, http.StatusNotFound, "device_not_found", "Device not found.")
			return
		}
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not revoke device.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "device revoked"}})
}

func toResponse(d Device) gin.H {
	return gin.H{
		"id":                   d.ID,
		"device_name":          d.DeviceName,
		"platform":             d.Platform,
		"identity_key_version": d.IdentityKeyVersion,
		"trusted_at":           d.TrustedAt,
		"revoked_at":           d.RevokedAt,
		"last_seen_at":         d.LastSeenAt,
		"created_at":           d.CreatedAt,
	}
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
