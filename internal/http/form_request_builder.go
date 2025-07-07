package http

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// FormRequestBuilder provides a fluent API for building form requests
type FormRequestBuilder struct {
	rules           map[string][]string
	messages        map[string]string
	attributes      map[string]string
	authorizers     []AuthorizerFunc
	preparers       []PreparerFunc
	afterValidators []AfterValidatorFunc
	conditionals    map[string]ConditionalRule
	sometimes       map[string]SometimesRule
	stopOnFirst     bool
	customErrors    map[string]ErrorHandler
	redirects       map[string]string
	policies        []PolicyCheck
	guards          []GuardCheck
	middleware      []MiddlewareFunc
}

// AuthorizerFunc represents an authorization function
type AuthorizerFunc func(*gin.Context) (bool, error)

// PreparerFunc represents a preparation function
type PreparerFunc func(*gin.Context) error

// AfterValidatorFunc represents an after validation function
type AfterValidatorFunc func(*gin.Context, *validation.Validator) error

// ConditionalRule represents a conditional validation rule
type ConditionalRule struct {
	Condition func(*gin.Context) bool
	Rules     []string
}

// SometimesRule represents a sometimes validation rule
type SometimesRule struct {
	Condition func(interface{}) bool
	Rules     []string
}

// ErrorHandler represents a custom error handler
type ErrorHandler func(*gin.Context, error) error

// PolicyCheck represents a policy authorization check
type PolicyCheck struct {
	Policy   interface{}
	Method   string
	Resource interface{}
}

// GuardCheck represents a guard authorization check
type GuardCheck struct {
	Guard    string
	Required bool
}

// MiddlewareFunc represents middleware function
type MiddlewareFunc func(*gin.Context) error

// NewFormRequestBuilder creates a new form request builder
func NewFormRequestBuilder() *FormRequestBuilder {
	return &FormRequestBuilder{
		rules:           make(map[string][]string),
		messages:        make(map[string]string),
		attributes:      make(map[string]string),
		authorizers:     []AuthorizerFunc{},
		preparers:       []PreparerFunc{},
		afterValidators: []AfterValidatorFunc{},
		conditionals:    make(map[string]ConditionalRule),
		sometimes:       make(map[string]SometimesRule),
		customErrors:    make(map[string]ErrorHandler),
		redirects:       make(map[string]string),
		policies:        []PolicyCheck{},
		guards:          []GuardCheck{},
		middleware:      []MiddlewareFunc{},
	}
}

// Rule adds a validation rule
func (frb *FormRequestBuilder) Rule(field string, rules ...string) *FormRequestBuilder {
	frb.rules[field] = append(frb.rules[field], rules...)
	return frb
}

// Rules adds multiple validation rules
func (frb *FormRequestBuilder) Rules(rules map[string][]string) *FormRequestBuilder {
	for field, fieldRules := range rules {
		frb.rules[field] = append(frb.rules[field], fieldRules...)
	}
	return frb
}

// RulesString adds validation rules from string format
func (frb *FormRequestBuilder) RulesString(rules map[string]string) *FormRequestBuilder {
	for field, ruleString := range rules {
		frb.rules[field] = append(frb.rules[field], strings.Split(ruleString, "|")...)
	}
	return frb
}

// Message adds a custom validation message
func (frb *FormRequestBuilder) Message(key, message string) *FormRequestBuilder {
	frb.messages[key] = message
	return frb
}

// Messages adds multiple custom validation messages
func (frb *FormRequestBuilder) Messages(messages map[string]string) *FormRequestBuilder {
	for key, message := range messages {
		frb.messages[key] = message
	}
	return frb
}

// Attribute adds a custom attribute name
func (frb *FormRequestBuilder) Attribute(field, attribute string) *FormRequestBuilder {
	frb.attributes[field] = attribute
	return frb
}

// Attributes adds multiple custom attribute names
func (frb *FormRequestBuilder) Attributes(attributes map[string]string) *FormRequestBuilder {
	for field, attribute := range attributes {
		frb.attributes[field] = attribute
	}
	return frb
}

// Authorize adds an authorization check
func (frb *FormRequestBuilder) Authorize(authorizer AuthorizerFunc) *FormRequestBuilder {
	frb.authorizers = append(frb.authorizers, authorizer)
	return frb
}

// AuthorizeUser checks if user is authenticated
func (frb *FormRequestBuilder) AuthorizeUser() *FormRequestBuilder {
	return frb.Authorize(func(ctx *gin.Context) (bool, error) {
		_, exists := ctx.Get("user_id")
		return exists, nil
	})
}

// AuthorizeRole checks if user has a specific role
func (frb *FormRequestBuilder) AuthorizeRole(role string) *FormRequestBuilder {
	return frb.Authorize(func(ctx *gin.Context) (bool, error) {
		userRole, exists := ctx.Get("user_role")
		if !exists {
			return false, nil
		}
		return userRole == role, nil
	})
}

// AuthorizePermission checks if user has a specific permission
func (frb *FormRequestBuilder) AuthorizePermission(permission string) *FormRequestBuilder {
	return frb.Authorize(func(ctx *gin.Context) (bool, error) {
		userPermissions, exists := ctx.Get("user_permissions")
		if !exists {
			return false, nil
		}
		if perms, ok := userPermissions.([]string); ok {
			for _, perm := range perms {
				if perm == permission {
					return true, nil
				}
			}
		}
		return false, nil
	})
}

// AuthorizeOwner checks if user owns the resource
func (frb *FormRequestBuilder) AuthorizeOwner(resourceUserIDGetter func(*gin.Context) string) *FormRequestBuilder {
	return frb.Authorize(func(ctx *gin.Context) (bool, error) {
		userID, exists := ctx.Get("user_id")
		if !exists {
			return false, nil
		}
		resourceUserID := resourceUserIDGetter(ctx)
		return userID == resourceUserID, nil
	})
}

// Policy adds a policy-based authorization check
func (frb *FormRequestBuilder) Policy(policy interface{}, method string, resource interface{}) *FormRequestBuilder {
	frb.policies = append(frb.policies, PolicyCheck{
		Policy:   policy,
		Method:   method,
		Resource: resource,
	})
	return frb
}

// Guard adds a guard-based authorization check
func (frb *FormRequestBuilder) Guard(guard string, required bool) *FormRequestBuilder {
	frb.guards = append(frb.guards, GuardCheck{
		Guard:    guard,
		Required: required,
	})
	return frb
}

// Prepare adds a preparation function
func (frb *FormRequestBuilder) Prepare(preparer PreparerFunc) *FormRequestBuilder {
	frb.preparers = append(frb.preparers, preparer)
	return frb
}

// PrepareDefaults sets default values for missing fields
func (frb *FormRequestBuilder) PrepareDefaults(defaults map[string]interface{}) *FormRequestBuilder {
	return frb.Prepare(func(ctx *gin.Context) error {
		for field, defaultValue := range defaults {
			if _, exists := ctx.Get("request_" + field); !exists {
				ctx.Set("request_"+field, defaultValue)
			}
		}
		return nil
	})
}

// PrepareTransform transforms field values before validation
func (frb *FormRequestBuilder) PrepareTransform(field string, transformer func(interface{}) interface{}) *FormRequestBuilder {
	return frb.Prepare(func(ctx *gin.Context) error {
		if value, exists := ctx.Get("request_" + field); exists {
			transformed := transformer(value)
			ctx.Set("request_"+field, transformed)
		}
		return nil
	})
}

// PrepareMerge merges additional data into the request
func (frb *FormRequestBuilder) PrepareMerge(data map[string]interface{}) *FormRequestBuilder {
	return frb.Prepare(func(ctx *gin.Context) error {
		for field, value := range data {
			ctx.Set("request_"+field, value)
		}
		return nil
	})
}

// After adds an after validation function
func (frb *FormRequestBuilder) After(afterValidator AfterValidatorFunc) *FormRequestBuilder {
	frb.afterValidators = append(frb.afterValidators, afterValidator)
	return frb
}

// AfterCheck adds a custom validation check after main validation
func (frb *FormRequestBuilder) AfterCheck(checker func(*gin.Context, map[string]interface{}) error) *FormRequestBuilder {
	return frb.After(func(ctx *gin.Context, validator *validation.Validator) error {
		data := getRequestData(ctx)
		return checker(ctx, data)
	})
}

// AfterUnique adds a unique validation check
func (frb *FormRequestBuilder) AfterUnique(field, table, column string, ignoreID func(*gin.Context) string) *FormRequestBuilder {
	return frb.After(func(ctx *gin.Context, validator *validation.Validator) error {
		// This would integrate with your database layer
		// For now, it's a placeholder
		return nil
	})
}

// When adds a conditional rule
func (frb *FormRequestBuilder) When(field string, condition func(*gin.Context) bool, rules ...string) *FormRequestBuilder {
	frb.conditionals[field] = ConditionalRule{
		Condition: condition,
		Rules:     rules,
	}
	return frb
}

// WhenFilled adds a rule when field is filled
func (frb *FormRequestBuilder) WhenFilled(field string, rules ...string) *FormRequestBuilder {
	return frb.When(field, func(ctx *gin.Context) bool {
		value, exists := ctx.Get("request_" + field)
		if !exists {
			return false
		}
		if str, ok := value.(string); ok {
			return strings.TrimSpace(str) != ""
		}
		return value != nil
	}, rules...)
}

// WhenPresent adds a rule when field is present
func (frb *FormRequestBuilder) WhenPresent(field string, rules ...string) *FormRequestBuilder {
	return frb.When(field, func(ctx *gin.Context) bool {
		_, exists := ctx.Get("request_" + field)
		return exists
	}, rules...)
}

// Sometimes adds a sometimes rule
func (frb *FormRequestBuilder) Sometimes(field string, condition func(interface{}) bool, rules ...string) *FormRequestBuilder {
	frb.sometimes[field] = SometimesRule{
		Condition: condition,
		Rules:     rules,
	}
	return frb
}

// StopOnFirstFailure sets whether to stop on first validation failure
func (frb *FormRequestBuilder) StopOnFirstFailure(stop bool) *FormRequestBuilder {
	frb.stopOnFirst = stop
	return frb
}

// OnError adds a custom error handler
func (frb *FormRequestBuilder) OnError(errorType string, handler ErrorHandler) *FormRequestBuilder {
	frb.customErrors[errorType] = handler
	return frb
}

// OnValidationError adds a custom validation error handler
func (frb *FormRequestBuilder) OnValidationError(handler func(*gin.Context, map[string][]string) error) *FormRequestBuilder {
	return frb.OnError("validation", func(ctx *gin.Context, err error) error {
		if validationErrors, ok := err.(map[string][]string); ok {
			return handler(ctx, validationErrors)
		}
		return err
	})
}

// OnAuthorizationError adds a custom authorization error handler
func (frb *FormRequestBuilder) OnAuthorizationError(handler func(*gin.Context) error) *FormRequestBuilder {
	return frb.OnError("authorization", func(ctx *gin.Context, err error) error {
		return handler(ctx)
	})
}

// RedirectTo sets redirect URL for failed validation
func (frb *FormRequestBuilder) RedirectTo(url string) *FormRequestBuilder {
	frb.redirects["validation"] = url
	return frb
}

// RedirectToRoute sets redirect route for failed validation
func (frb *FormRequestBuilder) RedirectToRoute(route string) *FormRequestBuilder {
	frb.redirects["validation_route"] = route
	return frb
}

// RedirectBack sets redirect back for failed validation
func (frb *FormRequestBuilder) RedirectBack() *FormRequestBuilder {
	frb.redirects["validation"] = "back"
	return frb
}

// Middleware adds middleware to the form request
func (frb *FormRequestBuilder) Middleware(middleware MiddlewareFunc) *FormRequestBuilder {
	frb.middleware = append(frb.middleware, middleware)
	return frb
}

// ThrottleMiddleware adds rate limiting middleware
func (frb *FormRequestBuilder) ThrottleMiddleware(maxRequests int, duration string) *FormRequestBuilder {
	return frb.Middleware(func(ctx *gin.Context) error {
		// Rate limiting logic would go here
		return nil
	})
}

// CSRFMiddleware adds CSRF protection middleware
func (frb *FormRequestBuilder) CSRFMiddleware() *FormRequestBuilder {
	return frb.Middleware(func(ctx *gin.Context) error {
		// CSRF protection logic would go here
		return nil
	})
}

// Build creates the final form request
func (frb *FormRequestBuilder) Build() FormRequest {
	return &BuiltFormRequest{
		builder: frb,
	}
}

// BuiltFormRequest represents a form request built by FormRequestBuilder
type BuiltFormRequest struct {
	builder   *FormRequestBuilder
	validated map[string]interface{}
	errors    map[string][]string
}

// Authorize determines if the user is authorized to make this request
func (bfr *BuiltFormRequest) Authorize(ctx *gin.Context) bool {
	// Run middleware first
	for _, middleware := range bfr.builder.middleware {
		if err := middleware(ctx); err != nil {
			return false
		}
	}

	// Check guard-based authorization
	for _, guard := range bfr.builder.guards {
		if guard.Required {
			guardValue, exists := ctx.Get(guard.Guard)
			if !exists || !guardValue.(bool) {
				return false
			}
		}
	}

	// Check policy-based authorization
	for _, policy := range bfr.builder.policies {
		if !bfr.checkPolicy(ctx, policy) {
			return false
		}
	}

	// Run custom authorizers
	for _, authorizer := range bfr.builder.authorizers {
		if authorized, err := authorizer(ctx); err != nil || !authorized {
			return false
		}
	}

	return true
}

// checkPolicy checks a policy authorization
func (bfr *BuiltFormRequest) checkPolicy(ctx *gin.Context, policy PolicyCheck) bool {
	if policy.Policy == nil {
		return true
	}

	// Use reflection to call policy method
	policyValue := reflect.ValueOf(policy.Policy)
	methodValue := policyValue.MethodByName(policy.Method)

	if !methodValue.IsValid() {
		return false
	}

	// Prepare arguments for policy method
	args := []reflect.Value{
		reflect.ValueOf(ctx), // Context
	}

	// Add resource if provided
	if policy.Resource != nil {
		args = append(args, reflect.ValueOf(policy.Resource))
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

// Rules returns the validation rules that apply to the request
func (bfr *BuiltFormRequest) Rules() map[string][]string {
	return bfr.builder.rules
}

// Messages returns custom error messages for validation rules
func (bfr *BuiltFormRequest) Messages() map[string]string {
	return bfr.builder.messages
}

// Attributes returns custom attribute names for validation
func (bfr *BuiltFormRequest) Attributes() map[string]string {
	return bfr.builder.attributes
}

// PrepareForValidation allows modification of input before validation
func (bfr *BuiltFormRequest) PrepareForValidation(ctx *gin.Context) error {
	for _, preparer := range bfr.builder.preparers {
		if err := preparer(ctx); err != nil {
			return err
		}
	}
	return nil
}

// PassedValidation is called after validation passes
func (bfr *BuiltFormRequest) PassedValidation(ctx *gin.Context) error {
	for _, afterValidator := range bfr.builder.afterValidators {
		validator := bfr.getValidator(ctx)
		if err := afterValidator(ctx, validator); err != nil {
			return err
		}
	}
	return nil
}

// FailedValidation is called when validation fails
func (bfr *BuiltFormRequest) FailedValidation(ctx *gin.Context, errors map[string][]string) error {
	if handler, exists := bfr.builder.customErrors["validation"]; exists {
		return handler(ctx, fmt.Errorf("validation failed"))
	}

	// Check for redirect
	if redirect, exists := bfr.builder.redirects["validation"]; exists {
		if redirect == "back" {
			// Redirect back logic
			ctx.Redirect(302, ctx.GetHeader("Referer"))
		} else {
			ctx.Redirect(302, redirect)
		}
		return fmt.Errorf("validation failed")
	}

	// Default validation error response
	ctx.JSON(422, gin.H{
		"message": "The given data was invalid.",
		"errors":  errors,
	})
	return fmt.Errorf("validation failed")
}

// FailedAuthorization is called when authorization fails
func (bfr *BuiltFormRequest) FailedAuthorization(ctx *gin.Context) error {
	if handler, exists := bfr.builder.customErrors["authorization"]; exists {
		return handler(ctx, fmt.Errorf("authorization failed"))
	}

	ctx.JSON(403, gin.H{
		"message": "This action is unauthorized.",
	})
	return fmt.Errorf("authorization failed")
}

// GetValidated returns the validated data
func (bfr *BuiltFormRequest) GetValidated() map[string]interface{} {
	return bfr.validated
}

// GetErrors returns validation errors
func (bfr *BuiltFormRequest) GetErrors() map[string][]string {
	return bfr.errors
}

// getValidator creates a validator with conditional and sometimes rules
func (bfr *BuiltFormRequest) getValidator(ctx *gin.Context) *validation.Validator {
	data := getRequestData(ctx)
	rules := make(map[string][]string)

	// Add base rules
	for field, fieldRules := range bfr.builder.rules {
		rules[field] = fieldRules
	}

	// Add conditional rules
	for field, conditional := range bfr.builder.conditionals {
		if conditional.Condition(ctx) {
			rules[field] = append(rules[field], conditional.Rules...)
		}
	}

	// Add sometimes rules
	for field, sometimes := range bfr.builder.sometimes {
		if value, exists := data[field]; exists && sometimes.Condition(value) {
			rules[field] = append(rules[field], sometimes.Rules...)
		}
	}

	return validation.Make(data, rules, bfr.builder.messages)
}

// Helper functions for creating common form requests

// CreateFormRequest creates a basic form request
func CreateFormRequest() *FormRequestBuilder {
	return NewFormRequestBuilder()
}

// CreateAuthenticatedRequest creates a form request that requires authentication
func CreateAuthenticatedRequest() *FormRequestBuilder {
	return NewFormRequestBuilder().AuthorizeUser()
}

// CreateAdminRequest creates a form request that requires admin role
func CreateAdminRequest() *FormRequestBuilder {
	return NewFormRequestBuilder().AuthorizeRole("admin")
}

// CreateOwnerRequest creates a form request that requires resource ownership
func CreateOwnerRequest(resourceUserIDGetter func(*gin.Context) string) *FormRequestBuilder {
	return NewFormRequestBuilder().AuthorizeOwner(resourceUserIDGetter)
}

// CreateFileUploadRequest creates a form request for file uploads
func CreateFileUploadRequest(maxSize int64, allowedTypes []string) *FormRequestBuilder {
	return NewFormRequestBuilder().
		Rule("file", "required", "file").
		Prepare(func(ctx *gin.Context) error {
			// File validation logic would go here
			return nil
		})
}

// CreateAPIRequest creates a form request for API endpoints
func CreateAPIRequest() *FormRequestBuilder {
	return NewFormRequestBuilder().
		OnValidationError(func(ctx *gin.Context, errors map[string][]string) error {
			ctx.JSON(422, gin.H{
				"message": "Validation failed",
				"errors":  errors,
			})
			return fmt.Errorf("validation failed")
		}).
		OnAuthorizationError(func(ctx *gin.Context) error {
			ctx.JSON(401, gin.H{
				"message": "Unauthorized",
			})
			return fmt.Errorf("unauthorized")
		})
}

// Example usage:
//
// // Basic form request
// request := CreateFormRequest().
//     Rule("name", "required", "string", "min:2").
//     Rule("email", "required", "email", "unique:users").
//     Message("name.required", "Name is required").
//     Message("email.unique", "Email already exists").
//     Build()
//
// // Authenticated form request with conditional rules
// request := CreateAuthenticatedRequest().
//     Rule("title", "required", "string").
//     WhenFilled("content", "min:10").
//     When("is_published", func(ctx *gin.Context) bool {
//         return ctx.PostForm("is_published") == "true"
//     }, "required").
//     Build()
//
// // Admin form request with policy
// request := CreateAdminRequest().
//     Policy(&UserPolicy{}, "Update", user).
//     Rule("role", "required", "in:admin,user,moderator").
//     OnValidationError(func(ctx *gin.Context, errors map[string][]string) error {
//         return customValidationResponse(ctx, errors)
//     }).
//     Build()
