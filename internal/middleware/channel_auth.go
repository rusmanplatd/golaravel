package middleware

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// ChannelAuthConfig holds configuration for channel authentication
type ChannelAuthConfig struct {
	SecretKey          string
	AppKey             string
	TokenExpiry        time.Duration
	AllowedOrigins     []string
	RequireHTTPS       bool
	EnableCORS         bool
	MaxChannelsPerUser int
}

// DefaultChannelAuthConfig returns default configuration
func DefaultChannelAuthConfig() *ChannelAuthConfig {
	return &ChannelAuthConfig{
		SecretKey:          "your-secret-key-here", // Should come from environment
		AppKey:             "app-key",              // Should come from environment
		TokenExpiry:        24 * time.Hour,
		AllowedOrigins:     []string{"*"},
		RequireHTTPS:       false, // Should be true in production
		EnableCORS:         true,
		MaxChannelsPerUser: 100,
	}
}

// ChannelAuthMiddleware provides authentication for private and presence channels
type ChannelAuthMiddleware struct {
	config *ChannelAuthConfig
	logger logger.Logger
}

// NewChannelAuthMiddleware creates a new channel authentication middleware
func NewChannelAuthMiddleware(config *ChannelAuthConfig, logger logger.Logger) *ChannelAuthMiddleware {
	if config == nil {
		config = DefaultChannelAuthConfig()
	}

	return &ChannelAuthMiddleware{
		config: config,
		logger: logger,
	}
}

// AuthenticateChannel middleware for authenticating channel access
func (cam *ChannelAuthMiddleware) AuthenticateChannel() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Handle CORS preflight requests
		if cam.config.EnableCORS {
			cam.handleCORS(c)
			if c.Request.Method == "OPTIONS" {
				c.AbortWithStatus(http.StatusNoContent)
				return
			}
		}

		// Extract channel name from various sources
		channelName := cam.extractChannelName(c)
		if channelName == "" {
			helpers.ErrorResponse(c, http.StatusBadRequest, "Channel name required", nil)
			c.Abort()
			return
		}

		// Check if channel requires authentication
		if !cam.requiresAuth(channelName) {
			c.Set("channel_name", channelName)
			c.Set("channel_type", "public")
			c.Next()
			return
		}

		// Authenticate user
		userID, err := cam.authenticateUser(c)
		if err != nil {
			cam.logger.Error("Channel authentication failed",
				logger.String("channel", channelName),
				logger.ErrorField(err))
			helpers.ErrorResponse(c, http.StatusUnauthorized, "Authentication failed", err)
			c.Abort()
			return
		}

		// Authorize channel access
		if !cam.authorizeChannelAccess(userID, channelName) {
			cam.logger.Warn("Channel access denied",
				logger.String("user_id", userID),
				logger.String("channel", channelName))
			helpers.ErrorResponse(c, http.StatusForbidden, "Access denied to channel", nil)
			c.Abort()
			return
		}

		// Set context values
		c.Set("user_id", userID)
		c.Set("channel_name", channelName)
		c.Set("channel_type", cam.getChannelType(channelName))
		c.Set("authenticated", true)

		c.Next()
	}
}

// ValidateChannelAuth middleware for validating channel authentication signatures
func (cam *ChannelAuthMiddleware) ValidateChannelAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		var authRequest struct {
			SocketID    string `json:"socket_id" binding:"required"`
			ChannelName string `json:"channel_name" binding:"required"`
			Auth        string `json:"auth,omitempty"`
		}

		if err := c.ShouldBindJSON(&authRequest); err != nil {
			helpers.ErrorResponse(c, http.StatusBadRequest, "Invalid request format", err)
			c.Abort()
			return
		}

		// Validate auth signature for private/presence channels
		if cam.requiresAuth(authRequest.ChannelName) {
			userID, err := cam.authenticateUser(c)
			if err != nil {
				helpers.ErrorResponse(c, http.StatusUnauthorized, "Authentication required", err)
				c.Abort()
				return
			}

			// Validate auth signature
			expectedAuth := cam.generateChannelAuth(authRequest.SocketID, authRequest.ChannelName, userID)
			if authRequest.Auth != expectedAuth {
				helpers.ErrorResponse(c, http.StatusForbidden, "Invalid channel authentication", nil)
				c.Abort()
				return
			}

			c.Set("user_id", userID)
		}

		c.Set("socket_id", authRequest.SocketID)
		c.Set("channel_name", authRequest.ChannelName)
		c.Set("channel_type", cam.getChannelType(authRequest.ChannelName))

		c.Next()
	}
}

// RequireChannelAuth middleware that requires channel authentication
func (cam *ChannelAuthMiddleware) RequireChannelAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		channelName := c.GetString("channel_name")
		if channelName == "" {
			channelName = cam.extractChannelName(c)
		}

		if channelName == "" {
			helpers.ErrorResponse(c, http.StatusBadRequest, "Channel name required", nil)
			c.Abort()
			return
		}

		if cam.requiresAuth(channelName) {
			userID := c.GetString("user_id")
			if userID == "" {
				helpers.ErrorResponse(c, http.StatusUnauthorized, "Authentication required for private channel", nil)
				c.Abort()
				return
			}

			if !cam.authorizeChannelAccess(userID, channelName) {
				helpers.ErrorResponse(c, http.StatusForbidden, "Access denied to channel", nil)
				c.Abort()
				return
			}
		}

		c.Next()
	}
}

// Private helper methods

func (cam *ChannelAuthMiddleware) handleCORS(c *gin.Context) {
	origin := c.GetHeader("Origin")
	if cam.isAllowedOrigin(origin) {
		c.Header("Access-Control-Allow-Origin", origin)
	}
	c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Requested-With")
	c.Header("Access-Control-Allow-Credentials", "true")
	c.Header("Access-Control-Max-Age", "86400")
}

func (cam *ChannelAuthMiddleware) isAllowedOrigin(origin string) bool {
	if len(cam.config.AllowedOrigins) == 0 {
		return false
	}

	for _, allowed := range cam.config.AllowedOrigins {
		if allowed == "*" || allowed == origin {
			return true
		}
	}
	return false
}

func (cam *ChannelAuthMiddleware) extractChannelName(c *gin.Context) string {
	// Try URL parameter first
	if channel := c.Param("channel"); channel != "" {
		return channel
	}

	// Try query parameter
	if channel := c.Query("channel"); channel != "" {
		return channel
	}

	// Try from JSON body
	var body struct {
		Channel     string `json:"channel"`
		ChannelName string `json:"channel_name"`
	}
	if err := c.ShouldBindJSON(&body); err == nil {
		if body.Channel != "" {
			return body.Channel
		}
		if body.ChannelName != "" {
			return body.ChannelName
		}
	}

	return ""
}

func (cam *ChannelAuthMiddleware) requiresAuth(channelName string) bool {
	return strings.HasPrefix(channelName, "private-") || strings.HasPrefix(channelName, "presence-")
}

func (cam *ChannelAuthMiddleware) getChannelType(channelName string) string {
	if strings.HasPrefix(channelName, "private-") {
		return "private"
	}
	if strings.HasPrefix(channelName, "presence-") {
		return "presence"
	}
	return "public"
}

func (cam *ChannelAuthMiddleware) authenticateUser(c *gin.Context) (string, error) {
	// Try to get user ID from context (set by previous middleware)
	if userID, exists := c.Get("user_id"); exists {
		if uid, ok := userID.(string); ok && uid != "" {
			return uid, nil
		}
	}

	// Try to extract from JWT token
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		return "", fmt.Errorf("authorization header missing")
	}

	// Parse Bearer token
	tokenString := strings.TrimPrefix(authHeader, "Bearer ")
	if tokenString == authHeader {
		return "", fmt.Errorf("invalid authorization header format")
	}

	// Parse JWT token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(cam.config.SecretKey), nil
	})

	if err != nil {
		return "", fmt.Errorf("failed to parse token: %w", err)
	}

	if !token.Valid {
		return "", fmt.Errorf("invalid token")
	}

	// Extract user ID from claims
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", fmt.Errorf("invalid token claims")
	}

	userID, ok := claims["user_id"].(string)
	if !ok {
		return "", fmt.Errorf("user_id not found in token")
	}

	return userID, nil
}

func (cam *ChannelAuthMiddleware) authorizeChannelAccess(userID, channelName string) bool {
	// This is a simplified authorization logic
	// In a real application, you would check:
	// - User permissions
	// - Channel membership
	// - Role-based access control
	// - Custom authorization rules

	// For now, allow all authenticated users to access private channels
	if strings.HasPrefix(channelName, "private-") {
		return userID != "" && userID != "anonymous"
	}

	// For presence channels, check if user can join
	if strings.HasPrefix(channelName, "presence-") {
		return userID != "" && userID != "anonymous"
	}

	// Public channels are always accessible
	return true
}

func (cam *ChannelAuthMiddleware) generateChannelAuth(socketID, channelName, userID string) string {
	// Generate HMAC signature for channel authentication
	// This follows the Pusher protocol format
	stringToSign := fmt.Sprintf("%s:%s", socketID, channelName)

	// Add user data for presence channels
	if strings.HasPrefix(channelName, "presence-") {
		userData := fmt.Sprintf(`{"user_id":"%s","user_info":{"id":"%s"}}`, userID, userID)
		stringToSign = fmt.Sprintf("%s:%s", stringToSign, userData)
	}

	mac := hmac.New(sha256.New, []byte(cam.config.SecretKey))
	mac.Write([]byte(stringToSign))
	signature := hex.EncodeToString(mac.Sum(nil))

	return fmt.Sprintf("%s:%s", cam.config.AppKey, signature)
}

// Utility functions for creating middleware instances

// NewChannelAuthMiddlewareWithDefaults creates middleware with default configuration
func NewChannelAuthMiddlewareWithDefaults(logger logger.Logger) *ChannelAuthMiddleware {
	return NewChannelAuthMiddleware(DefaultChannelAuthConfig(), logger)
}

// ChannelAuthMiddlewareFromConfig creates middleware from configuration
func ChannelAuthMiddlewareFromConfig(secretKey, appKey string, logger logger.Logger) *ChannelAuthMiddleware {
	config := &ChannelAuthConfig{
		SecretKey:          secretKey,
		AppKey:             appKey,
		TokenExpiry:        24 * time.Hour,
		AllowedOrigins:     []string{"*"},
		RequireHTTPS:       false,
		EnableCORS:         true,
		MaxChannelsPerUser: 100,
	}
	return NewChannelAuthMiddleware(config, logger)
}
