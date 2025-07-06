package middleware

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// ValidateRequest creates middleware for validating requests with custom rules
func ValidateRequest(rules map[string][]string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Extract request data
		data := extractRequestData(ctx)

		// Create validator
		var msgs map[string]string
		if len(messages) > 0 {
			msgs = messages[0]
		}

		validator := validation.Make(data, rules, msgs)

		// Validate
		if err := validator.Validate(); err != nil {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "The given data was invalid.",
				"errors":  validator.Errors(),
			})
			ctx.Abort()
			return
		}

		// Store validated data in context
		ctx.Set("validated_data", data)
		ctx.Next()
	}
}

// ValidateFormRequest creates middleware for validating form requests
func ValidateFormRequest(requestType reflect.Type) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Create new instance of the request type
		requestValue := reflect.New(requestType)
		request := requestValue.Interface().(validation.FormRequest)

		// Validate the request
		if err := validation.ValidateFormRequest(ctx, request); err != nil {
			ctx.Abort()
			return
		}

		// Store validated request in context
		ctx.Set("validated_request", request)
		ctx.Next()
	}
}

// ValidateWithPreset creates middleware for validating with presets
func ValidateWithPreset(preset string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// TODO: Implement when validation presets are available
		// For now, just pass through
		ctx.Next()
	}
}

// ValidateConditional creates middleware for conditional validation
func ValidateConditional(conditionalRules func(*validation.ConditionalValidator)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// TODO: Implement when conditional validation is available
		// For now, just pass through
		ctx.Next()
	}
}

// ValidateJSON creates middleware for JSON-specific validation
func ValidateJSON(rules map[string][]string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Check content type
		if ctx.GetHeader("Content-Type") != "application/json" {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Content-Type must be application/json",
			})
			ctx.Abort()
			return
		}

		// Parse JSON
		var data map[string]interface{}
		if err := ctx.ShouldBindJSON(&data); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Invalid JSON format",
				"error":   err.Error(),
			})
			ctx.Abort()
			return
		}

		// Create validator
		var msgs map[string]string
		if len(messages) > 0 {
			msgs = messages[0]
		}

		validator := validation.Make(data, rules, msgs)

		// Validate
		if err := validator.Validate(); err != nil {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "The given data was invalid.",
				"errors":  validator.Errors(),
			})
			ctx.Abort()
			return
		}

		// Store validated data in context
		ctx.Set("validated_data", data)
		ctx.Next()
	}
}

// ValidateQuery creates middleware for query parameter validation
func ValidateQuery(rules map[string][]string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Extract query parameters
		data := make(map[string]interface{})
		for key, values := range ctx.Request.URL.Query() {
			if len(values) == 1 {
				data[key] = values[0]
			} else {
				data[key] = values
			}
		}

		// Create validator
		var msgs map[string]string
		if len(messages) > 0 {
			msgs = messages[0]
		}

		validator := validation.Make(data, rules, msgs)

		// Validate
		if err := validator.Validate(); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Invalid query parameters.",
				"errors":  validator.Errors(),
			})
			ctx.Abort()
			return
		}

		// Store validated data in context
		ctx.Set("validated_query", data)
		ctx.Next()
	}
}

// ValidateFile creates middleware for file upload validation
func ValidateFile(rules map[string][]string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Parse multipart form
		if err := ctx.Request.ParseMultipartForm(32 << 20); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Failed to parse multipart form",
				"error":   err.Error(),
			})
			ctx.Abort()
			return
		}

		// Extract form data and files
		data := make(map[string]interface{})

		// Add form values
		if ctx.Request.MultipartForm != nil {
			for key, values := range ctx.Request.MultipartForm.Value {
				if len(values) == 1 {
					data[key] = values[0]
				} else {
					data[key] = values
				}
			}

			// Add file information
			for key, files := range ctx.Request.MultipartForm.File {
				if len(files) == 1 {
					file := files[0]
					data[key] = map[string]interface{}{
						"filename": file.Filename,
						"size":     file.Size,
						"header":   file.Header,
					}
				} else {
					fileInfos := make([]map[string]interface{}, len(files))
					for i, file := range files {
						fileInfos[i] = map[string]interface{}{
							"filename": file.Filename,
							"size":     file.Size,
							"header":   file.Header,
						}
					}
					data[key] = fileInfos
				}
			}
		}

		// Create validator
		var msgs map[string]string
		if len(messages) > 0 {
			msgs = messages[0]
		}

		validator := validation.Make(data, rules, msgs)

		// Validate
		if err := validator.Validate(); err != nil {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "File validation failed.",
				"errors":  validator.Errors(),
			})
			ctx.Abort()
			return
		}

		// Store validated data in context
		ctx.Set("validated_data", data)
		ctx.Next()
	}
}

// ValidateArray creates middleware for array validation
func ValidateArray(itemRules []string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Parse JSON array
		var data []interface{}
		if err := ctx.ShouldBindJSON(&data); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Expected JSON array",
				"error":   err.Error(),
			})
			ctx.Abort()
			return
		}

		// TODO: Implement array validation when API is ready
		// For now, just validate using basic validator
		// Validate each item in the array
		for i, item := range data {
			itemMap := map[string]interface{}{
				"item": item,
			}
			rules := map[string][]string{
				"item": itemRules,
			}
			validator := validation.Make(itemMap, rules)
			if err := validator.Validate(); err != nil {
				ctx.JSON(http.StatusUnprocessableEntity, gin.H{
					"message": fmt.Sprintf("Array item %d validation failed.", i),
					"errors":  validator.Errors(),
				})
				ctx.Abort()
				return
			}
		}

		// Store validated data in context
		ctx.Set("validated_array", data)
		ctx.Next()
	}
}

// ValidateNested creates middleware for nested object validation
func ValidateNested(nestedRules map[string]map[string][]string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Parse JSON object
		var data map[string]interface{}
		if err := ctx.ShouldBindJSON(&data); err != nil {
			ctx.JSON(http.StatusBadRequest, gin.H{
				"message": "Expected JSON object",
				"error":   err.Error(),
			})
			ctx.Abort()
			return
		}

		// TODO: Implement nested validation when API is ready
		// For now, flatten the nested rules and validate
		flatRules := make(map[string][]string)
		for field, rules := range nestedRules {
			for subField, subRules := range rules {
				flatRules[field+"."+subField] = subRules
			}
		}

		// Create validator with flattened rules
		validator := validation.Make(data, flatRules)
		if err := validator.Validate(); err != nil {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "Nested validation failed.",
				"errors":  validator.Errors(),
			})
			ctx.Abort()
			return
		}

		// Store validated data in context
		ctx.Set("validated_data", data)
		ctx.Next()
	}
}

// Helper functions

// extractRequestData extracts data from various request sources
func extractRequestData(ctx *gin.Context) map[string]interface{} {
	data := make(map[string]interface{})

	// Try JSON first
	var jsonData map[string]interface{}
	if err := ctx.ShouldBindJSON(&jsonData); err == nil {
		for key, value := range jsonData {
			data[key] = value
		}
		return data
	}

	// Try form data
	if err := ctx.Request.ParseForm(); err == nil {
		for key, values := range ctx.Request.Form {
			if len(values) == 1 {
				data[key] = values[0]
			} else {
				data[key] = values
			}
		}
	}

	// Try multipart form
	if err := ctx.Request.ParseMultipartForm(32 << 20); err == nil {
		if ctx.Request.MultipartForm != nil {
			for key, values := range ctx.Request.MultipartForm.Value {
				if len(values) == 1 {
					data[key] = values[0]
				} else {
					data[key] = values
				}
			}
		}
	}

	// Add URL parameters
	for _, param := range ctx.Params {
		data[param.Key] = param.Value
	}

	// Add query parameters
	for key, values := range ctx.Request.URL.Query() {
		if len(values) == 1 {
			data[key] = values[0]
		} else {
			data[key] = values
		}
	}

	return data
}

// formatValidationErrors formats validation errors for response
func formatValidationErrors(errors validation.ValidationErrors) map[string][]string {
	formatted := make(map[string][]string)

	for _, error := range errors.Errors {
		formatted[error.Field] = append(formatted[error.Field], error.Message)
	}

	return formatted
}

// GetValidatedData retrieves validated data from context
func GetValidatedData(ctx *gin.Context) map[string]interface{} {
	if data, exists := ctx.Get("validated_data"); exists {
		if validated, ok := data.(map[string]interface{}); ok {
			return validated
		}
	}
	return make(map[string]interface{})
}

// GetValidatedQuery retrieves validated query parameters from context
func GetValidatedQuery(ctx *gin.Context) map[string]interface{} {
	if data, exists := ctx.Get("validated_query"); exists {
		if validated, ok := data.(map[string]interface{}); ok {
			return validated
		}
	}
	return make(map[string]interface{})
}

// GetValidatedRequest retrieves validated form request from context
func GetValidatedRequest(ctx *gin.Context) (validation.FormRequest, bool) {
	if request, exists := ctx.Get("validated_request"); exists {
		if formRequest, ok := request.(validation.FormRequest); ok {
			return formRequest, true
		}
	}
	return nil, false
}

// GetValidatedArray retrieves validated array from context
func GetValidatedArray(ctx *gin.Context) []interface{} {
	if data, exists := ctx.Get("validated_array"); exists {
		if validated, ok := data.([]interface{}); ok {
			return validated
		}
	}
	return []interface{}{}
}

// Validation middleware builder for fluent interface
type ValidationBuilder struct {
	rules    map[string][]string
	messages map[string]string
}

// NewValidationBuilder creates a new validation builder
func NewValidationBuilder() *ValidationBuilder {
	return &ValidationBuilder{
		rules:    make(map[string][]string),
		messages: make(map[string]string),
	}
}

// Rule adds a validation rule
func (b *ValidationBuilder) Rule(field string, rules ...string) *ValidationBuilder {
	b.rules[field] = rules
	return b
}

// Message adds a custom message
func (b *ValidationBuilder) Message(key, message string) *ValidationBuilder {
	b.messages[key] = message
	return b
}

// Build creates the validation middleware
func (b *ValidationBuilder) Build() gin.HandlerFunc {
	return ValidateRequest(b.rules, b.messages)
}

// BuildJSON creates JSON validation middleware
func (b *ValidationBuilder) BuildJSON() gin.HandlerFunc {
	return ValidateJSON(b.rules, b.messages)
}

// BuildQuery creates query validation middleware
func (b *ValidationBuilder) BuildQuery() gin.HandlerFunc {
	return ValidateQuery(b.rules, b.messages)
}

// Example usage functions

// UserRegistrationValidation creates validation middleware for user registration
func UserRegistrationValidation() gin.HandlerFunc {
	return NewValidationBuilder().
		Rule("name", "required", "string", "min:2", "max:100").
		Rule("email", "required", "email", "unique:users,email").
		Rule("password", "required", "string", "min:8", "strong_password").
		Rule("password_confirmation", "required", "string", "confirmed").
		Message("name.required", "Please provide your full name.").
		Message("email.unique", "This email address is already registered.").
		Message("password.strong_password", "Password must be strong.").
		Build()
}

// ProductCreateValidation creates validation middleware for product creation
func ProductCreateValidation() gin.HandlerFunc {
	// TODO: Implement conditional validation when API is ready
	return ValidateJSON(map[string][]string{
		"name":     {"required", "string", "min:3", "max:255"},
		"price":    {"required", "numeric", "min:0"},
		"category": {"required", "string"},
	})
}

// FileUploadValidation creates validation middleware for file uploads
func FileUploadValidation() gin.HandlerFunc {
	return ValidateFile(map[string][]string{
		"file":        {"required", "file", "max:10240"}, // 10MB max
		"title":       {"required", "string", "min:3", "max:255"},
		"description": {"sometimes", "string", "max:1000"},
	}, map[string]string{
		"file.required":  "Please select a file to upload.",
		"file.max":       "File size cannot exceed 10MB.",
		"title.required": "Please provide a title for the file.",
	})
}

// APIValidation creates validation middleware for API endpoints
func APIValidation() gin.HandlerFunc {
	return ValidateJSON(map[string][]string{
		"api_key":   {"required", "string", "min:32", "max:64"},
		"timestamp": {"required", "integer"},
		"signature": {"required", "string"},
		"data":      {"required"},
	}, map[string]string{
		"api_key.required":   "API key is required.",
		"timestamp.required": "Timestamp is required.",
		"signature.required": "Request signature is required.",
		"data.required":      "Request data is required.",
	})
}
