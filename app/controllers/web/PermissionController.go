package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
)

// PermissionController handles web permission management operations
type PermissionController struct {
	*controllers.BaseController
	rolePermissionService services.RolePermissionServiceInterface
}

// NewPermissionController creates a new permission controller instance
func NewPermissionController(
	rolePermissionService services.RolePermissionServiceInterface,
) *PermissionController {
	return &PermissionController{
		BaseController:        controllers.NewBaseController(),
		rolePermissionService: rolePermissionService,
	}
}

// Index displays a listing of permissions
func (c *PermissionController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.view") {
		return
	}

	// Get query parameters
	search := c.InputString(ctx, "search")
	guardName := c.InputString(ctx, "guard_name", "web")

	// Get permissions
	permissions, err := c.rolePermissionService.GetAllPermissions(guardName)
	if err != nil {
		c.FlashError(ctx, "Failed to load permissions: "+err.Error())
		c.InternalServerError(ctx, "Failed to load permissions")
		return
	}

	// Filter permissions if search is provided
	if search != "" {
		var filteredPermissions []models.Permission
		for _, permission := range permissions {
			if permissionContains(permission.Name, search) || permissionContains(permission.Description, search) {
				filteredPermissions = append(filteredPermissions, permission)
			}
		}
		permissions = filteredPermissions
	}

	// Get permission statistics
	stats := map[string]interface{}{
		"total_permissions":      len(permissions),
		"permissions_with_roles": 0,
		"permissions_with_users": 0,
	}

	// Calculate statistics
	for _, permission := range permissions {
		// Count roles with this permission
		roles, err := c.rolePermissionService.GetAllRoles(guardName)
		if err == nil {
			for _, role := range roles {
				for _, rolePermission := range role.Permissions {
					if rolePermission.ID == permission.ID {
						stats["permissions_with_roles"] = stats["permissions_with_roles"].(int) + 1
						break
					}
				}
			}
		}

		// Count users with this permission
		users, err := c.rolePermissionService.GetUsersWithPermission(permission.Name, permission.GuardName)
		if err == nil && len(users) > 0 {
			stats["permissions_with_users"] = stats["permissions_with_users"].(int) + 1
		}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/permissions/index.blade.php", gin.H{
		"permissions": permissions,
		"stats":       stats,
		"search":      search,
		"guard":       guardName,
	})
}

// Show displays a specific permission
func (c *PermissionController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.view") {
		return
	}

	permissionID := ctx.Param("id")
	if permissionID == "" {
		c.BadRequest(ctx, "Permission ID is required")
		return
	}

	// Get permission by ID
	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		c.NotFound(ctx, "Permission not found")
		return
	}

	// Get roles with this permission
	roles, err := c.rolePermissionService.GetAllRoles(permission.GuardName)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load roles")
		roles = []models.Role{}
	}

	// Filter roles that have this permission
	var rolesWithPermission []models.Role
	for _, role := range roles {
		for _, rolePermission := range role.Permissions {
			if rolePermission.ID == permission.ID {
				rolesWithPermission = append(rolesWithPermission, role)
				break
			}
		}
	}

	// Get users with this permission
	users, err := c.rolePermissionService.GetUsersWithPermission(permission.Name, permission.GuardName)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load users with permission")
		users = []models.User{}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/permissions/show.blade.php", gin.H{
		"permission": permission,
		"roles":      rolesWithPermission,
		"users":      users,
	})
}

// Create shows the form for creating a new permission
func (c *PermissionController) Create(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.create") {
		return
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/permissions/create.blade.php", gin.H{})
}

// Store handles the creation of a new permission
func (c *PermissionController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.create") {
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	description := c.InputString(ctx, "description")
	guardName := c.InputString(ctx, "guard_name", "web")

	// Validate required fields
	if name == "" {
		c.FlashError(ctx, "Permission name is required")
		c.RedirectBack(ctx, "/admin/permissions/create")
		return
	}

	// Create permission
	_, err := c.rolePermissionService.CreatePermission(name, guardName, description)
	if err != nil {
		c.FlashError(ctx, "Failed to create permission: "+err.Error())
		c.RedirectBack(ctx, "/admin/permissions/create")
		return
	}

	c.FlashSuccess(ctx, "Permission created successfully")
	c.Redirect(ctx, "/admin/permissions")
}

// Edit shows the form for editing a permission
func (c *PermissionController) Edit(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.update") {
		return
	}

	permissionID := ctx.Param("id")
	if permissionID == "" {
		c.BadRequest(ctx, "Permission ID is required")
		return
	}

	// Get permission by ID
	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		c.NotFound(ctx, "Permission not found")
		return
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/permissions/edit.blade.php", gin.H{
		"permission": permission,
	})
}

// Update handles the update of a permission
func (c *PermissionController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.update") {
		return
	}

	permissionID := ctx.Param("id")
	if permissionID == "" {
		c.BadRequest(ctx, "Permission ID is required")
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	description := c.InputString(ctx, "description")

	// Validate required fields
	if name == "" {
		c.FlashError(ctx, "Permission name is required")
		c.RedirectBack(ctx, "/admin/permissions/"+permissionID+"/edit")
		return
	}

	// Update permission
	_, err := c.rolePermissionService.UpdatePermission(permissionID, name, description)
	if err != nil {
		c.FlashError(ctx, "Failed to update permission: "+err.Error())
		c.RedirectBack(ctx, "/admin/permissions/"+permissionID+"/edit")
		return
	}

	c.FlashSuccess(ctx, "Permission updated successfully")
	c.Redirect(ctx, "/admin/permissions/"+permissionID)
}

// Destroy handles the deletion of a permission
func (c *PermissionController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.delete") {
		return
	}

	permissionID := ctx.Param("id")
	if permissionID == "" {
		c.BadRequest(ctx, "Permission ID is required")
		return
	}

	// Check if permission exists
	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		c.NotFound(ctx, "Permission not found")
		return
	}

	// Check if permission is assigned to any roles
	roles, err := c.rolePermissionService.GetAllRoles(permission.GuardName)
	if err == nil {
		for _, role := range roles {
			for _, rolePermission := range role.Permissions {
				if rolePermission.ID == permission.ID {
					c.FlashError(ctx, "Cannot delete permission that is assigned to roles. Please remove from roles first.")
					c.RedirectBack(ctx, "/admin/permissions")
					return
				}
			}
		}
	}

	// Check if permission is assigned to any users directly
	users, err := c.rolePermissionService.GetUsersWithPermission(permission.Name, permission.GuardName)
	if err == nil && len(users) > 0 {
		c.FlashError(ctx, "Cannot delete permission that is assigned to users. Please remove from users first.")
		c.RedirectBack(ctx, "/admin/permissions")
		return
	}

	// Delete permission
	if err := c.rolePermissionService.DeletePermission(permissionID); err != nil {
		c.FlashError(ctx, "Failed to delete permission: "+err.Error())
		c.RedirectBack(ctx, "/admin/permissions")
		return
	}

	c.FlashSuccess(ctx, "Permission '"+permission.Name+"' deleted successfully")
	c.Redirect(ctx, "/admin/permissions")
}

// GetUsersWithPermission returns users that have a specific permission
func (c *PermissionController) GetUsersWithPermission(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.view") {
		return
	}

	permissionID := ctx.Param("id")
	if permissionID == "" {
		c.BadRequest(ctx, "Permission ID is required")
		return
	}

	// Get permission
	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		c.NotFound(ctx, "Permission not found")
		return
	}

	// Get users with this permission
	users, err := c.rolePermissionService.GetUsersWithPermission(permission.Name, permission.GuardName)
	if err != nil {
		c.FlashError(ctx, "Failed to load users: "+err.Error())
		c.InternalServerError(ctx, "Failed to load users")
		return
	}

	// Return JSON response for AJAX requests
	if ctx.GetHeader("Accept") == "application/json" {
		c.JSON(ctx, http.StatusOK, gin.H{
			"users":      users,
			"permission": permission,
		})
		return
	}

	// Render template for regular requests
	ctx.HTML(http.StatusOK, "admin/permissions/users.blade.php", gin.H{
		"users":      users,
		"permission": permission,
	})
}

// GetRolesWithPermission returns roles that have a specific permission
func (c *PermissionController) GetRolesWithPermission(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.view") {
		return
	}

	permissionID := ctx.Param("id")
	if permissionID == "" {
		c.BadRequest(ctx, "Permission ID is required")
		return
	}

	// Get permission
	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		c.NotFound(ctx, "Permission not found")
		return
	}

	// Get all roles and filter those with this permission
	roles, err := c.rolePermissionService.GetAllRoles(permission.GuardName)
	if err != nil {
		c.FlashError(ctx, "Failed to load roles: "+err.Error())
		c.InternalServerError(ctx, "Failed to load roles")
		return
	}

	// Filter roles that have this permission
	var rolesWithPermission []models.Role
	for _, role := range roles {
		for _, rolePermission := range role.Permissions {
			if rolePermission.ID == permission.ID {
				rolesWithPermission = append(rolesWithPermission, role)
				break
			}
		}
	}

	// Return JSON response for AJAX requests
	if ctx.GetHeader("Accept") == "application/json" {
		c.JSON(ctx, http.StatusOK, gin.H{
			"roles":      rolesWithPermission,
			"permission": permission,
		})
		return
	}

	// Render template for regular requests
	ctx.HTML(http.StatusOK, "admin/permissions/roles.blade.php", gin.H{
		"roles":      rolesWithPermission,
		"permission": permission,
	})
}

// BulkCreate creates multiple permissions at once
func (c *PermissionController) BulkCreate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.create") {
		return
	}

	// Get form data
	permissionNames := ctx.PostFormArray("permission_names")
	guardName := c.InputString(ctx, "guard_name", "web")

	if len(permissionNames) == 0 {
		c.FlashError(ctx, "No permissions specified")
		c.RedirectBack(ctx, "/admin/permissions")
		return
	}

	var created []string
	var failed []string

	for _, name := range permissionNames {
		name = trimSpace(name)
		if name == "" {
			continue
		}

		_, err := c.rolePermissionService.CreatePermission(name, guardName, "")
		if err != nil {
			failed = append(failed, name+": "+err.Error())
		} else {
			created = append(created, name)
		}
	}

	if len(created) > 0 {
		c.FlashSuccess(ctx, "Created permissions: "+joinStrings(created, ", "))
	}

	if len(failed) > 0 {
		c.FlashWarning(ctx, "Failed to create: "+joinStrings(failed, "; "))
	}

	c.Redirect(ctx, "/admin/permissions")
}

// Helper functions
func trimSpace(s string) string {
	start := 0
	end := len(s)

	// Trim leading spaces
	for start < len(s) && s[start] == ' ' {
		start++
	}

	// Trim trailing spaces
	for end > start && s[end-1] == ' ' {
		end--
	}

	return s[start:end]
}

func joinStrings(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}

	result := strs[0]
	for i := 1; i < len(strs); i++ {
		result += sep + strs[i]
	}
	return result
}

// Helper function to check if a string contains a substring (case-insensitive)
// Note: Using simple string comparison for now
func permissionContains(str, substr string) bool {
	// Simple case-insensitive contains check
	if len(substr) == 0 {
		return true
	}
	if len(str) < len(substr) {
		return false
	}

	strLower := stringToLower(str)
	substrLower := stringToLower(substr)

	for i := 0; i <= len(strLower)-len(substrLower); i++ {
		if strLower[i:i+len(substrLower)] == substrLower {
			return true
		}
	}
	return false
}

func stringToLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			result[i] = s[i] + 32
		} else {
			result[i] = s[i]
		}
	}
	return string(result)
}
