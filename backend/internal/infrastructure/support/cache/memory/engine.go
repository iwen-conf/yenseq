package memory

import (
	"context"
	"sync"
	"time"

	"cloudpsi-backend/internal/infrastructure/support/cache"
)

type item struct {
	value     []byte
	expiresAt time.Time
}

type Engine struct {
	mu       sync.RWMutex
	data     map[string]item
	stopCh   chan struct{}
	stopOnce sync.Once
}

func NewEngine(cleanupInterval time.Duration) cache.Engine {
	if cleanupInterval <= 0 {
		cleanupInterval = time.Second
	}
	e := &Engine{
		data:   make(map[string]item),
		stopCh: make(chan struct{}),
	}
	go e.cleaner(cleanupInterval)
	return e
}

func (e *Engine) Get(_ context.Context, key string) ([]byte, error) {
	e.mu.RLock()
	it, ok := e.data[key]
	e.mu.RUnlock()
	if !ok {
		return nil, cache.ErrCacheMiss
	}
	if isExpired(it.expiresAt) {
		e.mu.Lock()
		delete(e.data, key)
		e.mu.Unlock()
		return nil, cache.ErrCacheMiss
	}
	return append([]byte(nil), it.value...), nil
}

func (e *Engine) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	e.mu.Lock()
	e.data[key] = item{
		value:     append([]byte(nil), value...),
		expiresAt: expiresAt(ttl),
	}
	e.mu.Unlock()
	return nil
}

func (e *Engine) Delete(_ context.Context, keys ...string) error {
	e.mu.Lock()
	for _, key := range keys {
		delete(e.data, key)
	}
	e.mu.Unlock()
	return nil
}

func (e *Engine) Exists(_ context.Context, key string) (bool, error) {
	e.mu.RLock()
	it, ok := e.data[key]
	e.mu.RUnlock()
	if !ok {
		return false, nil
	}
	if isExpired(it.expiresAt) {
		e.mu.Lock()
		delete(e.data, key)
		e.mu.Unlock()
		return false, nil
	}
	return true, nil
}

func (e *Engine) Close() error {
	e.stopOnce.Do(func() {
		close(e.stopCh)
	})
	return nil
}

func (e *Engine) cleaner(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			e.mu.Lock()
			for key, it := range e.data {
				if !it.expiresAt.IsZero() && now.After(it.expiresAt) {
					delete(e.data, key)
				}
			}
			e.mu.Unlock()
		case <-e.stopCh:
			return
		}
	}
}

func expiresAt(ttl time.Duration) time.Time {
	if ttl <= 0 {
		return time.Time{}
	}
	return time.Now().Add(ttl)
}

func isExpired(exp time.Time) bool {
	return !exp.IsZero() && time.Now().After(exp)
}
