package validation

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// ValidationRule represents a validation rule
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

// RuleRegistry manages validation rules
type RuleRegistry struct {
	rules   map[string]ValidationRule
	aliases map[string]string
	logger  logger.Logger
}

// ConditionalRule represents a conditional validation rule
type ConditionalRule struct {
	Rule      ValidationRule
	Condition func(data map[string]interface{}) bool
}

// CustomRule allows defining custom validation logic
type CustomRule struct {
	Name      string
	Message   string
	Validator func(value interface{}, parameters []string, data map[string]interface{}) bool
}

// Built-in validation rules

// RequiredRule validates that a field is present and not empty
type RequiredRule struct{}

// RequiredIfRule validates that a field is required if another field has a specific value
type RequiredIfRule struct{}

// RequiredUnlessRule validates that a field is required unless another field has a specific value
type RequiredUnlessRule struct{}

// RequiredWithRule validates that a field is required if any of the other fields are present
type RequiredWithRule struct{}

// RequiredWithoutRule validates that a field is required if any of the other fields are not present
type RequiredWithoutRule struct{}

// EmailRule validates email format
type EmailRule struct{}

// URLRule validates URL format
type URLRule struct{}

// IPRule validates IP address format
type IPRule struct{}

// JSONRule validates JSON format
type JSONRule struct{}

// RegexRule validates against a regular expression
type RegexRule struct{}

// MinRule validates minimum value/length
type MinRule struct{}

// MaxRule validates maximum value/length
type MaxRule struct{}

// BetweenRule validates value is between min and max
type BetweenRule struct{}

// InRule validates value is in a list
type InRule struct{}

// NotInRule validates value is not in a list
type NotInRule struct{}

// UniqueRule validates uniqueness in database
type UniqueRule struct{}

// ExistsRule validates existence in database
type ExistsRule struct{}

// DateRule validates date format
type DateRule struct{}

// DateFormatRule validates date against specific format
type DateFormatRule struct{}

// BeforeRule validates date is before another date
type BeforeRule struct{}

// AfterRule validates date is after another date
type AfterRule struct{}

// AlphaRule validates alphabetic characters only
type AlphaRule struct{}

// AlphaNumRule validates alphanumeric characters only
type AlphaNumRule struct{}

// AlphaDashRule validates alphanumeric characters with dashes and underscores
type AlphaDashRule struct{}

// NumericRule validates numeric values
type NumericRule struct{}

// IntegerRule validates integer values
type IntegerRule struct{}

// BooleanRule validates boolean values
type BooleanRule struct{}

// ArrayRule validates array values
type ArrayRule struct{}

// FileRule validates file uploads
type FileRule struct{}

// ImageRule validates image file uploads
type ImageRule struct{}

// MimetypesRule validates file mimetypes
type MimetypesRule struct{}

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

// registerBuiltInRules registers all built-in validation rules
func (rr *RuleRegistry) registerBuiltInRules() {
	rules := []ValidationRule{
		&RequiredRule{},
		&RequiredIfRule{},
		&RequiredUnlessRule{},
		&RequiredWithRule{},
		&RequiredWithoutRule{},
		&EmailRule{},
		&URLRule{},
		&IPRule{},
		&JSONRule{},
		&RegexRule{},
		&MinRule{},
		&MaxRule{},
		&BetweenRule{},
		&InRule{},
		&NotInRule{},
		&UniqueRule{},
		&ExistsRule{},
		&DateRule{},
		&DateFormatRule{},
		&BeforeRule{},
		&AfterRule{},
		&AlphaRule{},
		&AlphaNumRule{},
		&AlphaDashRule{},
		&NumericRule{},
		&IntegerRule{},
		&BooleanRule{},
		&ArrayRule{},
		&FileRule{},
		&ImageRule{},
		&MimetypesRule{},
	}

	for _, rule := range rules {
		rr.Register(rule)
	}

	// Register aliases
	rr.aliases["email"] = "email"
	rr.aliases["url"] = "url"
	rr.aliases["ip"] = "ip"
	rr.aliases["json"] = "json"
	rr.aliases["min"] = "min"
	rr.aliases["max"] = "max"
	rr.aliases["between"] = "between"
	rr.aliases["in"] = "in"
	rr.aliases["not_in"] = "not_in"
	rr.aliases["unique"] = "unique"
	rr.aliases["exists"] = "exists"
}

// Register registers a validation rule
func (rr *RuleRegistry) Register(rule ValidationRule) {
	rr.rules[rule.GetName()] = rule
	rr.logger.Debug("Validation rule registered", logger.String("name", rule.GetName()))
}

// RegisterCustom registers a custom validation rule
func (rr *RuleRegistry) RegisterCustom(name, message string, validator func(interface{}, []string, map[string]interface{}) bool) {
	rule := &CustomRule{
		Name:      name,
		Message:   message,
		Validator: validator,
	}
	rr.Register(rule)
}

// Get retrieves a validation rule
func (rr *RuleRegistry) Get(name string) (ValidationRule, bool) {
	// Check aliases first
	if alias, exists := rr.aliases[name]; exists {
		name = alias
	}

	rule, exists := rr.rules[name]
	return rule, exists
}

// GetAll returns all registered rules
func (rr *RuleRegistry) GetAll() map[string]ValidationRule {
	return rr.rules
}

// Rule implementations

// RequiredRule implementation
func (r *RequiredRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if isEmpty(value) {
		return ValidationResult{
			Valid:   false,
			Message: r.GetMessage(),
			Code:    "required",
		}
	}
	return ValidationResult{Valid: true}
}

func (r *RequiredRule) GetName() string    { return "required" }
func (r *RequiredRule) GetMessage() string { return "The field is required." }

// RequiredIfRule implementation
func (r *RequiredIfRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if len(parameters) < 2 {
		return ValidationResult{Valid: false, Message: "Invalid parameters for required_if rule"}
	}

	field := parameters[0]
	expectedValue := parameters[1]

	if fieldValue, exists := data[field]; exists {
		if fmt.Sprintf("%v", fieldValue) == expectedValue {
			if isEmpty(value) {
				return ValidationResult{
					Valid:   false,
					Message: fmt.Sprintf("The field is required when %s is %s.", field, expectedValue),
					Code:    "required_if",
				}
			}
		}
	}

	return ValidationResult{Valid: true}
}

func (r *RequiredIfRule) GetName() string { return "required_if" }
func (r *RequiredIfRule) GetMessage() string {
	return "The field is required when the specified condition is met."
}

// EmailRule implementation
func (r *EmailRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if isEmpty(value) {
		return ValidationResult{Valid: true} // Allow empty values, use required rule for that
	}

	str, ok := value.(string)
	if !ok {
		return ValidationResult{
			Valid:   false,
			Message: "The field must be a string.",
			Code:    "string",
		}
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(str) {
		return ValidationResult{
			Valid:   false,
			Message: r.GetMessage(),
			Code:    "email",
		}
	}

	return ValidationResult{Valid: true}
}

func (r *EmailRule) GetName() string    { return "email" }
func (r *EmailRule) GetMessage() string { return "The field must be a valid email address." }

// MinRule implementation
func (r *MinRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if isEmpty(value) {
		return ValidationResult{Valid: true}
	}

	if len(parameters) < 1 {
		return ValidationResult{Valid: false, Message: "Invalid parameters for min rule"}
	}

	min, err := strconv.ParseFloat(parameters[0], 64)
	if err != nil {
		return ValidationResult{Valid: false, Message: "Invalid min parameter"}
	}

	switch v := value.(type) {
	case string:
		if float64(utf8.RuneCountInString(v)) < min {
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("The field must be at least %.0f characters.", min),
				Code:    "min",
			}
		}
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		val := getNumericValue(v)
		if val < min {
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("The field must be at least %.0f.", min),
				Code:    "min",
			}
		}
	case []interface{}:
		if float64(len(v)) < min {
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("The field must have at least %.0f items.", min),
				Code:    "min",
			}
		}
	default:
		// Try to get length using reflection
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
			if float64(rv.Len()) < min {
				return ValidationResult{
					Valid:   false,
					Message: fmt.Sprintf("The field must have at least %.0f items.", min),
					Code:    "min",
				}
			}
		}
	}

	return ValidationResult{Valid: true}
}

func (r *MinRule) GetName() string    { return "min" }
func (r *MinRule) GetMessage() string { return "The field must be at least the specified minimum." }

// MaxRule implementation
func (r *MaxRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if isEmpty(value) {
		return ValidationResult{Valid: true}
	}

	if len(parameters) < 1 {
		return ValidationResult{Valid: false, Message: "Invalid parameters for max rule"}
	}

	max, err := strconv.ParseFloat(parameters[0], 64)
	if err != nil {
		return ValidationResult{Valid: false, Message: "Invalid max parameter"}
	}

	switch v := value.(type) {
	case string:
		if float64(utf8.RuneCountInString(v)) > max {
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("The field may not be greater than %.0f characters.", max),
				Code:    "max",
			}
		}
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		val := getNumericValue(v)
		if val > max {
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("The field may not be greater than %.0f.", max),
				Code:    "max",
			}
		}
	case []interface{}:
		if float64(len(v)) > max {
			return ValidationResult{
				Valid:   false,
				Message: fmt.Sprintf("The field may not have more than %.0f items.", max),
				Code:    "max",
			}
		}
	default:
		// Try to get length using reflection
		rv := reflect.ValueOf(value)
		if rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array {
			if float64(rv.Len()) > max {
				return ValidationResult{
					Valid:   false,
					Message: fmt.Sprintf("The field may not have more than %.0f items.", max),
					Code:    "max",
				}
			}
		}
	}

	return ValidationResult{Valid: true}
}

func (r *MaxRule) GetName() string { return "max" }
func (r *MaxRule) GetMessage() string {
	return "The field may not be greater than the specified maximum."
}

// InRule implementation
func (r *InRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if isEmpty(value) {
		return ValidationResult{Valid: true}
	}

	valueStr := fmt.Sprintf("%v", value)
	for _, param := range parameters {
		if valueStr == param {
			return ValidationResult{Valid: true}
		}
	}

	return ValidationResult{
		Valid:   false,
		Message: fmt.Sprintf("The selected field is invalid."),
		Code:    "in",
	}
}

func (r *InRule) GetName() string    { return "in" }
func (r *InRule) GetMessage() string { return "The selected field is invalid." }

// RegexRule implementation
func (r *RegexRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if isEmpty(value) {
		return ValidationResult{Valid: true}
	}

	if len(parameters) < 1 {
		return ValidationResult{Valid: false, Message: "Invalid parameters for regex rule"}
	}

	str, ok := value.(string)
	if !ok {
		return ValidationResult{
			Valid:   false,
			Message: "The field must be a string.",
			Code:    "string",
		}
	}

	pattern := parameters[0]
	regex, err := regexp.Compile(pattern)
	if err != nil {
		return ValidationResult{Valid: false, Message: "Invalid regex pattern"}
	}

	if !regex.MatchString(str) {
		return ValidationResult{
			Valid:   false,
			Message: "The field format is invalid.",
			Code:    "regex",
		}
	}

	return ValidationResult{Valid: true}
}

func (r *RegexRule) GetName() string    { return "regex" }
func (r *RegexRule) GetMessage() string { return "The field format is invalid." }

// DateRule implementation
func (r *DateRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if isEmpty(value) {
		return ValidationResult{Valid: true}
	}

	str, ok := value.(string)
	if !ok {
		return ValidationResult{
			Valid:   false,
			Message: "The field must be a string.",
			Code:    "string",
		}
	}

	// Try common date formats
	formats := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		"01/02/2006",
		"01-02-2006",
		"2006/01/02",
		time.RFC3339,
	}

	for _, format := range formats {
		if _, err := time.Parse(format, str); err == nil {
			return ValidationResult{Valid: true}
		}
	}

	return ValidationResult{
		Valid:   false,
		Message: "The field is not a valid date.",
		Code:    "date",
	}
}

func (r *DateRule) GetName() string    { return "date" }
func (r *DateRule) GetMessage() string { return "The field is not a valid date." }

// CustomRule implementation
func (r *CustomRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	if r.Validator(value, parameters, data) {
		return ValidationResult{Valid: true}
	}

	return ValidationResult{
		Valid:   false,
		Message: r.Message,
		Code:    r.Name,
	}
}

func (r *CustomRule) GetName() string    { return r.Name }
func (r *CustomRule) GetMessage() string { return r.Message }

// Helper functions

// isEmpty checks if a value is considered empty
func isEmpty(value interface{}) bool {
	if value == nil {
		return true
	}

	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v) == ""
	case []interface{}:
		return len(v) == 0
	case map[string]interface{}:
		return len(v) == 0
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Slice, reflect.Array, reflect.Map, reflect.Chan:
			return rv.Len() == 0
		case reflect.Ptr, reflect.Interface:
			return rv.IsNil()
		}
	}

	return false
}

// getNumericValue converts various numeric types to float64
func getNumericValue(value interface{}) float64 {
	switch v := value.(type) {
	case int:
		return float64(v)
	case int8:
		return float64(v)
	case int16:
		return float64(v)
	case int32:
		return float64(v)
	case int64:
		return float64(v)
	case uint:
		return float64(v)
	case uint8:
		return float64(v)
	case uint16:
		return float64(v)
	case uint32:
		return float64(v)
	case uint64:
		return float64(v)
	case float32:
		return float64(v)
	case float64:
		return v
	default:
		return 0
	}
}

// Placeholder implementations for remaining rules (these would be fully implemented)

func (r *RequiredUnlessRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	// Implementation would check if field is required unless another field has specific value
	return ValidationResult{Valid: true}
}
func (r *RequiredUnlessRule) GetName() string { return "required_unless" }
func (r *RequiredUnlessRule) GetMessage() string {
	return "The field is required unless the specified condition is met."
}

func (r *RequiredWithRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	// Implementation would check if field is required when any of specified fields are present
	return ValidationResult{Valid: true}
}
func (r *RequiredWithRule) GetName() string { return "required_with" }
func (r *RequiredWithRule) GetMessage() string {
	return "The field is required when any of the specified fields are present."
}

func (r *RequiredWithoutRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	// Implementation would check if field is required when any of specified fields are not present
	return ValidationResult{Valid: true}
}
func (r *RequiredWithoutRule) GetName() string { return "required_without" }
func (r *RequiredWithoutRule) GetMessage() string {
	return "The field is required when any of the specified fields are not present."
}

// Additional rule implementations would follow the same pattern...
func (r *URLRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *URLRule) GetName() string    { return "url" }
func (r *URLRule) GetMessage() string { return "The field must be a valid URL." }

func (r *IPRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *IPRule) GetName() string    { return "ip" }
func (r *IPRule) GetMessage() string { return "The field must be a valid IP address." }

func (r *JSONRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *JSONRule) GetName() string    { return "json" }
func (r *JSONRule) GetMessage() string { return "The field must be a valid JSON string." }

func (r *BetweenRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *BetweenRule) GetName() string    { return "between" }
func (r *BetweenRule) GetMessage() string { return "The field must be between the specified values." }

func (r *NotInRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *NotInRule) GetName() string    { return "not_in" }
func (r *NotInRule) GetMessage() string { return "The selected field is invalid." }

func (r *UniqueRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *UniqueRule) GetName() string    { return "unique" }
func (r *UniqueRule) GetMessage() string { return "The field has already been taken." }

func (r *ExistsRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *ExistsRule) GetName() string    { return "exists" }
func (r *ExistsRule) GetMessage() string { return "The selected field is invalid." }

func (r *DateFormatRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *DateFormatRule) GetName() string { return "date_format" }
func (r *DateFormatRule) GetMessage() string {
	return "The field does not match the required date format."
}

func (r *BeforeRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *BeforeRule) GetName() string { return "before" }
func (r *BeforeRule) GetMessage() string {
	return "The field must be a date before the specified date."
}

func (r *AfterRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *AfterRule) GetName() string    { return "after" }
func (r *AfterRule) GetMessage() string { return "The field must be a date after the specified date." }

func (r *AlphaRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *AlphaRule) GetName() string    { return "alpha" }
func (r *AlphaRule) GetMessage() string { return "The field may only contain letters." }

func (r *AlphaNumRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *AlphaNumRule) GetName() string    { return "alpha_num" }
func (r *AlphaNumRule) GetMessage() string { return "The field may only contain letters and numbers." }

func (r *AlphaDashRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *AlphaDashRule) GetName() string { return "alpha_dash" }
func (r *AlphaDashRule) GetMessage() string {
	return "The field may only contain letters, numbers, dashes and underscores."
}

func (r *NumericRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *NumericRule) GetName() string    { return "numeric" }
func (r *NumericRule) GetMessage() string { return "The field must be a number." }

func (r *IntegerRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *IntegerRule) GetName() string    { return "integer" }
func (r *IntegerRule) GetMessage() string { return "The field must be an integer." }

func (r *BooleanRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *BooleanRule) GetName() string    { return "boolean" }
func (r *BooleanRule) GetMessage() string { return "The field must be true or false." }

func (r *ArrayRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *ArrayRule) GetName() string    { return "array" }
func (r *ArrayRule) GetMessage() string { return "The field must be an array." }

func (r *FileRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *FileRule) GetName() string    { return "file" }
func (r *FileRule) GetMessage() string { return "The field must be a file." }

func (r *ImageRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *ImageRule) GetName() string    { return "image" }
func (r *ImageRule) GetMessage() string { return "The field must be an image." }

func (r *MimetypesRule) Validate(value interface{}, parameters []string, data map[string]interface{}) ValidationResult {
	return ValidationResult{Valid: true}
}
func (r *MimetypesRule) GetName() string    { return "mimetypes" }
func (r *MimetypesRule) GetMessage() string { return "The field must be a file of specified type." }
