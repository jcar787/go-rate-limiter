package httpapi

import (
	"encoding/json"
	"github.com/jcar787/rate-limiter/internal/observability"
	"net/http"
	"strconv"
	"time"
	
	"github.com/jcar787/rate-limiter/internal/limiter"
)

type AllowResponse struct {
	Allowed bool   `json:"allowed"`
	Count   int    `json:"count"`
	Limit   int    `json:"limit"`
	Window  string `json:"window"`
	ResetIn int64  `json:"reset_in"`
	Algo    string `json:"algo"`
}

// Returns the param
func getParam(r *http.Request, param string) string {
	return r.URL.Query().Get(param)
}

// AllowHandler handles GET /api/allow requests
func AllowHandler(defaultLimiter limiter.Limiter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. Extract query params
		user := getParam(r, "user")
		
		if user == "" {
			http.Error(w, "missing user parameter", http.StatusBadRequest)
			return
		}
		
		algo := defaultLimiter.Name()
		
		limitStr := getParam(r, "limit")
		windowStr := getParam(r, "Window")
		
		// parse limit (optional)
		limit := 0
		if limitStr != "" {
			if val, err := strconv.Atoi(limitStr); err == nil {
				limit = val
			}
		}
		
		// parse window (optional)
		var window time.Duration
		if windowStr != "" {
			if val, err := time.ParseDuration(windowStr); err == nil {
				window = val
			}
		}
		
		// 2. Pick a limiter implementation
		l := defaultLimiter
		if algo == "fixed" && limit > 0 && window > 0 {
			l = limiter.NewFixedWindowLimiter(limit, window)
		}
		
		// 3. Call limiter.Allow
		res, err := l.Allow(r.Context(), user)
		if err != nil {
			http.Error(w, "internal error"+err.Error(), http.StatusInternalServerError)
			return
		}
		
		if res.Allowed {
			println("entered here")
			observability.RequestsAllowed.WithLabelValues(l.Name(), user).Inc()
		} else {
			observability.RequestsBlocked.WithLabelValues(l.Name(), user).Inc()
		}
		
		resp := AllowResponse{
			Allowed: res.Allowed,
			Count:   res.Count,
			Window:  res.Window.String(),
			ResetIn: int64(res.ResetIn / time.Millisecond),
			Algo:    algo,
		}
		
		// 4. Return JSON response
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}
}
