// Package crypto manages E2EE public key bundles for distribution to clients.
// Private keys NEVER reach this server. The protocol implementation lives
// entirely on Flutter devices.
//
// Protocol decision required before finalising (see AGENT.md §191).
package crypto

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// KeyBundle is the public key material for one device.
type KeyBundle struct {
	DeviceID        uuid.UUID
	UserID          uuid.UUID
	IdentityKey     string
	SignedPrekeyID  int
	SignedPrekey    string
	SignedPrekeySig string
	ProtocolVersion int
	OneTimePrekeys  []OneTimePrekey
	UpdatedAt       time.Time
}

// OneTimePrekey is a single-use public prekey.
type OneTimePrekey struct {
	ID        uuid.UUID
	KeyID     int
	PublicKey string
}

var (
	ErrNotFound  = errors.New("key bundle not found")
	ErrForbidden = errors.New("forbidden")
)

// Service distributes public key bundles.
type Service struct{ repo *PostgresRepository }

func NewService(repo *PostgresRepository) *Service { return &Service{repo: repo} }

func (s *Service) PutBundle(ctx context.Context, deviceID, userID uuid.UUID, bundle KeyBundle) error {
	return s.repo.UpsertBundle(ctx, deviceID, userID, bundle)
}

func (s *Service) GetBundle(ctx context.Context, deviceID uuid.UUID) (*KeyBundle, error) {
	return s.repo.GetBundle(ctx, deviceID)
}

func (s *Service) GetBundlesForUser(ctx context.Context, userID uuid.UUID) ([]KeyBundle, error) {
	return s.repo.GetBundlesForUser(ctx, userID)
}

func (s *Service) ReplenishPrekeys(ctx context.Context, deviceID uuid.UUID, keys []OneTimePrekey) error {
	return s.repo.InsertPrekeys(ctx, deviceID, keys)
}

// PostgresRepository is the PostgreSQL implementation for key bundles.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) UpsertBundle(ctx context.Context, deviceID, userID uuid.UUID, b KeyBundle) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO device_key_bundles
		  (device_id, user_id, identity_key, signed_prekey_id, signed_prekey, signed_prekey_sig, protocol_version)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
		ON CONFLICT (device_id) DO UPDATE SET
		  identity_key      = EXCLUDED.identity_key,
		  signed_prekey_id  = EXCLUDED.signed_prekey_id,
		  signed_prekey     = EXCLUDED.signed_prekey,
		  signed_prekey_sig = EXCLUDED.signed_prekey_sig,
		  protocol_version  = EXCLUDED.protocol_version,
		  updated_at        = NOW()`,
		deviceID, userID, b.IdentityKey, b.SignedPrekeyID,
		b.SignedPrekey, b.SignedPrekeySig, b.ProtocolVersion,
	)
	if err != nil {
		return fmt.Errorf("upsert key bundle: %w", err)
	}
	return nil
}

func (r *PostgresRepository) GetBundle(ctx context.Context, deviceID uuid.UUID) (*KeyBundle, error) {
	b := &KeyBundle{}
	err := r.db.QueryRow(ctx, `
		SELECT device_id, user_id, identity_key, signed_prekey_id, signed_prekey,
		       signed_prekey_sig, protocol_version, updated_at
		FROM device_key_bundles WHERE device_id = $1`, deviceID,
	).Scan(&b.DeviceID, &b.UserID, &b.IdentityKey, &b.SignedPrekeyID,
		&b.SignedPrekey, &b.SignedPrekeySig, &b.ProtocolVersion, &b.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get key bundle: %w", err)
	}

	// Claim one one-time prekey atomically.
	var otk OneTimePrekey
	err = r.db.QueryRow(ctx, `
		UPDATE one_time_prekeys SET claimed_at = NOW()
		WHERE id = (
			SELECT id FROM one_time_prekeys
			WHERE device_id = $1 AND claimed_at IS NULL
			ORDER BY created_at LIMIT 1
		)
		RETURNING id, key_id, public_key`, deviceID,
	).Scan(&otk.ID, &otk.KeyID, &otk.PublicKey)
	if err == nil {
		b.OneTimePrekeys = []OneTimePrekey{otk}
	}
	return b, nil
}

func (r *PostgresRepository) GetBundlesForUser(ctx context.Context, userID uuid.UUID) ([]KeyBundle, error) {
	rows, err := r.db.Query(ctx, `
		SELECT dkb.device_id, dkb.user_id, dkb.identity_key, dkb.signed_prekey_id,
		       dkb.signed_prekey, dkb.signed_prekey_sig, dkb.protocol_version, dkb.updated_at
		FROM device_key_bundles dkb
		JOIN devices d ON d.id = dkb.device_id
		WHERE dkb.user_id = $1 AND d.revoked_at IS NULL`, userID)
	if err != nil {
		return nil, fmt.Errorf("get user bundles: %w", err)
	}
	defer rows.Close()

	var bundles []KeyBundle
	for rows.Next() {
		var b KeyBundle
		if err := rows.Scan(&b.DeviceID, &b.UserID, &b.IdentityKey, &b.SignedPrekeyID,
			&b.SignedPrekey, &b.SignedPrekeySig, &b.ProtocolVersion, &b.UpdatedAt); err != nil {
			return nil, err
		}
		bundles = append(bundles, b)
	}
	return bundles, rows.Err()
}

func (r *PostgresRepository) InsertPrekeys(ctx context.Context, deviceID uuid.UUID, keys []OneTimePrekey) error {
	for _, k := range keys {
		if _, err := r.db.Exec(ctx, `
			INSERT INTO one_time_prekeys (device_id, key_id, public_key)
			VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
			deviceID, k.KeyID, k.PublicKey,
		); err != nil {
			return fmt.Errorf("insert prekey %d: %w", k.KeyID, err)
		}
	}
	return nil
}
