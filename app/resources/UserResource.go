package resources

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// UserResource represents a user API resource
type UserResource struct {
	*resources.BaseJsonResource
}

// NewUserResource creates a new user resource
func NewUserResource(user *models.User) *UserResource {
	return &UserResource{
		BaseJsonResource: resources.NewJsonResource(user),
	}
}

// ToArray converts the user resource to an array
func (ur *UserResource) ToArray(ctx *gin.Context) map[string]interface{} {
	user, ok := ur.GetResource().(*models.User)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":                user.ID,
		"name":              user.Name,
		"email":             user.Email,
		"email_verified_at": ur.formatDate(user.EmailVerifiedAt),
		"avatar":            user.Avatar,
		"is_active":         user.IsActive,
		"created_at":        user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		"updated_at":        user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),

		// Conditional attributes
		"roles":            ur.whenLoaded("roles", ur.getRoles(ctx, user)),
		"permissions":      ur.whenLoaded("permissions", ur.getPermissions(ctx, user)),
		"profile_complete": ur.isProfileComplete(user),
		"last_login_at":    ur.formatDate(user.LastLoginAt),

		// Admin-only attributes
		"created_by": ur.whenAdmin(ctx, user.CreatedBy),
		"updated_by": ur.whenAdmin(ctx, user.UpdatedBy),
		"deleted_at": ur.whenAdmin(ctx, ur.formatDate(user.DeletedAt)),
		"deleted_by": ur.whenAdmin(ctx, user.DeletedBy),
	}
}

// With adds additional data to the resource
func (ur *UserResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"meta": map[string]interface{}{
			"resource_type": "user",
			"version":       "1.0",
		},
	}
}

// Helper methods

// formatDate formats a date pointer
func (ur *UserResource) formatDate(date interface{}) interface{} {
	if date == nil {
		return nil
	}

	switch d := date.(type) {
	case *string:
		if d == nil {
			return nil
		}
		return *d
	default:
		return date
	}
}

// whenLoaded includes data when relationship is loaded
func (ur *UserResource) whenLoaded(relationship string, value interface{}) interface{} {
	// In a real implementation, you would check if the relationship is loaded
	// For now, we'll return the value if it's not nil
	if value == nil {
		return nil
	}
	return value
}

// whenAdmin includes data only for admin users
func (ur *UserResource) whenAdmin(ctx *gin.Context, value interface{}) interface{} {
	userRole, exists := ctx.Get("user_role")
	if !exists || userRole != "admin" {
		return nil
	}
	return value
}

// isProfileComplete checks if user profile is complete
func (ur *UserResource) isProfileComplete(user *models.User) bool {
	return user.Name != "" && user.Email != "" && user.Avatar != ""
}

// getRoles gets user roles (would typically come from database relationship)
func (ur *UserResource) getRoles(ctx *gin.Context, user *models.User) interface{} {
	// This would typically be loaded from the database
	// For now, return nil to indicate not loaded
	return nil
}

// getPermissions gets user permissions (would typically come from database relationship)
func (ur *UserResource) getPermissions(ctx *gin.Context, user *models.User) interface{} {
	// This would typically be loaded from the database
	// For now, return nil to indicate not loaded
	return nil
}

// UserCollection represents a collection of user resources
type UserCollection struct {
	*resources.BaseResourceCollection
}

// NewUserCollection creates a new user collection
func NewUserCollection(users []*models.User) *UserCollection {
	return &UserCollection{
		BaseResourceCollection: resources.NewResourceCollection(users),
	}
}

// CollectResource processes each user in the collection
func (uc *UserCollection) CollectResource(ctx *gin.Context, resource interface{}) resources.JsonResource {
	if user, ok := resource.(*models.User); ok {
		return NewUserResource(user)
	}
	return resources.NewJsonResource(resource)
}

// UserPaginatedCollection represents a paginated collection of user resources
type UserPaginatedCollection struct {
	*resources.PaginatedResourceCollection
}

// NewUserPaginatedCollection creates a new paginated user collection
func NewUserPaginatedCollection(users []*models.User, pagination *resources.PaginationMeta) *UserPaginatedCollection {
	collection := resources.NewPaginatedResourceCollection(users, pagination)
	collection.SetCollects(func(ctx *gin.Context, resource interface{}) resources.JsonResource {
		if user, ok := resource.(*models.User); ok {
			return NewUserResource(user)
		}
		return resources.NewJsonResource(resource)
	})

	return &UserPaginatedCollection{
		PaginatedResourceCollection: collection,
	}
}

// PublicUserResource represents a public user resource (limited data)
type PublicUserResource struct {
	*resources.BaseJsonResource
}

// NewPublicUserResource creates a new public user resource
func NewPublicUserResource(user *models.User) *PublicUserResource {
	return &PublicUserResource{
		BaseJsonResource: resources.NewJsonResource(user),
	}
}

// ToArray converts the public user resource to an array
func (pur *PublicUserResource) ToArray(ctx *gin.Context) map[string]interface{} {
	user, ok := pur.GetResource().(*models.User)
	if !ok {
		return map[string]interface{}{}
	}

	return map[string]interface{}{
		"id":         user.ID,
		"name":       user.Name,
		"avatar":     user.Avatar,
		"created_at": user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
}

// AuthUserResource represents an authenticated user resource (includes sensitive data)
type AuthUserResource struct {
	*UserResource
}

// NewAuthUserResource creates a new authenticated user resource
func NewAuthUserResource(user *models.User) *AuthUserResource {
	return &AuthUserResource{
		UserResource: NewUserResource(user),
	}
}

// ToArray converts the authenticated user resource to an array
func (aur *AuthUserResource) ToArray(ctx *gin.Context) map[string]interface{} {
	// Get base user data
	data := aur.UserResource.ToArray(ctx)

	// Add sensitive data for authenticated user
	user, ok := aur.GetResource().(*models.User)
	if !ok {
		return data
	}

	// Add additional authenticated user data
	data["email_verified"] = user.EmailVerifiedAt != nil
	data["two_factor_enabled"] = false // Would come from user settings
	data["notification_preferences"] = map[string]interface{}{
		"email_notifications": true,
		"push_notifications":  true,
		"sms_notifications":   false,
	}

	return data
}

// Helper functions for creating user resources

// MakeUserResource creates a user resource
func MakeUserResource(user *models.User) resources.JsonResource {
	return NewUserResource(user)
}

// MakePublicUserResource creates a public user resource
func MakePublicUserResource(user *models.User) resources.JsonResource {
	return NewPublicUserResource(user)
}

// MakeAuthUserResource creates an authenticated user resource
func MakeAuthUserResource(user *models.User) resources.JsonResource {
	return NewAuthUserResource(user)
}

// MakeUserCollection creates a user collection
func MakeUserCollection(users []*models.User) resources.ResourceCollection {
	return NewUserCollection(users)
}

// MakeUserPaginatedCollection creates a paginated user collection
func MakeUserPaginatedCollection(users []*models.User, pagination *resources.PaginationMeta) *UserPaginatedCollection {
	return NewUserPaginatedCollection(users, pagination)
}
