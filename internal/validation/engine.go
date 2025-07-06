package validation

import (
	"fmt"
	"reflect"
	"strings"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// ValidationEngine represents the main validation engine
type ValidationEngine struct {
	ruleRegistry    *RuleRegistry
	messageRegistry *MessageRegistry
	logger          logger.Logger
	mu              sync.RWMutex
}

// MessageRegistry manages custom validation messages
type MessageRegistry struct {
	messages map[string]string
	mu       sync.RWMutex
}

// ValidationRequest represents a validation request
type ValidationRequest struct {
	Data       map[string]interface{}
	Rules      map[string][]RuleDefinition
	Messages   map[string]string
	Attributes map[string]string
}

// RuleDefinition represents a parsed validation rule
type RuleDefinition struct {
	Name       string
	Parameters []string
	Rule       ValidationRule
}

// ValidationResponse represents the validation result
type ValidationResponse struct {
	Valid      bool
	Errors     map[string][]string
	FirstError string
}

// ValidationContext provides context for validation
type ValidationContext struct {
	Field      string
	Value      interface{}
	Data       map[string]interface{}
	Rules      []RuleDefinition
	Messages   map[string]string
	Attributes map[string]string
}

// RuleParser parses validation rule strings
type RuleParser struct {
	registry *RuleRegistry
}

// NewValidationEngine creates a new validation engine
func NewValidationEngine(logger logger.Logger) *ValidationEngine {
	return &ValidationEngine{
		ruleRegistry:    NewRuleRegistry(logger),
		messageRegistry: NewMessageRegistry(),
		logger:          logger,
	}
}

// NewMessageRegistry creates a new message registry
func NewMessageRegistry() *MessageRegistry {
	return &MessageRegistry{
		messages: make(map[string]string),
	}
}

// NewRuleParser creates a new rule parser
func NewRuleParser(registry *RuleRegistry) *RuleParser {
	return &RuleParser{
		registry: registry,
	}
}

// Validate validates data against rules
func (ve *ValidationEngine) Validate(request ValidationRequest) ValidationResponse {
	ve.mu.RLock()
	defer ve.mu.RUnlock()

	errors := make(map[string][]string)

	for field, ruleStrings := range request.Rules {
		value, exists := request.Data[field]
		if !exists {
			value = nil
		}

		// Parse rules if they're strings
		var rules []RuleDefinition
		if len(ruleStrings) > 0 {
			rules = ruleStrings
		}

		// Validate field
		context := ValidationContext{
			Field:      field,
			Value:      value,
			Data:       request.Data,
			Rules:      rules,
			Messages:   request.Messages,
			Attributes: request.Attributes,
		}

		fieldErrors := ve.validateField(context)
		if len(fieldErrors) > 0 {
			errors[field] = fieldErrors
		}
	}

	response := ValidationResponse{
		Valid:  len(errors) == 0,
		Errors: errors,
	}

	// Set first error
	if !response.Valid {
		for _, fieldErrors := range errors {
			if len(fieldErrors) > 0 {
				response.FirstError = fieldErrors[0]
				break
			}
		}
	}

	return response
}

// validateField validates a single field
func (ve *ValidationEngine) validateField(context ValidationContext) []string {
	var errors []string

	for _, rule := range context.Rules {
		result := rule.Rule.Validate(context.Value, rule.Parameters, context.Data)
		if !result.Valid {
			message := ve.formatMessage(context, rule, result)
			errors = append(errors, message)

			// Stop on first error for certain rules
			if rule.Name == "required" {
				break
			}
		}
	}

	return errors
}

// formatMessage formats validation error message
func (ve *ValidationEngine) formatMessage(context ValidationContext, rule RuleDefinition, result ValidationResult) string {
	// Check for custom message
	messageKey := fmt.Sprintf("%s.%s", context.Field, rule.Name)
	if customMessage, exists := context.Messages[messageKey]; exists {
		return ve.replaceMessagePlaceholders(customMessage, context, rule)
	}

	// Check for global custom message
	if customMessage, exists := context.Messages[rule.Name]; exists {
		return ve.replaceMessagePlaceholders(customMessage, context, rule)
	}

	// Check message registry
	if message := ve.messageRegistry.Get(messageKey); message != "" {
		return ve.replaceMessagePlaceholders(message, context, rule)
	}

	// Use rule's default message
	message := result.Message
	if message == "" {
		message = rule.Rule.GetMessage()
	}

	return ve.replaceMessagePlaceholders(message, context, rule)
}

// replaceMessagePlaceholders replaces placeholders in validation messages
func (ve *ValidationEngine) replaceMessagePlaceholders(message string, context ValidationContext, rule RuleDefinition) string {
	// Replace field name
	fieldName := context.Field
	if displayName, exists := context.Attributes[context.Field]; exists {
		fieldName = displayName
	}

	message = strings.ReplaceAll(message, ":field", fieldName)
	message = strings.ReplaceAll(message, ":attribute", fieldName)

	// Replace parameters
	for i, param := range rule.Parameters {
		placeholder := fmt.Sprintf(":param%d", i)
		message = strings.ReplaceAll(message, placeholder, param)
	}

	// Replace common placeholders
	if len(rule.Parameters) > 0 {
		message = strings.ReplaceAll(message, ":value", rule.Parameters[0])
		message = strings.ReplaceAll(message, ":min", rule.Parameters[0])
		message = strings.ReplaceAll(message, ":max", rule.Parameters[0])
	}

	// Replace value
	if context.Value != nil {
		message = strings.ReplaceAll(message, ":input", fmt.Sprintf("%v", context.Value))
	}

	return message
}

// ParseRules parses validation rule strings
func (rp *RuleParser) ParseRules(ruleStrings []string) ([]RuleDefinition, error) {
	var rules []RuleDefinition

	for _, ruleString := range ruleStrings {
		parsedRules, err := rp.parseRuleString(ruleString)
		if err != nil {
			return nil, err
		}
		rules = append(rules, parsedRules...)
	}

	return rules, nil
}

// parseRuleString parses a single rule string
func (rp *RuleParser) parseRuleString(ruleString string) ([]RuleDefinition, error) {
	var rules []RuleDefinition

	// Split by pipe for multiple rules
	ruleParts := strings.Split(ruleString, "|")

	for _, part := range ruleParts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Parse rule name and parameters
		ruleName, parameters := rp.parseRuleNameAndParameters(part)

		// Get rule from registry
		rule, exists := rp.registry.Get(ruleName)
		if !exists {
			return nil, fmt.Errorf("unknown validation rule: %s", ruleName)
		}

		rules = append(rules, RuleDefinition{
			Name:       ruleName,
			Parameters: parameters,
			Rule:       rule,
		})
	}

	return rules, nil
}

// parseRuleNameAndParameters parses rule name and parameters
func (rp *RuleParser) parseRuleNameAndParameters(ruleString string) (string, []string) {
	// Check if rule has parameters
	if !strings.Contains(ruleString, ":") {
		return ruleString, []string{}
	}

	parts := strings.SplitN(ruleString, ":", 2)
	ruleName := parts[0]
	paramString := parts[1]

	// Parse parameters
	parameters := strings.Split(paramString, ",")
	for i, param := range parameters {
		parameters[i] = strings.TrimSpace(param)
	}

	return ruleName, parameters
}

// MessageRegistry methods

// Set sets a custom validation message
func (mr *MessageRegistry) Set(key, message string) {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	mr.messages[key] = message
}

// Get gets a custom validation message
func (mr *MessageRegistry) Get(key string) string {
	mr.mu.RLock()
	defer mr.mu.RUnlock()
	return mr.messages[key]
}

// SetMany sets multiple custom validation messages
func (mr *MessageRegistry) SetMany(messages map[string]string) {
	mr.mu.Lock()
	defer mr.mu.Unlock()
	for key, message := range messages {
		mr.messages[key] = message
	}
}

// ValidationEngine methods for rule and message management

// RegisterRule registers a validation rule
func (ve *ValidationEngine) RegisterRule(rule ValidationRule) {
	ve.ruleRegistry.Register(rule)
}

// RegisterCustomRule registers a custom validation rule
func (ve *ValidationEngine) RegisterCustomRule(name, message string, validator func(interface{}, []string, map[string]interface{}) bool) {
	ve.ruleRegistry.RegisterCustom(name, message, validator)
}

// SetMessage sets a custom validation message
func (ve *ValidationEngine) SetMessage(key, message string) {
	ve.messageRegistry.Set(key, message)
}

// SetMessages sets multiple custom validation messages
func (ve *ValidationEngine) SetMessages(messages map[string]string) {
	ve.messageRegistry.SetMany(messages)
}

// ValidateStruct validates a struct using struct tags
func (ve *ValidationEngine) ValidateStruct(s interface{}) ValidationResponse {
	return ve.ValidateStructWithMessages(s, nil)
}

// ValidateStructWithMessages validates a struct with custom messages
func (ve *ValidationEngine) ValidateStructWithMessages(s interface{}, messages map[string]string) ValidationResponse {
	data := ve.structToMap(s)
	rules := ve.extractRulesFromStruct(s)

	request := ValidationRequest{
		Data:     data,
		Rules:    rules,
		Messages: messages,
	}

	return ve.Validate(request)
}

// structToMap converts a struct to a map
func (ve *ValidationEngine) structToMap(s interface{}) map[string]interface{} {
	data := make(map[string]interface{})

	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return data
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Skip unexported fields
		if !value.CanInterface() {
			continue
		}

		// Get field name from json tag or use field name
		fieldName := field.Name
		if jsonTag := field.Tag.Get("json"); jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" && parts[0] != "-" {
				fieldName = parts[0]
			}
		}

		data[fieldName] = value.Interface()
	}

	return data
}

// extractRulesFromStruct extracts validation rules from struct tags
func (ve *ValidationEngine) extractRulesFromStruct(s interface{}) map[string][]RuleDefinition {
	rules := make(map[string][]RuleDefinition)
	parser := NewRuleParser(ve.ruleRegistry)

	v := reflect.ValueOf(s)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return rules
	}

	t := v.Type()
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Get field name from json tag or use field name
		fieldName := field.Name
		if jsonTag := field.Tag.Get("json"); jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" && parts[0] != "-" {
				fieldName = parts[0]
			}
		}

		// Get validation rules from validate tag
		if validateTag := field.Tag.Get("validate"); validateTag != "" {
			parsedRules, err := parser.parseRuleString(validateTag)
			if err != nil {
				ve.logger.Error("Failed to parse validation rules",
					logger.String("field", fieldName),
					logger.String("rules", validateTag),
					logger.Any("error", err))
				continue
			}
			rules[fieldName] = parsedRules
		}
	}

	return rules
}

// Convenience methods

// ValidateField validates a single field
func (ve *ValidationEngine) ValidateField(field string, value interface{}, rules string, data map[string]interface{}) ValidationResponse {
	if data == nil {
		data = make(map[string]interface{})
	}
	data[field] = value

	parser := NewRuleParser(ve.ruleRegistry)
	parsedRules, err := parser.parseRuleString(rules)
	if err != nil {
		return ValidationResponse{
			Valid:      false,
			Errors:     map[string][]string{field: {err.Error()}},
			FirstError: err.Error(),
		}
	}

	request := ValidationRequest{
		Data:  data,
		Rules: map[string][]RuleDefinition{field: parsedRules},
	}

	return ve.Validate(request)
}

// ValidateValue validates a single value
func (ve *ValidationEngine) ValidateValue(value interface{}, rules string) ValidationResponse {
	return ve.ValidateField("value", value, rules, nil)
}

// Quick validation functions

// Required validates that a value is not empty
func (ve *ValidationEngine) Required(value interface{}) bool {
	rule := &RequiredRule{}
	result := rule.Validate(value, []string{}, nil)
	return result.Valid
}

// Email validates email format
func (ve *ValidationEngine) Email(value interface{}) bool {
	rule := &EmailRule{}
	result := rule.Validate(value, []string{}, nil)
	return result.Valid
}

// Min validates minimum value/length
func (ve *ValidationEngine) Min(value interface{}, min string) bool {
	rule := &MinRule{}
	result := rule.Validate(value, []string{min}, nil)
	return result.Valid
}

// Max validates maximum value/length
func (ve *ValidationEngine) Max(value interface{}, max string) bool {
	rule := &MaxRule{}
	result := rule.Validate(value, []string{max}, nil)
	return result.Valid
}

// In validates value is in a list
func (ve *ValidationEngine) In(value interface{}, options ...string) bool {
	rule := &InRule{}
	result := rule.Validate(value, options, nil)
	return result.Valid
}

// Regex validates against a regular expression
func (ve *ValidationEngine) Regex(value interface{}, pattern string) bool {
	rule := &RegexRule{}
	result := rule.Validate(value, []string{pattern}, nil)
	return result.Valid
}

// Date validates date format
func (ve *ValidationEngine) Date(value interface{}) bool {
	rule := &DateRule{}
	result := rule.Validate(value, []string{}, nil)
	return result.Valid
}

// Global validation engine instance
var defaultEngine *ValidationEngine

// GetDefaultEngine returns the default validation engine
func GetDefaultEngine() *ValidationEngine {
	if defaultEngine == nil {
		// Create a basic logger config
		config := &logger.Config{
			Level:       logger.InfoLevel,
			Environment: "development",
			Channels:    make(map[string]logger.ChannelConfig),
		}
		loggerInstance, _ := logger.NewLogger(config)
		defaultEngine = NewValidationEngine(loggerInstance)
	}
	return defaultEngine
}

// Global convenience functions

// Validate validates data using the default engine
func Validate(data map[string]interface{}, rules map[string]string) ValidationResponse {
	engine := GetDefaultEngine()
	parser := NewRuleParser(engine.ruleRegistry)

	parsedRules := make(map[string][]RuleDefinition)
	for field, ruleString := range rules {
		parsed, err := parser.parseRuleString(ruleString)
		if err != nil {
			return ValidationResponse{
				Valid:      false,
				Errors:     map[string][]string{field: {err.Error()}},
				FirstError: err.Error(),
			}
		}
		parsedRules[field] = parsed
	}

	request := ValidationRequest{
		Data:  data,
		Rules: parsedRules,
	}

	return engine.Validate(request)
}

// ValidateStruct validates a struct using the default engine
func ValidateStruct(s interface{}) ValidationResponse {
	return GetDefaultEngine().ValidateStruct(s)
}

// ValidateField validates a single field using the default engine
func ValidateField(field string, value interface{}, rules string) ValidationResponse {
	return GetDefaultEngine().ValidateField(field, value, rules, nil)
}

// ValidateValue validates a single value using the default engine
func ValidateValue(value interface{}, rules string) ValidationResponse {
	return GetDefaultEngine().ValidateValue(value, rules)
}

// Quick validation functions using default engine

// Required validates that a value is not empty
func Required(value interface{}) bool {
	return GetDefaultEngine().Required(value)
}

// Email validates email format
func Email(value interface{}) bool {
	return GetDefaultEngine().Email(value)
}

// Min validates minimum value/length
func Min(value interface{}, min string) bool {
	return GetDefaultEngine().Min(value, min)
}

// Max validates maximum value/length
func Max(value interface{}, max string) bool {
	return GetDefaultEngine().Max(value, max)
}

// In validates value is in a list
func In(value interface{}, options ...string) bool {
	return GetDefaultEngine().In(value, options...)
}

// Regex validates against a regular expression
func Regex(value interface{}, pattern string) bool {
	return GetDefaultEngine().Regex(value, pattern)
}

// Date validates date format
func Date(value interface{}) bool {
	return GetDefaultEngine().Date(value)
}
