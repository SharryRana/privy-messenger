package blocking

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves user block/unblock endpoints.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	rg.POST("/users/:user_id/block", authMiddleware, h.Block)
	rg.DELETE("/users/:user_id/block", authMiddleware, h.Unblock)
}

// Block handles POST /api/v1/users/:user_id/block
func (h *Handler) Block(c *gin.Context) {
	actor := auth.MustGetActor(c)
	targetID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid user ID.")
		return
	}
	if err := h.svc.Block(c.Request.Context(), actor.UserID, targetID); err != nil {
		if errors.Is(err, ErrSelfBlock) {
			apiError(c, http.StatusBadRequest, "invalid_request", "Cannot block yourself.")
			return
		}
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not block user.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "user blocked"}})
}

// Unblock handles DELETE /api/v1/users/:user_id/block
func (h *Handler) Unblock(c *gin.Context) {
	actor := auth.MustGetActor(c)
	targetID, err := uuid.Parse(c.Param("user_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid user ID.")
		return
	}
	if err := h.svc.Unblock(c.Request.Context(), actor.UserID, targetID); err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not unblock user.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "user unblocked"}})
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
