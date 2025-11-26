package utils

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter implements a simple token bucket rate limiter
type RateLimiter struct {
	tokens    map[string]int64
	mutex     sync.RWMutex
	maxTokens int
	refillRate int64 // tokens per second
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(maxTokens, refillRate int) *RateLimiter {
	rl := &RateLimiter{
		tokens:     make(map[string]int64),
		maxTokens:  maxTokens,
		refillRate: int64(refillRate),
	}
	
	// Clean up old entries periodically
	go rl.cleanup()
	
	return rl
}

// Allow checks if a request from the given key is allowed
func (rl *RateLimiter) Allow(key string) bool {
	rl.mutex.Lock()
	defer rl.mutex.Unlock()
	
	now := time.Now().Unix()
	tokens, exists := rl.tokens[key]
	
	if !exists {
		// First request from this key
		rl.tokens[key] = int64(rl.maxTokens) - 1
		return true
	}
	
	// Calculate how many tokens to refill
	timePassed := now - (tokens / rl.refillRate) // approximate last refill time
	tokensToAdd := timePassed * rl.refillRate
	
	// Update tokens (with max limit)
	newTokens := tokens + tokensToAdd
	if newTokens > int64(rl.maxTokens) {
		newTokens = int64(rl.maxTokens)
	}
	
	// Check if we can consume a token
	if newTokens > 0 {
		rl.tokens[key] = newTokens - 1
		return true
	}
	
	return false
}

// cleanup removes old entries to prevent memory leaks
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		rl.mutex.Lock()
		now := time.Now().Unix()
		
		// Remove entries older than 1 hour
		for key, lastRequest := range rl.tokens {
			if now - (lastRequest / rl.refillRate) > 3600 {
				delete(rl.tokens, key)
			}
		}
		rl.mutex.Unlock()
	}
}

// Global rate limiter instance
var globalRateLimiter = NewRateLimiter(100, 10) // 100 requests, 10 per second refill

// RateLimitMiddleware provides rate limiting functionality
func RateLimitMiddleware(maxRequests int, refillRate int) func(http.Handler) http.Handler {
	rl := NewRateLimiter(maxRequests, refillRate)
	
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Use IP address as the key for rate limiting
			ip := getClientIP(r)
			
			if !rl.Allow(ip) {
				InfoWithFields("Rate limit exceeded", map[string]interface{}{
					"ip": ip,
					"method": r.Method,
					"url": r.URL.Path,
				})
				
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error": "Rate limit exceeded",
					"message": "Too many requests, please try again later",
				})
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// Custom rate limiter for specific endpoints
func CustomRateLimitMiddleware(rl *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Use IP address as the key for rate limiting
			ip := getClientIP(r)
			
			if !rl.Allow(ip) {
				InfoWithFields("Rate limit exceeded", map[string]interface{}{
					"ip": ip,
					"method": r.Method,
					"url": r.URL.Path,
				})
				
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				json.NewEncoder(w).Encode(map[string]interface{}{
					"error": "Rate limit exceeded",
					"message": "Too many requests, please try again later",
				})
				return
			}
			
			next.ServeHTTP(w, r)
		})
	}
}

// getClientIP gets the real client IP address considering proxies
func getClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (common for reverse proxies)
	forwarded := r.Header.Get("X-Forwarded-For")
	if forwarded != "" {
		// Take the first IP (client's original IP)
		ip := forwarded
		commaIndex := strings.Index(ip, ",")
		if commaIndex != -1 {
			ip = ip[:commaIndex]
		}
		return strings.TrimSpace(ip)
	}
	
	// Check X-Real-IP header (used by some proxies)
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}
	
	// Fall back to RemoteAddr
	ip, _, _ := net.SplitHostPort(r.RemoteAddr)
	return ip
}

// Additional security headers
func SecurityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Set security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		
		next.ServeHTTP(w, r)
	})
}