package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/auth"
	"github.com/privatemessenger/backend/internal/config"
	"github.com/privatemessenger/backend/internal/messages"
	"github.com/privatemessenger/backend/internal/presence"
	"github.com/privatemessenger/backend/internal/typing"
)

// Handler upgrades HTTP connections to WebSocket and dispatches events.
type Handler struct {
	hub     *Hub
	msgSvc  *messages.Service
	typSvc  *typing.Service
	presSvc *presence.Service
	cfg     *config.AuthConfig
	logger  *slog.Logger
}

func NewHandler(hub *Hub, msgSvc *messages.Service, typSvc *typing.Service, presSvc *presence.Service, cfg *config.AuthConfig, logger *slog.Logger) *Handler {
	return &Handler{hub: hub, msgSvc: msgSvc, typSvc: typSvc, presSvc: presSvc, cfg: cfg, logger: logger}
}

func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/ws", h.Upgrade)
}

func (h *Handler) Upgrade(c *gin.Context) {
	tokenStr := c.GetHeader("Authorization")
	if len(tokenStr) > 7 && tokenStr[:7] == "Bearer " {
		tokenStr = tokenStr[7:]
	} else {
		tokenStr = c.Query("token")
	}
	if tokenStr == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "unauthenticated", "message": "Missing access token."}})
		return
	}
	claims, err := auth.ParseAccessToken(h.cfg, tokenStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "token_invalid", "message": "Invalid access token."}})
		return
	}
	actor, err := claimsToActor(claims)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "token_invalid", "message": "Malformed claims."}})
		return
	}
	ws, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("ws: upgrade failed", "error", err)
		return
	}
	conn := newConnection(actor, ws, h.hub, h.logger)
	// Refresh Redis presence key on every pong (heartbeat).
	conn.onHeartbeat = func() { h.presSvc.Heartbeat(context.Background(), actor.UserID, actor.DeviceID) }
	h.hub.Register(conn)
	h.presSvc.SetOnline(context.Background(), actor.UserID, actor.DeviceID)
	ready, _ := buildEnvelope(EventConnectionReady, nil, gin.H{
		"user_id": actor.UserID, "device_id": actor.DeviceID, "session_id": actor.SessionID,
	})
	conn.send(ready)
	go conn.writePump()
	conn.readPump(h.dispatch, func() {
		h.presSvc.SetOffline(context.Background(), actor.UserID, actor.DeviceID)
	})
}

func (h *Handler) dispatch(conn *Connection, env Envelope) {
	ctx := context.Background()
	switch env.Type {
	case EventPing:
		pong, _ := buildEnvelope(EventPong, env.RequestID, nil)
		conn.send(pong)
	case EventMsgSend:
		h.handleMsgSend(ctx, conn, env)
	case EventMsgDeliver:
		h.handleMsgDelivered(ctx, conn, env)
	case EventMsgRead:
		h.handleMsgRead(ctx, conn, env)
	case EventMsgEdit:
		h.handleMsgEdit(ctx, conn, env)
	case EventMsgDelete:
		h.handleMsgDelete(ctx, conn, env)
	case EventTypingStart:
		h.handleTyping(ctx, conn, env, true)
	case EventTypingStop:
		h.handleTyping(ctx, conn, env, false)
	case EventSyncReq:
		h.handleSync(ctx, conn, env)
	default:
		errMsg, _ := buildError("unsupported_event", "Unknown event type: "+env.Type, env.RequestID)
		conn.send(errMsg)
	}
}

func (h *Handler) handleMsgSend(ctx context.Context, conn *Connection, env Envelope) {
	var data MsgSendData
	if err := json.Unmarshal(env.Data, &data); err != nil {
		errMsg, _ := buildError("invalid_request", "Malformed message.send payload.", env.RequestID)
		conn.send(errMsg)
		return
	}
	actor := auth.Actor{UserID: conn.UserID, DeviceID: conn.DeviceID, SessionID: conn.SessionID}
	msg, err := h.msgSvc.Send(ctx, actor, messages.SendInput{
		ClientMessageID: data.ClientMessageID,
		ConversationID:  data.ConversationID,
		MessageType:     data.MessageType,
		Ciphertext:      data.Ciphertext,
		EncryptionVer:   data.EncryptionVer,
		EnvelopeMeta:    data.EnvelopeMeta,
		ReplyToID:       data.ReplyToID,
	})
	if err != nil {
		errMsg, _ := buildError(messages.ErrCode(err), err.Error(), env.RequestID)
		conn.send(errMsg)
		return
	}
	ack, _ := buildEnvelope(EventMsgAck, env.RequestID, gin.H{
		"client_message_id": msg.ClientMessageID, "message_id": msg.ID,
		"conversation_id": msg.ConversationID, "status": "sent",
		"server_received_at": msg.ServerReceivedAt,
	})
	conn.send(ack)
	newMsg, _ := buildEnvelope(EventMsgNew, nil, msgToMap(msg))
	h.hub.BroadcastToConversation(msg.MemberIDs, newMsg, conn.UserID)
}

func (h *Handler) handleMsgDelivered(ctx context.Context, conn *Connection, env Envelope) {
	var data struct {
		MessageID      string `json:"message_id"`
		ConversationID string `json:"conversation_id"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		return
	}
	actor := auth.Actor{UserID: conn.UserID, DeviceID: conn.DeviceID, SessionID: conn.SessionID}
	memberIDs, _, err := h.msgSvc.MarkDelivered(ctx, actor, data.MessageID, data.ConversationID)
	if err != nil {
		return
	}
	receipt, _ := buildEnvelope(EventReceiptDeliver, nil, gin.H{
		"message_id": data.MessageID, "conversation_id": data.ConversationID,
		"user_id": conn.UserID, "device_id": conn.DeviceID,
	})
	h.hub.BroadcastToConversation(memberIDs, receipt, conn.UserID)
}

func (h *Handler) handleMsgRead(ctx context.Context, conn *Connection, env Envelope) {
	var data struct {
		ConversationID string `json:"conversation_id"`
		UpToMessageID  string `json:"up_to_message_id"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		return
	}
	actor := auth.Actor{UserID: conn.UserID, DeviceID: conn.DeviceID, SessionID: conn.SessionID}
	memberIDs, err := h.msgSvc.MarkRead(ctx, actor, data.ConversationID, data.UpToMessageID)
	if err != nil {
		return
	}
	receipt, _ := buildEnvelope(EventReceiptRead, nil, gin.H{
		"conversation_id": data.ConversationID, "up_to_message_id": data.UpToMessageID, "user_id": conn.UserID,
	})
	h.hub.BroadcastToConversation(memberIDs, receipt, conn.UserID)
}

func (h *Handler) handleTyping(ctx context.Context, conn *Connection, env Envelope, isTyping bool) {
	var data struct {
		ConversationID string `json:"conversation_id"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		return
	}
	memberIDs := h.typSvc.Handle(ctx, conn.UserID, data.ConversationID, isTyping)
	eventType := EventTypingStarted
	if !isTyping {
		eventType = EventTypingStopped
	}
	msg, _ := buildEnvelope(eventType, nil, gin.H{"conversation_id": data.ConversationID, "user_id": conn.UserID})
	h.hub.BroadcastToConversation(memberIDs, msg, conn.UserID)
}

func claimsToActor(claims *auth.AccessClaims) (auth.Actor, error) {
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return auth.Actor{}, err
	}
	deviceID, err := uuid.Parse(claims.DeviceID)
	if err != nil {
		return auth.Actor{}, err
	}
	sessionID, err := uuid.Parse(claims.SessionID)
	if err != nil {
		return auth.Actor{}, err
	}
	return auth.Actor{UserID: userID, DeviceID: deviceID, SessionID: sessionID}, nil
}

func msgToMap(m *messages.Message) gin.H {
	return gin.H{
		"id": m.ID, "client_message_id": m.ClientMessageID,
		"conversation_id": m.ConversationID, "sender_user_id": m.SenderUserID,
		"sender_device_id": m.SenderDeviceID, "message_type": m.MessageType,
		"ciphertext": m.Ciphertext, "encryption_version": m.EncryptionVersion,
		"reply_to_message_id": m.ReplyToMessageID, "server_received_at": m.ServerReceivedAt,
		"edited_at": m.EditedAt, "deleted_at": m.DeletedAt,
	}
}

func (h *Handler) handleMsgEdit(ctx context.Context, conn *Connection, env Envelope) {
	var data struct {
		MessageID     string `json:"message_id"`
		Ciphertext    string `json:"ciphertext"`
		EncryptionVer int    `json:"encryption_version"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		errMsg, _ := buildError("invalid_request", "Malformed message.edit payload.", env.RequestID)
		conn.send(errMsg)
		return
	}
	actor := auth.Actor{UserID: conn.UserID, DeviceID: conn.DeviceID, SessionID: conn.SessionID}
	updated, memberIDs, err := h.msgSvc.Edit(ctx, actor, data.MessageID, data.Ciphertext, data.EncryptionVer)
	if err != nil {
		errMsg, _ := buildError(messages.ErrCode(err), err.Error(), env.RequestID)
		conn.send(errMsg)
		return
	}
	ack, _ := buildEnvelope(EventMsgUpdated, env.RequestID, msgToMap(updated))
	conn.send(ack)
	broadcast, _ := buildEnvelope(EventMsgUpdated, nil, msgToMap(updated))
	h.hub.BroadcastToConversation(memberIDs, broadcast, conn.UserID)
}

func (h *Handler) handleMsgDelete(ctx context.Context, conn *Connection, env Envelope) {
	var data struct {
		MessageID string `json:"message_id"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		errMsg, _ := buildError("invalid_request", "Malformed message.delete payload.", env.RequestID)
		conn.send(errMsg)
		return
	}
	actor := auth.Actor{UserID: conn.UserID, DeviceID: conn.DeviceID, SessionID: conn.SessionID}
	convID, memberIDs, err := h.msgSvc.Delete(ctx, actor, data.MessageID)
	if err != nil {
		errMsg, _ := buildError(messages.ErrCode(err), err.Error(), env.RequestID)
		conn.send(errMsg)
		return
	}
	payload := gin.H{"message_id": data.MessageID, "conversation_id": convID}
	ack, _ := buildEnvelope(EventMsgDeleted, env.RequestID, payload)
	conn.send(ack)
	broadcast, _ := buildEnvelope(EventMsgDeleted, nil, payload)
	h.hub.BroadcastToConversation(memberIDs, broadcast, conn.UserID)
}

// handleSync handles sync.request — returns missed messages for a conversation after a cursor.
func (h *Handler) handleSync(ctx context.Context, conn *Connection, env Envelope) {
	var data struct {
		ConversationID string `json:"conversation_id"`
		AfterMessageID string `json:"after_message_id"`
		Limit          int    `json:"limit"`
	}
	if err := json.Unmarshal(env.Data, &data); err != nil {
		errMsg, _ := buildError("invalid_request", "Malformed sync.request payload.", env.RequestID)
		conn.send(errMsg)
		return
	}
	actor := auth.Actor{UserID: conn.UserID, DeviceID: conn.DeviceID, SessionID: conn.SessionID}
	msgs, err := h.msgSvc.SyncMissed(ctx, actor, data.ConversationID, data.AfterMessageID, data.Limit)
	if err != nil {
		errMsg, _ := buildError(messages.ErrCode(err), err.Error(), env.RequestID)
		conn.send(errMsg)
		return
	}
	items := make([]gin.H, len(msgs))
	for i, m := range msgs {
		items[i] = msgToMap(m)
	}
	result, _ := buildEnvelope(EventSyncResult, env.RequestID, gin.H{
		"conversation_id": data.ConversationID,
		"messages":        items,
		"count":           len(items),
	})
	conn.send(result)
}
