package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// CSRFConfig represents CSRF configuration
type CSRFConfig struct {
	TokenLength    int
	TokenLookup    string
	CookieName     string
	CookieDomain   string
	CookiePath     string
	CookieSecure   bool
	CookieHTTPOnly bool
	CookieSameSite http.SameSite
	ContextKey     string
	RequestHeader  string
	Skipper        func(*gin.Context) bool
}

// DefaultCSRFConfig returns default CSRF configuration
func DefaultCSRFConfig() CSRFConfig {
	return CSRFConfig{
		TokenLength:    32,
		TokenLookup:    "header:X-CSRF-Token,form:_token",
		CookieName:     "csrf_token",
		CookiePath:     "/",
		CookieSecure:   false,
		CookieHTTPOnly: true,
		CookieSameSite: http.SameSiteLaxMode,
		ContextKey:     "csrf",
		RequestHeader:  "X-CSRF-Token",
		Skipper:        nil,
	}
}

// CSRFMiddleware creates CSRF protection middleware
func CSRFMiddleware(config ...CSRFConfig) gin.HandlerFunc {
	cfg := DefaultCSRFConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// Skip CSRF check if skipper function returns true
		if cfg.Skipper != nil && cfg.Skipper(c) {
			c.Next()
			return
		}

		// Skip CSRF check for safe methods
		if c.Request.Method == http.MethodGet ||
			c.Request.Method == http.MethodHead ||
			c.Request.Method == http.MethodOptions {

			// Generate and set CSRF token for safe methods
			token := generateCSRFToken(cfg.TokenLength)
			setCSRFToken(c, token, cfg)
			c.Set(cfg.ContextKey, token)
			c.Next()
			return
		}

		// Get token from session or generate new one
		var sessionToken string
		if sess, exists := GetSession(c); exists {
			sessionToken = sess.GetString("_token")
		}

		if sessionToken == "" {
			sessionToken = generateCSRFToken(cfg.TokenLength)
			if sess, exists := GetSession(c); exists {
				sess.Put("_token", sessionToken)
			}
		}

		// Get token from request
		requestToken := getCSRFTokenFromRequest(c, cfg)
		if requestToken == "" {
			helpers.Error(c, http.StatusForbidden, "CSRF token missing")
			c.Abort()
			return
		}

		// Verify token
		if !verifyCSRFToken(sessionToken, requestToken) {
			helpers.Error(c, http.StatusForbidden, "CSRF token mismatch")
			c.Abort()
			return
		}

		// Set token in context and cookie
		setCSRFToken(c, sessionToken, cfg)
		c.Set(cfg.ContextKey, sessionToken)
		c.Next()
	})
}

// CSRFWithConfig creates CSRF middleware with custom configuration
func CSRFWithConfig(config CSRFConfig) gin.HandlerFunc {
	return CSRFMiddleware(config)
}

// generateCSRFToken generates a new CSRF token
func generateCSRFToken(length int) string {
	bytes := make([]byte, length)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

// getCSRFTokenFromRequest extracts CSRF token from request
func getCSRFTokenFromRequest(c *gin.Context, config CSRFConfig) string {
	// Parse token lookup
	lookups := strings.Split(config.TokenLookup, ",")

	for _, lookup := range lookups {
		parts := strings.Split(strings.TrimSpace(lookup), ":")
		if len(parts) != 2 {
			continue
		}

		source := parts[0]
		name := parts[1]

		switch source {
		case "header":
			if token := c.GetHeader(name); token != "" {
				return token
			}
		case "form":
			if token := c.PostForm(name); token != "" {
				return token
			}
		case "query":
			if token := c.Query(name); token != "" {
				return token
			}
		case "cookie":
			if token, err := c.Cookie(name); err == nil && token != "" {
				return token
			}
		}
	}

	return ""
}

// setCSRFToken sets CSRF token in cookie
func setCSRFToken(c *gin.Context, token string, config CSRFConfig) {
	c.SetCookie(
		config.CookieName,
		token,
		0, // Session cookie
		config.CookiePath,
		config.CookieDomain,
		config.CookieSecure,
		config.CookieHTTPOnly,
	)
}

// verifyCSRFToken verifies CSRF token using constant-time comparison
func verifyCSRFToken(sessionToken, requestToken string) bool {
	return subtle.ConstantTimeCompare([]byte(sessionToken), []byte(requestToken)) == 1
}

// GetCSRFToken returns the CSRF token from context
func GetCSRFToken(c *gin.Context) string {
	if token, exists := c.Get("csrf"); exists {
		if tokenStr, ok := token.(string); ok {
			return tokenStr
		}
	}
	return ""
}

// CSRFSkipperFunc defines a function to skip CSRF middleware
type CSRFSkipperFunc func(*gin.Context) bool

// SkipCSRFForAPI skips CSRF protection for API routes
func SkipCSRFForAPI(c *gin.Context) bool {
	return strings.HasPrefix(c.Request.URL.Path, "/api/")
}

// SkipCSRFForPaths skips CSRF protection for specific paths
func SkipCSRFForPaths(paths ...string) CSRFSkipperFunc {
	return func(c *gin.Context) bool {
		for _, path := range paths {
			if strings.HasPrefix(c.Request.URL.Path, path) {
				return true
			}
		}
		return false
	}
}

// SkipCSRFForUserAgents skips CSRF protection for specific user agents
func SkipCSRFForUserAgents(userAgents ...string) CSRFSkipperFunc {
	return func(c *gin.Context) bool {
		userAgent := c.GetHeader("User-Agent")
		for _, ua := range userAgents {
			if strings.Contains(userAgent, ua) {
				return true
			}
		}
		return false
	}
}

// VerifyCSRFToken manually verifies a CSRF token
func VerifyCSRFToken(c *gin.Context, token string) bool {
	var sessionToken string
	if sess, exists := GetSession(c); exists {
		sessionToken = sess.GetString("_token")
	}

	if sessionToken == "" {
		return false
	}

	return verifyCSRFToken(sessionToken, token)
}

// RegenerateCSRFToken generates a new CSRF token and stores it in session
func RegenerateCSRFToken(c *gin.Context) string {
	token := generateCSRFToken(32)

	if sess, exists := GetSession(c); exists {
		sess.Put("_token", token)
	}

	c.Set("csrf", token)
	return token
}

// CSRFTokenMismatchHandler handles CSRF token mismatch
type CSRFTokenMismatchHandler func(*gin.Context)

// DefaultCSRFTokenMismatchHandler returns default CSRF token mismatch handler
func DefaultCSRFTokenMismatchHandler() CSRFTokenMismatchHandler {
	return func(c *gin.Context) {
		helpers.Error(c, http.StatusForbidden, "CSRF token mismatch")
		c.Abort()
	}
}

// CSRFMiddlewareWithHandler creates CSRF middleware with custom mismatch handler
func CSRFMiddlewareWithHandler(handler CSRFTokenMismatchHandler, config ...CSRFConfig) gin.HandlerFunc {
	cfg := DefaultCSRFConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// Skip CSRF check if skipper function returns true
		if cfg.Skipper != nil && cfg.Skipper(c) {
			c.Next()
			return
		}

		// Skip CSRF check for safe methods
		if c.Request.Method == http.MethodGet ||
			c.Request.Method == http.MethodHead ||
			c.Request.Method == http.MethodOptions {

			// Generate and set CSRF token for safe methods
			token := generateCSRFToken(cfg.TokenLength)
			setCSRFToken(c, token, cfg)
			c.Set(cfg.ContextKey, token)
			c.Next()
			return
		}

		// Get token from session or generate new one
		var sessionToken string
		if sess, exists := GetSession(c); exists {
			sessionToken = sess.GetString("_token")
		}

		if sessionToken == "" {
			sessionToken = generateCSRFToken(cfg.TokenLength)
			if sess, exists := GetSession(c); exists {
				sess.Put("_token", sessionToken)
			}
		}

		// Get token from request
		requestToken := getCSRFTokenFromRequest(c, cfg)
		if requestToken == "" {
			handler(c)
			return
		}

		// Verify token
		if !verifyCSRFToken(sessionToken, requestToken) {
			handler(c)
			return
		}

		// Set token in context and cookie
		setCSRFToken(c, sessionToken, cfg)
		c.Set(cfg.ContextKey, sessionToken)
		c.Next()
	})
}
