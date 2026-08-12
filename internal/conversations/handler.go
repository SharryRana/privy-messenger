package conversations

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
	"github.com/privatemessenger/backend/internal/blocking"
)

// Handler serves /api/v1/conversations
type Handler struct {
	svc      *Service
	blockSvc *blocking.Service
}

func NewHandler(svc *Service, blockSvc *blocking.Service) *Handler {
	return &Handler{svc: svc, blockSvc: blockSvc}
}

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	convs := rg.Group("/conversations", authMiddleware)
	convs.POST("", h.Create)
	convs.GET("", h.List)
	convs.GET("/:conversation_id", h.Get)
	convs.PATCH("/:conversation_id", h.Update)
}

// Create handles POST /api/v1/conversations
func (h *Handler) Create(c *gin.Context) {
	actor := auth.MustGetActor(c)
	var body struct {
		Type              string `json:"type"`
		ParticipantUserID string `json:"participant_user_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}
	if body.Type != "direct" {
		apiError(c, http.StatusBadRequest, "invalid_request", "Only type 'direct' is supported.")
		return
	}
	participantID, err := uuid.Parse(body.ParticipantUserID)
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid participant_user_id.")
		return
	}

	blocked, err := h.blockSvc.IsBlocked(c.Request.Context(), actor.UserID, participantID)
	if err != nil || blocked {
		apiError(c, http.StatusForbidden, "blocked", "Cannot create conversation.")
		return
	}

	conv, err := h.svc.CreateDirect(c.Request.Context(), actor.UserID, participantID)
	if err != nil {
		if errors.Is(err, ErrSelfConversation) {
			apiError(c, http.StatusBadRequest, "invalid_request", "Cannot create conversation with yourself.")
			return
		}
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not create conversation.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toResponse(conv)})
}

// List handles GET /api/v1/conversations
func (h *Handler) List(c *gin.Context) {
	actor := auth.MustGetActor(c)
	convs, err := h.svc.List(c.Request.Context(), actor.UserID)
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not list conversations.")
		return
	}
	items := make([]gin.H, len(convs))
	for i, conv := range convs {
		items[i] = toResponse(&conv)
	}
	c.JSON(http.StatusOK, gin.H{"data": items})
}

// Get handles GET /api/v1/conversations/:conversation_id
func (h *Handler) Get(c *gin.Context) {
	actor := auth.MustGetActor(c)
	id, err := uuid.Parse(c.Param("conversation_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid conversation ID.")
		return
	}
	conv, err := h.svc.Get(c.Request.Context(), id, actor.UserID)
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrNotMember) {
			apiError(c, http.StatusNotFound, "conversation_not_found", "Conversation not found.")
			return
		}
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not get conversation.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toResponse(conv)})
}

// Update handles PATCH /api/v1/conversations/:conversation_id (mute/archive)
func (h *Handler) Update(c *gin.Context) {
	actor := auth.MustGetActor(c)
	id, err := uuid.Parse(c.Param("conversation_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid conversation ID.")
		return
	}
	var body struct {
		MutedUntil *string `json:"muted_until"` // RFC3339 or null to unmute
		Archived   *bool   `json:"archived"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}
	if err := h.svc.UpdateMember(c.Request.Context(), id, actor.UserID, body.MutedUntil, body.Archived); err != nil {
		if errors.Is(err, ErrNotMember) {
			apiError(c, http.StatusNotFound, "conversation_not_found", "Conversation not found.")
			return
		}
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not update conversation.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": gin.H{"message": "updated"}})
}

func toResponse(c *Conversation) gin.H {
	return gin.H{
		"id":              c.ID,
		"type":            c.Type,
		"created_by":      c.CreatedBy,
		"created_at":      c.CreatedAt,
		"updated_at":      c.UpdatedAt,
		"last_message_at": c.LastMessageAt,
	}
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
