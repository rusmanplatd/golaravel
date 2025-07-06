package helpers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// APIResponse represents a standard API response structure
type APIResponse struct {
	Success   bool        `json:"success"`
	Message   string      `json:"message,omitempty"`
	Data      interface{} `json:"data,omitempty"`
	Errors    interface{} `json:"errors,omitempty"`
	Meta      *Meta       `json:"meta,omitempty"`
	Timestamp time.Time   `json:"timestamp"`
}

// Meta contains metadata for the response
type Meta struct {
	Pagination *Pagination `json:"pagination,omitempty"`
	Total      int64       `json:"total,omitempty"`
	Count      int         `json:"count,omitempty"`
	RequestID  string      `json:"request_id,omitempty"`
}

// Pagination contains pagination information
type Pagination struct {
	NextCursor string `json:"next_cursor,omitempty"`
	PrevCursor string `json:"prev_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
	Limit      int    `json:"limit"`
}

// ErrorDetail represents detailed error information
type ErrorDetail struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

// Success sends a successful response
func Success(c *gin.Context, data interface{}) {
	response := APIResponse{
		Success:   true,
		Data:      data,
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusOK, response)
}

// SuccessWithMessage sends a successful response with a message
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	response := APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusOK, response)
}

// SuccessWithMeta sends a successful response with metadata
func SuccessWithMeta(c *gin.Context, data interface{}, meta *Meta) {
	response := APIResponse{
		Success:   true,
		Data:      data,
		Meta:      meta,
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusOK, response)
}

// Created sends a 201 Created response
func Created(c *gin.Context, data interface{}) {
	response := APIResponse{
		Success:   true,
		Message:   "Resource created successfully",
		Data:      data,
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusCreated, response)
}

// CreatedWithMessage sends a 201 Created response with a custom message
func CreatedWithMessage(c *gin.Context, message string, data interface{}) {
	response := APIResponse{
		Success:   true,
		Message:   message,
		Data:      data,
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusCreated, response)
}

// Updated sends a successful update response
func Updated(c *gin.Context, data interface{}) {
	response := APIResponse{
		Success:   true,
		Message:   "Resource updated successfully",
		Data:      data,
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusOK, response)
}

// Deleted sends a successful delete response
func Deleted(c *gin.Context) {
	response := APIResponse{
		Success:   true,
		Message:   "Resource deleted successfully",
		Timestamp: time.Now(),
	}
	c.JSON(http.StatusOK, response)
}

// NoContent sends a 204 No Content response
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Error sends an error response
func Error(c *gin.Context, statusCode int, message string) {
	response := APIResponse{
		Success:   false,
		Message:   message,
		Timestamp: time.Now(),
	}
	c.JSON(statusCode, response)
}

// ErrorWithDetails sends an error response with detailed errors
func ErrorWithDetails(c *gin.Context, statusCode int, message string, errors interface{}) {
	response := APIResponse{
		Success:   false,
		Message:   message,
		Errors:    errors,
		Timestamp: time.Now(),
	}
	c.JSON(statusCode, response)
}

// BadRequest sends a 400 Bad Request response
func BadRequest(c *gin.Context, message string) {
	Error(c, http.StatusBadRequest, message)
}

// BadRequestWithDetails sends a 400 Bad Request response with detailed errors
func BadRequestWithDetails(c *gin.Context, message string, errors interface{}) {
	ErrorWithDetails(c, http.StatusBadRequest, message, errors)
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "Unauthorized"
	}
	Error(c, http.StatusUnauthorized, message)
}

// Forbidden sends a 403 Forbidden response
func Forbidden(c *gin.Context, message string) {
	if message == "" {
		message = "Forbidden"
	}
	Error(c, http.StatusForbidden, message)
}

// NotFound sends a 404 Not Found response
func NotFound(c *gin.Context, message string) {
	if message == "" {
		message = "Resource not found"
	}
	Error(c, http.StatusNotFound, message)
}

// MethodNotAllowed sends a 405 Method Not Allowed response
func MethodNotAllowed(c *gin.Context, message string) {
	if message == "" {
		message = "Method not allowed"
	}
	Error(c, http.StatusMethodNotAllowed, message)
}

// Conflict sends a 409 Conflict response
func Conflict(c *gin.Context, message string) {
	if message == "" {
		message = "Conflict"
	}
	Error(c, http.StatusConflict, message)
}

// UnprocessableEntity sends a 422 Unprocessable Entity response
func UnprocessableEntity(c *gin.Context, message string, errors interface{}) {
	if message == "" {
		message = "Validation failed"
	}
	ErrorWithDetails(c, http.StatusUnprocessableEntity, message, errors)
}

// TooManyRequests sends a 429 Too Many Requests response
func TooManyRequests(c *gin.Context, message string) {
	if message == "" {
		message = "Too many requests"
	}
	Error(c, http.StatusTooManyRequests, message)
}

// InternalServerError sends a 500 Internal Server Error response
func InternalServerError(c *gin.Context, message string) {
	if message == "" {
		message = "Internal server error"
	}
	Error(c, http.StatusInternalServerError, message)
}

// ServiceUnavailable sends a 503 Service Unavailable response
func ServiceUnavailable(c *gin.Context, message string) {
	if message == "" {
		message = "Service unavailable"
	}
	Error(c, http.StatusServiceUnavailable, message)
}

// Paginated sends a paginated response
func Paginated(c *gin.Context, data interface{}, nextCursor, prevCursor string, hasMore bool, limit int) {
	meta := &Meta{
		Pagination: &Pagination{
			NextCursor: nextCursor,
			PrevCursor: prevCursor,
			HasMore:    hasMore,
			Limit:      limit,
		},
	}
	SuccessWithMeta(c, data, meta)
}

// PaginatedWithCount sends a paginated response with count
func PaginatedWithCount(c *gin.Context, data interface{}, nextCursor, prevCursor string, hasMore bool, limit int, count int, total int64) {
	meta := &Meta{
		Pagination: &Pagination{
			NextCursor: nextCursor,
			PrevCursor: prevCursor,
			HasMore:    hasMore,
			Limit:      limit,
		},
		Count: count,
		Total: total,
	}
	SuccessWithMeta(c, data, meta)
}

// ValidationError creates a validation error detail
func ValidationError(field, message string) ErrorDetail {
	return ErrorDetail{
		Field:   field,
		Message: message,
		Code:    "validation_error",
	}
}

// ValidationErrors creates multiple validation error details
func ValidationErrors(errors map[string]string) []ErrorDetail {
	var details []ErrorDetail
	for field, message := range errors {
		details = append(details, ValidationError(field, message))
	}
	return details
}

// GetRequestID extracts request ID from context
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get("request_id"); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}

// WithRequestID adds request ID to the response meta
func WithRequestID(c *gin.Context, meta *Meta) *Meta {
	if meta == nil {
		meta = &Meta{}
	}
	meta.RequestID = GetRequestID(c)
	return meta
}

// JSON sends a custom JSON response
func JSON(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, data)
}

// XML sends an XML response
func XML(c *gin.Context, statusCode int, data interface{}) {
	c.XML(statusCode, data)
}

// HTML renders an HTML template
func HTML(c *gin.Context, statusCode int, name string, data interface{}) {
	c.HTML(statusCode, name, data)
}

// Redirect sends a redirect response
func Redirect(c *gin.Context, statusCode int, location string) {
	c.Redirect(statusCode, location)
}

// File sends a file response
func File(c *gin.Context, filepath string) {
	c.File(filepath)
}

// FileAttachment sends a file as an attachment
func FileAttachment(c *gin.Context, filepath, filename string) {
	c.FileAttachment(filepath, filename)
}

// Data sends raw data response
func Data(c *gin.Context, statusCode int, contentType string, data []byte) {
	c.Data(statusCode, contentType, data)
}

// Stream sends a streaming response
func Stream(c *gin.Context, step func(w gin.ResponseWriter) bool) {
	c.Stream(step)
} 