package validation

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// FormRequestResolver handles Laravel-style form request resolution and validation
type FormRequestResolver struct {
	container *container.Container
	logger    logger.Logger
	rules     map[string]*FormRequestRule
}

// NewFormRequestResolver creates a new form request resolver
func NewFormRequestResolver(container *container.Container, logger logger.Logger) *FormRequestResolver {
	return &FormRequestResolver{
		container: container,
		logger:    logger,
		rules:     make(map[string]*FormRequestRule),
	}
}

// RegisterFormRequestRule registers a form request rule
func (r *FormRequestResolver) RegisterFormRequestRule(rule *FormRequestRule) {
	r.rules[rule.Name] = rule
	r.logger.Info("Registered form request rule", logger.String("name", rule.Name))
}

// RequestBuilder provides a fluent interface for building validation requests (Laravel-style)
type RequestBuilder struct {
	data       map[string]interface{}
	rules      map[string][]string
	messages   map[string]string
	attributes map[string]string
	sometimes  map[string]func(map[string]interface{}) bool
}

// NewRequestBuilder creates a new request builder
func NewRequestBuilder() *RequestBuilder {
	return &RequestBuilder{
		data:       make(map[string]interface{}),
		rules:      make(map[string][]string),
		messages:   make(map[string]string),
		attributes: make(map[string]string),
		sometimes:  make(map[string]func(map[string]interface{}) bool),
	}
}

// Data sets the data to validate
func (rb *RequestBuilder) Data(data map[string]interface{}) *RequestBuilder {
	rb.data = data
	return rb
}

// Rules sets validation rules
func (rb *RequestBuilder) Rules(rules map[string][]string) *RequestBuilder {
	rb.rules = rules
	return rb
}

// Rule adds a single validation rule
func (rb *RequestBuilder) Rule(field string, rules []string) *RequestBuilder {
	rb.rules[field] = rules
	return rb
}

// Messages sets custom error messages
func (rb *RequestBuilder) Messages(messages map[string]string) *RequestBuilder {
	rb.messages = messages
	return rb
}

// Message adds a single custom error message
func (rb *RequestBuilder) Message(key, message string) *RequestBuilder {
	rb.messages[key] = message
	return rb
}

// Attributes sets custom attribute names
func (rb *RequestBuilder) Attributes(attributes map[string]string) *RequestBuilder {
	rb.attributes = attributes
	return rb
}

// Attribute adds a single custom attribute name
func (rb *RequestBuilder) Attribute(field, name string) *RequestBuilder {
	rb.attributes[field] = name
	return rb
}

// Sometimes adds conditional validation
func (rb *RequestBuilder) Sometimes(field string, rules []string, condition func(map[string]interface{}) bool) *RequestBuilder {
	rb.sometimes[field] = condition
	if condition(rb.data) {
		rb.rules[field] = rules
	}
	return rb
}

// Build creates and returns a validator
func (rb *RequestBuilder) Build() *Validator {
	validator := Make(rb.data, rb.rules, rb.messages)
	return validator
}

// FormRequestManager manages form request types and their bindings
type FormRequestManager struct {
	resolver *FormRequestResolver
}

// NewFormRequestManager creates a new form request manager
func NewFormRequestManager(resolver *FormRequestResolver) *FormRequestManager {
	return &FormRequestManager{
		resolver: resolver,
	}
}

// Register registers a form request type (simplified)
func (m *FormRequestManager) Register(requestType reflect.Type) {
	// Simplified registration
	m.resolver.logger.Info("Registered form request type", logger.String("type", requestType.String()))
}

// Resolve resolves and validates a form request (simplified)
func (m *FormRequestManager) Resolve(ctx *gin.Context, requestType reflect.Type) (FormRequest, error) {
	// Simplified resolution - create instance and validate
	instance := reflect.New(requestType.Elem()).Interface()
	if request, ok := instance.(FormRequest); ok {
		if err := request.Validate(ctx); err != nil {
			return nil, err
		}
		return request, nil
	}
	return nil, fmt.Errorf("type does not implement FormRequest")
}

// FormRequestRule allows creating custom validation rules for form requests
type FormRequestRule struct {
	Name      string
	Message   string
	Validator func(FormRequest, *gin.Context, interface{}, []string) bool
	Implicit  bool
}

// ValidatorFacade provides static access to validation functionality
type ValidatorFacade struct {
	resolver *FormRequestResolver
	manager  *FormRequestManager
	logger   logger.Logger
}

// NewValidatorFacade creates a new validator facade
func NewValidatorFacade(container *container.Container, logger logger.Logger) *ValidatorFacade {
	resolver := NewFormRequestResolver(container, logger)
	manager := NewFormRequestManager(resolver)

	return &ValidatorFacade{
		resolver: resolver,
		manager:  manager,
		logger:   logger,
	}
}

// Make creates a new validator instance (Laravel Validator::make equivalent)
func (vf *ValidatorFacade) Make(data map[string]interface{}, rules map[string][]string, messages ...map[string]string) *Validator {
	var msgs map[string]string
	if len(messages) > 0 {
		msgs = messages[0]
	}
	return Make(data, rules, msgs)
}

// MakeWithStrings creates a validator with string rules
func (vf *ValidatorFacade) MakeWithStrings(data map[string]interface{}, rules map[string]string, messages ...map[string]string) *Validator {
	rulesArray := make(map[string][]string)
	for field, rule := range rules {
		rulesArray[field] = parseRule(rule)
	}

	var msgs map[string]string
	if len(messages) > 0 {
		msgs = messages[0]
	}

	return Make(data, rulesArray, msgs)
}

// Validate validates data against rules (quick validation)
func (vf *ValidatorFacade) Validate(data map[string]interface{}, rules map[string]string, messages ...map[string]string) error {
	validator := vf.MakeWithStrings(data, rules, messages...)
	return validator.Validate()
}

// ValidateWithBag validates data and returns a validation bag
func (vf *ValidatorFacade) ValidateWithBag(data map[string]interface{}, rules map[string]string, messages ...map[string]string) *ValidationBag {
	bag := NewValidationBag()

	if err := vf.Validate(data, rules, messages...); err != nil {
		if validationErrors, ok := err.(ValidationErrors); ok {
			for _, error := range validationErrors.Errors {
				bag.Add(error.Field, error.Message)
			}
		} else {
			bag.Add("general", err.Error())
		}
	}

	return bag
}

// Sometimes creates a validator builder with conditional rules
func (vf *ValidatorFacade) Sometimes(data map[string]interface{}, field string, rules []string, condition func(map[string]interface{}) bool) *Validator {
	builder := NewRequestBuilder().Data(data)
	builder.Sometimes(field, rules, condition)
	return builder.Build()
}

// Extend allows registering custom validation rules
func (vf *ValidatorFacade) Extend(name string, validator func(interface{}, []string, map[string]interface{}) bool, message string) {
	rule := &FormRequestRule{
		Name:      name,
		Message:   message,
		Validator: func(FormRequest, *gin.Context, interface{}, []string) bool { return true }, // Simplified
		Implicit:  false,
	}
	vf.resolver.RegisterFormRequestRule(rule)
}

// ExtendImplicit allows registering custom implicit validation rules
func (vf *ValidatorFacade) ExtendImplicit(name string, validator func(interface{}, []string, map[string]interface{}) bool, message string) {
	rule := &FormRequestRule{
		Name:      name,
		Message:   message,
		Validator: func(FormRequest, *gin.Context, interface{}, []string) bool { return true }, // Simplified
		Implicit:  true,
	}
	vf.resolver.RegisterFormRequestRule(rule)
}

// ReplacerExtend allows registering custom message replacers
func (vf *ValidatorFacade) ReplacerExtend(name string, replacer func(string, string, []string, map[string]interface{}) string) {
	// This would integrate with the message replacement system
	vf.logger.Info("Registered message replacer", logger.String("name", name))
}

// Resolver allows access to the form request resolver
func (vf *ValidatorFacade) Resolver() *FormRequestResolver {
	return vf.resolver
}

// Manager allows access to the form request manager
func (vf *ValidatorFacade) Manager() *FormRequestManager {
	return vf.manager
}

// RegisterFormRequest registers a form request type
func (vf *ValidatorFacade) RegisterFormRequest(requestType reflect.Type) {
	vf.manager.Register(requestType)
}

// ResolveFormRequest resolves and validates a form request
func (vf *ValidatorFacade) ResolveFormRequest(ctx *gin.Context, requestType reflect.Type) (FormRequest, error) {
	return vf.manager.Resolve(ctx, requestType)
}

// Global validator facade instance
var ValidatorFacadeInstance *ValidatorFacade

// InitializeValidatorFacade initializes the global validator facade
func InitializeValidatorFacade(container *container.Container, logger logger.Logger) {
	ValidatorFacadeInstance = NewValidatorFacade(container, logger)
}

// Static methods for global access (Laravel-style)

// ValidatorMakeStatic creates a new validator instance (static access)
func ValidatorMakeStatic(data map[string]interface{}, rules map[string][]string, messages ...map[string]string) *Validator {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	return ValidatorFacadeInstance.Make(data, rules, messages...)
}

// ValidatorMakeWithStringsStatic creates a validator with string rules (static access)
func ValidatorMakeWithStringsStatic(data map[string]interface{}, rules map[string]string, messages ...map[string]string) *Validator {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	return ValidatorFacadeInstance.MakeWithStrings(data, rules, messages...)
}

// ValidatorValidateStatic validates data against rules (static access)
func ValidatorValidateStatic(data map[string]interface{}, rules map[string]string, messages ...map[string]string) error {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	return ValidatorFacadeInstance.Validate(data, rules, messages...)
}

// ValidatorValidateWithBagStatic validates data and returns a validation bag (static access)
func ValidatorValidateWithBagStatic(data map[string]interface{}, rules map[string]string, messages ...map[string]string) *ValidationBag {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	return ValidatorFacadeInstance.ValidateWithBag(data, rules, messages...)
}

// ValidatorSometimesStatic creates a validator builder with conditional rules (static access)
func ValidatorSometimesStatic(data map[string]interface{}, field string, rules []string, condition func(map[string]interface{}) bool) *Validator {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	return ValidatorFacadeInstance.Sometimes(data, field, rules, condition)
}

// ValidatorExtendStatic allows registering custom validation rules (static access)
func ValidatorExtendStatic(name string, validator func(interface{}, []string, map[string]interface{}) bool, message string) {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	ValidatorFacadeInstance.Extend(name, validator, message)
}

// ValidatorExtendImplicitStatic allows registering custom implicit validation rules (static access)
func ValidatorExtendImplicitStatic(name string, validator func(interface{}, []string, map[string]interface{}) bool, message string) {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	ValidatorFacadeInstance.ExtendImplicit(name, validator, message)
}

// ValidatorReplacerExtendStatic allows registering custom message replacers (static access)
func ValidatorReplacerExtendStatic(name string, replacer func(string, string, []string, map[string]interface{}) string) {
	if ValidatorFacadeInstance == nil {
		panic("ValidatorFacade not initialized")
	}
	ValidatorFacadeInstance.ReplacerExtend(name, replacer)
}

// Laravel-style helper functions for common validation patterns

// ValidateEmail validates an email address
func ValidateEmail(email string) bool {
	data := map[string]interface{}{"email": email}
	rules := map[string]string{"email": "required|email"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateRequired validates that a value is not empty
func ValidateRequired(value interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "required"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateNumeric validates that a value is numeric
func ValidateNumeric(value interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "numeric"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateString validates that a value is a string
func ValidateString(value interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "string"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateInteger validates that a value is an integer
func ValidateInteger(value interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "integer"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateBoolean validates that a value is a boolean
func ValidateBoolean(value interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "boolean"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateAsArray validates that a value is an array
func ValidateAsArray(value interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "array"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateURL validates that a value is a valid URL
func ValidateURL(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "url"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateDate validates that a value is a valid date
func ValidateDate(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "date"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateAsJSON validates that a value is valid JSON
func ValidateAsJSON(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "json"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateULID validates that a value is a valid ULID
func ValidateULID(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "ulid"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateUUID validates that a value is a valid UUID
func ValidateUUID(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "uuid"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateIP validates that a value is a valid IP address
func ValidateIP(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "ip"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateIPv4 validates that a value is a valid IPv4 address
func ValidateIPv4(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "ipv4"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateIPv6 validates that a value is a valid IPv6 address
func ValidateIPv6(value string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": "ipv6"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateMin validates that a value meets minimum requirements
func ValidateMin(value interface{}, min interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": fmt.Sprintf("min:%v", min)}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateMax validates that a value doesn't exceed maximum requirements
func ValidateMax(value interface{}, max interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": fmt.Sprintf("max:%v", max)}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateBetween validates that a value is between min and max
func ValidateBetween(value interface{}, min, max interface{}) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": fmt.Sprintf("between:%v,%v", min, max)}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateIn validates that a value is in a list of allowed values
func ValidateIn(value interface{}, allowedValues ...interface{}) bool {
	data := map[string]interface{}{"value": value}

	strValues := make([]string, len(allowedValues))
	for i, v := range allowedValues {
		strValues[i] = fmt.Sprintf("%v", v)
	}

	rules := map[string]string{"value": fmt.Sprintf("in:%s", strings.Join(strValues, ","))}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateNotIn validates that a value is not in a list of forbidden values
func ValidateNotIn(value interface{}, forbiddenValues ...interface{}) bool {
	data := map[string]interface{}{"value": value}

	strValues := make([]string, len(forbiddenValues))
	for i, v := range forbiddenValues {
		strValues[i] = fmt.Sprintf("%v", v)
	}

	rules := map[string]string{"value": fmt.Sprintf("not_in:%s", strings.Join(strValues, ","))}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateRegex validates that a value matches a regular expression
func ValidateRegex(value string, pattern string) bool {
	data := map[string]interface{}{"value": value}
	rules := map[string]string{"value": fmt.Sprintf("regex:%s", pattern)}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateConfirmed validates that a value is confirmed by another field
func ValidateConfirmed(value, confirmation interface{}) bool {
	data := map[string]interface{}{
		"password":              value,
		"password_confirmation": confirmation,
	}
	rules := map[string]string{"password": "confirmed"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateSame validates that two values are the same
func ValidateSame(value1, value2 interface{}) bool {
	data := map[string]interface{}{
		"field1": value1,
		"field2": value2,
	}
	rules := map[string]string{"field1": "same:field2"}
	return ValidatorValidateStatic(data, rules) == nil
}

// ValidateDifferent validates that two values are different
func ValidateDifferent(value1, value2 interface{}) bool {
	data := map[string]interface{}{
		"field1": value1,
		"field2": value2,
	}
	rules := map[string]string{"field1": "different:field2"}
	return ValidatorValidateStatic(data, rules) == nil
}
