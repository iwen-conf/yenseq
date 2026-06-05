package memory

import (
	"context"
	"errors"
	"testing"
	"time"

	"cloudpsi-backend/internal/infrastructure/support/cache"
)

func TestEngineTTLExpire(t *testing.T) {
	t.Parallel()

	engine := NewEngine(5 * time.Millisecond)
	t.Cleanup(func() { _ = engine.Close() })

	ctx := context.Background()
	if err := engine.Set(ctx, "k1", []byte("v1"), 20*time.Millisecond); err != nil {
		t.Fatalf("set: %v", err)
	}
	time.Sleep(35 * time.Millisecond)
	if _, err := engine.Get(ctx, "k1"); !errors.Is(err, cache.ErrCacheMiss) {
		t.Fatalf("expected ErrCacheMiss, got %v", err)
	}
}
