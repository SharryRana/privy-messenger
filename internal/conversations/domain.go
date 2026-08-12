package conversations

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Conversation represents a chat thread.
type Conversation struct {
	ID            uuid.UUID
	Type          string
	CreatedBy     uuid.UUID
	CreatedAt     time.Time
	UpdatedAt     time.Time
	LastMessageAt *time.Time
}

// Member is a participant in a conversation.
type Member struct {
	ConversationID    uuid.UUID
	UserID            uuid.UUID
	JoinedAt          time.Time
	LeftAt            *time.Time
	LastReadMessageID *uuid.UUID
	LastReadAt        *time.Time
	ArchivedAt        *time.Time
	MutedUntil        *time.Time
}

var (
	ErrNotFound         = errors.New("conversation not found")
	ErrNotMember        = errors.New("not a conversation member")
	ErrBlocked          = errors.New("blocked")
	ErrSelfConversation = errors.New("cannot create conversation with yourself")
)

// canonicalKey derives a deterministic key for a direct conversation pair.
func canonicalKey(a, b uuid.UUID) string {
	aStr, bStr := a.String(), b.String()
	if aStr < bStr {
		return aStr + ":" + bStr
	}
	return bStr + ":" + aStr
}

// Service provides conversation management.
type Service struct{ repo *PostgresRepository }

func NewService(repo *PostgresRepository) *Service { return &Service{repo: repo} }

// CreateDirect creates or returns the existing direct conversation between two users.
func (s *Service) CreateDirect(ctx context.Context, createdBy, participantID uuid.UUID) (*Conversation, error) {
	if createdBy == participantID {
		return nil, ErrSelfConversation
	}
	key := canonicalKey(createdBy, participantID)
	return s.repo.CreateOrGetDirect(ctx, createdBy, participantID, key)
}

func (s *Service) Get(ctx context.Context, conversationID, userID uuid.UUID) (*Conversation, error) {
	if err := s.repo.AssertMember(ctx, conversationID, userID); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, conversationID)
}

func (s *Service) List(ctx context.Context, userID uuid.UUID) ([]Conversation, error) {
	return s.repo.ListForUser(ctx, userID)
}

func (s *Service) IsMember(ctx context.Context, conversationID, userID uuid.UUID) bool {
	return s.repo.AssertMember(ctx, conversationID, userID) == nil
}

// UpdateMember sets mute/archive state for the requesting user's membership row.
func (s *Service) UpdateMember(ctx context.Context, convID, userID uuid.UUID, mutedUntil *string, archived *bool) error {
	if err := s.repo.AssertMember(ctx, convID, userID); err != nil {
		return err
	}
	return s.repo.UpdateMemberSettings(ctx, convID, userID, mutedUntil, archived)
}

// PostgresRepository is the PostgreSQL implementation for conversations.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

// CreateOrGetDirect atomically creates a direct conversation or returns the existing one.
// The UNIQUE constraint on canonical_participant_key prevents races.
func (r *PostgresRepository) CreateOrGetDirect(ctx context.Context, createdBy, participantID uuid.UUID, key string) (*Conversation, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var conv Conversation
	err = tx.QueryRow(ctx, `
		INSERT INTO conversations (type, created_by, canonical_participant_key)
		VALUES ('direct', $1, $2)
		ON CONFLICT (canonical_participant_key) DO NOTHING
		RETURNING id, type, created_by, created_at, updated_at, last_message_at`,
		createdBy, key,
	).Scan(&conv.ID, &conv.Type, &conv.CreatedBy, &conv.CreatedAt, &conv.UpdatedAt, &conv.LastMessageAt)

	if errors.Is(err, pgx.ErrNoRows) {
		// Conversation already existed — fetch it.
		err = tx.QueryRow(ctx,
			`SELECT id, type, created_by, created_at, updated_at, last_message_at
			 FROM conversations WHERE canonical_participant_key = $1`, key,
		).Scan(&conv.ID, &conv.Type, &conv.CreatedBy, &conv.CreatedAt, &conv.UpdatedAt, &conv.LastMessageAt)
		if err != nil {
			return nil, fmt.Errorf("fetch existing conversation: %w", err)
		}
		_ = tx.Commit(ctx)
		return &conv, nil
	}
	if err != nil {
		return nil, fmt.Errorf("insert conversation: %w", err)
	}

	// Add both members.
	for _, uid := range []uuid.UUID{createdBy, participantID} {
		if _, err := tx.Exec(ctx,
			`INSERT INTO conversation_members (conversation_id, user_id) VALUES ($1, $2)
			 ON CONFLICT DO NOTHING`, conv.ID, uid,
		); err != nil {
			return nil, fmt.Errorf("add member %s: %w", uid, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}
	return &conv, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Conversation, error) {
	conv := &Conversation{}
	err := r.db.QueryRow(ctx, `
		SELECT id, type, created_by, created_at, updated_at, last_message_at
		FROM conversations WHERE id = $1`, id,
	).Scan(&conv.ID, &conv.Type, &conv.CreatedBy, &conv.CreatedAt, &conv.UpdatedAt, &conv.LastMessageAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get conversation: %w", err)
	}
	return conv, nil
}

func (r *PostgresRepository) ListForUser(ctx context.Context, userID uuid.UUID) ([]Conversation, error) {
	rows, err := r.db.Query(ctx, `
		SELECT c.id, c.type, c.created_by, c.created_at, c.updated_at, c.last_message_at
		FROM conversations c
		JOIN conversation_members cm ON cm.conversation_id = c.id
		WHERE cm.user_id = $1 AND cm.left_at IS NULL
		ORDER BY COALESCE(c.last_message_at, c.created_at) DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("list conversations: %w", err)
	}
	defer rows.Close()

	var convs []Conversation
	for rows.Next() {
		var c Conversation
		if err := rows.Scan(&c.ID, &c.Type, &c.CreatedBy, &c.CreatedAt, &c.UpdatedAt, &c.LastMessageAt); err != nil {
			return nil, fmt.Errorf("scan conversation: %w", err)
		}
		convs = append(convs, c)
	}
	return convs, rows.Err()
}

func (r *PostgresRepository) AssertMember(ctx context.Context, conversationID, userID uuid.UUID) error {
	var exists bool
	err := r.db.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1 FROM conversation_members
			WHERE conversation_id = $1 AND user_id = $2 AND left_at IS NULL
		)`, conversationID, userID,
	).Scan(&exists)
	if err != nil {
		return fmt.Errorf("check membership: %w", err)
	}
	if !exists {
		return ErrNotMember
	}
	return nil
}

// UpdateMemberSettings updates mute_until and archived_at for a membership row.
func (r *PostgresRepository) UpdateMemberSettings(ctx context.Context, convID, userID uuid.UUID, mutedUntil *string, archived *bool) error {
	if mutedUntil != nil {
		if *mutedUntil == "" {
			// empty string = unmute
			if _, err := r.db.Exec(ctx,
				`UPDATE conversation_members SET muted_until = NULL WHERE conversation_id=$1 AND user_id=$2`,
				convID, userID); err != nil {
				return fmt.Errorf("unmute: %w", err)
			}
		} else {
			if _, err := r.db.Exec(ctx,
				`UPDATE conversation_members SET muted_until = $1::timestamptz WHERE conversation_id=$2 AND user_id=$3`,
				*mutedUntil, convID, userID); err != nil {
				return fmt.Errorf("mute: %w", err)
			}
		}
	}
	if archived != nil {
		val := "NULL"
		if *archived {
			val = "NOW()"
		}
		if _, err := r.db.Exec(ctx,
			`UPDATE conversation_members SET archived_at = `+val+` WHERE conversation_id=$1 AND user_id=$2`,
			convID, userID); err != nil {
			return fmt.Errorf("archive: %w", err)
		}
	}
	return nil
}
