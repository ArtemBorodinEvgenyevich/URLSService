package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/cache"
	"github.com/ArtemBorodinEvgenyevich/URLSService/internal/domain"
	"github.com/redis/go-redis/v9"
)

var ErrCacheMiss = errors.New("cache miss")

type urlCache struct {
	client *redis.Client
}

func NewURLCache(client *redis.Client) cache.URLCache {
	return &urlCache{client: client}
}

func (u urlCache) Get(ctx context.Context, shortCode string) (*domain.URL, error) {
	key := formatKey(shortCode)

	data, err := u.client.Get(ctx, key).Bytes()
	if err != nil {
		switch {
		case errors.Is(err, redis.Nil):
			return nil, ErrCacheMiss
		default:
			return nil, fmt.Errorf("redis error: %w", err)
		}
	}

	var url domain.URL
	if err := json.Unmarshal(data, &url); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached URL: %w", err)
	}

	return &url, nil
}

func (u urlCache) Set(ctx context.Context, shortCode string, url *domain.URL, ttl time.Duration) error {
	key := formatKey(shortCode)

	data, err := json.Marshal(url)
	if err != nil {
		return fmt.Errorf("failed to marshal cached URL: %w", err)
	}

	if err := u.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("redis set error: %w", err)
	}

	return nil
}

func (u urlCache) Delete(ctx context.Context, shortCode string) error {
	key := formatKey(shortCode)
	if err := u.client.Del(ctx, key).Err(); err != nil {
		return fmt.Errorf("redis delete error: %w", err)
	}

	return nil
}

func formatKey(shortCode string) string {
	return fmt.Sprintf("url:%s", shortCode)
}
