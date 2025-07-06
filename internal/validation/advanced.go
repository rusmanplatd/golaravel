package validation

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// RuleComposer provides a fluent interface for building validation rules
type RuleComposer struct {
	rules []string
}

// NewRuleComposer creates a new rule composer
func NewRuleComposer() *RuleComposer {
	return &RuleComposer{
		rules: []string{},
	}
}

// Required adds the required rule
func (rc *RuleComposer) Required() *RuleComposer {
	rc.rules = append(rc.rules, "required")
	return rc
}

// String adds the string rule
func (rc *RuleComposer) String() *RuleComposer {
	rc.rules = append(rc.rules, "string")
	return rc
}

// Email adds the email rule
func (rc *RuleComposer) Email() *RuleComposer {
	rc.rules = append(rc.rules, "email")
	return rc
}

// Min adds the min rule
func (rc *RuleComposer) Min(value int) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("min:%d", value))
	return rc
}

// Max adds the max rule
func (rc *RuleComposer) Max(value int) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("max:%d", value))
	return rc
}

// Between adds the between rule
func (rc *RuleComposer) Between(min, max int) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("between:%d,%d", min, max))
	return rc
}

// In adds the in rule
func (rc *RuleComposer) In(values ...string) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("in:%s", strings.Join(values, ",")))
	return rc
}

// NotIn adds the not_in rule
func (rc *RuleComposer) NotIn(values ...string) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("not_in:%s", strings.Join(values, ",")))
	return rc
}

// Regex adds the regex rule
func (rc *RuleComposer) Regex(pattern string) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("regex:%s", pattern))
	return rc
}

// Unique adds the unique rule
func (rc *RuleComposer) Unique(table, column string) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("unique:%s,%s", table, column))
	return rc
}

// Exists adds the exists rule
func (rc *RuleComposer) Exists(table, column string) *RuleComposer {
	rc.rules = append(rc.rules, fmt.Sprintf("exists:%s,%s", table, column))
	return rc
}

// Phone adds the phone rule
func (rc *RuleComposer) Phone() *RuleComposer {
	rc.rules = append(rc.rules, "phone")
	return rc
}

// CreditCard adds the credit_card rule
func (rc *RuleComposer) CreditCard() *RuleComposer {
	rc.rules = append(rc.rules, "credit_card")
	return rc
}

// StrongPassword adds the strong_password rule
func (rc *RuleComposer) StrongPassword() *RuleComposer {
	rc.rules = append(rc.rules, "strong_password")
	return rc
}

// ULID adds the ulid rule
func (rc *RuleComposer) ULID() *RuleComposer {
	rc.rules = append(rc.rules, "ulid")
	return rc
}

// JSON adds the json rule
func (rc *RuleComposer) JSON() *RuleComposer {
	rc.rules = append(rc.rules, "json")
	return rc
}

// URL adds the url_extended rule
func (rc *RuleComposer) URL(strict ...bool) *RuleComposer {
	if len(strict) > 0 && strict[0] {
		rc.rules = append(rc.rules, "url_extended:strict")
	} else {
		rc.rules = append(rc.rules, "url_extended")
	}
	return rc
}

// Custom adds a custom rule
func (rc *RuleComposer) Custom(ruleName string, parameters ...string) *RuleComposer {
	if len(parameters) > 0 {
		rc.rules = append(rc.rules, fmt.Sprintf("%s:%s", ruleName, strings.Join(parameters, ",")))
	} else {
		rc.rules = append(rc.rules, ruleName)
	}
	return rc
}

// Build builds the rule string
func (rc *RuleComposer) Build() string {
	return strings.Join(rc.rules, "|")
}

// BuildArray builds the rule array
func (rc *RuleComposer) BuildArray() []string {
	return rc.rules
}

// ValidationExtension represents a validation extension
type ValidationExtension struct {
	name     string
	function func(interface{}, []string, map[string]interface{}) error
	message  string
}

// NewValidationExtension creates a new validation extension
func NewValidationExtension(name string, function func(interface{}, []string, map[string]interface{}) error, message string) *ValidationExtension {
	return &ValidationExtension{
		name:     name,
		function: function,
		message:  message,
	}
}

// Name returns the extension name
func (ve *ValidationExtension) Name() string {
	return ve.name
}

// Function returns the extension function
func (ve *ValidationExtension) Function() func(interface{}, []string, map[string]interface{}) error {
	return ve.function
}

// Message returns the extension message
func (ve *ValidationExtension) Message() string {
	return ve.message
}

// ValidationExtensions manages validation extensions
type ValidationExtensions struct {
	extensions map[string]*ValidationExtension
}

// NewValidationExtensions creates a new validation extensions manager
func NewValidationExtensions() *ValidationExtensions {
	ve := &ValidationExtensions{
		extensions: make(map[string]*ValidationExtension),
	}

	// Register built-in extensions
	ve.RegisterBuiltinExtensions()

	return ve
}

// Register registers a validation extension
func (ve *ValidationExtensions) Register(extension *ValidationExtension) {
	ve.extensions[extension.Name()] = extension
}

// Get gets a validation extension by name
func (ve *ValidationExtensions) Get(name string) (*ValidationExtension, bool) {
	extension, exists := ve.extensions[name]
	return extension, exists
}

// Has checks if a validation extension exists
func (ve *ValidationExtensions) Has(name string) bool {
	_, exists := ve.extensions[name]
	return exists
}

// All returns all validation extensions
func (ve *ValidationExtensions) All() map[string]*ValidationExtension {
	return ve.extensions
}

// RegisterBuiltinExtensions registers built-in validation extensions
func (ve *ValidationExtensions) RegisterBuiltinExtensions() {
	// Date format extension
	ve.Register(NewValidationExtension("date_format", func(value interface{}, params []string, data map[string]interface{}) error {
		if value == nil {
			return nil
		}

		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("date format validation requires a string value")
		}

		if len(params) == 0 {
			return fmt.Errorf("date format validation requires a format parameter")
		}

		format := params[0]
		// Convert PHP date format to Go time format
		goFormat := convertPHPDateFormat(format)

		_, err := time.Parse(goFormat, str)
		if err != nil {
			return fmt.Errorf("the field does not match the format %s", format)
		}

		return nil
	}, "The :attribute does not match the format :format."))

	// After date extension
	ve.Register(NewValidationExtension("after_date", func(value interface{}, params []string, data map[string]interface{}) error {
		if value == nil {
			return nil
		}

		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("after date validation requires a string value")
		}

		if len(params) == 0 {
			return fmt.Errorf("after date validation requires a date parameter")
		}

		date, err := time.Parse("2006-01-02", str)
		if err != nil {
			return fmt.Errorf("invalid date format")
		}

		afterDate, err := time.Parse("2006-01-02", params[0])
		if err != nil {
			return fmt.Errorf("invalid after date parameter")
		}

		if !date.After(afterDate) {
			return fmt.Errorf("the field must be a date after %s", params[0])
		}

		return nil
	}, "The :attribute must be a date after :date."))

	// Before date extension
	ve.Register(NewValidationExtension("before_date", func(value interface{}, params []string, data map[string]interface{}) error {
		if value == nil {
			return nil
		}

		str, ok := value.(string)
		if !ok {
			return fmt.Errorf("before date validation requires a string value")
		}

		if len(params) == 0 {
			return fmt.Errorf("before date validation requires a date parameter")
		}

		date, err := time.Parse("2006-01-02", str)
		if err != nil {
			return fmt.Errorf("invalid date format")
		}

		beforeDate, err := time.Parse("2006-01-02", params[0])
		if err != nil {
			return fmt.Errorf("invalid before date parameter")
		}

		if !date.Before(beforeDate) {
			return fmt.Errorf("the field must be a date before %s", params[0])
		}

		return nil
	}, "The :attribute must be a date before :date."))

	// Confirmed extension (password confirmation)
	ve.Register(NewValidationExtension("confirmed", func(value interface{}, params []string, data map[string]interface{}) error {
		if value == nil {
			return nil
		}

		// Get the confirmation field (field_confirmation)
		field := "confirmation" // This would need to be passed from context
		if len(params) > 0 {
			field = params[0] + "_confirmation"
		}

		confirmationValue, exists := data[field]
		if !exists {
			return fmt.Errorf("confirmation field is missing")
		}

		if value != confirmationValue {
			return fmt.Errorf("the field confirmation does not match")
		}

		return nil
	}, "The :attribute confirmation does not match."))

	// Decimal extension
	ve.Register(NewValidationExtension("decimal", func(value interface{}, params []string, data map[string]interface{}) error {
		if value == nil {
			return nil
		}

		str, ok := value.(string)
		if !ok {
			// Try to convert number to string
			str = fmt.Sprintf("%v", value)
		}

		// Check if it's a valid decimal
		_, err := strconv.ParseFloat(str, 64)
		if err != nil {
			return fmt.Errorf("the field must be a decimal number")
		}

		// Check decimal places if specified
		if len(params) > 0 {
			places, err := strconv.Atoi(params[0])
			if err != nil {
				return fmt.Errorf("invalid decimal places parameter")
			}

			parts := strings.Split(str, ".")
			if len(parts) > 1 && len(parts[1]) > places {
				return fmt.Errorf("the field may not have more than %d decimal places", places)
			}
		}

		return nil
	}, "The :attribute must be a decimal number."))

	// Multiple of extension
	ve.Register(NewValidationExtension("multiple_of", func(value interface{}, params []string, data map[string]interface{}) error {
		if value == nil {
			return nil
		}

		if len(params) == 0 {
			return fmt.Errorf("multiple of validation requires a number parameter")
		}

		var num float64
		var err error

		switch v := value.(type) {
		case float64:
			num = v
		case float32:
			num = float64(v)
		case int:
			num = float64(v)
		case string:
			num, err = strconv.ParseFloat(v, 64)
			if err != nil {
				return fmt.Errorf("the field must be a number")
			}
		default:
			return fmt.Errorf("the field must be a number")
		}

		multiple, err := strconv.ParseFloat(params[0], 64)
		if err != nil {
			return fmt.Errorf("invalid multiple parameter")
		}

		if multiple == 0 {
			return fmt.Errorf("multiple cannot be zero")
		}

		if int(num)%int(multiple) != 0 {
			return fmt.Errorf("the field must be a multiple of %s", params[0])
		}

		return nil
	}, "The :attribute must be a multiple of :value."))
}

// Global validation extensions instance
var globalValidationExtensions *ValidationExtensions

// init initializes the global validation extensions
func init() {
	globalValidationExtensions = NewValidationExtensions()
}

// RegisterValidationExtension registers a validation extension globally
func RegisterValidationExtension(extension *ValidationExtension) {
	globalValidationExtensions.Register(extension)
}

// GetValidationExtension gets a validation extension by name
func GetValidationExtension(name string) (*ValidationExtension, bool) {
	return globalValidationExtensions.Get(name)
}

// HasValidationExtension checks if a validation extension exists
func HasValidationExtension(name string) bool {
	return globalValidationExtensions.Has(name)
}

// ValidationFactory provides pre-configured validation rules for common scenarios
type ValidationFactory struct {
	presets map[string]map[string]interface{}
}

// NewValidationFactory creates a new validation factory
func NewValidationFactory() *ValidationFactory {
	vf := &ValidationFactory{
		presets: make(map[string]map[string]interface{}),
	}

	// Register built-in presets
	vf.RegisterBuiltinPresets()

	return vf
}

// RegisterPreset registers a validation preset
func (vf *ValidationFactory) RegisterPreset(name string, rules map[string]interface{}) {
	vf.presets[name] = rules
}

// GetPreset gets a validation preset by name
func (vf *ValidationFactory) GetPreset(name string) (map[string]interface{}, bool) {
	preset, exists := vf.presets[name]
	return preset, exists
}

// CreateValidator creates a validator with a preset
func (vf *ValidationFactory) CreateValidator(preset string) (*Validator, map[string]interface{}, error) {
	rules, exists := vf.GetPreset(preset)
	if !exists {
		return nil, nil, fmt.Errorf("validation preset '%s' not found", preset)
	}

	validator := NewValidator()
	return validator, rules, nil
}

// RegisterBuiltinPresets registers built-in validation presets
func (vf *ValidationFactory) RegisterBuiltinPresets() {
	// User registration preset
	vf.RegisterPreset("user_registration", map[string]interface{}{
		"name":                  "required|string|min:2|max:50",
		"email":                 "required|email|unique:users,email",
		"password":              "required|strong_password|min:8",
		"password_confirmation": "required|same:password",
		"phone":                 "sometimes|phone",
		"date_of_birth":         "sometimes|date|before:18 years ago",
		"terms_accepted":        "required|accepted",
	})

	// User login preset
	vf.RegisterPreset("user_login", map[string]interface{}{
		"email":    "required|email",
		"password": "required|string|min:1",
		"remember": "sometimes|boolean",
	})

	// Profile update preset
	vf.RegisterPreset("profile_update", map[string]interface{}{
		"name":          "sometimes|string|min:2|max:50",
		"email":         "sometimes|email|unique:users,email,{user_id}",
		"phone":         "sometimes|phone",
		"date_of_birth": "sometimes|date",
		"bio":           "sometimes|string|max:500",
		"avatar":        "sometimes|image|max:2048", // 2MB
	})

	// Password change preset
	vf.RegisterPreset("password_change", map[string]interface{}{
		"current_password":      "required|string",
		"password":              "required|strong_password|min:8|different:current_password",
		"password_confirmation": "required|same:password",
	})

	// Contact form preset
	vf.RegisterPreset("contact_form", map[string]interface{}{
		"name":    "required|string|min:2|max:50",
		"email":   "required|email",
		"subject": "required|string|min:5|max:100",
		"message": "required|string|min:10|max:1000",
	})

	// Product creation preset
	vf.RegisterPreset("product_create", map[string]interface{}{
		"name":        "required|string|min:2|max:100",
		"description": "required|string|min:10",
		"price":       "required|numeric|min:0",
		"category_id": "required|exists:categories,id",
		"sku":         "sometimes|string|unique:products,sku",
		"weight":      "sometimes|numeric|min:0",
		"dimensions":  "sometimes|string",
	})

	// Order creation preset
	vf.RegisterPreset("order_create", map[string]interface{}{
		"items":              "required|array|min:1",
		"items.*.product_id": "required|exists:products,id",
		"items.*.quantity":   "required|integer|min:1",
		"shipping_address":   "required|string|min:10",
		"billing_address":    "sometimes|string|min:10",
		"payment_method":     "required|in:credit_card,paypal,bank_transfer",
	})
}

// Global validation factory instance
var globalValidationFactory *ValidationFactory

// init initializes the global validation factory
func init() {
	globalValidationFactory = NewValidationFactory()
}

// RegisterValidationPreset registers a validation preset globally
func RegisterValidationPreset(name string, rules map[string]interface{}) {
	globalValidationFactory.RegisterPreset(name, rules)
}

// GetValidationPreset gets a validation preset by name
func GetValidationPreset(name string) (map[string]interface{}, bool) {
	return globalValidationFactory.GetPreset(name)
}

// CreateValidatorWithPreset creates a validator with a preset
func CreateValidatorWithPreset(preset string) (*Validator, map[string]interface{}, error) {
	return globalValidationFactory.CreateValidator(preset)
}

// ValidationMiddleware provides validation middleware for Gin
type ValidationMiddleware struct {
	validator *Validator
}

// NewValidationMiddleware creates a new validation middleware
func NewValidationMiddleware() *ValidationMiddleware {
	return &ValidationMiddleware{
		validator: NewValidator(),
	}
}

// ValidateRequest validates the request with given rules
func (vm *ValidationMiddleware) ValidateRequest(rules map[string]interface{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		data := make(map[string]interface{})

		// Extract data based on content type
		if strings.Contains(c.ContentType(), "application/json") {
			if err := c.ShouldBindJSON(&data); err != nil {
				c.JSON(400, gin.H{"error": "Invalid JSON format"})
				c.Abort()
				return
			}
		} else {
			// Form data
			c.Request.ParseForm()
			for key, values := range c.Request.Form {
				if len(values) > 0 {
					data[key] = values[0]
				}
			}

			// Query parameters
			for key, values := range c.Request.URL.Query() {
				if len(values) > 0 {
					data[key] = values[0]
				}
			}
		}

		// Validate
		errors := vm.validator.ValidateMap(data, rules)
		if len(errors) > 0 {
			c.JSON(422, gin.H{
				"message": "The given data was invalid.",
				"errors":  errors,
			})
			c.Abort()
			return
		}

		// Store validated data in context
		c.Set("validated_data", data)
		c.Next()
	}
}

// ValidateWithPreset validates the request with a preset
func (vm *ValidationMiddleware) ValidateWithPreset(preset string) gin.HandlerFunc {
	rules, exists := GetValidationPreset(preset)
	if !exists {
		panic(fmt.Sprintf("Validation preset '%s' not found", preset))
	}

	return vm.ValidateRequest(rules)
}

// Helper functions

// convertPHPDateFormat converts PHP date format to Go time format
func convertPHPDateFormat(phpFormat string) string {
	// Basic conversion map - can be extended
	replacements := map[string]string{
		"Y": "2006",
		"m": "01",
		"d": "02",
		"H": "15",
		"i": "04",
		"s": "05",
		"y": "06",
		"M": "Jan",
		"F": "January",
		"j": "2",
		"n": "1",
		"G": "15",
		"g": "3",
		"A": "PM",
		"a": "pm",
	}

	goFormat := phpFormat
	for php, goFmt := range replacements {
		goFormat = strings.ReplaceAll(goFormat, php, goFmt)
	}

	return goFormat
}

// GetValidatedData extracts validated data from Gin context
func GetValidatedData(c *gin.Context) (map[string]interface{}, bool) {
	data, exists := c.Get("validated_data")
	if !exists {
		return nil, false
	}

	validatedData, ok := data.(map[string]interface{})
	return validatedData, ok
}

// ValidateJSONData validates JSON data with rules (renamed to avoid conflict)
func ValidateJSONData(jsonData []byte, rules map[string]interface{}) map[string][]string {
	var data map[string]interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return map[string][]string{
			"json": {"Invalid JSON format"},
		}
	}

	// Convert rules to the format expected by the validator
	validationRules := make(map[string][]string)
	for field, rule := range rules {
		if ruleStr, ok := rule.(string); ok {
			validationRules[field] = strings.Split(ruleStr, "|")
		}
	}

	validator := Make(data, validationRules)
	validator.Validate()
	return validator.Errors()
}

// ValidateStructData validates a struct with validation tags (renamed to avoid conflict)
func ValidateStructData(s interface{}) map[string][]string {
	response := ValidateStruct(s)
	return response.Errors
}
