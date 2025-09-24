package limiter

import (
	"context"
	"sync"
	"time"
)

// FixedWindowLimiter implements the Limiter interface using the fixed window algorithm.
type FixedWindowLimiter struct {
	limit  int
	window time.Duration
	state  map[string]*windowCounter
	mu     sync.RWMutex
}

// windowCounter keeps track of requests in a given window.
type windowCounter struct {
	windowStart time.Time
	count       int
}

// NewFixedWindowLimiter creates a new fixed window limiter.
func NewFixedWindowLimiter(limit int, window time.Duration) *FixedWindowLimiter {
	return &FixedWindowLimiter{
		limit:  limit,
		window: window,
		state:  make(map[string]*windowCounter),
	}
}

func (l *FixedWindowLimiter) Name() string {
	return "fixed"
}

// Allow checks if a request is permitted for the given key
func (l *FixedWindowLimiter) Allow(ctx context.Context, key string) (Result, error) {
	now := time.Now()
	windowStart := now.Truncate(l.window)
	l.mu.Lock()
	defer l.mu.Unlock()
	
	counter, exists := l.state[key]
	
	if !exists || counter.windowStart != windowStart {
		// new kye or new windows -> reset
		l.state[key] = &windowCounter{
			windowStart: windowStart,
			count:       1,
		}
		
		return Result{
			Allowed: true,
			Count:   1,
			Limit:   l.limit,
			Window:  l.window,
			ResetIn: l.window,
		}, nil
	}
	// same window -> increment count
	counter.count++
	allowed := counter.count <= l.limit
	
	return Result{
		Allowed: allowed,
		Count:   counter.count,
		Limit:   l.limit,
		Window:  l.window,
		ResetIn: l.window - now.Sub(counter.windowStart),
	}, nil
}
