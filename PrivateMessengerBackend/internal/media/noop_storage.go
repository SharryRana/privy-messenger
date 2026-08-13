package media

import (
	"context"
	"fmt"
	"time"
)

// NoopStorageAdapter is a no-op adapter used in development when S3 is not configured.
// Returns placeholder URLs so the server starts without object storage credentials.
type NoopStorageAdapter struct{}

func NewNoopStorageAdapter() *NoopStorageAdapter { return &NoopStorageAdapter{} }

func (n *NoopStorageAdapter) PresignedUpload(_ context.Context, key string, _ time.Duration) (string, error) {
	return fmt.Sprintf("http://localhost:9000/privatemessenger/%s", key), nil
}

func (n *NoopStorageAdapter) PresignedDownload(_ context.Context, key string, _ time.Duration) (string, error) {
	return fmt.Sprintf("http://localhost:9000/privatemessenger/%s", key), nil
}

func (n *NoopStorageAdapter) Delete(_ context.Context, _ string) error { return nil }
