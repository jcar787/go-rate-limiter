package limiter

import (
	"context"
	"sync"
	"time"
)

type TokenBucketLimiter struct {
	capacity   int
	tokens     int
	refillRate float64 // tokens per second
	lastRefill time.Time
	mu         sync.Mutex
}

func NewTokenBucketLimiter(capacity int, refillRate float64) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

func (l *TokenBucketLimiter) Allow(ctx context.Context, key string) (Result, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	
	now := time.Now()
	elapsed := now.Sub(l.lastRefill).Seconds()
	
	// refill
	refill := int(elapsed * l.refillRate)
	if refill > 0 {
		l.tokens = min(l.capacity, l.tokens+refill)
		l.lastRefill = now
	}
	
	// allow if we have tokens
	if l.tokens > 0 {
		l.tokens--
		return Result{
			Allowed: true,
			Count:   l.tokens,
			Limit:   l.capacity,
			Window:  time.Second, // conceptual window
			ResetIn: time.Duration(float64(l.capacity-l.tokens)/l.refillRate) * time.Second,
		}, nil
	}
	
	return Result{
		Allowed: false,
		Count:   l.tokens,
		Limit:   l.capacity,
		Window:  time.Second,
		ResetIn: time.Duration(1/l.refillRate) * time.Second,
	}, nil
}

func (l *TokenBucketLimiter) Name() string {
	return "tokenbucket"
}
