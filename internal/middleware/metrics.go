package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/LAGGOUNE-Walid/go-observability-api/internal/metrics"
)

func Metrics(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := &responseWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(ww, r)
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(ww.status)
		metrics.RequestsTotal.WithLabelValues(r.Method, r.URL.Path, status).Inc()
		metrics.RequestsDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
	})
}
