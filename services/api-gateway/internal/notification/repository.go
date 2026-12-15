package notification

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrCacheMiss = errors.New("notification cache miss")
	ErrNotFound  = errors.New("notification not found")
)

type Repository interface {
	CreateWithOutbox(ctx context.Context, value Notification) (Notification, error)
	GetByID(ctx context.Context, id uuid.UUID) (Notification, error)
}

type Cache interface {
	Get(ctx context.Context, id uuid.UUID) (Notification, error)
	Set(ctx context.Context, value Notification, ttl time.Duration) error
}
