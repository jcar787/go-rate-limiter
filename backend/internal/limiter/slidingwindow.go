package limiter

import (
	"context"
	_ "embed"
	"fmt"
	"time"
	
	"github.com/redis/go-redis/v9"
)

//go:embed scripts/sliding_window.lua
var slidingWindowScript string

type SlidingWindowLimiter struct {
	client *redis.Client
	limit  int
	window time.Duration
}

// NewSlidingWindowLimiter creates a new sliding window limiter.
func NewSlidingWindowLimiter(client *redis.Client, limit int, window time.Duration) *SlidingWindowLimiter {
	return &SlidingWindowLimiter{
		client: client,
		limit:  limit,
		window: window,
	}
}

func (l *SlidingWindowLimiter) Name() string {
	return "sliding"
}

// Allow applies the sliding window algorithm using Redis + Lua
func (l *SlidingWindowLimiter) Allow(ctx context.Context, key string) (Result, error) {
	redisKey := fmt.Sprintf("sliding:%s", key)
	now := time.Now().UnixMilli()
	
	// run the Lua Script atomically in Redis
	res, err := l.client.Eval(ctx, slidingWindowScript, []string{redisKey},
		now, l.window.Milliseconds(), l.limit).Result()
	
	if err != nil {
		return Result{}, err
	}
	
	// parse the script's response: {allowedFlag, count{
	values, ok := res.([]interface{})
	if !ok || len(values) != 2 {
		return Result{}, fmt.Errorf("unexpected response from Redis script: %v#", res)
	}
	
	allowed := values[0].(int64) == 1
	count := int(values[1].(int64))
	
	// calculate resetIn
	resetIn := l.window
	
	return Result{
		Allowed: allowed,
		Count:   count,
		Limit:   l.limit,
		Window:  l.window,
		ResetIn: resetIn,
	}, nil
}
