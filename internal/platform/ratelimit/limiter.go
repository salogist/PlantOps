package ratelimit

import (
	"sync"
	"time"
)

// RateLimiter defines the contract for single-node or distributed rate limiters.
type RateLimiter interface {
	Allow(key string) bool
}

type Limiter struct {
	mu         sync.Mutex
	limits     map[string]*clientBucket
	capacity   int
	refillRate float64 // tokens per second
	ttl        time.Duration
	done       chan struct{}
	stopOnce   sync.Once
}

type clientBucket struct {
	tokens     float64
	lastRefill time.Time
	lastAccess time.Time
}

func NewLimiter(maxRequests int, window time.Duration) *Limiter {
	refillRate := float64(maxRequests) / window.Seconds()
	l := &Limiter{
		limits:     make(map[string]*clientBucket),
		capacity:   maxRequests,
		refillRate: refillRate,
		ttl:        window * 2,
		done:       make(chan struct{}),
	}

	go l.cleanupLoop(window)
	return l
}

// Stop terminates the background cleanup goroutine. Safe to call multiple times.
func (l *Limiter) Stop() {
	l.stopOnce.Do(func() {
		close(l.done)
	})
}

func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	bucket, exists := l.limits[key]
	if !exists {
		l.limits[key] = &clientBucket{
			tokens:     float64(l.capacity) - 1.0,
			lastRefill: now,
			lastAccess: now,
		}
		return true
	}

	elapsed := now.Sub(bucket.lastRefill).Seconds()
	bucket.tokens += elapsed * l.refillRate
	if bucket.tokens > float64(l.capacity) {
		bucket.tokens = float64(l.capacity)
	}
	bucket.lastRefill = now
	bucket.lastAccess = now

	if bucket.tokens >= 1.0 {
		bucket.tokens -= 1.0
		return true
	}

	return false
}

func (l *Limiter) cleanupLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-l.done:
			return
		case <-ticker.C:
			l.mu.Lock()
			now := time.Now()
			for k, b := range l.limits {
				if now.Sub(b.lastAccess) > l.ttl {
					delete(l.limits, k)
				}
			}
			l.mu.Unlock()
		}
	}
}
