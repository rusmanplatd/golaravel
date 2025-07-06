package exceptions

import (
	"context"
	"fmt"
	"net/http"
	"runtime"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// Exception represents an application exception
type Exception interface {
	Error() string
	GetMessage() string
	GetCode() int
	GetStatusCode() int
	GetContext() map[string]interface{}
	ShouldReport() bool
	ShouldRender() bool
}

// BaseException provides a base implementation for exceptions
type BaseException struct {
	Message    string                 `json:"message"`
	Code       int                    `json:"code"`
	StatusCode int                    `json:"status_code"`
	Context    map[string]interface{} `json:"context"`
	Previous   error                  `json:"previous,omitempty"`
	Stack      string                 `json:"stack,omitempty"`
	Report     bool                   `json:"report"`
	Render     bool                   `json:"render"`
}

// NewBaseException creates a new base exception
func NewBaseException(message string, code int, statusCode int) *BaseException {
	return &BaseException{
		Message:    message,
		Code:       code,
		StatusCode: statusCode,
		Context:    make(map[string]interface{}),
		Stack:      getStackTrace(),
		Report:     true,
		Render:     true,
	}
}

// Error implements the error interface
func (e *BaseException) Error() string {
	return e.Message
}

// GetMessage returns the exception message
func (e *BaseException) GetMessage() string {
	return e.Message
}

// GetCode returns the exception code
func (e *BaseException) GetCode() int {
	return e.Code
}

// GetStatusCode returns the HTTP status code
func (e *BaseException) GetStatusCode() int {
	return e.StatusCode
}

// GetContext returns the exception context
func (e *BaseException) GetContext() map[string]interface{} {
	return e.Context
}

// ShouldReport returns whether the exception should be reported
func (e *BaseException) ShouldReport() bool {
	return e.Report
}

// ShouldRender returns whether the exception should be rendered
func (e *BaseException) ShouldRender() bool {
	return e.Render
}

// WithContext adds context to the exception
func (e *BaseException) WithContext(key string, value interface{}) *BaseException {
	e.Context[key] = value
	return e
}

// WithPrevious sets the previous error
func (e *BaseException) WithPrevious(err error) *BaseException {
	e.Previous = err
	return e
}

// DontReport marks the exception as not reportable
func (e *BaseException) DontReport() *BaseException {
	e.Report = false
	return e
}

// DontRender marks the exception as not renderable
func (e *BaseException) DontRender() *BaseException {
	e.Render = false
	return e
}

// Common exception types

// ValidationException represents a validation error
type ValidationException struct {
	*BaseException
	Errors map[string][]string `json:"errors"`
}

// NewValidationException creates a new validation exception
func NewValidationException(message string, errors map[string][]string) *ValidationException {
	return &ValidationException{
		BaseException: NewBaseException(message, 422, http.StatusUnprocessableEntity),
		Errors:        errors,
	}
}

// AuthenticationException represents an authentication error
type AuthenticationException struct {
	*BaseException
	Guard string `json:"guard"`
}

// NewAuthenticationException creates a new authentication exception
func NewAuthenticationException(message string, guard string) *AuthenticationException {
	return &AuthenticationException{
		BaseException: NewBaseException(message, 401, http.StatusUnauthorized),
		Guard:         guard,
	}
}

// AuthorizationException represents an authorization error
type AuthorizationException struct {
	*BaseException
	Permission string `json:"permission"`
	Resource   string `json:"resource"`
}

// NewAuthorizationException creates a new authorization exception
func NewAuthorizationException(message string, permission, resource string) *AuthorizationException {
	return &AuthorizationException{
		BaseException: NewBaseException(message, 403, http.StatusForbidden),
		Permission:    permission,
		Resource:      resource,
	}
}

// NotFoundHttpException represents a not found error
type NotFoundHttpException struct {
	*BaseException
	Resource string `json:"resource"`
}

// NewNotFoundHttpException creates a new not found exception
func NewNotFoundHttpException(message string, resource string) *NotFoundHttpException {
	return &NotFoundHttpException{
		BaseException: NewBaseException(message, 404, http.StatusNotFound),
		Resource:      resource,
	}
}

// ModelNotFoundException represents a model not found error
type ModelNotFoundException struct {
	*BaseException
	Model string `json:"model"`
	ID    string `json:"id"`
}

// NewModelNotFoundException creates a new model not found exception
func NewModelNotFoundException(model, id string) *ModelNotFoundException {
	return &ModelNotFoundException{
		BaseException: NewBaseException(fmt.Sprintf("No %s found with ID: %s", model, id), 404, http.StatusNotFound),
		Model:         model,
		ID:            id,
	}
}

// ThrottleException represents a rate limit exceeded error
type ThrottleException struct {
	*BaseException
	RetryAfter int `json:"retry_after"`
}

// NewThrottleException creates a new throttle exception
func NewThrottleException(message string, retryAfter int) *ThrottleException {
	return &ThrottleException{
		BaseException: NewBaseException(message, 429, http.StatusTooManyRequests),
		RetryAfter:    retryAfter,
	}
}

// DatabaseException represents a database error
type DatabaseException struct {
	*BaseException
	Query      string `json:"query,omitempty"`
	Connection string `json:"connection"`
}

// NewDatabaseException creates a new database exception
func NewDatabaseException(message string, query, connection string) *DatabaseException {
	return &DatabaseException{
		BaseException: NewBaseException(message, 500, http.StatusInternalServerError),
		Query:         query,
		Connection:    connection,
	}
}

// ExceptionHandler handles application exceptions
type ExceptionHandler struct {
	logger          logger.Logger
	debug           bool
	dontReport      []string
	dontRender      []string
	customHandlers  map[string]func(Exception, *gin.Context)
	customReporters map[string]func(Exception, context.Context)
	customRenderers map[string]func(Exception, *gin.Context)
}

// NewExceptionHandler creates a new exception handler
func NewExceptionHandler(logger logger.Logger, debug bool) *ExceptionHandler {
	return &ExceptionHandler{
		logger:          logger,
		debug:           debug,
		dontReport:      []string{},
		dontRender:      []string{},
		customHandlers:  make(map[string]func(Exception, *gin.Context)),
		customReporters: make(map[string]func(Exception, context.Context)),
		customRenderers: make(map[string]func(Exception, *gin.Context)),
	}
}

// Handle handles an exception
func (h *ExceptionHandler) Handle(exception Exception, c *gin.Context) {
	// Check for custom handler
	exceptionType := fmt.Sprintf("%T", exception)
	if handler, exists := h.customHandlers[exceptionType]; exists {
		handler(exception, c)
		return
	}

	// Report the exception
	if h.shouldReport(exception) {
		h.report(exception, c.Request.Context())
	}

	// Render the exception
	if h.shouldRender(exception) {
		h.render(exception, c)
	}
}

// HandleError handles a generic error
func (h *ExceptionHandler) HandleError(err error, c *gin.Context) {
	// Try to cast to Exception
	if exception, ok := err.(Exception); ok {
		h.Handle(exception, c)
		return
	}

	// Create a generic exception
	exception := NewBaseException(err.Error(), 500, http.StatusInternalServerError)
	h.Handle(exception, c)
}

// RegisterHandler registers a custom exception handler
func (h *ExceptionHandler) RegisterHandler(exceptionType string, handler func(Exception, *gin.Context)) {
	h.customHandlers[exceptionType] = handler
}

// RegisterReporter registers a custom exception reporter
func (h *ExceptionHandler) RegisterReporter(exceptionType string, reporter func(Exception, context.Context)) {
	h.customReporters[exceptionType] = reporter
}

// RegisterRenderer registers a custom exception renderer
func (h *ExceptionHandler) RegisterRenderer(exceptionType string, renderer func(Exception, *gin.Context)) {
	h.customRenderers[exceptionType] = renderer
}

// DontReport adds exception types that should not be reported
func (h *ExceptionHandler) DontReport(exceptionTypes ...string) {
	h.dontReport = append(h.dontReport, exceptionTypes...)
}

// DontRender adds exception types that should not be rendered
func (h *ExceptionHandler) DontRender(exceptionTypes ...string) {
	h.dontRender = append(h.dontRender, exceptionTypes...)
}

// shouldReport determines if an exception should be reported
func (h *ExceptionHandler) shouldReport(exception Exception) bool {
	if !exception.ShouldReport() {
		return false
	}

	exceptionType := fmt.Sprintf("%T", exception)
	for _, dontReport := range h.dontReport {
		if dontReport == exceptionType {
			return false
		}
	}

	return true
}

// shouldRender determines if an exception should be rendered
func (h *ExceptionHandler) shouldRender(exception Exception) bool {
	if !exception.ShouldRender() {
		return false
	}

	exceptionType := fmt.Sprintf("%T", exception)
	for _, dontRender := range h.dontRender {
		if dontRender == exceptionType {
			return false
		}
	}

	return true
}

// report reports an exception
func (h *ExceptionHandler) report(exception Exception, ctx context.Context) {
	// Check for custom reporter
	exceptionType := fmt.Sprintf("%T", exception)
	if reporter, exists := h.customReporters[exceptionType]; exists {
		reporter(exception, ctx)
		return
	}

	// Default reporting
	h.logger.Error("Exception occurred",
		logger.String("type", exceptionType),
		logger.String("message", exception.GetMessage()),
		logger.Int("code", exception.GetCode()),
		logger.Int("status_code", exception.GetStatusCode()),
		logger.Any("context", exception.GetContext()),
		logger.String("stack", h.getStackFromException(exception)))
}

// render renders an exception response
func (h *ExceptionHandler) render(exception Exception, c *gin.Context) {
	// Check for custom renderer
	exceptionType := fmt.Sprintf("%T", exception)
	if renderer, exists := h.customRenderers[exceptionType]; exists {
		renderer(exception, c)
		return
	}

	// Default rendering
	h.renderDefault(exception, c)
}

// renderDefault renders a default exception response
func (h *ExceptionHandler) renderDefault(exception Exception, c *gin.Context) {
	statusCode := exception.GetStatusCode()

	// Prepare response data
	data := map[string]interface{}{
		"error":   true,
		"code":    exception.GetCode(),
		"message": exception.GetMessage(),
	}

	// Add debug information if in debug mode
	if h.debug {
		data["debug"] = map[string]interface{}{
			"type":    fmt.Sprintf("%T", exception),
			"context": exception.GetContext(),
			"stack":   h.getStackFromException(exception),
		}
	}

	// Add specific exception data
	switch e := exception.(type) {
	case *ValidationException:
		data["errors"] = e.Errors
	case *AuthenticationException:
		data["guard"] = e.Guard
	case *AuthorizationException:
		data["permission"] = e.Permission
		data["resource"] = e.Resource
	case *NotFoundHttpException:
		data["resource"] = e.Resource
	case *ModelNotFoundException:
		data["model"] = e.Model
		data["id"] = e.ID
	case *ThrottleException:
		data["retry_after"] = e.RetryAfter
		c.Header("Retry-After", fmt.Sprintf("%d", e.RetryAfter))
	}

	// Check if request expects JSON
	if c.GetHeader("Accept") == "application/json" || c.GetHeader("Content-Type") == "application/json" {
		response.JSON(c, statusCode, data)
		return
	}

	// Render error page for web requests
	h.renderErrorPage(exception, c)
}

// renderErrorPage renders an error page for web requests
func (h *ExceptionHandler) renderErrorPage(exception Exception, c *gin.Context) {
	statusCode := exception.GetStatusCode()

	// Try to render custom error page
	errorTemplate := fmt.Sprintf("errors/%d", statusCode)
	if h.templateExists(errorTemplate) {
		c.HTML(statusCode, errorTemplate, gin.H{
			"exception": exception,
			"message":   exception.GetMessage(),
			"code":      exception.GetCode(),
			"debug":     h.debug,
		})
		return
	}

	// Fallback to generic error page
	if h.templateExists("errors/generic") {
		c.HTML(statusCode, "errors/generic", gin.H{
			"exception": exception,
			"message":   exception.GetMessage(),
			"code":      exception.GetCode(),
			"debug":     h.debug,
		})
		return
	}

	// Final fallback to JSON response
	response.JSON(c, statusCode, map[string]interface{}{
		"error":   true,
		"message": exception.GetMessage(),
		"code":    exception.GetCode(),
	})
}

// getStackFromException extracts stack trace from exception
func (h *ExceptionHandler) getStackFromException(exception Exception) string {
	if baseException, ok := exception.(*BaseException); ok {
		return baseException.Stack
	}
	return ""
}

// templateExists checks if a template exists
func (h *ExceptionHandler) templateExists(template string) bool {
	// This would need to be implemented based on your template engine
	// For now, return false
	return false
}

// getStackTrace returns the current stack trace
func getStackTrace() string {
	const depth = 32
	var pcs [depth]uintptr
	n := runtime.Callers(3, pcs[:])

	var builder strings.Builder
	frames := runtime.CallersFrames(pcs[:n])

	for {
		frame, more := frames.Next()
		builder.WriteString(fmt.Sprintf("%s:%d %s\n", frame.File, frame.Line, frame.Function))

		if !more {
			break
		}
	}

	return builder.String()
}

// Middleware returns a Gin middleware for exception handling
func (h *ExceptionHandler) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				var err error

				switch v := r.(type) {
				case error:
					err = v
				case string:
					err = fmt.Errorf(v)
				default:
					err = fmt.Errorf("panic: %v", v)
				}

				h.HandleError(err, c)
				c.Abort()
			}
		}()

		c.Next()
	}
}

// Helper functions for creating common exceptions

// Abort throws an exception and aborts the request
func Abort(statusCode int, message string) {
	panic(NewBaseException(message, statusCode, statusCode))
}

// AbortIf throws an exception if condition is true
func AbortIf(condition bool, statusCode int, message string) {
	if condition {
		Abort(statusCode, message)
	}
}

// AbortUnless throws an exception unless condition is true
func AbortUnless(condition bool, statusCode int, message string) {
	if !condition {
		Abort(statusCode, message)
	}
}

// ThrowValidationException throws a validation exception
func ThrowValidationException(message string, errors map[string][]string) {
	panic(NewValidationException(message, errors))
}

// ThrowAuthenticationException throws an authentication exception
func ThrowAuthenticationException(message string, guard string) {
	panic(NewAuthenticationException(message, guard))
}

// ThrowAuthorizationException throws an authorization exception
func ThrowAuthorizationException(message string, permission, resource string) {
	panic(NewAuthorizationException(message, permission, resource))
}

// ThrowNotFound throws a not found exception
func ThrowNotFound(message string, resource string) {
	panic(NewNotFoundHttpException(message, resource))
}

// ThrowModelNotFound throws a model not found exception
func ThrowModelNotFound(model, id string) {
	panic(NewModelNotFoundException(model, id))
}

// ThrowThrottleException throws a throttle exception
func ThrowThrottleException(message string, retryAfter int) {
	panic(NewThrottleException(message, retryAfter))
}

// ThrowDatabaseException throws a database exception
func ThrowDatabaseException(message string, query, connection string) {
	panic(NewDatabaseException(message, query, connection))
}
