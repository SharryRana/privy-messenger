package users

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves /api/v1/me and /api/v1/users/:id
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	rg.GET("/me", authMiddleware, h.GetMe)
	rg.PATCH("/me", authMiddleware, h.UpdateMe)
	rg.GET("/users/:id", authMiddleware, h.GetUser)
}

// GetMe handles GET /api/v1/me
func (h *Handler) GetMe(c *gin.Context) {
	actor := auth.MustGetActor(c)
	user, err := h.svc.GetByID(c.Request.Context(), actor.UserID)
	if err != nil {
		apiError(c, http.StatusNotFound, "user_not_found", "User not found.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toResponse(user)})
}

// UpdateMe handles PATCH /api/v1/me
func (h *Handler) UpdateMe(c *gin.Context) {
	actor := auth.MustGetActor(c)
	var body struct {
		DisplayName *string `json:"display_name"`
		AvatarKey   *string `json:"avatar_key"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}
	user, err := h.svc.Update(c.Request.Context(), actor.UserID, UpdateInput{
		DisplayName: body.DisplayName,
		AvatarKey:   body.AvatarKey,
	})
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toResponse(user)})
}

// GetUser handles GET /api/v1/users/:id
func (h *Handler) GetUser(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid user ID.")
		return
	}
	user, err := h.svc.GetByID(c.Request.Context(), id)
	if errors.Is(err, ErrNotFound) {
		// Return not_found without confirming existence to prevent enumeration.
		apiError(c, http.StatusNotFound, "user_not_found", "User not found.")
		return
	}
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not fetch user.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toPublicResponse(user)})
}

func toResponse(u *User) gin.H {
	return gin.H{
		"id":             u.ID,
		"username":       u.Username,
		"email":          u.Email,
		"phone":          u.Phone,
		"display_name":   u.DisplayName,
		"avatar_key":     u.AvatarKey,
		"account_status": u.AccountStatus,
		"created_at":     u.CreatedAt,
		"updated_at":     u.UpdatedAt,
		"last_active_at": u.LastActiveAt,
	}
}

func toPublicResponse(u *User) gin.H {
	return gin.H{
		"id":           u.ID,
		"username":     u.Username,
		"display_name": u.DisplayName,
		"avatar_key":   u.AvatarKey,
	}
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
