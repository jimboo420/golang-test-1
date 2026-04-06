package middleware

import (
	"net/http"
	"sync"

	"golang.org/x/time/rate"
)

// RateLimiter holds the rate limiter configuration
type RateLimiter struct {
	mu      sync.Mutex
	limiter *rate.Limiter
}

// NewRateLimiter creates a new rate limiter
// requestsPerSecond: maximum number of requests allowed per second
// burst: maximum number of requests allowed in a burst
func NewRateLimiter(requestsPerSecond int, burst int) *RateLimiter {
	return &RateLimiter{
		limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), burst),
	}
}

// Middleware returns a HTTP middleware that applies rate limiting
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rl.mu.Lock()
		allowed := rl.limiter.Allow()
		rl.mu.Unlock()

		if !allowed {
			http.Error(w, "Rate limit exceeded. Please try again later.", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// PerIPRateLimiter holds rate limiters for each IP address
type PerIPRateLimiter struct {
	mu       sync.RWMutex
	limiters map[string]*rate.Limiter
	rps      int
	burst    int
}

// NewPerIPRateLimiter creates a new per-IP rate limiter
func NewPerIPRateLimiter(requestsPerSecond int, burst int) *PerIPRateLimiter {
	return &PerIPRateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rps:      requestsPerSecond,
		burst:    burst,
	}
}

// getLimiter returns the rate limiter for a given IP address
func (pirl *PerIPRateLimiter) getLimiter(ip string) *rate.Limiter {
	pirl.mu.RLock()
	limiter, exists := pirl.limiters[ip]
	pirl.mu.RUnlock()

	if exists {
		return limiter
	}

	pirl.mu.Lock()
	defer pirl.mu.Unlock()

	// Double-check after acquiring write lock
	if limiter, exists = pirl.limiters[ip]; exists {
		return limiter
	}

	limiter = rate.NewLimiter(rate.Limit(pirl.rps), pirl.burst)
	pirl.limiters[ip] = limiter
	return limiter
}

// Middleware returns a HTTP middleware that applies per-IP rate limiting
func (pirl *PerIPRateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := getClientIP(r)
		limiter := pirl.getLimiter(ip)

		if !limiter.Allow() {
			http.Error(w, "Rate limit exceeded. Please try again later.", http.StatusTooManyRequests)
			return
		}

		next.ServeHTTP(w, r)
	})
}

// getClientIP extracts the client IP from the request
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header first
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		return xff
	}

	// Check X-Real-IP header
	xri := r.Header.Get("X-Real-IP")
	if xri != "" {
		return xri
	}

	// Fall back to RemoteAddr
	return r.RemoteAddr
}