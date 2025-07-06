package validation

import (
	"context"
	"fmt"
	"net/mail"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/go-playground/validator/v10"
)

// Validator provides Laravel-like validation
type Validator struct {
	validator  *validator.Validate
	rules      map[string][]string
	messages   map[string]string
	attributes map[string]string
	data       map[string]interface{}
	errors     map[string][]string
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
	Value   string `json:"value"`
}

// ValidationErrors represents multiple validation errors
type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

func (e ValidationErrors) Error() string {
	var messages []string
	for _, err := range e.Errors {
		messages = append(messages, err.Message)
	}
	return strings.Join(messages, "; ")
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	v := &Validator{
		validator:  validator.New(),
		rules:      make(map[string][]string),
		messages:   make(map[string]string),
		attributes: make(map[string]string),
		data:       make(map[string]interface{}),
		errors:     make(map[string][]string),
	}

	// Register custom validation functions
	v.registerCustomValidations()

	return v
}

// Make creates a new validator with data and rules
func Make(data map[string]interface{}, rules map[string][]string, messages ...map[string]string) *Validator {
	v := NewValidator()
	v.data = data
	v.rules = rules

	if len(messages) > 0 {
		v.messages = messages[0]
	}

	return v
}

// MakeWithAttributes creates a new validator with data, rules, messages, and attributes
func MakeWithAttributes(data map[string]interface{}, rules map[string][]string, messages map[string]string, attributes map[string]string) *Validator {
	v := NewValidator()
	v.data = data
	v.rules = rules
	v.messages = messages
	v.attributes = attributes

	return v
}

// Validate validates the data against the rules
func (v *Validator) Validate() error {
	v.errors = make(map[string][]string)

	for field, rules := range v.rules {
		value, exists := v.data[field]

		for _, rule := range rules {
			if err := v.validateRule(field, value, rule, exists); err != nil {
				v.addError(field, rule, err.Error())
			}
		}
	}

	if len(v.errors) > 0 {
		return v.buildValidationErrors()
	}

	return nil
}

// Passes checks if validation passes
func (v *Validator) Passes() bool {
	return v.Validate() == nil
}

// Fails checks if validation fails
func (v *Validator) Fails() bool {
	return !v.Passes()
}

// Errors returns validation errors
func (v *Validator) Errors() map[string][]string {
	v.Validate()
	return v.errors
}

// First returns the first error message for a field
func (v *Validator) First(field string) string {
	v.Validate()
	if errors, exists := v.errors[field]; exists && len(errors) > 0 {
		return errors[0]
	}
	return ""
}

// validateRule validates a single rule
func (v *Validator) validateRule(field string, value interface{}, rule string, exists bool) error {
	// Parse rule and parameters
	parts := strings.Split(rule, ":")
	ruleName := parts[0]
	var params []string
	if len(parts) > 1 {
		params = strings.Split(parts[1], ",")
	}

	// Check for custom rules first
	if HasCustomRule(ruleName) {
		if customRule, found := GetCustomRule(ruleName); found {
			err := customRule.Validate(context.Background(), value, params, v.data)
			if err != nil {
				return err
			}
			return nil
		}
	}

	// Check for validation extensions
	if HasValidationExtension(ruleName) {
		if extension, found := GetValidationExtension(ruleName); found {
			err := extension.Function()(value, params, v.data)
			if err != nil {
				message := extension.Message()
				// Replace placeholders
				message = strings.ReplaceAll(message, ":attribute", field)
				for i, param := range params {
					placeholder := fmt.Sprintf(":%s", []string{"format", "date", "value"}[i%3])
					message = strings.ReplaceAll(message, placeholder, param)
				}
				return fmt.Errorf("%s", message)
			}
			return nil
		}
		return fmt.Errorf("the %s validation failed", ruleName)
	}

	// Handle nullable rule
	if ruleName == "nullable" && (value == nil || value == "") {
		return nil
	}

	// Handle sometimes rule - only validate if the field is present
	if ruleName == "sometimes" {
		if !exists {
			return nil // Field is not present, skip validation
		}
		return nil // Field is present, continue with other rules
	}

	// Handle required rule
	if ruleName == "required" {
		if !exists || v.isEmpty(value) {
			return fmt.Errorf("the %s field is required", field)
		}
		return nil
	}

	// Skip validation if field is not required and empty
	if !exists || v.isEmpty(value) {
		// Check if any rule is "sometimes" - if so, skip validation for missing fields
		for _, rule := range v.rules[field] {
			if rule == "sometimes" {
				return nil
			}
		}
		return nil
	}

	// Validate based on rule
	switch ruleName {
	case "accepted":
		return v.validateAccepted(field, value)
	case "active_url":
		return v.validateActiveURL(field, value)
	case "after":
		return v.validateAfter(field, value, params)
	case "after_or_equal":
		return v.validateAfterOrEqual(field, value, params)
	case "alpha":
		return v.validateAlpha(field, value)
	case "alpha_dash":
		return v.validateAlphaDash(field, value)
	case "alpha_num":
		return v.validateAlphaNum(field, value)
	case "array":
		return v.validateArray(field, value)
	case "before":
		return v.validateBefore(field, value, params)
	case "before_or_equal":
		return v.validateBeforeOrEqual(field, value, params)
	case "between":
		return v.validateBetween(field, value, params)
	case "boolean":
		return v.validateBoolean(field, value)
	case "confirmed":
		return v.validateConfirmed(field, value)
	case "date":
		return v.validateDate(field, value)
	case "date_equals":
		return v.validateDateEquals(field, value, params)
	case "date_format":
		return v.validateDateFormat(field, value, params)
	case "different":
		return v.validateDifferent(field, value, params)
	case "digits":
		return v.validateDigits(field, value, params)
	case "digits_between":
		return v.validateDigitsBetween(field, value, params)
	case "distinct":
		return v.validateDistinct(field, value)
	case "email":
		return v.validateEmail(field, value)
	case "exists":
		return v.validateExists(field, value, params)
	case "file":
		return v.validateFile(field, value)
	case "filled":
		return v.validateFilled(field, value)
	case "gt":
		return v.validateGt(field, value, params)
	case "gte":
		return v.validateGte(field, value, params)
	case "image":
		return v.validateImage(field, value)
	case "in":
		return v.validateIn(field, value, params)
	case "in_array":
		return v.validateInArray(field, value, params)
	case "integer":
		return v.validateInteger(field, value)
	case "ip":
		return v.validateIP(field, value)
	case "ipv4":
		return v.validateIPv4(field, value)
	case "ipv6":
		return v.validateIPv6(field, value)
	case "json":
		return v.validateJSON(field, value)
	case "lt":
		return v.validateLt(field, value, params)
	case "lte":
		return v.validateLte(field, value, params)
	case "max":
		return v.validateMax(field, value, params)
	case "mimetypes":
		return v.validateMimetypes(field, value, params)
	case "mimes":
		return v.validateMimes(field, value, params)
	case "min":
		return v.validateMin(field, value, params)
	case "not_in":
		return v.validateNotIn(field, value, params)
	case "not_regex":
		return v.validateNotRegex(field, value, params)
	case "numeric":
		return v.validateNumeric(field, value)
	case "present":
		return v.validatePresent(field, exists)
	case "regex":
		return v.validateRegex(field, value, params)
	case "required_if":
		return v.validateRequiredIf(field, value, params)
	case "required_unless":
		return v.validateRequiredUnless(field, value, params)
	case "required_with":
		return v.validateRequiredWith(field, value, params)
	case "required_with_all":
		return v.validateRequiredWithAll(field, value, params)
	case "required_without":
		return v.validateRequiredWithout(field, value, params)
	case "required_without_all":
		return v.validateRequiredWithoutAll(field, value, params)
	case "same":
		return v.validateSame(field, value, params)
	case "size":
		return v.validateSize(field, value, params)
	case "starts_with":
		return v.validateStartsWith(field, value, params)
	case "string":
		return v.validateString(field, value)
	case "timezone":
		return v.validateTimezone(field, value)
	case "unique":
		return v.validateUnique(field, value, params)
	case "url":
		return v.validateURL(field, value)
	case "uuid":
		return v.validateUUID(field, value)
	case "ends_with":
		return v.validateEndsWith(field, value, params)
	case "password":
		return v.validatePassword(field, value, params)
	case "mac_address":
		return v.validateMacAddress(field, value)
	case "multiple_of":
		return v.validateMultipleOf(field, value, params)
	case "decimal":
		return v.validateDecimal(field, value, params)
	case "ascii":
		return v.validateAscii(field, value)
	case "ulid":
		return v.validateULID(field, value)
	case "lowercase":
		return v.validateLowercase(field, value)
	case "uppercase":
		return v.validateUppercase(field, value)
	case "prohibited":
		return v.validateProhibited(field, value)
	case "prohibited_if":
		return v.validateProhibitedIf(field, value, params)
	case "prohibited_unless":
		return v.validateProhibitedUnless(field, value, params)
	case "contains":
		return v.validateContains(field, value, params)
	case "doesnt_start_with":
		return v.validateDoesntStartWith(field, value, params)
	case "doesnt_end_with":
		return v.validateDoesntEndWith(field, value, params)
	case "exclude":
		return v.validateExclude(field, value)
	case "exclude_if":
		return v.validateExcludeIf(field, value, params)
	case "exclude_unless":
		return v.validateExcludeUnless(field, value, params)
	case "exclude_with":
		return v.validateExcludeWith(field, value, params)
	case "exclude_without":
		return v.validateExcludeWithout(field, value, params)
	default:
		return fmt.Errorf("unknown validation rule: %s", ruleName)
	}
}

// isEmpty checks if a value is empty
func (v *Validator) isEmpty(value interface{}) bool {
	if value == nil {
		return true
	}

	switch val := value.(type) {
	case string:
		return val == ""
	case []interface{}:
		return len(val) == 0
	case map[string]interface{}:
		return len(val) == 0
	default:
		rv := reflect.ValueOf(value)
		switch rv.Kind() {
		case reflect.Array, reflect.Map, reflect.Slice:
			return rv.Len() == 0
		case reflect.Ptr:
			return rv.IsNil()
		}
	}

	return false
}

// addError adds a validation error
func (v *Validator) addError(field, rule, message string) {
	// Get field display name
	fieldName := field
	if customName, exists := v.attributes[field]; exists {
		fieldName = customName
	}

	// Get custom message
	if customMessage, exists := v.messages[field+"."+rule]; exists {
		message = strings.ReplaceAll(customMessage, ":attribute", fieldName)
	} else if customMessage, exists := v.messages[field]; exists {
		message = strings.ReplaceAll(customMessage, ":attribute", fieldName)
	} else if customMessage, exists := v.messages[rule]; exists {
		message = strings.ReplaceAll(customMessage, ":attribute", fieldName)
	} else {
		// Replace :attribute placeholder in default messages
		message = strings.ReplaceAll(message, field, fieldName)
	}

	v.errors[field] = append(v.errors[field], message)
}

// buildValidationErrors builds ValidationErrors from collected errors
func (v *Validator) buildValidationErrors() error {
	var errors []ValidationError

	for field, messages := range v.errors {
		for _, message := range messages {
			errors = append(errors, ValidationError{
				Field:   field,
				Message: message,
				Value:   fmt.Sprintf("%v", v.data[field]),
			})
		}
	}

	return ValidationErrors{Errors: errors}
}

// Validation rule implementations

func (v *Validator) validateAccepted(field string, value interface{}) error {
	accepted := []string{"yes", "on", "1", "true"}
	str := strings.ToLower(fmt.Sprintf("%v", value))

	for _, accept := range accepted {
		if str == accept {
			return nil
		}
	}

	return fmt.Errorf("the %s must be accepted", field)
}

func (v *Validator) validateActiveURL(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if _, err := url.ParseRequestURI(str); err != nil {
		return fmt.Errorf("the %s is not a valid URL", field)
	}
	return nil
}

func (v *Validator) validateAfter(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("after rule requires a parameter")
	}

	date, err := time.Parse("2006-01-02", fmt.Sprintf("%v", value))
	if err != nil {
		return fmt.Errorf("the %s is not a valid date", field)
	}

	afterDate, err := time.Parse("2006-01-02", params[0])
	if err != nil {
		return fmt.Errorf("invalid after date parameter")
	}

	if !date.After(afterDate) {
		return fmt.Errorf("the %s must be after %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateAfterOrEqual(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("after_or_equal rule requires a parameter")
	}

	date, err := time.Parse("2006-01-02", fmt.Sprintf("%v", value))
	if err != nil {
		return fmt.Errorf("the %s is not a valid date", field)
	}

	afterDate, err := time.Parse("2006-01-02", params[0])
	if err != nil {
		return fmt.Errorf("invalid after_or_equal date parameter")
	}

	if date.Before(afterDate) {
		return fmt.Errorf("the %s must be after or equal to %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateAlpha(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	for _, char := range str {
		if !unicode.IsLetter(char) {
			return fmt.Errorf("the %s may only contain letters", field)
		}
	}
	return nil
}

func (v *Validator) validateAlphaDash(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	for _, char := range str {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '-' && char != '_' {
			return fmt.Errorf("the %s may only contain letters, numbers, dashes and underscores", field)
		}
	}
	return nil
}

func (v *Validator) validateAlphaNum(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	for _, char := range str {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			return fmt.Errorf("the %s may only contain letters and numbers", field)
		}
	}
	return nil
}

func (v *Validator) validateArray(field string, value interface{}) error {
	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Array && rv.Kind() != reflect.Slice {
		return fmt.Errorf("the %s must be an array", field)
	}
	return nil
}

func (v *Validator) validateBefore(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("before rule requires a parameter")
	}

	date, err := time.Parse("2006-01-02", fmt.Sprintf("%v", value))
	if err != nil {
		return fmt.Errorf("the %s is not a valid date", field)
	}

	beforeDate, err := time.Parse("2006-01-02", params[0])
	if err != nil {
		return fmt.Errorf("invalid before date parameter")
	}

	if !date.Before(beforeDate) {
		return fmt.Errorf("the %s must be before %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateBeforeOrEqual(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("before_or_equal rule requires a parameter")
	}

	date, err := time.Parse("2006-01-02", fmt.Sprintf("%v", value))
	if err != nil {
		return fmt.Errorf("the %s is not a valid date", field)
	}

	beforeDate, err := time.Parse("2006-01-02", params[0])
	if err != nil {
		return fmt.Errorf("invalid before_or_equal date parameter")
	}

	if date.After(beforeDate) {
		return fmt.Errorf("the %s must be before or equal to %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateBetween(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("between rule requires two parameters")
	}

	min, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid between min parameter")
	}

	max, err := strconv.ParseFloat(params[1], 64)
	if err != nil {
		return fmt.Errorf("invalid between max parameter")
	}

	val, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
	if err != nil {
		return fmt.Errorf("the %s must be a number", field)
	}

	if val < min || val > max {
		return fmt.Errorf("the %s must be between %s and %s", field, params[0], params[1])
	}

	return nil
}

func (v *Validator) validateBoolean(field string, value interface{}) error {
	str := strings.ToLower(fmt.Sprintf("%v", value))
	validBooleans := []string{"true", "false", "1", "0", "yes", "no", "on", "off"}

	for _, valid := range validBooleans {
		if str == valid {
			return nil
		}
	}

	return fmt.Errorf("the %s field must be true or false", field)
}

func (v *Validator) validateConfirmed(field string, value interface{}) error {
	confirmField := field + "_confirmation"
	confirmValue, exists := v.data[confirmField]

	if !exists {
		return fmt.Errorf("the %s confirmation field is required", field)
	}

	if fmt.Sprintf("%v", value) != fmt.Sprintf("%v", confirmValue) {
		return fmt.Errorf("the %s confirmation does not match", field)
	}

	return nil
}

func (v *Validator) validateDate(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	formats := []string{
		"2006-01-02",
		"2006-01-02 15:04:05",
		"2006/01/02",
		"2006/01/02 15:04:05",
		"01/02/2006",
		"01/02/2006 15:04:05",
	}

	for _, format := range formats {
		if _, err := time.Parse(format, str); err == nil {
			return nil
		}
	}

	return fmt.Errorf("the %s is not a valid date", field)
}

func (v *Validator) validateDateEquals(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("date_equals rule requires a parameter")
	}

	date, err := time.Parse("2006-01-02", fmt.Sprintf("%v", value))
	if err != nil {
		return fmt.Errorf("the %s is not a valid date", field)
	}

	equalDate, err := time.Parse("2006-01-02", params[0])
	if err != nil {
		return fmt.Errorf("invalid date_equals parameter")
	}

	if !date.Equal(equalDate) {
		return fmt.Errorf("the %s must be equal to %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateDateFormat(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("date_format rule requires a parameter")
	}

	str := fmt.Sprintf("%v", value)
	if _, err := time.Parse(params[0], str); err != nil {
		return fmt.Errorf("the %s does not match the format %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateDifferent(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("different rule requires a parameter")
	}

	otherValue, exists := v.data[params[0]]
	if !exists {
		return nil // If other field doesn't exist, validation passes
	}

	if fmt.Sprintf("%v", value) == fmt.Sprintf("%v", otherValue) {
		return fmt.Errorf("the %s and %s must be different", field, params[0])
	}

	return nil
}

func (v *Validator) validateDigits(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("digits rule requires a parameter")
	}

	str := fmt.Sprintf("%v", value)
	expectedLength, err := strconv.Atoi(params[0])
	if err != nil {
		return fmt.Errorf("invalid digits parameter")
	}

	if len(str) != expectedLength {
		return fmt.Errorf("the %s must be %s digits", field, params[0])
	}

	for _, char := range str {
		if !unicode.IsDigit(char) {
			return fmt.Errorf("the %s must be %s digits", field, params[0])
		}
	}

	return nil
}

func (v *Validator) validateDigitsBetween(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("digits_between rule requires two parameters")
	}

	str := fmt.Sprintf("%v", value)
	min, err := strconv.Atoi(params[0])
	if err != nil {
		return fmt.Errorf("invalid digits_between min parameter")
	}

	max, err := strconv.Atoi(params[1])
	if err != nil {
		return fmt.Errorf("invalid digits_between max parameter")
	}

	length := len(str)
	if length < min || length > max {
		return fmt.Errorf("the %s must be between %s and %s digits", field, params[0], params[1])
	}

	for _, char := range str {
		if !unicode.IsDigit(char) {
			return fmt.Errorf("the %s must be between %s and %s digits", field, params[0], params[1])
		}
	}

	return nil
}

func (v *Validator) validateDistinct(field string, value interface{}) error {
	// This would typically check for distinct values in an array
	// Implementation depends on specific requirements
	return nil
}

func (v *Validator) validateEmail(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if _, err := mail.ParseAddress(str); err != nil {
		return fmt.Errorf("the %s must be a valid email address", field)
	}
	return nil
}

func (v *Validator) validateExists(field string, value interface{}, params []string) error {
	// This would typically check if value exists in database
	// Implementation depends on database connection
	return nil
}

func (v *Validator) validateFile(field string, value interface{}) error {
	// This would typically check if value is a file upload
	// Implementation depends on file upload handling
	return nil
}

func (v *Validator) validateFilled(field string, value interface{}) error {
	if v.isEmpty(value) {
		return fmt.Errorf("the %s field must have a value when present", field)
	}
	return nil
}

func (v *Validator) validateGt(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("gt rule requires a parameter")
	}

	val, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
	if err != nil {
		return fmt.Errorf("the %s must be a number", field)
	}

	compare, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid gt parameter")
	}

	if val <= compare {
		return fmt.Errorf("the %s must be greater than %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateGte(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("gte rule requires a parameter")
	}

	val, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
	if err != nil {
		return fmt.Errorf("the %s must be a number", field)
	}

	compare, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid gte parameter")
	}

	if val < compare {
		return fmt.Errorf("the %s must be greater than or equal to %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateImage(field string, value interface{}) error {
	// This would typically check if value is an image file
	// Implementation depends on file upload handling
	return nil
}

func (v *Validator) validateIn(field string, value interface{}, params []string) error {
	str := fmt.Sprintf("%v", value)
	for _, param := range params {
		if str == param {
			return nil
		}
	}

	return fmt.Errorf("the selected %s is invalid", field)
}

func (v *Validator) validateInArray(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("in_array rule requires a parameter")
	}

	arrayField := params[0]
	arrayValue, exists := v.data[arrayField]
	if !exists {
		return fmt.Errorf("the %s field must be present", arrayField)
	}

	rv := reflect.ValueOf(arrayValue)
	if rv.Kind() != reflect.Array && rv.Kind() != reflect.Slice {
		return fmt.Errorf("the %s must be an array", arrayField)
	}

	str := fmt.Sprintf("%v", value)
	for i := 0; i < rv.Len(); i++ {
		if fmt.Sprintf("%v", rv.Index(i).Interface()) == str {
			return nil
		}
	}

	return fmt.Errorf("the selected %s is invalid", field)
}

func (v *Validator) validateInteger(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if _, err := strconv.Atoi(str); err != nil {
		return fmt.Errorf("the %s must be an integer", field)
	}
	return nil
}

func (v *Validator) validateIP(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if matched, _ := regexp.MatchString(`^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$|^(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$`, str); !matched {
		return fmt.Errorf("the %s must be a valid IP address", field)
	}
	return nil
}

func (v *Validator) validateIPv4(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if matched, _ := regexp.MatchString(`^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$`, str); !matched {
		return fmt.Errorf("the %s must be a valid IPv4 address", field)
	}
	return nil
}

func (v *Validator) validateIPv6(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if matched, _ := regexp.MatchString(`^(?:[0-9a-fA-F]{1,4}:){7}[0-9a-fA-F]{1,4}$`, str); !matched {
		return fmt.Errorf("the %s must be a valid IPv6 address", field)
	}
	return nil
}

func (v *Validator) validateJSON(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if !strings.HasPrefix(str, "{") && !strings.HasPrefix(str, "[") {
		return fmt.Errorf("the %s must be a valid JSON string", field)
	}
	return nil
}

func (v *Validator) validateLt(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("lt rule requires a parameter")
	}

	val, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
	if err != nil {
		return fmt.Errorf("the %s must be a number", field)
	}

	compare, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid lt parameter")
	}

	if val >= compare {
		return fmt.Errorf("the %s must be less than %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateLte(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("lte rule requires a parameter")
	}

	val, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
	if err != nil {
		return fmt.Errorf("the %s must be a number", field)
	}

	compare, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid lte parameter")
	}

	if val > compare {
		return fmt.Errorf("the %s must be less than or equal to %s", field, params[0])
	}

	return nil
}

func (v *Validator) validateMax(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("max rule requires a parameter")
	}

	max, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid max parameter")
	}

	// Check different types
	switch val := value.(type) {
	case string:
		if float64(len(val)) > max {
			return fmt.Errorf("the %s may not be greater than %s characters", field, params[0])
		}
	case []interface{}:
		if float64(len(val)) > max {
			return fmt.Errorf("the %s may not have more than %s items", field, params[0])
		}
	default:
		numVal, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
		if err != nil {
			return fmt.Errorf("the %s must be a number", field)
		}
		if numVal > max {
			return fmt.Errorf("the %s may not be greater than %s", field, params[0])
		}
	}

	return nil
}

func (v *Validator) validateMimetypes(field string, value interface{}, params []string) error {
	// This would typically check file mimetypes
	// Implementation depends on file upload handling
	return nil
}

func (v *Validator) validateMimes(field string, value interface{}, params []string) error {
	// This would typically check file extensions
	// Implementation depends on file upload handling
	return nil
}

func (v *Validator) validateMin(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("min rule requires a parameter")
	}

	min, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid min parameter")
	}

	// Check different types
	switch val := value.(type) {
	case string:
		if float64(len(val)) < min {
			return fmt.Errorf("the %s must be at least %s characters", field, params[0])
		}
	case []interface{}:
		if float64(len(val)) < min {
			return fmt.Errorf("the %s must have at least %s items", field, params[0])
		}
	default:
		numVal, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
		if err != nil {
			return fmt.Errorf("the %s must be a number", field)
		}
		if numVal < min {
			return fmt.Errorf("the %s must be at least %s", field, params[0])
		}
	}

	return nil
}

func (v *Validator) validateNotIn(field string, value interface{}, params []string) error {
	str := fmt.Sprintf("%v", value)
	for _, param := range params {
		if str == param {
			return fmt.Errorf("the selected %s is invalid", field)
		}
	}
	return nil
}

func (v *Validator) validateNotRegex(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("not_regex rule requires a parameter")
	}

	str := fmt.Sprintf("%v", value)
	if matched, _ := regexp.MatchString(params[0], str); matched {
		return fmt.Errorf("the %s format is invalid", field)
	}

	return nil
}

func (v *Validator) validateNumeric(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if _, err := strconv.ParseFloat(str, 64); err != nil {
		return fmt.Errorf("the %s must be a number", field)
	}
	return nil
}

func (v *Validator) validatePresent(field string, exists bool) error {
	if !exists {
		return fmt.Errorf("the %s field must be present", field)
	}
	return nil
}

func (v *Validator) validateRegex(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("regex rule requires a parameter")
	}

	str := fmt.Sprintf("%v", value)
	if matched, _ := regexp.MatchString(params[0], str); !matched {
		return fmt.Errorf("the %s format is invalid", field)
	}

	return nil
}

func (v *Validator) validateRequiredIf(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("required_if rule requires two parameters")
	}

	otherField := params[0]
	otherValue := params[1]

	if actualValue, exists := v.data[otherField]; exists {
		if fmt.Sprintf("%v", actualValue) == otherValue {
			if v.isEmpty(value) {
				return fmt.Errorf("the %s field is required when %s is %s", field, otherField, otherValue)
			}
		}
	}

	return nil
}

func (v *Validator) validateRequiredUnless(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("required_unless rule requires two parameters")
	}

	otherField := params[0]
	otherValue := params[1]

	if actualValue, exists := v.data[otherField]; exists {
		if fmt.Sprintf("%v", actualValue) != otherValue {
			if v.isEmpty(value) {
				return fmt.Errorf("the %s field is required unless %s is %s", field, otherField, otherValue)
			}
		}
	} else {
		if v.isEmpty(value) {
			return fmt.Errorf("the %s field is required unless %s is %s", field, otherField, otherValue)
		}
	}

	return nil
}

func (v *Validator) validateRequiredWith(field string, value interface{}, params []string) error {
	for _, param := range params {
		if _, exists := v.data[param]; exists {
			if v.isEmpty(value) {
				return fmt.Errorf("the %s field is required when %s is present", field, param)
			}
			break
		}
	}
	return nil
}

func (v *Validator) validateRequiredWithAll(field string, value interface{}, params []string) error {
	allPresent := true
	for _, param := range params {
		if _, exists := v.data[param]; !exists {
			allPresent = false
			break
		}
	}

	if allPresent && v.isEmpty(value) {
		return fmt.Errorf("the %s field is required when %s are present", field, strings.Join(params, ", "))
	}

	return nil
}

func (v *Validator) validateRequiredWithout(field string, value interface{}, params []string) error {
	for _, param := range params {
		if _, exists := v.data[param]; !exists {
			if v.isEmpty(value) {
				return fmt.Errorf("the %s field is required when %s is not present", field, param)
			}
			break
		}
	}
	return nil
}

func (v *Validator) validateRequiredWithoutAll(field string, value interface{}, params []string) error {
	allAbsent := true
	for _, param := range params {
		if _, exists := v.data[param]; exists {
			allAbsent = false
			break
		}
	}

	if allAbsent && v.isEmpty(value) {
		return fmt.Errorf("the %s field is required when none of %s are present", field, strings.Join(params, ", "))
	}

	return nil
}

func (v *Validator) validateSame(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("same rule requires a parameter")
	}

	otherValue, exists := v.data[params[0]]
	if !exists {
		return fmt.Errorf("the %s field must be present", params[0])
	}

	if fmt.Sprintf("%v", value) != fmt.Sprintf("%v", otherValue) {
		return fmt.Errorf("the %s and %s must match", field, params[0])
	}

	return nil
}

func (v *Validator) validateSize(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("size rule requires a parameter")
	}

	size, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid size parameter")
	}

	// Check different types
	switch val := value.(type) {
	case string:
		if float64(len(val)) != size {
			return fmt.Errorf("the %s must be %s characters", field, params[0])
		}
	case []interface{}:
		if float64(len(val)) != size {
			return fmt.Errorf("the %s must contain %s items", field, params[0])
		}
	default:
		numVal, err := strconv.ParseFloat(fmt.Sprintf("%v", value), 64)
		if err != nil {
			return fmt.Errorf("the %s must be a number", field)
		}
		if numVal != size {
			return fmt.Errorf("the %s must be %s", field, params[0])
		}
	}

	return nil
}

func (v *Validator) validateStartsWith(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("starts_with rule requires a parameter")
	}

	str := fmt.Sprintf("%v", value)
	for _, param := range params {
		if strings.HasPrefix(str, param) {
			return nil
		}
	}

	return fmt.Errorf("the %s must start with one of the following: %s", field, strings.Join(params, ", "))
}

func (v *Validator) validateString(field string, value interface{}) error {
	if _, ok := value.(string); !ok {
		return fmt.Errorf("the %s must be a string", field)
	}
	return nil
}

func (v *Validator) validateTimezone(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if _, err := time.LoadLocation(str); err != nil {
		return fmt.Errorf("the %s must be a valid timezone", field)
	}
	return nil
}

func (v *Validator) validateUnique(field string, value interface{}, params []string) error {
	// This would typically check uniqueness in database
	// Implementation depends on database connection
	return nil
}

func (v *Validator) validateURL(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	if _, err := url.ParseRequestURI(str); err != nil {
		return fmt.Errorf("the %s must be a valid URL", field)
	}
	return nil
}

func (v *Validator) validateUUID(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)
	uuidRegex := `^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`
	if matched, _ := regexp.MatchString(uuidRegex, str); !matched {
		return fmt.Errorf("the %s must be a valid UUID", field)
	}
	return nil
}

// registerCustomValidations registers custom validation functions
func (v *Validator) registerCustomValidations() {
	// Register custom validations with the underlying validator
	// This can be extended with more custom validations
}

// Helper functions for common validation patterns

// ValidateVar validates a single variable
func ValidateVar(field interface{}, tag string) error {
	v := NewValidator()
	return v.validator.Var(field, tag)
}

// Quick validation functions

// RequiredValidation checks if a value is required
func RequiredValidation(value interface{}) error {
	v := NewValidator()
	return v.validateRule("field", value, "required", true)
}

// EmailValidation checks if a value is a valid email
func EmailValidation(value interface{}) error {
	v := NewValidator()
	return v.validateRule("field", value, "email", true)
}

// MinValidation checks if a value meets minimum requirements
func MinValidation(value interface{}, min string) error {
	v := NewValidator()
	return v.validateRule("field", value, "min:"+min, true)
}

// MaxValidation checks if a value meets maximum requirements
func MaxValidation(value interface{}, max string) error {
	v := NewValidator()
	return v.validateRule("field", value, "max:"+max, true)
}

// validateEndsWith validates that a field ends with one of the given values
func (v *Validator) validateEndsWith(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("the %s field validation requires at least one parameter", field)
	}

	str := fmt.Sprintf("%v", value)
	for _, suffix := range params {
		if strings.HasSuffix(str, suffix) {
			return nil
		}
	}

	return fmt.Errorf("the %s field must end with one of: %s", field, strings.Join(params, ", "))
}

// validatePassword validates password strength
func (v *Validator) validatePassword(field string, value interface{}, params []string) error {
	str := fmt.Sprintf("%v", value)

	// Default password rules
	minLength := 8
	requireUppercase := true
	requireLowercase := true
	requireNumbers := true
	requireSymbols := true

	// Parse parameters
	for _, param := range params {
		switch {
		case strings.HasPrefix(param, "min:"):
			if min, err := strconv.Atoi(param[4:]); err == nil {
				minLength = min
			}
		case param == "no_uppercase":
			requireUppercase = false
		case param == "no_lowercase":
			requireLowercase = false
		case param == "no_numbers":
			requireNumbers = false
		case param == "no_symbols":
			requireSymbols = false
		}
	}

	if len(str) < minLength {
		return fmt.Errorf("the %s field must be at least %d characters", field, minLength)
	}

	if requireUppercase && !regexp.MustCompile(`[A-Z]`).MatchString(str) {
		return fmt.Errorf("the %s field must contain at least one uppercase letter", field)
	}

	if requireLowercase && !regexp.MustCompile(`[a-z]`).MatchString(str) {
		return fmt.Errorf("the %s field must contain at least one lowercase letter", field)
	}

	if requireNumbers && !regexp.MustCompile(`[0-9]`).MatchString(str) {
		return fmt.Errorf("the %s field must contain at least one number", field)
	}

	if requireSymbols && !regexp.MustCompile(`[^a-zA-Z0-9]`).MatchString(str) {
		return fmt.Errorf("the %s field must contain at least one symbol", field)
	}

	return nil
}

// validateMacAddress validates MAC address format
func (v *Validator) validateMacAddress(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)

	// MAC address patterns
	patterns := []string{
		`^([0-9A-Fa-f]{2}[:-]){5}([0-9A-Fa-f]{2})$`, // xx:xx:xx:xx:xx:xx or xx-xx-xx-xx-xx-xx
		`^([0-9A-Fa-f]{4}\.){2}([0-9A-Fa-f]{4})$`,   // xxxx.xxxx.xxxx
		`^([0-9A-Fa-f]{12})$`,                       // xxxxxxxxxxxx
	}

	for _, pattern := range patterns {
		if matched, _ := regexp.MatchString(pattern, str); matched {
			return nil
		}
	}

	return fmt.Errorf("the %s field must be a valid MAC address", field)
}

// validateMultipleOf validates that a field is a multiple of the given value
func (v *Validator) validateMultipleOf(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("the %s field validation requires a parameter", field)
	}

	multiple, err := strconv.ParseFloat(params[0], 64)
	if err != nil {
		return fmt.Errorf("invalid multiple_of parameter: %s", params[0])
	}

	var num float64
	switch v := value.(type) {
	case int:
		num = float64(v)
	case int64:
		num = float64(v)
	case float64:
		num = v
	case float32:
		num = float64(v)
	case string:
		if parsed, err := strconv.ParseFloat(v, 64); err == nil {
			num = parsed
		} else {
			return fmt.Errorf("the %s field must be numeric", field)
		}
	default:
		return fmt.Errorf("the %s field must be numeric", field)
	}

	if multiple == 0 {
		return fmt.Errorf("the %s field cannot be validated as multiple of zero", field)
	}

	if int(num*1000)%int(multiple*1000) != 0 {
		return fmt.Errorf("the %s field must be a multiple of %v", field, multiple)
	}

	return nil
}

// validateDecimal validates decimal format
func (v *Validator) validateDecimal(field string, value interface{}, params []string) error {
	str := fmt.Sprintf("%v", value)

	// Default decimal places
	minPlaces := 0
	maxPlaces := -1

	// Parse parameters
	if len(params) > 0 {
		if min, err := strconv.Atoi(params[0]); err == nil {
			minPlaces = min
		}
	}
	if len(params) > 1 {
		if max, err := strconv.Atoi(params[1]); err == nil {
			maxPlaces = max
		}
	}

	// Check if it's a valid decimal
	if _, err := strconv.ParseFloat(str, 64); err != nil {
		return fmt.Errorf("the %s field must be a valid decimal number", field)
	}

	// Check decimal places
	if strings.Contains(str, ".") {
		parts := strings.Split(str, ".")
		if len(parts) == 2 {
			decimalPlaces := len(parts[1])

			if decimalPlaces < minPlaces {
				return fmt.Errorf("the %s field must have at least %d decimal places", field, minPlaces)
			}

			if maxPlaces >= 0 && decimalPlaces > maxPlaces {
				return fmt.Errorf("the %s field must have at most %d decimal places", field, maxPlaces)
			}
		}
	} else if minPlaces > 0 {
		return fmt.Errorf("the %s field must have at least %d decimal places", field, minPlaces)
	}

	return nil
}

// validateAscii validates that a field contains only ASCII characters
func (v *Validator) validateAscii(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)

	for _, r := range str {
		if r > 127 {
			return fmt.Errorf("the %s field must contain only ASCII characters", field)
		}
	}

	return nil
}

// validateULID validates ULID format
func (v *Validator) validateULID(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)

	// ULID is 26 characters long, base32 encoded
	if len(str) != 26 {
		return fmt.Errorf("the %s field must be a valid ULID", field)
	}

	// Check if all characters are valid base32 (Crockford's Base32)
	validChars := "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	for _, r := range strings.ToUpper(str) {
		if !strings.ContainsRune(validChars, r) {
			return fmt.Errorf("the %s field must be a valid ULID", field)
		}
	}

	return nil
}

// validateLowercase validates that a field is lowercase
func (v *Validator) validateLowercase(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)

	if str != strings.ToLower(str) {
		return fmt.Errorf("the %s field must be lowercase", field)
	}

	return nil
}

// validateUppercase validates that a field is uppercase
func (v *Validator) validateUppercase(field string, value interface{}) error {
	str := fmt.Sprintf("%v", value)

	if str != strings.ToUpper(str) {
		return fmt.Errorf("the %s field must be uppercase", field)
	}

	return nil
}

// validateProhibited validates that a field is not present or empty
func (v *Validator) validateProhibited(field string, value interface{}) error {
	if !v.isEmpty(value) {
		return fmt.Errorf("the %s field is prohibited", field)
	}

	return nil
}

// validateProhibitedIf validates that a field is prohibited if another field equals a value
func (v *Validator) validateProhibitedIf(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("the %s field validation requires at least two parameters", field)
	}

	otherField := params[0]
	otherValue := params[1]

	if otherVal, exists := v.data[otherField]; exists {
		if fmt.Sprintf("%v", otherVal) == otherValue {
			if !v.isEmpty(value) {
				return fmt.Errorf("the %s field is prohibited when %s is %s", field, otherField, otherValue)
			}
		}
	}

	return nil
}

// validateProhibitedUnless validates that a field is prohibited unless another field equals a value
func (v *Validator) validateProhibitedUnless(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("the %s field validation requires at least two parameters", field)
	}

	otherField := params[0]
	otherValue := params[1]

	if otherVal, exists := v.data[otherField]; exists {
		if fmt.Sprintf("%v", otherVal) != otherValue {
			if !v.isEmpty(value) {
				return fmt.Errorf("the %s field is prohibited unless %s is %s", field, otherField, otherValue)
			}
		}
	} else {
		if !v.isEmpty(value) {
			return fmt.Errorf("the %s field is prohibited unless %s is %s", field, otherField, otherValue)
		}
	}

	return nil
}

// validateContains validates that a field contains a given substring
func (v *Validator) validateContains(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("the %s field validation requires at least one parameter", field)
	}

	str := fmt.Sprintf("%v", value)
	for _, substring := range params {
		if strings.Contains(str, substring) {
			return nil
		}
	}

	return fmt.Errorf("the %s field must contain one of: %s", field, strings.Join(params, ", "))
}

// validateDoesntStartWith validates that a field doesn't start with given values
func (v *Validator) validateDoesntStartWith(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("the %s field validation requires at least one parameter", field)
	}

	str := fmt.Sprintf("%v", value)
	for _, prefix := range params {
		if strings.HasPrefix(str, prefix) {
			return fmt.Errorf("the %s field must not start with %s", field, prefix)
		}
	}

	return nil
}

// validateDoesntEndWith validates that a field doesn't end with given values
func (v *Validator) validateDoesntEndWith(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("the %s field validation requires at least one parameter", field)
	}

	str := fmt.Sprintf("%v", value)
	for _, suffix := range params {
		if strings.HasSuffix(str, suffix) {
			return fmt.Errorf("the %s field must not end with %s", field, suffix)
		}
	}

	return nil
}

// validateExclude validates that a field should be excluded from validation
func (v *Validator) validateExclude(field string, value interface{}) error {
	// This rule is used to exclude fields from validation
	// In Laravel, this would remove the field from the validated data
	// For now, we'll just return nil as it's more of a data manipulation rule
	return nil
}

// validateExcludeIf validates that a field should be excluded if another field equals a value
func (v *Validator) validateExcludeIf(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("the %s field validation requires at least two parameters", field)
	}

	// Field should be excluded based on condition - in Laravel this removes it from validated data
	return nil
}

// validateExcludeUnless validates that a field should be excluded unless another field equals a value
func (v *Validator) validateExcludeUnless(field string, value interface{}, params []string) error {
	if len(params) < 2 {
		return fmt.Errorf("the %s field validation requires at least two parameters", field)
	}

	// Field should be excluded based on condition - in Laravel this removes it from validated data
	return nil
}

// validateExcludeWith validates that a field should be excluded if another field is present
func (v *Validator) validateExcludeWith(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("the %s field validation requires at least one parameter", field)
	}

	// Field should be excluded based on condition - in Laravel this removes it from validated data
	return nil
}

// validateExcludeWithout validates that a field should be excluded if another field is not present
func (v *Validator) validateExcludeWithout(field string, value interface{}, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("the %s field validation requires at least one parameter", field)
	}

	// Field should be excluded based on condition - in Laravel this removes it from validated data
	return nil
}

// ValidateMap validates a map of data against rules
func (v *Validator) ValidateMap(data map[string]interface{}, rules map[string]interface{}) map[string][]string {
	v.data = data
	v.errors = make(map[string][]string)

	// Convert rules to the expected format
	v.rules = make(map[string][]string)
	for field, rule := range rules {
		if ruleStr, ok := rule.(string); ok {
			v.rules[field] = strings.Split(ruleStr, "|")
		} else if ruleSlice, ok := rule.([]string); ok {
			v.rules[field] = ruleSlice
		}
	}

	// Validate
	v.Validate()
	return v.errors
}

// SetCustomMessages sets custom validation messages
func (v *Validator) SetCustomMessages(messages map[string]string) {
	if v.messages == nil {
		v.messages = make(map[string]string)
	}
	for key, message := range messages {
		v.messages[key] = message
	}
}

// SetCustomAttributes sets custom attribute names for fields
func (v *Validator) SetCustomAttributes(attributes map[string]string) {
	if v.attributes == nil {
		v.attributes = make(map[string]string)
	}
	for key, attribute := range attributes {
		v.attributes[key] = attribute
	}
}

// ValidateStruct validates a struct using reflection and validation tags
func (v *Validator) ValidateStruct(s interface{}) map[string][]string {
	// Use the existing validation engine
	response := ValidateStruct(s)
	return response.Errors
}
