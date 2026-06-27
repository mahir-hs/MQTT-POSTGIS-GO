package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/yourusername/gps-tracker/internal/models"
)

type Cache interface {
	// Live location caching
	SetLiveLocation(ctx context.Context, deviceID string, location *models.LiveLocation, ttl time.Duration) error
	GetLiveLocation(ctx context.Context, deviceID string) (*models.LiveLocation, error)
	GetAllLiveLocations(ctx context.Context) (map[string]*models.LiveLocation, error)
	DeleteLiveLocation(ctx context.Context, deviceID string) error

	// Session/general caching
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string) (string, error)
	Delete(ctx context.Context, key string) error

	// Health check
	Health(ctx context.Context) error
	Close() error
}

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(conn string) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr: conn,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to redis: %w", err)
	}

	return &RedisCache{client: client}, nil
}

func (c *RedisCache) SetLiveLocation(ctx context.Context, deviceID string, location *models.LiveLocation, ttl time.Duration) error {
	data, err := json.Marshal(location)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("live:location:%s", deviceID)
	return c.client.Set(ctx, key, data, ttl).Err()
}

func (c *RedisCache) GetLiveLocation(ctx context.Context, deviceID string) (*models.LiveLocation, error) {
	key := fmt.Sprintf("live:location:%s", deviceID)
	val, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Not found
		}
		return nil, err
	}

	var location models.LiveLocation
	if err := json.Unmarshal([]byte(val), &location); err != nil {
		return nil, err
	}

	return &location, nil
}

func (c *RedisCache) GetAllLiveLocations(ctx context.Context) (map[string]*models.LiveLocation, error) {
	// TODO: Get all live locations using SCAN pattern
	return make(map[string]*models.LiveLocation), nil
}

func (c *RedisCache) DeleteLiveLocation(ctx context.Context, deviceID string) error {
	key := fmt.Sprintf("live:location:%s", deviceID)
	return c.client.Del(ctx, key).Err()
}

func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key, data, ttl).Err()
}

func (c *RedisCache) Get(ctx context.Context, key string) (string, error) {
	return c.client.Get(ctx, key).Result()
}

func (c *RedisCache) Delete(ctx context.Context, key string) error {
	return c.client.Del(ctx, key).Err()
}

func (c *RedisCache) Health(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

func (c *RedisCache) Close() error {
	return c.client.Close()
}
