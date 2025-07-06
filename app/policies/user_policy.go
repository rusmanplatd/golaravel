package policies

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// UserPolicy handles authorization for user-related actions
type UserPolicy struct{}

// NewUserPolicy creates a new user policy
func NewUserPolicy() *UserPolicy {
	return &UserPolicy{}
}

// GetPolicies returns all policy methods
func (p *UserPolicy) GetPolicies() map[string]validation.PolicyCallback {
	return map[string]validation.PolicyCallback{
		"viewAny":     p.ViewAny,
		"view":        p.View,
		"create":      p.Create,
		"update":      p.Update,
		"delete":      p.Delete,
		"restore":     p.Restore,
		"forceDelete": p.ForceDelete,
	}
}

// ViewAny determines if the user can view any users
func (p *UserPolicy) ViewAny(ctx *gin.Context, arguments ...interface{}) bool {
	// Check if user is authenticated
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Admin can view any users
	if validation.HasRole(ctx, "admin") {
		return true
	}

	// Users with 'view-users' permission can view users
	return validation.HasPermission(ctx, "view-users")
}

// View determines if the user can view a specific user
func (p *UserPolicy) View(ctx *gin.Context, arguments ...interface{}) bool {
	// Check if user is authenticated
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Get current user ID
	currentUserID, exists := validation.GetUserID(ctx)
	if !exists {
		return false
	}

	// If no target user is specified, allow viewing own profile
	if len(arguments) == 0 {
		return true
	}

	// Get target user from arguments
	var targetUser *models.User
	if len(arguments) > 0 {
		if user, ok := arguments[0].(*models.User); ok {
			targetUser = user
		} else if userID, ok := arguments[0].(string); ok {
			// If only user ID is provided, users can view their own profile
			return currentUserID == userID || validation.HasRole(ctx, "admin")
		}
	}

	if targetUser == nil {
		return false
	}

	// Users can view their own profile
	if currentUserID == targetUser.ID {
		return true
	}

	// Admin can view any user
	if validation.HasRole(ctx, "admin") {
		return true
	}

	// Users with 'view-users' permission can view users
	return validation.HasPermission(ctx, "view-users")
}

// Create determines if the user can create users
func (p *UserPolicy) Create(ctx *gin.Context, arguments ...interface{}) bool {
	// Check if user is authenticated
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Admin can create users
	if validation.HasRole(ctx, "admin") {
		return true
	}

	// Users with 'create-users' permission can create users
	return validation.HasPermission(ctx, "create-users")
}

// Update determines if the user can update a specific user
func (p *UserPolicy) Update(ctx *gin.Context, arguments ...interface{}) bool {
	// Check if user is authenticated
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Get current user ID
	currentUserID, exists := validation.GetUserID(ctx)
	if !exists {
		return false
	}

	// If no target user is specified, allow updating own profile
	if len(arguments) == 0 {
		return true
	}

	// Get target user from arguments
	var targetUser *models.User
	if len(arguments) > 0 {
		if user, ok := arguments[0].(*models.User); ok {
			targetUser = user
		} else if userID, ok := arguments[0].(string); ok {
			// If only user ID is provided, users can update their own profile
			return currentUserID == userID || validation.HasRole(ctx, "admin")
		}
	}

	if targetUser == nil {
		return false
	}

	// Users can update their own profile
	if currentUserID == targetUser.ID {
		return true
	}

	// Admin can update any user
	if validation.HasRole(ctx, "admin") {
		return true
	}

	// Users with 'update-users' permission can update users
	return validation.HasPermission(ctx, "update-users")
}

// Delete determines if the user can delete a specific user
func (p *UserPolicy) Delete(ctx *gin.Context, arguments ...interface{}) bool {
	// Check if user is authenticated
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Get current user ID
	currentUserID, exists := validation.GetUserID(ctx)
	if !exists {
		return false
	}

	// Get target user from arguments
	var targetUser *models.User
	if len(arguments) > 0 {
		if user, ok := arguments[0].(*models.User); ok {
			targetUser = user
		} else if userID, ok := arguments[0].(string); ok {
			// Users cannot delete themselves
			if currentUserID == userID {
				return false
			}
			// Only admin can delete users by ID
			return validation.HasRole(ctx, "admin")
		}
	}

	if targetUser == nil {
		return false
	}

	// Users cannot delete themselves
	if currentUserID == targetUser.ID {
		return false
	}

	// Admin can delete any user
	if validation.HasRole(ctx, "admin") {
		return true
	}

	// Users with 'delete-users' permission can delete users
	return validation.HasPermission(ctx, "delete-users")
}

// Restore determines if the user can restore a specific user
func (p *UserPolicy) Restore(ctx *gin.Context, arguments ...interface{}) bool {
	// Check if user is authenticated
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Only admin can restore users
	if validation.HasRole(ctx, "admin") {
		return true
	}

	// Users with 'restore-users' permission can restore users
	return validation.HasPermission(ctx, "restore-users")
}

// ForceDelete determines if the user can permanently delete a specific user
func (p *UserPolicy) ForceDelete(ctx *gin.Context, arguments ...interface{}) bool {
	// Check if user is authenticated
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Only admin can force delete users
	if validation.HasRole(ctx, "admin") {
		return true
	}

	// Users with 'force-delete-users' permission can force delete users
	return validation.HasPermission(ctx, "force-delete-users")
}

// Helper methods for common authorization patterns

// CanViewProfile checks if the user can view a profile
func (p *UserPolicy) CanViewProfile(ctx *gin.Context, userID string) bool {
	return p.View(ctx, userID)
}

// CanEditProfile checks if the user can edit a profile
func (p *UserPolicy) CanEditProfile(ctx *gin.Context, userID string) bool {
	return p.Update(ctx, userID)
}

// CanDeleteProfile checks if the user can delete a profile
func (p *UserPolicy) CanDeleteProfile(ctx *gin.Context, userID string) bool {
	return p.Delete(ctx, userID)
}

// IsOwner checks if the current user is the owner of the profile
func (p *UserPolicy) IsOwner(ctx *gin.Context, userID string) bool {
	currentUserID, exists := validation.GetUserID(ctx)
	if !exists {
		return false
	}
	return currentUserID == userID
}

// IsAdmin checks if the current user is an admin
func (p *UserPolicy) IsAdmin(ctx *gin.Context) bool {
	return validation.HasRole(ctx, "admin")
}

// HasUserManagementPermission checks if the user has any user management permission
func (p *UserPolicy) HasUserManagementPermission(ctx *gin.Context) bool {
	return validation.HasAnyPermission(ctx, []string{
		"view-users",
		"create-users",
		"update-users",
		"delete-users",
		"restore-users",
		"force-delete-users",
	})
}

// CanManageUsers checks if the user can manage users
func (p *UserPolicy) CanManageUsers(ctx *gin.Context) bool {
	return p.IsAdmin(ctx) || p.HasUserManagementPermission(ctx)
}

// CanAccessUserManagement checks if the user can access user management features
func (p *UserPolicy) CanAccessUserManagement(ctx *gin.Context) bool {
	return p.ViewAny(ctx) || p.CanManageUsers(ctx)
}

// Register registers the user policy globally
func (p *UserPolicy) Register() {
	validation.RegisterPolicy("user", p)
}

// Initialize and register the user policy
func init() {
	userPolicy := NewUserPolicy()
	userPolicy.Register()
}
