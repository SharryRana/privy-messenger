package audit

import (
	"time"

	"github.com/google/uuid"
)

// EventType mirrors the event_type column in audit_events.
type EventType string

const (
	EventAuthLoginSuccess  EventType = "auth.login_success"
	EventAuthLoginFailure  EventType = "auth.login_failure"
	EventAuthRegister      EventType = "auth.register"
	EventAuthLogout        EventType = "auth.logout"
	EventAuthLogoutAll     EventType = "auth.logout_all"
	EventAuthReuseDetected EventType = "auth.refresh_reuse_detected"
	EventDeviceRegistered  EventType = "device.registered"
	EventDeviceRevoked     EventType = "device.revoked"
	EventPasswordChanged   EventType = "password.changed"
	EventUserBlocked       EventType = "user.blocked"
	EventUserUnblocked     EventType = "user.unblocked"
	EventAccountDisabled   EventType = "account.disabled"
	EventAccountDeleted    EventType = "account.deleted"
	EventSessionRevoked    EventType = "session.revoked"
	EventSessionAllRevoked EventType = "session.all_revoked"
)

// Event is a single auditable security action.
type Event struct {
	ID         uuid.UUID
	UserID     *uuid.UUID
	DeviceID   *uuid.UUID
	EventType  EventType
	TargetType *string
	TargetID   *uuid.UUID
	Metadata   map[string]any
	CreatedAt  time.Time
}

// LogInput is the payload for logging a new event.
type LogInput struct {
	UserID     *uuid.UUID
	DeviceID   *uuid.UUID
	EventType  EventType
	TargetType *string
	TargetID   *uuid.UUID
	Metadata   map[string]any
}
