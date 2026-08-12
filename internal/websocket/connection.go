package websocket

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"
	gows "github.com/gorilla/websocket"
	"github.com/privatemessenger/backend/internal/auth"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 50 * time.Second // must be < pongWait
	maxMessageSize = 1 << 20          // 1 MiB
)

// Connection owns a single WebSocket client.
type Connection struct {
	UserID    uuid.UUID
	DeviceID  uuid.UUID
	SessionID uuid.UUID

	conn        *gows.Conn
	outbound    chan []byte
	hub         *Hub
	logger      *slog.Logger
	cancel      context.CancelFunc
	onHeartbeat func() // called on every successful pong (presence refresh)
}

func newConnection(actor auth.Actor, ws *gows.Conn, hub *Hub, logger *slog.Logger) *Connection {
	ctx, cancel := context.WithCancel(context.Background())
	_ = ctx
	return &Connection{
		UserID:    actor.UserID,
		DeviceID:  actor.DeviceID,
		SessionID: actor.SessionID,
		conn:      ws,
		outbound:  make(chan []byte, outboundQueueSize),
		hub:       hub,
		logger:    logger,
		cancel:    cancel,
	}
}

// send queues a message for delivery. Drops the client if the queue is full.
func (c *Connection) send(msg []byte) {
	select {
	case c.outbound <- msg:
	default:
		c.logger.Warn("ws: outbound queue full, disconnecting client",
			"user_id", c.UserID, "device_id", c.DeviceID)
		c.close()
	}
}

// close signals the write pump to shut down.
func (c *Connection) close() {
	c.cancel()
	close(c.outbound)
}

// writePump drains the outbound channel and handles heartbeats.
func (c *Connection) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
		c.hub.Unregister(c)
	}()

	for {
		select {
		case msg, ok := <-c.outbound:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait)) //nolint:errcheck
			if !ok {
				c.conn.WriteMessage(gows.CloseMessage, []byte{}) //nolint:errcheck
				return
			}
			if err := c.conn.WriteMessage(gows.TextMessage, msg); err != nil {
				return
			}
		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait)) //nolint:errcheck
			if err := c.conn.WriteMessage(gows.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// readPump reads incoming events and dispatches them to the handler.
func (c *Connection) readPump(dispatch func(conn *Connection, env Envelope), onDisconnect func()) {
	defer func() {
		c.hub.Unregister(c)
		c.conn.Close()
		if onDisconnect != nil {
			onDisconnect()
		}
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait)) //nolint:errcheck
	c.conn.SetPongHandler(func(string) error {
		if c.onHeartbeat != nil {
			c.onHeartbeat()
		}
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, raw, err := c.conn.ReadMessage()
		if err != nil {
			if gows.IsUnexpectedCloseError(err, gows.CloseGoingAway, gows.CloseAbnormalClosure) {
				c.logger.Warn("ws: unexpected close", "user_id", c.UserID, "error", err)
			}
			return
		}

		var env Envelope
		if err := json.Unmarshal(raw, &env); err != nil {
			errMsg, _ := buildError("invalid_request", "Malformed event envelope.", nil)
			c.send(errMsg)
			continue
		}
		dispatch(c, env)
	}
}

// upgrader rejects cross-origin connections; mobile apps don't send Origin.
var upgrader = gows.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		return origin == "" // allow only non-browser (native) clients
	},
}
