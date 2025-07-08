package resources

import (
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// UserResource represents a user resource for API responses
type UserResource struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	Avatar          string     `json:"avatar,omitempty"`
	IsActive        bool       `json:"is_active"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	// Conditional fields
	Roles       []RoleResource       `json:"roles,omitempty"`
	Permissions []PermissionResource `json:"permissions,omitempty"`
	Tenants     []TenantResource     `json:"tenants,omitempty"`
}

// UserCollection represents a collection of user resources
type UserCollection struct {
	Data []UserResource `json:"data"`
	Meta interface{}    `json:"meta,omitempty"`
}

// PublicUserResource represents a public user resource with limited fields
type PublicUserResource struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Avatar    string    `json:"avatar,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// SessionResource represents a session resource
type SessionResource struct {
	ID        string    `json:"id"`
	UserAgent *string   `json:"user_agent,omitempty"`
	IPAddress *string   `json:"ip_address,omitempty"`
	Location  *string   `json:"location,omitempty"`
	Device    *string   `json:"device,omitempty"`
	Platform  *string   `json:"platform,omitempty"`
	Browser   *string   `json:"browser,omitempty"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ToUserResource converts a user model to a user resource
func ToUserResource(user *models.User) *UserResource {
	if user == nil {
		return nil
	}

	resource := &UserResource{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerifiedAt: user.EmailVerifiedAt,
		Avatar:          user.Avatar,
		IsActive:        user.IsActive,
		LastLoginAt:     user.LastLoginAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	}

	return resource
}

// ToUserResourceWithRoles converts a user model to a user resource with roles
func ToUserResourceWithRoles(user *models.User) *UserResource {
	resource := ToUserResource(user)
	if resource == nil {
		return nil
	}

	// Convert roles - this would need to be implemented when role resource is available
	// if user.Roles != nil {
	// 	resource.Roles = make([]RoleResource, len(user.Roles))
	// 	for i, role := range user.Roles {
	// 		resource.Roles[i] = *ToRoleResource(&role)
	// 	}
	// }

	return resource
}

// ToUserResourceWithPermissions converts a user model to a user resource with permissions
func ToUserResourceWithPermissions(user *models.User) *UserResource {
	resource := ToUserResource(user)
	if resource == nil {
		return nil
	}

	// Convert permissions - this would need to be implemented when permission resource is available
	// if user.Permissions != nil {
	// 	resource.Permissions = make([]PermissionResource, len(user.Permissions))
	// 	for i, permission := range user.Permissions {
	// 		resource.Permissions[i] = *ToPermissionResource(&permission)
	// 	}
	// }

	return resource
}

// ToUserResourceWithTenants converts a user model to a user resource with tenants
func ToUserResourceWithTenants(user *models.User) *UserResource {
	resource := ToUserResource(user)
	if resource == nil {
		return nil
	}

	// Convert tenants - this would need to be implemented when tenant resource is available
	// if user.Tenants != nil {
	// 	resource.Tenants = make([]TenantResource, len(user.Tenants))
	// 	for i, tenant := range user.Tenants {
	// 		resource.Tenants[i] = *ToTenantResource(&tenant)
	// 	}
	// }

	return resource
}

// ToUserCollection converts a slice of user models to a user collection
func ToUserCollection(users []models.User) *UserCollection {
	collection := &UserCollection{
		Data: make([]UserResource, len(users)),
	}

	for i, user := range users {
		collection.Data[i] = *ToUserResource(&user)
	}

	return collection
}

// ToPublicUserResource converts a user model to a public user resource
func ToPublicUserResource(user *models.User) *PublicUserResource {
	if user == nil {
		return nil
	}

	return &PublicUserResource{
		ID:        user.ID,
		Name:      user.Name,
		Avatar:    user.Avatar,
		CreatedAt: user.CreatedAt,
	}
}

// ToPublicUserCollection converts a slice of user models to a public user collection
func ToPublicUserCollection(users []models.User) []PublicUserResource {
	collection := make([]PublicUserResource, len(users))

	for i, user := range users {
		collection[i] = *ToPublicUserResource(&user)
	}

	return collection
}

// WithRoles adds roles to the user resource
func (r *UserResource) WithRoles(roles []models.Role) *UserResource {
	// This would need to be implemented when role resource is available
	// r.Roles = make([]RoleResource, len(roles))
	// for i, role := range roles {
	// 	r.Roles[i] = *ToRoleResource(&role)
	// }
	return r
}

// WithPermissions adds permissions to the user resource
func (r *UserResource) WithPermissions(permissions []models.Permission) *UserResource {
	// This would need to be implemented when permission resource is available
	// r.Permissions = make([]PermissionResource, len(permissions))
	// for i, permission := range permissions {
	// 	r.Permissions[i] = *ToPermissionResource(&permission)
	// }
	return r
}

// WithTenants adds tenants to the user resource
func (r *UserResource) WithTenants(tenants []models.Tenant) *UserResource {
	// This would need to be implemented when tenant resource is available
	// r.Tenants = make([]TenantResource, len(tenants))
	// for i, tenant := range tenants {
	// 	r.Tenants[i] = *ToTenantResource(&tenant)
	// }
	return r
}

// PaginatedUserCollection represents a paginated collection of user resources
type PaginatedUserCollection struct {
	Data        []UserResource `json:"data"`
	Total       int64          `json:"total"`
	PerPage     int            `json:"per_page"`
	CurrentPage int            `json:"current_page"`
	LastPage    int            `json:"last_page"`
	From        int            `json:"from"`
	To          int            `json:"to"`
}

// ToPaginatedUserCollection converts a pagination result to a paginated user collection
func ToPaginatedUserCollection(result interface{}) *PaginatedUserCollection {
	// This would need to be implemented based on the actual pagination result structure
	// For now, return an empty collection
	return &PaginatedUserCollection{
		Data:        []UserResource{},
		Total:       0,
		PerPage:     10,
		CurrentPage: 1,
		LastPage:    1,
		From:        0,
		To:          0,
	}
}
