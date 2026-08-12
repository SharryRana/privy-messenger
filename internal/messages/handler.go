package messages

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
)

// Handler serves message REST endpoints.
type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) RegisterRoutes(rg *gin.RouterGroup, authMiddleware gin.HandlerFunc) {
	rg.GET("/conversations/:conversation_id/messages", authMiddleware, h.List)
	rg.GET("/messages/:message_id", authMiddleware, h.GetByID)
	// REST fallback shares the same service and idempotency logic as WebSocket send.
	rg.POST("/conversations/:conversation_id/messages", authMiddleware, h.Send)
}

// List handles GET /api/v1/conversations/:conversation_id/messages
func (h *Handler) List(c *gin.Context) {
	actor := auth.MustGetActor(c)
	convID, err := uuid.Parse(c.Param("conversation_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid conversation ID.")
		return
	}

	before := c.Query("before")
	var beforePtr *string
	if before != "" {
		beforePtr = &before
	}
	limit := 50
	page, err := h.svc.List(c.Request.Context(), actor, convID, PageRequest{Before: beforePtr, Limit: limit})
	if err != nil {
		if errors.Is(err, ErrForbidden) {
			apiError(c, http.StatusForbidden, "forbidden", "Not a conversation member.")
			return
		}
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not list messages.")
		return
	}

	items := make([]gin.H, len(page.Messages))
	for i, m := range page.Messages {
		items[i] = toResponse(m)
	}
	c.JSON(http.StatusOK, gin.H{
		"data": items,
		"meta": gin.H{"next_cursor": page.NextCursor, "has_more": page.HasMore},
	})
}

// GetByID handles GET /api/v1/messages/:message_id
func (h *Handler) GetByID(c *gin.Context) {
	actor := auth.MustGetActor(c)
	msgID, err := uuid.Parse(c.Param("message_id"))
	if err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid message ID.")
		return
	}
	msg, err := h.svc.repo.GetByID(c.Request.Context(), msgID)
	if errors.Is(err, ErrNotFound) {
		apiError(c, http.StatusNotFound, "message_not_found", "Message not found.")
		return
	}
	if err != nil {
		apiError(c, http.StatusInternalServerError, "internal_error", "Could not fetch message.")
		return
	}
	// Authorization: caller must be a conversation member.
	if err := h.svc.convRepo.AssertMember(c.Request.Context(), msg.ConversationID, actor.UserID); err != nil {
		apiError(c, http.StatusNotFound, "message_not_found", "Message not found.")
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": toResponse(msg)})
}

// Send handles POST /api/v1/conversations/:conversation_id/messages (REST fallback).
// Uses the same service and idempotency logic as the WebSocket send path.
func (h *Handler) Send(c *gin.Context) {
	actor := auth.MustGetActor(c)
	convIDStr := c.Param("conversation_id")
	if _, err := uuid.Parse(convIDStr); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid conversation ID.")
		return
	}

	var body struct {
		ClientMessageID string          `json:"client_message_id"`
		MessageType     string          `json:"message_type"`
		Ciphertext      string          `json:"ciphertext"`
		EncryptionVer   int             `json:"encryption_version"`
		EnvelopeMeta    json.RawMessage `json:"envelope_metadata"`
		ReplyToID       *string         `json:"reply_to_message_id"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		apiError(c, http.StatusBadRequest, "invalid_request", "Invalid request body.")
		return
	}

	msg, err := h.svc.Send(c.Request.Context(), actor, SendInput{
		ClientMessageID: body.ClientMessageID,
		ConversationID:  convIDStr,
		MessageType:     body.MessageType,
		Ciphertext:      body.Ciphertext,
		EncryptionVer:   body.EncryptionVer,
		EnvelopeMeta:    body.EnvelopeMeta,
		ReplyToID:       body.ReplyToID,
	})
	if err != nil {
		status := http.StatusBadRequest
		code := ErrCode(err)
		if code == "internal_error" {
			status = http.StatusInternalServerError
		}
		apiError(c, status, code, err.Error())
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": toResponse(msg)})
}

func toResponse(m *Message) gin.H {
	return gin.H{
		"id":                  m.ID,
		"client_message_id":   m.ClientMessageID,
		"conversation_id":     m.ConversationID,
		"sender_user_id":      m.SenderUserID,
		"sender_device_id":    m.SenderDeviceID,
		"message_type":        m.MessageType,
		"ciphertext":          m.Ciphertext,
		"encryption_version":  m.EncryptionVersion,
		"reply_to_message_id": m.ReplyToMessageID,
		"server_received_at":  m.ServerReceivedAt,
		"edited_at":           m.EditedAt,
		"deleted_at":          m.DeletedAt,
	}
}

func apiError(c *gin.Context, status int, code, message string) {
	reqID, _ := c.Get("request_id")
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message, "request_id": reqID}})
}
