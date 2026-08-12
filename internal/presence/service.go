package presence

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

const presenceTTL = 90 * time.Second

// State represents a user's connection state.
type State string

const (
	StateOnline  State = "online"
	StateOffline State = "offline"
)

// Service tracks ephemeral online/offline state in Redis.
type Service struct {
	redis  *redis.Client
	logger *slog.Logger
}

func NewService(rdb *redis.Client, logger *slog.Logger) *Service {
	return &Service{redis: rdb, logger: logger}
}

// SetOnline marks a device as online with a TTL.
func (s *Service) SetOnline(ctx context.Context, userID, deviceID uuid.UUID) {
	key := presenceKey(userID, deviceID)
	if err := s.redis.Set(ctx, key, time.Now().UTC().Unix(), presenceTTL).Err(); err != nil {
		s.logger.Warn("presence: set online failed", "error", err, "user_id", userID)
	}
}

// SetOffline removes the device's online marker.
func (s *Service) SetOffline(ctx context.Context, userID, deviceID uuid.UUID) {
	s.redis.Del(ctx, presenceKey(userID, deviceID)) //nolint:errcheck
}

// IsOnline returns true if the user has at least one active device key in Redis.
func (s *Service) IsOnline(ctx context.Context, userID uuid.UUID) bool {
	pattern := fmt.Sprintf("presence:%s:*", userID)
	keys, err := s.redis.Keys(ctx, pattern).Result()
	return err == nil && len(keys) > 0
}

// Heartbeat refreshes the TTL for an active connection.
func (s *Service) Heartbeat(ctx context.Context, userID, deviceID uuid.UUID) {
	s.redis.Expire(ctx, presenceKey(userID, deviceID), presenceTTL) //nolint:errcheck
}

func presenceKey(userID, deviceID uuid.UUID) string {
	return fmt.Sprintf("presence:%s:%s", userID, deviceID)
}
