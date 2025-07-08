package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// OAuthSecurityConfig holds configuration for OAuth security middleware
type OAuthSecurityConfig struct {
	SecurityService           *oauth.SecurityService
	EnableRateLimit           bool
	EnableGeoRestriction      bool
	EnableSuspiciousDetection bool
	SkipPaths                 []string
}

// OAuthSecurityMiddleware provides comprehensive security for OAuth endpoints
func OAuthSecurityMiddleware(config *OAuthSecurityConfig) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Skip security checks for certain paths
		path := ctx.Request.URL.Path
		for _, skipPath := range config.SkipPaths {
			if strings.HasPrefix(path, skipPath) {
				ctx.Next()
				return
			}
		}

		// Get client ID from various sources
		clientID := getClientIDFromRequest(ctx)

		// Rate limiting
		if config.EnableRateLimit {
			ip := ctx.ClientIP()
			if err := config.SecurityService.CheckRateLimit(ctx, ip, "oauth"); err != nil {
				config.SecurityService.LogSecurityEvent(ctx, "rate_limit_violation", "medium", map[string]interface{}{
					"error":     err.Error(),
					"path":      path,
					"client_id": clientID,
				})

				helpers.ErrorResponse(ctx, http.StatusTooManyRequests, "Rate limit exceeded", "")
				ctx.Abort()
				return
			}
		}

		// Geographic restrictions
		if config.EnableGeoRestriction {
			if err := config.SecurityService.CheckGeographicRestrictions(ctx, clientID); err != nil {
				helpers.ErrorResponse(ctx, http.StatusForbidden, "Access denied", err.Error())
				ctx.Abort()
				return
			}
		}

		// Suspicious activity detection
		if config.EnableSuspiciousDetection {
			userID := getUserIDFromRequest(ctx)
			if err := config.SecurityService.DetectSuspiciousActivity(ctx, userID, clientID); err != nil {
				// Log but don't block for suspicious activity (unless critical)
				severity := "medium"
				if strings.Contains(err.Error(), "too many") {
					severity = "high"
					helpers.ErrorResponse(ctx, http.StatusTooManyRequests, "Suspicious activity detected", "")
					ctx.Abort()
					return
				}

				config.SecurityService.LogSecurityEvent(ctx, "suspicious_activity", severity, map[string]interface{}{
					"error":     err.Error(),
					"path":      path,
					"client_id": clientID,
					"user_id":   userID,
				})
			}
		}

		// Log successful access
		config.SecurityService.LogSecurityEvent(ctx, "oauth_access", "low", map[string]interface{}{
			"path":      path,
			"method":    ctx.Request.Method,
			"client_id": clientID,
		})

		ctx.Next()
	}
}

// AuthenticationSecurityMiddleware provides security for authentication endpoints
func AuthenticationSecurityMiddleware(securityService *oauth.SecurityService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		path := ctx.Request.URL.Path

		// Skip for non-authentication paths
		if !isAuthenticationPath(path) {
			ctx.Next()
			return
		}

		// Rate limit authentication attempts
		ip := ctx.ClientIP()
		if err := securityService.CheckRateLimit(ctx, ip, "auth"); err != nil {
			securityService.LogSecurityEvent(ctx, "auth_rate_limit", "high", map[string]interface{}{
				"error": err.Error(),
				"path":  path,
			})

			helpers.ErrorResponse(ctx, http.StatusTooManyRequests, "Too many authentication attempts", "")
			ctx.Abort()
			return
		}

		// Check for suspicious authentication patterns
		userID := getUserIDFromRequest(ctx)
		if userID != "" {
			if err := securityService.DetectSuspiciousActivity(ctx, userID, ""); err != nil {
				securityService.LogSecurityEvent(ctx, "suspicious_auth", "medium", map[string]interface{}{
					"error":   err.Error(),
					"path":    path,
					"user_id": userID,
				})
			}
		}

		ctx.Next()

		// Log authentication results
		if ctx.Writer.Status() >= 400 {
			securityService.LogSecurityEvent(ctx, "authentication_failed", "medium", map[string]interface{}{
				"status_code": ctx.Writer.Status(),
				"path":        path,
				"user_id":     userID,
			})
		} else if ctx.Writer.Status() < 300 {
			securityService.LogSecurityEvent(ctx, "authentication_success", "low", map[string]interface{}{
				"status_code": ctx.Writer.Status(),
				"path":        path,
				"user_id":     userID,
			})
		}
	}
}

// ClientSecurityMiddleware provides security checks specific to OAuth clients
func ClientSecurityMiddleware(securityService *oauth.SecurityService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		clientID := getClientIDFromRequest(ctx)
		if clientID == "" {
			ctx.Next()
			return
		}

		// Rate limit per client
		if err := securityService.CheckRateLimit(ctx, clientID, "client"); err != nil {
			securityService.LogSecurityEvent(ctx, "client_rate_limit", "high", map[string]interface{}{
				"error":     err.Error(),
				"client_id": clientID,
			})

			helpers.ErrorResponse(ctx, http.StatusTooManyRequests, "Client rate limit exceeded", "")
			ctx.Abort()
			return
		}

		// Store client ID in context for other middleware
		ctx.Set("oauth_client_id", clientID)
		ctx.Next()
	}
}

// SecurityAuditMiddleware logs all OAuth-related requests for audit purposes
func SecurityAuditMiddleware(securityService *oauth.SecurityService) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Capture request details
		startTime := ctx.GetTime("start_time")
		if startTime.IsZero() {
			startTime = ctx.GetTime("request_start")
		}

		ctx.Next()

		// Log after request completion
		duration := ctx.GetDuration("duration")
		if duration == 0 {
			duration = ctx.GetDuration("request_duration")
		}

		details := map[string]interface{}{
			"method":      ctx.Request.Method,
			"path":        ctx.Request.URL.Path,
			"query":       ctx.Request.URL.RawQuery,
			"status_code": ctx.Writer.Status(),
			"user_agent":  ctx.GetHeader("User-Agent"),
			"referer":     ctx.GetHeader("Referer"),
		}

		if duration > 0 {
			details["duration_ms"] = duration.Milliseconds()
		}

		// Add user and client info if available
		if userID := getUserIDFromRequest(ctx); userID != "" {
			details["user_id"] = userID
		}
		if clientID := getClientIDFromRequest(ctx); clientID != "" {
			details["client_id"] = clientID
		}

		// Determine event type based on path and status
		eventType := "oauth_request"
		severity := "low"

		if strings.Contains(ctx.Request.URL.Path, "/token") {
			eventType = "token_request"
		} else if strings.Contains(ctx.Request.URL.Path, "/authorize") {
			eventType = "authorization_request"
		} else if strings.Contains(ctx.Request.URL.Path, "/revoke") {
			eventType = "token_revocation"
			severity = "medium"
		}

		if ctx.Writer.Status() >= 400 {
			severity = "medium"
			if ctx.Writer.Status() >= 500 {
				severity = "high"
			}
		}

		securityService.LogSecurityEvent(ctx, eventType, severity, details)
	}
}

// Helper functions

func getClientIDFromRequest(ctx *gin.Context) string {
	// Try to get from context first
	if clientID, exists := ctx.Get("oauth_client_id"); exists {
		if id, ok := clientID.(string); ok {
			return id
		}
	}

	// Try form data
	if clientID := ctx.PostForm("client_id"); clientID != "" {
		return clientID
	}

	// Try query parameters
	if clientID := ctx.Query("client_id"); clientID != "" {
		return clientID
	}

	// Try JSON body
	var body struct {
		ClientID string `json:"client_id"`
	}
	if err := ctx.ShouldBindJSON(&body); err == nil && body.ClientID != "" {
		return body.ClientID
	}

	// Try Authorization header (Basic auth)
	if auth := ctx.GetHeader("Authorization"); auth != "" {
		if strings.HasPrefix(auth, "Basic ") {
			// Could decode and extract client ID, but this is more complex
			// For now, just indicate that basic auth was used
			return "basic_auth"
		}
	}

	return ""
}

func getUserIDFromRequest(ctx *gin.Context) string {
	// Try to get from authenticated user context
	if user, exists := ctx.Get("user"); exists {
		if userModel, ok := user.(interface{ GetID() string }); ok {
			return userModel.GetID()
		}
		// Try casting to common user types
		if userMap, ok := user.(map[string]interface{}); ok {
			if id, exists := userMap["id"]; exists {
				if idStr, ok := id.(string); ok {
					return idStr
				}
			}
		}
	}

	// Try to get from JWT claims
	if claims, exists := ctx.Get("jwt_claims"); exists {
		if claimsMap, ok := claims.(map[string]interface{}); ok {
			if sub, exists := claimsMap["sub"]; exists {
				if subStr, ok := sub.(string); ok {
					return subStr
				}
			}
		}
	}

	// Try form data for login requests
	if ctx.Request.Method == "POST" {
		if userID := ctx.PostForm("user_id"); userID != "" {
			return userID
		}
		if email := ctx.PostForm("email"); email != "" {
			return "email:" + email // Prefix to indicate this is an email
		}
		if username := ctx.PostForm("username"); username != "" {
			return "username:" + username
		}
	}

	return ""
}

func isAuthenticationPath(path string) bool {
	authPaths := []string{
		"/auth/login",
		"/auth/register",
		"/oauth/token",
		"/oauth/authorize",
		"/api/auth/login",
		"/api/auth/register",
	}

	for _, authPath := range authPaths {
		if strings.HasPrefix(path, authPath) {
			return true
		}
	}

	return false
}
