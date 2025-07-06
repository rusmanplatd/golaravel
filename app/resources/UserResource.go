package resources

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/resources"
)

// UserResource demonstrates advanced API resource features
type UserResource struct {
	*resources.BaseResource
}

// NewUserResource creates a new user resource
func NewUserResource(user interface{}) *UserResource {
	return &UserResource{
		BaseResource: resources.NewResource(user),
	}
}

// Transform transforms a user model into resource format
func (r *UserResource) Transform(ctx *gin.Context) map[string]interface{} {
	// Get the user data from the resource
	userData := r.BaseResource.ToArray(ctx)

	// Add computed attributes
	userData["full_name"] = r.getFullName(userData)
	userData["avatar_url"] = r.getAvatarUrl(userData)
	userData["is_online"] = r.isOnline(ctx)
	userData["permissions"] = r.getUserPermissions(ctx)

	// Add conditional attributes
	if r.shouldShowEmail(ctx) {
		userData["email_verified"] = r.isEmailVerified(userData)
	}

	if r.shouldShowPrivateInfo(ctx) {
		userData["last_login"] = r.getLastLogin(userData)
		userData["login_count"] = r.getLoginCount(userData)
	}

	return userData
}

// getFullName computes the full name from first and last name
func (r *UserResource) getFullName(userData map[string]interface{}) string {
	firstName, _ := userData["first_name"].(string)
	lastName, _ := userData["last_name"].(string)
	return fmt.Sprintf("%s %s", firstName, lastName)
}

// getAvatarUrl generates avatar URL
func (r *UserResource) getAvatarUrl(userData map[string]interface{}) string {
	if avatar, exists := userData["avatar"]; exists && avatar != nil {
		return fmt.Sprintf("/storage/avatars/%s", avatar)
	}
	return "/images/default-avatar.png"
}

// isOnline checks if user is currently online
func (r *UserResource) isOnline(ctx *gin.Context) bool {
	// This would typically check a cache or database
	// For demonstration, we'll return a mock value
	return true
}

// getUserPermissions gets user permissions
func (r *UserResource) getUserPermissions(ctx *gin.Context) []string {
	// This would typically fetch from database or cache
	// For demonstration, return mock permissions
	return []string{"read", "write", "delete"}
}

// shouldShowEmail checks if email should be shown
func (r *UserResource) shouldShowEmail(ctx *gin.Context) bool {
	// Check if current user can see email
	currentUser := r.getCurrentUser(ctx)
	return currentUser != nil
}

// shouldShowPrivateInfo checks if private info should be shown
func (r *UserResource) shouldShowPrivateInfo(ctx *gin.Context) bool {
	// Check if current user is admin or the user themselves
	currentUser := r.getCurrentUser(ctx)
	return currentUser != nil && r.isAdminOrSelf(currentUser)
}

// isEmailVerified checks if email is verified
func (r *UserResource) isEmailVerified(userData map[string]interface{}) bool {
	if verified, exists := userData["email_verified_at"]; exists {
		return verified != nil
	}
	return false
}

// getLastLogin gets last login time
func (r *UserResource) getLastLogin(userData map[string]interface{}) string {
	if lastLogin, exists := userData["last_login_at"]; exists && lastLogin != nil {
		if t, ok := lastLogin.(time.Time); ok {
			return t.Format(time.RFC3339)
		}
	}
	return ""
}

// getLoginCount gets login count
func (r *UserResource) getLoginCount(userData map[string]interface{}) int {
	if count, exists := userData["login_count"]; exists {
		if c, ok := count.(int); ok {
			return c
		}
	}
	return 0
}

// getCurrentUser gets current authenticated user
func (r *UserResource) getCurrentUser(ctx *gin.Context) interface{} {
	// This would typically get from auth middleware
	if user, exists := ctx.Get("user"); exists {
		return user
	}
	return nil
}

// isAdminOrSelf checks if user is admin or the user themselves
func (r *UserResource) isAdminOrSelf(currentUser interface{}) bool {
	// This would implement actual logic
	return true // Mock implementation
}

// UserResourceWithRelations demonstrates resource with relationships
type UserResourceWithRelations struct {
	*UserResource
}

// NewUserResourceWithRelations creates a user resource with relationships
func NewUserResourceWithRelations(user interface{}) *UserResourceWithRelations {
	return &UserResourceWithRelations{
		UserResource: NewUserResource(user),
	}
}

// Transform transforms user with relationships
func (r *UserResourceWithRelations) Transform(ctx *gin.Context) map[string]interface{} {
	// Get base user data
	userData := r.UserResource.Transform(ctx)

	// Add relationships when loaded
	if r.isRelationshipLoaded("posts") {
		userData["posts"] = r.getPostsResource(ctx)
	}

	if r.isRelationshipLoaded("profile") {
		userData["profile"] = r.getProfileResource(ctx)
	}

	if r.isRelationshipLoaded("roles") {
		userData["roles"] = r.getRolesResource(ctx)
	}

	return userData
}

// isRelationshipLoaded checks if a relationship is loaded
func (r *UserResourceWithRelations) isRelationshipLoaded(relationship string) bool {
	// This would check if the relationship is loaded in the model
	// For demonstration, we'll return true
	return true
}

// getPostsResource gets posts as resource collection
func (r *UserResourceWithRelations) getPostsResource(ctx *gin.Context) interface{} {
	// This would get posts from the user model
	// For demonstration, return mock data
	posts := []map[string]interface{}{
		{"id": "1", "title": "First Post", "content": "Content here"},
		{"id": "2", "title": "Second Post", "content": "More content"},
	}

	collection := resources.NewAdvancedCollection(posts)
	collection.Collects(func(post interface{}) resources.APIResource {
		return resources.NewResource(post)
	})

	return collection.ToArray(ctx)
}

// getProfileResource gets profile as resource
func (r *UserResourceWithRelations) getProfileResource(ctx *gin.Context) interface{} {
	// This would get profile from the user model
	profile := map[string]interface{}{
		"bio":      "User bio here",
		"website":  "https://example.com",
		"location": "New York",
	}

	resource := resources.NewResource(profile)
	return resource.ToArray(ctx)
}

// getRolesResource gets roles as resource collection
func (r *UserResourceWithRelations) getRolesResource(ctx *gin.Context) interface{} {
	// This would get roles from the user model
	roles := []map[string]interface{}{
		{"id": "1", "name": "admin", "permissions": []string{"all"}},
		{"id": "2", "name": "user", "permissions": []string{"read"}},
	}

	collection := resources.NewAdvancedCollection(roles)
	return collection.ToArray(ctx)
}

// UserCollection demonstrates advanced collection features
type UserCollection struct {
	*resources.AdvancedCollection
}

// NewUserCollection creates a new user collection
func NewUserCollection(users interface{}) *UserCollection {
	collection := resources.NewAdvancedCollection(users)
	collection.Collects(func(user interface{}) resources.APIResource {
		return NewUserResource(user)
	})

	return &UserCollection{
		AdvancedCollection: collection,
	}
}

// WithMeta adds metadata to the collection
func (uc *UserCollection) WithMeta(meta map[string]interface{}) *UserCollection {
	for key, value := range meta {
		uc.AddMeta(key, value)
	}
	return uc
}

// WithStats adds statistics to the collection
func (uc *UserCollection) WithStats() *UserCollection {
	uc.AddMeta("total_active", 150)
	uc.AddMeta("total_verified", 120)
	uc.AddMeta("total_online", 25)
	return uc
}

// Factory functions for easy resource creation

// CreateUserResource creates a user resource with standard features
func CreateUserResource(user interface{}) resources.APIResource {
	return NewUserResource(user)
}

// CreateUserResourceWithRelations creates a user resource with relationships
func CreateUserResourceWithRelations(user interface{}) resources.APIResource {
	return NewUserResourceWithRelations(user)
}

// CreateUserResourceWithHiddenFields creates a user resource with hidden sensitive fields
func CreateUserResourceWithHiddenFields(user interface{}) resources.APIResource {
	return resources.WithHidden(user, "password", "remember_token", "email_verified_at")
}

// CreateUserResourceWithLinks creates a user resource with HATEOAS links
func CreateUserResourceWithLinks(user interface{}) resources.APIResource {
	return resources.WithLinks(user, map[string]string{
		"self":    "/api/users/{id}",
		"edit":    "/api/users/{id}/edit",
		"delete":  "/api/users/{id}",
		"profile": "/api/users/{id}/profile",
	})
}

// CreateUserResourceWithPivot creates a user resource with pivot data
func CreateUserResourceWithPivot(user interface{}, pivotData map[string]interface{}) resources.APIResource {
	return resources.WithPivot(user, pivotData)
}

// CreateUserResourceWithState creates a user resource with computed state
func CreateUserResourceWithState(user interface{}) resources.APIResource {
	computed := map[string]func(*gin.Context, interface{}) interface{}{
		"is_online": func(ctx *gin.Context, user interface{}) interface{} {
			// Check if user is online
			return true
		},
		"unread_notifications": func(ctx *gin.Context, user interface{}) interface{} {
			// Count unread notifications
			return 5
		},
		"subscription_status": func(ctx *gin.Context, user interface{}) interface{} {
			// Check subscription status
			return "active"
		},
	}

	return resources.WithComputed(user, computed)
}

// CreateUserCollection creates a user collection with standard features
func CreateUserCollection(users interface{}) resources.ResourceCollection {
	return NewUserCollection(users)
}

// CreateUserCollectionWithStats creates a user collection with statistics
func CreateUserCollectionWithStats(users interface{}) resources.ResourceCollection {
	collection := NewUserCollection(users)
	collection.WithStats()
	return collection
}

// Register user resources with the global factory
func init() {
	resources.RegisterResource("user", CreateUserResource)
	resources.RegisterResource("user_with_relations", CreateUserResourceWithRelations)
	resources.RegisterResource("user_with_hidden", CreateUserResourceWithHiddenFields)
	resources.RegisterResource("user_with_links", CreateUserResourceWithLinks)
	resources.RegisterResource("user_with_state", CreateUserResourceWithState)
}
