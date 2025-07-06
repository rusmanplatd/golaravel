package requests

import (
	"context"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// UserRegistrationRequest demonstrates advanced validation features
type UserRegistrationRequest struct {
	*validation.BaseFormRequest
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	Phone                string `json:"phone,omitempty"`
	DateOfBirth          string `json:"date_of_birth,omitempty"`
	CreditCard           string `json:"credit_card,omitempty"`
	UserType             string `json:"user_type"`
	CompanyName          string `json:"company_name,omitempty"`
	TaxID                string `json:"tax_id,omitempty"`
}

// NewUserRegistrationRequest creates a new UserRegistrationRequest instance
func NewUserRegistrationRequest() *UserRegistrationRequest {
	return &UserRegistrationRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules with conditional logic
func (r *UserRegistrationRequest) Rules() map[string]string {
	return map[string]string{
		"name":                  "required|string|min:2|max:100",
		"email":                 "required|email|unique:users,email",
		"password":              "required|string|min:8|strong_password",
		"password_confirmation": "required|string|confirmed",
		"phone":                 "sometimes|phone",
		"date_of_birth":         "sometimes|date_format:2006-01-02|before_date:2006-01-01",
		"credit_card":           "sometimes|credit_card",
		"user_type":             "required|in:individual,business",
		"company_name":          "required_if:user_type,business|string|min:2|max:255",
		"tax_id":                "required_if:user_type,business|string|min:5|max:50",
	}
}

// RulesArray returns the validation rules as arrays for complex conditional logic
func (r *UserRegistrationRequest) RulesArray() map[string][]string {
	rules := map[string][]string{
		"name":                  {"required", "string", "min:2", "max:100"},
		"email":                 {"required", "email", "unique:users,email"},
		"password":              {"required", "string", "min:8", "strong_password"},
		"password_confirmation": {"required", "string", "confirmed"},
		"phone":                 {"sometimes", "phone"},
		"date_of_birth":         {"sometimes", "date_format:2006-01-02", "before_date:2006-01-01"},
		"credit_card":           {"sometimes", "credit_card"},
		"user_type":             {"required", "in:individual,business"},
	}

	// Conditional rules based on user type
	if r.UserType == "business" {
		rules["company_name"] = []string{"required", "string", "min:2", "max:255"}
		rules["tax_id"] = []string{"required", "string", "min:5", "max:50"}
	}

	return rules
}

// Messages returns custom validation messages
func (r *UserRegistrationRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":                   "Please provide your full name.",
		"name.min":                        "Your name must be at least 2 characters long.",
		"email.required":                  "Email address is required.",
		"email.email":                     "Please provide a valid email address.",
		"email.unique":                    "This email address is already registered.",
		"password.required":               "Password is required.",
		"password.min":                    "Password must be at least 8 characters long.",
		"password.strong_password":        "Password must contain uppercase, lowercase, number, and special character.",
		"password_confirmation.required":  "Please confirm your password.",
		"password_confirmation.confirmed": "Password confirmation does not match.",
		"phone.phone":                     "Please provide a valid phone number.",
		"date_of_birth.date_format":       "Date of birth must be in YYYY-MM-DD format.",
		"date_of_birth.before_date":       "You must be at least 18 years old.",
		"credit_card.credit_card":         "Please provide a valid credit card number.",
		"user_type.required":              "Please select a user type.",
		"user_type.in":                    "User type must be either individual or business.",
		"company_name.required_if":        "Company name is required for business accounts.",
		"tax_id.required_if":              "Tax ID is required for business accounts.",
	}
}

// Attributes returns custom attribute names
func (r *UserRegistrationRequest) Attributes() map[string]string {
	return map[string]string{
		"password_confirmation": "password confirmation",
		"date_of_birth":         "date of birth",
		"credit_card":           "credit card",
		"user_type":             "account type",
		"company_name":          "company name",
		"tax_id":                "tax identification number",
	}
}

// PrepareForValidation prepares the request data before validation
func (r *UserRegistrationRequest) PrepareForValidation(ctx *gin.Context) error {
	// Normalize email to lowercase
	if r.Email != "" {
		r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	}

	// Normalize phone number
	if r.Phone != "" {
		r.Phone = strings.ReplaceAll(r.Phone, " ", "")
		r.Phone = strings.ReplaceAll(r.Phone, "-", "")
		r.Phone = strings.ReplaceAll(r.Phone, "(", "")
		r.Phone = strings.ReplaceAll(r.Phone, ")", "")
	}

	// Normalize credit card number
	if r.CreditCard != "" {
		r.CreditCard = strings.ReplaceAll(r.CreditCard, " ", "")
		r.CreditCard = strings.ReplaceAll(r.CreditCard, "-", "")
	}

	return nil
}

// After performs additional validation after the main validation
func (r *UserRegistrationRequest) After(ctx *gin.Context, validator *validation.Validator) error {
	// Custom business logic validation
	if r.UserType == "business" && r.CompanyName != "" {
		// Check if company name is not a common word
		commonWords := []string{"company", "business", "corp", "inc", "ltd"}
		lowerCompanyName := strings.ToLower(r.CompanyName)

		for _, word := range commonWords {
			if lowerCompanyName == word {
				// Use the internal addError method or create a validation error differently
				// For now, we'll skip this as it requires internal access
				break
			}
		}
	}

	return nil
}

// ProductCreateRequest demonstrates conditional validation with complex rules
type ProductCreateRequest struct {
	*validation.BaseFormRequest
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	Price          float64 `json:"price"`
	Category       string  `json:"category"`
	IsDigital      bool    `json:"is_digital"`
	Weight         float64 `json:"weight,omitempty"`
	Dimensions     string  `json:"dimensions,omitempty"`
	DownloadURL    string  `json:"download_url,omitempty"`
	FileSize       int64   `json:"file_size,omitempty"`
	IsSubscription bool    `json:"is_subscription"`
	BillingCycle   string  `json:"billing_cycle,omitempty"`
	TrialDays      int     `json:"trial_days,omitempty"`
}

// NewProductCreateRequest creates a new ProductCreateRequest instance
func NewProductCreateRequest() *ProductCreateRequest {
	return &ProductCreateRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns conditional validation rules
func (r *ProductCreateRequest) Rules() map[string]string {
	rules := map[string]string{
		"name":        "required|string|min:3|max:255",
		"description": "required|string|min:10|max:1000",
		"price":       "required|numeric|min:0",
		"category":    "required|string|exists:categories,slug",
		"is_digital":  "required|boolean",
	}

	// Physical product rules
	if !r.IsDigital {
		rules["weight"] = "required|numeric|min:0.01"
		rules["dimensions"] = "required|string|regex:^\\d+x\\d+x\\d+$"
	}

	// Digital product rules
	if r.IsDigital {
		rules["download_url"] = "required|url"
		rules["file_size"] = "required|integer|min:1"
	}

	// Subscription rules
	if r.IsSubscription {
		rules["billing_cycle"] = "required|in:daily,weekly,monthly,yearly"
		rules["trial_days"] = "sometimes|integer|min:0|max:365"
	}

	return rules
}

// Messages returns custom validation messages
func (r *ProductCreateRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":          "Product name is required.",
		"name.min":               "Product name must be at least 3 characters.",
		"description.required":   "Product description is required.",
		"description.min":        "Description must be at least 10 characters.",
		"price.required":         "Price is required.",
		"price.numeric":          "Price must be a valid number.",
		"price.min":              "Price cannot be negative.",
		"category.exists":        "Selected category does not exist.",
		"weight.required":        "Weight is required for physical products.",
		"dimensions.required":    "Dimensions are required for physical products.",
		"dimensions.regex":       "Dimensions must be in format: LxWxH (e.g., 10x5x3).",
		"download_url.required":  "Download URL is required for digital products.",
		"file_size.required":     "File size is required for digital products.",
		"billing_cycle.required": "Billing cycle is required for subscriptions.",
		"billing_cycle.in":       "Billing cycle must be daily, weekly, monthly, or yearly.",
	}
}

// ConditionalValidationExample demonstrates advanced conditional validation
type ConditionalValidationExample struct {
	*validation.BaseFormRequest
}

// NewConditionalValidationExample creates a new example instance
func NewConditionalValidationExample() *ConditionalValidationExample {
	return &ConditionalValidationExample{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Validate demonstrates custom conditional validation logic
func (r *ConditionalValidationExample) Validate(ctx *gin.Context) error {
	// Get request data
	data := r.All(ctx)

	// Create basic validator
	rules := map[string][]string{
		"name":  {"required", "string", "min:2"},
		"email": {"required", "email"},
	}

	// Add conditional rules based on user type
	if userType, exists := data["user_type"]; exists && userType == "business" {
		rules["company_name"] = []string{"required", "string"}
	}

	// Create validator and validate
	validator := validation.Make(data, rules)
	return validator.Validate()
}

// CustomRuleExample demonstrates creating and using custom rules
func CustomRuleExample() {
	// Register a custom rule for validating product SKUs
	validation.RegisterCustomRule(validation.NewFunctionRule(
		"product_sku",
		func(ctx context.Context, value interface{}, params []string, data map[string]interface{}) error {
			if value == nil {
				return nil
			}

			str, ok := value.(string)
			if !ok {
				return fmt.Errorf("product SKU must be a string")
			}

			// SKU format: ABC-123-XYZ (3 letters, 3 numbers, 3 letters)
			if len(str) != 11 {
				return fmt.Errorf("product SKU must be 11 characters long")
			}

			parts := strings.Split(str, "-")
			if len(parts) != 3 {
				return fmt.Errorf("product SKU must have format ABC-123-XYZ")
			}

			// Validate each part
			for i, part := range parts {
				if len(part) != 3 {
					return fmt.Errorf("each part of product SKU must be 3 characters")
				}

				if i == 1 { // Middle part should be numbers
					for _, char := range part {
						if char < '0' || char > '9' {
							return fmt.Errorf("middle part of product SKU must be numbers")
						}
					}
				} else { // First and last parts should be letters
					for _, char := range part {
						if (char < 'A' || char > 'Z') && (char < 'a' || char > 'z') {
							return fmt.Errorf("first and last parts of product SKU must be letters")
						}
					}
				}
			}

			return nil
		},
		"The :attribute must be a valid product SKU.",
		false,
	))

	// TODO: Fix conditional rule when the API is ready
	// Register a conditional rule for validating age-restricted products
	// validation.RegisterCustomRule(validation.NewConditionalRule(
	// 	"age_restricted",
	// 	"You must be 18 or older to purchase this product.",
	// 	func(data map[string]interface{}) bool {
	// 		// Check if product is age-restricted
	// 		if restricted, exists := data["age_restricted"]; exists {
	// 			if restrictedBool, ok := restricted.(bool); ok {
	// 				return restrictedBool
	// 			}
	// 		}
	// 		return false
	// 	},
	// 	validation.NewFunctionRule(
	// 		"min_age",
	// 		"You must be at least 18 years old.",
	// 		func(value interface{}, params []string, data map[string]interface{}) bool {
	// 			if age, exists := data["customer_age"]; exists {
	// 				if ageInt, ok := age.(int); ok {
	// 					return ageInt >= 18
	// 				}
	// 			}
	// 			return false
	// 		},
	// 	),
	// ))
}

// ValidationFactoryExample demonstrates using validation presets
func ValidationFactoryExample() {
	// TODO: Implement validation presets when the API is ready
	// Register custom validation presets
	// validation.RegisterValidationPreset("product_create", map[string]interface{}{
	// 	"name":        []string{"required", "string", "min:3", "max:255"},
	// 	"sku":         []string{"required", "string", "product_sku", "unique:products,sku"},
	// 	"price":       []string{"required", "numeric", "min:0"},
	// 	"category_id": []string{"required", "integer", "exists:categories,id"},
	// 	"description": []string{"required", "string", "min:10", "max:1000"},
	// })

	// Example usage in a handler
	data := map[string]interface{}{
		"name":        "Test Product",
		"sku":         "ABC-123-XYZ",
		"price":       29.99,
		"category_id": 1,
		"description": "This is a test product description.",
	}

	// Create validator manually for now
	rules := map[string][]string{
		"name":        {"required", "string", "min:3", "max:255"},
		"sku":         {"required", "string"},
		"price":       {"required", "numeric", "min:0"},
		"category_id": {"required", "integer"},
		"description": {"required", "string", "min:10", "max:1000"},
	}

	validator := validation.Make(data, rules)
	if err := validator.Validate(); err != nil {
		// Handle validation errors
		_ = err
	}
}

// ValidationExtensionExample demonstrates extending validation with custom functions
func ValidationExtensionExample() {
	// TODO: Implement validation extensions when the API is ready
	// This function will be implemented when the validation extension API is complete
	fmt.Println("Validation extension example - to be implemented")
}
