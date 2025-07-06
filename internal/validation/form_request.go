package validation

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// FormRequest represents a Laravel-style form request
type FormRequest interface {
	// Authorize determines if the user is authorized to make this request
	Authorize(ctx *gin.Context) bool

	// Rules returns the validation rules that apply to the request
	Rules() map[string]string

	// RulesArray returns the validation rules as arrays (for complex rules)
	RulesArray() map[string][]string

	// Messages returns custom error messages for validation rules
	Messages() map[string]string

	// Attributes returns custom attribute names for validation
	Attributes() map[string]string

	// PrepareForValidation allows you to prepare the data before validation
	PrepareForValidation(ctx *gin.Context) error

	// After allows you to perform additional validation after the main validation
	After(ctx *gin.Context, validator *Validator) error

	// WithValidator allows you to configure the validator instance
	WithValidator(validator *Validator) *Validator

	// StopOnFirstFailure determines if validation should stop on first failure
	StopOnFirstFailure() bool

	// Validated returns only the validated data
	Validated(ctx *gin.Context) (map[string]interface{}, error)

	// Safe returns the validated data that is safe to use
	Safe(ctx *gin.Context) (map[string]interface{}, error)

	// Only returns only the specified fields from the validated data
	Only(ctx *gin.Context, fields ...string) (map[string]interface{}, error)

	// Except returns all validated data except the specified fields
	Except(ctx *gin.Context, fields ...string) (map[string]interface{}, error)

	// Has checks if the request has a specific field
	Has(ctx *gin.Context, field string) bool

	// Get gets a specific field value from the request
	Get(ctx *gin.Context, field string) interface{}

	// Input gets a specific field value with a default
	Input(ctx *gin.Context, field string, defaultValue interface{}) interface{}

	// String gets a field as string
	String(ctx *gin.Context, field string) string

	// Int gets a field as int
	Int(ctx *gin.Context, field string) int

	// Float gets a field as float64
	Float(ctx *gin.Context, field string) float64

	// Bool gets a field as bool
	Bool(ctx *gin.Context, field string) bool

	// Array gets a field as array
	Array(ctx *gin.Context, field string) []interface{}

	// File gets a field as file
	File(ctx *gin.Context, field string) interface{}

	// AllFiles gets all files from the request
	AllFiles(ctx *gin.Context) map[string]interface{}

	// HasFile checks if the request has a file
	HasFile(ctx *gin.Context, field string) bool

	// Filled checks if a field is filled (not empty)
	Filled(ctx *gin.Context, field string) bool

	// Missing checks if a field is missing
	Missing(ctx *gin.Context, field string) bool

	// WhenFilled executes a callback when a field is filled
	WhenFilled(ctx *gin.Context, field string, callback func(interface{}))

	// WhenHas executes a callback when a field exists
	WhenHas(ctx *gin.Context, field string, callback func(interface{}))

	// Merge merges additional data into the request
	Merge(ctx *gin.Context, data map[string]interface{})

	// MergeIfMissing merges data only if the keys don't exist
	MergeIfMissing(ctx *gin.Context, data map[string]interface{})

	// Replace replaces the request data entirely
	Replace(ctx *gin.Context, data map[string]interface{})

	// Flush removes all data from the request
	Flush(ctx *gin.Context)

	// Keys returns all field names in the request
	Keys(ctx *gin.Context) []string

	// All returns all data from the request
	All(ctx *gin.Context) map[string]interface{}

	// Query gets a query parameter
	Query(ctx *gin.Context, key string, defaultValue ...string) string

	// QueryArray gets a query parameter as array
	QueryArray(ctx *gin.Context, key string) []string

	// QueryMap gets a query parameter as map
	QueryMap(ctx *gin.Context, key string) map[string]string

	// Header gets a header value
	Header(ctx *gin.Context, key string, defaultValue ...string) string

	// Cookie gets a cookie value
	Cookie(ctx *gin.Context, key string) (string, error)

	// UserAgent gets the user agent
	UserAgent(ctx *gin.Context) string

	// IP gets the client IP
	IP(ctx *gin.Context) string

	// Method gets the HTTP method
	Method(ctx *gin.Context) string

	// URL gets the request URL
	URL(ctx *gin.Context) string

	// FullURL gets the full request URL
	FullURL(ctx *gin.Context) string

	// Is checks if the request matches a pattern
	Is(ctx *gin.Context, pattern string) bool

	// RouteIs checks if the current route matches a pattern
	RouteIs(ctx *gin.Context, pattern string) bool

	// WantsJSON checks if the request wants JSON
	WantsJSON(ctx *gin.Context) bool

	// AcceptsJSON checks if the request accepts JSON
	AcceptsJSON(ctx *gin.Context) bool

	// AcceptsHTML checks if the request accepts HTML
	AcceptsHTML(ctx *gin.Context) bool

	// Accepts checks if the request accepts a specific content type
	Accepts(ctx *gin.Context, contentTypes ...string) string

	// Format gets the expected response format
	Format(ctx *gin.Context, defaultFormat string) string

	// IsJson checks if the request is JSON
	IsJson(ctx *gin.Context) bool

	// Ajax checks if the request is an AJAX request
	Ajax(ctx *gin.Context) bool

	// Pjax checks if the request is a PJAX request
	Pjax(ctx *gin.Context) bool

	// Secure checks if the request is secure (HTTPS)
	Secure(ctx *gin.Context) bool

	// Validate validates the request
	Validate(ctx *gin.Context) error

	// ValidateResolved validates the request after it has been resolved
	ValidateResolved(ctx *gin.Context) error

	// PassesAuthorization checks if the request passes authorization
	PassesAuthorization(ctx *gin.Context) bool

	// FailedAuthorization handles failed authorization
	FailedAuthorization(ctx *gin.Context)

	// FailedValidation handles failed validation
	FailedValidation(ctx *gin.Context, errors ValidationErrors)

	// Response creates a response for failed validation
	Response(ctx *gin.Context, errors ValidationErrors)

	// GetValidatorInstance gets the validator instance
	GetValidatorInstance(ctx *gin.Context) *Validator

	// SetContainer sets the container instance
	SetContainer(container interface{})

	// SetRedirector sets the redirector instance
	SetRedirector(redirector interface{})
}

// BaseFormRequest provides a base implementation of FormRequest
type BaseFormRequest struct {
	container  interface{}
	redirector interface{}
}

// NewBaseFormRequest creates a new BaseFormRequest instance
func NewBaseFormRequest() *BaseFormRequest {
	return &BaseFormRequest{}
}

// Authorize determines if the user is authorized to make this request
func (r *BaseFormRequest) Authorize(ctx *gin.Context) bool {
	return true
}

// Rules returns the validation rules that apply to the request
func (r *BaseFormRequest) Rules() map[string]string {
	return map[string]string{}
}

// RulesArray returns the validation rules as arrays (for complex rules)
func (r *BaseFormRequest) RulesArray() map[string][]string {
	return map[string][]string{}
}

// Messages returns custom error messages for validation rules
func (r *BaseFormRequest) Messages() map[string]string {
	return map[string]string{}
}

// Attributes returns custom attribute names for validation
func (r *BaseFormRequest) Attributes() map[string]string {
	return map[string]string{}
}

// StopOnFirstFailure determines if validation should stop on first failure
func (r *BaseFormRequest) StopOnFirstFailure() bool {
	return false
}

// PrepareForValidation allows you to prepare the data before validation
func (r *BaseFormRequest) PrepareForValidation(ctx *gin.Context) error {
	return nil
}

// After allows you to perform additional validation after the main validation
func (r *BaseFormRequest) After(ctx *gin.Context, validator *Validator) error {
	return nil
}

// WithValidator allows you to configure the validator instance
func (r *BaseFormRequest) WithValidator(validator *Validator) *Validator {
	return validator
}

// Validated returns only the validated data
func (r *BaseFormRequest) Validated(ctx *gin.Context) (map[string]interface{}, error) {
	data := r.All(ctx)
	rules := r.Rules()

	validated := make(map[string]interface{})
	for field := range rules {
		if value, exists := data[field]; exists {
			validated[field] = value
		}
	}

	return validated, nil
}

// Safe returns the validated data that is safe to use
func (r *BaseFormRequest) Safe(ctx *gin.Context) (map[string]interface{}, error) {
	return r.Validated(ctx)
}

// Only returns only the specified fields from the validated data
func (r *BaseFormRequest) Only(ctx *gin.Context, fields ...string) (map[string]interface{}, error) {
	data := r.All(ctx)
	result := make(map[string]interface{})

	for _, field := range fields {
		if value, exists := data[field]; exists {
			result[field] = value
		}
	}

	return result, nil
}

// Except returns all validated data except the specified fields
func (r *BaseFormRequest) Except(ctx *gin.Context, fields ...string) (map[string]interface{}, error) {
	data := r.All(ctx)
	result := make(map[string]interface{})

	excludeMap := make(map[string]bool)
	for _, field := range fields {
		excludeMap[field] = true
	}

	for key, value := range data {
		if !excludeMap[key] {
			result[key] = value
		}
	}

	return result, nil
}

// Has checks if the request has a specific field
func (r *BaseFormRequest) Has(ctx *gin.Context, field string) bool {
	data := r.All(ctx)
	_, exists := data[field]
	return exists
}

// Get gets a specific field value from the request
func (r *BaseFormRequest) Get(ctx *gin.Context, field string) interface{} {
	data := r.All(ctx)
	return data[field]
}

// Input gets a specific field value with a default
func (r *BaseFormRequest) Input(ctx *gin.Context, field string, defaultValue interface{}) interface{} {
	data := r.All(ctx)
	if value, exists := data[field]; exists {
		return value
	}
	return defaultValue
}

// String gets a field as string
func (r *BaseFormRequest) String(ctx *gin.Context, field string) string {
	value := r.Get(ctx, field)
	if value == nil {
		return ""
	}
	return fmt.Sprintf("%v", value)
}

// Int gets a field as int
func (r *BaseFormRequest) Int(ctx *gin.Context, field string) int {
	value := r.Get(ctx, field)
	if value == nil {
		return 0
	}

	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if i, err := fmt.Sscanf(v, "%d", new(int)); err == nil && i == 1 {
			var result int
			fmt.Sscanf(v, "%d", &result)
			return result
		}
	}
	return 0
}

// Float gets a field as float64
func (r *BaseFormRequest) Float(ctx *gin.Context, field string) float64 {
	value := r.Get(ctx, field)
	if value == nil {
		return 0.0
	}

	switch v := value.(type) {
	case float64:
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case string:
		if f, err := fmt.Sscanf(v, "%f", new(float64)); err == nil && f == 1 {
			var result float64
			fmt.Sscanf(v, "%f", &result)
			return result
		}
	}
	return 0.0
}

// Bool gets a field as bool
func (r *BaseFormRequest) Bool(ctx *gin.Context, field string) bool {
	value := r.Get(ctx, field)
	if value == nil {
		return false
	}

	switch v := value.(type) {
	case bool:
		return v
	case string:
		return strings.ToLower(v) == "true" || v == "1" || strings.ToLower(v) == "yes" || strings.ToLower(v) == "on"
	case int:
		return v != 0
	case int64:
		return v != 0
	case float64:
		return v != 0
	}
	return false
}

// Array gets a field as array
func (r *BaseFormRequest) Array(ctx *gin.Context, field string) []interface{} {
	value := r.Get(ctx, field)
	if value == nil {
		return []interface{}{}
	}

	if arr, ok := value.([]interface{}); ok {
		return arr
	}

	// Try to convert from reflect.Value
	rv := reflect.ValueOf(value)
	if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
		result := make([]interface{}, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			result[i] = rv.Index(i).Interface()
		}
		return result
	}

	return []interface{}{}
}

// File gets a field as file
func (r *BaseFormRequest) File(ctx *gin.Context, field string) interface{} {
	file, _ := ctx.FormFile(field)
	return file
}

// AllFiles gets all files from the request
func (r *BaseFormRequest) AllFiles(ctx *gin.Context) map[string]interface{} {
	form, _ := ctx.MultipartForm()
	if form == nil {
		return map[string]interface{}{}
	}

	files := make(map[string]interface{})
	for key, fileHeaders := range form.File {
		if len(fileHeaders) == 1 {
			files[key] = fileHeaders[0]
		} else {
			files[key] = fileHeaders
		}
	}
	return files
}

// HasFile checks if the request has a file
func (r *BaseFormRequest) HasFile(ctx *gin.Context, field string) bool {
	_, err := ctx.FormFile(field)
	return err == nil
}

// Filled checks if a field is filled (not empty)
func (r *BaseFormRequest) Filled(ctx *gin.Context, field string) bool {
	value := r.Get(ctx, field)
	if value == nil {
		return false
	}

	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) != ""
	case []interface{}:
		return len(v) > 0
	case map[string]interface{}:
		return len(v) > 0
	default:
		return true
	}
}

// Missing checks if a field is missing
func (r *BaseFormRequest) Missing(ctx *gin.Context, field string) bool {
	return !r.Has(ctx, field)
}

// WhenFilled executes a callback when a field is filled
func (r *BaseFormRequest) WhenFilled(ctx *gin.Context, field string, callback func(interface{})) {
	if r.Filled(ctx, field) {
		callback(r.Get(ctx, field))
	}
}

// WhenHas executes a callback when a field exists
func (r *BaseFormRequest) WhenHas(ctx *gin.Context, field string, callback func(interface{})) {
	if r.Has(ctx, field) {
		callback(r.Get(ctx, field))
	}
}

// Merge merges additional data into the request
func (r *BaseFormRequest) Merge(ctx *gin.Context, data map[string]interface{}) {
	for key, value := range data {
		ctx.Set("request_"+key, value)
	}
}

// MergeIfMissing merges data only if the keys don't exist
func (r *BaseFormRequest) MergeIfMissing(ctx *gin.Context, data map[string]interface{}) {
	for key, value := range data {
		if !r.Has(ctx, key) {
			ctx.Set("request_"+key, value)
		}
	}
}

// Replace replaces the request data entirely
func (r *BaseFormRequest) Replace(ctx *gin.Context, data map[string]interface{}) {
	// Clear existing request data
	for key := range r.All(ctx) {
		ctx.Set("request_"+key, nil)
	}

	// Set new data
	for key, value := range data {
		ctx.Set("request_"+key, value)
	}
}

// Flush removes all data from the request
func (r *BaseFormRequest) Flush(ctx *gin.Context) {
	for key := range r.All(ctx) {
		ctx.Set("request_"+key, nil)
	}
}

// Keys returns all field names in the request
func (r *BaseFormRequest) Keys(ctx *gin.Context) []string {
	data := r.All(ctx)
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	return keys
}

// All returns all data from the request
func (r *BaseFormRequest) All(ctx *gin.Context) map[string]interface{} {
	data := make(map[string]interface{})

	// Get JSON data
	if ctx.Request.Header.Get("Content-Type") == "application/json" {
		var jsonData map[string]interface{}
		if err := ctx.ShouldBindJSON(&jsonData); err == nil {
			for key, value := range jsonData {
				data[key] = value
			}
		}
	}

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

	// Get URL params
	for _, param := range ctx.Params {
		data[param.Key] = param.Value
	}

	// Get query params
	for key, values := range ctx.Request.URL.Query() {
		if len(values) == 1 {
			data[key] = values[0]
		} else {
			data[key] = values
		}
	}

	// Get custom data from context
	for key, value := range ctx.Keys {
		if strings.HasPrefix(key, "request_") {
			realKey := strings.TrimPrefix(key, "request_")
			data[realKey] = value
		}
	}

	return data
}

// Query gets a query parameter
func (r *BaseFormRequest) Query(ctx *gin.Context, key string, defaultValue ...string) string {
	value := ctx.Query(key)
	if value == "" && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return value
}

// QueryArray gets a query parameter as array
func (r *BaseFormRequest) QueryArray(ctx *gin.Context, key string) []string {
	return ctx.QueryArray(key)
}

// QueryMap gets a query parameter as map
func (r *BaseFormRequest) QueryMap(ctx *gin.Context, key string) map[string]string {
	return ctx.QueryMap(key)
}

// Header gets a header value
func (r *BaseFormRequest) Header(ctx *gin.Context, key string, defaultValue ...string) string {
	value := ctx.GetHeader(key)
	if value == "" && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return value
}

// Cookie gets a cookie value
func (r *BaseFormRequest) Cookie(ctx *gin.Context, key string) (string, error) {
	return ctx.Cookie(key)
}

// UserAgent gets the user agent
func (r *BaseFormRequest) UserAgent(ctx *gin.Context) string {
	return ctx.GetHeader("User-Agent")
}

// IP gets the client IP
func (r *BaseFormRequest) IP(ctx *gin.Context) string {
	return ctx.ClientIP()
}

// Method gets the HTTP method
func (r *BaseFormRequest) Method(ctx *gin.Context) string {
	return ctx.Request.Method
}

// URL gets the request URL
func (r *BaseFormRequest) URL(ctx *gin.Context) string {
	return ctx.Request.URL.Path
}

// FullURL gets the full request URL
func (r *BaseFormRequest) FullURL(ctx *gin.Context) string {
	return ctx.Request.URL.String()
}

// Is checks if the request matches a pattern
func (r *BaseFormRequest) Is(ctx *gin.Context, pattern string) bool {
	// Simple pattern matching - can be enhanced
	return strings.Contains(ctx.Request.URL.Path, pattern)
}

// RouteIs checks if the current route matches a pattern
func (r *BaseFormRequest) RouteIs(ctx *gin.Context, pattern string) bool {
	// This would need to be implemented based on your routing system
	return false
}

// WantsJSON checks if the request wants JSON
func (r *BaseFormRequest) WantsJSON(ctx *gin.Context) bool {
	accept := ctx.GetHeader("Accept")
	return strings.Contains(accept, "application/json")
}

// AcceptsJSON checks if the request accepts JSON
func (r *BaseFormRequest) AcceptsJSON(ctx *gin.Context) bool {
	return r.WantsJSON(ctx)
}

// AcceptsHTML checks if the request accepts HTML
func (r *BaseFormRequest) AcceptsHTML(ctx *gin.Context) bool {
	accept := ctx.GetHeader("Accept")
	return strings.Contains(accept, "text/html")
}

// Accepts checks if the request accepts a specific content type
func (r *BaseFormRequest) Accepts(ctx *gin.Context, contentTypes ...string) string {
	accept := ctx.GetHeader("Accept")
	for _, contentType := range contentTypes {
		if strings.Contains(accept, contentType) {
			return contentType
		}
	}
	return ""
}

// Format gets the expected response format
func (r *BaseFormRequest) Format(ctx *gin.Context, defaultFormat string) string {
	if r.WantsJSON(ctx) {
		return "json"
	}
	if r.AcceptsHTML(ctx) {
		return "html"
	}
	return defaultFormat
}

// IsJson checks if the request is JSON
func (r *BaseFormRequest) IsJson(ctx *gin.Context) bool {
	contentType := ctx.GetHeader("Content-Type")
	return strings.Contains(contentType, "application/json")
}

// Ajax checks if the request is an AJAX request
func (r *BaseFormRequest) Ajax(ctx *gin.Context) bool {
	return ctx.GetHeader("X-Requested-With") == "XMLHttpRequest"
}

// Pjax checks if the request is a PJAX request
func (r *BaseFormRequest) Pjax(ctx *gin.Context) bool {
	return ctx.GetHeader("X-PJAX") != ""
}

// Secure checks if the request is secure (HTTPS)
func (r *BaseFormRequest) Secure(ctx *gin.Context) bool {
	return ctx.Request.TLS != nil
}

// Validate validates the request
func (r *BaseFormRequest) Validate(ctx *gin.Context) error {
	// Check authorization first
	if !r.PassesAuthorization(ctx) {
		r.FailedAuthorization(ctx)
		return fmt.Errorf("unauthorized")
	}

	// Prepare for validation
	if err := r.PrepareForValidation(ctx); err != nil {
		return err
	}

	// Get validator instance
	validator := r.GetValidatorInstance(ctx)

	// Configure validator
	validator = r.WithValidator(validator)

	// Validate
	if err := validator.Validate(); err != nil {
		if validationErrors, ok := err.(ValidationErrors); ok {
			r.FailedValidation(ctx, validationErrors)
			return err
		}
		return err
	}

	// Additional validation
	if err := r.After(ctx, validator); err != nil {
		return err
	}

	return nil
}

// ValidateResolved validates the request after it has been resolved
func (r *BaseFormRequest) ValidateResolved(ctx *gin.Context) error {
	return r.Validate(ctx)
}

// PassesAuthorization checks if the request passes authorization
func (r *BaseFormRequest) PassesAuthorization(ctx *gin.Context) bool {
	return r.Authorize(ctx)
}

// FailedAuthorization handles failed authorization
func (r *BaseFormRequest) FailedAuthorization(ctx *gin.Context) {
	helpers.Forbidden(ctx, "This action is unauthorized")
}

// FailedValidation handles failed validation
func (r *BaseFormRequest) FailedValidation(ctx *gin.Context, errors ValidationErrors) {
	r.Response(ctx, errors)
}

// Response creates a response for failed validation
func (r *BaseFormRequest) Response(ctx *gin.Context, errors ValidationErrors) {
	ctx.JSON(http.StatusUnprocessableEntity, gin.H{
		"message": "The given data was invalid.",
		"errors":  r.formatValidationErrors(errors),
	})
}

// formatValidationErrors formats validation errors for response
func (r *BaseFormRequest) formatValidationErrors(errors ValidationErrors) map[string][]string {
	formatted := make(map[string][]string)

	for _, error := range errors.Errors {
		formatted[error.Field] = append(formatted[error.Field], error.Message)
	}

	return formatted
}

// GetValidatorInstance gets the validator instance
func (r *BaseFormRequest) GetValidatorInstance(ctx *gin.Context) *Validator {
	data := r.All(ctx)
	rules := r.convertRulesToSlices(r.Rules())
	messages := r.Messages()

	return Make(data, rules, messages)
}

// convertRulesToSlices converts string rules to slice format
func (r *BaseFormRequest) convertRulesToSlices(rules map[string]string) map[string][]string {
	converted := make(map[string][]string)

	for field, ruleString := range rules {
		converted[field] = strings.Split(ruleString, "|")
	}

	return converted
}

// SetContainer sets the container instance
func (r *BaseFormRequest) SetContainer(container interface{}) {
	r.container = container
}

// SetRedirector sets the redirector instance
func (r *BaseFormRequest) SetRedirector(redirector interface{}) {
	r.redirector = redirector
}

// ValidateFormRequest validates a form request
func ValidateFormRequest(ctx *gin.Context, request FormRequest) error {
	return request.Validate(ctx)
}

// ResolveFormRequest resolves and validates a form request
func ResolveFormRequest(ctx *gin.Context, request FormRequest) error {
	return request.ValidateResolved(ctx)
}

// FormRequestMiddleware creates a middleware for form request validation
func FormRequestMiddleware(requestType reflect.Type) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// Create new instance of the request type
		request := reflect.New(requestType).Interface().(FormRequest)

		// Validate the request
		if err := ValidateFormRequest(ctx, request); err != nil {
			ctx.Abort()
			return
		}

		// Store the validated request in context
		ctx.Set("validated_request", request)
		ctx.Next()
	}
}

// GetValidatedRequest gets the validated request from context
func GetValidatedRequest(ctx *gin.Context) (FormRequest, bool) {
	if request, exists := ctx.Get("validated_request"); exists {
		if formRequest, ok := request.(FormRequest); ok {
			return formRequest, true
		}
	}
	return nil, false
}
