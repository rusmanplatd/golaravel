package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// UserController handles HTTP requests for users
type UserController struct {
	userService services.UserServiceInterface
}

// NewUserController creates a new UserController instance
func NewUserController(userService services.UserServiceInterface) *UserController {
	return &UserController{
		userService: userService,
	}
}

// Index returns a list of users with pagination
func (c *UserController) Index(ctx *gin.Context) {
	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// Get users from service
	result, err := c.userService.GetUsersWithPagination(page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch users")
		return
	}

	helpers.Success(ctx, gin.H{
		"users": result.Data,
		"pagination": gin.H{
			"total":        result.Total,
			"per_page":     result.PerPage,
			"current_page": result.CurrentPage,
			"last_page":    result.LastPage,
			"from":         result.From,
			"to":           result.To,
		},
	})
}

// Show returns a specific user
func (c *UserController) Show(ctx *gin.Context) {
	id := ctx.Param("id")

	user, err := c.userService.GetUserByID(id)
	if err != nil {
		helpers.NotFound(ctx, "User not found")
		return
	}

	helpers.Success(ctx, gin.H{"user": user})
}

// Store creates a new user
func (c *UserController) Store(ctx *gin.Context) {
	var req services.RegisterRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	// Create user through service
	createdUser, err := c.userService.Register(&req)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Created(ctx, gin.H{"user": createdUser})
}

// Update updates an existing user
func (c *UserController) Update(ctx *gin.Context) {
	id := ctx.Param("id")

	var req services.UpdateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	// Update user through service
	updatedUser, err := c.userService.UpdateUser(id, &req)
	if err != nil {
		if err.Error() == "user not found" {
			helpers.NotFound(ctx, "User not found")
			return
		}
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Updated(ctx, gin.H{"user": updatedUser})
}

// Destroy deletes a user (deactivate)
func (c *UserController) Destroy(ctx *gin.Context) {
	id := ctx.Param("id")

	// Check if user exists
	_, err := c.userService.GetUserByID(id)
	if err != nil {
		helpers.NotFound(ctx, "User not found")
		return
	}

	// Deactivate user through service
	err = c.userService.DeactivateUser(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to deactivate user")
		return
	}

	helpers.Deleted(ctx)
}

// Activate activates a deactivated user
func (c *UserController) Activate(ctx *gin.Context) {
	id := ctx.Param("id")

	err := c.userService.ActivateUser(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to activate user")
		return
	}

	helpers.Success(ctx, gin.H{"message": "User activated successfully"})
}

// ChangePassword changes a user's password
func (c *UserController) ChangePassword(ctx *gin.Context) {
	id := ctx.Param("id")

	var req services.ChangePasswordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.ChangePassword(id, &req)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Password changed successfully"})
}

// ResetPassword resets a user's password (admin action)
func (c *UserController) ResetPassword(ctx *gin.Context) {
	id := ctx.Param("id")

	var req struct {
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.AdminResetPassword(id, req.NewPassword)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Password reset successfully"})
}

// GetUserRoles returns a user's roles
func (c *UserController) GetUserRoles(ctx *gin.Context) {
	id := ctx.Param("id")

	roles, err := c.userService.GetUserRoles(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user roles")
		return
	}

	helpers.Success(ctx, gin.H{"roles": roles})
}

// AssignRole assigns a role to a user
func (c *UserController) AssignRole(ctx *gin.Context) {
	userID := ctx.Param("id")

	var req struct {
		RoleID string `json:"role_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.AssignRole(userID, req.RoleID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Role assigned successfully"})
}

// RemoveRole removes a role from a user
func (c *UserController) RemoveRole(ctx *gin.Context) {
	userID := ctx.Param("id")
	roleID := ctx.Param("roleId")

	err := c.userService.RemoveRole(userID, roleID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Role removed successfully"})
}

// SyncUserRoles syncs user roles (replaces all existing roles)
func (c *UserController) SyncUserRoles(ctx *gin.Context) {
	userID := ctx.Param("id")

	var req struct {
		RoleIDs []string `json:"role_ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.SyncUserRoles(userID, req.RoleIDs)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "User roles synced successfully"})
}

// GetUserPermissions returns a user's permissions
func (c *UserController) GetUserPermissions(ctx *gin.Context) {
	id := ctx.Param("id")

	permissions, err := c.userService.GetUserPermissions(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user permissions")
		return
	}

	helpers.Success(ctx, gin.H{"permissions": permissions})
}

// GetUserDirectPermissions returns a user's direct permissions
func (c *UserController) GetUserDirectPermissions(ctx *gin.Context) {
	id := ctx.Param("id")

	permissions, err := c.userService.GetUserDirectPermissions(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user direct permissions")
		return
	}

	helpers.Success(ctx, gin.H{"permissions": permissions})
}

// GetUserPermissionsViaRoles returns permissions user has via roles
func (c *UserController) GetUserPermissionsViaRoles(ctx *gin.Context) {
	id := ctx.Param("id")

	permissions, err := c.userService.GetUserPermissionsViaRoles(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user permissions via roles")
		return
	}

	helpers.Success(ctx, gin.H{"permissions": permissions})
}

// AssignPermission assigns a permission to a user
func (c *UserController) AssignPermission(ctx *gin.Context) {
	userID := ctx.Param("id")

	var req struct {
		PermissionID string `json:"permission_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.GivePermissionToUser(userID, req.PermissionID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Permission assigned successfully"})
}

// RemovePermission removes a permission from a user
func (c *UserController) RemovePermission(ctx *gin.Context) {
	userID := ctx.Param("id")
	permissionID := ctx.Param("permissionId")

	err := c.userService.RevokePermissionFromUser(userID, permissionID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Permission removed successfully"})
}

// SyncUserPermissions syncs user permissions
func (c *UserController) SyncUserPermissions(ctx *gin.Context) {
	userID := ctx.Param("id")

	var req struct {
		PermissionIDs []string `json:"permission_ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.SyncUserPermissions(userID, req.PermissionIDs)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "User permissions synced successfully"})
}

// GetProfile returns a user's profile
func (c *UserController) GetProfile(ctx *gin.Context) {
	id := ctx.Param("id")

	user, err := c.userService.GetUserByID(id)
	if err != nil {
		helpers.NotFound(ctx, "User not found")
		return
	}

	helpers.Success(ctx, gin.H{"profile": user})
}

// UpdateProfile updates a user's profile
func (c *UserController) UpdateProfile(ctx *gin.Context) {
	id := ctx.Param("id")

	var req services.UpdateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	updatedUser, err := c.userService.UpdateUser(id, &req)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"profile": updatedUser})
}

// UpdateAvatar updates a user's avatar
func (c *UserController) UpdateAvatar(ctx *gin.Context) {
	id := ctx.Param("id")

	var req struct {
		Avatar string `json:"avatar" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.UpdateUserAvatar(id, req.Avatar)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Avatar updated successfully"})
}

// GetUserStats returns user statistics
func (c *UserController) GetUserStats(ctx *gin.Context) {
	stats, err := c.userService.GetUserStats()
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user statistics")
		return
	}

	helpers.Success(ctx, gin.H{"stats": stats})
}

// SearchUsers searches for users
func (c *UserController) SearchUsers(ctx *gin.Context) {
	query := ctx.Query("q")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	result, err := c.userService.SearchUsers(query, page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to search users")
		return
	}

	helpers.Success(ctx, result)
}

// ExportUsers exports users data
func (c *UserController) ExportUsers(ctx *gin.Context) {
	format := ctx.DefaultQuery("format", "csv")

	data, err := c.userService.ExportUsers(format)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to export users")
		return
	}

	helpers.Success(ctx, gin.H{"data": data})
}

// BulkActivateUsers activates multiple users
func (c *UserController) BulkActivateUsers(ctx *gin.Context) {
	var req struct {
		UserIDs []string `json:"user_ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.BulkActivateUsers(req.UserIDs)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Users activated successfully"})
}

// BulkDeactivateUsers deactivates multiple users
func (c *UserController) BulkDeactivateUsers(ctx *gin.Context) {
	var req struct {
		UserIDs []string `json:"user_ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.BulkDeactivateUsers(req.UserIDs)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Users deactivated successfully"})
}

// BulkAssignRole assigns a role to multiple users
func (c *UserController) BulkAssignRole(ctx *gin.Context) {
	var req struct {
		UserIDs []string `json:"user_ids" binding:"required"`
		RoleID  string   `json:"role_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.BulkAssignRole(req.UserIDs, req.RoleID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Role assigned to users successfully"})
}

// BulkRemoveRole removes a role from multiple users
func (c *UserController) BulkRemoveRole(ctx *gin.Context) {
	var req struct {
		UserIDs []string `json:"user_ids" binding:"required"`
		RoleID  string   `json:"role_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.BulkRemoveRole(req.UserIDs, req.RoleID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Role removed from users successfully"})
}

// BulkAssignPermission assigns a permission to multiple users
func (c *UserController) BulkAssignPermission(ctx *gin.Context) {
	var req struct {
		UserIDs      []string `json:"user_ids" binding:"required"`
		PermissionID string   `json:"permission_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.BulkAssignPermission(req.UserIDs, req.PermissionID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Permission assigned to users successfully"})
}

// BulkRemovePermission removes a permission from multiple users
func (c *UserController) BulkRemovePermission(ctx *gin.Context) {
	var req struct {
		UserIDs      []string `json:"user_ids" binding:"required"`
		PermissionID string   `json:"permission_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.BulkRemovePermission(req.UserIDs, req.PermissionID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Permission removed from users successfully"})
}

// BulkDeleteUsers deletes multiple users
func (c *UserController) BulkDeleteUsers(ctx *gin.Context) {
	var req struct {
		UserIDs []string `json:"user_ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.BulkDeleteUsers(req.UserIDs)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Users deleted successfully"})
}

// GetUserActivity returns user activity logs
func (c *UserController) GetUserActivity(ctx *gin.Context) {
	id := ctx.Param("id")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	activity, err := c.userService.GetUserActivity(id, page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user activity")
		return
	}

	helpers.Success(ctx, gin.H{"activity": activity})
}

// GetLoginHistory returns user login history
func (c *UserController) GetLoginHistory(ctx *gin.Context) {
	id := ctx.Param("id")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	history, err := c.userService.GetUserLoginHistory(id, page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch login history")
		return
	}

	helpers.Success(ctx, gin.H{"history": history})
}

// GetUserSessions returns user active sessions
func (c *UserController) GetUserSessions(ctx *gin.Context) {
	id := ctx.Param("id")

	sessions, err := c.userService.GetUserSessions(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user sessions")
		return
	}

	helpers.Success(ctx, gin.H{"sessions": sessions})
}

// GetUserTenants returns user's tenants
func (c *UserController) GetUserTenants(ctx *gin.Context) {
	id := ctx.Param("id")

	tenants, err := c.userService.GetUserTenants(id)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user tenants")
		return
	}

	helpers.Success(ctx, gin.H{"tenants": tenants})
}

// GetUserTenantRole returns user's role in a specific tenant
func (c *UserController) GetUserTenantRole(ctx *gin.Context) {
	userID := ctx.Param("id")
	tenantID := ctx.Param("tenantId")

	role, err := c.userService.GetUserTenantRole(userID, tenantID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user tenant role")
		return
	}

	helpers.Success(ctx, gin.H{"role": role})
}

// Current user methods (self-management)

// GetCurrentUser returns current authenticated user
func (c *UserController) GetCurrentUser(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		helpers.NotFound(ctx, "User not found")
		return
	}

	helpers.Success(ctx, gin.H{"user": user})
}

// UpdateCurrentUser updates current user
func (c *UserController) UpdateCurrentUser(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	var req services.UpdateUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	updatedUser, err := c.userService.UpdateUser(userID, &req)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"user": updatedUser})
}

// ChangeCurrentUserPassword changes current user's password
func (c *UserController) ChangeCurrentUserPassword(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	var req services.ChangePasswordRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.ChangePassword(userID, &req)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Password changed successfully"})
}

// UpdateCurrentUserAvatar updates current user's avatar
func (c *UserController) UpdateCurrentUserAvatar(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	var req struct {
		Avatar string `json:"avatar" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(ctx, "Invalid request data")
		return
	}

	err := c.userService.UpdateUserAvatar(userID, req.Avatar)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Avatar updated successfully"})
}

// GetCurrentUserRoles returns current user's roles
func (c *UserController) GetCurrentUserRoles(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	roles, err := c.userService.GetUserRoles(userID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user roles")
		return
	}

	helpers.Success(ctx, gin.H{"roles": roles})
}

// GetCurrentUserPermissions returns current user's permissions
func (c *UserController) GetCurrentUserPermissions(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	permissions, err := c.userService.GetUserPermissions(userID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user permissions")
		return
	}

	helpers.Success(ctx, gin.H{"permissions": permissions})
}

// GetCurrentUserTenants returns current user's tenants
func (c *UserController) GetCurrentUserTenants(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	tenants, err := c.userService.GetUserTenants(userID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user tenants")
		return
	}

	helpers.Success(ctx, gin.H{"tenants": tenants})
}

// GetCurrentUserActivity returns current user's activity
func (c *UserController) GetCurrentUserActivity(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	activity, err := c.userService.GetUserActivity(userID, page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user activity")
		return
	}

	helpers.Success(ctx, gin.H{"activity": activity})
}

// GetCurrentUserSessions returns current user's sessions
func (c *UserController) GetCurrentUserSessions(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	sessions, err := c.userService.GetUserSessions(userID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user sessions")
		return
	}

	helpers.Success(ctx, gin.H{"sessions": sessions})
}

// RevokeSession revokes a specific session
func (c *UserController) RevokeSession(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	sessionID := ctx.Param("sessionId")

	err := c.userService.RevokeUserSession(userID, sessionID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Session revoked successfully"})
}

// RevokeAllSessions revokes all user sessions
func (c *UserController) RevokeAllSessions(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	err := c.userService.RevokeAllUserSessions(userID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "All sessions revoked successfully"})
}

// Lookup methods

// GetUserByEmail finds user by email
func (c *UserController) GetUserByEmail(ctx *gin.Context) {
	email := ctx.Param("email")

	user, err := c.userService.GetUserByEmail(email)
	if err != nil {
		helpers.NotFound(ctx, "User not found")
		return
	}

	helpers.Success(ctx, gin.H{"user": user})
}

// GetUsersByRole gets users with specific role
func (c *UserController) GetUsersByRole(ctx *gin.Context) {
	roleID := ctx.Param("roleId")
	guardName := ctx.DefaultQuery("guard_name", "web")

	users, err := c.userService.GetUsersWithRole(roleID, guardName)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch users with role")
		return
	}

	helpers.Success(ctx, gin.H{"users": users})
}

// GetUsersByPermission gets users with specific permission
func (c *UserController) GetUsersByPermission(ctx *gin.Context) {
	permissionID := ctx.Param("permissionId")
	guardName := ctx.DefaultQuery("guard_name", "web")

	users, err := c.userService.GetUsersWithPermission(permissionID, guardName)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch users with permission")
		return
	}

	helpers.Success(ctx, gin.H{"users": users})
}

// GetActiveUsers gets only active users
func (c *UserController) GetActiveUsers(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	result, err := c.userService.GetActiveUsers(page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch active users")
		return
	}

	helpers.Success(ctx, result)
}

// GetInactiveUsers gets only inactive users
func (c *UserController) GetInactiveUsers(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	result, err := c.userService.GetInactiveUsers(page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch inactive users")
		return
	}

	helpers.Success(ctx, result)
}

// GetRecentUsers gets recently created users
func (c *UserController) GetRecentUsers(ctx *gin.Context) {
	days, _ := strconv.Atoi(ctx.DefaultQuery("days", "7"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	users, err := c.userService.GetRecentUsers(days, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch recent users")
		return
	}

	helpers.Success(ctx, gin.H{"users": users})
}

// Import/Export methods

// ImportUsers imports users from file
func (c *UserController) ImportUsers(ctx *gin.Context) {
	// Handle file upload and import
	file, err := ctx.FormFile("file")
	if err != nil {
		helpers.BadRequest(ctx, "File is required")
		return
	}

	result, err := c.userService.ImportUsersFromFile(file)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"result": result})
}

// GetImportTemplate returns import template
func (c *UserController) GetImportTemplate(ctx *gin.Context) {
	template, err := c.userService.GetImportTemplate()
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to generate import template")
		return
	}

	helpers.Success(ctx, gin.H{"template": template})
}

// ExportUsersFormat exports users in specific format
func (c *UserController) ExportUsersFormat(ctx *gin.Context) {
	format := ctx.Param("format")

	data, err := c.userService.ExportUsers(format)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to export users")
		return
	}

	helpers.Success(ctx, gin.H{"data": data})
}

// Admin-specific methods

// GetUserDashboard returns user management dashboard data
func (c *UserController) GetUserDashboard(ctx *gin.Context) {
	dashboard, err := c.userService.GetUserDashboard()
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user dashboard")
		return
	}

	helpers.Success(ctx, gin.H{"dashboard": dashboard})
}

// GetUserAnalytics returns user analytics
func (c *UserController) GetUserAnalytics(ctx *gin.Context) {
	analytics, err := c.userService.GetUserAnalytics()
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user analytics")
		return
	}

	helpers.Success(ctx, gin.H{"analytics": analytics})
}

// GetUserReports returns user reports
func (c *UserController) GetUserReports(ctx *gin.Context) {
	reports, err := c.userService.GetUserReports()
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user reports")
		return
	}

	helpers.Success(ctx, gin.H{"reports": reports})
}

// ImpersonateUser starts user impersonation
func (c *UserController) ImpersonateUser(ctx *gin.Context) {
	adminID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	userID := ctx.Param("id")

	token, err := c.userService.StartImpersonation(adminID, userID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"impersonation_token": token})
}

// StopImpersonation stops user impersonation
func (c *UserController) StopImpersonation(ctx *gin.Context) {
	token := ctx.GetHeader("X-Impersonation-Token")
	if token == "" {
		helpers.BadRequest(ctx, "Impersonation token required")
		return
	}

	err := c.userService.StopImpersonation(token)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "Impersonation stopped successfully"})
}

// ForceLogoutUser forces logout of a user
func (c *UserController) ForceLogoutUser(ctx *gin.Context) {
	userID := ctx.Param("id")

	err := c.userService.ForceLogoutUser(userID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "User logged out successfully"})
}

// Reset2FA resets 2FA for a user
func (c *UserController) Reset2FA(ctx *gin.Context) {
	userID := ctx.Param("id")

	err := c.userService.Reset2FA(userID)
	if err != nil {
		helpers.BadRequest(ctx, err.Error())
		return
	}

	helpers.Success(ctx, gin.H{"message": "2FA reset successfully"})
}

// GetUserAuditLog returns detailed audit log for a user
func (c *UserController) GetUserAuditLog(ctx *gin.Context) {
	userID := ctx.Param("id")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	auditLog, err := c.userService.GetUserAuditLog(userID, page, limit)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to fetch user audit log")
		return
	}

	helpers.Success(ctx, gin.H{"audit_log": auditLog})
}
