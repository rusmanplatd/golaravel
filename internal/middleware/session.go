package middleware

import (
	"encoding/gob"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-contrib/sessions/redis"
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// SessionInterface represents a session interface
type SessionInterface interface {
	GetString(key string) string
	Put(key string, value interface{})
	Remove(key string)
	Get(key string) interface{}
}

// GinSessionWrapper wraps gin-contrib/sessions to implement SessionInterface
type GinSessionWrapper struct {
	session sessions.Session
}

func (s *GinSessionWrapper) GetString(key string) string {
	if value := s.session.Get(key); value != nil {
		if str, ok := value.(string); ok {
			return str
		}
	}
	return ""
}

func (s *GinSessionWrapper) Put(key string, value interface{}) {
	s.session.Set(key, value)
	s.session.Save()
}

func (s *GinSessionWrapper) Remove(key string) {
	s.session.Delete(key)
	s.session.Save()
}

func (s *GinSessionWrapper) Get(key string) interface{} {
	return s.session.Get(key)
}

// GetSession returns a session interface from gin context
func GetSession(c *gin.Context) (SessionInterface, bool) {
	session := sessions.Default(c)
	if session == nil {
		return nil, false
	}
	return &GinSessionWrapper{session: session}, true
}

// SessionConfig holds session configuration
type SessionConfig struct {
	Driver    string
	Name      string
	SecretKey string
	MaxAge    int
	Path      string
	Domain    string
	Secure    bool
	HTTPOnly  bool
	SameSite  http.SameSite
	RedisAddr string
	RedisPass string
	RedisDB   int
}

// DefaultSessionConfig returns default session configuration
func DefaultSessionConfig() *SessionConfig {
	return &SessionConfig{
		Driver:   "cookie",
		Name:     "golaravel_session",
		MaxAge:   86400 * 30, // 30 days
		Path:     "/",
		HTTPOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

// SessionMiddleware creates session middleware
func SessionMiddleware(config *SessionConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultSessionConfig()
	}

	// Register types for gob encoding
	gob.Register(&models.User{})
	gob.Register(map[string]interface{}{})
	gob.Register([]interface{}{})

	var store sessions.Store

	switch config.Driver {
	case "redis":
		store, _ = redis.NewStore(10, "tcp", config.RedisAddr, config.RedisPass, config.SecretKey)
	default:
		store = cookie.NewStore([]byte(config.SecretKey))
	}

	// Configure store options
	options := sessions.Options{
		Path:     config.Path,
		Domain:   config.Domain,
		MaxAge:   config.MaxAge,
		Secure:   config.Secure,
		HttpOnly: config.HTTPOnly,
		SameSite: config.SameSite,
	}
	store.Options(options)

	return sessions.Sessions(config.Name, store)
}

// WebAuthMiddleware creates web authentication middleware that works with sessions
func WebAuthMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")

		if userID == nil {
			// Store intended URL for redirect after login
			session.Set("intended_url", c.Request.URL.String())
			session.Save()
			c.Redirect(http.StatusFound, "/auth/login")
			c.Abort()
			return
		}

		// Set user information in context
		c.Set("user_id", userID)
		c.Set("authenticated", true)
		c.Next()
	})
}

// GuestMiddleware redirects authenticated users away from guest-only pages
func GuestMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")

		if userID != nil {
			c.Redirect(http.StatusFound, "/dashboard")
			c.Abort()
			return
		}

		c.Next()
	})
}

// SessionFlashMiddleware adds flash message functionality using sessions
func SessionFlashMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		session := sessions.Default(c)

		// Get flash messages from session
		successMessages := session.Flashes("success")
		errorMessages := session.Flashes("error")
		warningMessages := session.Flashes("warning")
		infoMessages := session.Flashes("info")

		// Save session to clear flash messages
		session.Save()

		// Add flash messages to template context
		c.Set("flash_success", successMessages)
		c.Set("flash_error", errorMessages)
		c.Set("flash_warning", warningMessages)
		c.Set("flash_info", infoMessages)

		c.Next()
	})
}

// OldInputMiddleware preserves form input on validation errors
func OldInputMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		session := sessions.Default(c)

		// Get old input from session
		oldInput := session.Get("old_input")
		if oldInput != nil {
			c.Set("old_input", oldInput)
			// Clear old input after use
			session.Delete("old_input")
			session.Save()
		}

		c.Next()
	})
}

// ValidationErrorsMiddleware preserves validation errors
func ValidationErrorsMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		session := sessions.Default(c)

		// Get validation errors from session
		errors := session.Get("validation_errors")
		if errors != nil {
			c.Set("validation_errors", errors)
			// Clear errors after use
			session.Delete("validation_errors")
			session.Save()
		}

		c.Next()
	})
}

// WebMiddlewareGroup creates a middleware group for web routes
func WebMiddlewareGroup(config *SessionConfig) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		SessionMiddleware(config),
		SessionFlashMiddleware(),
		OldInputMiddleware(),
		ValidationErrorsMiddleware(),
		CSRFMiddleware(CSRFConfig{
			TokenLookup: "form:_token,header:X-CSRF-TOKEN",
			ContextKey:  "csrf_token",
		}),
	}
}

// Helper functions for controllers

// SessionFlashSuccess adds a success flash message using sessions
func SessionFlashSuccess(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "success")
	session.Save()
}

// SessionFlashError adds an error flash message using sessions
func SessionFlashError(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "error")
	session.Save()
}

// SessionFlashWarning adds a warning flash message using sessions
func SessionFlashWarning(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "warning")
	session.Save()
}

// SessionFlashInfo adds an info flash message using sessions
func SessionFlashInfo(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "info")
	session.Save()
}

// WithOldInput stores form input for redisplay after validation errors
func WithOldInput(c *gin.Context) {
	session := sessions.Default(c)

	// Get form data
	c.Request.ParseForm()
	oldInput := make(map[string]interface{})

	for key, values := range c.Request.Form {
		if len(values) > 0 {
			oldInput[key] = values[0]
		}
	}

	session.Set("old_input", oldInput)
	session.Save()
}

// WithValidationErrors stores validation errors
func WithValidationErrors(c *gin.Context, errors map[string][]string) {
	session := sessions.Default(c)
	session.Set("validation_errors", errors)
	session.Save()
}

// RedirectBack redirects to the previous page or fallback URL
func RedirectBack(c *gin.Context, fallback string) {
	referer := c.GetHeader("Referer")
	if referer != "" {
		c.Redirect(http.StatusFound, referer)
	} else {
		c.Redirect(http.StatusFound, fallback)
	}
}

// SessionRedirectWithFlash redirects with a flash message using sessions
func SessionRedirectWithFlash(c *gin.Context, url, messageType, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, messageType)
	session.Save()
	c.Redirect(http.StatusFound, url)
}

// IsAuthenticated checks if user is authenticated
func IsAuthenticated(c *gin.Context) bool {
	authenticated, exists := c.Get("authenticated")
	if !exists {
		return false
	}

	auth, ok := authenticated.(bool)
	return ok && auth
}

// LoginUser logs in a user by setting session data
func LoginUser(c *gin.Context, userID string) {
	session := sessions.Default(c)
	session.Set("user_id", userID)
	session.Set("login_time", time.Now().Unix())

	// Get intended URL and redirect there after login
	intendedURL := session.Get("intended_url")
	if intendedURL != nil {
		session.Delete("intended_url")
	}

	session.Save()

	// Set context for current request
	c.Set("user_id", userID)
	c.Set("authenticated", true)
}

// LogoutUser logs out a user by clearing session data
func LogoutUser(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()

	// Clear context
	c.Set("user_id", nil)
	c.Set("authenticated", false)
}

// GetValidationErrors gets validation errors
func GetValidationErrors(c *gin.Context) map[string][]string {
	errors, exists := c.Get("validation_errors")
	if !exists {
		return make(map[string][]string)
	}

	errorMap, ok := errors.(map[string][]string)
	if !ok {
		return make(map[string][]string)
	}

	return errorMap
}

// HasValidationError checks if a field has validation errors
func HasValidationError(c *gin.Context, field string) bool {
	errors := GetValidationErrors(c)
	_, exists := errors[field]
	return exists
}

// GetValidationError gets first validation error for a field
func GetValidationError(c *gin.Context, field string) string {
	errors := GetValidationErrors(c)
	if fieldErrors, exists := errors[field]; exists && len(fieldErrors) > 0 {
		return fieldErrors[0]
	}
	return ""
}
