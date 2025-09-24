package limiter

import (
	"context"
	"time"
)

// Result represents the outcome of a rate limit check
type Result struct {
	Allowed bool          // whether the request is permitted
	Count   int           // number of requests in the current window
	Limit   int           // configured limit
	Window  time.Duration // configured window size
	ResetIn time.Duration // time left until the window resets
}

// Limiter defines the contract for any rate limiting algorithm
type Limiter interface {
	// Allow checks if a request for the given key (e.g. userID, API key) is allowed.
	// It returns a Result describing the decision, plus an error if something went wrong
	// e.g. Redis unavailable in a distributed implementation)
	
	Allow(ctx context.Context, key string) (Result, error)
	Name() string
}
