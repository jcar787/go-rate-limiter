package limiter

import (
	"context"
	"testing"
	"time"
	
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func newTestRedisLimiter(limit int, window time.Duration) (*SlidingWindowLimiter, func()) {
	s, _ := miniredis.Run()
	client := redis.NewClient(&redis.Options{Addr: s.Addr()})
	l := NewSlidingWindowLimiter(client, limit, window)
	
	return l, func() { s.Close() }
}

func TestSlidingWindow_Basic(t *testing.T) {
	l, cleanup := newTestRedisLimiter(3, time.Second)
	defer cleanup()
	ctx := context.Background()
	
	// 3 allowed
	for i := 1; i <= 3; i++ {
		res, _ := l.Allow(ctx, "alice")
		if !res.Allowed {
			t.Errorf("expected allowed at request %d", i)
		}
	}
	
	// 4th Blocked
	res, _ := l.Allow(ctx, "alice")
	if res.Allowed {
		t.Errorf("expected 4th request blocked")
	}
}

func TestSlidingWindow_ResetAfterWindow(t *testing.T) {
	l, cleanup := newTestRedisLimiter(2, 200*time.Millisecond)
	defer cleanup()
	
	ctx := context.Background()
	
	l.Allow(ctx, "bob")
	l.Allow(ctx, "bob")
	
	// blocked on 3rd within window
	res, _ := l.Allow(ctx, "bob")
	if res.Allowed {
		t.Errorf("expected 3rd reqeust blocked")
	}
	
	// wait for window to expire
	time.Sleep(250 * time.Millisecond)
	res, _ = l.Allow(ctx, "bob")
	if !res.Allowed {
		t.Errorf("expected request allowed after window reset")
	}
}
