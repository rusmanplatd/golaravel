package requests

import (
	"fmt"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// CreateRoleRequest handles validation for creating roles
type CreateRoleRequest struct {
	Name        string   `json:"name" validate:"required,min=2,max=100"`
	GuardName   string   `json:"guard_name" validate:"required,min=2,max=50"`
	Description string   `json:"description,omitempty" validate:"max=500"`
	Permissions []string `json:"permissions,omitempty" validate:"dive,min=1"`
}

// Validate validates the request
func (r *CreateRoleRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate permission IDs are ULIDs
	for _, permID := range r.Permissions {
		if len(permID) != 26 {
			return fmt.Errorf("invalid permission ID format: %s", permID)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *CreateRoleRequest) Rules() map[string]string {
	return map[string]string{
		"name":          "required|min:2|max:100|unique:roles,name",
		"guard_name":    "required|min:2|max:50",
		"description":   "max:500",
		"permissions.*": "exists:permissions,id",
	}
}

// Messages returns custom validation messages
func (r *CreateRoleRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":        "The name field is required.",
		"name.min":             "The name must be at least 2 characters.",
		"name.max":             "The name may not be greater than 100 characters.",
		"name.unique":          "The name has already been taken.",
		"guard_name.required":  "The guard name field is required.",
		"guard_name.min":       "The guard name must be at least 2 characters.",
		"guard_name.max":       "The guard name may not be greater than 50 characters.",
		"description.max":      "The description may not be greater than 500 characters.",
		"permissions.*.exists": "The selected permission is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *CreateRoleRequest) Authorize(c *gin.Context) bool {
	// Only users with 'create-roles' permission can create roles
	return true // This would check for permission in real implementation
}

// UpdateRoleRequest handles validation for updating roles
type UpdateRoleRequest struct {
	Name        string   `json:"name" validate:"required,min=2,max=100"`
	GuardName   string   `json:"guard_name" validate:"required,min=2,max=50"`
	Description string   `json:"description,omitempty" validate:"max=500"`
	Permissions []string `json:"permissions,omitempty" validate:"dive,min=1"`
}

// Validate validates the request
func (r *UpdateRoleRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate permission IDs are ULIDs
	for _, permID := range r.Permissions {
		if len(permID) != 26 {
			return fmt.Errorf("invalid permission ID format: %s", permID)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *UpdateRoleRequest) Rules() map[string]string {
	return map[string]string{
		"name":          "required|min:2|max:100",
		"guard_name":    "required|min:2|max:50",
		"description":   "max:500",
		"permissions.*": "exists:permissions,id",
	}
}

// Messages returns custom validation messages
func (r *UpdateRoleRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":        "The name field is required.",
		"name.min":             "The name must be at least 2 characters.",
		"name.max":             "The name may not be greater than 100 characters.",
		"guard_name.required":  "The guard name field is required.",
		"guard_name.min":       "The guard name must be at least 2 characters.",
		"guard_name.max":       "The guard name may not be greater than 50 characters.",
		"description.max":      "The description may not be greater than 500 characters.",
		"permissions.*.exists": "The selected permission is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UpdateRoleRequest) Authorize(c *gin.Context) bool {
	// Only users with 'update-roles' permission can update roles
	return true // This would check for permission in real implementation
}

// CreatePermissionRequest handles validation for creating permissions
type CreatePermissionRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=100"`
	GuardName   string `json:"guard_name" validate:"required,min=2,max=50"`
	Description string `json:"description,omitempty" validate:"max=500"`
	Category    string `json:"category,omitempty" validate:"max=50"`
}

// Validate validates the request
func (r *CreatePermissionRequest) Validate(c *gin.Context) error {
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
func (r *CreatePermissionRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:2|max:100|unique:permissions,name",
		"guard_name":  "required|min:2|max:50",
		"description": "max:500",
		"category":    "max:50",
	}
}

// Messages returns custom validation messages
func (r *CreatePermissionRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":       "The name field is required.",
		"name.min":            "The name must be at least 2 characters.",
		"name.max":            "The name may not be greater than 100 characters.",
		"name.unique":         "The name has already been taken.",
		"guard_name.required": "The guard name field is required.",
		"guard_name.min":      "The guard name must be at least 2 characters.",
		"guard_name.max":      "The guard name may not be greater than 50 characters.",
		"description.max":     "The description may not be greater than 500 characters.",
		"category.max":        "The category may not be greater than 50 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *CreatePermissionRequest) Authorize(c *gin.Context) bool {
	// Only users with 'create-permissions' permission can create permissions
	return true // This would check for permission in real implementation
}

// UpdatePermissionRequest handles validation for updating permissions
type UpdatePermissionRequest struct {
	Name        string `json:"name" validate:"required,min=2,max=100"`
	GuardName   string `json:"guard_name" validate:"required,min=2,max=50"`
	Description string `json:"description,omitempty" validate:"max=500"`
	Category    string `json:"category,omitempty" validate:"max=50"`
}

// Validate validates the request
func (r *UpdatePermissionRequest) Validate(c *gin.Context) error {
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
func (r *UpdatePermissionRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "required|min:2|max:100",
		"guard_name":  "required|min:2|max:50",
		"description": "max:500",
		"category":    "max:50",
	}
}

// Messages returns custom validation messages
func (r *UpdatePermissionRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":       "The name field is required.",
		"name.min":            "The name must be at least 2 characters.",
		"name.max":            "The name may not be greater than 100 characters.",
		"guard_name.required": "The guard name field is required.",
		"guard_name.min":      "The guard name must be at least 2 characters.",
		"guard_name.max":      "The guard name may not be greater than 50 characters.",
		"description.max":     "The description may not be greater than 500 characters.",
		"category.max":        "The category may not be greater than 50 characters.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *UpdatePermissionRequest) Authorize(c *gin.Context) bool {
	// Only users with 'update-permissions' permission can update permissions
	return true // This would check for permission in real implementation
}

// AssignRoleRequest handles validation for assigning roles to users
type AssignRoleRequest struct {
	UserID string   `json:"user_id" validate:"required,min=26,max=26"`
	Roles  []string `json:"roles" validate:"required,min=1,dive,min=1"`
}

// Validate validates the request
func (r *AssignRoleRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate role IDs are ULIDs
	for _, roleID := range r.Roles {
		if len(roleID) != 26 {
			return fmt.Errorf("invalid role ID format: %s", roleID)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *AssignRoleRequest) Rules() map[string]string {
	return map[string]string{
		"user_id": "required|exists:users,id",
		"roles":   "required|array|min:1",
		"roles.*": "exists:roles,id",
	}
}

// Messages returns custom validation messages
func (r *AssignRoleRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required": "The user ID field is required.",
		"user_id.exists":   "The selected user is invalid.",
		"roles.required":   "The roles field is required.",
		"roles.array":      "The roles must be an array.",
		"roles.min":        "At least one role is required.",
		"roles.*.exists":   "The selected role is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *AssignRoleRequest) Authorize(c *gin.Context) bool {
	// Only users with 'assign-roles' permission can assign roles
	return true // This would check for permission in real implementation
}

// RevokeRoleRequest handles validation for revoking roles from users
type RevokeRoleRequest struct {
	UserID string   `json:"user_id" validate:"required,min=26,max=26"`
	Roles  []string `json:"roles" validate:"required,min=1,dive,min=1"`
}

// Validate validates the request
func (r *RevokeRoleRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate role IDs are ULIDs
	for _, roleID := range r.Roles {
		if len(roleID) != 26 {
			return fmt.Errorf("invalid role ID format: %s", roleID)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *RevokeRoleRequest) Rules() map[string]string {
	return map[string]string{
		"user_id": "required|exists:users,id",
		"roles":   "required|array|min:1",
		"roles.*": "exists:roles,id",
	}
}

// Messages returns custom validation messages
func (r *RevokeRoleRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required": "The user ID field is required.",
		"user_id.exists":   "The selected user is invalid.",
		"roles.required":   "The roles field is required.",
		"roles.array":      "The roles must be an array.",
		"roles.min":        "At least one role is required.",
		"roles.*.exists":   "The selected role is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *RevokeRoleRequest) Authorize(c *gin.Context) bool {
	// Only users with 'revoke-roles' permission can revoke roles
	return true // This would check for permission in real implementation
}

// AssignPermissionRequest handles validation for assigning permissions to users
type AssignPermissionRequest struct {
	UserID      string   `json:"user_id" validate:"required,min=26,max=26"`
	Permissions []string `json:"permissions" validate:"required,min=1,dive,min=1"`
}

// Validate validates the request
func (r *AssignPermissionRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate permission IDs are ULIDs
	for _, permID := range r.Permissions {
		if len(permID) != 26 {
			return fmt.Errorf("invalid permission ID format: %s", permID)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *AssignPermissionRequest) Rules() map[string]string {
	return map[string]string{
		"user_id":       "required|exists:users,id",
		"permissions":   "required|array|min:1",
		"permissions.*": "exists:permissions,id",
	}
}

// Messages returns custom validation messages
func (r *AssignPermissionRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required":     "The user ID field is required.",
		"user_id.exists":       "The selected user is invalid.",
		"permissions.required": "The permissions field is required.",
		"permissions.array":    "The permissions must be an array.",
		"permissions.min":      "At least one permission is required.",
		"permissions.*.exists": "The selected permission is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *AssignPermissionRequest) Authorize(c *gin.Context) bool {
	// Only users with 'assign-permissions' permission can assign permissions
	return true // This would check for permission in real implementation
}

// RevokePermissionRequest handles validation for revoking permissions from users
type RevokePermissionRequest struct {
	UserID      string   `json:"user_id" validate:"required,min=26,max=26"`
	Permissions []string `json:"permissions" validate:"required,min=1,dive,min=1"`
}

// Validate validates the request
func (r *RevokePermissionRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate permission IDs are ULIDs
	for _, permID := range r.Permissions {
		if len(permID) != 26 {
			return fmt.Errorf("invalid permission ID format: %s", permID)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *RevokePermissionRequest) Rules() map[string]string {
	return map[string]string{
		"user_id":       "required|exists:users,id",
		"permissions":   "required|array|min:1",
		"permissions.*": "exists:permissions,id",
	}
}

// Messages returns custom validation messages
func (r *RevokePermissionRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required":     "The user ID field is required.",
		"user_id.exists":       "The selected user is invalid.",
		"permissions.required": "The permissions field is required.",
		"permissions.array":    "The permissions must be an array.",
		"permissions.min":      "At least one permission is required.",
		"permissions.*.exists": "The selected permission is invalid.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *RevokePermissionRequest) Authorize(c *gin.Context) bool {
	// Only users with 'revoke-permissions' permission can revoke permissions
	return true // This would check for permission in real implementation
}

// BulkRoleActionRequest handles validation for bulk role actions
type BulkRoleActionRequest struct {
	RoleIDs []string `json:"role_ids" validate:"required,min=1"`
	Action  string   `json:"action" validate:"required,oneof=delete activate deactivate"`
}

// Validate validates the request
func (r *BulkRoleActionRequest) Validate(c *gin.Context) error {
	if err := c.ShouldBindJSON(r); err != nil {
		return err
	}

	response := validation.ValidateStruct(r)
	if !response.Valid {
		return fmt.Errorf("validation failed: %s", response.FirstError)
	}

	// Validate role IDs are ULIDs
	for _, roleID := range r.RoleIDs {
		if len(roleID) != 26 {
			return fmt.Errorf("invalid role ID format: %s", roleID)
		}
	}

	return nil
}

// Rules returns validation rules (Laravel-style)
func (r *BulkRoleActionRequest) Rules() map[string]string {
	return map[string]string{
		"role_ids":   "required|array|min:1",
		"role_ids.*": "exists:roles,id",
		"action":     "required|in:delete,activate,deactivate",
	}
}

// Messages returns custom validation messages
func (r *BulkRoleActionRequest) Messages() map[string]string {
	return map[string]string{
		"role_ids.required": "The role IDs field is required.",
		"role_ids.array":    "The role IDs must be an array.",
		"role_ids.min":      "At least one role ID is required.",
		"role_ids.*.exists": "The selected role is invalid.",
		"action.required":   "The action field is required.",
		"action.in":         "The action must be one of: delete, activate, deactivate.",
	}
}

// Authorize checks if the user is authorized to make this request
func (r *BulkRoleActionRequest) Authorize(c *gin.Context) bool {
	// Only users with appropriate permissions can perform bulk actions
	return true // This would check for permission in real implementation
}
