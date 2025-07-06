package validation

import (
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// CustomRule represents a custom validation rule
type CustomRule interface {
	Passes(field string, value interface{}) bool
	Message() string
}

// CustomRuleFunc represents a function-based custom rule
type CustomRuleFunc struct {
	PassesFunc  func(field string, value interface{}) bool
	MessageFunc func() string
}

// Passes checks if the rule passes
func (r *CustomRuleFunc) Passes(field string, value interface{}) bool {
	return r.PassesFunc(field, value)
}

// Message returns the error message
func (r *CustomRuleFunc) Message() string {
	return r.MessageFunc()
}

// RuleRegistry manages custom validation rules
type RuleRegistry struct {
	rules map[string]CustomRule
}

// NewRuleRegistry creates a new rule registry
func NewRuleRegistry() *RuleRegistry {
	registry := &RuleRegistry{
		rules: make(map[string]CustomRule),
	}

	// Register built-in custom rules
	registry.registerBuiltInRules()

	return registry
}

// Register registers a custom rule
func (r *RuleRegistry) Register(name string, rule CustomRule) {
	r.rules[name] = rule
}

// RegisterFunc registers a function-based custom rule
func (r *RuleRegistry) RegisterFunc(name string, passesFunc func(string, interface{}) bool, messageFunc func() string) {
	r.rules[name] = &CustomRuleFunc{
		PassesFunc:  passesFunc,
		MessageFunc: messageFunc,
	}
}

// Get returns a custom rule by name
func (r *RuleRegistry) Get(name string) (CustomRule, bool) {
	rule, exists := r.rules[name]
	return rule, exists
}

// registerBuiltInRules registers built-in custom rules
func (r *RuleRegistry) registerBuiltInRules() {
	// URL validation rule
	r.RegisterFunc("url", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		_, err := url.ParseRequestURI(str)
		return err == nil
	}, func() string {
		return "The :attribute must be a valid URL."
	})

	// JSON validation rule
	r.RegisterFunc("json", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidJSON(str)
	}, func() string {
		return "The :attribute must be a valid JSON string."
	})

	// UUID validation rule
	r.RegisterFunc("uuid", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidUUID(str)
	}, func() string {
		return "The :attribute must be a valid UUID."
	})

	// ULID validation rule
	r.RegisterFunc("ulid", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidULID(str)
	}, func() string {
		return "The :attribute must be a valid ULID."
	})

	// Alpha validation rule
	r.RegisterFunc("alpha", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		matched, _ := regexp.MatchString("^[a-zA-Z]+$", str)
		return matched
	}, func() string {
		return "The :attribute may only contain letters."
	})

	// Alpha numeric validation rule
	r.RegisterFunc("alpha_num", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		matched, _ := regexp.MatchString("^[a-zA-Z0-9]+$", str)
		return matched
	}, func() string {
		return "The :attribute may only contain letters and numbers."
	})

	// Alpha dash validation rule
	r.RegisterFunc("alpha_dash", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		matched, _ := regexp.MatchString("^[a-zA-Z0-9_-]+$", str)
		return matched
	}, func() string {
		return "The :attribute may only contain letters, numbers, dashes, and underscores."
	})

	// Phone number validation rule
	r.RegisterFunc("phone", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		// Simple phone number validation
		matched, _ := regexp.MatchString(`^\+?[\d\s\-\(\)]+$`, str)
		return matched && len(strings.ReplaceAll(strings.ReplaceAll(str, " ", ""), "-", "")) >= 10
	}, func() string {
		return "The :attribute must be a valid phone number."
	})

	// Credit card validation rule
	r.RegisterFunc("credit_card", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidCreditCard(str)
	}, func() string {
		return "The :attribute must be a valid credit card number."
	})

	// IP address validation rule
	r.RegisterFunc("ip", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidIP(str)
	}, func() string {
		return "The :attribute must be a valid IP address."
	})

	// IPv4 validation rule
	r.RegisterFunc("ipv4", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidIPv4(str)
	}, func() string {
		return "The :attribute must be a valid IPv4 address."
	})

	// IPv6 validation rule
	r.RegisterFunc("ipv6", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidIPv6(str)
	}, func() string {
		return "The :attribute must be a valid IPv6 address."
	})

	// MAC address validation rule
	r.RegisterFunc("mac", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		matched, _ := regexp.MatchString(`^([0-9A-Fa-f]{2}[:-]){5}([0-9A-Fa-f]{2})$`, str)
		return matched
	}, func() string {
		return "The :attribute must be a valid MAC address."
	})

	// Date validation rule
	r.RegisterFunc("date", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		_, err := time.Parse("2006-01-02", str)
		return err == nil
	}, func() string {
		return "The :attribute must be a valid date."
	})

	// DateTime validation rule
	r.RegisterFunc("datetime", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		formats := []string{
			"2006-01-02 15:04:05",
			"2006-01-02T15:04:05Z",
			"2006-01-02T15:04:05.000Z",
			time.RFC3339,
		}
		for _, format := range formats {
			if _, err := time.Parse(format, str); err == nil {
				return true
			}
		}
		return false
	}, func() string {
		return "The :attribute must be a valid datetime."
	})

	// Time validation rule
	r.RegisterFunc("time", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		_, err := time.Parse("15:04:05", str)
		return err == nil
	}, func() string {
		return "The :attribute must be a valid time."
	})

	// Timezone validation rule
	r.RegisterFunc("timezone", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		_, err := time.LoadLocation(str)
		return err == nil
	}, func() string {
		return "The :attribute must be a valid timezone."
	})

	// Base64 validation rule
	r.RegisterFunc("base64", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidBase64(str)
	}, func() string {
		return "The :attribute must be a valid base64 encoded string."
	})

	// Hex color validation rule
	r.RegisterFunc("hex_color", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		matched, _ := regexp.MatchString("^#([A-Fa-f0-9]{6}|[A-Fa-f0-9]{3})$", str)
		return matched
	}, func() string {
		return "The :attribute must be a valid hex color."
	})

	// Password strength validation rule
	r.RegisterFunc("strong_password", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isStrongPassword(str)
	}, func() string {
		return "The :attribute must contain at least 8 characters with uppercase, lowercase, numbers, and special characters."
	})

	// Slug validation rule
	r.RegisterFunc("slug", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		matched, _ := regexp.MatchString("^[a-z0-9]+(?:-[a-z0-9]+)*$", str)
		return matched
	}, func() string {
		return "The :attribute must be a valid slug."
	})

	// Username validation rule
	r.RegisterFunc("username", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		// Username: 3-20 characters, alphanumeric, underscore, dash
		matched, _ := regexp.MatchString("^[a-zA-Z0-9_-]{3,20}$", str)
		return matched
	}, func() string {
		return "The :attribute must be a valid username (3-20 characters, alphanumeric, underscore, dash)."
	})

	// Domain validation rule
	r.RegisterFunc("domain", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		return isValidDomain(str)
	}, func() string {
		return "The :attribute must be a valid domain name."
	})

	// File extension validation rule
	r.RegisterFunc("file_extension", func(field string, value interface{}) bool {
		str, ok := value.(string)
		if !ok {
			return false
		}
		// This is a simplified check for file extensions
		return strings.Contains(str, ".") && len(strings.Split(str, ".")) >= 2
	}, func() string {
		return "The :attribute must have a valid file extension."
	})
}

// DatabaseRule represents a database validation rule
type DatabaseRule struct {
	db       *gorm.DB
	table    string
	column   string
	ignoreID interface{}
	where    map[string]interface{}
	ruleType string // "unique", "exists"
}

// NewDatabaseRule creates a new database rule
func NewDatabaseRule(db *gorm.DB, ruleType, table, column string) *DatabaseRule {
	return &DatabaseRule{
		db:       db,
		table:    table,
		column:   column,
		ruleType: ruleType,
		where:    make(map[string]interface{}),
	}
}

// Ignore sets the ID to ignore for unique validation
func (r *DatabaseRule) Ignore(id interface{}) *DatabaseRule {
	r.ignoreID = id
	return r
}

// Where adds a where condition
func (r *DatabaseRule) Where(column string, value interface{}) *DatabaseRule {
	r.where[column] = value
	return r
}

// Passes checks if the rule passes
func (r *DatabaseRule) Passes(field string, value interface{}) bool {
	query := r.db.Table(r.table)

	// Add main condition
	query = query.Where(fmt.Sprintf("%s = ?", r.column), value)

	// Add ignore condition for unique validation
	if r.ruleType == "unique" && r.ignoreID != nil {
		query = query.Where("id != ?", r.ignoreID)
	}

	// Add additional where conditions
	for col, val := range r.where {
		query = query.Where(fmt.Sprintf("%s = ?", col), val)
	}

	var count int64
	query.Count(&count)

	if r.ruleType == "unique" {
		return count == 0
	} else if r.ruleType == "exists" {
		return count > 0
	}

	return false
}

// Message returns the error message
func (r *DatabaseRule) Message() string {
	if r.ruleType == "unique" {
		return "The :attribute has already been taken."
	} else if r.ruleType == "exists" {
		return "The selected :attribute is invalid."
	}
	return "The :attribute is invalid."
}

// ConditionalRule represents a conditional validation rule
type ConditionalRule struct {
	condition func(interface{}) bool
	rules     []string
	data      map[string]interface{}
}

// NewConditionalRule creates a new conditional rule
func NewConditionalRule(condition func(interface{}) bool, rules []string) *ConditionalRule {
	return &ConditionalRule{
		condition: condition,
		rules:     rules,
	}
}

// SetData sets the validation data
func (r *ConditionalRule) SetData(data map[string]interface{}) *ConditionalRule {
	r.data = data
	return r
}

// Passes checks if the rule passes
func (r *ConditionalRule) Passes(field string, value interface{}) bool {
	if !r.condition(r.data) {
		return true // Skip validation if condition is not met
	}

	// Apply the rules
	validator := Make(r.data, map[string][]string{
		field: r.rules,
	}, nil)

	return validator.Validate() == nil
}

// Message returns the error message
func (r *ConditionalRule) Message() string {
	return "The :attribute is invalid."
}

// Global rule registry
var globalRuleRegistry = NewRuleRegistry()

// RegisterCustomRule registers a custom rule globally
func RegisterCustomRule(name string, rule CustomRule) {
	globalRuleRegistry.Register(name, rule)
}

// RegisterCustomRuleFunc registers a function-based custom rule globally
func RegisterCustomRuleFunc(name string, passesFunc func(string, interface{}) bool, messageFunc func() string) {
	globalRuleRegistry.RegisterFunc(name, passesFunc, messageFunc)
}

// GetCustomRule returns a custom rule by name
func GetCustomRule(name string) (CustomRule, bool) {
	return globalRuleRegistry.Get(name)
}

// UniqueRule creates a unique database validation rule
func UniqueRule(db *gorm.DB, table, column string) *DatabaseRule {
	return NewDatabaseRule(db, "unique", table, column)
}

// ExistsRule creates an exists database validation rule
func ExistsRule(db *gorm.DB, table, column string) *DatabaseRule {
	return NewDatabaseRule(db, "exists", table, column)
}

// RequiredIf creates a conditional required rule
func RequiredIf(field string, value interface{}) *ConditionalRule {
	return NewConditionalRule(func(data interface{}) bool {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return false
		}
		return dataMap[field] == value
	}, []string{"required"})
}

// RequiredUnless creates a conditional required unless rule
func RequiredUnless(field string, value interface{}) *ConditionalRule {
	return NewConditionalRule(func(data interface{}) bool {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return true
		}
		return dataMap[field] != value
	}, []string{"required"})
}

// RequiredWith creates a required with rule
func RequiredWith(fields ...string) *ConditionalRule {
	return NewConditionalRule(func(data interface{}) bool {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return false
		}
		for _, field := range fields {
			if _, exists := dataMap[field]; exists {
				return true
			}
		}
		return false
	}, []string{"required"})
}

// RequiredWithAll creates a required with all rule
func RequiredWithAll(fields ...string) *ConditionalRule {
	return NewConditionalRule(func(data interface{}) bool {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return false
		}
		for _, field := range fields {
			if _, exists := dataMap[field]; !exists {
				return false
			}
		}
		return true
	}, []string{"required"})
}

// RequiredWithout creates a required without rule
func RequiredWithout(fields ...string) *ConditionalRule {
	return NewConditionalRule(func(data interface{}) bool {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return true
		}
		for _, field := range fields {
			if _, exists := dataMap[field]; !exists {
				return true
			}
		}
		return false
	}, []string{"required"})
}

// RequiredWithoutAll creates a required without all rule
func RequiredWithoutAll(fields ...string) *ConditionalRule {
	return NewConditionalRule(func(data interface{}) bool {
		dataMap, ok := data.(map[string]interface{})
		if !ok {
			return true
		}
		for _, field := range fields {
			if _, exists := dataMap[field]; exists {
				return false
			}
		}
		return true
	}, []string{"required"})
}

// Helper functions for validation

func isValidJSON(str string) bool {
	// Simple JSON validation
	return (strings.HasPrefix(str, "{") && strings.HasSuffix(str, "}")) ||
		(strings.HasPrefix(str, "[") && strings.HasSuffix(str, "]"))
}

func isValidUUID(str string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	return uuidRegex.MatchString(str)
}

func isValidULID(str string) bool {
	// ULID is 26 characters long and uses Crockford's Base32
	if len(str) != 26 {
		return false
	}
	matched, _ := regexp.MatchString(`^[0123456789ABCDEFGHJKMNPQRSTVWXYZ]{26}$`, str)
	return matched
}

func isValidCreditCard(str string) bool {
	// Remove spaces and dashes
	str = strings.ReplaceAll(strings.ReplaceAll(str, " ", ""), "-", "")

	// Check if all characters are digits
	if matched, _ := regexp.MatchString(`^\d+$`, str); !matched {
		return false
	}

	// Check length (most credit cards are 13-19 digits)
	if len(str) < 13 || len(str) > 19 {
		return false
	}

	// Luhn algorithm
	return luhnCheck(str)
}

func luhnCheck(str string) bool {
	var sum int
	alternate := false

	for i := len(str) - 1; i >= 0; i-- {
		digit, _ := strconv.Atoi(string(str[i]))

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

func isValidIP(str string) bool {
	return isValidIPv4(str) || isValidIPv6(str)
}

func isValidIPv4(str string) bool {
	parts := strings.Split(str, ".")
	if len(parts) != 4 {
		return false
	}

	for _, part := range parts {
		num, err := strconv.Atoi(part)
		if err != nil || num < 0 || num > 255 {
			return false
		}
	}

	return true
}

func isValidIPv6(str string) bool {
	// Simplified IPv6 validation
	matched, _ := regexp.MatchString(`^([0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$`, str)
	return matched
}

func isValidBase64(str string) bool {
	matched, _ := regexp.MatchString(`^[A-Za-z0-9+/]*={0,2}$`, str)
	return matched && len(str)%4 == 0
}

func isStrongPassword(str string) bool {
	if len(str) < 8 {
		return false
	}

	hasUpper, _ := regexp.MatchString(`[A-Z]`, str)
	hasLower, _ := regexp.MatchString(`[a-z]`, str)
	hasNumber, _ := regexp.MatchString(`\d`, str)
	hasSpecial, _ := regexp.MatchString(`[!@#$%^&*(),.?":{}|<>]`, str)

	return hasUpper && hasLower && hasNumber && hasSpecial
}

func isValidDomain(str string) bool {
	// Simplified domain validation
	matched, _ := regexp.MatchString(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?(\.[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?)*$`, str)
	return matched
}

// RuleBuilder helps build complex validation rules
type RuleBuilder struct {
	rules []string
}

// NewRuleBuilder creates a new rule builder
func NewRuleBuilder() *RuleBuilder {
	return &RuleBuilder{
		rules: []string{},
	}
}

// Required adds required rule
func (b *RuleBuilder) Required() *RuleBuilder {
	b.rules = append(b.rules, "required")
	return b
}

// Optional adds nullable rule
func (b *RuleBuilder) Optional() *RuleBuilder {
	b.rules = append(b.rules, "nullable")
	return b
}

// Sometimes adds sometimes rule
func (b *RuleBuilder) Sometimes() *RuleBuilder {
	b.rules = append(b.rules, "sometimes")
	return b
}

// String adds string rule
func (b *RuleBuilder) String() *RuleBuilder {
	b.rules = append(b.rules, "string")
	return b
}

// Integer adds integer rule
func (b *RuleBuilder) Integer() *RuleBuilder {
	b.rules = append(b.rules, "integer")
	return b
}

// Numeric adds numeric rule
func (b *RuleBuilder) Numeric() *RuleBuilder {
	b.rules = append(b.rules, "numeric")
	return b
}

// Email adds email rule
func (b *RuleBuilder) Email() *RuleBuilder {
	b.rules = append(b.rules, "email")
	return b
}

// URL adds URL rule
func (b *RuleBuilder) URL() *RuleBuilder {
	b.rules = append(b.rules, "url")
	return b
}

// Min adds min rule
func (b *RuleBuilder) Min(min int) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("min:%d", min))
	return b
}

// Max adds max rule
func (b *RuleBuilder) Max(max int) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("max:%d", max))
	return b
}

// Between adds between rule
func (b *RuleBuilder) Between(min, max int) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("between:%d,%d", min, max))
	return b
}

// In adds in rule
func (b *RuleBuilder) In(values ...string) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("in:%s", strings.Join(values, ",")))
	return b
}

// NotIn adds not_in rule
func (b *RuleBuilder) NotIn(values ...string) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("not_in:%s", strings.Join(values, ",")))
	return b
}

// Unique adds unique rule
func (b *RuleBuilder) Unique(table, column string) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("unique:%s,%s", table, column))
	return b
}

// Exists adds exists rule
func (b *RuleBuilder) Exists(table, column string) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("exists:%s,%s", table, column))
	return b
}

// Regex adds regex rule
func (b *RuleBuilder) Regex(pattern string) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("regex:%s", pattern))
	return b
}

// Same adds same rule
func (b *RuleBuilder) Same(field string) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("same:%s", field))
	return b
}

// Different adds different rule
func (b *RuleBuilder) Different(field string) *RuleBuilder {
	b.rules = append(b.rules, fmt.Sprintf("different:%s", field))
	return b
}

// Alpha adds alpha rule
func (b *RuleBuilder) Alpha() *RuleBuilder {
	b.rules = append(b.rules, "alpha")
	return b
}

// AlphaNum adds alpha_num rule
func (b *RuleBuilder) AlphaNum() *RuleBuilder {
	b.rules = append(b.rules, "alpha_num")
	return b
}

// AlphaDash adds alpha_dash rule
func (b *RuleBuilder) AlphaDash() *RuleBuilder {
	b.rules = append(b.rules, "alpha_dash")
	return b
}

// Custom adds a custom rule
func (b *RuleBuilder) Custom(rule string) *RuleBuilder {
	b.rules = append(b.rules, rule)
	return b
}

// Build returns the built rules as a string
func (b *RuleBuilder) Build() string {
	return strings.Join(b.rules, "|")
}

// BuildArray returns the built rules as an array
func (b *RuleBuilder) BuildArray() []string {
	return b.rules
}

// Rule creates a new rule builder
func Rule() *RuleBuilder {
	return NewRuleBuilder()
}
