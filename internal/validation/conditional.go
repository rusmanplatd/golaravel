package validation

import (
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

// ConditionalValidator provides Laravel-like conditional validation
type ConditionalValidator struct {
	validator *Validator
	rules     map[string]interface{}
	data      map[string]interface{}
}

// NewConditionalValidator creates a new conditional validator
func NewConditionalValidator(validator *Validator) *ConditionalValidator {
	return &ConditionalValidator{
		validator: validator,
		rules:     make(map[string]interface{}),
		data:      make(map[string]interface{}),
	}
}

// Sometimes applies validation rules only when the field is present
func (cv *ConditionalValidator) Sometimes(field string, rules interface{}) *ConditionalValidator {
	cv.rules[field] = rules
	return cv
}

// When applies validation rules when a condition is met
func (cv *ConditionalValidator) When(condition func(map[string]interface{}) bool, callback func(*ConditionalValidator)) *ConditionalValidator {
	if condition(cv.data) {
		callback(cv)
	}
	return cv
}

// WhenNot applies validation rules when a condition is not met
func (cv *ConditionalValidator) WhenNot(condition func(map[string]interface{}) bool, callback func(*ConditionalValidator)) *ConditionalValidator {
	if !condition(cv.data) {
		callback(cv)
	}
	return cv
}

// WhenIn applies validation rules when a field value is in the given list
func (cv *ConditionalValidator) WhenIn(field string, values []interface{}, callback func(*ConditionalValidator)) *ConditionalValidator {
	fieldValue, exists := cv.data[field]
	if exists {
		for _, value := range values {
			if fieldValue == value {
				callback(cv)
				break
			}
		}
	}
	return cv
}

// Unless applies validation rules unless a condition is met
func (cv *ConditionalValidator) Unless(condition func(map[string]interface{}) bool, callback func(*ConditionalValidator)) *ConditionalValidator {
	if !condition(cv.data) {
		callback(cv)
	}
	return cv
}

// Custom applies custom conditional logic
func (cv *ConditionalValidator) Custom(condition func(map[string]interface{}) bool, rules map[string]interface{}) *ConditionalValidator {
	if condition(cv.data) {
		for field, rule := range rules {
			cv.rules[field] = rule
		}
	}
	return cv
}

// SetData sets the data for conditional validation
func (cv *ConditionalValidator) SetData(data map[string]interface{}) *ConditionalValidator {
	cv.data = data
	return cv
}

// Validate performs the conditional validation
func (cv *ConditionalValidator) Validate() map[string][]string {
	if cv.validator == nil {
		return map[string][]string{}
	}

	return cv.validator.ValidateMap(cv.data, cv.rules)
}

// WhenRule represents a conditional validation rule
type WhenRule struct {
	field     string
	condition func(interface{}) bool
	rules     []string
}

// NewWhenRule creates a new when rule
func NewWhenRule(field string, condition func(interface{}) bool, rules []string) *WhenRule {
	return &WhenRule{
		field:     field,
		condition: condition,
		rules:     rules,
	}
}

// Apply applies the when rule
func (wr *WhenRule) Apply(data map[string]interface{}) map[string][]string {
	fieldValue, exists := data[wr.field]
	if !exists || !wr.condition(fieldValue) {
		return map[string][]string{}
	}

	// Apply rules to the field
	validator := NewValidator()
	rules := map[string]interface{}{
		wr.field: strings.Join(wr.rules, "|"),
	}

	return validator.ValidateMap(data, rules)
}

// UnlessRule represents a conditional validation rule that applies unless a condition is met
type UnlessRule struct {
	field     string
	condition func(interface{}) bool
	rules     []string
}

// NewUnlessRule creates a new unless rule
func NewUnlessRule(field string, condition func(interface{}) bool, rules []string) *UnlessRule {
	return &UnlessRule{
		field:     field,
		condition: condition,
		rules:     rules,
	}
}

// Apply applies the unless rule
func (ur *UnlessRule) Apply(data map[string]interface{}) map[string][]string {
	fieldValue, exists := data[ur.field]
	if exists && ur.condition(fieldValue) {
		return map[string][]string{}
	}

	// Apply rules to the field
	validator := NewValidator()
	rules := map[string]interface{}{
		ur.field: strings.Join(ur.rules, "|"),
	}

	return validator.ValidateMap(data, rules)
}

// ValidatorBuilder provides a fluent interface for building validators
type ValidatorBuilder struct {
	rules      map[string]interface{}
	messages   map[string]string
	attributes map[string]string
	data       map[string]interface{}
}

// NewValidatorBuilder creates a new validator builder
func NewValidatorBuilder() *ValidatorBuilder {
	return &ValidatorBuilder{
		rules:      make(map[string]interface{}),
		messages:   make(map[string]string),
		attributes: make(map[string]string),
		data:       make(map[string]interface{}),
	}
}

// Field adds validation rules for a field
func (vb *ValidatorBuilder) Field(field string, rules interface{}) *ValidatorBuilder {
	vb.rules[field] = rules
	return vb
}

// Message adds a custom error message for a field
func (vb *ValidatorBuilder) Message(field, message string) *ValidatorBuilder {
	vb.messages[field] = message
	return vb
}

// Attribute adds a custom attribute name for a field
func (vb *ValidatorBuilder) Attribute(field, attribute string) *ValidatorBuilder {
	vb.attributes[field] = attribute
	return vb
}

// Data sets the data to validate
func (vb *ValidatorBuilder) Data(data map[string]interface{}) *ValidatorBuilder {
	vb.data = data
	return vb
}

// Sometimes adds conditional validation rules
func (vb *ValidatorBuilder) Sometimes(field string, rules interface{}, condition func(map[string]interface{}) bool) *ValidatorBuilder {
	if condition(vb.data) {
		vb.rules[field] = rules
	}
	return vb
}

// When adds conditional validation rules when a condition is met
func (vb *ValidatorBuilder) When(condition func(map[string]interface{}) bool, callback func(*ValidatorBuilder)) *ValidatorBuilder {
	if condition(vb.data) {
		callback(vb)
	}
	return vb
}

// Unless adds conditional validation rules unless a condition is met
func (vb *ValidatorBuilder) Unless(condition func(map[string]interface{}) bool, callback func(*ValidatorBuilder)) *ValidatorBuilder {
	if !condition(vb.data) {
		callback(vb)
	}
	return vb
}

// Build builds and returns the validator
func (vb *ValidatorBuilder) Build() *Validator {
	validator := NewValidator()
	validator.SetCustomMessages(vb.messages)
	validator.SetCustomAttributes(vb.attributes)
	return validator
}

// Validate builds the validator and validates the data
func (vb *ValidatorBuilder) Validate() map[string][]string {
	validator := vb.Build()
	return validator.ValidateMap(vb.data, vb.rules)
}

// ArrayValidator provides validation for arrays and nested structures
type ArrayValidator struct {
	rules map[string]interface{}
}

// NewArrayValidator creates a new array validator
func NewArrayValidator() *ArrayValidator {
	return &ArrayValidator{
		rules: make(map[string]interface{}),
	}
}

// Array adds array validation rules
func (av *ArrayValidator) Array(field string, rules interface{}) *ArrayValidator {
	av.rules[field] = rules
	return av
}

// Each adds validation rules for each array element
func (av *ArrayValidator) Each(field string, rules interface{}) *ArrayValidator {
	av.rules[field+".*"] = rules
	return av
}

// Nested adds nested validation rules
func (av *ArrayValidator) Nested(field string, rules map[string]interface{}) *ArrayValidator {
	for key, rule := range rules {
		av.rules[field+"."+key] = rule
	}
	return av
}

// Build builds the validation rules
func (av *ArrayValidator) Build() map[string]interface{} {
	return av.rules
}

// NestedValidator provides validation for nested structures
type NestedValidator struct {
	rules map[string]interface{}
}

// NewNestedValidator creates a new nested validator
func NewNestedValidator() *NestedValidator {
	return &NestedValidator{
		rules: make(map[string]interface{}),
	}
}

// Field adds a field validation rule
func (nv *NestedValidator) Field(field string, rules interface{}) *NestedValidator {
	nv.rules[field] = rules
	return nv
}

// Object adds object validation rules
func (nv *NestedValidator) Object(field string, rules map[string]interface{}) *NestedValidator {
	for key, rule := range rules {
		nv.rules[field+"."+key] = rule
	}
	return nv
}

// Build builds the validation rules
func (nv *NestedValidator) Build() map[string]interface{} {
	return nv.rules
}

// ConditionalValidationExample demonstrates advanced conditional validation
type ConditionalValidationExample struct {
	validator *Validator
}

// NewConditionalValidationExample creates a new conditional validation example
func NewConditionalValidationExample() *ConditionalValidationExample {
	return &ConditionalValidationExample{
		validator: NewValidator(),
	}
}

// ValidateUserRegistration validates user registration with conditional rules
func (cve *ConditionalValidationExample) ValidateUserRegistration(data map[string]interface{}) map[string][]string {
	builder := NewValidatorBuilder().Data(data)

	// Basic required fields
	builder.Field("name", "required|string|min:2|max:50")
	builder.Field("email", "required|email|unique:users,email")
	builder.Field("password", "required|strong_password|min:8")
	builder.Field("password_confirmation", "required|same:password")

	// Conditional validation based on user type
	builder.When(func(data map[string]interface{}) bool {
		userType, exists := data["user_type"]
		return exists && userType == "business"
	}, func(vb *ValidatorBuilder) {
		vb.Field("company_name", "required|string|min:2|max:100")
		vb.Field("tax_id", "required|string|min:8|max:20")
		vb.Field("business_address", "required|string|min:10")
	})

	// Individual user validation
	builder.Unless(func(data map[string]interface{}) bool {
		userType, exists := data["user_type"]
		return exists && userType == "business"
	}, func(vb *ValidatorBuilder) {
		vb.Field("date_of_birth", "required|date|before:18 years ago")
		vb.Field("phone", "required|phone")
	})

	// Age verification for certain services
	builder.Sometimes("age_verification", "required|accepted", func(data map[string]interface{}) bool {
		serviceType, exists := data["service_type"]
		return exists && (serviceType == "gambling" || serviceType == "alcohol")
	})

	return builder.Validate()
}

// ValidateProductCreate validates product creation with complex conditional rules
func (cve *ConditionalValidationExample) ValidateProductCreate(data map[string]interface{}) map[string][]string {
	builder := NewValidatorBuilder().Data(data)

	// Basic product fields
	builder.Field("name", "required|string|min:2|max:100")
	builder.Field("description", "required|string|min:10")
	builder.Field("price", "required|numeric|min:0")
	builder.Field("category_id", "required|exists:categories,id")

	// Digital product validation
	builder.When(func(data map[string]interface{}) bool {
		productType, exists := data["product_type"]
		return exists && productType == "digital"
	}, func(vb *ValidatorBuilder) {
		vb.Field("download_url", "required|url")
		vb.Field("file_size", "required|integer|min:1")
		vb.Field("license_type", "required|in:single,multiple,unlimited")
	})

	// Physical product validation
	builder.When(func(data map[string]interface{}) bool {
		productType, exists := data["product_type"]
		return exists && productType == "physical"
	}, func(vb *ValidatorBuilder) {
		vb.Field("weight", "required|numeric|min:0.1")
		vb.Field("dimensions", "required|string")
		vb.Field("shipping_class", "required|in:standard,express,overnight")
		vb.Field("inventory_count", "required|integer|min:0")
	})

	// Subscription product validation
	builder.When(func(data map[string]interface{}) bool {
		productType, exists := data["product_type"]
		return exists && productType == "subscription"
	}, func(vb *ValidatorBuilder) {
		vb.Field("billing_cycle", "required|in:monthly,quarterly,yearly")
		vb.Field("trial_period_days", "integer|min:0|max:365")
		vb.Field("setup_fee", "numeric|min:0")
	})

	// Conditional validation for age-restricted products
	builder.Sometimes("age_restriction", "required|boolean", func(data map[string]interface{}) bool {
		category, exists := data["category_name"]
		restrictedCategories := []string{"alcohol", "tobacco", "adult", "gambling"}
		if !exists {
			return false
		}
		categoryStr, ok := category.(string)
		if !ok {
			return false
		}
		for _, restricted := range restrictedCategories {
			if strings.Contains(strings.ToLower(categoryStr), restricted) {
				return true
			}
		}
		return false
	})

	return builder.Validate()
}

// Helper functions for common conditional validations

// RequiredIf validates that a field is required if another field has a specific value
func RequiredIf(field, otherField string, value interface{}) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		otherValue, exists := data[otherField]
		return exists && otherValue == value
	}
}

// RequiredUnless validates that a field is required unless another field has a specific value
func RequiredUnless(field, otherField string, value interface{}) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		otherValue, exists := data[otherField]
		return !exists || otherValue != value
	}
}

// RequiredWith validates that a field is required if any of the other fields are present
func RequiredWith(field string, otherFields ...string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		for _, otherField := range otherFields {
			if _, exists := data[otherField]; exists {
				return true
			}
		}
		return false
	}
}

// RequiredWithAll validates that a field is required if all of the other fields are present
func RequiredWithAll(field string, otherFields ...string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		for _, otherField := range otherFields {
			if _, exists := data[otherField]; !exists {
				return false
			}
		}
		return len(otherFields) > 0
	}
}

// RequiredWithout validates that a field is required if any of the other fields are not present
func RequiredWithout(field string, otherFields ...string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		for _, otherField := range otherFields {
			if _, exists := data[otherField]; !exists {
				return true
			}
		}
		return false
	}
}

// RequiredWithoutAll validates that a field is required if all of the other fields are not present
func RequiredWithoutAll(field string, otherFields ...string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		for _, otherField := range otherFields {
			if _, exists := data[otherField]; exists {
				return false
			}
		}
		return len(otherFields) > 0
	}
}

// FieldEquals checks if a field equals a specific value
func FieldEquals(field string, value interface{}) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		fieldValue, exists := data[field]
		return exists && fieldValue == value
	}
}

// FieldIn checks if a field value is in a list of values
func FieldIn(field string, values ...interface{}) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		fieldValue, exists := data[field]
		if !exists {
			return false
		}
		for _, value := range values {
			if fieldValue == value {
				return true
			}
		}
		return false
	}
}

// FieldNotIn checks if a field value is not in a list of values
func FieldNotIn(field string, values ...interface{}) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		fieldValue, exists := data[field]
		if !exists {
			return true
		}
		for _, value := range values {
			if fieldValue == value {
				return false
			}
		}
		return true
	}
}

// FieldExists checks if a field exists in the data
func FieldExists(field string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		_, exists := data[field]
		return exists
	}
}

// FieldNotExists checks if a field does not exist in the data
func FieldNotExists(field string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		_, exists := data[field]
		return !exists
	}
}

// FieldEmpty checks if a field is empty (nil, empty string, empty slice, etc.)
func FieldEmpty(field string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		fieldValue, exists := data[field]
		if !exists {
			return true
		}

		if fieldValue == nil {
			return true
		}

		v := reflect.ValueOf(fieldValue)
		switch v.Kind() {
		case reflect.String:
			return v.String() == ""
		case reflect.Slice, reflect.Array, reflect.Map:
			return v.Len() == 0
		case reflect.Ptr:
			return v.IsNil()
		default:
			return false
		}
	}
}

// FieldNotEmpty checks if a field is not empty
func FieldNotEmpty(field string) func(map[string]interface{}) bool {
	return func(data map[string]interface{}) bool {
		return !FieldEmpty(field)(data)
	}
}

// Custom validation scenarios

// ValidateConditionalFormRequest validates a form request with conditional rules
func ValidateConditionalFormRequest(ctx *gin.Context, rules map[string]interface{}, conditionalRules map[string]func(map[string]interface{}) bool) map[string][]string {
	// Extract data from request
	data := make(map[string]interface{})

	// Get JSON data
	if ctx.ContentType() == "application/json" {
		ctx.ShouldBindJSON(&data)
	} else {
		// Get form data
		ctx.Request.ParseForm()
		for key, values := range ctx.Request.Form {
			if len(values) > 0 {
				data[key] = values[0]
			}
		}
	}

	// Apply conditional rules
	finalRules := make(map[string]interface{})
	for field, rule := range rules {
		finalRules[field] = rule
	}

	for field, condition := range conditionalRules {
		if condition(data) {
			if rule, exists := rules[field]; exists {
				finalRules[field] = rule
			}
		} else {
			delete(finalRules, field)
		}
	}

	// Validate
	validator := NewValidator()
	return validator.ValidateMap(data, finalRules)
}

// ValidateNestedConditional validates nested data with conditional rules
func ValidateNestedConditional(data map[string]interface{}, rules map[string]interface{}, conditions map[string]func(map[string]interface{}) bool) map[string][]string {
	validator := NewValidator()

	// Apply conditions
	finalRules := make(map[string]interface{})
	for field, rule := range rules {
		if condition, hasCondition := conditions[field]; hasCondition {
			if condition(data) {
				finalRules[field] = rule
			}
		} else {
			finalRules[field] = rule
		}
	}

	return validator.ValidateMap(data, finalRules)
}
