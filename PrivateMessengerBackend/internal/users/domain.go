package users

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// User represents a registered account.
type User struct {
	ID            uuid.UUID
	Username      *string
	Email         *string
	Phone         *string
	DisplayName   string
	AvatarKey     *string
	AccountStatus string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	LastActiveAt  *time.Time
}

// UpdateInput contains editable profile fields.
type UpdateInput struct {
	DisplayName *string
	AvatarKey   *string
}

// ErrNotFound is returned when a user does not exist.
var ErrNotFound = errors.New("user not found")

// Service provides user profile operations.
type Service struct{ repo *PostgresRepository }

func NewService(repo *PostgresRepository) *Service { return &Service{repo: repo} }

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id uuid.UUID, in UpdateInput) (*User, error) {
	if in.DisplayName != nil && strings.TrimSpace(*in.DisplayName) == "" {
		return nil, fmt.Errorf("display_name must not be blank")
	}
	return s.repo.Update(ctx, id, in)
}

// PostgresRepository is the PostgreSQL implementation for users.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*User, error) {
	u := &User{}
	err := r.db.QueryRow(ctx, `
		SELECT id, username, email, phone, display_name, avatar_key,
		       account_status, created_at, updated_at, last_active_at
		FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Phone, &u.DisplayName, &u.AvatarKey,
		&u.AccountStatus, &u.CreatedAt, &u.UpdatedAt, &u.LastActiveAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) Update(ctx context.Context, id uuid.UUID, in UpdateInput) (*User, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE users SET
		  display_name = COALESCE($1, display_name),
		  avatar_key   = COALESCE($2, avatar_key),
		  updated_at   = NOW()
		WHERE id = $3`,
		in.DisplayName, in.AvatarKey, id,
	)
	if err != nil {
		return nil, fmt.Errorf("update user: %w", err)
	}
	return r.GetByID(ctx, id)
}
