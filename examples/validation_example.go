package main

import (
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// Example custom form request
type CreateUserRequest struct {
	*validation.BaseFormRequest
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Age      int    `json:"age"`
}

// NewCreateUserRequest creates a new instance
func NewCreateUserRequest() *CreateUserRequest {
	return &CreateUserRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules defines validation rules
func (r *CreateUserRequest) Rules() map[string]string {
	return map[string]string{
		"name":     "required|string|min:2|max:50",
		"email":    "required|email|unique:users,email",
		"password": "required|string|min:8|password",
		"age":      "required|integer|min:18|max:120",
	}
}

// Messages defines custom error messages
func (r *CreateUserRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":     "Please provide your full name",
		"name.min":          "Name must be at least 2 characters long",
		"email.required":    "Email address is required",
		"email.email":       "Please provide a valid email address",
		"email.unique":      "This email is already registered",
		"password.required": "Password is required",
		"password.min":      "Password must be at least 8 characters long",
		"password.password": "Password must contain uppercase, lowercase, numbers and symbols",
		"age.required":      "Age is required",
		"age.integer":       "Age must be a valid number",
		"age.min":           "You must be at least 18 years old",
		"age.max":           "Age must be less than 120",
	}
}

// Attributes defines custom field names
func (r *CreateUserRequest) Attributes() map[string]string {
	return map[string]string{
		"name":     "full name",
		"email":    "email address",
		"password": "password",
		"age":      "age",
	}
}

// Authorize checks if the user can make this request
func (r *CreateUserRequest) Authorize(ctx *gin.Context) bool {
	// Example: Only allow registration during business hours
	// In real app, you might check user permissions, rate limits, etc.
	return true
}

// PrepareForValidation modifies data before validation
func (r *CreateUserRequest) PrepareForValidation(ctx *gin.Context) error {
	// Example: Normalize email to lowercase
	data := r.All(ctx)
	if email, exists := data["email"]; exists {
		if emailStr, ok := email.(string); ok {
			r.Merge(ctx, map[string]interface{}{
				"email": strings.ToLower(emailStr),
			})
		}
	}
	return nil
}

// After performs additional validation after main rules
func (r *CreateUserRequest) After(ctx *gin.Context, validator *validation.Validator) error {
	// Example: Custom business logic validation
	data := r.All(ctx)

	// Check if email domain is allowed
	if email, exists := data["email"]; exists {
		if emailStr, ok := email.(string); ok {
			if strings.HasSuffix(emailStr, "@example.com") {
				// Add custom validation error through the validator's internal method
				// In a real implementation, you might return an error or use a different approach
				_ = emailStr // Use the variable to avoid unused error
			}
		}
	}

	return nil
}

// Example controller method using the new validation
func CreateUser(ctx *gin.Context) {
	// Create and validate request
	req := NewCreateUserRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		// Validation errors are automatically handled by FormRequest
		return
	}

	// Get validated data
	validated, err := req.Validated(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get validated data",
		})
		return
	}

	// Use validated data safely
	name := validated["name"].(string)
	email := validated["email"].(string)
	password := validated["password"].(string)
	age := validated["age"].(int)

	// Use password for user creation (avoiding unused variable error)
	_ = password // In real implementation, you'd hash and store this

	// Create user logic here...
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "User created successfully",
		"user": gin.H{
			"name":  name,
			"email": email,
			"age":   age,
		},
	})
}

// Example using existing auth requests
func LoginExample(ctx *gin.Context) {
	req := requests.NewLoginRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	// Get only specific fields
	credentials, err := req.Only(ctx, "email", "password")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get credentials",
		})
		return
	}

	// Use credentials...
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Login successful",
		"email":   credentials["email"],
	})
}

// Example using validation helpers for quick validation
func QuickValidationExample(ctx *gin.Context) {
	// Quick JSON validation
	rules := map[string]string{
		"title":       "required|string|max:100",
		"description": "required|string|max:500",
		"status":      "required|in:draft,published,archived",
	}

	messages := map[string]string{
		"title.required":       "Article title is required",
		"description.required": "Article description is required",
		"status.in":            "Status must be draft, published, or archived",
	}

	if err := validation.ValidateJSON(ctx, rules, messages); err != nil {
		return // Error response already sent
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Article validation passed",
	})
}

// Example using manual validator
func ManualValidationExample(ctx *gin.Context) {
	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid JSON",
		})
		return
	}

	// Create validator manually
	rules := map[string][]string{
		"username": {"required", "string", "min:3", "max:20", "alpha_dash"},
		"bio":      {"sometimes", "string", "max:200"},
	}

	messages := map[string]string{
		"username.required":   "Username is required",
		"username.alpha_dash": "Username can only contain letters, numbers, dashes and underscores",
		"bio.max":             "Bio cannot exceed 200 characters",
	}

	attributes := map[string]string{
		"username": "username",
		"bio":      "biography",
	}

	validator := validation.MakeWithAttributes(data, rules, messages, attributes)

	if err := validator.Validate(); err != nil {
		ctx.JSON(http.StatusUnprocessableEntity, gin.H{
			"message": "Validation failed",
			"errors":  validator.Errors(),
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Profile validation passed",
	})
}

func main() {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Routes
	router.POST("/users", CreateUser)
	router.POST("/login", LoginExample)
	router.POST("/articles", QuickValidationExample)
	router.POST("/profile", ManualValidationExample)

	// Test the validation system
	testValidation(router)
}

func testValidation(router *gin.Engine) {
	// Test 1: Valid user creation
	validUser := `{
		"name": "John Doe",
		"email": "john@test.com",
		"password": "SecurePass123!",
		"age": 25
	}`

	req := httptest.NewRequest("POST", "/users", strings.NewReader(validUser))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	println("Test 1 - Valid user creation:", w.Code)
	println("Response:", w.Body.String())

	// Test 2: Invalid user creation (missing fields)
	invalidUser := `{
		"name": "A",
		"email": "invalid-email",
		"age": 15
	}`

	req2 := httptest.NewRequest("POST", "/users", strings.NewReader(invalidUser))
	req2.Header.Set("Content-Type", "application/json")
	w2 := httptest.NewRecorder()
	router.ServeHTTP(w2, req2)

	println("\nTest 2 - Invalid user creation:", w2.Code)
	println("Response:", w2.Body.String())

	// Test 3: Valid login
	validLogin := `{
		"email": "user@example.com",
		"password": "password123"
	}`

	req3 := httptest.NewRequest("POST", "/login", strings.NewReader(validLogin))
	req3.Header.Set("Content-Type", "application/json")
	w3 := httptest.NewRecorder()
	router.ServeHTTP(w3, req3)

	println("\nTest 3 - Valid login:", w3.Code)
	println("Response:", w3.Body.String())
}
