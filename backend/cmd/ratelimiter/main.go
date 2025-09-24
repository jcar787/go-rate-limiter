package main

import (
	redisstore "github.com/jcar787/rate-limiter/internal/storage/redis"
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
	
	// choose limiter
	var l limiter.Limiter
	if algo == "sliding" {
		client := redisstore.NewClient()
		l = limiter.NewSlidingWindowLimiter(client, limit, window)
	} else {
		l = limiter.NewFixedWindowLimiter(limit, window)
	}
	
	// build router and start server
	router := httpapi.NewRouter(l)
	addr := ":8080"
	log.Printf("Starting rate limiter on %s, (algo=%s, limit=%d, window=%s)", addr, algo, limit, window)
	log.Printf("Limiter values: %#v", l)
	
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatal(err)
	}
}
