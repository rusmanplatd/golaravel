package response

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ResponseMacro represents a custom response macro
type ResponseMacro func(*gin.Context, ...interface{}) interface{}

// ResponseBuilder provides a fluent API for building responses
type ResponseBuilder struct {
	ctx        *gin.Context
	statusCode int
	data       interface{}
	message    string
	headers    map[string]string
	cookies    []CookieData
	meta       map[string]interface{}
	links      map[string]interface{}
	errors     map[string]interface{}
	wrapped    bool
	wrapKey    string
	transform  func(interface{}) interface{}
	format     string
	template   string
	jsonp      string
	redirect   string
	location   string
}

// CookieData represents cookie data
type CookieData struct {
	Name     string
	Value    string
	MaxAge   int
	Path     string
	Domain   string
	Secure   bool
	HttpOnly bool
	SameSite http.SameSite
}

// MacroManager manages response macros
type MacroManager struct {
	macros map[string]ResponseMacro
}

// NewMacroManager creates a new macro manager
func NewMacroManager() *MacroManager {
	return &MacroManager{
		macros: make(map[string]ResponseMacro),
	}
}

// Register registers a response macro
func (mm *MacroManager) Register(name string, macro ResponseMacro) {
	mm.macros[name] = macro
}

// Call calls a registered macro
func (mm *MacroManager) Call(ctx *gin.Context, name string, args ...interface{}) interface{} {
	if macro, exists := mm.macros[name]; exists {
		return macro(ctx, args...)
	}
	return nil
}

// HasMacro checks if a macro exists
func (mm *MacroManager) HasMacro(name string) bool {
	_, exists := mm.macros[name]
	return exists
}

// GetMacros returns all registered macros
func (mm *MacroManager) GetMacros() map[string]ResponseMacro {
	return mm.macros
}

// NewResponseBuilder creates a new response builder
func NewResponseBuilder(ctx *gin.Context) *ResponseBuilder {
	return &ResponseBuilder{
		ctx:        ctx,
		statusCode: http.StatusOK,
		headers:    make(map[string]string),
		cookies:    []CookieData{},
		meta:       make(map[string]interface{}),
		links:      make(map[string]interface{}),
		errors:     make(map[string]interface{}),
		format:     "json",
	}
}

// Status sets the HTTP status code
func (rb *ResponseBuilder) Status(code int) *ResponseBuilder {
	rb.statusCode = code
	return rb
}

// Data sets the response data
func (rb *ResponseBuilder) Data(data interface{}) *ResponseBuilder {
	rb.data = data
	return rb
}

// Message sets the response message
func (rb *ResponseBuilder) Message(message string) *ResponseBuilder {
	rb.message = message
	return rb
}

// Header sets a response header
func (rb *ResponseBuilder) Header(key, value string) *ResponseBuilder {
	rb.headers[key] = value
	return rb
}

// Headers sets multiple response headers
func (rb *ResponseBuilder) Headers(headers map[string]string) *ResponseBuilder {
	for key, value := range headers {
		rb.headers[key] = value
	}
	return rb
}

// Cookie adds a cookie to the response
func (rb *ResponseBuilder) Cookie(name, value string, maxAge int, path, domain string, secure, httpOnly bool) *ResponseBuilder {
	rb.cookies = append(rb.cookies, CookieData{
		Name:     name,
		Value:    value,
		MaxAge:   maxAge,
		Path:     path,
		Domain:   domain,
		Secure:   secure,
		HttpOnly: httpOnly,
		SameSite: http.SameSiteDefaultMode,
	})
	return rb
}

// SecureCookie adds a secure cookie to the response
func (rb *ResponseBuilder) SecureCookie(name, value string, maxAge int) *ResponseBuilder {
	return rb.Cookie(name, value, maxAge, "/", "", true, true)
}

// WithMeta adds metadata to the response
func (rb *ResponseBuilder) WithMeta(key string, value interface{}) *ResponseBuilder {
	rb.meta[key] = value
	return rb
}

// WithMetas adds multiple metadata to the response
func (rb *ResponseBuilder) WithMetas(meta map[string]interface{}) *ResponseBuilder {
	for key, value := range meta {
		rb.meta[key] = value
	}
	return rb
}

// WithLink adds a link to the response
func (rb *ResponseBuilder) WithLink(key string, value interface{}) *ResponseBuilder {
	rb.links[key] = value
	return rb
}

// WithLinks adds multiple links to the response
func (rb *ResponseBuilder) WithLinks(links map[string]interface{}) *ResponseBuilder {
	for key, value := range links {
		rb.links[key] = value
	}
	return rb
}

// WithError adds an error to the response
func (rb *ResponseBuilder) WithError(key string, value interface{}) *ResponseBuilder {
	rb.errors[key] = value
	return rb
}

// WithErrors adds multiple errors to the response
func (rb *ResponseBuilder) WithErrors(errors map[string]interface{}) *ResponseBuilder {
	for key, value := range errors {
		rb.errors[key] = value
	}
	return rb
}

// Wrap wraps the response data with a key
func (rb *ResponseBuilder) Wrap(key string) *ResponseBuilder {
	rb.wrapped = true
	rb.wrapKey = key
	return rb
}

// WithoutWrapping disables response wrapping
func (rb *ResponseBuilder) WithoutWrapping() *ResponseBuilder {
	rb.wrapped = false
	rb.wrapKey = ""
	return rb
}

// Transform applies a transformation function to the data
func (rb *ResponseBuilder) Transform(transform func(interface{}) interface{}) *ResponseBuilder {
	rb.transform = transform
	return rb
}

// Format sets the response format
func (rb *ResponseBuilder) Format(format string) *ResponseBuilder {
	rb.format = format
	return rb
}

// JSON sets the response format to JSON
func (rb *ResponseBuilder) JSON() *ResponseBuilder {
	return rb.Format("json")
}

// XML sets the response format to XML
func (rb *ResponseBuilder) XML() *ResponseBuilder {
	return rb.Format("xml")
}

// HTML sets the response format to HTML with a template
func (rb *ResponseBuilder) HTML(template string) *ResponseBuilder {
	rb.format = "html"
	rb.template = template
	return rb
}

// JSONP sets the response format to JSONP
func (rb *ResponseBuilder) JSONP(callback string) *ResponseBuilder {
	rb.format = "jsonp"
	rb.jsonp = callback
	return rb
}

// Redirect sets a redirect response
func (rb *ResponseBuilder) Redirect(url string, code ...int) *ResponseBuilder {
	rb.redirect = url
	if len(code) > 0 {
		rb.statusCode = code[0]
	} else {
		rb.statusCode = http.StatusFound
	}
	return rb
}

// Location sets the Location header
func (rb *ResponseBuilder) Location(url string) *ResponseBuilder {
	rb.location = url
	return rb
}

// Send sends the response
func (rb *ResponseBuilder) Send() {
	// Set headers
	for key, value := range rb.headers {
		rb.ctx.Header(key, value)
	}

	// Set cookies
	for _, cookie := range rb.cookies {
		rb.ctx.SetCookie(
			cookie.Name,
			cookie.Value,
			cookie.MaxAge,
			cookie.Path,
			cookie.Domain,
			cookie.Secure,
			cookie.HttpOnly,
		)
	}

	// Set location header if specified
	if rb.location != "" {
		rb.ctx.Header("Location", rb.location)
	}

	// Handle redirect
	if rb.redirect != "" {
		rb.ctx.Redirect(rb.statusCode, rb.redirect)
		return
	}

	// Prepare response data
	responseData := rb.buildResponseData()

	// Send response based on format
	switch rb.format {
	case "json":
		rb.ctx.JSON(rb.statusCode, responseData)
	case "xml":
		rb.ctx.XML(rb.statusCode, responseData)
	case "html":
		if rb.template != "" {
			rb.ctx.HTML(rb.statusCode, rb.template, responseData)
		} else {
			rb.ctx.JSON(rb.statusCode, responseData)
		}
	case "jsonp":
		if rb.jsonp != "" {
			rb.ctx.JSONP(rb.statusCode, responseData)
		} else {
			rb.ctx.JSON(rb.statusCode, responseData)
		}
	default:
		rb.ctx.JSON(rb.statusCode, responseData)
	}
}

// buildResponseData builds the final response data structure
func (rb *ResponseBuilder) buildResponseData() interface{} {
	data := rb.data

	// Apply transformation if specified
	if rb.transform != nil {
		data = rb.transform(data)
	}

	// Build response structure
	response := make(map[string]interface{})

	// Add main data
	if rb.wrapped && rb.wrapKey != "" {
		response[rb.wrapKey] = data
	} else if data != nil {
		if dataMap, ok := data.(map[string]interface{}); ok {
			// If data is already a map, merge it with response
			for key, value := range dataMap {
				response[key] = value
			}
		} else {
			response["data"] = data
		}
	}

	// Add message if specified
	if rb.message != "" {
		response["message"] = rb.message
	}

	// Add metadata if any
	if len(rb.meta) > 0 {
		response["meta"] = rb.meta
	}

	// Add links if any
	if len(rb.links) > 0 {
		response["links"] = rb.links
	}

	// Add errors if any
	if len(rb.errors) > 0 {
		response["errors"] = rb.errors
	}

	// If response is empty, return the original data
	if len(response) == 0 {
		return data
	}

	return response
}

// Helper methods for common response patterns

// Success creates a success response builder
func Success(ctx *gin.Context, data interface{}, message ...string) *ResponseBuilder {
	builder := NewResponseBuilder(ctx).Status(http.StatusOK).Data(data)
	if len(message) > 0 {
		builder = builder.Message(message[0])
	}
	return builder
}

// Created creates a created response builder
func Created(ctx *gin.Context, data interface{}, message ...string) *ResponseBuilder {
	builder := NewResponseBuilder(ctx).Status(http.StatusCreated).Data(data)
	if len(message) > 0 {
		builder = builder.Message(message[0])
	} else {
		builder = builder.Message("Resource created successfully")
	}
	return builder
}

// Updated creates an updated response builder
func Updated(ctx *gin.Context, data interface{}, message ...string) *ResponseBuilder {
	builder := NewResponseBuilder(ctx).Status(http.StatusOK).Data(data)
	if len(message) > 0 {
		builder = builder.Message(message[0])
	} else {
		builder = builder.Message("Resource updated successfully")
	}
	return builder
}

// Deleted creates a deleted response builder
func Deleted(ctx *gin.Context, message ...string) *ResponseBuilder {
	builder := NewResponseBuilder(ctx).Status(http.StatusOK)
	if len(message) > 0 {
		builder = builder.Message(message[0])
	} else {
		builder = builder.Message("Resource deleted successfully")
	}
	return builder
}

// Error creates an error response builder
func Error(ctx *gin.Context, code int, message string, errors ...map[string]interface{}) *ResponseBuilder {
	builder := NewResponseBuilder(ctx).Status(code).Message(message)
	if len(errors) > 0 {
		builder = builder.WithErrors(errors[0])
	}
	return builder
}

// BadRequest creates a bad request response builder
func BadRequest(ctx *gin.Context, message string, errors ...map[string]interface{}) *ResponseBuilder {
	return Error(ctx, http.StatusBadRequest, message, errors...)
}

// Unauthorized creates an unauthorized response builder
func Unauthorized(ctx *gin.Context, message ...string) *ResponseBuilder {
	msg := "Unauthorized"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(ctx, http.StatusUnauthorized, msg)
}

// Forbidden creates a forbidden response builder
func Forbidden(ctx *gin.Context, message ...string) *ResponseBuilder {
	msg := "Forbidden"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(ctx, http.StatusForbidden, msg)
}

// NotFound creates a not found response builder
func NotFound(ctx *gin.Context, message ...string) *ResponseBuilder {
	msg := "Resource not found"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(ctx, http.StatusNotFound, msg)
}

// ValidationError creates a validation error response builder
func ValidationError(ctx *gin.Context, errors map[string]interface{}) *ResponseBuilder {
	return Error(ctx, http.StatusUnprocessableEntity, "Validation failed", errors)
}

// InternalServerError creates an internal server error response builder
func InternalServerError(ctx *gin.Context, message ...string) *ResponseBuilder {
	msg := "Internal server error"
	if len(message) > 0 {
		msg = message[0]
	}
	return Error(ctx, http.StatusInternalServerError, msg)
}

// Paginated creates a paginated response builder
func Paginated(ctx *gin.Context, data interface{}, pagination PaginationMeta) *ResponseBuilder {
	return NewResponseBuilder(ctx).
		Status(http.StatusOK).
		Data(data).
		WithMeta("pagination", pagination)
}

// Collection creates a collection response builder
func Collection(ctx *gin.Context, data interface{}, meta ...map[string]interface{}) *ResponseBuilder {
	builder := NewResponseBuilder(ctx).Status(http.StatusOK).Data(data)
	if len(meta) > 0 {
		builder = builder.WithMetas(meta[0])
	}
	return builder
}

// Resource creates a resource response builder
func Resource(ctx *gin.Context, data interface{}, meta ...map[string]interface{}) *ResponseBuilder {
	builder := NewResponseBuilder(ctx).Status(http.StatusOK).Data(data)
	if len(meta) > 0 {
		builder = builder.WithMetas(meta[0])
	}
	return builder
}

// Global macro manager instance
var globalMacroManager = NewMacroManager()

// RegisterMacro registers a global response macro
func RegisterMacro(name string, macro ResponseMacro) {
	globalMacroManager.Register(name, macro)
}

// CallMacro calls a global response macro
func CallMacro(ctx *gin.Context, name string, args ...interface{}) interface{} {
	return globalMacroManager.Call(ctx, name, args...)
}

// HasMacro checks if a global macro exists
func HasMacro(name string) bool {
	return globalMacroManager.HasMacro(name)
}

// Built-in macros

func init() {
	// Register built-in macros
	RegisterMacro("api_response", func(ctx *gin.Context, args ...interface{}) interface{} {
		if len(args) < 2 {
			return Error(ctx, http.StatusInternalServerError, "Invalid API response arguments")
		}

		status, ok := args[0].(int)
		if !ok {
			status = http.StatusOK
		}

		data := args[1]
		message := ""
		if len(args) > 2 {
			if msg, ok := args[2].(string); ok {
				message = msg
			}
		}

		return NewResponseBuilder(ctx).
			Status(status).
			Data(data).
			Message(message).
			WithMeta("timestamp", time.Now().Unix()).
			WithMeta("version", "1.0")
	})

	RegisterMacro("paginated_api", func(ctx *gin.Context, args ...interface{}) interface{} {
		if len(args) < 2 {
			return Error(ctx, http.StatusInternalServerError, "Invalid paginated API arguments")
		}

		data := args[0]
		pagination, ok := args[1].(PaginationMeta)
		if !ok {
			return Error(ctx, http.StatusInternalServerError, "Invalid pagination metadata")
		}

		return NewResponseBuilder(ctx).
			Status(http.StatusOK).
			Data(data).
			WithMeta("pagination", pagination).
			WithMeta("timestamp", time.Now().Unix())
	})

	RegisterMacro("error_with_trace", func(ctx *gin.Context, args ...interface{}) interface{} {
		if len(args) < 2 {
			return Error(ctx, http.StatusInternalServerError, "Invalid error trace arguments")
		}

		status, ok := args[0].(int)
		if !ok {
			status = http.StatusInternalServerError
		}

		message, ok := args[1].(string)
		if !ok {
			message = "An error occurred"
		}

		trace := ""
		if len(args) > 2 {
			if t, ok := args[2].(string); ok {
				trace = t
			}
		}

		builder := NewResponseBuilder(ctx).
			Status(status).
			Message(message).
			WithMeta("timestamp", time.Now().Unix())

		if trace != "" {
			builder = builder.WithMeta("trace", trace)
		}

		return builder
	})

	RegisterMacro("download", func(ctx *gin.Context, args ...interface{}) interface{} {
		if len(args) < 2 {
			return Error(ctx, http.StatusInternalServerError, "Invalid download arguments")
		}

		filename, ok := args[0].(string)
		if !ok {
			return Error(ctx, http.StatusInternalServerError, "Invalid filename")
		}

		data := args[1]

		contentType := "application/octet-stream"
		if len(args) > 2 {
			if ct, ok := args[2].(string); ok {
				contentType = ct
			}
		}

		return NewResponseBuilder(ctx).
			Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename)).
			Header("Content-Type", contentType).
			Data(data)
	})

	RegisterMacro("cache_response", func(ctx *gin.Context, args ...interface{}) interface{} {
		if len(args) < 2 {
			return Error(ctx, http.StatusInternalServerError, "Invalid cache response arguments")
		}

		data := args[0]
		maxAge, ok := args[1].(int)
		if !ok {
			maxAge = 3600 // Default 1 hour
		}

		return NewResponseBuilder(ctx).
			Status(http.StatusOK).
			Data(data).
			Header("Cache-Control", fmt.Sprintf("max-age=%d", maxAge)).
			Header("ETag", generateETag(data))
	})
}

// generateETag generates a simple ETag for response data
func generateETag(data interface{}) string {
	jsonData, _ := json.Marshal(data)
	return fmt.Sprintf("\"%x\"", len(jsonData))
}

// PaginationMeta represents pagination metadata
type PaginationMeta struct {
	CurrentPage  int    `json:"current_page"`
	FirstPageURL string `json:"first_page_url"`
	From         int    `json:"from"`
	LastPage     int    `json:"last_page"`
	LastPageURL  string `json:"last_page_url"`
	NextPageURL  string `json:"next_page_url"`
	Path         string `json:"path"`
	PerPage      int    `json:"per_page"`
	PrevPageURL  string `json:"prev_page_url"`
	To           int    `json:"to"`
	Total        int    `json:"total"`
}

// ResponseExtension allows extending the response builder
type ResponseExtension func(*ResponseBuilder) *ResponseBuilder

// Extend applies an extension to the response builder
func (rb *ResponseBuilder) Extend(extension ResponseExtension) *ResponseBuilder {
	return extension(rb)
}

// Common extensions

// WithTimestamp adds a timestamp to the response
func WithTimestamp() ResponseExtension {
	return func(rb *ResponseBuilder) *ResponseBuilder {
		return rb.WithMeta("timestamp", time.Now().Unix())
	}
}

// WithVersion adds a version to the response
func WithVersion(version string) ResponseExtension {
	return func(rb *ResponseBuilder) *ResponseBuilder {
		return rb.WithMeta("version", version)
	}
}

// WithRequestID adds a request ID to the response
func WithRequestID(requestID string) ResponseExtension {
	return func(rb *ResponseBuilder) *ResponseBuilder {
		return rb.WithMeta("request_id", requestID)
	}
}

// WithCORS adds CORS headers to the response
func WithCORS(origin string, methods ...string) ResponseExtension {
	return func(rb *ResponseBuilder) *ResponseBuilder {
		rb = rb.Header("Access-Control-Allow-Origin", origin)
		if len(methods) > 0 {
			rb = rb.Header("Access-Control-Allow-Methods", strings.Join(methods, ", "))
		}
		return rb
	}
}

// WithCache adds cache headers to the response
func WithCache(maxAge int) ResponseExtension {
	return func(rb *ResponseBuilder) *ResponseBuilder {
		return rb.Header("Cache-Control", fmt.Sprintf("max-age=%d", maxAge))
	}
}

// WithNoCache adds no-cache headers to the response
func WithNoCache() ResponseExtension {
	return func(rb *ResponseBuilder) *ResponseBuilder {
		return rb.
			Header("Cache-Control", "no-cache, no-store, must-revalidate").
			Header("Pragma", "no-cache").
			Header("Expires", "0")
	}
}

// Example usage:
//
// // Basic response
// Success(ctx, user, "User retrieved successfully").Send()
//
// // Response with metadata
// Success(ctx, users).
//     WithMeta("total", len(users)).
//     WithMeta("timestamp", time.Now().Unix()).
//     Send()
//
// // Custom response with transformation
// Success(ctx, user).
//     Transform(func(data interface{}) interface{} {
//         // Transform user data
//         return transformedUser
//     }).
//     WithLinks(map[string]interface{}{
//         "self": "/api/users/" + user.ID,
//         "edit": "/api/users/" + user.ID + "/edit",
//     }).
//     Send()
//
// // Using macros
// CallMacro(ctx, "api_response", 200, user, "User found").(*ResponseBuilder).Send()
//
// // Using extensions
// Success(ctx, data).
//     Extend(WithTimestamp()).
//     Extend(WithVersion("1.0")).
//     Extend(WithCORS("*", "GET", "POST")).
//     Send()
//
// // Register custom macro
// RegisterMacro("custom_success", func(ctx *gin.Context, args ...interface{}) interface{} {
//     return Success(ctx, args[0]).
//         WithMeta("custom", true).
//         WithMeta("timestamp", time.Now().Unix())
// })
