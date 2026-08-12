package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
)

// UserRow is the minimal user data needed by the auth service.
type UserRow struct {
	ID            uuid.UUID
	Email         *string
	Phone         *string
	Username      *string
	DisplayName   string
	PasswordHash  *string
	AccountStatus string
}

// DeviceRow is the minimal device data needed by the auth service.
type DeviceRow struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	RevokedAt *time.Time
}

// SessionRow is the minimal session data needed by the auth service.
type SessionRow struct {
	ID               uuid.UUID
	UserID           uuid.UUID
	DeviceID         uuid.UUID
	RefreshTokenHash string
	TokenFamilyID    uuid.UUID
	ExpiresAt        time.Time
	RevokedAt        *time.Time
}

// Repository is the data-access contract for the auth service.
type Repository interface {
	// User operations
	FindUserByEmail(ctx context.Context, email string) (*UserRow, error)
	FindUserByPhone(ctx context.Context, phone string) (*UserRow, error)
	FindUserByUsername(ctx context.Context, username string) (*UserRow, error)
	FindUserByID(ctx context.Context, id uuid.UUID) (*UserRow, error)
	CreateUser(ctx context.Context, input CreateUserInput) (uuid.UUID, error)
	UpdateAccountStatus(ctx context.Context, userID uuid.UUID, status string) error

	// Device operations
	CreateDevice(ctx context.Context, input CreateDeviceInput) (uuid.UUID, error)
	FindDeviceByID(ctx context.Context, deviceID uuid.UUID) (*DeviceRow, error)
	ListDevicesByUser(ctx context.Context, userID uuid.UUID) ([]DeviceRow, error)
	RevokeDevice(ctx context.Context, deviceID, userID uuid.UUID) error

	// Session operations
	CreateSession(ctx context.Context, input CreateSessionInput) (uuid.UUID, error)
	FindSessionByTokenHash(ctx context.Context, hash string) (*SessionRow, error)
	FindSessionByID(ctx context.Context, sessionID uuid.UUID) (*SessionRow, error)
	RevokeSession(ctx context.Context, sessionID uuid.UUID) error
	RevokeSessionsByFamily(ctx context.Context, familyID uuid.UUID) error
	RevokeAllUserSessions(ctx context.Context, userID uuid.UUID) error
	ListSessionsByUser(ctx context.Context, userID uuid.UUID) ([]SessionRow, error)
}

// CreateUserInput carries the fields for a new user row.
type CreateUserInput struct {
	Email        *string
	Phone        *string
	Username     *string
	DisplayName  string
	PasswordHash *string
}

// CreateDeviceInput carries the fields for a new device row.
type CreateDeviceInput struct {
	UserID          uuid.UUID
	DeviceName      string
	Platform        string
	DevicePublicKey string
}

// CreateSessionInput carries the fields for a new session row.
type CreateSessionInput struct {
	UserID           uuid.UUID
	DeviceID         uuid.UUID
	RefreshTokenHash string
	TokenFamilyID    uuid.UUID
	ExpiresAt        time.Time
	IPHash           *string
	UserAgent        *string
}
