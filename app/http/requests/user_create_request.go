package requests

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/http"
)

// UserCreateRequest handles validation for user creation
type UserCreateRequest struct {
	*http.BaseFormRequest
}

// NewUserCreateRequest creates a new user creation request
func NewUserCreateRequest() *UserCreateRequest {
	return &UserCreateRequest{
		BaseFormRequest: http.NewBaseFormRequest(),
	}
}

// Authorize determines if the user is authorized to create users
func (r *UserCreateRequest) Authorize(ctx *gin.Context) bool {
	// Example authorization logic - in real app, check user permissions
	// For now, allow all authenticated users
	return true
}

// Rules returns the validation rules for user creation
func (r *UserCreateRequest) Rules() map[string][]string {
	return map[string][]string{
		"name":                  {"required", "string", "min:2", "max:255"},
		"email":                 {"required", "email", "max:255"},
		"password":              {"required", "string", "min:8", "max:255"},
		"password_confirmation": {"required", "string"},
		"role":                  {"sometimes", "string", "in:admin,user,moderator"},
		"avatar":                {"sometimes", "file", "image", "max:2048"},
	}
}

// Messages returns custom validation messages
func (r *UserCreateRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":                  "Please provide a name for the user.",
		"name.min":                       "The name must be at least 2 characters long.",
		"email.required":                 "An email address is required.",
		"email.email":                    "Please provide a valid email address.",
		"password.required":              "A password is required.",
		"password.min":                   "The password must be at least 8 characters long.",
		"password_confirmation.required": "Please confirm your password.",
		"role.in":                        "The role must be one of: admin, user, moderator.",
		"avatar.image":                   "The avatar must be an image file.",
		"avatar.max":                     "The avatar file size must not exceed 2MB.",
	}
}

// Attributes returns custom attribute names for validation
func (r *UserCreateRequest) Attributes() map[string]string {
	return map[string]string{
		"password_confirmation": "password confirmation",
	}
}

// PrepareForValidation prepares the request data before validation
func (r *UserCreateRequest) PrepareForValidation(ctx *gin.Context) error {
	// Example: normalize email to lowercase
	if email := ctx.PostForm("email"); email != "" {
		ctx.Request.Form.Set("email", strings.ToLower(email))
	}

	// Example: set default role if not provided
	if role := ctx.PostForm("role"); role == "" {
		ctx.Request.Form.Set("role", "user")
	}

	return nil
}

// PassedValidation is called after validation passes
func (r *UserCreateRequest) PassedValidation(ctx *gin.Context) error {
	// Example: additional validation logic
	validated := r.GetValidated()

	// Check if password and confirmation match
	if validated["password"] != validated["password_confirmation"] {
		return r.FailedValidation(ctx, map[string][]string{
			"password_confirmation": {"The password confirmation does not match."},
		})
	}

	return nil
}

// GetUserData returns the validated user data ready for creation
func (r *UserCreateRequest) GetUserData() map[string]interface{} {
	validated := r.GetValidated()

	// Remove password confirmation from the data
	delete(validated, "password_confirmation")

	return validated
}
