// Package notifications delivers push wake-up signals via FCM/APNs.
// Notification payloads NEVER contain plaintext message content.
package notifications

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Provider delivers a push notification to a single token.
type Provider interface {
	Send(ctx context.Context, token string, payload Payload) error
}

// Payload is the privacy-safe push notification content.
// No plaintext message body or sender identity is included by default.
type Payload struct {
	// Title and Body are generic strings (e.g. "New message").
	// The app fetches and decrypts content after waking.
	Title string
	Body  string
	// DataOnly signals the app to wake silently and sync.
	DataOnly bool
}

// Service delivers push notifications and manages token registration.
type Service struct {
	repo   *PostgresRepository
	fcm    Provider
	logger *slog.Logger
}

func NewService(repo *PostgresRepository, fcm Provider, logger *slog.Logger) *Service {
	return &Service{repo: repo, fcm: fcm, logger: logger}
}

// NotifyUser sends a push to all active tokens for a user's devices.
func (s *Service) NotifyUser(ctx context.Context, userID uuid.UUID, payload Payload) {
	tokens, err := s.repo.GetActiveTokensForUser(ctx, userID)
	if err != nil {
		s.logger.Warn("push: could not load tokens", "user_id", userID, "error", err)
		return
	}
	for _, t := range tokens {
		if err := s.fcm.Send(ctx, t.TokenHash, payload); err != nil {
			s.logger.Warn("push: send failed", "device_id", t.DeviceID, "error", err)
		}
	}
}

// RegisterToken stores a push token for a device.
func (s *Service) RegisterToken(ctx context.Context, deviceID uuid.UUID, provider, token string) error {
	return s.repo.Upsert(ctx, deviceID, provider, token)
}

// PushToken is a stored token record.
type PushToken struct {
	DeviceID  uuid.UUID
	Provider  string
	TokenHash string
}

// PostgresRepository manages push token persistence.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Upsert(ctx context.Context, deviceID uuid.UUID, provider, tokenHash string) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO push_tokens (device_id, provider, token_hash)
		VALUES ($1, $2, $3)
		ON CONFLICT (token_hash) DO UPDATE SET
		  device_id  = EXCLUDED.device_id,
		  provider   = EXCLUDED.provider,
		  updated_at = NOW(),
		  revoked_at = NULL`,
		deviceID, provider, tokenHash,
	)
	if err != nil {
		return fmt.Errorf("upsert push token: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetActiveTokensForUser(ctx context.Context, userID uuid.UUID) ([]PushToken, error) {
	rows, err := r.db.Query(ctx, `
		SELECT pt.device_id, pt.provider, pt.token_hash
		FROM push_tokens pt
		JOIN devices d ON d.id = pt.device_id
		WHERE d.user_id = $1 AND pt.revoked_at IS NULL AND d.revoked_at IS NULL`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("get push tokens: %w", err)
	}
	defer rows.Close()

	var tokens []PushToken
	for rows.Next() {
		var t PushToken
		if err := rows.Scan(&t.DeviceID, &t.Provider, &t.TokenHash); err != nil {
			return nil, err
		}
		tokens = append(tokens, t)
	}
	return tokens, rows.Err()
}

func (r *PostgresRepository) RevokeByDevice(ctx context.Context, deviceID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE push_tokens SET revoked_at = NOW() WHERE device_id = $1 AND revoked_at IS NULL`,
		deviceID,
	)
	return err
}

// FCMProvider is a stub Firebase Cloud Messaging provider.
// Replace with a real FCM HTTP v1 implementation in production.
type FCMProvider struct {
	credentialsFile string
	logger          *slog.Logger
}

func NewFCMProvider(credentialsFile string, logger *slog.Logger) *FCMProvider {
	return &FCMProvider{credentialsFile: credentialsFile, logger: logger}
}

func (p *FCMProvider) Send(ctx context.Context, token string, payload Payload) error {
	// TODO: implement FCM HTTP v1 API call
	p.logger.Debug("push: FCM send (stub)", "payload_title", payload.Title)
	return nil
}
