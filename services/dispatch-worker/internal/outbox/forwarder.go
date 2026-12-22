package outbox

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Forwarder struct {
	Pool      *pgxpool.Pool
	Publisher message.Publisher
	Logger    *slog.Logger
}

func (f *Forwarder) Run(ctx context.Context) {
	for ctx.Err() == nil {
		sent, err := f.publishNext(ctx)
		if err != nil && ctx.Err() == nil {
			f.Logger.Warn("forward outbox event", "error", err)
		}
		if sent && err == nil {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

func (f *Forwarder) publishNext(ctx context.Context) (bool, error) {
	tx, err := f.Pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := tx.Rollback(rollbackCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			f.Logger.Warn("rollback outbox transaction", "error", err)
		}
	}()
	var id, eventType string
	var payload []byte
	var traceID *string
	err = tx.QueryRow(ctx, `SELECT id::text, event_type, payload, trace_id FROM outbox_events
  WHERE published_at IS NULL ORDER BY created_at, id FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&id, &eventType, &payload, &traceID)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	msg := message.NewMessage(id, payload)
	msg.SetContext(ctx)
	msg.Metadata.Set("event_type", eventType)
	if traceID != nil {
		msg.Metadata.Set("x-trace-id", *traceID)
	}
	if err := f.Publisher.Publish(eventType, msg); err != nil {
		return false, fmt.Errorf("publish event %s: %w", id, err)
	}
	if _, err := tx.Exec(ctx, "UPDATE outbox_events SET published_at = now() WHERE id = $1", id); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}
