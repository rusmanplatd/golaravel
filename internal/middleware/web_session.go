package middleware

import (
	"encoding/gob"
	"net/http"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// WebSessionConfig holds web session configuration
type WebSessionConfig struct {
	Name      string
	SecretKey string
	MaxAge    int
	Path      string
	Domain    string
	Secure    bool
	HTTPOnly  bool
	SameSite  http.SameSite
}

// DefaultWebSessionConfig returns default web session configuration
func DefaultWebSessionConfig() *WebSessionConfig {
	return &WebSessionConfig{
		Name:     "golaravel_web_session",
		MaxAge:   86400 * 30, // 30 days
		Path:     "/",
		HTTPOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

// WebSessionMiddleware creates web session middleware
func WebSessionMiddleware(config *WebSessionConfig) gin.HandlerFunc {
	if config == nil {
		config = DefaultWebSessionConfig()
	}

	// Register types for gob encoding
	gob.Register(&models.User{})
	gob.Register(map[string]interface{}{})
	gob.Register([]interface{}{})

	// Create cookie store
	store := cookie.NewStore([]byte(config.SecretKey))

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

// WebAuthenticationMiddleware creates web authentication middleware
func WebAuthenticationMiddleware() gin.HandlerFunc {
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

// WebGuestMiddleware redirects authenticated users away from guest-only pages
func WebGuestMiddleware() gin.HandlerFunc {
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

// WebFlashMiddleware adds flash message functionality for web routes
func WebFlashMiddleware() gin.HandlerFunc {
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

// WebOldInputMiddleware preserves form input on validation errors
func WebOldInputMiddleware() gin.HandlerFunc {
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

// WebValidationErrorsMiddleware preserves validation errors
func WebValidationErrorsMiddleware() gin.HandlerFunc {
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

// CreateWebMiddlewareGroup creates a middleware group for web routes
func CreateWebMiddlewareGroup(config *WebSessionConfig) []gin.HandlerFunc {
	return []gin.HandlerFunc{
		WebSessionMiddleware(config),
		WebFlashMiddleware(),
		WebOldInputMiddleware(),
		WebValidationErrorsMiddleware(),
		CSRFMiddleware(CSRFConfig{
			TokenLookup: "form:_token,header:X-CSRF-TOKEN",
			ContextKey:  "csrf_token",
		}),
	}
}

// Web helper functions

// WebFlashSuccess adds a success flash message
func WebFlashSuccess(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "success")
	session.Save()
}

// WebFlashError adds an error flash message
func WebFlashError(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "error")
	session.Save()
}

// WebFlashWarning adds a warning flash message
func WebFlashWarning(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "warning")
	session.Save()
}

// WebFlashInfo adds an info flash message
func WebFlashInfo(c *gin.Context, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, "info")
	session.Save()
}

// WebWithOldInput stores form input for redisplay after validation errors
func WebWithOldInput(c *gin.Context) {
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

// WebWithValidationErrors stores validation errors
func WebWithValidationErrors(c *gin.Context, errors map[string][]string) {
	session := sessions.Default(c)
	session.Set("validation_errors", errors)
	session.Save()
}

// WebRedirectWithFlash redirects with a flash message
func WebRedirectWithFlash(c *gin.Context, url, messageType, message string) {
	session := sessions.Default(c)
	session.AddFlash(message, messageType)
	session.Save()
	c.Redirect(http.StatusFound, url)
}

// WebLoginUser logs in a user by setting session data
func WebLoginUser(c *gin.Context, userID string) {
	session := sessions.Default(c)
	session.Set("user_id", userID)
	session.Set("login_time", time.Now().Unix())

	// Get intended URL for redirect after login
	intendedURL := session.Get("intended_url")
	if intendedURL != nil {
		session.Delete("intended_url")
	}

	session.Save()

	// Set context for current request
	c.Set("user_id", userID)
	c.Set("authenticated", true)
}

// WebLogoutUser logs out a user by clearing session data
func WebLogoutUser(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()

	// Clear context
	c.Set("user_id", nil)
	c.Set("authenticated", false)
}

// WebGetOldInput gets old input value
func WebGetOldInput(c *gin.Context, key string, defaultValue ...string) string {
	oldInput, exists := c.Get("old_input")
	if !exists {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	oldInputMap, ok := oldInput.(map[string]interface{})
	if !ok {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	if value, exists := oldInputMap[key]; exists {
		if strValue, ok := value.(string); ok {
			return strValue
		}
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return ""
}

// WebGetValidationErrors gets validation errors
func WebGetValidationErrors(c *gin.Context) map[string][]string {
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

// WebHasValidationError checks if a field has validation errors
func WebHasValidationError(c *gin.Context, field string) bool {
	errors := WebGetValidationErrors(c)
	_, exists := errors[field]
	return exists
}

// WebGetValidationError gets first validation error for a field
func WebGetValidationError(c *gin.Context, field string) string {
	errors := WebGetValidationErrors(c)
	if fieldErrors, exists := errors[field]; exists && len(fieldErrors) > 0 {
		return fieldErrors[0]
	}
	return ""
}

// WebIsAuthenticated checks if user is authenticated
func WebIsAuthenticated(c *gin.Context) bool {
	authenticated, exists := c.Get("authenticated")
	if !exists {
		return false
	}

	auth, ok := authenticated.(bool)
	return ok && auth
}

// WebGetAuthenticatedUserID gets the authenticated user ID from session
func WebGetAuthenticatedUserID(c *gin.Context) (string, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return "", false
	}

	userIDStr, ok := userID.(string)
	return userIDStr, ok
}
