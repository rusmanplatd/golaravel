package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
)

// UserController handles web user management operations
type UserController struct {
	*controllers.BaseController
	userService           services.UserServiceInterface
	rolePermissionService services.RolePermissionServiceInterface
	tenantService         services.TenantServiceInterface
}

// NewUserController creates a new user controller instance
func NewUserController(
	userService services.UserServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	tenantService services.TenantServiceInterface,
) *UserController {
	return &UserController{
		BaseController:        controllers.NewBaseController(),
		userService:           userService,
		rolePermissionService: rolePermissionService,
		tenantService:         tenantService,
	}
}

// Index displays a listing of users
func (c *UserController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	// Get query parameters
	page := c.InputInt(ctx, "page", 1)
	search := c.InputString(ctx, "search")
	status := c.InputString(ctx, "status")
	verification := c.InputString(ctx, "verification")
	role := c.InputString(ctx, "role")
	tenantID := c.InputString(ctx, "tenant")

	// Get users with pagination
	result, err := c.userService.GetUsersWithPagination(page, 15)
	if err != nil {
		c.FlashError(ctx, "Failed to load users: "+err.Error())
		c.InternalServerError(ctx, "Failed to load users")
		return
	}

	// Get roles and tenants for filters
	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		c.FlashWarning(ctx, "Failed to load roles for filter")
		roles = []models.Role{}
	}

	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		c.FlashWarning(ctx, "Failed to load tenants for filter")
		tenants = []models.Tenant{}
	}

	// Get user statistics
	stats, err := c.userService.GetUserStats()
	if err != nil {
		c.FlashWarning(ctx, "Failed to load user statistics")
		stats = map[string]interface{}{
			"total_users":     0,
			"active_users":    0,
			"verified_users":  0,
			"new_users_month": 0,
		}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/users/index.blade.php", gin.H{
		"users":      result.Data,
		"pagination": result,
		"roles":      roles,
		"tenants":    tenants,
		"stats":      stats,
		"filters": gin.H{
			"search":       search,
			"status":       status,
			"verification": verification,
			"role":         role,
			"tenant":       tenantID,
		},
	})
}

// Show displays a specific user
func (c *UserController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		c.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user by ID
	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		c.NotFound(ctx, "User not found")
		return
	}

	// Get user roles
	userRoles, err := c.userService.GetUserRoles(userID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load user roles")
		userRoles = []models.Role{}
	}

	// Get user permissions
	userPermissions, err := c.userService.GetUserPermissions(userID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load user permissions")
		userPermissions = []models.Permission{}
	}

	// Get user tenants
	userTenants, err := c.userService.GetUserTenants(userID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load user tenants")
		userTenants = []models.Tenant{}
	}

	// Get user activity (recent)
	activityResult, err := c.userService.GetUserActivity(userID, 1, 10)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load user activity")
		activityResult = nil
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/users/show.blade.php", gin.H{
		"user":        user,
		"roles":       userRoles,
		"permissions": userPermissions,
		"tenants":     userTenants,
		"activity":    activityResult,
	})
}

// Create shows the form for creating a new user
func (c *UserController) Create(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.create") {
		return
	}

	// Get available roles
	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		c.FlashWarning(ctx, "Failed to load roles")
		roles = []models.Role{}
	}

	// Get available tenants
	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		c.FlashWarning(ctx, "Failed to load tenants")
		tenants = []models.Tenant{}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/users/create.blade.php", gin.H{
		"roles":   roles,
		"tenants": tenants,
	})
}

// Store handles the creation of a new user
func (c *UserController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.create") {
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	email := c.InputString(ctx, "email")
	password := c.InputString(ctx, "password")
	roleIDs := ctx.PostFormArray("roles")
	tenantIDs := ctx.PostFormArray("tenants")

	// Validate required fields
	if name == "" || email == "" || password == "" {
		c.FlashError(ctx, "Name, email, and password are required")
		c.RedirectBack(ctx, "/admin/users/create")
		return
	}

	// Create user
	registerReq := &services.RegisterRequest{
		Name:     name,
		Email:    email,
		Password: password,
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	user, err := c.userService.Register(registerReq)
	if err != nil {
		c.FlashError(ctx, "Failed to create user: "+err.Error())
		c.RedirectBack(ctx, "/admin/users/create")
		return
	}

	// Assign roles
	for _, roleID := range roleIDs {
		if err := c.userService.AssignRoleToUser(user.ID, roleID); err != nil {
			c.FlashWarning(ctx, "Failed to assign role: "+err.Error())
		}
	}

	// Add to tenants
	for _, tenantID := range tenantIDs {
		if err := c.tenantService.AddUserToTenant(user.ID, tenantID, "member", currentUserID); err != nil {
			c.FlashWarning(ctx, "Failed to add user to tenant: "+err.Error())
		}
	}

	c.FlashSuccess(ctx, "User created successfully")
	c.Redirect(ctx, "/admin/users")
}

// Edit shows the form for editing a user
func (c *UserController) Edit(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		c.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user by ID
	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		c.NotFound(ctx, "User not found")
		return
	}

	// Get available roles
	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		c.FlashWarning(ctx, "Failed to load roles")
		roles = []models.Role{}
	}

	// Get user's current roles
	userRoles, err := c.userService.GetUserRoles(userID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load user roles")
		userRoles = []models.Role{}
	}

	// Get available tenants
	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		c.FlashWarning(ctx, "Failed to load tenants")
		tenants = []models.Tenant{}
	}

	// Get user's current tenants
	userTenants, err := c.userService.GetUserTenants(userID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load user tenants")
		userTenants = []models.Tenant{}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/users/edit.blade.php", gin.H{
		"user":        user,
		"roles":       roles,
		"userRoles":   userRoles,
		"tenants":     tenants,
		"userTenants": userTenants,
	})
}

// Update handles the update of a user
func (c *UserController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		c.BadRequest(ctx, "User ID is required")
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	email := c.InputString(ctx, "email")
	roleIDs := ctx.PostFormArray("roles")
	tenantIDs := ctx.PostFormArray("tenants")

	// Validate required fields
	if name == "" || email == "" {
		c.FlashError(ctx, "Name and email are required")
		c.RedirectBack(ctx, "/admin/users/"+userID+"/edit")
		return
	}

	// Update user
	updateReq := &services.UpdateUserRequest{
		Name:  &name,
		Email: &email,
	}

	_, err := c.userService.UpdateUser(userID, updateReq)
	if err != nil {
		c.FlashError(ctx, "Failed to update user: "+err.Error())
		c.RedirectBack(ctx, "/admin/users/"+userID+"/edit")
		return
	}

	// Sync roles
	if err := c.userService.SyncUserRoles(userID, roleIDs); err != nil {
		c.FlashWarning(ctx, "Failed to sync user roles: "+err.Error())
	}

	// Get current user for audit
	currentUserID, _ := c.UserID(ctx)

	// Sync tenants (simplified - remove all and re-add)
	currentTenants, _ := c.userService.GetUserTenants(userID)
	for _, tenant := range currentTenants {
		c.tenantService.RemoveUserFromTenant(userID, tenant.ID)
	}
	for _, tenantID := range tenantIDs {
		c.tenantService.AddUserToTenant(userID, tenantID, "member", currentUserID)
	}

	c.FlashSuccess(ctx, "User updated successfully")
	c.Redirect(ctx, "/admin/users/"+userID)
}

// Destroy handles the deletion of a user
func (c *UserController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.delete") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		c.BadRequest(ctx, "User ID is required")
		return
	}

	// Check if user exists
	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		c.NotFound(ctx, "User not found")
		return
	}

	// Prevent deleting current user
	currentUserID, _ := c.UserID(ctx)
	if userID == currentUserID {
		c.FlashError(ctx, "You cannot delete your own account")
		c.RedirectBack(ctx, "/admin/users")
		return
	}

	// Delete user (soft delete)
	if err := c.userService.BulkDeleteUsers([]string{userID}); err != nil {
		c.FlashError(ctx, "Failed to delete user: "+err.Error())
		c.RedirectBack(ctx, "/admin/users")
		return
	}

	c.FlashSuccess(ctx, "User '"+user.Name+"' deleted successfully")
	c.Redirect(ctx, "/admin/users")
}

// BulkActions handles bulk operations on users
func (c *UserController) BulkActions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	action := c.InputString(ctx, "action")
	userIDs := ctx.PostFormArray("user_ids")

	if len(userIDs) == 0 {
		c.FlashError(ctx, "No users selected")
		c.RedirectBack(ctx, "/admin/users")
		return
	}

	switch action {
	case "activate":
		if err := c.userService.BulkActivateUsers(userIDs); err != nil {
			c.FlashError(ctx, "Failed to activate users: "+err.Error())
		} else {
			c.FlashSuccess(ctx, "Users activated successfully")
		}
	case "deactivate":
		if err := c.userService.BulkDeactivateUsers(userIDs); err != nil {
			c.FlashError(ctx, "Failed to deactivate users: "+err.Error())
		} else {
			c.FlashSuccess(ctx, "Users deactivated successfully")
		}
	case "delete":
		if !c.AuthorizeOrFail(ctx, "user.delete") {
			return
		}
		if err := c.userService.BulkDeleteUsers(userIDs); err != nil {
			c.FlashError(ctx, "Failed to delete users: "+err.Error())
		} else {
			c.FlashSuccess(ctx, "Users deleted successfully")
		}
	default:
		c.FlashError(ctx, "Invalid action")
	}

	c.RedirectBack(ctx, "/admin/users")
}

// AssignRole assigns a role to a user
func (c *UserController) AssignRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	roleID := c.InputString(ctx, "role_id")

	if userID == "" || roleID == "" {
		c.BadRequest(ctx, "User ID and Role ID are required")
		return
	}

	if err := c.userService.AssignRoleToUser(userID, roleID); err != nil {
		c.FlashError(ctx, "Failed to assign role: "+err.Error())
	} else {
		c.FlashSuccess(ctx, "Role assigned successfully")
	}

	c.RedirectBack(ctx, "/admin/users/"+userID)
}

// RevokeRole revokes a role from a user
func (c *UserController) RevokeRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	roleID := c.InputString(ctx, "role_id")

	if userID == "" || roleID == "" {
		c.BadRequest(ctx, "User ID and Role ID are required")
		return
	}

	if err := c.userService.RevokeRoleFromUser(userID, roleID); err != nil {
		c.FlashError(ctx, "Failed to revoke role: "+err.Error())
	} else {
		c.FlashSuccess(ctx, "Role revoked successfully")
	}

	c.RedirectBack(ctx, "/admin/users/"+userID)
}

// ResetPassword resets a user's password
func (c *UserController) ResetPassword(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	newPassword := c.InputString(ctx, "new_password")

	if userID == "" || newPassword == "" {
		c.BadRequest(ctx, "User ID and new password are required")
		return
	}

	if err := c.userService.AdminResetPassword(userID, newPassword); err != nil {
		c.FlashError(ctx, "Failed to reset password: "+err.Error())
	} else {
		c.FlashSuccess(ctx, "Password reset successfully")
	}

	c.RedirectBack(ctx, "/admin/users/"+userID)
}

// Export exports users data
func (c *UserController) Export(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	format := c.InputString(ctx, "format", "csv")

	data, err := c.userService.ExportUsers(format)
	if err != nil {
		c.FlashError(ctx, "Failed to export users: "+err.Error())
		c.RedirectBack(ctx, "/admin/users")
		return
	}

	// Set appropriate headers based on format
	switch format {
	case "csv":
		ctx.Header("Content-Type", "text/csv")
		ctx.Header("Content-Disposition", "attachment; filename=users.csv")
	case "excel":
		ctx.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		ctx.Header("Content-Disposition", "attachment; filename=users.xlsx")
	case "pdf":
		ctx.Header("Content-Type", "application/pdf")
		ctx.Header("Content-Disposition", "attachment; filename=users.pdf")
	default:
		c.BadRequest(ctx, "Invalid export format")
		return
	}

	ctx.Data(http.StatusOK, ctx.GetHeader("Content-Type"), data.([]byte))
}
