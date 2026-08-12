package messages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/privatemessenger/backend/internal/auth"
	"github.com/privatemessenger/backend/internal/conversations"
)

// Message is a persisted chat message.
type Message struct {
	ID                uuid.UUID
	ClientMessageID   uuid.UUID
	ConversationID    uuid.UUID
	SenderUserID      uuid.UUID
	SenderDeviceID    uuid.UUID
	MessageType       string
	Ciphertext        string
	EncryptionVersion int
	ReplyToMessageID  *uuid.UUID
	CreatedAt         time.Time
	ServerReceivedAt  time.Time
	EditedAt          *time.Time
	DeletedAt         *time.Time
	// MemberIDs is populated after Send for fanout — not stored in DB.
	MemberIDs []uuid.UUID
}

// SendInput is the payload for sending a message (shared by REST and WS).
type SendInput struct {
	ClientMessageID string
	ConversationID  string
	MessageType     string
	Ciphertext      string
	EncryptionVer   int
	EnvelopeMeta    json.RawMessage
	ReplyToID       *string
}

// PageRequest defines cursor-based pagination parameters.
type PageRequest struct {
	Before *string // opaque cursor
	Limit  int
}

// Page is a paginated message list.
type Page struct {
	Messages   []*Message
	NextCursor *string
	HasMore    bool
}

var (
	ErrNotFound    = errors.New("message not found")
	ErrForbidden   = errors.New("forbidden")
	ErrInvalid     = errors.New("invalid message")
	ErrNotEditable = errors.New("message not editable")
)

// ErrCode maps a domain error to a stable API error code string.
func ErrCode(err error) string {
	switch {
	case errors.Is(err, ErrNotFound):
		return "message_not_found"
	case errors.Is(err, ErrForbidden):
		return "forbidden"
	case errors.Is(err, conversations.ErrNotMember):
		return "not_conversation_member"
	case errors.Is(err, ErrInvalid):
		return "invalid_request"
	case errors.Is(err, ErrNotEditable):
		return "message_not_editable"
	default:
		return "internal_error"
	}
}

// Service is the transport-neutral message service (shared by REST and WebSocket).
type Service struct {
	repo     *PostgresRepository
	convRepo *conversations.PostgresRepository
}

func NewService(repo *PostgresRepository, convRepo *conversations.PostgresRepository) *Service {
	return &Service{repo: repo, convRepo: convRepo}
}

// Send persists a message idempotently and returns it with the conversation member list.
func (s *Service) Send(ctx context.Context, actor auth.Actor, in SendInput) (*Message, error) {
	convID, err := uuid.Parse(in.ConversationID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid conversation_id", ErrInvalid)
	}
	clientMsgID, err := uuid.Parse(in.ClientMessageID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid client_message_id", ErrInvalid)
	}

	if err := s.convRepo.AssertMember(ctx, convID, actor.UserID); err != nil {
		return nil, fmt.Errorf("%w", conversations.ErrNotMember)
	}

	if !isValidMessageType(in.MessageType) {
		return nil, fmt.Errorf("%w: unsupported message_type %q", ErrInvalid, in.MessageType)
	}

	var replyToID *uuid.UUID
	if in.ReplyToID != nil {
		parsed, err := uuid.Parse(*in.ReplyToID)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid reply_to_message_id", ErrInvalid)
		}
		// Verify reply target is in the same conversation.
		if err := s.repo.AssertSameConversation(ctx, parsed, convID); err != nil {
			return nil, fmt.Errorf("%w: reply_to_message_id not in conversation", ErrInvalid)
		}
		replyToID = &parsed
	}

	envelopeMeta := in.EnvelopeMeta
	if len(envelopeMeta) == 0 {
		envelopeMeta = json.RawMessage("{}")
	}

	msg, err := s.repo.Insert(ctx, InsertInput{
		ClientMessageID:   clientMsgID,
		ConversationID:    convID,
		SenderUserID:      actor.UserID,
		SenderDeviceID:    actor.DeviceID,
		MessageType:       in.MessageType,
		Ciphertext:        in.Ciphertext,
		EncryptionVersion: in.EncryptionVer,
		EnvelopeMeta:      envelopeMeta,
		ReplyToMessageID:  replyToID,
	})
	if err != nil {
		return nil, err
	}

	memberIDs, _ := s.repo.GetMemberIDs(ctx, convID)
	msg.MemberIDs = memberIDs

	return msg, nil
}

// List returns cursor-paginated messages for a conversation.
func (s *Service) List(ctx context.Context, actor auth.Actor, convID uuid.UUID, page PageRequest) (*Page, error) {
	if err := s.convRepo.AssertMember(ctx, convID, actor.UserID); err != nil {
		return nil, ErrForbidden
	}
	return s.repo.List(ctx, convID, page)
}

// MarkDelivered records a delivered receipt and returns member IDs + sender ID for fanout.
func (s *Service) MarkDelivered(ctx context.Context, actor auth.Actor, msgIDStr, convIDStr string) ([]uuid.UUID, uuid.UUID, error) {
	msgID, err := uuid.Parse(msgIDStr)
	if err != nil {
		return nil, uuid.Nil, ErrInvalid
	}
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return nil, uuid.Nil, ErrInvalid
	}
	if err := s.convRepo.AssertMember(ctx, convID, actor.UserID); err != nil {
		return nil, uuid.Nil, ErrForbidden
	}
	senderID, err := s.repo.InsertReceipt(ctx, msgID, actor.UserID, actor.DeviceID, "delivered")
	if err != nil {
		return nil, uuid.Nil, err
	}
	memberIDs, _ := s.repo.GetMemberIDs(ctx, convID)
	return memberIDs, senderID, nil
}

// MarkRead updates the read cursor and returns member IDs for fanout.
func (s *Service) MarkRead(ctx context.Context, actor auth.Actor, convIDStr, upToMsgIDStr string) ([]uuid.UUID, error) {
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return nil, ErrInvalid
	}
	upToMsgID, err := uuid.Parse(upToMsgIDStr)
	if err != nil {
		return nil, ErrInvalid
	}
	if err := s.convRepo.AssertMember(ctx, convID, actor.UserID); err != nil {
		return nil, ErrForbidden
	}
	if err := s.repo.UpdateReadCursor(ctx, convID, actor.UserID, upToMsgID); err != nil {
		return nil, err
	}
	memberIDs, _ := s.repo.GetMemberIDs(ctx, convID)
	return memberIDs, nil
}

// Edit updates a message's ciphertext (sender only). Returns updated message and member IDs.
func (s *Service) Edit(ctx context.Context, actor auth.Actor, msgIDStr, newCiphertext string, encVer int) (*Message, []uuid.UUID, error) {
	msgID, err := uuid.Parse(msgIDStr)
	if err != nil {
		return nil, nil, ErrInvalid
	}
	msg, err := s.repo.GetByID(ctx, msgID)
	if err != nil {
		return nil, nil, err
	}
	if msg.SenderUserID != actor.UserID {
		return nil, nil, fmt.Errorf("%w: only the sender can edit a message", ErrForbidden)
	}
	if msg.DeletedAt != nil {
		return nil, nil, fmt.Errorf("%w: deleted messages cannot be edited", ErrNotEditable)
	}
	updated, err := s.repo.UpdateCiphertext(ctx, msgID, newCiphertext, encVer)
	if err != nil {
		return nil, nil, err
	}
	memberIDs, _ := s.repo.GetMemberIDs(ctx, msg.ConversationID)
	return updated, memberIDs, nil
}

// Delete tombstones a message (sender only, delete_for_everyone).
func (s *Service) Delete(ctx context.Context, actor auth.Actor, msgIDStr string) (uuid.UUID, []uuid.UUID, error) {
	msgID, err := uuid.Parse(msgIDStr)
	if err != nil {
		return uuid.Nil, nil, ErrInvalid
	}
	msg, err := s.repo.GetByID(ctx, msgID)
	if err != nil {
		return uuid.Nil, nil, err
	}
	if msg.SenderUserID != actor.UserID {
		return uuid.Nil, nil, fmt.Errorf("%w: only the sender can delete a message", ErrForbidden)
	}
	if err := s.repo.Tombstone(ctx, msgID); err != nil {
		return uuid.Nil, nil, err
	}
	memberIDs, _ := s.repo.GetMemberIDs(ctx, msg.ConversationID)
	return msg.ConversationID, memberIDs, nil
}

// SyncMissed returns messages after a cursor (for reconnect sync).
func (s *Service) SyncMissed(ctx context.Context, actor auth.Actor, convIDStr, afterMsgIDStr string, limit int) ([]*Message, error) {
	convID, err := uuid.Parse(convIDStr)
	if err != nil {
		return nil, ErrInvalid
	}
	if err := s.convRepo.AssertMember(ctx, convID, actor.UserID); err != nil {
		return nil, ErrForbidden
	}
	return s.repo.ListAfter(ctx, convID, afterMsgIDStr, limit)
}

var validMessageTypes = map[string]bool{
	"text": true, "image": true, "video": true,
	"audio": true, "voice": true, "file": true, "system": true,
}

func isValidMessageType(t string) bool { return validMessageTypes[t] }

// InsertInput carries all fields for a new message row.
type InsertInput struct {
	ClientMessageID   uuid.UUID
	ConversationID    uuid.UUID
	SenderUserID      uuid.UUID
	SenderDeviceID    uuid.UUID
	MessageType       string
	Ciphertext        string
	EncryptionVersion int
	EnvelopeMeta      json.RawMessage
	ReplyToMessageID  *uuid.UUID
}

// PostgresRepository is the PostgreSQL implementation for messages.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// Insert persists a message idempotently. On duplicate (sender_device_id, client_message_id),
// returns the existing message without error.
func (r *PostgresRepository) Insert(ctx context.Context, in InsertInput) (*Message, error) {
	msg := &Message{}
	err := r.db.QueryRow(ctx, `
		INSERT INTO messages
		  (client_message_id, conversation_id, sender_user_id, sender_device_id,
		   message_type, ciphertext, encryption_version, envelope_metadata, reply_to_message_id)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
		ON CONFLICT (sender_device_id, client_message_id) DO NOTHING
		RETURNING id, client_message_id, conversation_id, sender_user_id, sender_device_id,
		          message_type, ciphertext, encryption_version, reply_to_message_id,
		          created_at, server_received_at, edited_at, deleted_at`,
		in.ClientMessageID, in.ConversationID, in.SenderUserID, in.SenderDeviceID,
		in.MessageType, in.Ciphertext, in.EncryptionVersion, in.EnvelopeMeta, in.ReplyToMessageID,
	).Scan(&msg.ID, &msg.ClientMessageID, &msg.ConversationID,
		&msg.SenderUserID, &msg.SenderDeviceID, &msg.MessageType,
		&msg.Ciphertext, &msg.EncryptionVersion, &msg.ReplyToMessageID,
		&msg.CreatedAt, &msg.ServerReceivedAt, &msg.EditedAt, &msg.DeletedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		// Idempotent duplicate — fetch the existing record.
		return r.findByClientID(ctx, in.SenderDeviceID, in.ClientMessageID)
	}
	if err != nil {
		return nil, fmt.Errorf("insert message: %w", err)
	}

	// Update conversation's last_message_at (best-effort).
	_, _ = r.db.Exec(ctx, `
		UPDATE conversations SET last_message_at = NOW(), updated_at = NOW()
		WHERE id = $1`, in.ConversationID)

	return msg, nil
}

func (r *PostgresRepository) findByClientID(ctx context.Context, deviceID, clientMsgID uuid.UUID) (*Message, error) {
	msg := &Message{}
	err := r.db.QueryRow(ctx, `
		SELECT id, client_message_id, conversation_id, sender_user_id, sender_device_id,
		       message_type, ciphertext, encryption_version, reply_to_message_id,
		       created_at, server_received_at, edited_at, deleted_at
		FROM messages WHERE sender_device_id = $1 AND client_message_id = $2`,
		deviceID, clientMsgID,
	).Scan(&msg.ID, &msg.ClientMessageID, &msg.ConversationID,
		&msg.SenderUserID, &msg.SenderDeviceID, &msg.MessageType,
		&msg.Ciphertext, &msg.EncryptionVersion, &msg.ReplyToMessageID,
		&msg.CreatedAt, &msg.ServerReceivedAt, &msg.EditedAt, &msg.DeletedAt)
	if err != nil {
		return nil, fmt.Errorf("fetch existing message: %w", err)
	}
	return msg, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Message, error) {
	msg := &Message{}
	err := r.db.QueryRow(ctx, `
		SELECT id, client_message_id, conversation_id, sender_user_id, sender_device_id,
		       message_type, ciphertext, encryption_version, reply_to_message_id,
		       created_at, server_received_at, edited_at, deleted_at
		FROM messages WHERE id = $1`, id,
	).Scan(&msg.ID, &msg.ClientMessageID, &msg.ConversationID,
		&msg.SenderUserID, &msg.SenderDeviceID, &msg.MessageType,
		&msg.Ciphertext, &msg.EncryptionVersion, &msg.ReplyToMessageID,
		&msg.CreatedAt, &msg.ServerReceivedAt, &msg.EditedAt, &msg.DeletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get message: %w", err)
	}
	return msg, nil
}

// List returns messages before the cursor, newest first up to limit.
func (r *PostgresRepository) List(ctx context.Context, convID uuid.UUID, page PageRequest) (*Page, error) {
	limit := page.Limit
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var rows interface {
		Next() bool
		Close()
		Err() error
	}
	var err error
	if page.Before == nil {
		rows, err = r.db.Query(ctx, `
			SELECT id, client_message_id, conversation_id, sender_user_id, sender_device_id,
			       message_type, ciphertext, encryption_version, reply_to_message_id,
			       created_at, server_received_at, edited_at, deleted_at
			FROM messages WHERE conversation_id = $1
			ORDER BY server_received_at DESC, id DESC LIMIT $2`,
			convID, limit+1)
	} else {
		rows, err = r.db.Query(ctx, `
			SELECT id, client_message_id, conversation_id, sender_user_id, sender_device_id,
			       message_type, ciphertext, encryption_version, reply_to_message_id,
			       created_at, server_received_at, edited_at, deleted_at
			FROM messages WHERE conversation_id = $1 AND id < $2::uuid
			ORDER BY server_received_at DESC, id DESC LIMIT $3`,
			convID, *page.Before, limit+1)
	}
	if err != nil {
		return nil, fmt.Errorf("list messages: %w", err)
	}

	pgxRows := rows.(pgx.Rows)
	defer pgxRows.Close()

	var msgs []*Message
	for pgxRows.Next() {
		m := &Message{}
		if err := pgxRows.Scan(&m.ID, &m.ClientMessageID, &m.ConversationID,
			&m.SenderUserID, &m.SenderDeviceID, &m.MessageType,
			&m.Ciphertext, &m.EncryptionVersion, &m.ReplyToMessageID,
			&m.CreatedAt, &m.ServerReceivedAt, &m.EditedAt, &m.DeletedAt); err != nil {
			return nil, fmt.Errorf("scan message: %w", err)
		}
		msgs = append(msgs, m)
	}
	if err := pgxRows.Err(); err != nil {
		return nil, err
	}

	hasMore := len(msgs) > limit
	if hasMore {
		msgs = msgs[:limit]
	}
	var nextCursor *string
	if hasMore && len(msgs) > 0 {
		s := msgs[len(msgs)-1].ID.String()
		nextCursor = &s
	}
	return &Page{Messages: msgs, NextCursor: nextCursor, HasMore: hasMore}, nil
}

func (r *PostgresRepository) AssertSameConversation(ctx context.Context, msgID, convID uuid.UUID) error {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(SELECT 1 FROM messages WHERE id = $1 AND conversation_id = $2)`,
		msgID, convID,
	).Scan(&exists)
	if err != nil || !exists {
		return ErrNotFound
	}
	return nil
}

func (r *PostgresRepository) GetMemberIDs(ctx context.Context, convID uuid.UUID) ([]uuid.UUID, error) {
	rows, err := r.db.Query(ctx, `
		SELECT user_id FROM conversation_members
		WHERE conversation_id = $1 AND left_at IS NULL`, convID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []uuid.UUID
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// InsertReceipt persists a delivered/read receipt (idempotent). Returns the sender's user ID.
func (r *PostgresRepository) InsertReceipt(ctx context.Context, msgID, userID, deviceID uuid.UUID, receiptType string) (uuid.UUID, error) {
	_, err := r.db.Exec(ctx, `
		INSERT INTO message_receipts (message_id, user_id, device_id, receipt_type, occurred_at)
		VALUES ($1, $2, $3, $4, NOW())
		ON CONFLICT (message_id, user_id, receipt_type) DO NOTHING`,
		msgID, userID, deviceID, receiptType,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("insert receipt: %w", err)
	}
	var senderID uuid.UUID
	_ = r.db.QueryRow(ctx, `SELECT sender_user_id FROM messages WHERE id = $1`, msgID).Scan(&senderID)
	return senderID, nil
}

// UpdateReadCursor moves the last_read_message_id forward (never backward).
func (r *PostgresRepository) UpdateReadCursor(ctx context.Context, convID, userID, upToMsgID uuid.UUID) error {
	_, err := r.db.Exec(ctx, `
		UPDATE conversation_members SET
		  last_read_message_id = $1,
		  last_read_at = NOW()
		WHERE conversation_id = $2 AND user_id = $3
		  AND (last_read_message_id IS NULL 
		       OR (SELECT server_received_at FROM messages WHERE id = last_read_message_id)
		           < (SELECT server_received_at FROM messages WHERE id = $1))`,
		upToMsgID, convID, userID,
	)
	return err
}

// UpdateCiphertext edits a message's encrypted content and sets edited_at.
func (r *PostgresRepository) UpdateCiphertext(ctx context.Context, msgID uuid.UUID, ciphertext string, encVer int) (*Message, error) {
	msg := &Message{}
	err := r.db.QueryRow(ctx, `
		UPDATE messages SET
		  ciphertext         = $1,
		  encryption_version = $2,
		  edited_at          = NOW()
		WHERE id = $3 AND deleted_at IS NULL
		RETURNING id, client_message_id, conversation_id, sender_user_id, sender_device_id,
		          message_type, ciphertext, encryption_version, reply_to_message_id,
		          created_at, server_received_at, edited_at, deleted_at`,
		ciphertext, encVer, msgID,
	).Scan(&msg.ID, &msg.ClientMessageID, &msg.ConversationID,
		&msg.SenderUserID, &msg.SenderDeviceID, &msg.MessageType,
		&msg.Ciphertext, &msg.EncryptionVersion, &msg.ReplyToMessageID,
		&msg.CreatedAt, &msg.ServerReceivedAt, &msg.EditedAt, &msg.DeletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("update ciphertext: %w", err)
	}
	return msg, nil
}

// Tombstone soft-deletes a message (delete_for_everyone).
func (r *PostgresRepository) Tombstone(ctx context.Context, msgID uuid.UUID) error {
	tag, err := r.db.Exec(ctx,
		`UPDATE messages SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, msgID)
	if err != nil {
		return fmt.Errorf("tombstone: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListAfter returns messages after afterMsgID for reconnect sync (oldest-first).
func (r *PostgresRepository) ListAfter(ctx context.Context, convID uuid.UUID, afterMsgIDStr string, limit int) ([]*Message, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	var rows pgx.Rows
	var err error
	if afterMsgIDStr == "" {
		rows, err = r.db.Query(ctx, `
			SELECT id, client_message_id, conversation_id, sender_user_id, sender_device_id,
			       message_type, ciphertext, encryption_version, reply_to_message_id,
			       created_at, server_received_at, edited_at, deleted_at
			FROM messages WHERE conversation_id = $1
			ORDER BY server_received_at ASC, id ASC LIMIT $2`,
			convID, limit)
	} else {
		rows, err = r.db.Query(ctx, `
			SELECT id, client_message_id, conversation_id, sender_user_id, sender_device_id,
			       message_type, ciphertext, encryption_version, reply_to_message_id,
			       created_at, server_received_at, edited_at, deleted_at
			FROM messages WHERE conversation_id = $1 AND id > $2::uuid
			ORDER BY server_received_at ASC, id ASC LIMIT $3`,
			convID, afterMsgIDStr, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("list after: %w", err)
	}
	defer rows.Close()

	var msgs []*Message
	for rows.Next() {
		m := &Message{}
		if err := rows.Scan(&m.ID, &m.ClientMessageID, &m.ConversationID,
			&m.SenderUserID, &m.SenderDeviceID, &m.MessageType,
			&m.Ciphertext, &m.EncryptionVersion, &m.ReplyToMessageID,
			&m.CreatedAt, &m.ServerReceivedAt, &m.EditedAt, &m.DeletedAt); err != nil {
			return nil, err
		}
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}
