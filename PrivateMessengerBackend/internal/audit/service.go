package audit

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository persists audit events.
type Repository interface {
	Log(ctx context.Context, input LogInput) error
}

// PostgresRepository is the PostgreSQL implementation.
type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Log(ctx context.Context, input LogInput) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO audit_events (user_id, device_id, event_type, target_type, target_id, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		input.UserID,
		input.DeviceID,
		input.EventType,
		input.TargetType,
		input.TargetID,
		input.Metadata,
	)
	if err != nil {
		return fmt.Errorf("insert audit event: %w", err)
	}
	return nil
}

// Service writes audit events, never returning an error to callers — a failed
// audit write must not disrupt the primary operation.
type Service struct {
	repo Repository
}

func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

// Log persists the event. Errors are silently dropped so callers are unaffected.
func (s *Service) Log(ctx context.Context, input LogInput) {
	// Fire-and-forget; a failed audit write must not disrupt the caller.
	_ = s.repo.Log(ctx, input)
}
