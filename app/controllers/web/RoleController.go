package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
)

// RoleController handles web role management operations
type RoleController struct {
	*controllers.BaseController
	rolePermissionService services.RolePermissionServiceInterface
	userService           services.UserServiceInterface
}

// NewRoleController creates a new role controller instance
func NewRoleController(
	rolePermissionService services.RolePermissionServiceInterface,
	userService services.UserServiceInterface,
) *RoleController {
	return &RoleController{
		BaseController:        controllers.NewBaseController(),
		rolePermissionService: rolePermissionService,
		userService:           userService,
	}
}

// Index displays a listing of roles
func (c *RoleController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.view") {
		return
	}

	// Get query parameters
	search := c.InputString(ctx, "search")
	guardName := c.InputString(ctx, "guard_name", "web")

	// Get roles
	roles, err := c.rolePermissionService.GetAllRoles(guardName)
	if err != nil {
		c.FlashError(ctx, "Failed to load roles: "+err.Error())
		c.InternalServerError(ctx, "Failed to load roles")
		return
	}

	// Filter roles if search is provided
	if search != "" {
		var filteredRoles []models.Role
		for _, role := range roles {
			if contains(role.Name, search) || contains(role.Description, search) {
				filteredRoles = append(filteredRoles, role)
			}
		}
		roles = filteredRoles
	}

	// Get role statistics
	stats := map[string]interface{}{
		"total_roles":       len(roles),
		"roles_with_users":  0,
		"total_permissions": 0,
	}

	// Calculate statistics
	for _, role := range roles {
		users, err := c.rolePermissionService.GetUsersWithRole(role.Name, role.GuardName)
		if err == nil && len(users) > 0 {
			stats["roles_with_users"] = stats["roles_with_users"].(int) + 1
		}
		stats["total_permissions"] = stats["total_permissions"].(int) + len(role.Permissions)
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/roles/index.blade.php", gin.H{
		"roles":  roles,
		"stats":  stats,
		"search": search,
		"guard":  guardName,
	})
}

// Show displays a specific role
func (c *RoleController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.view") {
		return
	}

	roleID := ctx.Param("id")
	if roleID == "" {
		c.BadRequest(ctx, "Role ID is required")
		return
	}

	// Get role by ID
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		c.NotFound(ctx, "Role not found")
		return
	}

	// Get role permissions
	permissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load role permissions")
		permissions = []models.Permission{}
	}

	// Get users with this role
	users, err := c.rolePermissionService.GetUsersWithRole(role.Name, role.GuardName)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load users with role")
		users = []models.User{}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/roles/show.blade.php", gin.H{
		"role":        role,
		"permissions": permissions,
		"users":       users,
	})
}

// Create shows the form for creating a new role
func (c *RoleController) Create(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.create") {
		return
	}

	// Get available permissions
	permissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		c.FlashWarning(ctx, "Failed to load permissions")
		permissions = []models.Permission{}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/roles/create.blade.php", gin.H{
		"permissions": permissions,
	})
}

// Store handles the creation of a new role
func (c *RoleController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.create") {
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	description := c.InputString(ctx, "description")
	guardName := c.InputString(ctx, "guard_name", "web")
	permissionIDs := ctx.PostFormArray("permissions")

	// Validate required fields
	if name == "" {
		c.FlashError(ctx, "Role name is required")
		c.RedirectBack(ctx, "/admin/roles/create")
		return
	}

	// Create role
	role, err := c.rolePermissionService.CreateRole(name, guardName, description)
	if err != nil {
		c.FlashError(ctx, "Failed to create role: "+err.Error())
		c.RedirectBack(ctx, "/admin/roles/create")
		return
	}

	// Assign permissions
	for _, permissionID := range permissionIDs {
		if err := c.rolePermissionService.AssignPermissionToRole(role.ID, permissionID); err != nil {
			c.FlashWarning(ctx, "Failed to assign permission: "+err.Error())
		}
	}

	c.FlashSuccess(ctx, "Role created successfully")
	c.Redirect(ctx, "/admin/roles")
}

// Edit shows the form for editing a role
func (c *RoleController) Edit(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.update") {
		return
	}

	roleID := ctx.Param("id")
	if roleID == "" {
		c.BadRequest(ctx, "Role ID is required")
		return
	}

	// Get role by ID
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		c.NotFound(ctx, "Role not found")
		return
	}

	// Get available permissions
	permissions, err := c.rolePermissionService.GetAllPermissions(role.GuardName)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load permissions")
		permissions = []models.Permission{}
	}

	// Get role's current permissions
	rolePermissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load role permissions")
		rolePermissions = []models.Permission{}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/roles/edit.blade.php", gin.H{
		"role":            role,
		"permissions":     permissions,
		"rolePermissions": rolePermissions,
	})
}

// Update handles the update of a role
func (c *RoleController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.update") {
		return
	}

	roleID := ctx.Param("id")
	if roleID == "" {
		c.BadRequest(ctx, "Role ID is required")
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	description := c.InputString(ctx, "description")
	permissionIDs := ctx.PostFormArray("permissions")

	// Validate required fields
	if name == "" {
		c.FlashError(ctx, "Role name is required")
		c.RedirectBack(ctx, "/admin/roles/"+roleID+"/edit")
		return
	}

	// Update role
	_, err := c.rolePermissionService.UpdateRole(roleID, name, description)
	if err != nil {
		c.FlashError(ctx, "Failed to update role: "+err.Error())
		c.RedirectBack(ctx, "/admin/roles/"+roleID+"/edit")
		return
	}

	// Sync permissions
	if err := c.rolePermissionService.SyncRolePermissions(roleID, permissionIDs); err != nil {
		c.FlashWarning(ctx, "Failed to sync role permissions: "+err.Error())
	}

	c.FlashSuccess(ctx, "Role updated successfully")
	c.Redirect(ctx, "/admin/roles/"+roleID)
}

// Destroy handles the deletion of a role
func (c *RoleController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.delete") {
		return
	}

	roleID := ctx.Param("id")
	if roleID == "" {
		c.BadRequest(ctx, "Role ID is required")
		return
	}

	// Check if role exists
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		c.NotFound(ctx, "Role not found")
		return
	}

	// Check if role has users
	users, err := c.rolePermissionService.GetUsersWithRole(role.Name, role.GuardName)
	if err == nil && len(users) > 0 {
		c.FlashError(ctx, "Cannot delete role that has assigned users. Please remove users first.")
		c.RedirectBack(ctx, "/admin/roles")
		return
	}

	// Delete role
	if err := c.rolePermissionService.DeleteRole(roleID); err != nil {
		c.FlashError(ctx, "Failed to delete role: "+err.Error())
		c.RedirectBack(ctx, "/admin/roles")
		return
	}

	c.FlashSuccess(ctx, "Role '"+role.Name+"' deleted successfully")
	c.Redirect(ctx, "/admin/roles")
}

// AssignPermission assigns a permission to a role
func (c *RoleController) AssignPermission(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.update") {
		return
	}

	roleID := ctx.Param("id")
	permissionID := c.InputString(ctx, "permission_id")

	if roleID == "" || permissionID == "" {
		c.BadRequest(ctx, "Role ID and Permission ID are required")
		return
	}

	if err := c.rolePermissionService.AssignPermissionToRole(roleID, permissionID); err != nil {
		c.FlashError(ctx, "Failed to assign permission: "+err.Error())
	} else {
		c.FlashSuccess(ctx, "Permission assigned successfully")
	}

	c.RedirectBack(ctx, "/admin/roles/"+roleID)
}

// RevokePermission revokes a permission from a role
func (c *RoleController) RevokePermission(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.update") {
		return
	}

	roleID := ctx.Param("id")
	permissionID := c.InputString(ctx, "permission_id")

	if roleID == "" || permissionID == "" {
		c.BadRequest(ctx, "Role ID and Permission ID are required")
		return
	}

	if err := c.rolePermissionService.RevokePermissionFromRole(roleID, permissionID); err != nil {
		c.FlashError(ctx, "Failed to revoke permission: "+err.Error())
	} else {
		c.FlashSuccess(ctx, "Permission revoked successfully")
	}

	c.RedirectBack(ctx, "/admin/roles/"+roleID)
}

// Clone creates a copy of a role
func (c *RoleController) Clone(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.create") {
		return
	}

	roleID := ctx.Param("id")
	if roleID == "" {
		c.BadRequest(ctx, "Role ID is required")
		return
	}

	// Get source role
	sourceRole, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		c.NotFound(ctx, "Source role not found")
		return
	}

	// Get source role permissions
	sourcePermissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load source role permissions")
		sourcePermissions = []models.Permission{}
	}

	// Create new role name
	newName := c.InputString(ctx, "name")
	if newName == "" {
		newName = sourceRole.Name + " (Copy)"
	}

	// Create new role
	newRole, err := c.rolePermissionService.CreateRole(newName, sourceRole.GuardName, sourceRole.Description)
	if err != nil {
		c.FlashError(ctx, "Failed to clone role: "+err.Error())
		c.RedirectBack(ctx, "/admin/roles/"+roleID)
		return
	}

	// Assign permissions from source role
	for _, permission := range sourcePermissions {
		if err := c.rolePermissionService.AssignPermissionToRole(newRole.ID, permission.ID); err != nil {
			c.FlashWarning(ctx, "Failed to assign permission: "+err.Error())
		}
	}

	c.FlashSuccess(ctx, "Role cloned successfully")
	c.Redirect(ctx, "/admin/roles/"+newRole.ID)
}

// GetUsersWithRole returns users that have a specific role
func (c *RoleController) GetUsersWithRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.view") {
		return
	}

	roleID := ctx.Param("id")
	if roleID == "" {
		c.BadRequest(ctx, "Role ID is required")
		return
	}

	// Get role
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		c.NotFound(ctx, "Role not found")
		return
	}

	// Get users with this role
	users, err := c.rolePermissionService.GetUsersWithRole(role.Name, role.GuardName)
	if err != nil {
		c.FlashError(ctx, "Failed to load users: "+err.Error())
		c.InternalServerError(ctx, "Failed to load users")
		return
	}

	// Return JSON response for AJAX requests
	if ctx.GetHeader("Accept") == "application/json" {
		c.JSON(ctx, http.StatusOK, gin.H{
			"users": users,
			"role":  role,
		})
		return
	}

	// Render template for regular requests
	ctx.HTML(http.StatusOK, "admin/roles/users.blade.php", gin.H{
		"users": users,
		"role":  role,
	})
}

// Helper function to check if a string contains a substring (case-insensitive)
func contains(str, substr string) bool {
	return len(str) >= len(substr) &&
		(str == substr ||
			len(substr) == 0 ||
			(len(str) > 0 && len(substr) > 0 &&
				containsHelper(str, substr)))
}

func containsHelper(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if toLower(str[i+j]) != toLower(substr[j]) {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func toLower(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + 32
	}
	return b
}
