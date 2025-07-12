package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// NotificationPreferencesMiddleware checks user notification preferences
func NotificationPreferencesMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get user ID from context (set by auth middleware)
		userID, exists := c.Get("user_id")
		if !exists {
			c.Next()
			return
		}

		// Get notification type and channel from request
		notificationType := c.Query("type")
		channel := c.Query("channel")

		if notificationType == "" || channel == "" {
			c.Next()
			return
		}

		// Get database connection
		db, exists := c.Get("db")
		if !exists {
			c.Next()
			return
		}

		gormDB, ok := db.(*gorm.DB)
		if !ok {
			c.Next()
			return
		}

		// Check user preferences
		var preference models.NotificationPreference
		err := gormDB.Where("user_id = ? AND channel = ?",
			userID, channel).First(&preference).Error

		if err != nil && err != gorm.ErrRecordNotFound {
			helpers.InternalServerError(c, "Failed to check notification preferences")
			c.Abort()
			return
		}

		// If preference exists, check channel-specific settings
		if err == nil {
			channelEnabled := true
			switch channel {
			case "mail":
				channelEnabled = preference.EmailEnabled
			case "slack":
				channelEnabled = preference.SlackEnabled
			case "browser":
				channelEnabled = preference.BrowserEnabled
			case "push":
				channelEnabled = preference.PushEnabled
			}

			if !channelEnabled {
				helpers.BadRequest(c, "Notifications disabled for this channel")
				c.Abort()
				return
			}

			// Check quiet hours if preference exists
			if preference.IsInQuietHours() {
				helpers.BadRequest(c, "Notification blocked due to quiet hours")
				c.Abort()
				return
			}
		}

		c.Next()
	})
}

// NotificationRateLimitMiddleware creates rate limiting for notifications
func NotificationRateLimitMiddleware(notificationsPerHour int, burstLimit int) gin.HandlerFunc {
	limiter := NewRateLimiter(float64(notificationsPerHour)/3600, burstLimit, time.Hour)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Get user ID from context
		userID, exists := c.Get("user_id")
		if !exists {
			// Fall back to IP if no user ID
			userID = c.ClientIP()
		}

		// Create rate limit key
		key := fmt.Sprintf("notification:%s", userID)

		// Get limiter for this key
		l := limiter.GetLimiter(key)

		// Check if request is allowed
		if !l.Allow() {
			helpers.TooManyRequests(c, "Notification rate limit exceeded")
			c.Abort()
			return
		}

		c.Next()
	})
}

// NotificationChannelRateLimitMiddleware creates rate limiting per channel
func NotificationChannelRateLimitMiddleware(notificationsPerHour int, burstLimit int) gin.HandlerFunc {
	limiter := NewRateLimiter(float64(notificationsPerHour)/3600, burstLimit, time.Hour)

	return gin.HandlerFunc(func(c *gin.Context) {
		// Get user ID and channel from context/request
		userID, exists := c.Get("user_id")
		if !exists {
			userID = c.ClientIP()
		}

		channel := c.Query("channel")
		if channel == "" {
			channel = "default"
		}

		// Create rate limit key
		key := fmt.Sprintf("notification:%s:%s", userID, channel)

		// Get limiter for this key
		l := limiter.GetLimiter(key)

		// Check if request is allowed
		if !l.Allow() {
			helpers.TooManyRequests(c, fmt.Sprintf("Notification rate limit exceeded for channel: %s", channel))
			c.Abort()
			return
		}

		c.Next()
	})
}

// NotificationValidationMiddleware validates notification requests
func NotificationValidationMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Check if this is a notification endpoint
		if !strings.Contains(c.Request.URL.Path, "/notifications") {
			c.Next()
			return
		}

		// For POST requests, validate the notification payload
		if c.Request.Method == http.MethodPost {
			var payload map[string]interface{}
			if err := c.ShouldBindJSON(&payload); err != nil {
				helpers.BadRequest(c, "Invalid notification payload")
				c.Abort()
				return
			}

			// Validate required fields
			if _, exists := payload["type"]; !exists {
				helpers.BadRequest(c, "Notification type is required")
				c.Abort()
				return
			}

			if _, exists := payload["message"]; !exists {
				helpers.BadRequest(c, "Notification message is required")
				c.Abort()
				return
			}

			if _, exists := payload["recipient_id"]; !exists {
				helpers.BadRequest(c, "Recipient ID is required")
				c.Abort()
				return
			}

			// Store validated payload in context for later use
			c.Set("notification_payload", payload)
		}

		c.Next()
	})
}

// NotificationContextMiddleware adds notification context to requests
func NotificationContextMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Create notification context
		ctx := context.WithValue(c.Request.Context(), "notification_request", true)
		ctx = context.WithValue(ctx, "request_id", c.GetHeader("X-Request-ID"))
		ctx = context.WithValue(ctx, "user_agent", c.GetHeader("User-Agent"))
		ctx = context.WithValue(ctx, "client_ip", c.ClientIP())

		// Update request context
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	})
}

// NotificationLoggingMiddleware logs notification requests
func NotificationLoggingMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Check if this is a notification endpoint
		if !strings.Contains(c.Request.URL.Path, "/notifications") {
			c.Next()
			return
		}

		start := time.Now()

		// Process request
		c.Next()

		// Log the request
		duration := time.Since(start)

		// Get user ID if available
		userID, _ := c.Get("user_id")

		// Log notification request
		logData := map[string]interface{}{
			"method":     c.Request.Method,
			"path":       c.Request.URL.Path,
			"status":     c.Writer.Status(),
			"duration":   duration.String(),
			"user_id":    userID,
			"client_ip":  c.ClientIP(),
			"user_agent": c.GetHeader("User-Agent"),
		}

		// Add notification-specific data
		if notificationType := c.Query("type"); notificationType != "" {
			logData["notification_type"] = notificationType
		}
		if channel := c.Query("channel"); channel != "" {
			logData["channel"] = channel
		}

		// TODO: In a real implementation, you would log this to your logging system
		fmt.Printf("Notification Request: %+v\n", logData)
	})
}

// NotificationPermissionMiddleware checks if user has permission to send notifications
func NotificationPermissionMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Check if this is a notification sending endpoint
		if c.Request.Method != http.MethodPost || !strings.Contains(c.Request.URL.Path, "/notifications/send") {
			c.Next()
			return
		}

		// Get user ID from context
		userID, exists := c.Get("user_id")
		if !exists {
			helpers.Unauthorized(c, "Authentication required")
			c.Abort()
			return
		}

		// Get database connection
		db, exists := c.Get("db")
		if !exists {
			helpers.InternalServerError(c, "Database connection not available")
			c.Abort()
			return
		}

		gormDB, ok := db.(*gorm.DB)
		if !ok {
			helpers.InternalServerError(c, "Invalid database connection")
			c.Abort()
			return
		}

		// Check if user has permission to send notifications
		var user models.User
		err := gormDB.Preload("Roles.Permissions").Where("id = ?", userID).First(&user).Error
		if err != nil {
			helpers.InternalServerError(c, "Failed to check user permissions")
			c.Abort()
			return
		}

		// Check for notification sending permission
		hasPermission := false
		for _, role := range user.Roles {
			for _, permission := range role.Permissions {
				if permission.Name == "send-notifications" || permission.Name == "admin" {
					hasPermission = true
					break
				}
			}
			if hasPermission {
				break
			}
		}

		if !hasPermission {
			helpers.Forbidden(c, "Insufficient permissions to send notifications")
			c.Abort()
			return
		}

		c.Next()
	})
}

// NotificationQuietHoursMiddleware checks quiet hours for notifications
func NotificationQuietHoursMiddleware() gin.HandlerFunc {
	return gin.HandlerFunc(func(c *gin.Context) {
		// Get recipient ID from request
		recipientID := c.Query("recipient_id")
		if recipientID == "" {
			// Try to get from POST body
			if payload, exists := c.Get("notification_payload"); exists {
				if payloadMap, ok := payload.(map[string]interface{}); ok {
					if rid, exists := payloadMap["recipient_id"]; exists {
						recipientID = fmt.Sprintf("%v", rid)
					}
				}
			}
		}

		if recipientID == "" {
			c.Next()
			return
		}

		// Get database connection
		db, exists := c.Get("db")
		if !exists {
			c.Next()
			return
		}

		gormDB, ok := db.(*gorm.DB)
		if !ok {
			c.Next()
			return
		}

		// Check recipient's quiet hours preferences
		var preferences []models.NotificationPreference
		err := gormDB.Where("user_id = ? AND quiet_hours_start IS NOT NULL AND quiet_hours_end IS NOT NULL",
			recipientID).Find(&preferences).Error

		if err != nil {
			c.Next()
			return
		}

		// Check if current time falls within any quiet hours
		for _, pref := range preferences {
			if pref.IsInQuietHours() {
				// Check if this is an urgent notification that should bypass quiet hours
				priority := c.Query("priority")
				if priority == "" {
					if payload, exists := c.Get("notification_payload"); exists {
						if payloadMap, ok := payload.(map[string]interface{}); ok {
							if p, exists := payloadMap["priority"]; exists {
								priority = fmt.Sprintf("%v", p)
							}
						}
					}
				}

				// Allow high priority notifications during quiet hours
				if priority != "" {
					if priorityInt, err := strconv.Atoi(priority); err == nil && priorityInt >= 8 {
						c.Next()
						return
					}
				}

				helpers.BadRequest(c, "Notification blocked due to recipient's quiet hours")
				c.Abort()
				return
			}
		}

		c.Next()
	})
}

// NotificationConfig represents notification middleware configuration
type NotificationConfig struct {
	EnablePreferences    bool
	EnableRateLimit      bool
	EnableQuietHours     bool
	EnableValidation     bool
	EnableLogging        bool
	EnablePermissions    bool
	NotificationsPerHour int
	BurstLimit           int
}

// DefaultNotificationConfig returns default notification middleware configuration
func DefaultNotificationConfig() NotificationConfig {
	return NotificationConfig{
		EnablePreferences:    true,
		EnableRateLimit:      true,
		EnableQuietHours:     true,
		EnableValidation:     true,
		EnableLogging:        true,
		EnablePermissions:    true,
		NotificationsPerHour: 100,
		BurstLimit:           10,
	}
}

// NotificationMiddlewareStack creates a complete notification middleware stack
func NotificationMiddlewareStack(config NotificationConfig) []gin.HandlerFunc {
	var middleware []gin.HandlerFunc

	// Add context middleware first
	middleware = append(middleware, NotificationContextMiddleware())

	// Add validation middleware
	if config.EnableValidation {
		middleware = append(middleware, NotificationValidationMiddleware())
	}

	// Add permission middleware
	if config.EnablePermissions {
		middleware = append(middleware, NotificationPermissionMiddleware())
	}

	// Add rate limiting middleware
	if config.EnableRateLimit {
		middleware = append(middleware, NotificationRateLimitMiddleware(config.NotificationsPerHour, config.BurstLimit))
	}

	// Add quiet hours middleware
	if config.EnableQuietHours {
		middleware = append(middleware, NotificationQuietHoursMiddleware())
	}

	// Add preferences middleware
	if config.EnablePreferences {
		middleware = append(middleware, NotificationPreferencesMiddleware())
	}

	// Add logging middleware last
	if config.EnableLogging {
		middleware = append(middleware, NotificationLoggingMiddleware())
	}

	return middleware
}
