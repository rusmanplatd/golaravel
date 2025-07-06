package examples

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// ExampleUser represents a user for validation examples
type ExampleUser struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Password    string   `json:"password"`
	Age         int      `json:"age"`
	PhoneNumber string   `json:"phone_number"`
	CreditCard  string   `json:"credit_card"`
	Website     string   `json:"website"`
	Roles       []string `json:"roles"`
	Permissions []string `json:"permissions"`
}

// GetID returns the user ID
func (u *ExampleUser) GetID() string {
	return u.ID
}

// GetRoles returns the user roles
func (u *ExampleUser) GetRoles() []string {
	return u.Roles
}

// GetPermissions returns the user permissions
func (u *ExampleUser) GetPermissions() []string {
	return u.Permissions
}

// HasRole checks if the user has a specific role
func (u *ExampleUser) HasRole(role string) bool {
	for _, r := range u.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// HasPermission checks if the user has a specific permission
func (u *ExampleUser) HasPermission(permission string) bool {
	for _, p := range u.Permissions {
		if p == permission {
			return true
		}
	}
	return false
}

// HasAnyRole checks if the user has any of the given roles
func (u *ExampleUser) HasAnyRole(roles []string) bool {
	for _, role := range roles {
		if u.HasRole(role) {
			return true
		}
	}
	return false
}

// HasAnyPermission checks if the user has any of the given permissions
func (u *ExampleUser) HasAnyPermission(permissions []string) bool {
	for _, permission := range permissions {
		if u.HasPermission(permission) {
			return true
		}
	}
	return false
}

// CreateUserRequest represents a user creation request with custom validation
type CreateUserRequest struct {
	*validation.BaseFormRequest
	Name        string `json:"name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Age         int    `json:"age"`
	PhoneNumber string `json:"phone_number"`
	CreditCard  string `json:"credit_card"`
	Website     string `json:"website"`
}

// NewCreateUserRequest creates a new CreateUserRequest instance
func NewCreateUserRequest() *CreateUserRequest {
	return &CreateUserRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Authorize determines if the user is authorized to create users
func (r *CreateUserRequest) Authorize(ctx *gin.Context) bool {
	// Use the authorization gate to check if user can create users
	return validation.AllowsGate(ctx, "user.create")
}

// Rules returns the validation rules using the rule builder
func (r *CreateUserRequest) Rules() map[string]string {
	return map[string]string{
		"name":         validation.NewRuleBuilder().Required().String().Min(2).Max(100).Build(),
		"email":        validation.NewRuleBuilder().Required().Email().Unique("users", "email").Build(),
		"password":     validation.NewRuleBuilder().Required().String().Min(8).Custom(validation.NewPasswordStrengthRule(8, true, true, true, true)).Build(),
		"age":          validation.NewRuleBuilder().Required().Integer().Min(18).Max(120).Build(),
		"phone_number": validation.NewRuleBuilder().Required().Custom(validation.NewPhoneNumberRule("US")).Build(),
		"credit_card":  validation.NewRuleBuilder().Sometimes().Custom(validation.NewCreditCardRule()).Build(),
		"website":      validation.NewRuleBuilder().Sometimes().URL().Build(),
	}
}

// RulesArray returns the validation rules as arrays
func (r *CreateUserRequest) RulesArray() map[string][]string {
	return map[string][]string{
		"name":         {"required", "string", "min:2", "max:100"},
		"email":        {"required", "email", "unique:users,email"},
		"password":     {"required", "string", "min:8", "password_strength"},
		"age":          {"required", "integer", "min:18", "max:120"},
		"phone_number": {"required", "phone_number"},
		"credit_card":  {"sometimes", "credit_card"},
		"website":      {"sometimes", "url"},
	}
}

// Messages returns custom validation messages
func (r *CreateUserRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":              "The name field is required.",
		"name.min":                   "The name must be at least 2 characters.",
		"name.max":                   "The name may not be greater than 100 characters.",
		"email.required":             "The email field is required.",
		"email.email":                "The email must be a valid email address.",
		"email.unique":               "The email has already been taken.",
		"password.required":          "The password field is required.",
		"password.min":               "The password must be at least 8 characters.",
		"password.password_strength": "The password must contain uppercase, lowercase, numbers, and symbols.",
		"age.required":               "The age field is required.",
		"age.integer":                "The age must be an integer.",
		"age.min":                    "You must be at least 18 years old.",
		"age.max":                    "Age cannot exceed 120 years.",
		"phone_number.required":      "The phone number field is required.",
		"phone_number.phone_number":  "The phone number format is invalid.",
		"credit_card.credit_card":    "The credit card number is invalid.",
		"website.url":                "The website must be a valid URL.",
	}
}

// Attributes returns custom attribute names
func (r *CreateUserRequest) Attributes() map[string]string {
	return map[string]string{
		"name":         "full name",
		"email":        "email address",
		"password":     "password",
		"age":          "age",
		"phone_number": "phone number",
		"credit_card":  "credit card number",
		"website":      "website URL",
	}
}

// PrepareForValidation prepares the data before validation
func (r *CreateUserRequest) PrepareForValidation(ctx *gin.Context) error {
	// Normalize email to lowercase
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))

	// Trim whitespace from name
	r.Name = strings.TrimSpace(r.Name)

	// Remove spaces from phone number
	r.PhoneNumber = strings.ReplaceAll(r.PhoneNumber, " ", "")

	// Remove spaces and dashes from credit card
	r.CreditCard = strings.ReplaceAll(strings.ReplaceAll(r.CreditCard, " ", ""), "-", "")

	return nil
}

// After performs additional validation after the main validation
func (r *CreateUserRequest) After(ctx *gin.Context, validator *validation.Validator) error {
	// Check if email domain is allowed
	if strings.Contains(r.Email, "@") {
		parts := strings.Split(r.Email, "@")
		if len(parts) == 2 {
			domain := parts[1]
			blockedDomains := []string{"tempmail.com", "10minutemail.com", "guerrillamail.com"}
			for _, blocked := range blockedDomains {
				if domain == blocked {
					validator.Errors()["email"] = append(validator.Errors()["email"], "Email from this domain is not allowed.")
					break
				}
			}
		}
	}

	return nil
}

// ValidationExampleHandler demonstrates various validation features
func ValidationExampleHandler(ctx *gin.Context) {
	// Set up a mock user for authorization
	user := &ExampleUser{
		ID:          "01HW5ZQZQZQZQZQZQZQZQZQZQZ",
		Name:        "John Doe",
		Email:       "john@example.com",
		Roles:       []string{"admin"},
		Permissions: []string{"create-users", "view-users"},
	}
	ctx.Set("user", user)

	// Create and validate the request
	request := NewCreateUserRequest()

	// Bind JSON data to the request
	if err := ctx.ShouldBindJSON(request); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid JSON",
			"message": err.Error(),
		})
		return
	}

	// Validate the form request
	if err := validation.ValidateFormRequest(ctx, request); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"error":   "Validation failed",
			"message": err.Error(),
		})
		return
	}

	// Get validated data
	validatedData, err := request.Validated(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get validated data",
			"message": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":        "User created successfully",
		"validated_data": validatedData,
	})
}

// CustomValidationRuleExample demonstrates custom validation rules
func CustomValidationRuleExample() {
	// Register custom validation rules
	validation.RegisterCommonCustomRules()

	// Register a custom domain validation rule
	validation.RegisterCustomRule("allowed_domain", validation.NewCustomRuleFunc(
		"allowed_domain",
		func(attribute string, value interface{}) bool {
			email, ok := value.(string)
			if !ok {
				return false
			}

			allowedDomains := []string{"example.com", "company.com", "organization.org"}
			if strings.Contains(email, "@") {
				parts := strings.Split(email, "@")
				if len(parts) == 2 {
					domain := parts[1]
					for _, allowed := range allowedDomains {
						if domain == allowed {
							return true
						}
					}
				}
			}
			return false
		},
		"The email must be from an allowed domain.",
	))

	// Example usage of custom rules
	data := map[string]interface{}{
		"email":        "user@example.com",
		"password":     "SecurePass123!",
		"phone_number": "(555) 123-4567",
		"credit_card":  "4532-1234-5678-9012",
	}

	rules := map[string][]string{
		"email":        {"required", "email", "allowed_domain"},
		"password":     {"required", "password_strength"},
		"phone_number": {"required", "phone_number"},
		"credit_card":  {"sometimes", "credit_card"},
	}

	validator := validation.Make(data, rules)
	if validator.Fails() {
		fmt.Println("Validation failed:")
		for field, errors := range validator.Errors() {
			fmt.Printf("  %s: %s\n", field, strings.Join(errors, ", "))
		}
	} else {
		fmt.Println("Validation passed!")
	}
}

// ValidationBagExample demonstrates validation bag usage
func ValidationBagExample() {
	// Create a validation bag
	bag := validation.NewValidationBag()

	// Add errors
	bag.Add("email", "The email field is required.")
	bag.Add("email", "The email must be a valid email address.")
	bag.Add("password", "The password field is required.")
	bag.Add("age", "The age must be at least 18.")

	// Check if bag has errors
	if bag.IsNotEmpty() {
		fmt.Printf("Total errors: %d\n", bag.Count())
		fmt.Printf("Fields with errors: %v\n", bag.Keys())

		// Get first error for a field
		fmt.Printf("First email error: %s\n", bag.First("email"))

		// Get all errors for a field
		fmt.Printf("All email errors: %v\n", bag.Get("email"))

		// Check if field has errors
		if bag.Has("email") {
			fmt.Println("Email field has errors")
		}

		// Format for JSON response
		jsonResponse := bag.FormatForJSON()
		fmt.Printf("JSON response: %v\n", jsonResponse)

		// Get only specific field errors
		emailBag := bag.Only("email")
		fmt.Printf("Email errors only: %v\n", emailBag.All())

		// Get all except specific field errors
		nonEmailBag := bag.Except("email")
		fmt.Printf("Non-email errors: %v\n", nonEmailBag.All())
	}
}

// AuthorizationExample demonstrates authorization features
func AuthorizationExample() {
	// Create a mock Gin context
	ctx := &gin.Context{}

	// Set up a mock user
	user := &ExampleUser{
		ID:          "01HW5ZQZQZQZQZQZQZQZQZQZQZ",
		Name:        "John Doe",
		Email:       "john@example.com",
		Roles:       []string{"admin"},
		Permissions: []string{"create-users", "view-users"},
	}
	ctx.Set("user", user)

	// Define authorization gates
	validation.DefineGate("create-post", func(ctx *gin.Context, arguments ...interface{}) bool {
		return validation.IsAuthenticated(ctx)
	})

	validation.DefineGate("edit-post", func(ctx *gin.Context, arguments ...interface{}) bool {
		if !validation.IsAuthenticated(ctx) {
			return false
		}

		// Check if user is admin or post owner
		if validation.HasRole(ctx, "admin") {
			return true
		}

		// Check if user owns the post (assuming post ID is passed as argument)
		if len(arguments) > 0 {
			if postOwnerID, ok := arguments[0].(string); ok {
				userID, _ := validation.GetUserID(ctx)
				return userID == postOwnerID
			}
		}

		return false
	})

	// Check authorization
	if validation.AllowsGate(ctx, "create-post") {
		fmt.Println("User can create posts")
	}

	if validation.AllowsGate(ctx, "edit-post", "01HW5ZQZQZQZQZQZQZQZQZQZQZ") {
		fmt.Println("User can edit this post")
	}

	// Check roles and permissions
	if validation.HasRole(ctx, "admin") {
		fmt.Println("User is an admin")
	}

	if validation.HasPermission(ctx, "create-users") {
		fmt.Println("User can create users")
	}

	if validation.HasAnyRole(ctx, []string{"admin", "moderator"}) {
		fmt.Println("User has admin or moderator role")
	}
}

// RuleBuilderExample demonstrates rule builder usage
func RuleBuilderExample() {
	// Build complex validation rules
	nameRule := validation.NewRuleBuilder().
		Required().
		String().
		Min(2).
		Max(100).
		Build()

	emailRule := validation.NewRuleBuilder().
		Required().
		Email().
		Unique("users", "email").
		Build()

	passwordRule := validation.NewRuleBuilder().
		Required().
		String().
		Min(8).
		Password(8, true, true, true, true).
		Build()

	conditionalRule := validation.NewRuleBuilder().
		When(func() bool { return true }, validation.RequiredRule()).
		Unless(func() bool { return false }, validation.EmailRule()).
		Build()

	fmt.Printf("Name rule: %s\n", nameRule)
	fmt.Printf("Email rule: %s\n", emailRule)
	fmt.Printf("Password rule: %s\n", passwordRule)
	fmt.Printf("Conditional rule: %s\n", conditionalRule)
}

// RunValidationExamples runs all validation examples
func RunValidationExamples() {
	fmt.Println("=== Custom Validation Rule Example ===")
	CustomValidationRuleExample()

	fmt.Println("\n=== Validation Bag Example ===")
	ValidationBagExample()

	fmt.Println("\n=== Authorization Example ===")
	AuthorizationExample()

	fmt.Println("\n=== Rule Builder Example ===")
	RuleBuilderExample()
}

// SetupValidationRoutes sets up example routes for validation
func SetupValidationRoutes(router *gin.Engine) {
	api := router.Group("/api/examples")
	{
		api.POST("/users", ValidationExampleHandler)

		// Route with authorization middleware
		api.GET("/admin-only",
			validation.AuthMiddleware(),
			validation.RoleMiddleware("admin"),
			func(ctx *gin.Context) {
				ctx.JSON(http.StatusOK, gin.H{
					"message": "This is an admin-only endpoint",
				})
			})

		// Route with permission middleware
		api.GET("/users-management",
			validation.AuthMiddleware(),
			validation.PermissionMiddleware("view-users"),
			func(ctx *gin.Context) {
				ctx.JSON(http.StatusOK, gin.H{
					"message": "This endpoint requires view-users permission",
				})
			})

		// Route with custom authorization
		api.PUT("/users/:id",
			validation.AuthMiddleware(),
			validation.AuthorizationMiddleware("user.update"),
			func(ctx *gin.Context) {
				ctx.JSON(http.StatusOK, gin.H{
					"message": "User updated successfully",
				})
			})
	}
}

// Initialize validation examples
func init() {
	// Register common custom rules
	validation.RegisterCommonCustomRules()

	// Log that validation examples are ready
	log.Println("Validation examples initialized")
}
