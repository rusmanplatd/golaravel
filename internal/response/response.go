package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response represents a standard API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    int         `json:"code,omitempty"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Meta    *Pagination `json:"meta,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    int         `json:"code,omitempty"`
}

// Pagination represents pagination metadata
type Pagination struct {
	CurrentPage int   `json:"current_page"`
	PerPage     int   `json:"per_page"`
	Total       int64 `json:"total"`
	LastPage    int   `json:"last_page"`
	From        int   `json:"from"`
	To          int   `json:"to"`
}

// JSON sends a successful response
func JSON(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

// SuccessWithMessage sends a successful response with a message
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// JSONError sends an error response
func JSONError(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, Response{
		Success: false,
		Error:   message,
		Code:    statusCode,
	})
}

// JSONErrorWithData sends an error response with additional data
func JSONErrorWithData(c *gin.Context, statusCode int, message string, data interface{}) {
	c.JSON(statusCode, Response{
		Success: false,
		Error:   message,
		Data:    data,
		Code:    statusCode,
	})
}

// JSONValidationError sends a validation error response
func JSONValidationError(c *gin.Context, errors interface{}) {
	c.JSON(http.StatusUnprocessableEntity, Response{
		Success: false,
		Error:   "Validation failed",
		Data:    errors,
		Code:    http.StatusUnprocessableEntity,
	})
}

// JSONNotFound sends a not found response
func JSONNotFound(c *gin.Context, message string) {
	if message == "" {
		message = "Resource not found"
	}
	c.JSON(http.StatusNotFound, Response{
		Success: false,
		Error:   message,
		Code:    http.StatusNotFound,
	})
}

// JSONUnauthorized sends an unauthorized response
func JSONUnauthorized(c *gin.Context, message string) {
	if message == "" {
		message = "Unauthorized"
	}
	c.JSON(http.StatusUnauthorized, Response{
		Success: false,
		Error:   message,
		Code:    http.StatusUnauthorized,
	})
}

// JSONForbidden sends a forbidden response
func JSONForbidden(c *gin.Context, message string) {
	if message == "" {
		message = "Forbidden"
	}
	c.JSON(http.StatusForbidden, Response{
		Success: false,
		Error:   message,
		Code:    http.StatusForbidden,
	})
}

// JSONBadRequest sends a bad request response
func JSONBadRequest(c *gin.Context, message string) {
	if message == "" {
		message = "Bad request"
	}
	c.JSON(http.StatusBadRequest, Response{
		Success: false,
		Error:   message,
		Code:    http.StatusBadRequest,
	})
}

// JSONInternalServerError sends an internal server error response
func JSONInternalServerError(c *gin.Context, message string) {
	if message == "" {
		message = "Internal server error"
	}
	c.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Error:   message,
		Code:    http.StatusInternalServerError,
	})
}

// JSONCreated sends a created response
func JSONCreated(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    data,
		Code:    http.StatusCreated,
	})
}

// CreatedWithMessage sends a created response with a message
func CreatedWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Message: message,
		Data:    data,
		Code:    http.StatusCreated,
	})
}

// NoContent sends a no content response
func NoContent(c *gin.Context) {
	c.JSON(http.StatusNoContent, Response{
		Success: true,
		Code:    http.StatusNoContent,
	})
}

// JSONPaginated sends a paginated response
func JSONPaginated(c *gin.Context, data interface{}, pagination *Pagination) {
	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Data:    data,
		Meta:    pagination,
	})
}

// PaginatedWithMessage sends a paginated response with a message
func PaginatedWithMessage(c *gin.Context, message string, data interface{}, pagination *Pagination) {
	c.JSON(http.StatusOK, PaginatedResponse{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    pagination,
	})
}

// Custom sends a custom response
func Custom(c *gin.Context, statusCode int, response interface{}) {
	c.JSON(statusCode, response)
}

// NewPagination creates a new pagination object
func NewPagination(currentPage, perPage int, total int64) *Pagination {
	lastPage := int((total + int64(perPage) - 1) / int64(perPage))
	if lastPage < 1 {
		lastPage = 1
	}

	from := (currentPage-1)*perPage + 1
	to := currentPage * perPage

	if int64(to) > total {
		to = int(total)
	}

	if from > to {
		from = 0
		to = 0
	}

	return &Pagination{
		CurrentPage: currentPage,
		PerPage:     perPage,
		Total:       total,
		LastPage:    lastPage,
		From:        from,
		To:          to,
	}
}
