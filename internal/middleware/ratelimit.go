package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/LAGGOUNE-Walid/go-observability-api/internal/utils"
	"golang.org/x/time/rate"
)

var limiters sync.Map

func getLimiter(ip string) *rate.Limiter {
	val, ok := limiters.Load(ip)
	if !ok {
		l := rate.NewLimiter(rate.Every(time.Second), 10)
		limiters.Store(ip, l)
		return l
	}
	return val.(*rate.Limiter)
}

func RateLimit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		limiter := getLimiter(r.RemoteAddr)
		if !limiter.Allow() {
			utils.WriteError(w, http.StatusTooManyRequests, "too many requests")
			return
		}
		next.ServeHTTP(w, r)
	})
}
