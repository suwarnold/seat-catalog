package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"seat-catalog/internal/config"

	redisclient "github.com/redis/go-redis/v9"
)

// NewClient creates a new Redis client
// Note: Add dependency with: go get github.com/redis/go-redis/v9
func NewClient(cfg *config.RedisConfig) (*redisclient.Client, error) {
	rdb := redisclient.NewClient(&redisclient.Options{
		Addr:         fmt.Sprintf("%s:%s", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return rdb, nil
}

// CloseClient closes the Redis client
func CloseClient(client *redisclient.Client) error {
	if client != nil {
		return client.Close()
	}
	return nil
}

// WithContext executes a function with a context that has timeout
func WithContext(timeout time.Duration, fn func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return fn(ctx)
}

// SetCache sets a value in Redis cache with expiration
// key: Cache key
// value: Value to cache (string)
// expiration: Time until expiration (0 = no expiration)
func SetCache(ctx context.Context, client *redisclient.Client, key string, value string, expiration time.Duration) error {
	if client == nil {
		return fmt.Errorf("redis client is nil")
	}
	return client.Set(ctx, key, value, expiration).Err()
}

// GetCache gets a value from Redis cache by key
// Returns the value and a boolean indicating if the key exists
func GetCache(ctx context.Context, client *redisclient.Client, key string) (string, bool, error) {
	if client == nil {
		return "", false, fmt.Errorf("redis client is nil")
	}

	val, err := client.Get(ctx, key).Result()
	if err == redisclient.Nil {
		return "", false, nil // Key doesn't exist
	}
	if err != nil {
		return "", false, err
	}
	return val, true, nil
}

// DeleteCache deletes a key from Redis cache
func DeleteCache(ctx context.Context, client *redisclient.Client, key string) error {
	if client == nil {
		return fmt.Errorf("redis client is nil")
	}
	return client.Del(ctx, key).Err()
}

// SetCacheJSON sets a JSON-serialized value in Redis cache
// Automatically serializes the value to JSON
func SetCacheJSON(ctx context.Context, client *redisclient.Client, key string, value interface{}, expiration time.Duration) error {
	if client == nil {
		return fmt.Errorf("redis client is nil")
	}

	jsonData, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value to JSON: %w", err)
	}

	return client.Set(ctx, key, jsonData, expiration).Err()
}

// GetCacheJSON gets and deserializes a JSON value from Redis cache
// Automatically deserializes JSON to the provided type
func GetCacheJSON(ctx context.Context, client *redisclient.Client, key string, dest interface{}) (bool, error) {
	if client == nil {
		return false, fmt.Errorf("redis client is nil")
	}

	val, err := client.Get(ctx, key).Result()
	if err == redisclient.Nil {
		return false, nil // Key doesn't exist
	}
	if err != nil {
		return false, err
	}

	if err := json.Unmarshal([]byte(val), dest); err != nil {
		return false, fmt.Errorf("failed to unmarshal JSON: %w", err)
	}

	return true, nil
}

// ExistsCache checks if a key exists in Redis
func ExistsCache(ctx context.Context, client *redisclient.Client, key string) (bool, error) {
	if client == nil {
		return false, fmt.Errorf("redis client is nil")
	}

	count, err := client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// SetCacheWithDefaultExpiration sets a value with default expiration (1 hour)
func SetCacheWithDefaultExpiration(ctx context.Context, client *redisclient.Client, key string, value string) error {
	return SetCache(ctx, client, key, value, time.Hour)
}

// SetCacheJSONWithDefaultExpiration sets a JSON value with default expiration (1 hour)
func SetCacheJSONWithDefaultExpiration(ctx context.Context, client *redisclient.Client, key string, value interface{}) error {
	return SetCacheJSON(ctx, client, key, value, time.Hour)
}
