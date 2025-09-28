package httpapi

import (
	"encoding/json"
	"net/http"
	
	"github.com/jcar787/rate-limiter/internal/limiter"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// NewRouter builds and returns the HTTP router
func NewRouter(defaultLimiter limiter.Limiter) http.Handler {
	mux := http.NewServeMux()
	
	// Rate Limiter API
	mux.Handle("/api/allow", AllowHandler(defaultLimiter))
	
	// Health Check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	
	// Metrics
	mux.Handle("/metrics", promhttp.Handler())
	
	return mux
}
