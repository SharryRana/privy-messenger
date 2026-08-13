package notifications

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves push token registration endpoints.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	rg.POST("/notifications/token", authMiddleware, h.RegisterToken)
	rg.DELETE("/notifications/token", authMiddleware, h.RevokeToken)
}

// RegisterToken handles POST /api/v1/notifications/token
func (h *Handler) RegisterToken(c *gin.Context) {
	actor := auth.MustGetActor(c)
	var body struct {
		Provider string `json:"provider"`
		Token    string `json:"token"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}
	if body.Provider != "fcm" && body.Provider != "apns" {
		apiError(c, http.StatusBadRequest, "invalid_request", "provider must be fcm or apns.")
		return
	}
	if body.Token == "" {
		apiError(c, http.StatusBadRequest, "invalid_request", "token is required.")
		return
	}

	if err := h.svc.RegisterToken(c.Request.Context(), actor.DeviceID, body.Provider, body.Token); err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not register push token.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "token registered"}})
}

// RevokeToken handles DELETE /api/v1/notifications/token — revokes the device's token.
func (h *Handler) RevokeToken(c *gin.Context) {
	actor := auth.MustGetActor(c)
	if err := h.svc.repo.RevokeByDevice(c.Request.Context(), actor.DeviceID); err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not revoke token.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "token revoked"}})
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
