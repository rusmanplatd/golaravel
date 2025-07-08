package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// CSRFErrorType represents different types of CSRF errors
type CSRFErrorType string

const (
	CSRFErrorMissing  CSRFErrorType = "missing"
	CSRFErrorMismatch CSRFErrorType = "mismatch"
	CSRFErrorExpired  CSRFErrorType = "expired"
	CSRFErrorInvalid  CSRFErrorType = "invalid"
)

// CSRFErrorHandlerConfig represents configuration for CSRF error handling
type CSRFErrorHandlerConfig struct {
	// RedirectURL is the URL to redirect to on CSRF errors
	RedirectURL string
	// UseReferer determines if we should redirect back to referer
	UseReferer bool
	// ShowFriendlyMessages determines if we should show user-friendly error messages
	ShowFriendlyMessages bool
	// LogErrors determines if we should log CSRF errors
	LogErrors bool
	// CustomMessages allows customizing error messages
	CustomMessages map[CSRFErrorType]string
	// JSONErrorHandler handles CSRF errors for JSON requests
	JSONErrorHandler func(*gin.Context, CSRFErrorType, string)
	// WebErrorHandler handles CSRF errors for web requests
	WebErrorHandler func(*gin.Context, CSRFErrorType, string)
}

// DefaultCSRFErrorHandlerConfig returns default CSRF error handler configuration
func DefaultCSRFErrorHandlerConfig() CSRFErrorHandlerConfig {
	return CSRFErrorHandlerConfig{
		RedirectURL:          "/",
		UseReferer:           true,
		ShowFriendlyMessages: true,
		LogErrors:            true,
		CustomMessages: map[CSRFErrorType]string{
			CSRFErrorMissing:  "Security token is missing. Please refresh the page and try again.",
			CSRFErrorMismatch: "Security token mismatch. Please refresh the page and try again.",
			CSRFErrorExpired:  "Security token has expired. Please refresh the page and try again.",
			CSRFErrorInvalid:  "Invalid security token. Please refresh the page and try again.",
		},
		JSONErrorHandler: DefaultJSONCSRFErrorHandler,
		WebErrorHandler:  DefaultWebCSRFErrorHandler,
	}
}

// CreateCSRFErrorHandler creates a comprehensive CSRF error handler
func CreateCSRFErrorHandler(config ...CSRFErrorHandlerConfig) func(*gin.Context, string) {
	cfg := DefaultCSRFErrorHandlerConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return func(c *gin.Context, message string) {
		// Determine error type from message
		errorType := determineCSRFErrorType(message)

		// Check if this is a JSON request
		if isJSONRequest(c) {
			cfg.JSONErrorHandler(c, errorType, message)
		} else {
			cfg.WebErrorHandler(c, errorType, message)
		}
	}
}

// determineCSRFErrorType determines the CSRF error type from the message
func determineCSRFErrorType(message string) CSRFErrorType {
	message = strings.ToLower(message)

	if strings.Contains(message, "missing") {
		return CSRFErrorMissing
	}
	if strings.Contains(message, "mismatch") {
		return CSRFErrorMismatch
	}
	if strings.Contains(message, "expired") {
		return CSRFErrorExpired
	}
	return CSRFErrorInvalid
}

// isJSONRequest checks if the request expects a JSON response
func isJSONRequest(c *gin.Context) bool {
	accept := c.GetHeader("Accept")
	contentType := c.GetHeader("Content-Type")

	return strings.Contains(accept, "application/json") ||
		strings.Contains(contentType, "application/json") ||
		strings.HasPrefix(c.Request.URL.Path, "/api/")
}

// DefaultJSONCSRFErrorHandler handles CSRF errors for JSON requests
func DefaultJSONCSRFErrorHandler(c *gin.Context, errorType CSRFErrorType, message string) {
	// Get friendly message
	config := DefaultCSRFErrorHandlerConfig()
	friendlyMessage := config.CustomMessages[errorType]

	response := gin.H{
		"error": gin.H{
			"type":    string(errorType),
			"message": friendlyMessage,
			"code":    "CSRF_ERROR",
		},
		"csrf_token": GetCSRFToken(c), // Provide new token for retry
	}

	// Log the error if configured
	if config.LogErrors {
		// TODO: Integrate with logging system
		// log.Warn("CSRF Error", "type", errorType, "message", message, "path", c.Request.URL.Path)
	}

	helpers.Error(c, http.StatusForbidden, friendlyMessage)
	c.JSON(http.StatusForbidden, response)
	c.Abort()
}

// DefaultWebCSRFErrorHandler handles CSRF errors for web requests
func DefaultWebCSRFErrorHandler(c *gin.Context, errorType CSRFErrorType, message string) {
	config := DefaultCSRFErrorHandlerConfig()

	// Get friendly message
	friendlyMessage := config.CustomMessages[errorType]

	// Add error message to flash
	if sess := sessions.Default(c); sess != nil {
		sess.AddFlash(friendlyMessage, "error")
		sess.Save()
	}

	// Log the error if configured
	if config.LogErrors {
		// TODO: Integrate with logging system
		// log.Warn("CSRF Error", "type", errorType, "message", message, "path", c.Request.URL.Path)
	}

	// Determine redirect URL
	redirectURL := config.RedirectURL
	if config.UseReferer {
		if referer := c.GetHeader("Referer"); referer != "" {
			redirectURL = referer
		}
	}

	c.Redirect(http.StatusFound, redirectURL)
	c.Abort()
}

// FriendlyCSRFErrorHandler creates a user-friendly CSRF error handler
func FriendlyCSRFErrorHandler() func(*gin.Context, string) {
	return CreateCSRFErrorHandler(CSRFErrorHandlerConfig{
		RedirectURL:          "/",
		UseReferer:           true,
		ShowFriendlyMessages: true,
		LogErrors:            true,
		CustomMessages: map[CSRFErrorType]string{
			CSRFErrorMissing:  "Oops! It looks like your session has expired. Please refresh the page and try again.",
			CSRFErrorMismatch: "Security check failed. Please refresh the page and try again.",
			CSRFErrorExpired:  "Your session has expired for security reasons. Please refresh the page and try again.",
			CSRFErrorInvalid:  "Something went wrong with the security check. Please refresh the page and try again.",
		},
	})
}

// StrictCSRFErrorHandler creates a strict CSRF error handler
func StrictCSRFErrorHandler() func(*gin.Context, string) {
	return CreateCSRFErrorHandler(CSRFErrorHandlerConfig{
		RedirectURL:          "/auth/login",
		UseReferer:           false,
		ShowFriendlyMessages: false,
		LogErrors:            true,
		CustomMessages: map[CSRFErrorType]string{
			CSRFErrorMissing:  "CSRF token missing",
			CSRFErrorMismatch: "CSRF token mismatch",
			CSRFErrorExpired:  "CSRF token expired",
			CSRFErrorInvalid:  "Invalid CSRF token",
		},
	})
}

// DevelopmentCSRFErrorHandler creates a development-friendly CSRF error handler
func DevelopmentCSRFErrorHandler() func(*gin.Context, string) {
	return CreateCSRFErrorHandler(CSRFErrorHandlerConfig{
		RedirectURL:          "/",
		UseReferer:           true,
		ShowFriendlyMessages: true,
		LogErrors:            true,
		CustomMessages: map[CSRFErrorType]string{
			CSRFErrorMissing:  "CSRF token is missing. Make sure to include the CSRF token in your form or AJAX request.",
			CSRFErrorMismatch: "CSRF token mismatch. The token in your request doesn't match the one in the session.",
			CSRFErrorExpired:  "CSRF token has expired. Generate a new token or refresh the page.",
			CSRFErrorInvalid:  "Invalid CSRF token format. Check your token generation logic.",
		},
		JSONErrorHandler: func(c *gin.Context, errorType CSRFErrorType, message string) {
			response := gin.H{
				"error": gin.H{
					"type":    string(errorType),
					"message": message,
					"code":    "CSRF_ERROR",
					"debug": gin.H{
						"path":         c.Request.URL.Path,
						"method":       c.Request.Method,
						"user_agent":   c.GetHeader("User-Agent"),
						"content_type": c.GetHeader("Content-Type"),
						"referer":      c.GetHeader("Referer"),
					},
				},
				"csrf_token": GetCSRFToken(c),
			}
			c.JSON(http.StatusForbidden, response)
			c.Abort()
		},
	})
}

// CSRFErrorWithRetry creates an error handler that provides retry mechanisms
func CSRFErrorWithRetry() func(*gin.Context, string) {
	return func(c *gin.Context, message string) {
		errorType := determineCSRFErrorType(message)

		// Generate a new CSRF token for retry
		newToken := RegenerateCSRFToken(c)

		if isJSONRequest(c) {
			response := gin.H{
				"error": gin.H{
					"type":    string(errorType),
					"message": "Security token error. A new token has been generated.",
					"code":    "CSRF_ERROR",
					"retry":   true,
				},
				"csrf_token": newToken,
				"meta": gin.H{
					"csrf_token": newToken,
				},
			}
			c.JSON(http.StatusForbidden, response)
		} else {
			// For web requests, redirect back with new token
			if sess := sessions.Default(c); sess != nil {
				sess.AddFlash("Security check failed. Please try again.", "warning")
				sess.Save()
			}

			referer := c.GetHeader("Referer")
			if referer == "" {
				referer = "/"
			}
			c.Redirect(http.StatusFound, referer)
		}
		c.Abort()
	}
}

// CSRFErrorLogger logs CSRF errors for security monitoring
type CSRFErrorLogger struct {
	// TODO: Integrate with actual logging system
}

// LogCSRFError logs a CSRF error
func (l *CSRFErrorLogger) LogCSRFError(c *gin.Context, errorType CSRFErrorType, message string) {
	// TODO: Implement actual logging
	// This should log to security logs for monitoring
	// Example data to log:
	// - Timestamp
	// - IP address
	// - User agent
	// - Request path
	// - Error type
	// - User ID (if authenticated)
	// - Session ID
}

// CSRFErrorMetrics tracks CSRF error metrics
type CSRFErrorMetrics struct {
	// TODO: Integrate with metrics system
}

// RecordCSRFError records a CSRF error for metrics
func (m *CSRFErrorMetrics) RecordCSRFError(c *gin.Context, errorType CSRFErrorType) {
	// TODO: Implement metrics recording
	// This should track:
	// - Error count by type
	// - Error rate over time
	// - Top paths with CSRF errors
	// - User agents with high error rates
}
