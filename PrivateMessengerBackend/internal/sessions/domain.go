package sessions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/privatemessenger/backend/internal/audit"
)

// Session is a user login session.
type Session struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	DeviceID   uuid.UUID
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
	LastUsedAt *time.Time
	UserAgent  *string
}

var ErrNotFound = errors.New("session not found")

// Service provides session management.
type Service struct {
	repo  *PostgresRepository
	audit *audit.Service
}

func NewService(repo *PostgresRepository, auditSvc *audit.Service) *Service {
	return &Service{repo: repo, audit: auditSvc}
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]Session, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Revoke(ctx context.Context, sessionID, userID uuid.UUID) error {
	if err := s.repo.Revoke(ctx, sessionID, userID); err != nil {
		return err
	}
	s.audit.Log(ctx, audit.LogInput{
		UserID:    &userID,
		EventType: audit.EventSessionRevoked,
		TargetID:  &sessionID,
	})
	return nil
}

// PostgresRepository is the PostgreSQL implementation for sessions.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) List(ctx context.Context, userID uuid.UUID) ([]Session, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, device_id, expires_at, revoked_at,
		       created_at, last_used_at, user_agent
		FROM sessions WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var list []Session
	for rows.Next() {
		var s Session
		if err := rows.Scan(&s.ID, &s.UserID, &s.DeviceID, &s.ExpiresAt,
			&s.RevokedAt, &s.CreatedAt, &s.LastUsedAt, &s.UserAgent); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

func (r *PostgresRepository) Revoke(ctx context.Context, sessionID, userID uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE sessions SET revoked_at = NOW()
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		sessionID, userID,
	)
	if err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
