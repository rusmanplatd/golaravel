package requests

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// UpdateUserRequest handles validation for updating user
type UpdateUserRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=100"`
	Email       string `json:"email" validate:"required,email"`
	Phone       string `json:"phone,omitempty" validate:"omitempty,min=10,max=20"`
	Avatar      string `json:"avatar,omitempty" validate:"omitempty,url"`
	Bio         string `json:"bio,omitempty" validate:"max=500"`
	DateOfBirth string `json:"date_of_birth,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Gender      string `json:"gender,omitempty" validate:"omitempty,oneof=male female other"`
	Timezone    string `json:"timezone,omitempty" validate:"omitempty,timezone"`
	Language    string `json:"language,omitempty" validate:"omitempty,min=2,max=5"`
	Country     string `json:"country,omitempty" validate:"omitempty,min=2,max=3"`
}

// Validate validates the request
func (r *UpdateUserRequest) Validate(c *gin.Context) error {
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
func (r *UpdateUserRequest) Rules() map[string]string {
	return map[string]string{
		"name":          "required|min:2|max:100",
		"email":         "required|email",
		"phone":         "nullable|min:10|max:20",
		"avatar":        "nullable|url",
		"bio":           "max:500",
		"date_of_birth": "nullable|date",
		"gender":        "nullable|in:male,female,other",
		"timezone":      "nullable|timezone",
		"language":      "nullable|min:2|max:5",
		"country":       "nullable|min:2|max:3",
	}
}

// Messages returns custom validation messages
func (r *UpdateUserRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":      "The name field is required.",
		"name.min":           "The name must be at least 2 characters.",
		"name.max":           "The name may not be greater than 100 characters.",
		"email.required":     "The email field is required.",
		"email.email":        "The email must be a valid email address.",
		"phone.min":          "The phone number must be at least 10 characters.",
		"phone.max":          "The phone number may not be greater than 20 characters.",
		"avatar.url":         "The avatar must be a valid URL.",
		"bio.max":            "The bio may not be greater than 500 characters.",
		"date_of_birth.date": "The date of birth must be a valid date.",
		"gender.in":          "The gender must be one of: male, female, other.",
		"timezone.timezone":  "The timezone must be a valid timezone.",
		"language.min":       "The language must be at least 2 characters.",
		"language.max":       "The language may not be greater than 5 characters.",
		"country.min":        "The country must be at least 2 characters.",
		"country.max":        "The country may not be greater than 3 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UpdateUserRequest) Authorize(c *gin.Context) bool {
	// Users can update their own profile, admins can update any profile
	return true
}

// Note: ChangePasswordRequest and UpdateProfileRequest are defined in auth_requests.go

// DeleteUserRequest handles validation for deleting user
type DeleteUserRequest struct {
	Password string `json:"password" validate:"required"`
	Confirm  bool   `json:"confirm" validate:"required,eq=true"`
}

// Validate validates the request
func (r *DeleteUserRequest) Validate(c *gin.Context) error {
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
func (r *DeleteUserRequest) Rules() map[string]string {
	return map[string]string{
		"password": "required",
		"confirm":  "required|accepted",
	}
}

// Messages returns custom validation messages
func (r *DeleteUserRequest) Messages() map[string]string {
	return map[string]string{
		"password.required": "The password field is required.",
		"confirm.required":  "The confirm field is required.",
		"confirm.accepted":  "You must confirm account deletion.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *DeleteUserRequest) Authorize(c *gin.Context) bool {
	return true
}

// BulkUserActionRequest handles validation for bulk user actions
type BulkUserActionRequest struct {
	UserIDs []string `json:"user_ids" validate:"required,min=1"`
	Action  string   `json:"action" validate:"required,oneof=activate deactivate delete ban unban"`
	Reason  string   `json:"reason,omitempty" validate:"max=500"`
}

// Validate validates the request
func (r *BulkUserActionRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate ULIDs
	for _, id := range r.UserIDs {
		if len(id) != 26 {
			return fmt.Errorf("invalid user ID format: %s", id)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *BulkUserActionRequest) Rules() map[string]string {
	return map[string]string{
		"user_ids": "required|array|min:1",
		"action":   "required|in:activate,deactivate,delete,ban,unban",
		"reason":   "max:500",
	}
}

// Messages returns custom validation messages
func (r *BulkUserActionRequest) Messages() map[string]string {
	return map[string]string{
		"user_ids.required": "The user IDs field is required.",
		"user_ids.array":    "The user IDs must be an array.",
		"user_ids.min":      "At least one user ID is required.",
		"action.required":   "The action field is required.",
		"action.in":         "The action must be one of: activate, deactivate, delete, ban, unban.",
		"reason.max":        "The reason may not be greater than 500 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *BulkUserActionRequest) Authorize(c *gin.Context) bool {
	// Only admins can perform bulk actions
	return true // This would check for admin role in real implementation
}

// UserSearchRequest handles validation for user search
type UserSearchRequest struct {
	Query     string   `json:"query,omitempty" validate:"max=100"`
	Filters   []string `json:"filters,omitempty" validate:"dive,oneof=active inactive banned verified unverified"`
	SortBy    string   `json:"sort_by,omitempty" validate:"omitempty,oneof=name email created_at last_login"`
	SortOrder string   `json:"sort_order,omitempty" validate:"omitempty,oneof=asc desc"`
	Page      int      `json:"page,omitempty" validate:"omitempty,min=1"`
	PerPage   int      `json:"per_page,omitempty" validate:"omitempty,min=1,max=100"`
}

// Validate validates the request
func (r *UserSearchRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Set defaults
	if r.Page == 0 {
		r.Page = 1
	}
	if r.PerPage == 0 {
		r.PerPage = 10
	}
	if r.SortBy == "" {
		r.SortBy = "created_at"
	}
	if r.SortOrder == "" {
		r.SortOrder = "desc"
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *UserSearchRequest) Rules() map[string]string {
	return map[string]string{
		"query":      "max:100",
		"filters.*":  "in:active,inactive,banned,verified,unverified",
		"sort_by":    "in:name,email,created_at,last_login",
		"sort_order": "in:asc,desc",
		"page":       "min:1",
		"per_page":   "min:1|max:100",
	}
}

// Messages returns custom validation messages
func (r *UserSearchRequest) Messages() map[string]string {
	return map[string]string{
		"query.max":     "The query may not be greater than 100 characters.",
		"filters.*.in":  "Each filter must be one of: active, inactive, banned, verified, unverified.",
		"sort_by.in":    "The sort by field must be one of: name, email, created_at, last_login.",
		"sort_order.in": "The sort order must be either asc or desc.",
		"page.min":      "The page must be at least 1.",
		"per_page.min":  "The per page must be at least 1.",
		"per_page.max":  "The per page may not be greater than 100.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UserSearchRequest) Authorize(c *gin.Context) bool {
	return true
}
