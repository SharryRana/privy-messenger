package outbox

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// EventType identifies the outbox job category.
type EventType string

const (
	EventPushNotify EventType = "push.notify"
)

// Event is a pending background job.
type Event struct {
	ID           uuid.UUID
	EventType    EventType
	Payload      json.RawMessage
	AttemptCount int
	NextAttempt  time.Time
	LastError    *string
}

const maxAttempts = 5

// Repository manages outbox event persistence.
type Repository struct{ db *pgxpool.Pool }

func NewRepository(db *pgxpool.Pool) *Repository { return &Repository{db: db} }

// Insert atomically writes an outbox event inside the caller's transaction.
func (r *Repository) Insert(ctx context.Context, eventType EventType, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal outbox payload: %w", err)
	}
	_, err = r.db.Exec(ctx, `
		INSERT INTO outbox_events (event_type, payload)
		VALUES ($1, $2)`, eventType, raw)
	return err
}

// Claim fetches up to n ready events, locking them for processing.
func (r *Repository) Claim(ctx context.Context, n int) ([]Event, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, event_type, payload, attempt_count, next_attempt, last_error
		FROM outbox_events
		WHERE completed_at IS NULL
		  AND next_attempt  <= NOW()
		  AND attempt_count  < $1
		ORDER BY next_attempt
		LIMIT $2
		FOR UPDATE SKIP LOCKED`,
		maxAttempts, n,
	)
	if err != nil {
		return nil, fmt.Errorf("claim outbox events: %w", err)
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var e Event
		if err := rows.Scan(&e.ID, &e.EventType, &e.Payload,
			&e.AttemptCount, &e.NextAttempt, &e.LastError); err != nil {
			return nil, fmt.Errorf("scan outbox event: %w", err)
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// Complete marks an event as done.
func (r *Repository) Complete(ctx context.Context, id uuid.UUID) error {
	_, err := r.db.Exec(ctx,
		`UPDATE outbox_events SET completed_at = NOW() WHERE id = $1`, id)
	return err
}

// Retry schedules the next retry with exponential backoff.
func (r *Repository) Retry(ctx context.Context, id uuid.UUID, reason string) error {
	_, err := r.db.Exec(ctx, `
		UPDATE outbox_events SET
		  attempt_count = attempt_count + 1,
		  last_error    = $1,
		  next_attempt  = NOW() + (power(2, attempt_count) * INTERVAL '10 seconds')
		WHERE id = $2`, reason, id)
	return err
}

// Worker polls the outbox table and dispatches events to registered handlers.
type Worker struct {
	repo     *Repository
	handlers map[EventType]HandlerFunc
	logger   *slog.Logger
	interval time.Duration
}

// HandlerFunc processes a single outbox event payload.
type HandlerFunc func(ctx context.Context, payload json.RawMessage) error

func NewWorker(repo *Repository, logger *slog.Logger) *Worker {
	return &Worker{
		repo:     repo,
		handlers: make(map[EventType]HandlerFunc),
		logger:   logger,
		interval: 5 * time.Second,
	}
}

// Register binds an event type to a handler.
func (w *Worker) Register(eventType EventType, fn HandlerFunc) {
	w.handlers[eventType] = fn
}

// Run polls until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) {
	w.logger.Info("outbox worker started", "poll_interval", w.interval)
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.logger.Info("outbox worker stopped")
			return
		case <-ticker.C:
			w.poll(ctx)
		}
	}
}

func (w *Worker) poll(ctx context.Context) {
	events, err := w.repo.Claim(ctx, 20)
	if err != nil {
		w.logger.Error("outbox: claim failed", "error", err)
		return
	}

	for _, e := range events {
		handler, ok := w.handlers[e.EventType]
		if !ok {
			w.logger.Warn("outbox: no handler for event type", "event_type", e.EventType)
			_ = w.repo.Complete(ctx, e.ID)
			continue
		}

		if err := handler(ctx, e.Payload); err != nil {
			w.logger.Warn("outbox: handler failed",
				"event_id", e.ID, "event_type", e.EventType,
				"attempt", e.AttemptCount+1, "error", err)
			_ = w.repo.Retry(ctx, e.ID, err.Error())
		} else {
			_ = w.repo.Complete(ctx, e.ID)
		}
	}
}
