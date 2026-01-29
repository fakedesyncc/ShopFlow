package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// common metrics, wow, prometheus
var (
	HTTPRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{Name: "http_requests_total", Help: "total http requests"},
		[]string{"service", "method", "path", "status"},
	)
	HTTPRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "request duration"},
		[]string{"service", "path"},
	)
	GRPCRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{Name: "grpc_requests_total", Help: "total grpc requests"},
		[]string{"service", "method", "status"},
	)
)
