package middleware

import (
	"backend-test/app/response"
	"net"
	"net/http"
	"sync"
	"time"
)

type rateBucket struct {
	count   int
	resetAt time.Time
}

// RateLimit creates a lightweight per-IP fixed-window rate limiter.
func RateLimit(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	return rateLimitWithKey(maxRequests, window, func(r *http.Request) string {
		return clientIP(r)
	})
}

// RateLimitByUserOrIP limits requests per authenticated userId when present, falling back to client IP.
// This prevents one spamming student from blocking an entire school sharing one public NAT IP.
func RateLimitByUserOrIP(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	return rateLimitWithKey(maxRequests, window, func(r *http.Request) string {
		if claims := GetUser(r.Context()); claims != nil && claims.UserID != "" {
			return "u:" + claims.UserID
		}
		return "ip:" + clientIP(r)
	})
}

func clientIP(r *http.Request) string {
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}

func rateLimitWithKey(maxRequests int, window time.Duration, keyFn func(*http.Request) string) func(http.Handler) http.Handler {
	var (
		mu      sync.Mutex
		buckets = make(map[string]rateBucket, 512)
	)

	go func() {
		ticker := time.NewTicker(window)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			mu.Lock()
			for k, b := range buckets {
				if now.After(b.resetAt) {
					delete(buckets, k)
				}
			}
			mu.Unlock()
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := keyFn(r)
			now := time.Now()
			mu.Lock()
			b, ok := buckets[key]
			if !ok || now.After(b.resetAt) {
				b = rateBucket{count: 1, resetAt: now.Add(window)}
			} else {
				b.count++
			}
			buckets[key] = b
			allowed := b.count <= maxRequests
			mu.Unlock()

			if !allowed {
				response.Error(w, http.StatusTooManyRequests, "Terlalu banyak permintaan, coba lagi nanti")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
