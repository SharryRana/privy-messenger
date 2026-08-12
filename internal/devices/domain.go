package devices

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/privatemessenger/backend/internal/audit"
)

// Device represents a user-owned device.
type Device struct {
	ID                 uuid.UUID
	UserID             uuid.UUID
	DeviceName         string
	Platform           string
	DevicePublicKey    string
	IdentityKeyVersion int
	TrustedAt          *time.Time
	RevokedAt          *time.Time
	LastSeenAt         *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

var ErrNotFound = errors.New("device not found")

// Service provides device management.
type Service struct {
	repo  *PostgresRepository
	audit *audit.Service
}

func NewService(repo *PostgresRepository, auditSvc *audit.Service) *Service {
	return &Service{repo: repo, audit: auditSvc}
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]Device, error) {
	return s.repo.List(ctx, userID)
}

func (s *Service) Revoke(ctx context.Context, deviceID, userID uuid.UUID) error {
	if err := s.repo.Revoke(ctx, deviceID, userID); err != nil {
		return err
	}
	s.audit.Log(ctx, audit.LogInput{
		UserID:    &userID,
		DeviceID:  &deviceID,
		EventType: audit.EventDeviceRevoked,
	})
	return nil
}

// PostgresRepository is the PostgreSQL implementation for devices.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) List(ctx context.Context, userID uuid.UUID) ([]Device, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, user_id, device_name, platform, device_public_key,
		       identity_key_version, trusted_at, revoked_at, last_seen_at,
		       created_at, updated_at
		FROM devices WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	var devices []Device
	for rows.Next() {
		var d Device
		if err := rows.Scan(&d.ID, &d.UserID, &d.DeviceName, &d.Platform,
			&d.DevicePublicKey, &d.IdentityKeyVersion, &d.TrustedAt, &d.RevokedAt,
			&d.LastSeenAt, &d.CreatedAt, &d.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (r *PostgresRepository) Revoke(ctx context.Context, deviceID, userID uuid.UUID) error {
	tag, err := r.db.Exec(ctx, `
		UPDATE devices SET revoked_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND user_id = $2 AND revoked_at IS NULL`,
		deviceID, userID,
	)
	if err != nil {
		return fmt.Errorf("revoke device: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Device, error) {
	d := &Device{}
	err := r.db.QueryRow(ctx, `
		SELECT id, user_id, device_name, platform, device_public_key,
		       identity_key_version, trusted_at, revoked_at, last_seen_at,
		       created_at, updated_at
		FROM devices WHERE id = $1`, id,
	).Scan(&d.ID, &d.UserID, &d.DeviceName, &d.Platform,
		&d.DevicePublicKey, &d.IdentityKeyVersion, &d.TrustedAt, &d.RevokedAt,
		&d.LastSeenAt, &d.CreatedAt, &d.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get device: %w", err)
	}
	return d, nil
}
