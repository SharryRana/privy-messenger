package websocket

import (
	"log/slog"
	"sync"

	"github.com/google/uuid"
)

const outboundQueueSize = 256

// Hub manages all active WebSocket connections. It is safe for concurrent use.
type Hub struct {
	mu          sync.RWMutex
	connections map[uuid.UUID][]*Connection // userID → connections
	logger      *slog.Logger
}

// NewHub creates a new connection hub.
func NewHub(logger *slog.Logger) *Hub {
	return &Hub{
		connections: make(map[uuid.UUID][]*Connection),
		logger:      logger,
	}
}

// Register adds a connection to the hub.
func (h *Hub) Register(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.connections[conn.UserID] = append(h.connections[conn.UserID], conn)
	h.logger.Info("ws: connection registered",
		"user_id", conn.UserID,
		"device_id", conn.DeviceID,
	)
}

// Unregister removes a connection from the hub.
func (h *Hub) Unregister(conn *Connection) {
	h.mu.Lock()
	defer h.mu.Unlock()
	conns := h.connections[conn.UserID]
	updated := conns[:0]
	for _, c := range conns {
		if c != conn {
			updated = append(updated, c)
		}
	}
	if len(updated) == 0 {
		delete(h.connections, conn.UserID)
	} else {
		h.connections[conn.UserID] = updated
	}
	h.logger.Info("ws: connection unregistered",
		"user_id", conn.UserID,
		"device_id", conn.DeviceID,
	)
}

// SendToUser sends a serialised message to all connections belonging to userID.
func (h *Hub) SendToUser(userID uuid.UUID, msg []byte) {
	h.mu.RLock()
	conns := make([]*Connection, len(h.connections[userID]))
	copy(conns, h.connections[userID])
	h.mu.RUnlock()

	for _, c := range conns {
		c.send(msg)
	}
}

// BroadcastToConversation sends a message to all members except the sender.
func (h *Hub) BroadcastToConversation(memberIDs []uuid.UUID, msg []byte, excludeUserID uuid.UUID) {
	for _, uid := range memberIDs {
		if uid != excludeUserID {
			h.SendToUser(uid, msg)
		}
	}
}

// IsOnline returns true if the user has at least one active connection.
func (h *Hub) IsOnline(userID uuid.UUID) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.connections[userID]) > 0
}

// RevokeUser closes all connections for userID (e.g. on session revocation).
func (h *Hub) RevokeUser(userID uuid.UUID) {
	h.mu.RLock()
	conns := make([]*Connection, len(h.connections[userID]))
	copy(conns, h.connections[userID])
	h.mu.RUnlock()

	payload, _ := buildEnvelope(EventSessionRevoked, nil, map[string]string{
		"reason": "session revoked",
	})
	for _, c := range conns {
		c.send(payload)
		c.close()
	}
}
