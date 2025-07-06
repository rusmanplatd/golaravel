package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Validator wraps the go-playground validator
type Validator struct {
	validator *validator.Validate
}

// ValidationError represents a validation error
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
	Tag     string `json:"tag"`
	Value   string `json:"value"`
}

// ValidationErrors is a slice of ValidationError
type ValidationErrors []ValidationError

// Error implements the error interface
func (v ValidationErrors) Error() string {
	var messages []string
	for _, err := range v {
		messages = append(messages, fmt.Sprintf("%s: %s", err.Field, err.Message))
	}
	return strings.Join(messages, ", ")
}

// NewValidator creates a new validator instance
func NewValidator() *Validator {
	v := &Validator{
		validator: validator.New(),
	}

	// Register custom validations
	v.registerCustomValidations()

	// Register custom tag name function
	v.validator.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	return v
}

// Validate validates a struct
func (v *Validator) Validate(data interface{}) error {
	if err := v.validator.Struct(data); err != nil {
		var validationErrors ValidationErrors
		
		if errs, ok := err.(validator.ValidationErrors); ok {
			for _, err := range errs {
				validationErrors = append(validationErrors, ValidationError{
					Field:   err.Field(),
					Message: v.getErrorMessage(err),
					Tag:     err.Tag(),
					Value:   fmt.Sprintf("%v", err.Value()),
				})
			}
		}
		
		return validationErrors
	}
	return nil
}

// ValidateVar validates a single variable
func (v *Validator) ValidateVar(field interface{}, tag string) error {
	return v.validator.Var(field, tag)
}

// RegisterValidation registers a custom validation function
func (v *Validator) RegisterValidation(tag string, fn validator.Func) error {
	return v.validator.RegisterValidation(tag, fn)
}

// getErrorMessage returns a human-readable error message
func (v *Validator) getErrorMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", err.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", err.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", err.Field(), err.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", err.Field(), err.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", err.Field(), err.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", err.Field(), err.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", err.Field(), err.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", err.Field(), err.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", err.Field(), err.Param())
	case "alpha":
		return fmt.Sprintf("%s must contain only alphabetic characters", err.Field())
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", err.Field())
	case "numeric":
		return fmt.Sprintf("%s must be a valid number", err.Field())
	case "url":
		return fmt.Sprintf("%s must be a valid URL", err.Field())
	case "uri":
		return fmt.Sprintf("%s must be a valid URI", err.Field())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", err.Field())
	case "ulid":
		return fmt.Sprintf("%s must be a valid ULID", err.Field())
	case "phone":
		return fmt.Sprintf("%s must be a valid phone number", err.Field())
	case "strong_password":
		return fmt.Sprintf("%s must contain at least 8 characters with uppercase, lowercase, number, and special character", err.Field())
	case "unique":
		return fmt.Sprintf("%s already exists", err.Field())
	case "exists":
		return fmt.Sprintf("%s does not exist", err.Field())
	default:
		return fmt.Sprintf("%s is invalid", err.Field())
	}
}

// registerCustomValidations registers custom validation rules
func (v *Validator) registerCustomValidations() {
	// ULID validation
	v.validator.RegisterValidation("ulid", func(fl validator.FieldLevel) bool {
		ulid := fl.Field().String()
		return len(ulid) == 26 && isValidULID(ulid)
	})

	// Phone number validation (simple)
	v.validator.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
		phone := fl.Field().String()
		return len(phone) >= 10 && len(phone) <= 15
	})

	// Strong password validation
	v.validator.RegisterValidation("strong_password", func(fl validator.FieldLevel) bool {
		password := fl.Field().String()
		return isStrongPassword(password)
	})

	// Unique validation (placeholder - would need database access)
	v.validator.RegisterValidation("unique", func(fl validator.FieldLevel) bool {
		// This would need to be implemented with database access
		// For now, always return true
		return true
	})

	// Exists validation (placeholder - would need database access)
	v.validator.RegisterValidation("exists", func(fl validator.FieldLevel) bool {
		// This would need to be implemented with database access
		// For now, always return true
		return true
	})
}

// isValidULID checks if a string is a valid ULID
func isValidULID(ulid string) bool {
	if len(ulid) != 26 {
		return false
	}
	
	// Check if all characters are valid base32 characters
	validChars := "0123456789ABCDEFGHJKMNPQRSTVWXYZ"
	for _, char := range ulid {
		if !strings.ContainsRune(validChars, char) {
			return false
		}
	}
	
	return true
}

// isStrongPassword checks if a password meets strong password requirements
func isStrongPassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	
	hasUpper := false
	hasLower := false
	hasNumber := false
	hasSpecial := false
	
	for _, char := range password {
		switch {
		case 'A' <= char && char <= 'Z':
			hasUpper = true
		case 'a' <= char && char <= 'z':
			hasLower = true
		case '0' <= char && char <= '9':
			hasNumber = true
		case strings.ContainsRune("!@#$%^&*()_+-=[]{}|;:,.<>?", char):
			hasSpecial = true
		}
	}
	
	return hasUpper && hasLower && hasNumber && hasSpecial
}

// ValidateStruct validates a struct and returns formatted errors
func ValidateStruct(data interface{}) map[string]string {
	validator := NewValidator()
	err := validator.Validate(data)
	
	if err != nil {
		errors := make(map[string]string)
		if validationErrors, ok := err.(ValidationErrors); ok {
			for _, validationError := range validationErrors {
				errors[validationError.Field] = validationError.Message
			}
		}
		return errors
	}
	
	return nil
}

// ValidateRequest validates a request struct from Gin context
func ValidateRequest(c interface{}, request interface{}) error {
	// This would be implemented to work with Gin context
	// For now, just validate the struct
	return NewValidator().Validate(request)
}

// BindAndValidate binds and validates a request
func BindAndValidate(c interface{}, request interface{}) error {
	// This would bind the request from Gin context and then validate
	// For now, just validate
	return NewValidator().Validate(request)
}

// InitValidator initializes the global validator for Gin
func InitValidator() {
	validator := NewValidator()
	
	// Replace Gin's validator with our custom one
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// Copy our custom validations to Gin's validator
		v.RegisterValidation("ulid", func(fl validator.FieldLevel) bool {
			ulid := fl.Field().String()
			return len(ulid) == 26 && isValidULID(ulid)
		})
		
		v.RegisterValidation("phone", func(fl validator.FieldLevel) bool {
			phone := fl.Field().String()
			return len(phone) >= 10 && len(phone) <= 15
		})
		
		v.RegisterValidation("strong_password", func(fl validator.FieldLevel) bool {
			password := fl.Field().String()
			return isStrongPassword(password)
		})
		
		// Register tag name function
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})
	}
}

// GetValidationErrors extracts validation errors from Gin binding errors
func GetValidationErrors(err error) map[string]string {
	errors := make(map[string]string)
	
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, err := range validationErrors {
			errors[err.Field()] = getFieldErrorMessage(err)
		}
	}
	
	return errors
}

// getFieldErrorMessage returns a human-readable error message for a field error
func getFieldErrorMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", err.Field())
	case "email":
		return fmt.Sprintf("%s must be a valid email address", err.Field())
	case "min":
		return fmt.Sprintf("%s must be at least %s characters long", err.Field(), err.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s characters long", err.Field(), err.Param())
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters long", err.Field(), err.Param())
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", err.Field(), err.Param())
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", err.Field(), err.Param())
	case "lt":
		return fmt.Sprintf("%s must be less than %s", err.Field(), err.Param())
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", err.Field(), err.Param())
	case "alpha":
		return fmt.Sprintf("%s must contain only alphabetic characters", err.Field())
	case "alphanum":
		return fmt.Sprintf("%s must contain only alphanumeric characters", err.Field())
	case "numeric":
		return fmt.Sprintf("%s must be a valid number", err.Field())
	case "url":
		return fmt.Sprintf("%s must be a valid URL", err.Field())
	case "uri":
		return fmt.Sprintf("%s must be a valid URI", err.Field())
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", err.Field())
	case "ulid":
		return fmt.Sprintf("%s must be a valid ULID", err.Field())
	case "phone":
		return fmt.Sprintf("%s must be a valid phone number", err.Field())
	case "strong_password":
		return fmt.Sprintf("%s must contain at least 8 characters with uppercase, lowercase, number, and special character", err.Field())
	default:
		return fmt.Sprintf("%s is invalid", err.Field())
	}
} 