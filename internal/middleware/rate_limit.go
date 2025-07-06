package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"

	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// RateLimiter manages rate limiting for different keys
type RateLimiter struct {
	limiters map[string]*rate.Limiter
	mu       sync.RWMutex
	rate     rate.Limit
	burst    int
	ttl      time.Duration
	cleanup  map[string]time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(requestsPerSecond float64, burst int, ttl time.Duration) *RateLimiter {
	rl := &RateLimiter{
		limiters: make(map[string]*rate.Limiter),
		rate:     rate.Limit(requestsPerSecond),
		burst:    burst,
		ttl:      ttl,
		cleanup:  make(map[string]time.Time),
	}

	// Start cleanup goroutine
	go rl.cleanupExpiredLimiters()

	return rl
}

// GetLimiter returns a rate limiter for the given key
func (rl *RateLimiter) GetLimiter(key string) *rate.Limiter {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists := rl.limiters[key]
	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.limiters[key] = limiter
	}

	// Update cleanup time
	rl.cleanup[key] = time.Now().Add(rl.ttl)

	return limiter
}

// cleanupExpiredLimiters removes expired limiters
func (rl *RateLimiter) cleanupExpiredLimiters() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.mu.Lock()
			now := time.Now()
			for key, expiry := range rl.cleanup {
				if now.After(expiry) {
					delete(rl.limiters, key)
					delete(rl.cleanup, key)
				}
			}
			rl.mu.Unlock()
		}
	}
}

// RateLimitMiddleware creates rate limiting middleware
func RateLimitMiddleware(requestsPerSecond float64, burst int) gin.HandlerFunc {
	limiter := NewRateLimiter(requestsPerSecond, burst, 5*time.Minute)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Use client IP as the key
		key := c.ClientIP()

		// Get limiter for this key
		l := limiter.GetLimiter(key)

		// Check if request is allowed
		if !l.Allow() {
			helpers.TooManyRequests(c, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RateLimitByUserMiddleware creates rate limiting middleware by user ID
func RateLimitByUserMiddleware(requestsPerSecond float64, burst int) gin.HandlerFunc {
	limiter := NewRateLimiter(requestsPerSecond, burst, 5*time.Minute)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Try to get user ID from context (set by auth middleware)
		userID, exists := c.Get("user_id")
		if !exists {
			// Fall back to IP if no user ID
			userID = c.ClientIP()
		}

		key := userID.(string)

		// Get limiter for this key
		l := limiter.GetLimiter(key)

		// Check if request is allowed
		if !l.Allow() {
			helpers.TooManyRequests(c, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RateLimitByKeyMiddleware creates rate limiting middleware with custom key function
func RateLimitByKeyMiddleware(requestsPerSecond float64, burst int, keyFunc func(*gin.Context) string) gin.HandlerFunc {
	limiter := NewRateLimiter(requestsPerSecond, burst, 5*time.Minute)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Get key from custom function
		key := keyFunc(c)
		if key == "" {
			// Fall back to IP if no key
			key = c.ClientIP()
		}

		// Get limiter for this key
		l := limiter.GetLimiter(key)

		// Check if request is allowed
		if !l.Allow() {
			helpers.TooManyRequests(c, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	})
}

// GlobalRateLimitMiddleware creates a global rate limiter (shared across all requests)
func GlobalRateLimitMiddleware(requestsPerSecond float64, burst int) gin.HandlerFunc {
	limiter := rate.NewLimiter(rate.Limit(requestsPerSecond), burst)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Check if request is allowed
		if !limiter.Allow() {
			helpers.TooManyRequests(c, "Global rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	})
}

// RateLimitConfig represents rate limiting configuration
type RateLimitConfig struct {
	RequestsPerSecond float64
	Burst             int
	TTL               time.Duration
	KeyFunc           func(*gin.Context) string
}

// DefaultRateLimitConfig returns default rate limiting configuration
func DefaultRateLimitConfig() RateLimitConfig {
	return RateLimitConfig{
		RequestsPerSecond: 100, // 100 requests per second
		Burst:             10,  // Allow bursts of up to 10 requests
		TTL:               5 * time.Minute,
		KeyFunc: func(c *gin.Context) string {
			return c.ClientIP()
		},
	}
}

// RateLimitWithConfig creates rate limiting middleware with configuration
func RateLimitWithConfig(config RateLimitConfig) gin.HandlerFunc {
	limiter := NewRateLimiter(config.RequestsPerSecond, config.Burst, config.TTL)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Get key from function
		key := config.KeyFunc(c)
		if key == "" {
			// Fall back to IP if no key
			key = c.ClientIP()
		}

		// Get limiter for this key
		l := limiter.GetLimiter(key)

		// Check if request is allowed
		if !l.Allow() {
			helpers.TooManyRequests(c, "Rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	})
}
