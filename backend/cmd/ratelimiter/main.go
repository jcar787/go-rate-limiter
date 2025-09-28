package main

import (
	"github.com/jcar787/rate-limiter/internal/observability"
	"github.com/jcar787/rate-limiter/internal/storage/redisstore"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
	
	"github.com/jcar787/rate-limiter/internal/httpapi"
	"github.com/jcar787/rate-limiter/internal/limiter"
)

func main() {
	// read config
	algo := os.Getenv("ALGO")
	limit := 5
	
	if l := os.Getenv("LIMIT"); l != "" {
		if val, err := strconv.Atoi(l); err == nil {
			limit = val
		}
	}
	window := 10 * time.Second
	if w := os.Getenv("WINDOW"); w != "" {
		if d, err := time.ParseDuration(w); err == nil {
			window = d
		}
	}
	
	// Token Bucket config (defaults)
	capacity := limit
	refillRate := 1.0 // tokens per second
	if r := os.Getenv("REFILL_RATE"); r != "" {
		if val, err := strconv.ParseFloat(r, 64); err == nil {
			refillRate = val
		}
	}
	
	// choose limiter
	var l limiter.Limiter
	switch algo {
	case "sliding":
		client := redisstore.NewClient()
		l = limiter.NewSlidingWindowLimiter(client, limit, window)
	case "tokenbucket":
		l = limiter.NewTokenBucketLimiter(capacity, refillRate)
	default:
		l = limiter.NewFixedWindowLimiter(limit, window)
	}
	
	// register metrics
	observability.Register()
	
	// build router and start server
	router := httpapi.NewRouter(l)
	addr := ":8080"
	log.Printf("Starting rate limiter on %s, (algo=%s, limit=%d, window=%s)", addr, algo, limit, window)
	log.Printf("Limiter values: %#v", l)
	
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
