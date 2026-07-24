package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/bdex0ted/kant/internal/config"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// Client wraps go-redis client with typed JSON caching operations.
type Client struct {
	rdb    *redis.Client
	logger *zap.Logger
}

// NewRedisClient creates and validates a Redis connection.
func NewRedisClient(ctx context.Context, cfg config.RedisConfig, logger *zap.Logger) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
		DB:       cfg.DB,
	})

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping failed: %w", err)
	}

	logger.Info("Redis client connected successfully", zap.String("addr", cfg.Addr), zap.Int("db", cfg.DB))

	return &Client{
		rdb:    rdb,
		logger: logger,
	}, nil
}

// Set serializes a value to JSON and stores it in Redis with a TTL.
func (c *Client) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("redis.Set marshal error: %w", err)
	}

	if err := c.rdb.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("redis.Set failed for key %s: %w", key, err)
	}
	return nil
}

// Get retrieves a key from Redis and unmarshals it into target.
func (c *Client) Get(ctx context.Context, key string, target interface{}) (bool, error) {
	data, err := c.rdb.Get(ctx, key).Bytes()
	if err != nil {
		if err == redis.Nil {
			return false, nil // Cache miss
		}
		return false, fmt.Errorf("redis.Get failed for key %s: %w", key, err)
	}

	if err := json.Unmarshal(data, target); err != nil {
		return false, fmt.Errorf("redis.Get unmarshal error: %w", err)
	}

	return true, nil // Cache hit
}

// Delete removes one or more keys from Redis.
func (c *Client) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	if err := c.rdb.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("redis.Delete failed: %w", err)
	}
	return nil
}

// GetOrSet attempts to get a value from cache; if absent, calls fetchFn, caches the result, and returns it.
func (c *Client) GetOrSet(ctx context.Context, key string, target interface{}, ttl time.Duration, fetchFn func() (interface{}, error)) error {
	found, err := c.Get(ctx, key, target)
	if err != nil {
		c.logger.Warn("Redis cache read failed, falling back to fetch function", zap.String("key", key), zap.Error(err))
	} else if found {
		return nil
	}

	val, err := fetchFn()
	if err != nil {
		return err
	}

	if cacheErr := c.Set(ctx, key, val, ttl); cacheErr != nil {
		c.logger.Warn("Failed to set Redis cache key", zap.String("key", key), zap.Error(cacheErr))
	}

	// Re-marshal value into target so caller gets populated struct
	data, _ := json.Marshal(val)
	_ = json.Unmarshal(data, target)
	return nil
}

// Close closes the underlying Redis client connection.
func (c *Client) Close() error {
	c.logger.Info("Closing Redis client")
	return c.rdb.Close()
}
