package auth

import (
	"errors"

	"github.com/google/uuid"
)

// Actor is the verified caller extracted from the JWT by middleware and stored
// in the Gin context for every protected request.
type Actor struct {
	UserID    uuid.UUID
	DeviceID  uuid.UUID
	SessionID uuid.UUID
}

const ActorKey = "actor"

// Domain errors — handlers map these to stable HTTP error codes.
var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrAccountDisabled    = errors.New("account disabled")
	ErrDeviceRevoked      = errors.New("device revoked")
	ErrSessionRevoked     = errors.New("session revoked")
	ErrTokenExpired       = errors.New("token expired")
	ErrTokenInvalid       = errors.New("token invalid")
	ErrNotFound           = errors.New("not found")
	ErrConflict           = errors.New("conflict")
	ErrForbidden          = errors.New("forbidden")
	ErrReuseDetected      = errors.New("refresh token reuse detected")
	ErrValidation         = errors.New("validation error")
)

// RegisterInput is the payload for account creation.
type RegisterInput struct {
	Email           *string
	Phone           *string
	Username        *string
	Password        string
	DisplayName     string
	DeviceName      string
	Platform        string
	DevicePublicKey string
}

// LoginInput is the payload for authentication.
type LoginInput struct {
	Email           *string
	Phone           *string
	Username        *string
	Password        string
	DeviceName      string
	Platform        string
	DevicePublicKey string
	IPHash          *string
	UserAgent       *string
}

// TokenPair holds the issued access and refresh tokens.
type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresIn    int64
	UserID       uuid.UUID
	DeviceID     uuid.UUID
	SessionID    uuid.UUID
}

// isAny returns true if the error chain contains any of the targets.
func isAny(err error, targets ...error) bool {
	for _, t := range targets {
		if errors.Is(err, t) {
			return true
		}
	}
	return false
}
