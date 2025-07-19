package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"crypto/tls"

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
		// Integrate with Laravel-style logging system
		logger := c.MustGet("logger").(Logger)
		logger.Warn("CSRF Error",
			"type", string(errorType),
			"message", message,
			"path", c.Request.URL.Path,
			"ip", c.ClientIP(),
			"user_agent", c.GetHeader("User-Agent"),
			"method", c.Request.Method,
		)

		// Log to security log if available
		if securityLogger, exists := c.Get("security_logger"); exists {
			securityLogger.(SecurityLogger).LogSecurityEvent("csrf_error", getSeverityForCSRFError(errorType), map[string]interface{}{
				"type":       string(errorType),
				"message":    message,
				"path":       c.Request.URL.Path,
				"ip":         c.ClientIP(),
				"user_agent": c.GetHeader("User-Agent"),
				"method":     c.Request.Method,
				"referer":    c.GetHeader("Referer"),
				"session_id": c.GetString("session_id"),
			})
		}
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
		// Integrate with Laravel-style logging system
		logger := c.MustGet("logger").(Logger)
		logger.Warn("CSRF Error",
			"type", string(errorType),
			"message", message,
			"path", c.Request.URL.Path,
			"ip", c.ClientIP(),
			"user_agent", c.GetHeader("User-Agent"),
			"method", c.Request.Method,
		)

		// Log to security log if available
		if securityLogger, exists := c.Get("security_logger"); exists {
			securityLogger.(SecurityLogger).LogSecurityEvent("csrf_error", getSeverityForCSRFError(errorType), map[string]interface{}{
				"type":       string(errorType),
				"message":    message,
				"path":       c.Request.URL.Path,
				"ip":         c.ClientIP(),
				"user_agent": c.GetHeader("User-Agent"),
				"method":     c.Request.Method,
				"referer":    c.GetHeader("Referer"),
				"session_id": c.GetString("session_id"),
			})
		}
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
// CSRFErrorLoggerConfig represents configuration for CSRF error logging
type CSRFErrorLoggerConfig struct {
	// LogLevel determines the minimum severity level to log
	LogLevel string
	// LogToDatabase determines if errors should be stored in database
	LogToDatabase bool
	// AlertThreshold is the number of errors before triggering an alert
	AlertThreshold int
	// AlertCooldown is the cooldown period between alerts
	AlertCooldown time.Duration
	// IncludeRequestBody determines if request body should be included in logs
	IncludeRequestBody bool
	// SensitiveHeaders is a list of headers that should be redacted
	SensitiveHeaders []string
	// ContextualData determines if additional context should be included
	ContextualData bool
}

type CSRFErrorLogger struct {
	// Enterprise implementation with structured logging system
	logger         Logger
	securityLogger SecurityLogger
	alerter        SecurityAlerter
	config         CSRFErrorLoggerConfig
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

// LogCSRFError logs a CSRF error with comprehensive context
func (l *CSRFErrorLogger) LogCSRFError(c *gin.Context, errorType CSRFErrorType, message string) {
	// Enterprise implementation with structured logging system

	// Extract useful information from the context
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	requestPath := c.Request.URL.Path
	requestMethod := c.Request.Method
	referer := c.GetHeader("Referer")
	sessionID := c.GetString("session_id")
	userID := c.GetString("user_id")
	requestID := c.GetString("request_id")
	appEnv := os.Getenv("APP_ENV")
	timestamp := time.Now().UTC()

	// Determine severity based on error type and context
	severity := getSeverityForCSRFError(errorType)

	// Create comprehensive structured log data with all context
	logData := map[string]interface{}{
		"type":        string(errorType),
		"message":     message,
		"path":        requestPath,
		"method":      requestMethod,
		"ip":          clientIP,
		"user_agent":  userAgent,
		"referer":     referer,
		"session_id":  sessionID,
		"user_id":     userID,
		"request_id":  requestID,
		"timestamp":   timestamp.Format(time.RFC3339),
		"environment": appEnv,
		"severity":    severity,
		"host":        c.Request.Host,
		"protocol":    c.Request.Proto,
		"tls_version": getTLSVersion(c),
		"headers":     getRedactedHeaders(c, l.config.SensitiveHeaders),
	}

	// Log to general logger
	l.logger.Warn("CSRF Error",
		"type", string(errorType),
		"message", message,
		"path", requestPath,
		"ip", clientIP,
		"user_agent", userAgent,
		"method", requestMethod,
	)

	// Log to security-specific logger
	l.securityLogger.LogSecurityEvent("csrf_error", severity, logData)

	// Check if this is a high-risk error that should trigger an alert
	if isHighRiskCSRFError(errorType, c) {
		// Trigger security alert
		l.alerter.TriggerAlert("csrf_attack", severity, logData)

		// Store in security database for further analysis
		storeCSRFErrorInDatabase(logData)
	}

	// Track metrics
	if metrics, exists := c.Get("metrics"); exists {
		csrfMetrics := metrics.(*CSRFErrorMetrics)
		csrfMetrics.RecordCSRFError(c, errorType)
	}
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

// CSRFErrorMetrics tracks CSRF error metrics with time series data
type CSRFErrorMetrics struct {
	metrics         MetricsRecorder
	errorCounter    *Counter
	errorGauge      *Gauge
	errorHistogram  *Histogram
	errorsByType    map[string]*Counter
	errorsByPath    map[string]*Counter
	errorsByIP      map[string]*Counter
	lastUpdated     time.Time
	metricsInterval time.Duration
}

// NewCSRFErrorMetrics creates a new CSRF error metrics recorder with detailed metrics
func NewCSRFErrorMetrics(metrics MetricsRecorder) *CSRFErrorMetrics {
	m := &CSRFErrorMetrics{
		metrics:         metrics,
		errorsByType:    make(map[string]*Counter),
		errorsByPath:    make(map[string]*Counter),
		errorsByIP:      make(map[string]*Counter),
		lastUpdated:     time.Now(),
		metricsInterval: 1 * time.Minute,
	}

	// Initialize counters, gauges and histograms
	if metrics != nil {
		// Main metrics
		m.errorCounter = metrics.NewCounter("csrf_errors_total", "Total number of CSRF errors")
		m.errorGauge = metrics.NewGauge("csrf_errors_rate", "Rate of CSRF errors per minute")
		m.errorHistogram = metrics.NewHistogram(
			"csrf_errors_response_time",
			"Response time for requests with CSRF errors",
			[]float64{0.01, 0.05, 0.1, 0.5, 1, 2, 5, 10},
		)

		// Initialize counters for different error types
		for _, errorType := range []CSRFErrorType{
			CSRFErrorMissing,
			CSRFErrorMismatch,
			CSRFErrorExpired,
			CSRFErrorInvalid,
		} {
			m.errorsByType[string(errorType)] = metrics.NewCounter(
				fmt.Sprintf("csrf_errors_%s_total", string(errorType)),
				fmt.Sprintf("Total number of %s CSRF errors", string(errorType)),
			)
		}
	}

	return m
}

// MetricsRecorder interface for recording metrics
type MetricsRecorder interface {
	NewCounter(name string, help string) *Counter
	NewGauge(name string, help string) *Gauge
	NewHistogram(name string, help string, buckets []float64) *Histogram
	IncrementCounter(name string, value float64, labels ...string)
	SetGauge(name string, value float64, labels ...string)
	ObserveHistogram(name string, value float64, labels ...string)
}

// Counter represents a metrics counter
type Counter struct {
	Name  string
	Help  string
	Value float64
}

// Gauge represents a metrics gauge
type Gauge struct {
	Name  string
	Help  string
	Value float64
}

// Histogram represents a metrics histogram
type Histogram struct {
	Name    string
	Help    string
	Buckets []float64
}

// RecordCSRFError records metrics for CSRF errors
func (m *CSRFErrorMetrics) RecordCSRFError(c *gin.Context, errorType CSRFErrorType) {
	// Laravel-style metrics recording implementation

	// Extract useful information from the context
	clientIP := c.ClientIP()
	userAgent := c.GetHeader("User-Agent")
	requestPath := c.Request.URL.Path

	// Increment the error counter with labels
	labels := map[string]string{
		"error_type": string(errorType),
		"path":       getPathCategory(requestPath),
		"user_agent": getUserAgentCategory(userAgent),
	}
	m.incrementCounter(m.errorCounter, labels)

	// Update error rate gauge
	m.updateErrorRateGauge(m.errorGauge, errorType)

	// Record detailed metrics for security analysis
	m.recordDetailedMetrics(errorType, requestPath, clientIP, userAgent)

	// Update time series data
	m.updateErrorTimeSeries(errorType, requestPath)
}

// incrementCounter increments a counter with labels
func (m *CSRFErrorMetrics) incrementCounter(counter *Counter, labels map[string]string) {
	// Increment the counter value
	if counter != nil {
		counter.Value++
	}

	if m.metrics == nil || counter == nil {
		return
	}

	// In a real implementation, this would use Prometheus or similar
	// Example with Prometheus:
	//
	// counter := prometheus.NewCounterVec(
	//     prometheus.CounterOpts{
	//         Name: counter.Name,
	//         Help: counter.Help,
	//     },
	//     []string{"error_type", "path", "user_agent"},
	// )
	//
	// counter.With(prometheus.Labels(labels)).Inc()

	// For now, we'll just log the increment
	labelStrings := make([]string, 0, len(labels)*2)
	for k, v := range labels {
		labelStrings = append(labelStrings, k, v)
	}

	// Use the metrics recorder to increment the counter
	m.metrics.IncrementCounter(counter.Name, 1.0, labelStrings...)
}

// updateErrorRateGauge updates the error rate gauge
func (m *CSRFErrorMetrics) updateErrorRateGauge(gauge *Gauge, errorType CSRFErrorType) {
	// Laravel-style metrics integration

	if m.metrics == nil || gauge == nil {
		return
	}

	// Calculate error rate (errors per minute)
	now := time.Now()
	timeWindow := now.Sub(m.lastUpdated).Minutes()
	if timeWindow < 0.1 {
		timeWindow = 1.0 // Default to 1 minute if not enough time has passed
	}

	// Get error count for this type
	errorCount := 0.0
	if counter, exists := m.errorsByType[string(errorType)]; exists && counter != nil {
		errorCount = counter.Value
	}

	// Calculate error rate
	errorRate := errorCount / timeWindow

	// Set minimum threshold to avoid zero values
	if errorRate < 0.001 && errorCount > 0 {
		errorRate = 0.001
	}

	// Update the gauge with the calculated error rate
	m.metrics.SetGauge(gauge.Name, errorRate, "error_type", string(errorType))

	// Record additional metrics for monitoring and alerting
	m.metrics.SetGauge("csrf_error_rate_by_type", errorRate,
		"error_type", string(errorType),
		"timestamp", now.Format(time.RFC3339),
	)
}

// recordDetailedMetrics records detailed metrics for security analysis
func (m *CSRFErrorMetrics) recordDetailedMetrics(errorType CSRFErrorType, path, clientIP, userAgent string) {
	// Laravel-style metrics system implementation

	if m.metrics == nil {
		return
	}

	// Get or create counters for specific dimensions
	pathCategory := getPathCategory(path)
	uaCategory := getUserAgentCategory(userAgent)
	ipCategory := getIPCategory(clientIP)

	// Increment type-specific counter
	typeCounterName := fmt.Sprintf("csrf_errors_%s", string(errorType))
	if _, exists := m.errorsByType[string(errorType)]; !exists {
		m.errorsByType[string(errorType)] = m.metrics.NewCounter(
			typeCounterName,
			fmt.Sprintf("Count of %s CSRF errors", string(errorType)),
		)
	}
	m.metrics.IncrementCounter(typeCounterName, 1.0)

	// Increment path-specific counter
	pathCounterName := fmt.Sprintf("csrf_errors_path_%s", pathCategory)
	if _, exists := m.errorsByPath[pathCategory]; !exists {
		m.errorsByPath[pathCategory] = m.metrics.NewCounter(
			pathCounterName,
			fmt.Sprintf("Count of CSRF errors on %s paths", pathCategory),
		)
	}
	m.metrics.IncrementCounter(pathCounterName, 1.0, "error_type", string(errorType))

	// Record histogram metrics
	m.metrics.ObserveHistogram("csrf_errors_by_path", 1.0,
		"path", pathCategory,
		"error_type", string(errorType),
	)

	m.metrics.ObserveHistogram("csrf_errors_by_user_agent", 1.0,
		"user_agent", uaCategory,
		"error_type", string(errorType),
	)

	m.metrics.ObserveHistogram("csrf_errors_by_ip", 1.0,
		"client_ip", ipCategory,
		"error_type", string(errorType),
	)

	// Record additional context for security analysis
	m.metrics.IncrementCounter("csrf_errors_total", 1.0,
		"error_type", string(errorType),
		"path", pathCategory,
		"user_agent", uaCategory,
		"hour", fmt.Sprintf("%d", time.Now().Hour()),
	)
}

// updateErrorTimeSeries updates time series data for error analysis
func (m *CSRFErrorMetrics) updateErrorTimeSeries(errorType CSRFErrorType, path string) {
	// Implement time series metrics using Prometheus-style time series
	now := time.Now()

	// Update time series data every minute to avoid too frequent updates
	if now.Sub(m.lastUpdated) < m.metricsInterval {
		return
	}

	// Reset the last updated time
	m.lastUpdated = now

	// Calculate the rate of errors per minute
	timeWindow := float64(m.metricsInterval.Seconds() / 60.0) // Convert to minutes
	errorRate := float64(m.errorCounter.Value) / timeWindow

	// Update the error rate gauge
	if m.metrics != nil {
		m.metrics.SetGauge("csrf_errors_rate", errorRate)

		// Record error rates by type
		for errType, counter := range m.errorsByType {
			typeRate := float64(counter.Value) / timeWindow
			m.metrics.SetGauge(fmt.Sprintf("csrf_errors_%s_rate", errType), typeRate)
		}

		// Record error rates by path category
		for pathCategory, counter := range m.errorsByPath {
			pathRate := float64(counter.Value) / timeWindow
			m.metrics.SetGauge(fmt.Sprintf("csrf_errors_path_%s_rate", pathCategory), pathRate)
		}
	}

	if m.metrics == nil {
		return
	}

	// In a real implementation, this would:
	// 1. Record the error in a time series database
	// 2. Track error rates over time
	// 3. Detect anomalies in error patterns
	// 4. Trigger alerts if error rates exceed thresholds

	// For now, we'll create a time-based gauge
	timeGauge := m.metrics.NewGauge(
		"csrf_errors_time_series",
		"CSRF errors over time",
	)

	// Get current hour of day (0-23)
	hourOfDay := time.Now().Hour()

	// Update the gauge with the current hour
	m.metrics.SetGauge(timeGauge.Name, float64(1.0),
		"error_type", string(errorType),
		"path_category", getPathCategory(path),
		"hour_of_day", fmt.Sprintf("%d", hourOfDay),
		"timestamp", time.Now().Format(time.RFC3339),
	)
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

// getIPCategory categorizes an IP address for metrics to avoid cardinality issues
func getIPCategory(ip string) string {
	// For privacy, only use first two octets of IPv4 or first 4 chars of IPv6
	if strings.Contains(ip, ":") {
		// IPv6 - just return first few chars
		if len(ip) > 6 {
			return ip[:6] + "_net"
		}
		return ip + "_net"
	}

	// IPv4
	parts := strings.Split(ip, ".")
	if len(parts) >= 2 {
		return parts[0] + "." + parts[1] + ".0.0/16"
	}

	return "unknown_net"
}

// getTLSVersion returns the TLS version used in the request if any
func getTLSVersion(c *gin.Context) string {
	if c.Request.TLS == nil {
		return "none"
	}

	switch c.Request.TLS.Version {
	case tls.VersionTLS10:
		return "TLS 1.0"
	case tls.VersionTLS11:
		return "TLS 1.1"
	case tls.VersionTLS12:
		return "TLS 1.2"
	case tls.VersionTLS13:
		return "TLS 1.3"
	default:
		return fmt.Sprintf("unknown (%d)", c.Request.TLS.Version)
	}
}

// getRedactedHeaders returns request headers with sensitive data redacted
func getRedactedHeaders(c *gin.Context, sensitiveHeaders []string) map[string]string {
	headers := make(map[string]string)

	// Convert sensitive headers to lowercase for case-insensitive comparison
	sensitiveMap := make(map[string]bool)
	for _, h := range sensitiveHeaders {
		sensitiveMap[strings.ToLower(h)] = true
	}

	// Add default sensitive headers if not specified
	defaultSensitive := []string{"authorization", "cookie", "set-cookie", "x-csrf-token", "x-xsrf-token"}
	for _, h := range defaultSensitive {
		if !sensitiveMap[h] {
			sensitiveMap[h] = true
		}
	}

	// Copy headers with sensitive ones redacted
	for k, v := range c.Request.Header {
		key := strings.ToLower(k)
		if _, sensitive := sensitiveMap[key]; sensitive {
			headers[k] = "[REDACTED]"
		} else {
			headers[k] = strings.Join(v, ", ")
		}
	}

	return headers
}
