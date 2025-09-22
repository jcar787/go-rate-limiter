package main

import (
	"log"
	"net/http"
	"time"
	
	"github.com/jcar787/rate-limiter/internal/httpapi"
	"github.com/jcar787/rate-limiter/internal/limiter"
)

func main() {
	// 1. Defaults (later we'll load from config/env
	limit := 5
	window := 10 * time.Second
	
	// 2. Create a default Fixed Window limiter
	defaultLimiter := limiter.NewFixedWindowLimiter(limit, window)
	
	// 3. Build the router
	router := httpapi.NewRouter(defaultLimiter)
	
	// 4. Start HTTP server
	addr := ":8080"
	log.Printf("Rate limiter service running on %s (limit=%d, window=%s)", addr, limit, window)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
