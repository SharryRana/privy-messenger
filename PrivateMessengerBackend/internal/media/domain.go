// Package media manages encrypted attachment uploads via object storage.
// Media is encrypted by the Flutter client before upload; the server stores
// and serves ciphertext only.
package media

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AttachmentStatus mirrors the upload_status column check constraint.
type AttachmentStatus string

const (
	StatusPending  AttachmentStatus = "pending"
	StatusUploaded AttachmentStatus = "uploaded"
	StatusAttached AttachmentStatus = "attached"
	StatusExpired  AttachmentStatus = "expired"
	StatusDeleted  AttachmentStatus = "deleted"
)

// Attachment represents a single uploaded encrypted file.
type Attachment struct {
	ID               uuid.UUID
	MessageID        *uuid.UUID
	UploaderUserID   uuid.UUID
	ClientUploadID   *uuid.UUID
	StorageKey       string
	EncryptedFileKey *string
	MIMEType         string
	SizeBytes        int64
	SHA256Ciphertext string
	Width            *int
	Height           *int
	DurationMS       *int64
	UploadStatus     AttachmentStatus
	CreatedAt        time.Time
}

// InitiateInput is the payload to start an upload.
type InitiateInput struct {
	UploaderUserID uuid.UUID
	ClientUploadID *uuid.UUID
	MIMEType       string
	SizeBytes      int64
}

var (
	ErrNotFound  = errors.New("attachment not found")
	ErrForbidden = errors.New("forbidden")
	ErrTooLarge  = errors.New("file too large")
)

const maxFileBytes = 100 << 20 // 100 MiB hard limit

// Service manages attachment lifecycle.
type Service struct {
	repo    *PostgresRepository
	storage StorageAdapter
}

func NewService(repo *PostgresRepository, storage StorageAdapter) *Service {
	return &Service{repo: repo, storage: storage}
}

// StorageAdapter abstracts object storage (S3/MinIO).
type StorageAdapter interface {
	// PresignedUpload returns a URL the client can PUT to.
	PresignedUpload(ctx context.Context, key string, ttl time.Duration) (string, error)
	// PresignedDownload returns a short-lived download URL.
	PresignedDownload(ctx context.Context, key string, ttl time.Duration) (string, error)
	// Delete removes an object.
	Delete(ctx context.Context, key string) error
}

// InitiateUpload creates an attachment record and returns a presigned upload URL.
func (s *Service) InitiateUpload(ctx context.Context, in InitiateInput) (*Attachment, string, error) {
	if in.SizeBytes > maxFileBytes {
		return nil, "", ErrTooLarge
	}
	storageKey := fmt.Sprintf("attachments/%s/%s", in.UploaderUserID, uuid.New())
	att, err := s.repo.Create(ctx, in, storageKey)
	if err != nil {
		return nil, "", err
	}
	uploadURL, err := s.storage.PresignedUpload(ctx, storageKey, 15*time.Minute)
	if err != nil {
		return nil, "", fmt.Errorf("presign upload: %w", err)
	}
	return att, uploadURL, nil
}

// ConfirmUpload marks an attachment as uploaded after the client PUT completes.
func (s *Service) ConfirmUpload(ctx context.Context, attachmentID, userID uuid.UUID, sha256 string) (*Attachment, error) {
	return s.repo.UpdateStatus(ctx, attachmentID, userID, StatusUploaded, &sha256)
}

// PresignDownload returns a short-lived download URL.
func (s *Service) PresignDownload(ctx context.Context, attachmentID uuid.UUID) (string, error) {
	att, err := s.repo.GetByID(ctx, attachmentID)
	if err != nil {
		return "", err
	}
	return s.storage.PresignedDownload(ctx, att.StorageKey, 60*time.Minute)
}

// PostgresRepository is the PostgreSQL implementation for attachments.
type PostgresRepository struct{ db *pgxpool.Pool }

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

func (r *PostgresRepository) Create(ctx context.Context, in InitiateInput, storageKey string) (*Attachment, error) {
	att := &Attachment{}
	err := r.db.QueryRow(ctx, `
		INSERT INTO attachments
		  (uploader_user_id, client_upload_id, storage_key, mime_type, size_bytes,
		   sha256_ciphertext, upload_status)
		VALUES ($1,$2,$3,$4,$5,'pending','pending')
		ON CONFLICT (uploader_user_id, client_upload_id) DO NOTHING
		RETURNING id, uploader_user_id, client_upload_id, storage_key, mime_type,
		          size_bytes, sha256_ciphertext, upload_status, created_at`,
		in.UploaderUserID, in.ClientUploadID, storageKey, in.MIMEType, in.SizeBytes,
	).Scan(&att.ID, &att.UploaderUserID, &att.ClientUploadID, &att.StorageKey,
		&att.MIMEType, &att.SizeBytes, &att.SHA256Ciphertext, &att.UploadStatus, &att.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return r.GetByClientID(ctx, in.UploaderUserID, in.ClientUploadID)
	}
	if err != nil {
		return nil, fmt.Errorf("create attachment: %w", err)
	}
	return att, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (*Attachment, error) {
	att := &Attachment{}
	err := r.db.QueryRow(ctx, `
		SELECT id, message_id, uploader_user_id, client_upload_id, storage_key,
		       encrypted_file_key, mime_type, size_bytes, sha256_ciphertext,
		       width, height, duration_ms, upload_status, created_at
		FROM attachments WHERE id = $1`, id,
	).Scan(&att.ID, &att.MessageID, &att.UploaderUserID, &att.ClientUploadID,
		&att.StorageKey, &att.EncryptedFileKey, &att.MIMEType, &att.SizeBytes,
		&att.SHA256Ciphertext, &att.Width, &att.Height, &att.DurationMS,
		&att.UploadStatus, &att.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get attachment: %w", err)
	}
	return att, nil
}

func (r *PostgresRepository) GetByClientID(ctx context.Context, uploaderID uuid.UUID, clientID *uuid.UUID) (*Attachment, error) {
	att := &Attachment{}
	err := r.db.QueryRow(ctx, `
		SELECT id, uploader_user_id, client_upload_id, storage_key, mime_type,
		       size_bytes, sha256_ciphertext, upload_status, created_at
		FROM attachments WHERE uploader_user_id = $1 AND client_upload_id = $2`,
		uploaderID, clientID,
	).Scan(&att.ID, &att.UploaderUserID, &att.ClientUploadID, &att.StorageKey,
		&att.MIMEType, &att.SizeBytes, &att.SHA256Ciphertext, &att.UploadStatus, &att.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return att, err
}

func (r *PostgresRepository) UpdateStatus(ctx context.Context, id, userID uuid.UUID, status AttachmentStatus, sha256 *string) (*Attachment, error) {
	_, err := r.db.Exec(ctx, `
		UPDATE attachments SET upload_status = $1, sha256_ciphertext = COALESCE($2, sha256_ciphertext)
		WHERE id = $3 AND uploader_user_id = $4`,
		status, sha256, id, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("update attachment status: %w", err)
	}
	return r.GetByID(ctx, id)
}
