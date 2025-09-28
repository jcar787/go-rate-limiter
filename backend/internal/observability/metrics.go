package observability

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	RequestsAllowed = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rate_limiter_requests_allowed_total",
			Help: "Total number of allowed requests",
		},
		[]string{"algo", "user"},
	)
	RequestsBlocked = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "rate_limiter_requests_blocked_total",
			Help: "Total number of blocked requests",
		},
		[]string{"algo", "user"},
	)
)

// Register registers all metrics with Prometheus
func Register() {
	prometheus.MustRegister(RequestsAllowed, RequestsBlocked)
}
