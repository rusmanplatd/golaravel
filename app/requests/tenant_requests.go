package requests

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// CreateTenantRequest represents a tenant creation request
type CreateTenantRequest struct {
	*validation.BaseFormRequest
	Name        string     `json:"name" validate:"required,min=2,max=255"`
	Slug        string     `json:"slug" validate:"required,min=2,max=255,alphanum"`
	Domain      string     `json:"domain,omitempty" validate:"omitempty,fqdn"`
	Description string     `json:"description,omitempty" validate:"omitempty,max=1000"`
	Logo        string     `json:"logo,omitempty" validate:"omitempty,url"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// NewCreateTenantRequest creates a new CreateTenantRequest instance
func NewCreateTenantRequest() *CreateTenantRequest {
	return &CreateTenantRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *CreateTenantRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "required|string|min:2|max:255",
		"slug":        "required|string|min:2|max:255|alpha_dash|unique:tenants,slug",
		"domain":      "sometimes|string|fqdn|unique:tenants,domain",
		"description": "sometimes|string|max:1000",
		"logo":        "sometimes|string|url",
		"expires_at":  "sometimes|date",
	}
}

// Messages returns custom validation messages
func (r *CreateTenantRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":   "The :attribute field is required.",
		"name.min":        "The :attribute must be at least :min characters.",
		"name.max":        "The :attribute may not be greater than :max characters.",
		"slug.required":   "The :attribute field is required.",
		"slug.min":        "The :attribute must be at least :min characters.",
		"slug.max":        "The :attribute may not be greater than :max characters.",
		"slug.alpha_dash": "The :attribute may only contain letters, numbers, dashes and underscores.",
		"slug.unique":     "The :attribute has already been taken.",
		"domain.fqdn":     "The :attribute must be a valid domain name.",
		"domain.unique":   "The :attribute has already been taken.",
		"description.max": "The :attribute may not be greater than :max characters.",
		"logo.url":        "The :attribute must be a valid URL.",
		"expires_at.date": "The :attribute must be a valid date.",
	}
}

// Attributes returns custom attribute names
func (r *CreateTenantRequest) Attributes() map[string]string {
	return map[string]string{
		"name":        "tenant name",
		"slug":        "tenant slug",
		"domain":      "domain",
		"description": "description",
		"logo":        "logo URL",
		"expires_at":  "expiration date",
	}
}

// Authorize determines if the user is authorized to make this request
func (r *CreateTenantRequest) Authorize(ctx *gin.Context) bool {
	// User must be authenticated to create a tenant
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Additional authorization logic can be added here
	// For example, check if user has permission to create tenants
	return validation.HasPermission(ctx, "create-tenants") || validation.HasRole(ctx, "admin")
}

// UpdateTenantRequest represents a tenant update request
type UpdateTenantRequest struct {
	*validation.BaseFormRequest
	Name        *string    `json:"name,omitempty" validate:"omitempty,min=2,max=255"`
	Slug        *string    `json:"slug,omitempty" validate:"omitempty,min=2,max=255,alphanum"`
	Domain      *string    `json:"domain,omitempty" validate:"omitempty,fqdn"`
	Description *string    `json:"description,omitempty" validate:"omitempty,max=1000"`
	Logo        *string    `json:"logo,omitempty" validate:"omitempty,url"`
	IsActive    *bool      `json:"is_active,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

// NewUpdateTenantRequest creates a new UpdateTenantRequest instance
func NewUpdateTenantRequest() *UpdateTenantRequest {
	return &UpdateTenantRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *UpdateTenantRequest) Rules() map[string]string {
	return map[string]string{
		"name":        "sometimes|string|min:2|max:255",
		"slug":        "sometimes|string|min:2|max:255|alpha_dash",
		"domain":      "sometimes|string|fqdn",
		"description": "sometimes|string|max:1000",
		"logo":        "sometimes|string|url",
		"is_active":   "sometimes|boolean",
		"expires_at":  "sometimes|date",
	}
}

// Messages returns custom validation messages
func (r *UpdateTenantRequest) Messages() map[string]string {
	return map[string]string{
		"name.min":          "The :attribute must be at least :min characters.",
		"name.max":          "The :attribute may not be greater than :max characters.",
		"slug.min":          "The :attribute must be at least :min characters.",
		"slug.max":          "The :attribute may not be greater than :max characters.",
		"slug.alpha_dash":   "The :attribute may only contain letters, numbers, dashes and underscores.",
		"domain.fqdn":       "The :attribute must be a valid domain name.",
		"description.max":   "The :attribute may not be greater than :max characters.",
		"logo.url":          "The :attribute must be a valid URL.",
		"is_active.boolean": "The :attribute field must be true or false.",
		"expires_at.date":   "The :attribute must be a valid date.",
	}
}

// Attributes returns custom attribute names
func (r *UpdateTenantRequest) Attributes() map[string]string {
	return map[string]string{
		"name":        "tenant name",
		"slug":        "tenant slug",
		"domain":      "domain",
		"description": "description",
		"logo":        "logo URL",
		"is_active":   "active status",
		"expires_at":  "expiration date",
	}
}

// Authorize determines if the user is authorized to make this request
func (r *UpdateTenantRequest) Authorize(ctx *gin.Context) bool {
	// User must be authenticated to update a tenant
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Check if user has permission to update tenants
	if validation.HasPermission(ctx, "update-tenants") || validation.HasRole(ctx, "admin") {
		return true
	}

	// Check if user is owner/admin of the specific tenant
	tenantID := ctx.Param("tenant_id")
	if tenantID != "" {
		return validation.HasTenantRole(ctx, tenantID, "owner") || validation.HasTenantRole(ctx, tenantID, "admin")
	}

	return false
}

// DeleteTenantRequest represents a tenant deletion request
type DeleteTenantRequest struct {
	*validation.BaseFormRequest
	Force bool `json:"force,omitempty"`
}

// NewDeleteTenantRequest creates a new DeleteTenantRequest instance
func NewDeleteTenantRequest() *DeleteTenantRequest {
	return &DeleteTenantRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *DeleteTenantRequest) Rules() map[string]string {
	return map[string]string{
		"force": "sometimes|boolean",
	}
}

// Messages returns custom validation messages
func (r *DeleteTenantRequest) Messages() map[string]string {
	return map[string]string{
		"force.boolean": "The :attribute field must be true or false.",
	}
}

// Attributes returns custom attribute names
func (r *DeleteTenantRequest) Attributes() map[string]string {
	return map[string]string{
		"force": "force deletion",
	}
}

// Authorize determines if the user is authorized to make this request
func (r *DeleteTenantRequest) Authorize(ctx *gin.Context) bool {
	// User must be authenticated to delete a tenant
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Check if user has permission to delete tenants
	if validation.HasPermission(ctx, "delete-tenants") || validation.HasRole(ctx, "admin") {
		return true
	}

	// Check if user is owner of the specific tenant
	tenantID := ctx.Param("tenant_id")
	if tenantID != "" {
		return validation.HasTenantRole(ctx, tenantID, "owner")
	}

	return false
}

// AddUserToTenantRequest represents a request to add a user to a tenant
type AddUserToTenantRequest struct {
	*validation.BaseFormRequest
	UserID string `json:"user_id" validate:"required"`
	Role   string `json:"role" validate:"required,oneof=owner admin member viewer"`
}

// NewAddUserToTenantRequest creates a new AddUserToTenantRequest instance
func NewAddUserToTenantRequest() *AddUserToTenantRequest {
	return &AddUserToTenantRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *AddUserToTenantRequest) Rules() map[string]string {
	return map[string]string{
		"user_id": "required|string|exists:users,id",
		"role":    "required|string|in:owner,admin,member,viewer",
	}
}

// Messages returns custom validation messages
func (r *AddUserToTenantRequest) Messages() map[string]string {
	return map[string]string{
		"user_id.required": "The :attribute field is required.",
		"user_id.exists":   "The selected :attribute is invalid.",
		"role.required":    "The :attribute field is required.",
		"role.in":          "The :attribute must be one of: owner, admin, member, viewer.",
	}
}

// Attributes returns custom attribute names
func (r *AddUserToTenantRequest) Attributes() map[string]string {
	return map[string]string{
		"user_id": "user",
		"role":    "role",
	}
}

// Authorize determines if the user is authorized to make this request
func (r *AddUserToTenantRequest) Authorize(ctx *gin.Context) bool {
	// User must be authenticated to add users to a tenant
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Check if user has permission to manage tenant users
	if validation.HasPermission(ctx, "manage-tenant-users") || validation.HasRole(ctx, "admin") {
		return true
	}

	// Check if user is owner/admin of the specific tenant
	tenantID := ctx.Param("tenant_id")
	if tenantID != "" {
		return validation.HasTenantRole(ctx, tenantID, "owner") || validation.HasTenantRole(ctx, tenantID, "admin")
	}

	return false
}

// RemoveUserFromTenantRequest represents a request to remove a user from a tenant
type RemoveUserFromTenantRequest struct {
	*validation.BaseFormRequest
}

// NewRemoveUserFromTenantRequest creates a new RemoveUserFromTenantRequest instance
func NewRemoveUserFromTenantRequest() *RemoveUserFromTenantRequest {
	return &RemoveUserFromTenantRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *RemoveUserFromTenantRequest) Rules() map[string]string {
	return map[string]string{}
}

// Authorize determines if the user is authorized to make this request
func (r *RemoveUserFromTenantRequest) Authorize(ctx *gin.Context) bool {
	// User must be authenticated to remove users from a tenant
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Check if user has permission to manage tenant users
	if validation.HasPermission(ctx, "manage-tenant-users") || validation.HasRole(ctx, "admin") {
		return true
	}

	// Check if user is owner/admin of the specific tenant
	tenantID := ctx.Param("tenant_id")
	userID := ctx.Param("user_id")
	currentUserID, _ := validation.GetUserID(ctx)

	if tenantID != "" {
		// Users can remove themselves from a tenant
		if userID == currentUserID {
			return true
		}

		// Owners/admins can remove other users
		return validation.HasTenantRole(ctx, tenantID, "owner") || validation.HasTenantRole(ctx, tenantID, "admin")
	}

	return false
}
