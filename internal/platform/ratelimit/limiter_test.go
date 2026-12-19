package ratelimit

import (
	"testing"
	"time"
)

func TestLimiterAllowAndBlock(t *testing.T) {
	limiter := NewLimiter(3, 1*time.Second)
	defer limiter.Stop()

	client := "test-client"
	if !limiter.Allow(client) {
		t.Fatalf("first request should be allowed")
	}
	if !limiter.Allow(client) {
		t.Fatalf("second request should be allowed")
	}
	if !limiter.Allow(client) {
		t.Fatalf("third request should be allowed")
	}
	if limiter.Allow(client) {
		t.Fatalf("fourth request should be blocked")
	}

	// Another client should not be blocked
	otherClient := "other-client"
	if !limiter.Allow(otherClient) {
		t.Fatalf("other client request should be allowed")
	}

	// After wait, client should be refilled
	time.Sleep(1100 * time.Millisecond)
	if !limiter.Allow(client) {
		t.Fatalf("request after refill should be allowed")
	}

	// Stop must be safe to call more than once.
	limiter.Stop()
	limiter.Stop()
}
