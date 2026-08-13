package auth

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/privatemessenger/backend/internal/audit"
	"github.com/privatemessenger/backend/internal/config"
)

// Service provides authentication business logic.
type Service struct {
	repo  Repository
	audit *audit.Service
	cfg   *config.AuthConfig
}

func NewService(repo Repository, auditSvc *audit.Service, cfg *config.AuthConfig) *Service {
	return &Service{repo: repo, audit: auditSvc, cfg: cfg}
}

// Register creates a new user account and device, issues tokens.
func (s *Service) Register(ctx context.Context, in RegisterInput) (*TokenPair, error) {
	if err := validateRegister(in); err != nil {
		return nil, err
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	normalizedEmail := normalizeEmail(in.Email)
	userID, err := s.repo.CreateUser(ctx, CreateUserInput{
		Email:        normalizedEmail,
		Phone:        in.Phone,
		Username:     in.Username,
		DisplayName:  in.DisplayName,
		PasswordHash: &hash,
	})
	if err != nil {
		return nil, err
	}

	deviceID, err := s.repo.CreateDevice(ctx, CreateDeviceInput{
		UserID:          userID,
		DeviceName:      in.DeviceName,
		Platform:        in.Platform,
		DevicePublicKey: in.DevicePublicKey,
	})
	if err != nil {
		return nil, fmt.Errorf("create device: %w", err)
	}

	pair, err := s.createSession(ctx, userID, deviceID, uuid.New(), nil, nil)
	if err != nil {
		return nil, err
	}

	s.audit.Log(ctx, audit.LogInput{
		UserID:    &userID,
		DeviceID:  &deviceID,
		EventType: audit.EventAuthRegister,
	})
	return pair, nil
}

// Login authenticates a user and issues tokens.
func (s *Service) Login(ctx context.Context, in LoginInput) (*TokenPair, error) {
	user, err := s.findUserByIdentity(ctx, in)
	if err != nil {
		s.audit.Log(ctx, audit.LogInput{EventType: audit.EventAuthLoginFailure,
			Metadata: map[string]any{"reason": "user_not_found"}})
		return nil, ErrInvalidCredentials
	}

	if user.AccountStatus != "active" {
		s.audit.Log(ctx, audit.LogInput{UserID: &user.ID, EventType: audit.EventAuthLoginFailure,
			Metadata: map[string]any{"reason": "account_disabled"}})
		return nil, ErrAccountDisabled
	}

	if user.PasswordHash == nil {
		return nil, ErrInvalidCredentials
	}
	ok, err := VerifyPassword(in.Password, *user.PasswordHash)
	if err != nil || !ok {
		s.audit.Log(ctx, audit.LogInput{UserID: &user.ID, EventType: audit.EventAuthLoginFailure,
			Metadata: map[string]any{"reason": "wrong_password"}})
		return nil, ErrInvalidCredentials
	}

	deviceID, err := s.repo.CreateDevice(ctx, CreateDeviceInput{
		UserID:          user.ID,
		DeviceName:      in.DeviceName,
		Platform:        in.Platform,
		DevicePublicKey: in.DevicePublicKey,
	})
	if err != nil {
		return nil, fmt.Errorf("register device on login: %w", err)
	}

	pair, err := s.createSession(ctx, user.ID, deviceID, uuid.New(), in.IPHash, in.UserAgent)
	if err != nil {
		return nil, err
	}

	s.audit.Log(ctx, audit.LogInput{
		UserID:    &user.ID,
		DeviceID:  &deviceID,
		EventType: audit.EventAuthLoginSuccess,
	})
	return pair, nil
}

// Refresh rotates a refresh token, returning new tokens.
func (s *Service) Refresh(ctx context.Context, rawRefreshToken string) (*TokenPair, error) {
	hash := HashRefreshToken(rawRefreshToken)

	session, err := s.repo.FindSessionByTokenHash(ctx, hash)
	if err != nil {
		return nil, ErrTokenInvalid
	}

	// Reuse detection: token hash found but session is already revoked.
	if session.RevokedAt != nil {
		userID := session.UserID
		s.repo.RevokeSessionsByFamily(ctx, session.TokenFamilyID) //nolint:errcheck
		s.audit.Log(ctx, audit.LogInput{
			UserID:    &userID,
			DeviceID:  &session.DeviceID,
			EventType: audit.EventAuthReuseDetected,
		})
		return nil, ErrReuseDetected
	}

	if time.Now().UTC().After(session.ExpiresAt) {
		return nil, ErrTokenExpired
	}

	// Revoke old session, create new one in same family.
	if err := s.repo.RevokeSession(ctx, session.ID); err != nil {
		return nil, fmt.Errorf("revoke old session: %w", err)
	}

	pair, err := s.createSession(ctx, session.UserID, session.DeviceID, session.TokenFamilyID, nil, nil)
	if err != nil {
		return nil, err
	}
	return pair, nil
}

// Logout revokes a single session.
func (s *Service) Logout(ctx context.Context, actor Actor) error {
	if err := s.repo.RevokeSession(ctx, actor.SessionID); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	s.audit.Log(ctx, audit.LogInput{
		UserID:    &actor.UserID,
		DeviceID:  &actor.DeviceID,
		EventType: audit.EventAuthLogout,
	})
	return nil
}

// LogoutAll revokes all sessions for the actor's user.
func (s *Service) LogoutAll(ctx context.Context, actor Actor) error {
	if err := s.repo.RevokeAllUserSessions(ctx, actor.UserID); err != nil {
		return fmt.Errorf("revoke all sessions: %w", err)
	}
	s.audit.Log(ctx, audit.LogInput{
		UserID:    &actor.UserID,
		DeviceID:  &actor.DeviceID,
		EventType: audit.EventAuthLogoutAll,
	})
	return nil
}

// ── internal helpers ──────────────────────────────────────────────────────────

func (s *Service) createSession(
	ctx context.Context,
	userID, deviceID, familyID uuid.UUID,
	ipHash, userAgent *string,
) (*TokenPair, error) {
	raw, hashed, err := GenerateRefreshToken()
	if err != nil {
		return nil, err
	}
	expiresAt := time.Now().UTC().Add(s.cfg.RefreshTokenTTL)

	sessionID, err := s.repo.CreateSession(ctx, CreateSessionInput{
		UserID:           userID,
		DeviceID:         deviceID,
		RefreshTokenHash: hashed,
		TokenFamilyID:    familyID,
		ExpiresAt:        expiresAt,
		IPHash:           ipHash,
		UserAgent:        userAgent,
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	accessToken, err := IssueAccessToken(s.cfg, userID, deviceID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("issue access token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: raw,
		ExpiresIn:    int64(s.cfg.AccessTokenTTL.Seconds()),
		UserID:       userID,
		DeviceID:     deviceID,
		SessionID:    sessionID,
	}, nil
}

func (s *Service) findUserByIdentity(ctx context.Context, in LoginInput) (*UserRow, error) {
	if in.Email != nil {
		return s.repo.FindUserByEmail(ctx, *in.Email)
	}
	if in.Phone != nil {
		return s.repo.FindUserByPhone(ctx, *in.Phone)
	}
	if in.Username != nil {
		return s.repo.FindUserByUsername(ctx, *in.Username)
	}
	return nil, ErrValidation
}

func validateRegister(in RegisterInput) error {
	if in.Email == nil && in.Phone == nil && in.Username == nil {
		return fmt.Errorf("%w: at least one identity (email, phone, or username) is required", ErrValidation)
	}
	if strings.TrimSpace(in.Password) == "" || len(in.Password) < 8 {
		return fmt.Errorf("%w: password must be at least 8 characters", ErrValidation)
	}
	if strings.TrimSpace(in.DisplayName) == "" {
		return fmt.Errorf("%w: display_name is required", ErrValidation)
	}
	if strings.TrimSpace(in.DeviceName) == "" {
		return fmt.Errorf("%w: device_name is required", ErrValidation)
	}
	validPlatforms := map[string]bool{"android": true, "ios": true, "web": true, "desktop": true, "other": true}
	if !validPlatforms[in.Platform] {
		return fmt.Errorf("%w: platform must be one of android, ios, web, desktop, other", ErrValidation)
	}
	if strings.TrimSpace(in.DevicePublicKey) == "" {
		return fmt.Errorf("%w: device_public_key is required", ErrValidation)
	}
	return nil
}

func normalizeEmail(email *string) *string {
	if email == nil {
		return nil
	}
	lower := strings.ToLower(strings.TrimSpace(*email))
	return &lower
}
