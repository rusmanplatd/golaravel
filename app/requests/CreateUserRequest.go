package requests

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// CreateUserRequest handles validation for requests
type CreateUserRequest struct {
	// Add your validation fields here
	Name        string `json:"name" validate:"required,min=2,max=100"`
	Email       string `json:"email" validate:"required,email"`
	Description string `json:"description,omitempty" validate:"max=500"`
}

// Validate validates the request
func (r *CreateUserRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *CreateUserRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:2|max:100",
		"email":       "required|email",
		"description": "max:500",
	}
}

// Messages returns custom validation messages
func (r *CreateUserRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":   "The name field is required.",
		"name.min":        "The name must be at least 2 characters.",
		"name.max":        "The name may not be greater than 100 characters.",
		"email.required":  "The email field is required.",
		"email.email":     "The email must be a valid email address.",
		"description.max": "The description may not be greater than 500 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *CreateUserRequest) Authorize(c *gin.Context) bool {
	// Add your authorization logic here
	// Return true if authorized, false otherwise
	return true
}
