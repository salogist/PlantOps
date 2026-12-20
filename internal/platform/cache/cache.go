package cache

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// Cache defines a minimal key-value cache with TTL support.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration)
	Delete(ctx context.Context, key string)
}

type memoryEntry struct {
	data      []byte
	expiresAt time.Time
}

// MemoryCache is a thread-safe in-memory cache used for single-node dev/testing and Redis fallback.
type MemoryCache struct {
	mu      sync.RWMutex
	entries map[string]memoryEntry
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{
		entries: make(map[string]memoryEntry),
	}
}

func (c *MemoryCache) Get(_ context.Context, key string) ([]byte, bool) {
	c.mu.RLock()
	entry, ok := c.entries[key]
	c.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.expiresAt) {
		c.mu.Lock()
		delete(c.entries, key)
		c.mu.Unlock()
		return nil, false
	}
	cp := make([]byte, len(entry.data))
	copy(cp, entry.data)
	return cp, true
}

const memoryCacheSweepThreshold = 1024

func (c *MemoryCache) Set(_ context.Context, key string, value []byte, ttl time.Duration) {
	cp := make([]byte, len(value))
	copy(cp, value)
	now := time.Now()
	c.mu.Lock()
	// ponytail: lazy expired-key sweep; add LRU/max-entries cap if memory pressure occurs.
	if len(c.entries) > memoryCacheSweepThreshold {
		for k, entry := range c.entries {
			if now.After(entry.expiresAt) {
				delete(c.entries, k)
			}
		}
	}
	c.entries[key] = memoryEntry{
		data:      cp,
		expiresAt: now.Add(ttl),
	}
	c.mu.Unlock()
}

func (c *MemoryCache) Delete(_ context.Context, key string) {
	c.mu.Lock()
	delete(c.entries, key)
	c.mu.Unlock()
}

// RedisCache stores values in Redis and degrades gracefully to MemoryCache on transient Redis failures.
type RedisCache struct {
	client   *redis.Client
	fallback *MemoryCache
	logger   *slog.Logger
	prefix   string
}

func NewRedisCache(client *redis.Client, logger *slog.Logger) *RedisCache {
	return &RedisCache{
		client:   client,
		fallback: NewMemoryCache(),
		logger:   logger,
		prefix:   "plantops:cache:",
	}
}

func (r *RedisCache) Get(ctx context.Context, key string) ([]byte, bool) {
	cctx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()

	val, err := r.client.Get(cctx, r.prefix+key).Bytes()
	if err == redis.Nil {
		return nil, false
	}
	if err != nil {
		if r.logger != nil {
			r.logger.Warn("redis cache get degraded, falling back to memory", slog.String("error", err.Error()))
		}
		return r.fallback.Get(ctx, key)
	}
	return val, true
}

func (r *RedisCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) {
	cctx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()

	if err := r.client.Set(cctx, r.prefix+key, value, ttl).Err(); err != nil {
		if r.logger != nil {
			r.logger.Warn("redis cache set degraded, falling back to memory", slog.String("error", err.Error()))
		}
		r.fallback.Set(ctx, key, value, ttl)
	}
}

func (r *RedisCache) Delete(ctx context.Context, key string) {
	cctx, cancel := context.WithTimeout(ctx, 150*time.Millisecond)
	defer cancel()

	if err := r.client.Del(cctx, r.prefix+key).Err(); err != nil {
		r.fallback.Delete(ctx, key)
	}
}
