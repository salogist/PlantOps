package ratelimit

import (
	"context"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

var slidingWindowScript = redis.NewScript(`
local current = redis.call("INCR", KEYS[1])
if current == 1 then
    redis.call("PEXPIRE", KEYS[1], ARGV[1])
end
return current
`)

// RedisLimiter enforces distributed rate limits across multiple API replicas using Redis
// with automatic graceful fallback to a local in-memory Limiter if Redis is unavailable.
type RedisLimiter struct {
	client      *redis.Client
	maxRequests int
	window      time.Duration
	fallback    *Limiter
	logger      *slog.Logger
	prefix      string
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

func (r *RedisLimiter) Allow(key string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	windowMs := r.window.Milliseconds()
	if windowMs <= 0 {
		windowMs = 60000
	}

	res, err := slidingWindowScript.Run(ctx, r.client, []string{r.prefix + key}, windowMs).Int64()
	if err != nil {
		if r.logger != nil {
			r.logger.Warn("redis rate limiter degraded, falling back to local limiter",
				slog.String("error", err.Error()),
			)
		}
		return r.fallback.Allow(key)
	}

	return res <= int64(r.maxRequests)
}
