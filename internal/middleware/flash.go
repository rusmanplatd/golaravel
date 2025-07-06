package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// FlashMessage represents a flash message
type FlashMessage struct {
	Type    string      `json:"type"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// FlashMessageType represents different types of flash messages
type FlashMessageType string

const (
	FlashSuccess FlashMessageType = "success"
	FlashError   FlashMessageType = "error"
	FlashWarning FlashMessageType = "warning"
	FlashInfo    FlashMessageType = "info"
)

// FlashConfig represents flash message configuration
type FlashConfig struct {
	SessionKey     string
	CookieName     string
	CookiePath     string
	CookieDomain   string
	CookieSecure   bool
	CookieHTTPOnly bool
	CookieSameSite http.SameSite
	CookieMaxAge   int
	UseCookies     bool
	UseSession     bool
}

// DefaultFlashConfig returns default flash message configuration
func DefaultFlashConfig() FlashConfig {
	return FlashConfig{
		SessionKey:     "_flash",
		CookieName:     "flash_messages",
		CookiePath:     "/",
		CookieDomain:   "",
		CookieSecure:   false,
		CookieHTTPOnly: true,
		CookieSameSite: http.SameSiteLaxMode,
		CookieMaxAge:   3600, // 1 hour
		UseCookies:     true,
		UseSession:     true,
	}
}

// FlashMiddleware creates flash message middleware
func FlashMiddleware(config ...FlashConfig) gin.HandlerFunc {
	cfg := DefaultFlashConfig()
	if len(config) > 0 {
		cfg = config[0]
	}

	return gin.HandlerFunc(func(c *gin.Context) {
		// Load existing flash messages
		messages := loadFlashMessages(c, cfg)

		// Store messages in context for templates
		c.Set("flash_messages", messages)

		// Add flash helper functions to context
		c.Set("flash", &FlashHelper{
			context: c,
			config:  cfg,
		})

		// Process request
		c.Next()

		// Clear flash messages after request (they've been displayed)
		clearFlashMessages(c, cfg)
	})
}

// FlashHelper provides helper methods for flash messages
type FlashHelper struct {
	context *gin.Context
	config  FlashConfig
}

// Success adds a success flash message
func (f *FlashHelper) Success(message string, data ...interface{}) {
	f.addFlashMessage(FlashSuccess, message, data...)
}

// Error adds an error flash message
func (f *FlashHelper) Error(message string, data ...interface{}) {
	f.addFlashMessage(FlashError, message, data...)
}

// Warning adds a warning flash message
func (f *FlashHelper) Warning(message string, data ...interface{}) {
	f.addFlashMessage(FlashWarning, message, data...)
}

// Info adds an info flash message
func (f *FlashHelper) Info(message string, data ...interface{}) {
	f.addFlashMessage(FlashInfo, message, data...)
}

// With adds a custom flash message
func (f *FlashHelper) With(messageType string, message string, data ...interface{}) {
	f.addFlashMessage(FlashMessageType(messageType), message, data...)
}

// addFlashMessage adds a flash message to storage
func (f *FlashHelper) addFlashMessage(messageType FlashMessageType, message string, data ...interface{}) {
	flashMessage := FlashMessage{
		Type:    string(messageType),
		Message: message,
	}

	if len(data) > 0 {
		flashMessage.Data = data[0]
	}

	// Get existing messages
	messages := loadFlashMessages(f.context, f.config)
	messages = append(messages, flashMessage)

	// Store updated messages
	storeFlashMessages(f.context, messages, f.config)
}

// loadFlashMessages loads flash messages from storage
func loadFlashMessages(c *gin.Context, config FlashConfig) []FlashMessage {
	var messages []FlashMessage

	// Try to load from session first
	if config.UseSession {
		if sess, exists := GetSession(c); exists {
			if flashData := sess.GetString(config.SessionKey); flashData != "" {
				var sessionMessages []FlashMessage
				if err := json.Unmarshal([]byte(flashData), &sessionMessages); err == nil {
					messages = append(messages, sessionMessages...)
				}
			}
		}
	}

	// Try to load from cookies if no session messages
	if config.UseCookies && len(messages) == 0 {
		if cookieValue, err := c.Cookie(config.CookieName); err == nil && cookieValue != "" {
			var cookieMessages []FlashMessage
			if err := json.Unmarshal([]byte(cookieValue), &cookieMessages); err == nil {
				messages = append(messages, cookieMessages...)
			}
		}
	}

	return messages
}

// storeFlashMessages stores flash messages to storage
func storeFlashMessages(c *gin.Context, messages []FlashMessage, config FlashConfig) {
	if len(messages) == 0 {
		return
	}

	messagesJSON, err := json.Marshal(messages)
	if err != nil {
		return
	}

	// Store in session
	if config.UseSession {
		if sess, exists := GetSession(c); exists {
			sess.Put(config.SessionKey, string(messagesJSON))
		}
	}

	// Store in cookies as backup
	if config.UseCookies {
		c.SetCookie(
			config.CookieName,
			string(messagesJSON),
			config.CookieMaxAge,
			config.CookiePath,
			config.CookieDomain,
			config.CookieSecure,
			config.CookieHTTPOnly,
		)
	}
}

// clearFlashMessages clears flash messages from storage
func clearFlashMessages(c *gin.Context, config FlashConfig) {
	// Clear from session
	if config.UseSession {
		if sess, exists := GetSession(c); exists {
			sess.Remove(config.SessionKey)
		}
	}

	// Clear from cookies
	if config.UseCookies {
		c.SetCookie(
			config.CookieName,
			"",
			-1, // Expire immediately
			config.CookiePath,
			config.CookieDomain,
			config.CookieSecure,
			config.CookieHTTPOnly,
		)
	}
}

// GetFlashMessages returns flash messages from context
func GetFlashMessages(c *gin.Context) []FlashMessage {
	if messages, exists := c.Get("flash_messages"); exists {
		if flashMessages, ok := messages.([]FlashMessage); ok {
			return flashMessages
		}
	}
	return []FlashMessage{}
}

// GetFlashHelper returns flash helper from context
func GetFlashHelper(c *gin.Context) *FlashHelper {
	if helper, exists := c.Get("flash"); exists {
		if flashHelper, ok := helper.(*FlashHelper); ok {
			return flashHelper
		}
	}
	return nil
}

// HasFlashMessages checks if there are any flash messages
func HasFlashMessages(c *gin.Context) bool {
	messages := GetFlashMessages(c)
	return len(messages) > 0
}

// GetFlashMessagesByType returns flash messages of a specific type
func GetFlashMessagesByType(c *gin.Context, messageType FlashMessageType) []FlashMessage {
	messages := GetFlashMessages(c)
	var filtered []FlashMessage

	for _, message := range messages {
		if message.Type == string(messageType) {
			filtered = append(filtered, message)
		}
	}

	return filtered
}

// FlashRedirect redirects with flash messages
func FlashRedirect(c *gin.Context, location string, messageType FlashMessageType, message string, data ...interface{}) {
	// Add flash message
	if helper := GetFlashHelper(c); helper != nil {
		helper.addFlashMessage(messageType, message, data...)
	}

	// Redirect
	c.Redirect(http.StatusFound, location)
}

// FlashSuccessRedirect redirects with success message
func FlashSuccessRedirect(c *gin.Context, location string, message string, data ...interface{}) {
	FlashRedirect(c, location, FlashSuccess, message, data...)
}

// FlashErrorRedirect redirects with error message
func FlashErrorRedirect(c *gin.Context, location string, message string, data ...interface{}) {
	FlashRedirect(c, location, FlashError, message, data...)
}

// FlashWarningRedirect redirects with warning message
func FlashWarningRedirect(c *gin.Context, location string, message string, data ...interface{}) {
	FlashRedirect(c, location, FlashWarning, message, data...)
}

// FlashInfoRedirect redirects with info message
func FlashInfoRedirect(c *gin.Context, location string, message string, data ...interface{}) {
	FlashRedirect(c, location, FlashInfo, message, data...)
}

// FlashWithErrors redirects with validation errors
func FlashWithErrors(c *gin.Context, location string, errors map[string]string) {
	if helper := GetFlashHelper(c); helper != nil {
		helper.addFlashMessage(FlashError, "Please fix the following errors:", errors)
	}
	c.Redirect(http.StatusFound, location)
}

// FlashWithInput redirects with old input data
func FlashWithInput(c *gin.Context, location string) {
	// Get form data
	input := make(map[string]interface{})

	// Get POST form data
	if c.Request.Method == http.MethodPost {
		if err := c.Request.ParseForm(); err == nil {
			for key, values := range c.Request.PostForm {
				if len(values) > 0 {
					input[key] = values[0]
				}
			}
		}
	}

	// Get query parameters
	for key, values := range c.Request.URL.Query() {
		if len(values) > 0 {
			input[key] = values[0]
		}
	}

	// Store input in flash
	if helper := GetFlashHelper(c); helper != nil {
		helper.addFlashMessage(FlashInfo, "old_input", input)
	}

	c.Redirect(http.StatusFound, location)
}

// GetOldInput returns old input data from flash messages
func GetOldInput(c *gin.Context, key string, defaultValue ...string) string {
	messages := GetFlashMessages(c)

	for _, message := range messages {
		if message.Message == "old_input" && message.Data != nil {
			if inputData, ok := message.Data.(map[string]interface{}); ok {
				if value, exists := inputData[key]; exists {
					if strValue, ok := value.(string); ok {
						return strValue
					}
				}
			}
		}
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}

	return ""
}

// HasOldInput checks if old input exists for a key
func HasOldInput(c *gin.Context, key string) bool {
	return GetOldInput(c, key) != ""
}

// FlashMessageMiddleware is an alias for FlashMiddleware for backward compatibility
func FlashMessageMiddleware(config ...FlashConfig) gin.HandlerFunc {
	return FlashMiddleware(config...)
}

// WithFlash adds flash functionality to a handler
func WithFlash(handler gin.HandlerFunc, config ...FlashConfig) gin.HandlerFunc {
	flashMiddleware := FlashMiddleware(config...)
	return gin.HandlerFunc(func(c *gin.Context) {
		flashMiddleware(c)
		if !c.IsAborted() {
			handler(c)
		}
	})
}

// FlashJSON returns JSON response with flash messages
func FlashJSON(c *gin.Context, statusCode int, data interface{}) {
	response := gin.H{
		"data":     data,
		"messages": GetFlashMessages(c),
	}
	c.JSON(statusCode, response)
}

// FlashErrorJSON returns JSON error response with flash messages
func FlashErrorJSON(c *gin.Context, statusCode int, message string, errors ...interface{}) {
	response := gin.H{
		"error":    message,
		"messages": GetFlashMessages(c),
	}

	if len(errors) > 0 {
		response["errors"] = errors[0]
	}

	c.JSON(statusCode, response)
}

// FlashTemplate renders template with flash messages
func FlashTemplate(c *gin.Context, name string, data interface{}) {
	templateData := gin.H{
		"flash_messages": GetFlashMessages(c),
	}

	if data != nil {
		if dataMap, ok := data.(gin.H); ok {
			for key, value := range dataMap {
				templateData[key] = value
			}
		} else if dataMap, ok := data.(map[string]interface{}); ok {
			for key, value := range dataMap {
				templateData[key] = value
			}
		} else {
			templateData["data"] = data
		}
	}

	c.HTML(http.StatusOK, name, templateData)
}

// ConditionalFlashMiddleware applies flash middleware conditionally
func ConditionalFlashMiddleware(condition func(*gin.Context) bool, config ...FlashConfig) gin.HandlerFunc {
	flashMiddleware := FlashMiddleware(config...)

	return gin.HandlerFunc(func(c *gin.Context) {
		if condition(c) {
			flashMiddleware(c)
		} else {
			c.Next()
		}
	})
}

// FlashForWebRoutes applies flash middleware only for web routes
func FlashForWebRoutes(config ...FlashConfig) gin.HandlerFunc {
	return ConditionalFlashMiddleware(func(c *gin.Context) bool {
		// Apply flash middleware for non-API routes
		return !strings.HasPrefix(c.Request.URL.Path, "/api/")
	}, config...)
}

// FlashMessageCount returns the count of flash messages
func FlashMessageCount(c *gin.Context) int {
	return len(GetFlashMessages(c))
}

// FlashMessageCountByType returns the count of flash messages by type
func FlashMessageCountByType(c *gin.Context, messageType FlashMessageType) int {
	return len(GetFlashMessagesByType(c, messageType))
}

// ClearFlashMessages manually clears flash messages
func ClearFlashMessages(c *gin.Context) {
	c.Set("flash_messages", []FlashMessage{})
}

// AddFlashMessage manually adds a flash message
func AddFlashMessage(c *gin.Context, messageType FlashMessageType, message string, data ...interface{}) {
	if helper := GetFlashHelper(c); helper != nil {
		helper.addFlashMessage(messageType, message, data...)
	}
}

// FlashMessageExists checks if a flash message exists
func FlashMessageExists(c *gin.Context, messageType FlashMessageType, message string) bool {
	messages := GetFlashMessagesByType(c, messageType)
	for _, msg := range messages {
		if msg.Message == message {
			return true
		}
	}
	return false
}
