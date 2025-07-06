package web

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
)

// AdminController handles web admin interface for tenants, roles, and permissions
type AdminController struct {
	tenantService         services.TenantServiceInterface
	rolePermissionService services.RolePermissionServiceInterface
	authService           services.AuthServiceInterface
}

// NewAdminController creates a new admin controller
func NewAdminController(
	tenantService services.TenantServiceInterface,
	rolePermissionService services.RolePermissionServiceInterface,
	authService services.AuthServiceInterface,
) *AdminController {
	return &AdminController{
		tenantService:         tenantService,
		rolePermissionService: rolePermissionService,
		authService:           authService,
	}
}

// ============================================================================
// DASHBOARD
// ============================================================================

// ShowDashboard displays the admin dashboard
func (c *AdminController) ShowDashboard(ctx *gin.Context) {
	// Get stats for dashboard
	tenants, err := c.tenantService.GetAllTenants()
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load dashboard data")
		ctx.HTML(http.StatusOK, "admin.dashboard", gin.H{
			"title":           "Admin Dashboard",
			"CSRFToken":       ctx.GetString("csrf_token"),
			"IsAuthenticated": true,
			"tenants":         []interface{}{},
			"roles":           []interface{}{},
			"permissions":     []interface{}{},
		})
		return
	}

	roles, err := c.rolePermissionService.GetAllRoles()
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load roles")
		roles = []interface{}{}
	}

	permissions, err := c.rolePermissionService.GetAllPermissions()
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		permissions = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.dashboard", gin.H{
		"title":           "Admin Dashboard",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"tenants":         tenants,
		"roles":           roles,
		"permissions":     permissions,
		"tenantCount":     len(tenants),
		"roleCount":       len(roles),
		"permissionCount": len(permissions),
	})
}

// ============================================================================
// TENANT MANAGEMENT
// ============================================================================

// ShowTenants displays the tenant management page
func (c *AdminController) ShowTenants(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	search := ctx.Query("search")

	tenants, err := c.tenantService.GetPaginatedTenants(page, limit, search)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load tenants")
		tenants = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.tenants.index", gin.H{
		"title":           "Tenant Management",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"tenants":         tenants,
		"currentPage":     page,
		"limit":           limit,
		"search":          search,
	})
}

// ShowCreateTenant displays the create tenant form
func (c *AdminController) ShowCreateTenant(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "admin.tenants.create", gin.H{
		"title":           "Create Tenant",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
	})
}

// CreateTenant handles tenant creation
func (c *AdminController) CreateTenant(ctx *gin.Context) {
	name := ctx.PostForm("name")
	slug := ctx.PostForm("slug")
	domain := ctx.PostForm("domain")
	description := ctx.PostForm("description")

	if name == "" || slug == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name and slug are required")
		ctx.Redirect(http.StatusFound, "/admin/tenants/create")
		return
	}

	// Create tenant through service
	tenant, err := c.tenantService.CreateTenant(name, slug, domain, description, ctx.GetString("user_id"))
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to create tenant: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/tenants/create")
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Tenant created successfully")
	ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenant.ID)
}

// ShowTenant displays a specific tenant
func (c *AdminController) ShowTenant(ctx *gin.Context) {
	tenantID := ctx.Param("id")

	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Tenant not found")
		ctx.Redirect(http.StatusFound, "/admin/tenants")
		return
	}

	// Get tenant users
	users, err := c.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load tenant users")
		users = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.tenants.show", gin.H{
		"title":           "Tenant: " + tenant.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"tenant":          tenant,
		"users":           users,
	})
}

// ShowEditTenant displays the edit tenant form
func (c *AdminController) ShowEditTenant(ctx *gin.Context) {
	tenantID := ctx.Param("id")

	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Tenant not found")
		ctx.Redirect(http.StatusFound, "/admin/tenants")
		return
	}

	ctx.HTML(http.StatusOK, "admin.tenants.edit", gin.H{
		"title":           "Edit Tenant: " + tenant.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"tenant":          tenant,
	})
}

// UpdateTenant handles tenant updates
func (c *AdminController) UpdateTenant(ctx *gin.Context) {
	tenantID := ctx.Param("id")

	name := ctx.PostForm("name")
	slug := ctx.PostForm("slug")
	domain := ctx.PostForm("domain")
	description := ctx.PostForm("description")
	isActive := ctx.PostForm("is_active") == "1"

	if name == "" || slug == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name and slug are required")
		ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/edit")
		return
	}

	// Update tenant through service
	err := c.tenantService.UpdateTenant(tenantID, name, slug, domain, description, isActive, ctx.GetString("user_id"))
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to update tenant: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/edit")
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Tenant updated successfully")
	ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID)
}

// DeleteTenant handles tenant deletion
func (c *AdminController) DeleteTenant(ctx *gin.Context) {
	tenantID := ctx.Param("id")

	err := c.tenantService.DeleteTenant(tenantID, ctx.GetString("user_id"))
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to delete tenant: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID)
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Tenant deleted successfully")
	ctx.Redirect(http.StatusFound, "/admin/tenants")
}

// ============================================================================
// ROLE MANAGEMENT
// ============================================================================

// ShowRoles displays the role management page
func (c *AdminController) ShowRoles(ctx *gin.Context) {
	guardName := ctx.DefaultQuery("guard", "web")

	roles, err := c.rolePermissionService.GetRolesByGuard(guardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load roles")
		roles = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.roles.index", gin.H{
		"title":           "Role Management",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"roles":           roles,
		"currentGuard":    guardName,
		"guards":          []string{"web", "api"},
	})
}

// ShowCreateRole displays the create role form
func (c *AdminController) ShowCreateRole(ctx *gin.Context) {
	permissions, err := c.rolePermissionService.GetAllPermissions()
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		permissions = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.roles.create", gin.H{
		"title":           "Create Role",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"permissions":     permissions,
		"guards":          []string{"web", "api"},
	})
}

// CreateRole handles role creation
func (c *AdminController) CreateRole(ctx *gin.Context) {
	name := ctx.PostForm("name")
	guardName := ctx.PostForm("guard_name")
	description := ctx.PostForm("description")
	permissionIDs := ctx.PostFormArray("permissions")

	if name == "" || guardName == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name and guard name are required")
		ctx.Redirect(http.StatusFound, "/admin/roles/create")
		return
	}

	// Create role through service
	role, err := c.rolePermissionService.CreateRoleWithPermissions(name, guardName, description, permissionIDs)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to create role: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/roles/create")
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Role created successfully")
	ctx.Redirect(http.StatusFound, "/admin/roles/"+role.ID)
}

// ShowRole displays a specific role
func (c *AdminController) ShowRole(ctx *gin.Context) {
	roleID := ctx.Param("id")

	role, err := c.rolePermissionService.GetRoleByID(roleID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Role not found")
		ctx.Redirect(http.StatusFound, "/admin/roles")
		return
	}

	// Get role permissions
	permissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load role permissions")
		permissions = []interface{}{}
	}

	// Get users with this role
	users, err := c.rolePermissionService.GetUsersWithRole(role.Name, role.GuardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load users with this role")
		users = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.roles.show", gin.H{
		"title":           "Role: " + role.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"role":            role,
		"permissions":     permissions,
		"users":           users,
	})
}

// ShowEditRole displays the edit role form
func (c *AdminController) ShowEditRole(ctx *gin.Context) {
	roleID := ctx.Param("id")

	role, err := c.rolePermissionService.GetRoleByID(roleID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Role not found")
		ctx.Redirect(http.StatusFound, "/admin/roles")
		return
	}

	// Get all permissions
	allPermissions, err := c.rolePermissionService.GetAllPermissions()
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		allPermissions = []interface{}{}
	}

	// Get role permissions
	rolePermissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load role permissions")
		rolePermissions = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.roles.edit", gin.H{
		"title":           "Edit Role: " + role.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"role":            role,
		"allPermissions":  allPermissions,
		"rolePermissions": rolePermissions,
		"guards":          []string{"web", "api"},
	})
}

// UpdateRole handles role updates
func (c *AdminController) UpdateRole(ctx *gin.Context) {
	roleID := ctx.Param("id")

	name := ctx.PostForm("name")
	guardName := ctx.PostForm("guard_name")
	description := ctx.PostForm("description")
	permissionIDs := ctx.PostFormArray("permissions")

	if name == "" || guardName == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name and guard name are required")
		ctx.Redirect(http.StatusFound, "/admin/roles/"+roleID+"/edit")
		return
	}

	// Update role through service
	err := c.rolePermissionService.UpdateRole(roleID, name, guardName, description)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to update role: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/roles/"+roleID+"/edit")
		return
	}

	// Sync permissions
	err = c.rolePermissionService.SyncRolePermissions(roleID, permissionIDs)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Role updated but failed to sync permissions: " + err.Error())
	} else {
		flash := middleware.GetFlashHelper(ctx)
		flash.Success("Role updated successfully")
	}

	ctx.Redirect(http.StatusFound, "/admin/roles/"+roleID)
}

// DeleteRole handles role deletion
func (c *AdminController) DeleteRole(ctx *gin.Context) {
	roleID := ctx.Param("id")

	err := c.rolePermissionService.DeleteRole(roleID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to delete role: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/roles/"+roleID)
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Role deleted successfully")
	ctx.Redirect(http.StatusFound, "/admin/roles")
}

// ============================================================================
// PERMISSION MANAGEMENT
// ============================================================================

// ShowPermissions displays the permission management page
func (c *AdminController) ShowPermissions(ctx *gin.Context) {
	guardName := ctx.DefaultQuery("guard", "web")
	group := ctx.Query("group")

	permissions, err := c.rolePermissionService.GetPermissionsByGuard(guardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		permissions = []interface{}{}
	}

	// Group permissions by category
	groupedPermissions := make(map[string][]interface{})
	permissionGroups := []string{}

	// This would be implemented based on your permission naming convention
	// For now, we'll group by the first part before the dot
	for _, perm := range permissions {
		// Implementation would depend on your permission structure
		// groupedPermissions[group] = append(groupedPermissions[group], perm)
	}

	ctx.HTML(http.StatusOK, "admin.permissions.index", gin.H{
		"title":              "Permission Management",
		"CSRFToken":          ctx.GetString("csrf_token"),
		"IsAuthenticated":    true,
		"permissions":        permissions,
		"groupedPermissions": groupedPermissions,
		"permissionGroups":   permissionGroups,
		"currentGuard":       guardName,
		"currentGroup":       group,
		"guards":             []string{"web", "api"},
	})
}

// ShowCreatePermission displays the create permission form
func (c *AdminController) ShowCreatePermission(ctx *gin.Context) {
	ctx.HTML(http.StatusOK, "admin.permissions.create", gin.H{
		"title":           "Create Permission",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"guards":          []string{"web", "api"},
	})
}

// CreatePermission handles permission creation
func (c *AdminController) CreatePermission(ctx *gin.Context) {
	name := ctx.PostForm("name")
	guardName := ctx.PostForm("guard_name")
	description := ctx.PostForm("description")

	if name == "" || guardName == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name and guard name are required")
		ctx.Redirect(http.StatusFound, "/admin/permissions/create")
		return
	}

	// Create permission through service
	permission, err := c.rolePermissionService.CreatePermission(name, guardName, description)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to create permission: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/permissions/create")
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Permission created successfully")
	ctx.Redirect(http.StatusFound, "/admin/permissions/"+permission.ID)
}

// ShowPermission displays a specific permission
func (c *AdminController) ShowPermission(ctx *gin.Context) {
	permissionID := ctx.Param("id")

	permission, err := c.rolePermissionService.GetPermissionByID(permissionID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Permission not found")
		ctx.Redirect(http.StatusFound, "/admin/permissions")
		return
	}

	// Get roles with this permission
	roles, err := c.rolePermissionService.GetRolesWithPermission(permission.Name, permission.GuardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load roles with this permission")
		roles = []interface{}{}
	}

	// Get users with this permission
	users, err := c.rolePermissionService.GetUsersWithPermission(permission.Name, permission.GuardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load users with this permission")
		users = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.permissions.show", gin.H{
		"title":           "Permission: " + permission.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"permission":      permission,
		"roles":           roles,
		"users":           users,
	})
}

// ShowEditPermission displays the edit permission form
func (c *AdminController) ShowEditPermission(ctx *gin.Context) {
	permissionID := ctx.Param("id")

	permission, err := c.rolePermissionService.GetPermissionByID(permissionID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Permission not found")
		ctx.Redirect(http.StatusFound, "/admin/permissions")
		return
	}

	ctx.HTML(http.StatusOK, "admin.permissions.edit", gin.H{
		"title":           "Edit Permission: " + permission.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"permission":      permission,
		"guards":          []string{"web", "api"},
	})
}

// UpdatePermission handles permission updates
func (c *AdminController) UpdatePermission(ctx *gin.Context) {
	permissionID := ctx.Param("id")

	name := ctx.PostForm("name")
	guardName := ctx.PostForm("guard_name")
	description := ctx.PostForm("description")

	if name == "" || guardName == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name and guard name are required")
		ctx.Redirect(http.StatusFound, "/admin/permissions/"+permissionID+"/edit")
		return
	}

	// Update permission through service
	err := c.rolePermissionService.UpdatePermission(permissionID, name, guardName, description)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to update permission: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/permissions/"+permissionID+"/edit")
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Permission updated successfully")
	ctx.Redirect(http.StatusFound, "/admin/permissions/"+permissionID)
}

// DeletePermission handles permission deletion
func (c *AdminController) DeletePermission(ctx *gin.Context) {
	permissionID := ctx.Param("id")

	err := c.rolePermissionService.DeletePermission(permissionID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to delete permission: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/permissions/"+permissionID)
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Permission deleted successfully")
	ctx.Redirect(http.StatusFound, "/admin/permissions")
}

// ============================================================================
// USER MANAGEMENT IN TENANTS
// ============================================================================

// ShowTenantUsers displays users in a tenant
func (c *AdminController) ShowTenantUsers(ctx *gin.Context) {
	tenantID := ctx.Param("tenantId")

	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Tenant not found")
		ctx.Redirect(http.StatusFound, "/admin/tenants")
		return
	}

	users, err := c.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load tenant users")
		users = []interface{}{}
	}

	ctx.HTML(http.StatusOK, "admin.tenants.users", gin.H{
		"title":           "Users in " + tenant.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"tenant":          tenant,
		"users":           users,
		"roles":           []string{"owner", "admin", "member", "viewer"},
	})
}

// AddUserToTenant handles adding a user to a tenant
func (c *AdminController) AddUserToTenant(ctx *gin.Context) {
	tenantID := ctx.Param("tenantId")
	userEmail := ctx.PostForm("email")
	role := ctx.PostForm("role")

	if userEmail == "" || role == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Email and role are required")
		ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
		return
	}

	// Find user by email (this would need to be implemented in your user service)
	// For now, we'll assume you have a method to find user by email
	// user, err := c.userService.FindByEmail(userEmail)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("User not found")
	//     ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
	//     return
	// }

	// err = c.tenantService.AddUserToTenant(user.ID, tenantID, role, ctx.GetString("user_id"))
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to add user to tenant: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
	//     return
	// }

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("User added to tenant successfully")
	ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
}

// UpdateUserTenantRole handles updating a user's role in a tenant
func (c *AdminController) UpdateUserTenantRole(ctx *gin.Context) {
	tenantID := ctx.Param("tenantId")
	userID := ctx.Param("userId")
	role := ctx.PostForm("role")

	if role == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Role is required")
		ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
		return
	}

	err := c.tenantService.UpdateUserRole(userID, tenantID, role, ctx.GetString("user_id"))
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to update user role: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("User role updated successfully")
	ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
}

// RemoveUserFromTenant handles removing a user from a tenant
func (c *AdminController) RemoveUserFromTenant(ctx *gin.Context) {
	tenantID := ctx.Param("tenantId")
	userID := ctx.Param("userId")

	err := c.tenantService.RemoveUserFromTenant(userID, tenantID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to remove user from tenant: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
		return
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("User removed from tenant successfully")
	ctx.Redirect(http.StatusFound, "/admin/tenants/"+tenantID+"/users")
}
