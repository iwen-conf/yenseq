package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"cloudpsi-backend/configs"
	"cloudpsi-backend/internal/infrastructure/support/cache"
	redisv9 "github.com/redis/go-redis/v9"
)

type Engine struct {
	client redisv9.UniversalClient
}

func NewEngine(client redisv9.UniversalClient) cache.Engine {
	return &Engine{client: client}
}

func NewEngineFromConfig(cfg configs.CacheConfig) cache.Engine {
	client := redisv9.NewClient(&redisv9.Options{
		Addr:     fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password: cfg.Password,
		DB:       cfg.DB,
	})
	return NewEngine(client)
}

func (e *Engine) Get(ctx context.Context, key string) ([]byte, error) {
	body, err := e.client.Get(ctx, key).Bytes()
	if err != nil {
		if errors.Is(err, redisv9.Nil) {
			return nil, cache.ErrCacheMiss
		}
		return nil, err
	}
	return body, nil
}

func (e *Engine) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return e.client.Set(ctx, key, value, ttl).Err()
}

func (e *Engine) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	return e.client.Del(ctx, keys...).Err()
}

func (e *Engine) Exists(ctx context.Context, key string) (bool, error) {
	n, err := e.client.Exists(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (e *Engine) Close() error {
	return e.client.Close()
}
