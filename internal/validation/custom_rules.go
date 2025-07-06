package validation

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// CustomRule represents a custom validation rule
type CustomRule interface {
	// Passes validates the value and returns true if valid
	Passes(attribute string, value interface{}) bool

	// Message returns the validation error message
	Message() string

	// String returns the string representation of the rule
	String() string
}

// Rule represents a validation rule that can be used in validation
type Rule interface {
	// String returns the string representation of the rule
	String() string
}

// CustomRuleFunc is a function-based custom rule
type CustomRuleFunc struct {
	name      string
	validator func(attribute string, value interface{}) bool
	message   string
}

// NewCustomRuleFunc creates a new function-based custom rule
func NewCustomRuleFunc(name string, validator func(attribute string, value interface{}) bool, message string) *CustomRuleFunc {
	return &CustomRuleFunc{
		name:      name,
		validator: validator,
		message:   message,
	}
}

// Passes validates the value
func (r *CustomRuleFunc) Passes(attribute string, value interface{}) bool {
	return r.validator(attribute, value)
}

// Message returns the validation error message
func (r *CustomRuleFunc) Message() string {
	return r.message
}

// String returns the string representation
func (r *CustomRuleFunc) String() string {
	return r.name
}

// ConditionalRule represents a conditional validation rule
type ConditionalRule struct {
	condition func() bool
	rules     []string
}

// NewConditionalRule creates a new conditional rule
func NewConditionalRule(condition func() bool, rules ...string) *ConditionalRule {
	return &ConditionalRule{
		condition: condition,
		rules:     rules,
	}
}

// String returns the string representation
func (r *ConditionalRule) String() string {
	if r.condition() {
		return strings.Join(r.rules, "|")
	}
	return ""
}

// RequiredRule creates a required validation rule
func RequiredRule() Rule {
	return &SimpleRule{rule: "required"}
}

// EmailRule creates an email validation rule
func EmailRule() Rule {
	return &SimpleRule{rule: "email"}
}

// MinRule creates a min validation rule
func MinRule(min int) Rule {
	return &SimpleRule{rule: fmt.Sprintf("min:%d", min)}
}

// MaxRule creates a max validation rule
func MaxRule(max int) Rule {
	return &SimpleRule{rule: fmt.Sprintf("max:%d", max)}
}

// BetweenRule creates a between validation rule
func BetweenRule(min, max int) Rule {
	return &SimpleRule{rule: fmt.Sprintf("between:%d,%d", min, max)}
}

// InRule creates an in validation rule
func InRule(values ...string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("in:%s", strings.Join(values, ","))}
}

// NotInRule creates a not_in validation rule
func NotInRule(values ...string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("not_in:%s", strings.Join(values, ","))}
}

// RegexRule creates a regex validation rule
func RegexRule(pattern string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("regex:%s", pattern)}
}

// UniqueRule creates a unique validation rule
func UniqueRule(table, column string, ignore ...string) Rule {
	rule := fmt.Sprintf("unique:%s,%s", table, column)
	if len(ignore) > 0 {
		rule += "," + ignore[0]
	}
	return &SimpleRule{rule: rule}
}

// ExistsRule creates an exists validation rule
func ExistsRule(table, column string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("exists:%s,%s", table, column)}
}

// SameRule creates a same validation rule
func SameRule(field string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("same:%s", field)}
}

// DifferentRule creates a different validation rule
func DifferentRule(field string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("different:%s", field)}
}

// ConfirmedRule creates a confirmed validation rule
func ConfirmedRule() Rule {
	return &SimpleRule{rule: "confirmed"}
}

// AcceptedRule creates an accepted validation rule
func AcceptedRule() Rule {
	return &SimpleRule{rule: "accepted"}
}

// NullableRule creates a nullable validation rule
func NullableRule() Rule {
	return &SimpleRule{rule: "nullable"}
}

// SometimesRule creates a sometimes validation rule
func SometimesRule() Rule {
	return &SimpleRule{rule: "sometimes"}
}

// StringRule creates a string validation rule
func StringRule() Rule {
	return &SimpleRule{rule: "string"}
}

// IntegerRule creates an integer validation rule
func IntegerRule() Rule {
	return &SimpleRule{rule: "integer"}
}

// NumericRule creates a numeric validation rule
func NumericRule() Rule {
	return &SimpleRule{rule: "numeric"}
}

// BooleanRule creates a boolean validation rule
func BooleanRule() Rule {
	return &SimpleRule{rule: "boolean"}
}

// ArrayRule creates an array validation rule
func ArrayRule() Rule {
	return &SimpleRule{rule: "array"}
}

// DateRule creates a date validation rule
func DateRule() Rule {
	return &SimpleRule{rule: "date"}
}

// DateFormatRule creates a date_format validation rule
func DateFormatRule(format string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("date_format:%s", format)}
}

// AfterRule creates an after validation rule
func AfterRule(date string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("after:%s", date)}
}

// BeforeRule creates a before validation rule
func BeforeRule(date string) Rule {
	return &SimpleRule{rule: fmt.Sprintf("before:%s", date)}
}

// URLRule creates a url validation rule
func URLRule() Rule {
	return &SimpleRule{rule: "url"}
}

// IPRule creates an ip validation rule
func IPRule() Rule {
	return &SimpleRule{rule: "ip"}
}

// JSONRule creates a json validation rule
func JSONRule() Rule {
	return &SimpleRule{rule: "json"}
}

// UUIDRule creates a uuid validation rule
func UUIDRule() Rule {
	return &SimpleRule{rule: "uuid"}
}

// ULIDRule creates a ulid validation rule
func ULIDRule() Rule {
	return &SimpleRule{rule: "ulid"}
}

// PasswordRule creates a password validation rule with complexity requirements
func PasswordRule(minLength int, requireUppercase, requireLowercase, requireNumbers, requireSymbols bool) Rule {
	var requirements []string
	requirements = append(requirements, fmt.Sprintf("min:%d", minLength))

	if requireUppercase {
		requirements = append(requirements, "uppercase")
	}
	if requireLowercase {
		requirements = append(requirements, "lowercase")
	}
	if requireNumbers {
		requirements = append(requirements, "numbers")
	}
	if requireSymbols {
		requirements = append(requirements, "symbols")
	}

	return &SimpleRule{rule: fmt.Sprintf("password:%s", strings.Join(requirements, ","))}
}

// SimpleRule represents a simple string-based rule
type SimpleRule struct {
	rule string
}

// String returns the string representation
func (r *SimpleRule) String() string {
	return r.rule
}

// RuleBuilder helps build complex validation rules
type RuleBuilder struct {
	rules []Rule
}

// NewRuleBuilder creates a new rule builder
func NewRuleBuilder() *RuleBuilder {
	return &RuleBuilder{
		rules: make([]Rule, 0),
	}
}

// Required adds a required rule
func (rb *RuleBuilder) Required() *RuleBuilder {
	rb.rules = append(rb.rules, RequiredRule())
	return rb
}

// Email adds an email rule
func (rb *RuleBuilder) Email() *RuleBuilder {
	rb.rules = append(rb.rules, EmailRule())
	return rb
}

// Min adds a min rule
func (rb *RuleBuilder) Min(min int) *RuleBuilder {
	rb.rules = append(rb.rules, MinRule(min))
	return rb
}

// Max adds a max rule
func (rb *RuleBuilder) Max(max int) *RuleBuilder {
	rb.rules = append(rb.rules, MaxRule(max))
	return rb
}

// Between adds a between rule
func (rb *RuleBuilder) Between(min, max int) *RuleBuilder {
	rb.rules = append(rb.rules, BetweenRule(min, max))
	return rb
}

// In adds an in rule
func (rb *RuleBuilder) In(values ...string) *RuleBuilder {
	rb.rules = append(rb.rules, InRule(values...))
	return rb
}

// NotIn adds a not_in rule
func (rb *RuleBuilder) NotIn(values ...string) *RuleBuilder {
	rb.rules = append(rb.rules, NotInRule(values...))
	return rb
}

// Regex adds a regex rule
func (rb *RuleBuilder) Regex(pattern string) *RuleBuilder {
	rb.rules = append(rb.rules, RegexRule(pattern))
	return rb
}

// Unique adds a unique rule
func (rb *RuleBuilder) Unique(table, column string, ignore ...string) *RuleBuilder {
	rb.rules = append(rb.rules, UniqueRule(table, column, ignore...))
	return rb
}

// Exists adds an exists rule
func (rb *RuleBuilder) Exists(table, column string) *RuleBuilder {
	rb.rules = append(rb.rules, ExistsRule(table, column))
	return rb
}

// Same adds a same rule
func (rb *RuleBuilder) Same(field string) *RuleBuilder {
	rb.rules = append(rb.rules, SameRule(field))
	return rb
}

// Different adds a different rule
func (rb *RuleBuilder) Different(field string) *RuleBuilder {
	rb.rules = append(rb.rules, DifferentRule(field))
	return rb
}

// Confirmed adds a confirmed rule
func (rb *RuleBuilder) Confirmed() *RuleBuilder {
	rb.rules = append(rb.rules, ConfirmedRule())
	return rb
}

// Accepted adds an accepted rule
func (rb *RuleBuilder) Accepted() *RuleBuilder {
	rb.rules = append(rb.rules, AcceptedRule())
	return rb
}

// Nullable adds a nullable rule
func (rb *RuleBuilder) Nullable() *RuleBuilder {
	rb.rules = append(rb.rules, NullableRule())
	return rb
}

// Sometimes adds a sometimes rule
func (rb *RuleBuilder) Sometimes() *RuleBuilder {
	rb.rules = append(rb.rules, SometimesRule())
	return rb
}

// String adds a string rule
func (rb *RuleBuilder) String() *RuleBuilder {
	rb.rules = append(rb.rules, StringRule())
	return rb
}

// Integer adds an integer rule
func (rb *RuleBuilder) Integer() *RuleBuilder {
	rb.rules = append(rb.rules, IntegerRule())
	return rb
}

// Numeric adds a numeric rule
func (rb *RuleBuilder) Numeric() *RuleBuilder {
	rb.rules = append(rb.rules, NumericRule())
	return rb
}

// Boolean adds a boolean rule
func (rb *RuleBuilder) Boolean() *RuleBuilder {
	rb.rules = append(rb.rules, BooleanRule())
	return rb
}

// Array adds an array rule
func (rb *RuleBuilder) Array() *RuleBuilder {
	rb.rules = append(rb.rules, ArrayRule())
	return rb
}

// Date adds a date rule
func (rb *RuleBuilder) Date() *RuleBuilder {
	rb.rules = append(rb.rules, DateRule())
	return rb
}

// DateFormat adds a date_format rule
func (rb *RuleBuilder) DateFormat(format string) *RuleBuilder {
	rb.rules = append(rb.rules, DateFormatRule(format))
	return rb
}

// After adds an after rule
func (rb *RuleBuilder) After(date string) *RuleBuilder {
	rb.rules = append(rb.rules, AfterRule(date))
	return rb
}

// Before adds a before rule
func (rb *RuleBuilder) Before(date string) *RuleBuilder {
	rb.rules = append(rb.rules, BeforeRule(date))
	return rb
}

// URL adds a url rule
func (rb *RuleBuilder) URL() *RuleBuilder {
	rb.rules = append(rb.rules, URLRule())
	return rb
}

// IP adds an ip rule
func (rb *RuleBuilder) IP() *RuleBuilder {
	rb.rules = append(rb.rules, IPRule())
	return rb
}

// JSON adds a json rule
func (rb *RuleBuilder) JSON() *RuleBuilder {
	rb.rules = append(rb.rules, JSONRule())
	return rb
}

// UUID adds a uuid rule
func (rb *RuleBuilder) UUID() *RuleBuilder {
	rb.rules = append(rb.rules, UUIDRule())
	return rb
}

// ULID adds a ulid rule
func (rb *RuleBuilder) ULID() *RuleBuilder {
	rb.rules = append(rb.rules, ULIDRule())
	return rb
}

// Password adds a password rule
func (rb *RuleBuilder) Password(minLength int, requireUppercase, requireLowercase, requireNumbers, requireSymbols bool) *RuleBuilder {
	rb.rules = append(rb.rules, PasswordRule(minLength, requireUppercase, requireLowercase, requireNumbers, requireSymbols))
	return rb
}

// Custom adds a custom rule
func (rb *RuleBuilder) Custom(rule CustomRule) *RuleBuilder {
	// CustomRule now implements Rule interface since it has String() method
	rb.rules = append(rb.rules, rule)
	return rb
}

// When adds conditional rules
func (rb *RuleBuilder) When(condition func() bool, rules ...Rule) *RuleBuilder {
	if condition() {
		rb.rules = append(rb.rules, rules...)
	}
	return rb
}

// Unless adds conditional rules (opposite of When)
func (rb *RuleBuilder) Unless(condition func() bool, rules ...Rule) *RuleBuilder {
	if !condition() {
		rb.rules = append(rb.rules, rules...)
	}
	return rb
}

// Build returns the final rule string
func (rb *RuleBuilder) Build() string {
	var ruleStrings []string
	for _, rule := range rb.rules {
		ruleStr := rule.String()
		if ruleStr != "" {
			ruleStrings = append(ruleStrings, ruleStr)
		}
	}
	return strings.Join(ruleStrings, "|")
}

// ToSlice returns the rules as a slice
func (rb *RuleBuilder) ToSlice() []string {
	var ruleStrings []string
	for _, rule := range rb.rules {
		ruleStr := rule.String()
		if ruleStr != "" {
			ruleStrings = append(ruleStrings, ruleStr)
		}
	}
	return ruleStrings
}

// CustomRuleRegistry manages custom validation rules
type CustomRuleRegistry struct {
	rules map[string]CustomRule
}

// NewCustomRuleRegistry creates a new custom rule registry
func NewCustomRuleRegistry() *CustomRuleRegistry {
	return &CustomRuleRegistry{
		rules: make(map[string]CustomRule),
	}
}

// Register registers a custom rule
func (r *CustomRuleRegistry) Register(name string, rule CustomRule) {
	r.rules[name] = rule
}

// Get retrieves a custom rule by name
func (r *CustomRuleRegistry) Get(name string) (CustomRule, bool) {
	rule, exists := r.rules[name]
	return rule, exists
}

// Has checks if a custom rule exists
func (r *CustomRuleRegistry) Has(name string) bool {
	_, exists := r.rules[name]
	return exists
}

// GetAll returns all registered custom rules
func (r *CustomRuleRegistry) GetAll() map[string]CustomRule {
	return r.rules
}

// Global custom rule registry
var globalCustomRuleRegistry = NewCustomRuleRegistry()

// RegisterCustomRule registers a global custom rule
func RegisterCustomRule(name string, rule CustomRule) {
	globalCustomRuleRegistry.Register(name, rule)
}

// GetCustomRule retrieves a global custom rule
func GetCustomRule(name string) (CustomRule, bool) {
	return globalCustomRuleRegistry.Get(name)
}

// HasCustomRule checks if a global custom rule exists
func HasCustomRule(name string) bool {
	return globalCustomRuleRegistry.Has(name)
}

// GetAllCustomRules returns all global custom rules
func GetAllCustomRules() map[string]CustomRule {
	return globalCustomRuleRegistry.GetAll()
}

// Common custom rules

// PasswordStrengthRule validates password strength
type PasswordStrengthRule struct {
	minLength        int
	requireUppercase bool
	requireLowercase bool
	requireNumbers   bool
	requireSymbols   bool
}

// NewPasswordStrengthRule creates a new password strength rule
func NewPasswordStrengthRule(minLength int, requireUppercase, requireLowercase, requireNumbers, requireSymbols bool) *PasswordStrengthRule {
	return &PasswordStrengthRule{
		minLength:        minLength,
		requireUppercase: requireUppercase,
		requireLowercase: requireLowercase,
		requireNumbers:   requireNumbers,
		requireSymbols:   requireSymbols,
	}
}

// Passes validates the password strength
func (r *PasswordStrengthRule) Passes(attribute string, value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		return false
	}

	if len(str) < r.minLength {
		return false
	}

	if r.requireUppercase && !strings.ContainsAny(str, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		return false
	}

	if r.requireLowercase && !strings.ContainsAny(str, "abcdefghijklmnopqrstuvwxyz") {
		return false
	}

	if r.requireNumbers && !strings.ContainsAny(str, "0123456789") {
		return false
	}

	if r.requireSymbols && !strings.ContainsAny(str, "!@#$%^&*()_+-=[]{}|;:,.<>?") {
		return false
	}

	return true
}

// Message returns the validation error message
func (r *PasswordStrengthRule) Message() string {
	var requirements []string

	if r.requireUppercase {
		requirements = append(requirements, "uppercase letters")
	}
	if r.requireLowercase {
		requirements = append(requirements, "lowercase letters")
	}
	if r.requireNumbers {
		requirements = append(requirements, "numbers")
	}
	if r.requireSymbols {
		requirements = append(requirements, "symbols")
	}

	if len(requirements) > 0 {
		return fmt.Sprintf("The password must be at least %d characters and contain %s.", r.minLength, strings.Join(requirements, ", "))
	}

	return fmt.Sprintf("The password must be at least %d characters.", r.minLength)
}

// String returns the string representation
func (r *PasswordStrengthRule) String() string {
	return "password_strength"
}

// PhoneNumberRule validates phone numbers
type PhoneNumberRule struct {
	countryCode string
}

// NewPhoneNumberRule creates a new phone number rule
func NewPhoneNumberRule(countryCode string) *PhoneNumberRule {
	return &PhoneNumberRule{
		countryCode: countryCode,
	}
}

// Passes validates the phone number
func (r *PhoneNumberRule) Passes(attribute string, value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		return false
	}

	// Basic phone number validation (can be extended)
	if r.countryCode == "US" {
		// US phone number format: (XXX) XXX-XXXX or XXX-XXX-XXXX
		usPhoneRegex := `^(\+1[-.\s]?)?\(?([0-9]{3})\)?[-.\s]?([0-9]{3})[-.\s]?([0-9]{4})$`
		matched, _ := regexp.MatchString(usPhoneRegex, str)
		return matched
	}

	// Generic phone number validation
	phoneRegex := `^[\+]?[1-9][\d]{0,15}$`
	matched, _ := regexp.MatchString(phoneRegex, str)
	return matched
}

// Message returns the validation error message
func (r *PhoneNumberRule) Message() string {
	return "The phone number format is invalid."
}

// String returns the string representation
func (r *PhoneNumberRule) String() string {
	return "phone_number"
}

// CreditCardRule validates credit card numbers using Luhn algorithm
type CreditCardRule struct{}

// NewCreditCardRule creates a new credit card rule
func NewCreditCardRule() *CreditCardRule {
	return &CreditCardRule{}
}

// Passes validates the credit card number using Luhn algorithm
func (r *CreditCardRule) Passes(attribute string, value interface{}) bool {
	str, ok := value.(string)
	if !ok {
		return false
	}

	// Remove spaces and dashes
	str = strings.ReplaceAll(str, " ", "")
	str = strings.ReplaceAll(str, "-", "")

	// Check if all characters are digits
	for _, char := range str {
		if !unicode.IsDigit(char) {
			return false
		}
	}

	// Check length (most credit cards are 13-19 digits)
	if len(str) < 13 || len(str) > 19 {
		return false
	}

	// Luhn algorithm
	sum := 0
	alternate := false

	for i := len(str) - 1; i >= 0; i-- {
		digit := int(str[i] - '0')

		if alternate {
			digit *= 2
			if digit > 9 {
				digit = digit%10 + digit/10
			}
		}

		sum += digit
		alternate = !alternate
	}

	return sum%10 == 0
}

// Message returns the validation error message
func (r *CreditCardRule) Message() string {
	return "The credit card number is invalid."
}

// String returns the string representation
func (r *CreditCardRule) String() string {
	return "credit_card"
}

// FileExtensionRule validates file extensions
type FileExtensionRule struct {
	allowedExtensions []string
}

// NewFileExtensionRule creates a new file extension rule
func NewFileExtensionRule(extensions ...string) *FileExtensionRule {
	return &FileExtensionRule{
		allowedExtensions: extensions,
	}
}

// Passes validates the file extension
func (r *FileExtensionRule) Passes(attribute string, value interface{}) bool {
	// This would need to be implemented based on the file upload system
	// For now, we'll assume value is a filename string
	str, ok := value.(string)
	if !ok {
		return false
	}

	parts := strings.Split(str, ".")
	if len(parts) < 2 {
		return false
	}

	extension := strings.ToLower(parts[len(parts)-1])
	for _, allowed := range r.allowedExtensions {
		if strings.ToLower(allowed) == extension {
			return true
		}
	}

	return false
}

// Message returns the validation error message
func (r *FileExtensionRule) Message() string {
	return fmt.Sprintf("The file must have one of the following extensions: %s.", strings.Join(r.allowedExtensions, ", "))
}

// String returns the string representation
func (r *FileExtensionRule) String() string {
	return "file_extension"
}

// Helper function to register common custom rules
func RegisterCommonCustomRules() {
	RegisterCustomRule("password_strength", NewPasswordStrengthRule(8, true, true, true, true))
	RegisterCustomRule("phone_number", NewPhoneNumberRule(""))
	RegisterCustomRule("credit_card", NewCreditCardRule())
	RegisterCustomRule("file_extension", NewFileExtensionRule())
}
