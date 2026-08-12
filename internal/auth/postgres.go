package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresRepository implements Repository against a pgxpool.
type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// ── User ─────────────────────────────────────────────────────────────────────

func (r *PostgresRepository) FindUserByEmail(ctx context.Context, email string) (*UserRow, error) {
	return r.findUserBy(ctx, "lower(email) = lower($1)", email)
}

func (r *PostgresRepository) FindUserByPhone(ctx context.Context, phone string) (*UserRow, error) {
	return r.findUserBy(ctx, "phone = $1", phone)
}

func (r *PostgresRepository) FindUserByUsername(ctx context.Context, username string) (*UserRow, error) {
	return r.findUserBy(ctx, "lower(username) = lower($1)", username)
}

func (r *PostgresRepository) FindUserByID(ctx context.Context, id uuid.UUID) (*UserRow, error) {
	return r.findUserBy(ctx, "id = $1", id)
}

func (r *PostgresRepository) findUserBy(ctx context.Context, where string, arg any) (*UserRow, error) {
	q := `SELECT id, email, phone, username, display_name, password_hash, account_status
	      FROM users WHERE ` + where + ` LIMIT 1`
	row := r.db.QueryRow(ctx, q, arg)
	u, err := scanUserRow(row)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return u, err
}

func scanUserRow(row pgx.Row) (*UserRow, error) {
	u := &UserRow{}
	if err := row.Scan(&u.ID, &u.Email, &u.Phone, &u.Username,
		&u.DisplayName, &u.PasswordHash, &u.AccountStatus); err != nil {
		return nil, fmt.Errorf("scan user: %w", err)
	}
	return u, nil
}

func (r *PostgresRepository) CreateUser(ctx context.Context, in CreateUserInput) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO users (email, phone, username, display_name, password_hash)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id`,
		in.Email, in.Phone, in.Username, in.DisplayName, in.PasswordHash,
	).Scan(&id)
	if err != nil {
		if isDuplicateKey(err) {
			return uuid.Nil, fmt.Errorf("%w: identity already in use", ErrConflict)
		}
		return uuid.Nil, fmt.Errorf("create user: %w", err)
	}
	return id, nil
}

func (r *PostgresRepository) UpdateAccountStatus(ctx context.Context, userID uuid.UUID, status string) error {
	_, err := r.db.Exec(ctx,
		`UPDATE users SET account_status = $1, updated_at = NOW() WHERE id = $2`,
		status, userID,
	)
	return err
}

// ── Device ────────────────────────────────────────────────────────────────────

func (r *PostgresRepository) CreateDevice(ctx context.Context, in CreateDeviceInput) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO devices (user_id, device_name, platform, device_public_key)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		in.UserID, in.DeviceName, in.Platform, in.DevicePublicKey,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("create device: %w", err)
	}
	return id, nil
}

func (r *PostgresRepository) FindDeviceByID(ctx context.Context, deviceID uuid.UUID) (*DeviceRow, error) {
	d := &DeviceRow{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, revoked_at FROM devices WHERE id = $1`, deviceID,
	).Scan(&d.ID, &d.UserID, &d.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find device: %w", err)
	}
	return d, nil
}

func (r *PostgresRepository) ListDevicesByUser(ctx context.Context, userID uuid.UUID) ([]DeviceRow, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, revoked_at FROM devices WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	defer rows.Close()

	var devices []DeviceRow
	for rows.Next() {
		var d DeviceRow
		if err := rows.Scan(&d.ID, &d.UserID, &d.RevokedAt); err != nil {
			return nil, fmt.Errorf("scan device: %w", err)
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

func (r *PostgresRepository) RevokeDevice(ctx context.Context, deviceID, userID uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE devices SET revoked_at = NOW(), updated_at = NOW()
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

// ── Session ───────────────────────────────────────────────────────────────────

func (r *PostgresRepository) CreateSession(ctx context.Context, in CreateSessionInput) (uuid.UUID, error) {
	var id uuid.UUID
	err := r.db.QueryRow(ctx, `
		INSERT INTO sessions
		  (user_id, device_id, refresh_token_hash, token_family_id, expires_at, ip_hash, user_agent)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id`,
		in.UserID, in.DeviceID, in.RefreshTokenHash, in.TokenFamilyID,
		in.ExpiresAt, in.IPHash, in.UserAgent,
	).Scan(&id)
	if err != nil {
		return uuid.Nil, fmt.Errorf("create session: %w", err)
	}
	return id, nil
}

func (r *PostgresRepository) FindSessionByTokenHash(ctx context.Context, hash string) (*SessionRow, error) {
	return r.findSession(ctx, "refresh_token_hash = $1", hash)
}

func (r *PostgresRepository) FindSessionByID(ctx context.Context, sessionID uuid.UUID) (*SessionRow, error) {
	return r.findSession(ctx, "id = $1", sessionID)
}

func (r *PostgresRepository) findSession(ctx context.Context, where string, arg any) (*SessionRow, error) {
	s := &SessionRow{}
	err := r.db.QueryRow(ctx,
		`SELECT id, user_id, device_id, refresh_token_hash, token_family_id, expires_at, revoked_at
		 FROM sessions WHERE `+where,
		arg,
	).Scan(&s.ID, &s.UserID, &s.DeviceID, &s.RefreshTokenHash,
		&s.TokenFamilyID, &s.ExpiresAt, &s.RevokedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find session: %w", err)
	}
	return s, nil
}

func (r *PostgresRepository) RevokeSession(ctx context.Context, sessionID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE sessions SET revoked_at = NOW() WHERE id = $1 AND revoked_at IS NULL`,
		sessionID,
	)
	return err
}

func (r *PostgresRepository) RevokeSessionsByFamily(ctx context.Context, familyID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE sessions SET revoked_at = NOW() WHERE token_family_id = $1 AND revoked_at IS NULL`,
		familyID,
	)
	return err
}

func (r *PostgresRepository) RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE sessions SET revoked_at = NOW() WHERE user_id = $1 AND revoked_at IS NULL`,
		userID,
	)
	return err
}

func (r *PostgresRepository) ListSessionsByUser(ctx context.Context, userID uuid.UUID) ([]SessionRow, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, user_id, device_id, refresh_token_hash, token_family_id, expires_at, revoked_at
		 FROM sessions WHERE user_id = $1 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}
	defer rows.Close()

	var sessions []SessionRow
	for rows.Next() {
		var s SessionRow
		if err := rows.Scan(&s.ID, &s.UserID, &s.DeviceID, &s.RefreshTokenHash,
			&s.TokenFamilyID, &s.ExpiresAt, &s.RevokedAt); err != nil {
			return nil, fmt.Errorf("scan session: %w", err)
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}

// ── helpers ───────────────────────────────────────────────────────────────────

func isDuplicateKey(err error) bool {
	return err != nil && strings.Contains(err.Error(), "duplicate key")
}
