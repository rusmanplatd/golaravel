package middleware

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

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
		// Extract request data
		data := extractRequestData(ctx)

		// Get preset rules
		presetRules, found := validation.GetValidationPreset(preset)
		if !found {
			ctx.JSON(http.StatusInternalServerError, gin.H{
				"message": fmt.Sprintf("Validation preset '%s' not found", preset),
			})
			ctx.Abort()
			return
		}

		// Convert preset rules to the expected format
		rules := make(map[string][]string)
		for field, fieldRules := range presetRules {
			// Handle different types of rule definitions
			switch r := fieldRules.(type) {
			case []string:
				rules[field] = r
			case string:
				rules[field] = strings.Split(r, "|")
			case []interface{}:
				stringRules := make([]string, len(r))
				for i, rule := range r {
					stringRules[i] = fmt.Sprintf("%v", rule)
				}
				rules[field] = stringRules
			default:
				rules[field] = []string{fmt.Sprintf("%v", fieldRules)}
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

// ValidateConditional creates middleware for conditional validation
func ValidateConditional(conditionalRules func(*validation.ConditionalValidator)) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Extract request data
		data := extractRequestData(ctx)

		// Create conditional validator
		validator := validation.NewValidator()
		conditionalValidator := validation.NewConditionalValidator(validator)
		conditionalValidator.SetData(data)

		// Apply conditional rules
		conditionalRules(conditionalValidator)

		// Validate
		errors := conditionalValidator.Validate()

		// If there are validation errors, return them
		if len(errors) > 0 {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "Conditional validation failed.",
				"errors":  errors,
			})
			ctx.Abort()
			return
		}

		// Store validated data in context
		ctx.Set("validated_data", data)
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

		// Implement array validation
		errors := make(map[string][]string)

		// Create validator for each array item
		for i, item := range data {
			// Convert item to map if it's an object
			itemMap, ok := item.(map[string]interface{})
			if !ok {
				// For primitive values, create a simple map with "value" key
				itemMap = map[string]interface{}{"value": item}
			}

			// Create rules map for this item
			rules := make(map[string][]string)
			for key := range itemMap {
				rules[key] = itemRules
			}

			// Create validator
			var msgs map[string]string
			if len(messages) > 0 {
				msgs = messages[0]
			}

			validator := validation.Make(itemMap, rules, msgs)

			// Validate
			if err := validator.Validate(); err != nil {
				// Get errors from validator
				validatorErrors := validator.Errors()
				for field, fieldErrors := range validatorErrors {
					indexedField := fmt.Sprintf("%d.%s", i, field)
					errors[indexedField] = fieldErrors
				}
			}
		}

		// If there are validation errors, return them
		if len(errors) > 0 {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "Array validation failed.",
				"errors":  errors,
			})
			ctx.Abort()
			return
		}

		// Store validated array in context
		ctx.Set("validated_array", data)
		ctx.Next()
	}
}

// ValidateArrayWithRules creates middleware for array validation with specific rules for each field
func ValidateArrayWithRules(fieldRules map[string][]string, messages ...map[string]string) gin.HandlerFunc {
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

		// Implement array validation
		errors := make(map[string][]string)

		// Create validator for each array item
		for i, item := range data {
			// Convert item to map if it's an object
			itemMap, ok := item.(map[string]interface{})
			if !ok {
				errors["format"] = []string{"Each item in the array must be an object"}
				continue
			}

			// Create validator
			var msgs map[string]string
			if len(messages) > 0 {
				msgs = messages[0]
			}

			validator := validation.Make(itemMap, fieldRules, msgs)

			// Validate
			if err := validator.Validate(); err != nil {
				// Get errors from validator
				validatorErrors := validator.Errors()
				for field, fieldErrors := range validatorErrors {
					indexedField := fmt.Sprintf("%d.%s", i, field)
					errors[indexedField] = fieldErrors
				}
			}
		}

		// If there are validation errors, return them
		if len(errors) > 0 {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "Array validation failed.",
				"errors":  errors,
			})
			ctx.Abort()
			return
		}

		// Store validated array in context
		ctx.Set("validated_array", data)
		ctx.Next()
	}
}

// ValidateNested creates middleware for nested object validation
func ValidateNested(nestedRules map[string]map[string][]string, messages ...map[string]string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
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

		// Implement nested validation
		errors := make(map[string][]string)

		// Validate each nested object
		for field, rules := range nestedRules {
			// Get the nested object
			nestedObj, exists := data[field]
			if !exists {
				// If the field is required, add an error
				if _, required := rules["required"]; required {
					errors[field] = []string{fmt.Sprintf("The %s field is required", field)}
				}
				continue
			}

			// Handle different types of nested structures
			switch typedObj := nestedObj.(type) {
			case map[string]interface{}:
				// Regular nested object
				validateNestedObject(field, typedObj, rules, messages, errors)

			case []interface{}:
				// Array of nested objects
				for i, item := range typedObj {
					itemMap, ok := item.(map[string]interface{})
					if !ok {
						errors[fmt.Sprintf("%s.%d", field, i)] = []string{"Must be an object"}
						continue
					}

					// Create a new errors map for this item
					itemErrors := make(map[string][]string)
					validateNestedObject(field, itemMap, rules, messages, itemErrors)

					// Add indexed errors
					for errField, errMsgs := range itemErrors {
						indexedField := fmt.Sprintf("%s.%d.%s", field, i, strings.TrimPrefix(errField, field+"."))
						errors[indexedField] = errMsgs
					}
				}

			default:
				errors[field] = []string{fmt.Sprintf("The %s field must be an object or array of objects", field)}
			}
		}

		// If there are validation errors, return them
		if len(errors) > 0 {
			ctx.JSON(http.StatusUnprocessableEntity, gin.H{
				"message": "Nested validation failed.",
				"errors":  errors,
			})
			ctx.Abort()
			return
		}

		// Store validated data in context
		ctx.Set("validated_data", data)
		ctx.Next()
	}
}

// validateNestedObject validates a nested object against rules
func validateNestedObject(fieldPrefix string, nestedMap map[string]interface{}, rules map[string][]string, messages []map[string]string, errors map[string][]string) {
	// Create validator for nested object
	var msgs map[string]string
	if len(messages) > 0 {
		msgs = messages[0]
	}

	validator := validation.Make(nestedMap, rules, msgs)

	// Validate
	if err := validator.Validate(); err != nil {
		// Get errors from validator
		validatorErrors := validator.Errors()
		for nestedField, fieldErrors := range validatorErrors {
			// Create nested field path
			nestedPath := fmt.Sprintf("%s.%s", fieldPrefix, nestedField)
			errors[nestedPath] = fieldErrors
		}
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
	return ValidateConditional(func(cv *validation.ConditionalValidator) {
		// Always validate these fields
		cv.Sometimes("name", []string{"required", "string", "min:3", "max:255"})
		cv.Sometimes("price", []string{"required", "numeric", "min:0"})
		cv.Sometimes("category", []string{"required", "string"})

		// Conditional validation based on product type
		cv.When(validation.FieldEquals("type", "digital"), func(cv *validation.ConditionalValidator) {
			cv.Sometimes("file_size", []string{"required", "numeric", "max:10000"})
			cv.Sometimes("download_link", []string{"required", "url"})
		})

		// Validation for physical products
		cv.When(validation.FieldEquals("type", "physical"), func(cv *validation.ConditionalValidator) {
			cv.Sometimes("weight", []string{"required", "numeric", "min:0"})
			cv.Sometimes("dimensions", []string{"required", "string"})
		})

		// Validation for subscription products
		cv.When(validation.FieldEquals("type", "subscription"), func(cv *validation.ConditionalValidator) {
			cv.Sometimes("billing_period", []string{"required", "in:monthly,yearly,weekly"})
			cv.Sometimes("trial_days", []string{"sometimes", "numeric", "min:0"})
		})

		// If product is on sale, validate discount fields
		cv.When(validation.FieldEquals("on_sale", true), func(cv *validation.ConditionalValidator) {
			cv.Sometimes("sale_price", []string{"required", "numeric", "min:0"})
			cv.Sometimes("sale_ends_at", []string{"required", "date"})
		})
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
