package http

import (
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// FormRequest represents a Laravel-like form request
type FormRequest interface {
	// Authorize determines if the user is authorized to make this request
	Authorize(ctx *gin.Context) bool

	// Rules returns the validation rules that apply to the request
	Rules() map[string][]string

	// Messages returns custom error messages for validation rules
	Messages() map[string]string

	// Attributes returns custom attribute names for validation
	Attributes() map[string]string

	// PrepareForValidation allows modification of input before validation
	PrepareForValidation(ctx *gin.Context) error

	// PassedValidation is called after validation passes
	PassedValidation(ctx *gin.Context) error

	// FailedValidation is called when validation fails
	FailedValidation(ctx *gin.Context, errors map[string][]string) error

	// FailedAuthorization is called when authorization fails
	FailedAuthorization(ctx *gin.Context) error
}

// BaseFormRequest provides base functionality for form requests
type BaseFormRequest struct {
	validated map[string]interface{}
	errors    map[string][]string
}

// NewBaseFormRequest creates a new base form request
func NewBaseFormRequest() *BaseFormRequest {
	return &BaseFormRequest{
		validated: make(map[string]interface{}),
		errors:    make(map[string][]string),
	}
}

// Authorize provides default authorization (always true)
func (r *BaseFormRequest) Authorize(ctx *gin.Context) bool {
	return true
}

// Rules provides default rules (empty)
func (r *BaseFormRequest) Rules() map[string][]string {
	return make(map[string][]string)
}

// Messages provides default messages (empty)
func (r *BaseFormRequest) Messages() map[string]string {
	return make(map[string]string)
}

// Attributes provides default attributes (empty)
func (r *BaseFormRequest) Attributes() map[string]string {
	return make(map[string]string)
}

// PrepareForValidation provides default preparation (no-op)
func (r *BaseFormRequest) PrepareForValidation(ctx *gin.Context) error {
	return nil
}

// PassedValidation provides default passed validation (no-op)
func (r *BaseFormRequest) PassedValidation(ctx *gin.Context) error {
	return nil
}

// FailedValidation provides default failed validation response
func (r *BaseFormRequest) FailedValidation(ctx *gin.Context, errors map[string][]string) error {
	ctx.JSON(http.StatusUnprocessableEntity, gin.H{
		"message": "The given data was invalid.",
		"errors":  errors,
	})
	return fmt.Errorf("validation failed")
}

// FailedAuthorization provides default failed authorization response
func (r *BaseFormRequest) FailedAuthorization(ctx *gin.Context) error {
	ctx.JSON(http.StatusForbidden, gin.H{
		"message": "This action is unauthorized.",
	})
	return fmt.Errorf("authorization failed")
}

// GetValidated returns the validated data
func (r *BaseFormRequest) GetValidated() map[string]interface{} {
	return r.validated
}

// GetErrors returns validation errors
func (r *BaseFormRequest) GetErrors() map[string][]string {
	return r.errors
}

// ValidateRequest validates a form request
func ValidateRequest(ctx *gin.Context, request FormRequest) error {
	// Check authorization first
	if !request.Authorize(ctx) {
		return request.FailedAuthorization(ctx)
	}

	// Prepare for validation
	if err := request.PrepareForValidation(ctx); err != nil {
		return err
	}

	// Get validation rules
	rules := request.Rules()
	if len(rules) == 0 {
		// No validation rules, call passed validation and return
		return request.PassedValidation(ctx)
	}

	// Get request data
	data := getRequestData(ctx)

	// Create validator with data and rules
	validator := validation.Make(data, rules, request.Messages())

	// Validate data
	validator.Validate()
	errors := validator.Errors()

	if len(errors) > 0 {
		// Validation failed
		return request.FailedValidation(ctx, errors)
	}

	// Store validated data (only the fields that were validated)
	if baseRequest, ok := request.(*BaseFormRequest); ok {
		validated := make(map[string]interface{})
		for field := range rules {
			if value, exists := data[field]; exists {
				validated[field] = value
			}
		}
		baseRequest.validated = validated
	}

	// Call passed validation
	return request.PassedValidation(ctx)
}

// getRequestData extracts data from the request
func getRequestData(ctx *gin.Context) map[string]interface{} {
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
	if err := ctx.Request.ParseForm(); err == nil {
		for key, values := range ctx.Request.Form {
			if len(values) == 1 {
				data[key] = values[0]
			} else {
				data[key] = values
			}
		}
	}

	// Get multipart form data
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

	// Get query parameters
	for key, values := range ctx.Request.URL.Query() {
		if len(values) == 1 {
			data[key] = values[0]
		} else {
			data[key] = values
		}
	}

	// Get route parameters
	for _, param := range ctx.Params {
		data[param.Key] = param.Value
	}

	return data
}

// FormRequestMiddleware creates middleware for form request validation
func FormRequestMiddleware(request FormRequest) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if err := ValidateRequest(ctx, request); err != nil {
			ctx.Abort()
			return
		}

		// Store validated data in context
		if baseRequest, ok := request.(*BaseFormRequest); ok {
			ctx.Set("validated", baseRequest.GetValidated())
		}

		ctx.Next()
	}
}

// GetValidatedData retrieves validated data from context
func GetValidatedData(ctx *gin.Context) map[string]interface{} {
	if data, exists := ctx.Get("validated"); exists {
		if validated, ok := data.(map[string]interface{}); ok {
			return validated
		}
	}
	return make(map[string]interface{})
}

// PolicyBasedFormRequest extends BaseFormRequest with policy-based authorization
type PolicyBasedFormRequest struct {
	*BaseFormRequest
	policy   interface{}
	method   string
	resource interface{}
}

// NewPolicyBasedFormRequest creates a new policy-based form request
func NewPolicyBasedFormRequest(policy interface{}, method string, resource interface{}) *PolicyBasedFormRequest {
	return &PolicyBasedFormRequest{
		BaseFormRequest: NewBaseFormRequest(),
		policy:          policy,
		method:          method,
		resource:        resource,
	}
}

// Authorize checks authorization using policy
func (r *PolicyBasedFormRequest) Authorize(ctx *gin.Context) bool {
	if r.policy == nil {
		return true
	}

	// Use reflection to call policy method
	policyValue := reflect.ValueOf(r.policy)
	methodValue := policyValue.MethodByName(r.method)

	if !methodValue.IsValid() {
		return false
	}

	// Prepare arguments for policy method
	args := []reflect.Value{
		reflect.ValueOf(ctx), // Context
	}

	// Add resource if provided
	if r.resource != nil {
		args = append(args, reflect.ValueOf(r.resource))
	}

	// Call policy method
	results := methodValue.Call(args)
	if len(results) > 0 {
		if result, ok := results[0].Interface().(bool); ok {
			return result
		}
	}

	return false
}

// ConditionalFormRequest allows conditional validation rules
type ConditionalFormRequest struct {
	*BaseFormRequest
	conditions map[string]func(*gin.Context) bool
	rulesets   map[string]map[string][]string
}

// NewConditionalFormRequest creates a new conditional form request
func NewConditionalFormRequest() *ConditionalFormRequest {
	return &ConditionalFormRequest{
		BaseFormRequest: NewBaseFormRequest(),
		conditions:      make(map[string]func(*gin.Context) bool),
		rulesets:        make(map[string]map[string][]string),
	}
}

// AddCondition adds a conditional ruleset
func (r *ConditionalFormRequest) AddCondition(name string, condition func(*gin.Context) bool, rules map[string][]string) {
	r.conditions[name] = condition
	r.rulesets[name] = rules
}

// Rules returns rules based on conditions
func (r *ConditionalFormRequest) Rules() map[string][]string {
	// This would need context to evaluate conditions
	// For now, return empty rules
	return make(map[string][]string)
}

// RulesForContext returns rules based on context conditions
func (r *ConditionalFormRequest) RulesForContext(ctx *gin.Context) map[string][]string {
	allRules := make(map[string][]string)

	for name, condition := range r.conditions {
		if condition(ctx) {
			rules := r.rulesets[name]
			for field, fieldRules := range rules {
				if existingRules, exists := allRules[field]; exists {
					allRules[field] = append(existingRules, fieldRules...)
				} else {
					allRules[field] = fieldRules
				}
			}
		}
	}

	return allRules
}

// RequestValidator provides advanced request validation
type RequestValidator struct {
	rules      map[string][]string
	messages   map[string]string
	attributes map[string]string
	sometimes  map[string]func(interface{}) bool
}

// NewRequestValidator creates a new request validator
func NewRequestValidator() *RequestValidator {
	return &RequestValidator{
		rules:      make(map[string][]string),
		messages:   make(map[string]string),
		attributes: make(map[string]string),
		sometimes:  make(map[string]func(interface{}) bool),
	}
}

// AddRule adds a validation rule
func (v *RequestValidator) AddRule(field string, rules []string) *RequestValidator {
	v.rules[field] = rules
	return v
}

// AddMessage adds a custom message
func (v *RequestValidator) AddMessage(field, message string) *RequestValidator {
	v.messages[field] = message
	return v
}

// AddAttribute adds a custom attribute name
func (v *RequestValidator) AddAttribute(field, attribute string) *RequestValidator {
	v.attributes[field] = attribute
	return v
}

// Sometimes adds conditional validation
func (v *RequestValidator) Sometimes(field string, condition func(interface{}) bool) *RequestValidator {
	v.sometimes[field] = condition
	return v
}

// Validate validates the data
func (v *RequestValidator) Validate(data map[string]interface{}) (map[string]interface{}, map[string][]string) {
	// Filter rules based on sometimes conditions
	activeRules := make(map[string][]string)
	for field, rules := range v.rules {
		if condition, exists := v.sometimes[field]; exists {
			if value, hasValue := data[field]; hasValue && condition(value) {
				activeRules[field] = rules
			}
		} else {
			activeRules[field] = rules
		}
	}

	// Create validator with data and rules
	validator := validation.Make(data, activeRules, v.messages)

	// Validate data
	validator.Validate()
	errors := validator.Errors()

	if len(errors) > 0 {
		return nil, errors
	}

	// Return validated data (only the fields that were validated)
	validated := make(map[string]interface{})
	for field := range activeRules {
		if value, exists := data[field]; exists {
			validated[field] = value
		}
	}

	return validated, nil
}

// FileUploadFormRequest handles file upload validation
type FileUploadFormRequest struct {
	*BaseFormRequest
	maxFileSize  int64
	allowedMimes []string
}

// NewFileUploadFormRequest creates a new file upload form request
func NewFileUploadFormRequest(maxFileSize int64, allowedMimes []string) *FileUploadFormRequest {
	return &FileUploadFormRequest{
		BaseFormRequest: NewBaseFormRequest(),
		maxFileSize:     maxFileSize,
		allowedMimes:    allowedMimes,
	}
}

// PrepareForValidation prepares file upload validation
func (r *FileUploadFormRequest) PrepareForValidation(ctx *gin.Context) error {
	// Parse multipart form
	if err := ctx.Request.ParseMultipartForm(r.maxFileSize); err != nil {
		return errors.New("file too large")
	}

	// Validate file types
	if ctx.Request.MultipartForm != nil {
		for fieldName, files := range ctx.Request.MultipartForm.File {
			for _, file := range files {
				if !r.isAllowedMime(file.Header.Get("Content-Type")) {
					return fmt.Errorf("file type not allowed for field %s", fieldName)
				}
			}
		}
	}

	return nil
}

// isAllowedMime checks if the MIME type is allowed
func (r *FileUploadFormRequest) isAllowedMime(mimeType string) bool {
	if len(r.allowedMimes) == 0 {
		return true
	}

	for _, allowed := range r.allowedMimes {
		if strings.EqualFold(mimeType, allowed) {
			return true
		}
	}

	return false
}

// FormRequestFactory creates form requests
type FormRequestFactory struct {
	requests map[string]func() FormRequest
}

// NewFormRequestFactory creates a new form request factory
func NewFormRequestFactory() *FormRequestFactory {
	return &FormRequestFactory{
		requests: make(map[string]func() FormRequest),
	}
}

// Register registers a form request
func (f *FormRequestFactory) Register(name string, factory func() FormRequest) {
	f.requests[name] = factory
}

// Create creates a form request by name
func (f *FormRequestFactory) Create(name string) (FormRequest, error) {
	if factory, exists := f.requests[name]; exists {
		return factory(), nil
	}
	return nil, fmt.Errorf("form request %s not found", name)
}

// GetRegistered returns all registered form request names
func (f *FormRequestFactory) GetRegistered() []string {
	var names []string
	for name := range f.requests {
		names = append(names, name)
	}
	return names
}

// Global form request factory
var globalFormRequestFactory = NewFormRequestFactory()

// RegisterFormRequest registers a form request globally
func RegisterFormRequest(name string, factory func() FormRequest) {
	globalFormRequestFactory.Register(name, factory)
}

// CreateFormRequest creates a form request globally
func CreateFormRequest(name string) (FormRequest, error) {
	return globalFormRequestFactory.Create(name)
}

// GetRegisteredFormRequests returns all registered form request names
func GetRegisteredFormRequests() []string {
	return globalFormRequestFactory.GetRegistered()
}
