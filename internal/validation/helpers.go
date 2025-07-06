package validation

import (
	"reflect"

	"github.com/gin-gonic/gin"
)

// ValidateRequest validates a request struct and binds it to the context
func ValidateRequest(ctx *gin.Context, request FormRequest) error {
	// Validate the request (which internally handles data binding)
	if err := request.Validate(ctx); err != nil {
		return err
	}

	return nil
}

// BindAndValidate binds and validates a request in one step
func BindAndValidate(ctx *gin.Context, request FormRequest) error {
	return ValidateRequest(ctx, request)
}

// ValidateAndGet validates a request and returns the validated data
func ValidateAndGet(ctx *gin.Context, request FormRequest) (map[string]interface{}, error) {
	if err := ValidateRequest(ctx, request); err != nil {
		return nil, err
	}

	return request.Validated(ctx)
}

// ValidateJSON validates JSON data against rules
func ValidateJSON(ctx *gin.Context, rules map[string]string, messages ...map[string]string) error {
	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		return err
	}

	rulesSlice := make(map[string][]string)
	for field, rule := range rules {
		rulesSlice[field] = parseRule(rule)
	}

	var msgs map[string]string
	if len(messages) > 0 {
		msgs = messages[0]
	}

	validator := Make(data, rulesSlice, msgs)
	return validator.Validate()
}

// ValidateForm validates form data against rules
func ValidateForm(ctx *gin.Context, rules map[string]string, messages ...map[string]string) error {
	data := make(map[string]interface{})

	// Get form data
	if ctx.Request.Form != nil {
		for key, values := range ctx.Request.Form {
			if len(values) == 1 {
				data[key] = values[0]
			} else {
				data[key] = values
			}
		}
	}

	rulesSlice := make(map[string][]string)
	for field, rule := range rules {
		rulesSlice[field] = parseRule(rule)
	}

	var msgs map[string]string
	if len(messages) > 0 {
		msgs = messages[0]
	}

	validator := Make(data, rulesSlice, msgs)
	return validator.Validate()
}

// ValidateQuery validates query parameters against rules
func ValidateQuery(ctx *gin.Context, rules map[string]string, messages ...map[string]string) error {
	data := make(map[string]interface{})

	// Get query parameters
	for key, values := range ctx.Request.URL.Query() {
		if len(values) == 1 {
			data[key] = values[0]
		} else {
			data[key] = values
		}
	}

	rulesSlice := make(map[string][]string)
	for field, rule := range rules {
		rulesSlice[field] = parseRule(rule)
	}

	var msgs map[string]string
	if len(messages) > 0 {
		msgs = messages[0]
	}

	validator := Make(data, rulesSlice, msgs)
	return validator.Validate()
}

// parseRule converts a rule string to a slice of rules
func parseRule(rule string) []string {
	if rule == "" {
		return []string{}
	}

	// Split by pipe character
	rules := []string{}
	parts := splitRule(rule)

	for _, part := range parts {
		if part != "" {
			rules = append(rules, part)
		}
	}

	return rules
}

// splitRule splits a rule string by pipe, handling escaped pipes
func splitRule(rule string) []string {
	var parts []string
	var current []rune
	var escaped bool

	for _, r := range rule {
		if escaped {
			current = append(current, r)
			escaped = false
			continue
		}

		if r == '\\' {
			escaped = true
			continue
		}

		if r == '|' {
			parts = append(parts, string(current))
			current = []rune{}
			continue
		}

		current = append(current, r)
	}

	if len(current) > 0 {
		parts = append(parts, string(current))
	}

	return parts
}

// CreateFormRequest creates a new form request instance
func CreateFormRequest(requestType reflect.Type) FormRequest {
	return reflect.New(requestType).Interface().(FormRequest)
}

// GetFormRequestType gets the type of a form request
func GetFormRequestType(request FormRequest) reflect.Type {
	return reflect.TypeOf(request).Elem()
}

// IsFormRequest checks if a value implements FormRequest
func IsFormRequest(value interface{}) bool {
	_, ok := value.(FormRequest)
	return ok
}

// Quick validation functions for common patterns

// RequiredString validates that a field is a required string
func RequiredString(value interface{}, field string) error {
	data := map[string]interface{}{field: value}
	rules := map[string][]string{field: {"required", "string"}}
	validator := Make(data, rules)
	return validator.Validate()
}

// RequiredEmail validates that a field is a required email
func RequiredEmail(value interface{}, field string) error {
	data := map[string]interface{}{field: value}
	rules := map[string][]string{field: {"required", "email"}}
	validator := Make(data, rules)
	return validator.Validate()
}

// RequiredInteger validates that a field is a required integer
func RequiredInteger(value interface{}, field string) error {
	data := map[string]interface{}{field: value}
	rules := map[string][]string{field: {"required", "integer"}}
	validator := Make(data, rules)
	return validator.Validate()
}

// OptionalString validates that a field is an optional string
func OptionalString(value interface{}, field string) error {
	data := map[string]interface{}{field: value}
	rules := map[string][]string{field: {"sometimes", "string"}}
	validator := Make(data, rules)
	return validator.Validate()
}

// OptionalEmail validates that a field is an optional email
func OptionalEmail(value interface{}, field string) error {
	data := map[string]interface{}{field: value}
	rules := map[string][]string{field: {"sometimes", "email"}}
	validator := Make(data, rules)
	return validator.Validate()
}

// OptionalInteger validates that a field is an optional integer
func OptionalInteger(value interface{}, field string) error {
	data := map[string]interface{}{field: value}
	rules := map[string][]string{field: {"sometimes", "integer"}}
	validator := Make(data, rules)
	return validator.Validate()
}
