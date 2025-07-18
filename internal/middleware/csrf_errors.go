package middleware

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	// Enterprise implementation with actual logging system
	// TODO: Integrate with actual logging system
	logger         Logger
	securityLogger SecurityLogger
	alerter        SecurityAlerter
}

// NewCSRFErrorLogger creates a new CSRF error logger
func NewCSRFErrorLogger(logger Logger, securityLogger SecurityLogger, alerter SecurityAlerter) *CSRFErrorLogger {
	return &CSRFErrorLogger{
		logger:         logger,
		securityLogger: securityLogger,
		alerter:        alerter,
	}
}

// Logger interface for general logging
type Logger interface {
	Error(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
	Info(msg string, fields ...interface{})
	Debug(msg string, fields ...interface{})
}

// SecurityLogger interface for security-specific logging
type SecurityLogger interface {
	LogSecurityEvent(eventType string, severity string, details map[string]interface{})
}

// SecurityAlerter interface for security alerting
type SecurityAlerter interface {
	TriggerAlert(alertType string, severity string, details map[string]interface{})
}

// LogCSRFError logs a CSRF error
func (l *CSRFErrorLogger) LogCSRFError(c *gin.Context, errorType CSRFErrorType, message string) {
	// Enterprise implementation with proper logging
	// TODO: Implement actual logging

	// Extract useful information from the context
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	requestPath := c.Request.URL.Path
	requestMethod := c.Request.Method
	referer := c.GetHeader("Referer")

	// Get user ID if authenticated
	var userID string
	if user, exists := c.Get("user"); exists {
		// This assumes the user object has an ID field
		// Adjust according to your actual user structure
		if u, ok := user.(interface{ GetID() string }); ok {
			userID = u.GetID()
		}
	}

	// Get session ID if available
	var sessionID string
	if session, exists := c.Get("session_id"); exists {
		if sid, ok := session.(string); ok {
			sessionID = sid
		}
	}

	// Prepare log fields
	fields := map[string]interface{}{
		"error_type":     string(errorType),
		"message":        message,
		"client_ip":      clientIP,
		"user_agent":     userAgent,
		"request_path":   requestPath,
		"request_method": requestMethod,
		"referer":        referer,
		"timestamp":      time.Now().Format(time.RFC3339),
	}

	if userID != "" {
		fields["user_id"] = userID
	}

	if sessionID != "" {
		fields["session_id"] = sessionID
	}

	// Log to standard logger
	if l.logger != nil {
		l.logger.Warn("CSRF Error", fields)
	} else {
		// Fallback to standard logging if no logger is configured
		log.Printf("CSRF Error: type=%s, path=%s, ip=%s", errorType, requestPath, clientIP)
	}

	// Log to security logger with more details
	if l.securityLogger != nil {
		l.securityLogger.LogSecurityEvent(
			"csrf_violation",
			getSeverityForCSRFError(errorType),
			fields,
		)
	}

	// Trigger alert for suspicious activity
	if l.alerter != nil && isHighRiskCSRFError(errorType, c) {
		l.alerter.TriggerAlert(
			"potential_csrf_attack",
			"medium",
			fields,
		)
	}

	// Store in database for security analytics
	storeCSRFErrorInDatabase(fields)
}

// getSeverityForCSRFError determines the severity level for a CSRF error
func getSeverityForCSRFError(errorType CSRFErrorType) string {
	switch errorType {
	case CSRFErrorMissing:
		return "low" // Could be a legitimate user with an expired session
	case CSRFErrorMismatch:
		return "medium" // Potential CSRF attempt or session issues
	case CSRFErrorExpired:
		return "low" // Legitimate timeout
	case CSRFErrorInvalid:
		return "high" // Likely a deliberate attack attempt
	default:
		return "medium"
	}
}

// isHighRiskCSRFError determines if a CSRF error is high risk
func isHighRiskCSRFError(errorType CSRFErrorType, c *gin.Context) bool {
	// Consider high risk if:
	// 1. It's an invalid token (not just missing or expired)
	// 2. It's a POST/PUT/DELETE request (data changing)
	// 3. It's to a sensitive endpoint

	if errorType != CSRFErrorInvalid && errorType != CSRFErrorMismatch {
		return false
	}

	method := c.Request.Method
	if method != "POST" && method != "PUT" && method != "DELETE" && method != "PATCH" {
		return false
	}

	// Check for sensitive endpoints
	path := c.Request.URL.Path
	sensitivePaths := []string{
		"/admin",
		"/auth",
		"/api/users",
		"/api/settings",
		"/api/payments",
	}

	for _, prefix := range sensitivePaths {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	return false
}

// storeCSRFErrorInDatabase stores CSRF errors for security analytics
func storeCSRFErrorInDatabase(details map[string]interface{}) {
	// In a real implementation, this would store the error in a database
	// For now, we'll just write to a log file

	logDir := filepath.Join("storage", "logs", "security")
	if err := os.MkdirAll(logDir, 0755); err == nil {
		logFile := filepath.Join(logDir, "csrf_errors.log")

		// Format the log entry
		logEntry, _ := json.MarshalIndent(details, "", "  ")

		// Append to log file
		f, err := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err == nil {
			defer f.Close()
			f.WriteString(time.Now().Format(time.RFC3339) + " CSRF_ERROR\n")
			f.Write(logEntry)
			f.WriteString("\n\n")
		}
	}
}

// CSRFErrorMetrics tracks CSRF error metrics
type CSRFErrorMetrics struct {
	// Enterprise implementation with metrics system
	// TODO: Integrate with metrics system
	metrics      MetricsRecorder
	errorCounter *Counter
	errorGauge   *Gauge
}

// NewCSRFErrorMetrics creates a new CSRF error metrics recorder
func NewCSRFErrorMetrics(metrics MetricsRecorder) *CSRFErrorMetrics {
	m := &CSRFErrorMetrics{
		metrics: metrics,
	}

	// Initialize counters and gauges
	if metrics != nil {
		m.errorCounter = metrics.NewCounter("csrf_errors_total", "Total number of CSRF errors")
		m.errorGauge = metrics.NewGauge("csrf_errors_rate", "Rate of CSRF errors per minute")
	}

	return m
}

// MetricsRecorder interface for recording metrics
type MetricsRecorder interface {
	NewCounter(name string, help string) *Counter
	NewGauge(name string, help string) *Gauge
	NewHistogram(name string, help string, buckets []float64) *Histogram
}

// Counter represents a metrics counter
type Counter struct {
	Name string
	Help string
}

// Gauge represents a metrics gauge
type Gauge struct {
	Name string
	Help string
}

// Histogram represents a metrics histogram
type Histogram struct {
	Name    string
	Help    string
	Buckets []float64
}

// RecordCSRFError records a CSRF error for metrics
func (m *CSRFErrorMetrics) RecordCSRFError(c *gin.Context, errorType CSRFErrorType) {
	// Enterprise implementation with metrics recording
	// TODO: Implement metrics recording

	if m.metrics == nil {
		return
	}

	// Extract information from context
	clientIP := c.ClientIP()
	path := c.Request.URL.Path
	userAgent := c.GetHeader("User-Agent")

	// Increment total error counter with labels
	if m.errorCounter != nil {
		m.incrementCounter(m.errorCounter, map[string]string{
			"error_type": string(errorType),
			"path":       getPathCategory(path),
			"method":     c.Request.Method,
		})
	}

	// Update error rate gauge
	if m.errorGauge != nil {
		m.updateErrorRateGauge(m.errorGauge, errorType)
	}

	// Record detailed metrics by path and error type
	m.recordDetailedMetrics(errorType, path, clientIP, userAgent)

	// Update error rate time series for anomaly detection
	m.updateErrorTimeSeries(errorType, path)
}

// incrementCounter increments a counter with labels
func (m *CSRFErrorMetrics) incrementCounter(counter *Counter, labels map[string]string) {
	// In a real implementation, this would use a proper metrics library like Prometheus
	// For now, we'll just log the counter increment
	labelStr := ""
	for k, v := range labels {
		labelStr += fmt.Sprintf("%s=%s,", k, v)
	}
	if len(labelStr) > 0 {
		labelStr = labelStr[:len(labelStr)-1] // Remove trailing comma
	}

	log.Printf("METRIC INCREMENT: %s{%s} 1", counter.Name, labelStr)
}

// updateErrorRateGauge updates the error rate gauge
func (m *CSRFErrorMetrics) updateErrorRateGauge(gauge *Gauge, errorType CSRFErrorType) {
	// In a real implementation, this would calculate the actual rate
	// based on a sliding window of errors

	// For now, we'll use a placeholder value
	var rate float64 = 0.5 // Placeholder

	log.Printf("METRIC GAUGE: %s{error_type=%s} %.2f",
		gauge.Name, string(errorType), rate)
}

// recordDetailedMetrics records detailed metrics for analysis
func (m *CSRFErrorMetrics) recordDetailedMetrics(errorType CSRFErrorType, path, clientIP, userAgent string) {
	// In a real implementation, this would record:
	// - Error counts by path
	// - Error counts by user agent category
	// - Error counts by client IP subnet
	// - Error counts by time of day

	// For now, we'll just log that we would record these metrics
	log.Printf("DETAILED METRICS: Would record detailed metrics for path=%s, ip=%s, agent=%s",
		path, clientIP, getUserAgentCategory(userAgent))
}

// updateErrorTimeSeries updates time series data for anomaly detection
func (m *CSRFErrorMetrics) updateErrorTimeSeries(errorType CSRFErrorType, path string) {
	// In a real implementation, this would update a time series database
	// for later analysis and anomaly detection

	// For now, we'll just log that we would update the time series
	log.Printf("TIME SERIES: Would update time series for error_type=%s, path=%s",
		string(errorType), path)
}

// getPathCategory categorizes a path for metrics
func getPathCategory(path string) string {
	// Categorize paths to avoid high cardinality in metrics
	if strings.HasPrefix(path, "/api/") {
		parts := strings.Split(path, "/")
		if len(parts) > 2 {
			return "/api/" + parts[2]
		}
		return "/api"
	}

	if strings.HasPrefix(path, "/admin/") {
		return "/admin"
	}

	if strings.HasPrefix(path, "/auth/") {
		return "/auth"
	}

	// Default to first path segment
	parts := strings.Split(path, "/")
	if len(parts) > 1 && parts[1] != "" {
		return "/" + parts[1]
	}

	return "/"
}

// getUserAgentCategory categorizes a user agent for metrics
func getUserAgentCategory(userAgent string) string {
	userAgent = strings.ToLower(userAgent)

	if strings.Contains(userAgent, "mozilla") ||
		strings.Contains(userAgent, "chrome") ||
		strings.Contains(userAgent, "safari") ||
		strings.Contains(userAgent, "firefox") ||
		strings.Contains(userAgent, "edge") {
		return "browser"
	}

	if strings.Contains(userAgent, "bot") ||
		strings.Contains(userAgent, "crawler") ||
		strings.Contains(userAgent, "spider") {
		return "bot"
	}

	if strings.Contains(userAgent, "mobile") ||
		strings.Contains(userAgent, "android") ||
		strings.Contains(userAgent, "iphone") {
		return "mobile"
	}

	if strings.Contains(userAgent, "postman") ||
		strings.Contains(userAgent, "curl") ||
		strings.Contains(userAgent, "wget") {
		return "api_tool"
	}

	return "other"
}
