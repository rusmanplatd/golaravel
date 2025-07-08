package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// CSRFRotationConfig represents configuration for CSRF token rotation
type CSRFRotationConfig struct {
	// SensitiveActions are URL patterns that should trigger token rotation
	SensitiveActions []string
	// RotateOnSuccess determines if rotation should only happen on successful responses
	RotateOnSuccess bool
	// SuccessStatusCodes defines what status codes are considered successful
	SuccessStatusCodes []int
	// Skipper allows skipping rotation for specific requests
	Skipper func(*gin.Context) bool
}

// DefaultCSRFRotationConfig returns default CSRF rotation configuration
func DefaultCSRFRotationConfig() CSRFRotationConfig {
	return CSRFRotationConfig{
		SensitiveActions: []string{
			"/auth/login",
			"/auth/logout",
			"/auth/change-password",
			"/auth/reset-password",
			"/admin/users",
			"/admin/roles",
			"/admin/permissions",
			"/admin/settings",
			"/password/",
			"/email/verify",
		},
		RotateOnSuccess: true,
		SuccessStatusCodes: []int{
			http.StatusOK,
			http.StatusCreated,
			http.StatusAccepted,
			http.StatusNoContent,
			http.StatusFound,    // 302 redirects
			http.StatusSeeOther, // 303 redirects
		},
		Skipper: nil,
	}
}

// CSRFRotationMiddleware creates middleware that rotates CSRF tokens after sensitive operations
func CSRFRotationMiddleware(config ...CSRFRotationConfig) gin.HandlerFunc {
	cfg := DefaultCSRFRotationConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// Skip if skipper function returns true
		if cfg.Skipper != nil && cfg.Skipper(c) {
			c.Next()
			return
		}

		// Process the request first
		c.Next()

		// Check if this was a sensitive action
		shouldRotate := false
		requestPath := c.Request.URL.Path

		for _, action := range cfg.SensitiveActions {
			if strings.Contains(requestPath, action) ||
				strings.HasPrefix(requestPath, action) {
				shouldRotate = true
				break
			}
		}

		if !shouldRotate {
			return
		}

		// Check if we should only rotate on successful responses
		if cfg.RotateOnSuccess {
			statusCode := c.Writer.Status()
			isSuccessful := false

			for _, successCode := range cfg.SuccessStatusCodes {
				if statusCode == successCode {
					isSuccessful = true
					break
				}
			}

			if !isSuccessful {
				return
			}
		}

		// Rotate the CSRF token
		RegenerateCSRFToken(c)
	})
}

// CSRFRotationWithConfig creates CSRF rotation middleware with custom configuration
func CSRFRotationWithConfig(config CSRFRotationConfig) gin.HandlerFunc {
	return CSRFRotationMiddleware(config)
}

// CSRFRotationForActions creates CSRF rotation middleware for specific actions
func CSRFRotationForActions(actions ...string) gin.HandlerFunc {
	config := DefaultCSRFRotationConfig()
	config.SensitiveActions = actions
	return CSRFRotationMiddleware(config)
}

// CSRFRotationForAuthActions creates CSRF rotation middleware for authentication actions
func CSRFRotationForAuthActions() gin.HandlerFunc {
	config := DefaultCSRFRotationConfig()
	config.SensitiveActions = []string{
		"/auth/login",
		"/auth/logout",
		"/auth/register",
		"/auth/change-password",
		"/auth/reset-password",
		"/auth/verify-email",
		"/password/reset",
		"/password/confirm",
		"/email/verify",
	}
	return CSRFRotationMiddleware(config)
}

// CSRFRotationForAdminActions creates CSRF rotation middleware for admin actions
func CSRFRotationForAdminActions() gin.HandlerFunc {
	config := DefaultCSRFRotationConfig()
	config.SensitiveActions = []string{
		"/admin/users",
		"/admin/roles",
		"/admin/permissions",
		"/admin/settings",
		"/admin/tenants",
	}
	return CSRFRotationMiddleware(config)
}

// CSRFRotationSkipperFunc defines a function to skip CSRF rotation
type CSRFRotationSkipperFunc func(*gin.Context) bool

// SkipCSRFRotationForGET skips CSRF rotation for GET requests
func SkipCSRFRotationForGET(c *gin.Context) bool {
	return c.Request.Method == http.MethodGet
}

// SkipCSRFRotationForAPI skips CSRF rotation for API routes
func SkipCSRFRotationForAPI(c *gin.Context) bool {
	return strings.HasPrefix(c.Request.URL.Path, "/api/")
}

// SkipCSRFRotationForPaths skips CSRF rotation for specific paths
func SkipCSRFRotationForPaths(paths ...string) CSRFRotationSkipperFunc {
	return func(c *gin.Context) bool {
		for _, path := range paths {
			if strings.HasPrefix(c.Request.URL.Path, path) {
				return true
			}
		}
		return false
	}
}

// ConditionalCSRFRotation creates CSRF rotation middleware with conditions
func ConditionalCSRFRotation(condition func(*gin.Context) bool, actions ...string) gin.HandlerFunc {
	config := DefaultCSRFRotationConfig()
	if len(actions) > 0 {
		config.SensitiveActions = actions
	}

	// Wrap the condition as a skipper (inverse logic)
	config.Skipper = func(c *gin.Context) bool {
		return !condition(c)
	}

	return CSRFRotationMiddleware(config)
}

// RotateCSRFOnUserActions creates CSRF rotation for user-specific actions
func RotateCSRFOnUserActions() gin.HandlerFunc {
	return ConditionalCSRFRotation(
		func(c *gin.Context) bool {
			// Only rotate for authenticated users
			_, exists := c.Get("user_id")
			return exists
		},
		"/profile",
		"/settings",
		"/password",
		"/security",
	)
}

// RotateCSRFOnAdminActions creates CSRF rotation for admin-specific actions
func RotateCSRFOnAdminActions() gin.HandlerFunc {
	return ConditionalCSRFRotation(
		func(c *gin.Context) bool {
			// Only rotate for admin users
			user, exists := c.Get("user")
			if !exists {
				return false
			}

			// Check if user has admin role (this would need proper implementation)
			// For now, just check if user exists
			return user != nil
		},
		"/admin/",
	)
}
