package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client redis.UniversalClient
}

func NewRedisCache(client redis.UniversalClient) (*RedisCache, error) {
	if client == nil {
		return nil, errors.New("redis client is required")
	}
	return &RedisCache{client: client}, nil
}

func (c *RedisCache) Get(ctx context.Context, id uuid.UUID) (Notification, error) {
	value, err := c.client.Get(ctx, cacheKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return Notification{}, ErrCacheMiss
	}
	if err != nil {
		return Notification{}, fmt.Errorf("read notification from Redis: %w", err)
	}

	var notification Notification
	if err := json.Unmarshal(value, &notification); err != nil {
		return Notification{}, fmt.Errorf("decode cached notification: %w", err)
	}
	if notification.ID != id {
		return Notification{}, errors.New("cached notification ID does not match its Redis key")
	}
	return notification, nil
}

func (c *RedisCache) Set(ctx context.Context, value Notification, ttl time.Duration) error {
	if ttl <= 0 {
		return errors.New("cache TTL must be positive")
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode notification for Redis: %w", err)
	}
	if err := c.client.Set(ctx, cacheKey(value.ID), encoded, ttl).Err(); err != nil {
		return fmt.Errorf("cache notification in Redis: %w", err)
	}
	return nil
}

func cacheKey(id uuid.UUID) string {
	return "notifications:" + id.String()
}
