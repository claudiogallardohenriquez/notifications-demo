package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/notification"
	"github.com/claudiogallardohenriquez/notifications-demo/services/api-gateway/internal/trace"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const notificationCreatedEvent = "notification.created"

type PostgresRepository struct {
	pool         *pgxpool.Pool
	cache        notification.Cache
	cacheTTL     time.Duration
	cacheTimeout time.Duration
	logger       *slog.Logger
}

func NewPostgresRepository(pool *pgxpool.Pool, cache notification.Cache, cacheTTL, cacheTimeout time.Duration, logger *slog.Logger) (*PostgresRepository, error) {
	if pool == nil {
		return nil, errors.New("PostgreSQL pool is required")
	}
	if cacheTTL <= 0 {
		return nil, errors.New("cache TTL must be positive")
	}
	if cacheTimeout <= 0 {
		return nil, errors.New("cache timeout must be positive")
	}
	if logger == nil {
		return nil, errors.New("logger is required")
	}
	return &PostgresRepository{pool: pool, cache: cache, cacheTTL: cacheTTL, cacheTimeout: cacheTimeout, logger: logger}, nil
}

func (r *PostgresRepository) CreateWithOutbox(ctx context.Context, value notification.Notification) (notification.Notification, error) {
	if value.ID == uuid.Nil || value.UserID == uuid.Nil {
		return notification.Notification{}, errors.New("notification ID and user ID are required")
	}
	if value.Status == "" {
		value.Status = "PENDING"
	}
	if value.Metadata == nil {
		value.Metadata = map[string]interface{}{}
	}

	metadataJSON, err := json.Marshal(value.Metadata)
	if err != nil {
		return notification.Notification{}, fmt.Errorf("encode notification metadata: %w", err)
	}

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return notification.Notification{}, fmt.Errorf("begin notification transaction: %w", err)
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := tx.Rollback(rollbackCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			r.logger.Warn("rollback notification transaction", "error", err, "notification_id", value.ID)
		}
	}()

	const insertNotification = `
		INSERT INTO notifications (id, user_id, channel, title, body, metadata, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING created_at`
	if err := tx.QueryRow(ctx, insertNotification,
		value.ID, value.UserID, value.Channel, value.Title, value.Body, string(metadataJSON), value.Status,
	).Scan(&value.CreatedAt); err != nil {
		return notification.Notification{}, fmt.Errorf("insert notification: %w", err)
	}

	eventPayload, err := json.Marshal(value)
	if err != nil {
		return notification.Notification{}, fmt.Errorf("encode notification outbox payload: %w", err)
	}
	const insertOutboxEvent = `
		INSERT INTO outbox_events (aggregate_id, event_type, payload, trace_id)
		VALUES ($1, $2, $3, $4)`
	if _, err := tx.Exec(ctx, insertOutboxEvent,
		value.ID, notificationCreatedEvent, string(eventPayload), trace.IDFromContext(ctx),
	); err != nil {
		return notification.Notification{}, fmt.Errorf("insert notification outbox event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return notification.Notification{}, fmt.Errorf("commit notification transaction: %w", err)
	}
	return value, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id uuid.UUID) (notification.Notification, error) {
	if id == uuid.Nil {
		return notification.Notification{}, errors.New("notification ID is required")
	}

	cacheWritable := r.cache != nil
	if r.cache != nil {
		cacheCtx, cancel := context.WithTimeout(ctx, r.cacheTimeout)
		cached, err := r.cache.Get(cacheCtx, id)
		cancel()
		if err == nil {
			return cached, nil
		}
		if !errors.Is(err, notification.ErrCacheMiss) {
			cacheWritable = false
			if ctx.Err() != nil {
				return notification.Notification{}, ctx.Err()
			}
			r.logger.Warn("notification cache read failed; falling back to PostgreSQL", "error", err, "notification_id", id)
		}
	}

	const selectNotification = `
		SELECT id, user_id, channel, title, body, metadata, status, created_at
		FROM notifications
		WHERE id = $1`
	var value notification.Notification
	var metadataJSON []byte
	err := r.pool.QueryRow(ctx, selectNotification, id).Scan(
		&value.ID, &value.UserID, &value.Channel, &value.Title, &value.Body,
		&metadataJSON, &value.Status, &value.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return notification.Notification{}, fmt.Errorf("%w: %s", notification.ErrNotFound, id)
	}
	if err != nil {
		return notification.Notification{}, fmt.Errorf("query notification: %w", err)
	}
	if err := json.Unmarshal(metadataJSON, &value.Metadata); err != nil {
		return notification.Notification{}, fmt.Errorf("decode notification metadata: %w", err)
	}
	if value.Metadata == nil {
		value.Metadata = map[string]interface{}{}
	}

	if cacheWritable {
		cacheCtx, cancel := context.WithTimeout(ctx, r.cacheTimeout)
		err := r.cache.Set(cacheCtx, value, r.cacheTTL)
		cancel()
		if err != nil {
			r.logger.Warn("notification cache write failed", "error", err, "notification_id", id)
		}
	}
	return value, nil
}
