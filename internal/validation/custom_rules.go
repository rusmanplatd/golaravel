package validation

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// ValidationRule represents a validation rule interface for the engine
type ValidationRule interface {
	Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult
	GetName() string
	GetMessage() string
}

// ValidationResult represents the result of a validation
type ValidationResult struct {
	Valid   bool
	Message string
	Code    string
}

// RuleRegistry manages validation rules for the engine
type RuleRegistry struct {
	rules   map[string]ValidationRule
	aliases map[string]string
	logger  logger.Logger
}

// NewRuleRegistry creates a new rule registry
func NewRuleRegistry(logger logger.Logger) *RuleRegistry {
	registry := &RuleRegistry{
		rules:   make(map[string]ValidationRule),
		aliases: make(map[string]string),
		logger:  logger,
	}

	// Register built-in rules
	registry.registerBuiltInRules()

	return registry
}

// Register registers a validation rule
func (rr *RuleRegistry) Register(rule ValidationRule) {
	rr.rules[rule.GetName()] = rule
	rr.logger.Info(fmt.Sprintf("Registered validation rule: %s", rule.GetName()))
}

// RegisterCustom registers a custom validation rule
func (rr *RuleRegistry) RegisterCustom(name, message string, validator func(interface{}, []string, map[string]interface{}) bool) {
	customRule := &CustomRule{
		Name:      name,
		Message:   message,
		Validator: validator,
	}
	rr.Register(customRule)
}

// Get gets a validation rule by name
func (rr *RuleRegistry) Get(name string) (ValidationRule, bool) {
	// Check aliases first
	if alias, exists := rr.aliases[name]; exists {
		name = alias
	}

	rule, exists := rr.rules[name]
	return rule, exists
}

// GetAll returns all validation rules
func (rr *RuleRegistry) GetAll() map[string]ValidationRule {
	return rr.rules
}

// registerBuiltInRules registers basic validation rules
func (rr *RuleRegistry) registerBuiltInRules() {
	rules := []ValidationRule{
		&RequiredRule{},
		&EmailRule{},
		&MinRule{},
		&MaxRule{},
		&InRule{},
		&RegexRule{},
		&DateRule{},
		&NumericRule{},
		&StringRule{},
		&BooleanRule{},
		&ArrayRule{},
	}

	for _, rule := range rules {
		rr.Register(rule)
	}

	// Register aliases
	rr.aliases["email"] = "email"
	rr.aliases["required"] = "required"
	rr.aliases["min"] = "min"
	rr.aliases["max"] = "max"
	rr.aliases["in"] = "in"
	rr.aliases["regex"] = "regex"
	rr.aliases["date"] = "date"
	rr.aliases["numeric"] = "numeric"
	rr.aliases["string"] = "string"
	rr.aliases["boolean"] = "boolean"
	rr.aliases["array"] = "array"
}

// Basic validation rule implementations

// RequiredRule validates that a field is present and not empty
type RequiredRule struct{}

func (r *RequiredRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil || value == "" {
		return ValidationResult{Valid: false, Message: "The field is required."}
	}
	return ValidationResult{Valid: true}
}

func (r *RequiredRule) GetName() string    { return "required" }
func (r *RequiredRule) GetMessage() string { return "The field is required." }

// EmailRule validates email format
type EmailRule struct{}

func (r *EmailRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil {
		return ValidationResult{Valid: true}
	}

	str, ok := value.(string)
	if !ok {
		return ValidationResult{Valid: false, Message: "The field must be a valid email address."}
	}

	// Basic email validation
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(str) {
		return ValidationResult{Valid: false, Message: "The field must be a valid email address."}
	}

	return ValidationResult{Valid: true}
}

func (r *EmailRule) GetName() string    { return "email" }
func (r *EmailRule) GetMessage() string { return "The field must be a valid email address." }

// MinRule validates minimum value/length
type MinRule struct{}

func (r *MinRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil || len(parameters) == 0 {
		return ValidationResult{Valid: true}
	}

	// Implementation would depend on value type
	return ValidationResult{Valid: true}
}

func (r *MinRule) GetName() string    { return "min" }
func (r *MinRule) GetMessage() string { return "The field must be at least the specified minimum." }

// MaxRule validates maximum value/length
type MaxRule struct{}

func (r *MaxRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil || len(parameters) == 0 {
		return ValidationResult{Valid: true}
	}

	// Implementation would depend on value type
	return ValidationResult{Valid: true}
}

func (r *MaxRule) GetName() string    { return "max" }
func (r *MaxRule) GetMessage() string { return "The field must not exceed the specified maximum." }

// InRule validates value is in a list
type InRule struct{}

func (r *InRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil {
		return ValidationResult{Valid: true}
	}

	str := fmt.Sprintf("%v", value)
	for _, param := range parameters {
		if str == param {
			return ValidationResult{Valid: true}
		}
	}

	return ValidationResult{Valid: false, Message: "The selected field is invalid."}
}

func (r *InRule) GetName() string    { return "in" }
func (r *InRule) GetMessage() string { return "The selected field is invalid." }

// RegexRule validates against a regular expression
type RegexRule struct{}

func (r *RegexRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil || len(parameters) == 0 {
		return ValidationResult{Valid: true}
	}

	str, ok := value.(string)
	if !ok {
		return ValidationResult{Valid: false, Message: "The field format is invalid."}
	}

	pattern := parameters[0]
	matched, err := regexp.MatchString(pattern, str)
	if err != nil || !matched {
		return ValidationResult{Valid: false, Message: "The field format is invalid."}
	}

	return ValidationResult{Valid: true}
}

func (r *RegexRule) GetName() string    { return "regex" }
func (r *RegexRule) GetMessage() string { return "The field format is invalid." }

// DateRule validates date format
type DateRule struct{}

func (r *DateRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil {
		return ValidationResult{Valid: true}
	}

	// Basic date validation - can be enhanced
	return ValidationResult{Valid: true}
}

func (r *DateRule) GetName() string    { return "date" }
func (r *DateRule) GetMessage() string { return "The field is not a valid date." }

// NumericRule validates numeric values
type NumericRule struct{}

func (r *NumericRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil {
		return ValidationResult{Valid: true}
	}

	str := fmt.Sprintf("%v", value)
	matched, _ := regexp.MatchString(`^-?\d*\.?\d+$`, str)
	if !matched {
		return ValidationResult{Valid: false, Message: "The field must be a number."}
	}

	return ValidationResult{Valid: true}
}

func (r *NumericRule) GetName() string    { return "numeric" }
func (r *NumericRule) GetMessage() string { return "The field must be a number." }

// StringRule validates string values
type StringRule struct{}

func (r *StringRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil {
		return ValidationResult{Valid: true}
	}

	_, ok := value.(string)
	if !ok {
		return ValidationResult{Valid: false, Message: "The field must be a string."}
	}

	return ValidationResult{Valid: true}
}

func (r *StringRule) GetName() string    { return "string" }
func (r *StringRule) GetMessage() string { return "The field must be a string." }

// BooleanRule validates boolean values
type BooleanRule struct{}

func (r *BooleanRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil {
		return ValidationResult{Valid: true}
	}

	switch v := value.(type) {
	case bool:
		return ValidationResult{Valid: true}
	case string:
		if v == "true" || v == "false" || v == "1" || v == "0" {
			return ValidationResult{Valid: true}
		}
	}

	return ValidationResult{Valid: false, Message: "The field must be true or false."}
}

func (r *BooleanRule) GetName() string    { return "boolean" }
func (r *BooleanRule) GetMessage() string { return "The field must be true or false." }

// ArrayRule validates array values
type ArrayRule struct{}

func (r *ArrayRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if value == nil {
		return ValidationResult{Valid: true}
	}

	switch value.(type) {
	case []interface{}, []string, []int, []float64:
		return ValidationResult{Valid: true}
	}

	return ValidationResult{Valid: false, Message: "The field must be an array."}
}

func (r *ArrayRule) GetName() string    { return "array" }
func (r *ArrayRule) GetMessage() string { return "The field must be an array." }

// CustomRule allows defining custom validation logic
type CustomRule struct {
	Name      string
	Message   string
	Validator func(value interface{}, parameters []string, data map[string]interface{}) bool
}

func (r *CustomRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if r.Validator(value, parameters, data) {
		return ValidationResult{Valid: true}
	}
	return ValidationResult{Valid: false, Message: r.Message}
}

func (r *CustomRule) GetName() string    { return r.Name }
func (r *CustomRule) GetMessage() string { return r.Message }

// CustomRuleRegistry manages custom validation rules
type CustomRuleRegistry struct {
	rules  map[string]CustomValidationRule
	mu     sync.RWMutex
	logger logger.Logger
}

// CustomValidationRule defines a custom validation rule
type CustomValidationRule interface {
	// Name returns the rule name
	Name() string

	// Validate performs the validation
	Validate(ctx context.Context, value interface{}, parameters []string, data map[string]interface{}) error

	// Message returns the default error message
	Message() string

	// Implicit returns true if the rule should run even when the field is missing
	Implicit() bool
}

// FunctionRule allows creating rules from functions
type FunctionRule struct {
	name     string
	message  string
	implicit bool
	fn       func(context.Context, interface{}, []string, map[string]interface{}) error
}

// ConditionalRule allows conditional validation
type ConditionalRule struct {
	name      string
	message   string
	implicit  bool
	condition func(map[string]interface{}) bool
	rule      CustomValidationRule
}

// ClosureRule allows creating rules from closures
type ClosureRule struct {
	name     string
	message  string
	implicit bool
	closure  func(interface{}, func(string)) bool
}

// DatabaseRule provides database-based validation
type DatabaseRule struct {
	name     string
	message  string
	implicit bool
	table    string
	column   string
	where    map[string]interface{}
	ignore   interface{}
}

// FileRule provides file validation
type FileRule struct {
	name       string
	message    string
	implicit   bool
	maxSize    int64
	mimeTypes  []string
	extensions []string
	dimensions map[string]int
}

// NewCustomRuleRegistry creates a new custom rule registry
func NewCustomRuleRegistry(logger logger.Logger) *CustomRuleRegistry {
	registry := &CustomRuleRegistry{
		rules:  make(map[string]CustomValidationRule),
		logger: logger,
	}

	// Register built-in custom rules
	registry.registerBuiltinRules()

	return registry
}

// Register registers a custom rule
func (r *CustomRuleRegistry) Register(rule CustomValidationRule) {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.rules[rule.Name()] = rule
	r.logger.Info(fmt.Sprintf("Registered custom validation rule: %s", rule.Name()))
}

// Get gets a custom rule by name
func (r *CustomRuleRegistry) Get(name string) (CustomValidationRule, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	rule, exists := r.rules[name]
	return rule, exists
}

// Has checks if a rule exists
func (r *CustomRuleRegistry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.rules[name]
	return exists
}

// List returns all registered rule names
func (r *CustomRuleRegistry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.rules))
	for name := range r.rules {
		names = append(names, name)
	}
	return names
}

// registerBuiltinRules registers built-in custom rules
func (r *CustomRuleRegistry) registerBuiltinRules() {
	// Phone number validation
	r.Register(&FunctionRule{
		name:     "phone",
		message:  "The :attribute must be a valid phone number.",
		implicit: false,
		fn: func(ctx context.Context, value interface{}, params []string, data map[string]interface{}) error {
			if value == nil {
				return nil
			}

			str, ok := value.(string)
			if !ok {
				return fmt.Errorf("phone validation requires a string value")
			}

			// Remove common phone number separators
			phone := strings.ReplaceAll(str, " ", "")
			phone = strings.ReplaceAll(phone, "-", "")
			phone = strings.ReplaceAll(phone, "(", "")
			phone = strings.ReplaceAll(phone, ")", "")
			phone = strings.ReplaceAll(phone, ".", "")

			// Check if it starts with + (international format)
			if strings.HasPrefix(phone, "+") {
				phone = phone[1:]
			}

			// Check if all remaining characters are digits
			if len(phone) < 7 || len(phone) > 15 {
				return fmt.Errorf("phone number must be between 7 and 15 digits")
			}

			for _, char := range phone {
				if char < '0' || char > '9' {
					return fmt.Errorf("phone number contains invalid characters")
				}
			}

			return nil
		},
	})

	// Credit card validation
	r.Register(&FunctionRule{
		name:     "credit_card",
		message:  "The :attribute must be a valid credit card number.",
		implicit: false,
		fn: func(ctx context.Context, value interface{}, params []string, data map[string]interface{}) error {
			if value == nil {
				return nil
			}

			str, ok := value.(string)
			if !ok {
				return fmt.Errorf("credit card validation requires a string value")
			}

			// Luhn algorithm
			return validateLuhn(str)
		},
	})

	// Password strength validation
	r.Register(&FunctionRule{
		name:     "strong_password",
		message:  "The :attribute must contain at least one uppercase letter, one lowercase letter, one number, and one special character.",
		implicit: false,
		fn: func(ctx context.Context, value interface{}, params []string, data map[string]interface{}) error {
			if value == nil {
				return nil
			}

			str, ok := value.(string)
			if !ok {
				return fmt.Errorf("strong password validation requires a string value")
			}

			// Check for uppercase, lowercase, number, and special character
			hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(str)
			hasLower := regexp.MustCompile(`[a-z]`).MatchString(str)
			hasNumber := regexp.MustCompile(`\d`).MatchString(str)
			hasSpecial := regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(str)

			if !hasUpper {
				return fmt.Errorf("password must contain at least one uppercase letter")
			}
			if !hasLower {
				return fmt.Errorf("password must contain at least one lowercase letter")
			}
			if !hasNumber {
				return fmt.Errorf("password must contain at least one digit")
			}
			if !hasSpecial {
				return fmt.Errorf("password must contain at least one special character")
			}

			return nil
		},
	})

	// ULID validation
	r.Register(&FunctionRule{
		name:     "ulid",
		message:  "The :attribute must be a valid ULID.",
		implicit: false,
		fn: func(ctx context.Context, value interface{}, params []string, data map[string]interface{}) error {
			if value == nil {
				return nil
			}

			str, ok := value.(string)
			if !ok {
				return fmt.Errorf("ULID validation requires a string value")
			}

			// ULID format: 26 characters, Crockford's Base32
			if len(str) != 26 {
				return fmt.Errorf("ULID must be exactly 26 characters long")
			}

			ulidRegex := regexp.MustCompile(`^[0-9A-HJKMNP-TV-Z]{26}$`)
			if !ulidRegex.MatchString(str) {
				return fmt.Errorf("invalid ULID format")
			}

			return nil
		},
	})

	// JSON schema validation
	r.Register(&FunctionRule{
		name:     "json_schema",
		message:  "The :attribute does not match the required JSON schema.",
		implicit: false,
		fn: func(ctx context.Context, value interface{}, params []string, data map[string]interface{}) error {
			if value == nil {
				return nil
			}

			// This would integrate with a JSON schema validator
			// For now, just validate it's valid JSON
			str, ok := value.(string)
			if !ok {
				return fmt.Errorf("JSON validation requires a string value")
			}

			return validateJSON(str)
		},
	})
}

// FunctionRule implementation
func (r *FunctionRule) Name() string {
	return r.name
}

func (r *FunctionRule) Validate(ctx context.Context, value interface{}, parameters []string, data map[string]interface{}) error {
	return r.fn(ctx, value, parameters, data)
}

func (r *FunctionRule) Message() string {
	return r.message
}

func (r *FunctionRule) Implicit() bool {
	return r.implicit
}

// ConditionalRule implementation
func (r *ConditionalRule) Name() string {
	return r.name
}

func (r *ConditionalRule) Validate(ctx context.Context, value interface{}, parameters []string, data map[string]interface{}) error {
	if !r.condition(data) {
		return nil // Skip validation if condition is not met
	}

	return r.rule.Validate(ctx, value, parameters, data)
}

func (r *ConditionalRule) Message() string {
	return r.message
}

func (r *ConditionalRule) Implicit() bool {
	return r.implicit
}

// ClosureRule implementation
func (r *ClosureRule) Name() string {
	return r.name
}

func (r *ClosureRule) Validate(ctx context.Context, value interface{}, parameters []string, data map[string]interface{}) error {
	var errorMsg string

	passed := r.closure(value, func(msg string) {
		errorMsg = msg
	})

	if !passed {
		if errorMsg != "" {
			return fmt.Errorf("%s", errorMsg)
		}
		return fmt.Errorf("%s", r.message)
	}

	return nil
}

func (r *ClosureRule) Message() string {
	return r.message
}

func (r *ClosureRule) Implicit() bool {
	return r.implicit
}

// DatabaseRule implementation
func (r *DatabaseRule) Name() string {
	return r.name
}

func (r *DatabaseRule) Validate(ctx context.Context, value interface{}, parameters []string, data map[string]interface{}) error {
	if value == nil {
		return nil
	}

	// This would integrate with the database to check if the value exists
	// For now, return true as a placeholder
	return nil
}

func (r *DatabaseRule) Message() string {
	return r.message
}

func (r *DatabaseRule) Implicit() bool {
	return r.implicit
}

// FileRule implementation
func (r *FileRule) Name() string {
	return r.name
}

func (r *FileRule) Validate(ctx context.Context, value interface{}, parameters []string, data map[string]interface{}) error {
	if value == nil {
		return nil
	}

	// This would validate file properties
	// For now, return true as a placeholder
	return nil
}

func (r *FileRule) Message() string {
	return r.message
}

func (r *FileRule) Implicit() bool {
	return r.implicit
}

// Helper functions

// validateLuhn validates a credit card number using the Luhn algorithm
func validateLuhn(number string) error {
	// Remove spaces and non-numeric characters
	cleaned := regexp.MustCompile(`[^0-9]`).ReplaceAllString(number, "")

	if len(cleaned) < 13 || len(cleaned) > 19 {
		return fmt.Errorf("credit card number must be between 13 and 19 digits")
	}

	sum := 0
	isEven := false

	// Process digits from right to left
	for i := len(cleaned) - 1; i >= 0; i-- {
		digit := int(cleaned[i] - '0')

		if isEven {
			digit *= 2
			if digit > 9 {
				digit = digit/10 + digit%10
			}
		}

		sum += digit
		isEven = !isEven
	}

	if sum%10 != 0 {
		return fmt.Errorf("invalid credit card number")
	}

	return nil
}

// validateJSON validates a JSON string
func validateJSON(str string) error {
	var js json.RawMessage
	if err := json.Unmarshal([]byte(str), &js); err != nil {
		return fmt.Errorf("invalid JSON format: %v", err)
	}

	return nil
}

// Rule builder functions

// NewFunctionRule creates a new function-based rule
func NewFunctionRule(name string, fn func(context.Context, interface{}, []string, map[string]interface{}) error, message string, implicit bool) *FunctionRule {
	return &FunctionRule{
		name:     name,
		fn:       fn,
		message:  message,
		implicit: implicit,
	}
}

// NewImplicitFunctionRule creates a new implicit function-based rule
func NewImplicitFunctionRule(name string, message string, fn func(context.Context, interface{}, []string, map[string]interface{}) error) *FunctionRule {
	return &FunctionRule{
		name:     name,
		message:  message,
		implicit: true,
		fn:       fn,
	}
}

// NewConditionalRule creates a new conditional rule
func NewConditionalRule(name string, message string, condition func(map[string]interface{}) bool, rule CustomValidationRule) *ConditionalRule {
	return &ConditionalRule{
		name:      name,
		message:   message,
		implicit:  false,
		condition: condition,
		rule:      rule,
	}
}

// NewClosureRule creates a new closure-based rule
func NewClosureRule(name string, message string, closure func(interface{}, func(string)) bool) *ClosureRule {
	return &ClosureRule{
		name:     name,
		message:  message,
		implicit: false,
		closure:  closure,
	}
}

// NewDatabaseRule creates a new database-based rule
func NewDatabaseRule(name, message, table, column string) *DatabaseRule {
	return &DatabaseRule{
		name:     name,
		message:  message,
		implicit: false,
		table:    table,
		column:   column,
		where:    make(map[string]interface{}),
	}
}

// NewFileRule creates a new file-based rule
func NewFileRule(name, message string, maxSize int64, mimeTypes, extensions []string) *FileRule {
	return &FileRule{
		name:       name,
		message:    message,
		implicit:   false,
		maxSize:    maxSize,
		mimeTypes:  mimeTypes,
		extensions: extensions,
		dimensions: make(map[string]int),
	}
}

// Global custom rule registry
var globalCustomRuleRegistry *CustomRuleRegistry

// InitializeCustomRules initializes the global custom rule registry
func InitializeCustomRules(logger logger.Logger) {
	globalCustomRuleRegistry = NewCustomRuleRegistry(logger)
}

// RegisterCustomRule registers a custom rule globally
func RegisterCustomRule(rule CustomValidationRule) {
	if globalCustomRuleRegistry == nil {
		panic("Custom rule registry not initialized. Call InitializeCustomRules first.")
	}
	globalCustomRuleRegistry.Register(rule)
}

// GetCustomRule gets a custom rule by name
func GetCustomRule(name string) (CustomValidationRule, bool) {
	if globalCustomRuleRegistry == nil {
		return nil, false
	}
	return globalCustomRuleRegistry.Get(name)
}

// HasCustomRule checks if a custom rule exists
func HasCustomRule(name string) bool {
	if globalCustomRuleRegistry == nil {
		return false
	}
	return globalCustomRuleRegistry.Has(name)
}

// ListCustomRules returns all registered custom rule names
func ListCustomRules() []string {
	if globalCustomRuleRegistry == nil {
		return []string{}
	}
	return globalCustomRuleRegistry.List()
}

// Validation rule builder for fluent interface
type RuleBuilder struct {
	rules []CustomValidationRule
}

// NewRuleBuilder creates a new rule builder
func NewRuleBuilder() *RuleBuilder {
	return &RuleBuilder{
		rules: make([]CustomValidationRule, 0),
	}
}

// Custom adds a custom rule
func (b *RuleBuilder) Custom(rule CustomValidationRule) *RuleBuilder {
	b.rules = append(b.rules, rule)
	return b
}

// Function adds a function-based rule
func (b *RuleBuilder) Function(name, message string, fn func(context.Context, interface{}, []string, map[string]interface{}) error) *RuleBuilder {
	rule := NewFunctionRule(name, fn, message, false)
	b.rules = append(b.rules, rule)
	return b
}

// Conditional adds a conditional rule
func (b *RuleBuilder) Conditional(name, message string, condition func(map[string]interface{}) bool, rule CustomValidationRule) *RuleBuilder {
	conditionalRule := NewConditionalRule(name, message, condition, rule)
	b.rules = append(b.rules, conditionalRule)
	return b
}

// Build returns the built rules
func (b *RuleBuilder) Build() []CustomValidationRule {
	return b.rules
}

// Advanced validation patterns

// ValidateWith validates a value with custom rules
func ValidateWith(value interface{}, rules []CustomValidationRule, data map[string]interface{}) []error {
	results := make([]error, 0)

	for _, rule := range rules {
		err := rule.Validate(context.Background(), value, []string{}, data)
		if err != nil {
			results = append(results, err)
		}
	}

	return results
}

// ValidateConditionally validates a value conditionally
func ValidateConditionally(value interface{}, condition func(map[string]interface{}) bool, rule CustomValidationRule, data map[string]interface{}) error {
	if !condition(data) {
		return nil // Skip validation if condition is not met
	}

	return rule.Validate(context.Background(), value, []string{}, data)
}

// ValidateArray validates an array of values
func ValidateArray(values []interface{}, rule CustomValidationRule, data map[string]interface{}) []error {
	results := make([]error, 0)

	for _, value := range values {
		err := rule.Validate(context.Background(), value, []string{}, data)
		if err != nil {
			results = append(results, err)
		}
	}

	return results
}

// ValidateNested validates nested data structures
func ValidateNested(data map[string]interface{}, rules map[string][]CustomValidationRule) map[string][]error {
	results := make(map[string][]error)

	for field, fieldRules := range rules {
		value, exists := data[field]
		if !exists {
			value = nil
		}

		fieldResults := ValidateWith(value, fieldRules, data)
		if len(fieldResults) > 0 {
			results[field] = fieldResults
		}
	}

	return results
}
