package cache

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

func (s *Service) Get(ctx context.Context, key string) ([]byte, error) {
	return s.engine.Get(ctx, s.key(key))
}

func (s *Service) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	return s.engine.Set(ctx, s.key(key), append([]byte(nil), value...), s.effectiveTTL(ttl))
}

func (s *Service) SetJSON(ctx context.Context, key string, value any, ttl time.Duration) error {
	body, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return s.Set(ctx, key, body, ttl)
}

func (s *Service) GetJSON(ctx context.Context, key string, dst any) error {
	body, err := s.Get(ctx, key)
	if err != nil {
		return err
	}
	return json.Unmarshal(body, dst)
}

func (s *Service) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}
	prefixed := make([]string, 0, len(keys))
	for _, key := range keys {
		k := strings.TrimSpace(key)
		if k == "" {
			continue
		}
		prefixed = append(prefixed, s.key(k))
	}
	if len(prefixed) == 0 {
		return nil
	}
	return s.engine.Delete(ctx, prefixed...)
}

func (s *Service) Exists(ctx context.Context, key string) (bool, error) {
	return s.engine.Exists(ctx, s.key(key))
}

func (s *Service) Close() error {
	return s.engine.Close()
}

func (s *Service) key(raw string) string {
	key := strings.TrimSpace(raw)
	if s == nil || s.namespace == "" {
		return key
	}
	return s.namespace + ":" + key
}

func (s *Service) effectiveTTL(ttl time.Duration) time.Duration {
	if ttl > 0 {
		return ttl
	}
	if s == nil || s.defaultTTL <= 0 {
		return 0
	}
	return s.defaultTTL
}
