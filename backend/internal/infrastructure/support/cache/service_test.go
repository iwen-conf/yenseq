package cache_test

import (
	"context"
	"errors"
	"testing"
	"time"

	cacheinfra "cloudpsi-backend/internal/infrastructure/support/cache"
	"cloudpsi-backend/internal/infrastructure/support/cache/memory"
)

func TestServiceJSONDeleteExistsAndMiss(t *testing.T) {
	t.Parallel()

	svc, err := cacheinfra.NewService(memory.NewEngine(20*time.Millisecond), "cloudpsi", 0)
	if err != nil {
		t.Fatalf("new cache service: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })

	ctx := context.Background()
	type payload struct {
		Value string `json:"value"`
	}

	if err := svc.SetJSON(ctx, "k1", payload{Value: "v1"}, time.Minute); err != nil {
		t.Fatalf("set json: %v", err)
	}

	var got payload
	if err := svc.GetJSON(ctx, "k1", &got); err != nil {
		t.Fatalf("get json: %v", err)
	}
	if got.Value != "v1" {
		t.Fatalf("unexpected value: %#v", got)
	}

	exists, err := svc.Exists(ctx, "k1")
	if err != nil {
		t.Fatalf("exists: %v", err)
	}
	if !exists {
		t.Fatal("expected key exists")
	}

	if err := svc.Delete(ctx, "k1"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := svc.Get(ctx, "k1"); !errors.Is(err, cacheinfra.ErrCacheMiss) {
		t.Fatalf("expected ErrCacheMiss after delete, got %v", err)
	}
}
