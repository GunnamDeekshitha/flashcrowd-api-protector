package limiter

import (
	"sync"
	"time"
)

// TokenBucket implements a thread-safe token bucket for rate limiting.
type TokenBucket struct {
	mu           sync.Mutex
	tokens       float64
	capacity     float64
	refillRate   float64 // Tokens added per second
	lastRefilled time.Time
}

// NewTokenBucket creates a new token bucket with the given capacity and refill rate.
func NewTokenBucket(capacity float64, refillRate float64) *TokenBucket {
	return &TokenBucket{
		tokens:       capacity,
		capacity:     capacity,
		refillRate:   refillRate,
		lastRefilled: time.Now(),
	}
}

// Allow checks if a request can be allowed and consumes a token if so.
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	// Calculate tokens to add based on elapsed time
	elapsed := now.Sub(tb.lastRefilled).Seconds()
	tokensToAdd := elapsed * tb.refillRate

	tb.tokens += tokensToAdd
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
	tb.lastRefilled = now

	// If we have at least 1 token, allow the request
	if tb.tokens >= 1.0 {
		tb.tokens -= 1.0
		return true
	}

	return false
}

// UpdateLimit changes the bucket's capacity and refill rate dynamically.
func (tb *TokenBucket) UpdateLimit(newCapacity, newRefillRate float64) {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	tb.capacity = newCapacity
	tb.refillRate = newRefillRate
	// Cap tokens to new capacity if necessary
	if tb.tokens > tb.capacity {
		tb.tokens = tb.capacity
	}
}

// LastAccess returns the time this bucket was last updated.
func (tb *TokenBucket) LastAccess() time.Time {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	return tb.lastRefilled
}
