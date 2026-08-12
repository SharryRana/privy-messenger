package blocking

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Block records a block relationship.
type Block struct {
	BlockerUserID uuid.UUID
	BlockedUserID uuid.UUID
	CreatedAt     time.Time
}

var ErrSelfBlock = errors.New("cannot block yourself")

// Service enforces blocking rules.
type Service struct{ repo *PostgresRepository }

func NewService(repo *PostgresRepository) *Service { return &Service{repo: repo} }

// IsBlocked returns true if either party has blocked the other.
func (s *Service) IsBlocked(ctx context.Context, a, b uuid.UUID) (bool, error) {
	return s.repo.IsBlocked(ctx, a, b)
}

func (s *Service) Block(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	if blockerID == blockedID {
		return ErrSelfBlock
	}
	return s.repo.Block(ctx, blockerID, blockedID)
}

func (s *Service) Unblock(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	return s.repo.Unblock(ctx, blockerID, blockedID)
}

// PostgresRepository is the PostgreSQL implementation for user blocks.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) IsBlocked(ctx context.Context, a, b uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM user_blocks
			WHERE (blocker_user_id = $1 AND blocked_user_id = $2)
			   OR (blocker_user_id = $2 AND blocked_user_id = $1)
		)`, a, b,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check block: %w", err)
	}
	return exists, nil
}

func (r *PostgresRepository) Block(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO user_blocks (blocker_user_id, blocked_user_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING`,
		blockerID, blockedID,
	)
	if err != nil {
		return fmt.Errorf("block user: %w", err)
	}
	return nil
}

func (r *PostgresRepository) Unblock(ctx context.Context, blockerID, blockedID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		DELETE FROM user_blocks WHERE blocker_user_id = $1 AND blocked_user_id = $2`,
		blockerID, blockedID,
	)
	if err != nil {
		return fmt.Errorf("unblock user: %w", err)
	}
	return nil
}
