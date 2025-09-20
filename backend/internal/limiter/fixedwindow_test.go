package limiter

import (
	"context"
	"testing"
	"time"
)

func TestFixedWindowLimiter(t *testing.T) {
	limit := 3
	window := 1 * time.Second
	l := NewFixedWindowLimiter(limit, window)
	
	ctx := context.Background()
	user := "Alice"
	
	// 1st request -> should be allowed, count =1
	for i := 1; i < 4; i++ {
		res, _ := l.Allow(ctx, user)
		if !res.Allowed || res.Count != i {
			t.Errorf("expected allowed=true, count 1, got allowed=%v, count=%d", res.Allowed, res.Count)
		}
	}
	
	res, _ := l.Allow(ctx, user)
	if res.Allowed {
		t.Errorf("expected allowed=false at count=4. got allowed=true")
	}
	
	time.Sleep(window)
	res, _ = l.Allow(ctx, user)
	if !res.Allowed || res.Count != 1 {
		t.Errorf("expected allowed=true, count 1, got allowed=%v, count%d", res.Allowed, res.Count)
	}
}
