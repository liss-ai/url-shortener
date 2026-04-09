//go:build integration

package redis

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestClientIntegration(t *testing.T) {
	addr := os.Getenv("TEST_REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	client := NewClient(addr, "", 0, time.Hour)
	defer client.Close()

	ctx := context.Background()
	key := "integration:test:key"
	value := "https://example.com"

	got, ok, err := client.Get(ctx, key+"-missing")
	if err != nil {
		t.Fatalf("Get returned error for missing key: %v", err)
	}
	if ok || got != "" {
		t.Fatalf("expected cache miss, got ok=%v value=%q", ok, got)
	}

	if err := client.Set(ctx, key, value); err != nil {
		t.Fatalf("Set returned error: %v", err)
	}

	got, ok, err = client.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get returned error: %v", err)
	}
	if !ok {
		t.Fatal("expected cache hit")
	}
	if got != value {
		t.Fatalf("unexpected cached value: %q", got)
	}
}
