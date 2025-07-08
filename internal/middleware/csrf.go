package middleware

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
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
	CookieMaxAge   int
	ContextKey     string
	RequestHeader  string
	Skipper        func(*gin.Context) bool
	ErrorHandler   CSRFErrorHandler
	TokenGenerator func() string
}

// CSRFErrorHandler handles CSRF errors
type CSRFErrorHandler func(*gin.Context, string)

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
		CookieMaxAge:   0, // Session cookie
		ContextKey:     "csrf_token",
		RequestHeader:  "X-CSRF-Token",
		Skipper:        nil,
		ErrorHandler:   DefaultCSRFErrorHandler,
		TokenGenerator: nil, // Will use default generator
	}
}

// DefaultCSRFErrorHandler provides default CSRF error handling
func DefaultCSRFErrorHandler(c *gin.Context, message string) {
	// Check if request expects JSON response
	if strings.Contains(c.GetHeader("Accept"), "application/json") ||
		strings.Contains(c.GetHeader("Content-Type"), "application/json") {
		helpers.Error(c, http.StatusForbidden, message)
	} else {
		// For web requests, redirect back with error message
		if sess := sessions.Default(c); sess != nil {
			sess.AddFlash(message, "error")
			sess.Save()
		}

		// Redirect back to referer or home
		referer := c.GetHeader("Referer")
		if referer == "" {
			referer = "/"
		}
		c.Redirect(http.StatusFound, referer)
	}
	c.Abort()
}

// CSRFMiddleware creates CSRF protection middleware
func CSRFMiddleware(config ...CSRFConfig) gin.HandlerFunc {
	cfg := DefaultCSRFConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	// Set default token generator if not provided
	if cfg.TokenGenerator == nil {
		cfg.TokenGenerator = func() string {
			return generateCSRFToken(cfg.TokenLength)
		}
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
			token := ensureCSRFToken(c, cfg)
			setCSRFTokenInCookie(c, token, cfg)
			c.Set(cfg.ContextKey, token)
			c.Next()
			return
		}

		// For unsafe methods, verify CSRF token
		sessionToken := getCSRFTokenFromSession(c)
		if sessionToken == "" {
			// Generate new token if none exists
			sessionToken = cfg.TokenGenerator()
			setCSRFTokenInSession(c, sessionToken)
		}

		// Get token from request
		requestToken := getCSRFTokenFromRequest(c, cfg)
		if requestToken == "" {
			cfg.ErrorHandler(c, "CSRF token missing")
			return
		}

		// Verify token
		if !verifyCSRFToken(sessionToken, requestToken) {
			cfg.ErrorHandler(c, "CSRF token mismatch")
			return
		}

		// Set token in context and cookie for next request
		setCSRFTokenInCookie(c, sessionToken, cfg)
		c.Set(cfg.ContextKey, sessionToken)
		c.Next()
	})
}

// CSRFWithConfig creates CSRF middleware with custom configuration
func CSRFWithConfig(config CSRFConfig) gin.HandlerFunc {
	return CSRFMiddleware(config)
}

// ensureCSRFToken ensures a CSRF token exists in session, creating one if needed
func ensureCSRFToken(c *gin.Context, config CSRFConfig) string {
	// Try to get existing token from session
	token := getCSRFTokenFromSession(c)

	if token == "" {
		// Generate new token
		token = config.TokenGenerator()
		setCSRFTokenInSession(c, token)
	}

	return token
}

// getCSRFTokenFromSession gets CSRF token from session
func getCSRFTokenFromSession(c *gin.Context) string {
	// Try gin-contrib/sessions first
	if sess := sessions.Default(c); sess != nil {
		if token := sess.Get("_token"); token != nil {
			if tokenStr, ok := token.(string); ok {
				return tokenStr
			}
		}
	}

	// Try custom session interface
	if sess, exists := GetSession(c); exists {
		return sess.GetString("_token")
	}

	return ""
}

// setCSRFTokenInSession sets CSRF token in session
func setCSRFTokenInSession(c *gin.Context, token string) {
	// Try gin-contrib/sessions first
	if sess := sessions.Default(c); sess != nil {
		sess.Set("_token", token)
		sess.Save()
		return
	}

	// Try custom session interface
	if sess, exists := GetSession(c); exists {
		sess.Put("_token", token)
	}
}

// generateCSRFToken generates a new CSRF token
func generateCSRFToken(length int) string {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		// Fallback to time-based generation if crypto/rand fails
		return generateFallbackToken(length)
	}
	return base64.URLEncoding.EncodeToString(bytes)
}

// generateFallbackToken generates a fallback token when crypto/rand fails
func generateFallbackToken(length int) string {
	// This is a fallback and should rarely be used
	timestamp := time.Now().UnixNano()
	data := make([]byte, 8)
	for i := 0; i < 8; i++ {
		data[i] = byte(timestamp >> (i * 8))
	}

	// Pad to desired length
	for len(data) < length {
		data = append(data, byte(len(data)))
	}

	return base64.URLEncoding.EncodeToString(data[:length])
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

// setCSRFTokenInCookie sets CSRF token in cookie
func setCSRFTokenInCookie(c *gin.Context, token string, config CSRFConfig) {
	c.SetCookie(
		config.CookieName,
		token,
		config.CookieMaxAge,
		config.CookiePath,
		config.CookieDomain,
		config.CookieSecure,
		config.CookieHTTPOnly,
	)
}

// verifyCSRFToken verifies CSRF token using constant-time comparison
func verifyCSRFToken(sessionToken, requestToken string) bool {
	if sessionToken == "" || requestToken == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(sessionToken), []byte(requestToken)) == 1
}

// GetCSRFToken returns the CSRF token from context
func GetCSRFToken(c *gin.Context) string {
	// Try the configured context key first
	if token, exists := c.Get("csrf_token"); exists {
		if tokenStr, ok := token.(string); ok {
			return tokenStr
		}
	}

	// Try legacy key for backward compatibility
	if token, exists := c.Get("csrf"); exists {
		if tokenStr, ok := token.(string); ok {
			return tokenStr
		}
	}

	// Try to get from session directly
	return getCSRFTokenFromSession(c)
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
	sessionToken := getCSRFTokenFromSession(c)
	if sessionToken == "" {
		return false
	}
	return verifyCSRFToken(sessionToken, token)
}

// RegenerateCSRFToken generates a new CSRF token and stores it in session
func RegenerateCSRFToken(c *gin.Context) string {
	token := generateCSRFToken(32)
	setCSRFTokenInSession(c, token)
	c.Set("csrf_token", token)
	return token
}

// CSRFTokenMismatchHandler handles CSRF token mismatch
type CSRFTokenMismatchHandler func(*gin.Context)

// DefaultCSRFTokenMismatchHandler returns default CSRF token mismatch handler
func DefaultCSRFTokenMismatchHandler() CSRFTokenMismatchHandler {
	return func(c *gin.Context) {
		DefaultCSRFErrorHandler(c, "CSRF token mismatch")
	}
}

// CSRFMiddlewareWithHandler creates CSRF middleware with custom mismatch handler
func CSRFMiddlewareWithHandler(handler CSRFTokenMismatchHandler, config ...CSRFConfig) gin.HandlerFunc {
	cfg := DefaultCSRFConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	// Override error handler
	cfg.ErrorHandler = func(c *gin.Context, message string) {
		handler(c)
	}

	return CSRFMiddleware(cfg)
}

// CSRFProtectionLevel represents different levels of CSRF protection
type CSRFProtectionLevel int

const (
	CSRFProtectionBasic CSRFProtectionLevel = iota
	CSRFProtectionStrict
	CSRFProtectionCustom
)

// CreateCSRFMiddleware creates CSRF middleware with predefined protection levels
func CreateCSRFMiddleware(level CSRFProtectionLevel, customConfig ...CSRFConfig) gin.HandlerFunc {
	switch level {
	case CSRFProtectionBasic:
		return CSRFMiddleware(CSRFConfig{
			TokenLength:    32,
			TokenLookup:    "form:_token,header:X-CSRF-Token",
			ContextKey:     "csrf_token",
			CookieName:     "csrf_token",
			CookiePath:     "/",
			CookieHTTPOnly: true,
			CookieSameSite: http.SameSiteLaxMode,
			Skipper:        SkipCSRFForAPI,
		})
	case CSRFProtectionStrict:
		return CSRFMiddleware(CSRFConfig{
			TokenLength:    64,
			TokenLookup:    "header:X-CSRF-Token,form:_token",
			ContextKey:     "csrf_token",
			CookieName:     "csrf_token",
			CookiePath:     "/",
			CookieSecure:   true,
			CookieHTTPOnly: true,
			CookieSameSite: http.SameSiteStrictMode,
			Skipper:        SkipCSRFForAPI,
		})
	case CSRFProtectionCustom:
		if len(customConfig) > 0 {
			return CSRFMiddleware(customConfig[0])
		}
		fallthrough
	default:
		return CSRFMiddleware()
	}
}

// CSRFTokenRotationMiddleware creates middleware that rotates CSRF tokens after sensitive operations
func CSRFTokenRotationMiddleware(sensitiveActions ...string) gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		c.Next()

		// Check if this was a sensitive action
		for _, action := range sensitiveActions {
			if strings.Contains(c.Request.URL.Path, action) {
				// Rotate token after successful operation
				if c.Writer.Status() >= 200 && c.Writer.Status() < 300 {
					RegenerateCSRFToken(c)
				}
				break
			}
		}
	})
}
