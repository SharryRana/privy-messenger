package typing

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const typingTTL = 8 * time.Second

// Service manages ephemeral typing state in Redis.
// Nothing is persisted to PostgreSQL.
type Service struct {
	redis  *redis.Client
	logger *slog.Logger
}

func NewService(rdb *redis.Client, logger *slog.Logger) *Service {
	return &Service{redis: rdb, logger: logger}
}

// Handle sets or clears the typing indicator for a user in a conversation.
// It returns the conversation member IDs from cache so the caller can fanout.
// Member IDs are fetched from the conversation_members table via a query
// stored by the conversations service; here we rely on hub-level fanout.
func (s *Service) Handle(ctx context.Context, userID uuid.UUID, conversationID string, isTyping bool) []uuid.UUID {
	key := typingKey(conversationID, userID.String())
	if isTyping {
		if err := s.redis.Set(ctx, key, "1", typingTTL).Err(); err != nil {
			s.logger.Warn("typing: redis set failed", "error", err)
		}
	} else {
		s.redis.Del(ctx, key) //nolint:errcheck
	}
	return nil // caller fetches member IDs from the hub/conversation service
}

// IsTyping returns true if the user is currently marked as typing.
func (s *Service) IsTyping(ctx context.Context, userID uuid.UUID, conversationID string) bool {
	val, err := s.redis.Exists(ctx, typingKey(conversationID, userID.String())).Result()
	return err == nil && val > 0
}

func typingKey(convID, userID string) string {
	return fmt.Sprintf("typing:%s:%s", convID, userID)
}
