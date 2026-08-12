package websocket

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Envelope is the versioned wrapper for all WebSocket events (both directions).
type Envelope struct {
	Version   int             `json:"version"`
	Type      string          `json:"type"`
	EventID   uuid.UUID       `json:"event_id"`
	RequestID *string         `json:"request_id,omitempty"`
	Timestamp *time.Time      `json:"timestamp,omitempty"`
	Data      json.RawMessage `json:"data"`
}

// Client→Server event types
const (
	EventPing        = "ping"
	EventMsgSend     = "message.send"
	EventMsgDeliver  = "message.delivered"
	EventMsgRead     = "message.read"
	EventMsgEdit     = "message.edit"
	EventMsgDelete   = "message.delete"
	EventTypingStart = "typing.start"
	EventTypingStop  = "typing.stop"
	EventPresenceSub = "presence.subscribe"
	EventSyncReq     = "sync.request"
)

// Server→Client event types
const (
	EventConnectionReady = "connection.ready"
	EventPong            = "pong"
	EventMsgAck          = "message.ack"
	EventMsgNew          = "message.new"
	EventMsgUpdated      = "message.updated"
	EventMsgDeleted      = "message.deleted"
	EventReceiptDeliver  = "receipt.delivered"
	EventReceiptRead     = "receipt.read"
	EventTypingStarted   = "typing.started"
	EventTypingStopped   = "typing.stopped"
	EventPresenceUpdated = "presence.updated"
	EventSyncResult      = "sync.result"
	EventError           = "error"
	EventSessionRevoked  = "session.revoked"
)

// MsgSendData is the data payload for message.send events.
type MsgSendData struct {
	ClientMessageID string          `json:"client_message_id"`
	ConversationID  string          `json:"conversation_id"`
	MessageType     string          `json:"message_type"`
	Ciphertext      string          `json:"ciphertext"`
	EncryptionVer   int             `json:"encryption_version"`
	EnvelopeMeta    json.RawMessage `json:"envelope_metadata,omitempty"`
	ReplyToID       *string         `json:"reply_to_message_id,omitempty"`
	AttachmentIDs   []string        `json:"attachment_ids,omitempty"`
}

// buildEnvelope serialises an outbound server event.
func buildEnvelope(eventType string, requestID *string, data any) ([]byte, error) {
	now := time.Now().UTC()
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	id := uuid.New()
	env := Envelope{
		Version:   1,
		Type:      eventType,
		EventID:   id,
		RequestID: requestID,
		Timestamp: &now,
		Data:      raw,
	}
	return json.Marshal(env)
}

// buildError returns a serialised error event.
func buildError(code, message string, requestID *string) ([]byte, error) {
	return buildEnvelope(EventError, requestID, map[string]string{
		"code":    code,
		"message": message,
	})
}
