package limiter

import (
	"sync"
	"testing"
	"time"
)

func TestTokenBucket_Allow(t *testing.T) {
	// Capacity 5, rate 5 per second
	tb := NewTokenBucket(5.0, 5.0)

	// Should allow 5 requests immediately
	for i := 0; i < 5; i++ {
		if !tb.Allow() {
			t.Errorf("Expected request %d to be allowed", i+1)
		}
	}

	// 6th request should fail
	if tb.Allow() {
		t.Error("Expected 6th request to be blocked")
	}

	// Wait for 1 token to refill (1/5th of a second = 200ms)
	time.Sleep(210 * time.Millisecond)

	// Should allow 1 request now
	if !tb.Allow() {
		t.Error("Expected request to be allowed after refill")
	}
}

// BenchmarkTokenBucket tests the performance and thread-safety under heavy load
func BenchmarkTokenBucket(b *testing.B) {
	// Massive capacity and rate so we don't hit the limit during benchmark
	tb := NewTokenBucket(1000000.0, 1000000.0)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			tb.Allow()
		}
	})
}

// TestTokenBucket_Concurrency tests that multiple goroutines can safely access the bucket
func TestTokenBucket_Concurrency(t *testing.T) {
	tb := NewTokenBucket(100.0, 100.0)
	var wg sync.WaitGroup
	
	// 100 concurrent workers requesting a token
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tb.Allow()
		}()
	}
	wg.Wait()

	// If no race conditions or deadlocks, test passes
}
