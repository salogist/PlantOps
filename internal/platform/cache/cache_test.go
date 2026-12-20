package cache

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestMemoryCacheSetGetDeleteAndExpiry(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()

	c.Set(ctx, "key1", []byte("value1"), 50*time.Millisecond)
	val, ok := c.Get(ctx, "key1")
	if !ok || string(val) != "value1" {
		t.Fatalf("expected value1, got %q (ok=%v)", string(val), ok)
	}

	time.Sleep(60 * time.Millisecond)
	if _, ok := c.Get(ctx, "key1"); ok {
		t.Fatalf("expected key1 to expire after TTL")
	}

	c.Set(ctx, "key2", []byte("value2"), time.Minute)
	c.Delete(ctx, "key2")
	if _, ok := c.Get(ctx, "key2"); ok {
		t.Fatalf("expected key2 to be deleted")
	}
}

func TestMemoryCacheSweepsExpiredOnWrite(t *testing.T) {
	c := NewMemoryCache()
	ctx := context.Background()

	for i := 0; i <= memoryCacheSweepThreshold; i++ {
		c.Set(ctx, fmt.Sprintf("k-%d", i), []byte("v"), 5*time.Millisecond)
	}
	time.Sleep(15 * time.Millisecond)
	c.Set(ctx, "fresh", []byte("ok"), time.Minute)

	c.mu.RLock()
	remaining := len(c.entries)
	c.mu.RUnlock()
	if remaining != 1 {
		t.Fatalf("expected expired keys swept leaving 1 entry, got %d", remaining)
	}
}
