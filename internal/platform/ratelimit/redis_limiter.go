package ratelimit

import (
	"context"
	"log/slog"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

// fixedWindowScript enforces a fixed-window counter with key expiration.
var fixedWindowScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
    redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return current
`)

const degradedLogInterval = 30 * time.Second

// RedisLimiter enforces distributed rate limits across multiple API replicas using Redis
// with automatic graceful fallback to a local in-memory Limiter if Redis is unavailable.
type RedisLimiter struct {
	client      *redis.Client
	maxRequests int
	window      time.Duration
	fallback    *Limiter
	logger      *slog.Logger
	prefix      string
	lastWarnNs  atomic.Int64
}

func NewRedisLimiter(client *redis.Client, maxRequests int, window time.Duration, logger *slog.Logger) *RedisLimiter {
	return &RedisLimiter{
		client:      client,
		maxRequests: maxRequests,
		window:      window,
		fallback:    NewLimiter(maxRequests, window),
		logger:      logger,
		prefix:      "plantops:ratelimit:",
	}
}

func (r *RedisLimiter) Stop() {
	r.fallback.Stop()
}

func (r *RedisLimiter) Allow(key string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	windowMs := r.window.Milliseconds()
	if windowMs <= 0 {
		windowMs = 60000
	}

	res, err := fixedWindowScript.Run(ctx, r.client, []string{r.prefix + key}, windowMs).Int64()
	if err != nil {
		if r.logger != nil {
			now := time.Now().UnixNano()
			prev := r.lastWarnNs.Load()
			if now-prev >= int64(degradedLogInterval) && r.lastWarnNs.CompareAndSwap(prev, now) {
				r.logger.Warn("redis rate limiter degraded, falling back to local limiter",
					slog.String("error", err.Error()),
				)
			}
		}
		return r.fallback.Allow(key)
	}

	return res <= int64(r.maxRequests)
}
