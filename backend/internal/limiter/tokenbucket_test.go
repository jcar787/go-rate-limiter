package limiter

import (
	"context"
	"testing"
	"time"
)

func TestTokenBucket_Basic(t *testing.T) {
	l := NewTokenBucketLimiter(3, 1) // capacity=3, refill 1 token/sec
	ctx := context.Background()
	
	// 3 allowed
	for i := 1; i <= 3; i++ {
		res, _ := l.Allow(ctx, "user")
		if !res.Allowed {
			t.Errorf("expected request %d allowed, got blocked", i)
		}
	}
	
	res, _ := l.Allow(ctx, "user")
	if res.Allowed {
		t.Errorf("expectd 4th request blocked")
	}
}

func TestTokenBucket_Refill(t *testing.T) {
	l := NewTokenBucketLimiter(2, 2) // 2 tokens/sec
	ctx := context.Background()
	
	// consume al tokens
	l.Allow(ctx, "user")
	l.Allow(ctx, "user")
	
	// blocked immediately
	res, _ := l.Allow(ctx, "user")
	if res.Allowed {
		t.Errorf("expected blockef after consuming all tokens")
	}
	
	// wait ~0.6s -> should refill ~1 token (2/sec)
	time.Sleep(600 * time.Millisecond)
	
	res, _ = l.Allow(ctx, "user")
	if !res.Allowed {
		t.Errorf("expected allowed after partial refill")
	}
}

func TestTokenBucket_BurstAllowed(t *testing.T) {
	l := NewTokenBucketLimiter(5, 1) // capacity=5, refill 1/sec
	ctx := context.Background()
	
	// consume 5 tokens instantly -> should all be allowed
	for i := 1; i <= 5; i++ {
		res, _ := l.Allow(ctx, "user")
		
		if !res.Allowed {
			t.Errorf("expected allowed %d, got blocked", i)
		}
	}
	
	// next one is blocked
	res, _ := l.Allow(ctx, "user")
	if res.Allowed {
		t.Errorf("expected blocked after burst exceeded")
	}
	
}
