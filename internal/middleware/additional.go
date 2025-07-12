package middleware

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tdewolff/minify/v2"
	"github.com/tdewolff/minify/v2/css"
	"github.com/tdewolff/minify/v2/html"
	"github.com/tdewolff/minify/v2/js"
	minifyJson "github.com/tdewolff/minify/v2/json"
)

// RedirectIfAuthenticated redirects authenticated users away from guest-only routes
func RedirectIfAuthenticated() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if user is authenticated
		if user, exists := c.Get("user"); exists && user != nil {
			// Redirect to dashboard or home page
			redirectURL := c.DefaultQuery("redirect", "/dashboard")
			c.Redirect(http.StatusFound, redirectURL)
			c.Abort()
			return
		}
		c.Next()
	}
}

// JSONResponseMiddleware ensures API responses are in JSON format
func JSONResponseMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Set JSON content type
		c.Header("Content-Type", "application/json")

		// Continue to next middleware
		c.Next()

		// If no response was written, send a default JSON response
		if c.Writer.Status() == http.StatusOK && c.Writer.Size() == 0 {
			c.JSON(http.StatusOK, gin.H{
				"success": true,
				"message": "Request processed successfully",
			})
		}
	}
}

// CacheMiddleware provides HTTP caching with configurable TTL
func CacheMiddleware(ttlSeconds int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only cache GET requests
		if c.Request.Method != http.MethodGet {
			c.Next()
			return
		}

		// Set cache headers
		c.Header("Cache-Control", fmt.Sprintf("public, max-age=%d", ttlSeconds))
		c.Header("Expires", time.Now().Add(time.Duration(ttlSeconds)*time.Second).Format(http.TimeFormat))

		// Add ETag for better caching
		etag := generateETag(c.Request.URL.Path)
		c.Header("ETag", etag)

		// Check if client has cached version
		if match := c.GetHeader("If-None-Match"); match == etag {
			c.Status(http.StatusNotModified)
			c.Abort()
			return
		}

		c.Next()
	}
}

// NoCacheMiddleware prevents caching of responses
func NoCacheMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
		c.Header("Pragma", "no-cache")
		c.Header("Expires", "0")
		c.Next()
	}
}

// MinifyResponseMiddleware minifies HTML, CSS, and JavaScript responses
func MinifyResponseMiddleware() gin.HandlerFunc {
	m := minify.New()
	m.AddFunc("text/css", css.Minify)
	m.AddFunc("text/html", html.Minify)
	m.AddFunc("application/javascript", js.Minify)
	m.AddFunc("application/json", minifyJson.Minify)

	return func(c *gin.Context) {
		// Create a custom response writer
		writer := &minifyResponseWriter{
			ResponseWriter: c.Writer,
			minifier:       m,
		}
		c.Writer = writer

		c.Next()

		// Minify the response if applicable
		writer.minifyAndWrite()
	}
}

// CompressionMiddleware provides gzip compression for responses
func CompressionMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if client accepts gzip
		if !strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
			c.Next()
			return
		}

		// Set compression headers
		c.Header("Content-Encoding", "gzip")
		c.Header("Vary", "Accept-Encoding")

		// Create gzip writer
		gz := gzip.NewWriter(c.Writer)
		defer gz.Close()

		// Wrap the response writer
		c.Writer = &gzipResponseWriter{
			ResponseWriter: c.Writer,
			Writer:         gz,
		}

		c.Next()
	}
}

// RequestLoggingMiddleware logs detailed request information
func RequestLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Log request details
		fmt.Printf("[REQUEST] %s %s - %s - %s\n",
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.GetHeader("User-Agent"))

		// Log request body for non-GET requests (be careful with sensitive data)
		if c.Request.Method != http.MethodGet && c.Request.ContentLength > 0 {
			body, _ := c.GetRawData()
			if len(body) > 0 && len(body) < 1024 { // Only log small bodies
				fmt.Printf("[REQUEST BODY] %s\n", string(body))
			}
			// Restore body for next middleware
			c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		}

		c.Next()

		// Log response time
		duration := time.Since(start)
		fmt.Printf("[REQUEST COMPLETED] %s %s - %d - %v\n",
			c.Request.Method,
			c.Request.URL.Path,
			c.Writer.Status(),
			duration)
	}
}

// ResponseLoggingMiddleware logs response information
func ResponseLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Create a custom response writer to capture response
		writer := &responseLoggingWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
		}
		c.Writer = writer

		c.Next()

		// Log response details
		fmt.Printf("[RESPONSE] %s %s - %d - %d bytes\n",
			c.Request.Method,
			c.Request.URL.Path,
			writer.Status(),
			writer.body.Len())

		// Log response body for debugging (be careful in production)
		if writer.body.Len() > 0 && writer.body.Len() < 1024 {
			fmt.Printf("[RESPONSE BODY] %s\n", writer.body.String())
		}
	}
}

// ValidateJSONMiddleware validates that request body is valid JSON
func ValidateJSONMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Only validate JSON content type
		contentType := c.GetHeader("Content-Type")
		if !strings.Contains(contentType, "application/json") {
			c.Next()
			return
		}

		// Read and validate JSON
		body, err := c.GetRawData()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Failed to read request body",
			})
			c.Abort()
			return
		}

		// Validate JSON format
		var jsonData interface{}
		if err := json.Unmarshal(body, &jsonData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid JSON format",
				"details": err.Error(),
			})
			c.Abort()
			return
		}

		// Restore body for next middleware
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))
		c.Next()
	}
}

// ValidateContentTypeMiddleware validates request content type
func ValidateContentTypeMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Skip for GET requests
		if c.Request.Method == http.MethodGet {
			c.Next()
			return
		}

		contentType := c.GetHeader("Content-Type")

		// Require content type for POST, PUT, PATCH
		if contentType == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Content-Type header is required",
			})
			c.Abort()
			return
		}

		// Validate common content types
		validTypes := []string{
			"application/json",
			"application/x-www-form-urlencoded",
			"multipart/form-data",
			"text/plain",
		}

		isValid := false
		for _, validType := range validTypes {
			if strings.Contains(contentType, validType) {
				isValid = true
				break
			}
		}

		if !isValid {
			c.JSON(http.StatusUnsupportedMediaType, gin.H{
				"error":           "Unsupported content type",
				"supported_types": validTypes,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// Helper types and functions

type minifyResponseWriter struct {
	gin.ResponseWriter
	minifier *minify.M
	body     bytes.Buffer
}

func (w *minifyResponseWriter) Write(data []byte) (int, error) {
	return w.body.Write(data)
}

func (w *minifyResponseWriter) minifyAndWrite() {
	contentType := w.Header().Get("Content-Type")

	// Try to minify based on content type
	if minified, err := w.minifier.Bytes(contentType, w.body.Bytes()); err == nil {
		w.ResponseWriter.Write(minified)
	} else {
		w.ResponseWriter.Write(w.body.Bytes())
	}
}

type gzipResponseWriter struct {
	gin.ResponseWriter
	Writer io.Writer
}

func (w *gzipResponseWriter) Write(data []byte) (int, error) {
	return w.Writer.Write(data)
}

type responseLoggingWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseLoggingWriter) Write(data []byte) (int, error) {
	w.body.Write(data)
	return w.ResponseWriter.Write(data)
}

// generateETag generates a simple ETag for caching
func generateETag(path string) string {
	// Simple ETag generation based on path and current time
	// In production, you might want to use content hash
	return fmt.Sprintf(`"%x"`, time.Now().Unix())
}

// RoleMiddleware checks if user has a specific role
func RoleMiddleware(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		// Convert to User interface for role checking
		user, ok := userInterface.(interface {
			HasRole(role string) bool
		})
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user type",
			})
			c.Abort()
			return
		}

		// Check user role
		if !user.HasRole(requiredRole) && requiredRole != "" {
			c.JSON(http.StatusForbidden, gin.H{
				"error":         "Insufficient permissions",
				"required_role": requiredRole,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// PermissionMiddleware checks if user has a specific permission
func PermissionMiddleware(requiredPermission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userInterface, exists := c.Get("user")
		if !exists {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "Authentication required",
			})
			c.Abort()
			return
		}

		// Convert to User interface for permission checking
		user, ok := userInterface.(interface {
			HasPermission(permission string) bool
		})
		if !ok {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Invalid user type",
			})
			c.Abort()
			return
		}

		// Check user permissions
		if !user.HasPermission(requiredPermission) && requiredPermission != "" {
			c.JSON(http.StatusForbidden, gin.H{
				"error":               "Insufficient permissions",
				"required_permission": requiredPermission,
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// Helper functions (these would be implemented based on your user model)

func isUserActive(user interface{}) bool {
	// Placeholder implementation
	// In a real application, you would check if the user account is active
	return true
}

// isEmailVerified checks if user's email is verified
func isEmailVerified(user interface{}) bool {
	// Type assertion to check if user has EmailVerifiedAt field
	if u, ok := user.(interface{ GetEmailVerifiedAt() *time.Time }); ok {
		return u.GetEmailVerifiedAt() != nil
	}
	return false
}

// GetAuthenticatedUser extracts the authenticated user ID from the gin context
func GetAuthenticatedUser(c *gin.Context) (string, bool) {
	// Try to get user from context
	if user, exists := c.Get("user"); exists && user != nil {
		// If user is a string (user ID), return it directly
		if userID, ok := user.(string); ok {
			return userID, true
		}

		// If user is a struct with ID field, extract the ID
		if u, ok := user.(interface{ GetID() string }); ok {
			return u.GetID(), true
		}

		// Try to get ID from user interface
		if u, ok := user.(interface{ ID() string }); ok {
			return u.ID(), true
		}
	}

	// Try to get user_id from context
	if userID, exists := c.Get("user_id"); exists && userID != nil {
		if id, ok := userID.(string); ok {
			return id, true
		}
	}

	// Try to get from Authorization header (JWT token)
	if authHeader := c.GetHeader("Authorization"); authHeader != "" {
		// Extract user ID from JWT token
		if userID := extractUserIDFromJWT(authHeader); userID != "" {
			return userID, true
		}
	}

	return "", false
}

// extractUserIDFromJWT extracts user ID from JWT token
func extractUserIDFromJWT(authHeader string) string {
	// This is a placeholder implementation
	// TODO: In a real implementation, you would:
	// 1. Parse the JWT token
	// 2. Validate the token
	// 3. Extract the user ID from the claims
	// For now, return empty string
	return ""
}
