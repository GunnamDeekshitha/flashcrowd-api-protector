package server

import (
	"net"
	"net/http"
	"strings"

	"github.com/GunnamDeekshitha/flashcrowd-api-protector/internal/limiter"
)

// RateLimitMiddleware creates an HTTP middleware that enforces rate limits.
func RateLimitMiddleware(manager *limiter.AdaptiveManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract client IP address
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)

			// If we are behind a proxy, use the X-Forwarded-For header
			if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
				ip = strings.Split(forwarded, ",")[0]
			}

			// Allow identifying clients via an API key instead of just IP
			clientID := ip
			if apiKey := r.Header.Get("X-API-Key"); apiKey != "" {
				clientID = apiKey
			}

			// Check if the client is allowed to make a request
			if !manager.Allow(clientID) {
				http.Error(w, "429 Too Many Requests", http.StatusTooManyRequests)
				return
			}

			// Call the next handler if allowed
			next.ServeHTTP(w, r)
		})
	}
}

// getClientIP extracts the IP address from the request, handling reverse proxies.
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header
	xff := r.Header.Get("X-Forwarded-For")
	if xff != "" {
		ips := strings.Split(xff, ",")
		return strings.TrimSpace(ips[0])
	}

	// Fallback to RemoteAddr
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
