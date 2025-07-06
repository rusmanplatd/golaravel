package validation

import (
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
	validator *validator.Validate
	rules     map[string][]string
	messages  map[string]string
	data      map[string]interface{}
	errors    map[string][]string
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
		validator: validator.New(),
		rules:     make(map[string][]string),
		messages:  make(map[string]string),
		data:      make(map[string]interface{}),
		errors:    make(map[string][]string),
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

	// Handle nullable rule
	if ruleName == "nullable" && (value == nil || value == "") {
		return nil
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
	if customMessage, exists := v.messages[field+"."+rule]; exists {
		message = customMessage
	} else if customMessage, exists := v.messages[field]; exists {
		message = customMessage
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

// ValidateStruct validates a struct using struct tags
func ValidateStruct(s interface{}) error {
	v := NewValidator()
	return v.validator.Struct(s)
}

// ValidateVar validates a single variable
func ValidateVar(field interface{}, tag string) error {
	v := NewValidator()
	return v.validator.Var(field, tag)
}

// Quick validation functions

// Required checks if a value is required
func Required(value interface{}) error {
	v := NewValidator()
	return v.validateRule("field", value, "required", true)
}

// Email checks if a value is a valid email
func Email(value interface{}) error {
	v := NewValidator()
	return v.validateRule("field", value, "email", true)
}

// Min checks if a value meets minimum requirements
func Min(value interface{}, min string) error {
	v := NewValidator()
	return v.validateRule("field", value, "min:"+min, true)
}

// Max checks if a value meets maximum requirements
func Max(value interface{}, max string) error {
	v := NewValidator()
	return v.validateRule("field", value, "max:"+max, true)
}
