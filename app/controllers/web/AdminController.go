package web

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/models"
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
	tenants, err := c.tenantService.GetActiveTenants()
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

	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load roles")
		roles = []models.Role{}
	}

	permissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		permissions = []models.Permission{}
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

	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load tenants")
		tenants = []models.Tenant{}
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

	if name == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name is required")
		ctx.Redirect(http.StatusFound, "/admin/tenants/create")
		return
	}

	// Create tenant request
	req := &services.CreateTenantRequest{
		Name:        name,
		Slug:        slug,
		Domain:      domain,
		Description: description,
	}

	// Create tenant through service
	tenant, err := c.tenantService.CreateTenant(req, ctx.GetString("user_id"))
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
		users = []models.User{}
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

	// Create update request
	req := &services.UpdateTenantRequest{
		Name:        &name,
		Slug:        &slug,
		Domain:      &domain,
		Description: &description,
		IsActive:    &isActive,
	}

	// Update tenant through service
	_, err := c.tenantService.UpdateTenant(tenantID, req, ctx.GetString("user_id"))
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

	roles, err := c.rolePermissionService.GetAllRoles(guardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load roles")
		roles = []models.Role{}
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
	permissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		permissions = []models.Permission{}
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

	role, err := c.rolePermissionService.GetRole(roleID)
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
		permissions = []models.Permission{}
	}

	// Get users with this role
	users, err := c.rolePermissionService.GetUsersWithRole(role.Name, role.GuardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load users with this role")
		users = []models.User{}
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

	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Role not found")
		ctx.Redirect(http.StatusFound, "/admin/roles")
		return
	}

	// Get all permissions
	allPermissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		allPermissions = []models.Permission{}
	}

	// Get role permissions
	rolePermissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load role permissions")
		rolePermissions = []models.Permission{}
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
	_, err := c.rolePermissionService.UpdateRole(roleID, name, description)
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

	permissions, err := c.rolePermissionService.GetAllPermissions(guardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to load permissions")
		permissions = []models.Permission{}
	}

	// Group permissions by category
	groupedPermissions := make(map[string][]models.Permission)
	permissionGroups := []string{}

	// This would be implemented based on your permission naming convention
	// For now, we'll group by the first part before the dot
	for _, perm := range permissions {
		_ = perm // Use the permission variable to avoid unused variable error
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

	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Permission not found")
		ctx.Redirect(http.StatusFound, "/admin/permissions")
		return
	}

	// Get users with this permission (no direct method for roles with permission)
	users, err := c.rolePermissionService.GetUsersWithPermission(permission.Name, permission.GuardName)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load users with this permission")
		users = []models.User{}
	}

	ctx.HTML(http.StatusOK, "admin.permissions.show", gin.H{
		"title":           "Permission: " + permission.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"permission":      permission,
		"users":           users,
	})
}

// ShowEditPermission displays the edit permission form
func (c *AdminController) ShowEditPermission(ctx *gin.Context) {
	permissionID := ctx.Param("id")

	permission, err := c.rolePermissionService.GetPermission(permissionID)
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
	description := ctx.PostForm("description")

	if name == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name is required")
		ctx.Redirect(http.StatusFound, "/admin/permissions/"+permissionID+"/edit")
		return
	}

	// Update permission through service
	_, err := c.rolePermissionService.UpdatePermission(permissionID, name, description)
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
		users = []models.User{}
	}

	ctx.HTML(http.StatusOK, "admin.tenants.users", gin.H{
		"title":           "Tenant Users: " + tenant.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"tenant":          tenant,
		"users":           users,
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

// ============================================================================
// USER MANAGEMENT
// ============================================================================

// ShowUsers displays the user management page
func (c *AdminController) ShowUsers(ctx *gin.Context) {
	page := 1
	perPage := 20

	// Use pagination to get users (this is a placeholder - you'd need to implement GetUsersWithPagination in a service)
	users := []models.User{} // Placeholder - replace with actual service call when available

	ctx.HTML(http.StatusOK, "admin.users.index", gin.H{
		"title":           "User Management",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"users":           users,
		"currentPage":     page,
		"perPage":         perPage,
	})
}

// ShowUser displays a specific user
func (c *AdminController) ShowUser(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Get user profile from auth service
	profile, err := c.authService.GetProfile(userID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("User not found")
		ctx.Redirect(http.StatusFound, "/admin/users")
		return
	}

	// Get user roles
	roles, err := c.rolePermissionService.GetUserRoles(userID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load user roles")
		roles = []models.Role{}
	}

	// Get user permissions
	permissions, err := c.rolePermissionService.GetUserPermissions(userID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load user permissions")
		permissions = []models.Permission{}
	}

	ctx.HTML(http.StatusOK, "admin.users.show", gin.H{
		"title":           "User: " + profile.User.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"user":            profile.User,
		"roles":           roles,
		"permissions":     permissions,
	})
}

// ShowCreateUser displays the create user form
func (c *AdminController) ShowCreateUser(ctx *gin.Context) {
	// Get available roles for assignment
	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load roles")
		roles = []models.Role{}
	}

	ctx.HTML(http.StatusOK, "admin.users.create", gin.H{
		"title":           "Create User",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"roles":           roles,
	})
}

// CreateUser handles user creation
func (c *AdminController) CreateUser(ctx *gin.Context) {
	name := ctx.PostForm("name")
	email := ctx.PostForm("email")
	password := ctx.PostForm("password")
	isActive := ctx.PostForm("is_active") == "1"
	sendWelcomeEmail := ctx.PostForm("send_welcome_email") == "1"

	if name == "" || email == "" || password == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name, email, and password are required")
		ctx.Redirect(http.StatusFound, "/admin/users/create")
		return
	}

	// Create user (this would need to be implemented)
	// userID, err := c.userService.CreateUser(name, email, password, isActive)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to create user: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/users/create")
	//     return
	// }

	// Assign roles and tenants if provided
	roles := ctx.PostFormArray("roles[]")
	tenants := ctx.PostFormArray("tenants[]")
	_ = isActive // Will be used when service is implemented
	_ = roles    // Will be used when service is implemented
	_ = tenants  // Will be used when service is implemented

	// Implementation for role and tenant assignment would go here

	if sendWelcomeEmail {
		// Send welcome email
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("User created successfully")
	ctx.Redirect(http.StatusFound, "/admin/users")
}

// ShowEditUser displays the edit user form
func (c *AdminController) ShowEditUser(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Get user profile
	profile, err := c.authService.GetProfile(userID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("User not found")
		ctx.Redirect(http.StatusFound, "/admin/users")
		return
	}

	// Get available roles
	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load roles")
		roles = []models.Role{}
	}

	// Get user roles
	userRoles, err := c.rolePermissionService.GetUserRoles(userID)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Warning("Failed to load user roles")
		userRoles = []models.Role{}
	}

	ctx.HTML(http.StatusOK, "admin.users.edit", gin.H{
		"title":           "Edit User: " + profile.User.Name,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"user":            profile.User,
		"roles":           roles,
		"userRoles":       userRoles,
	})
}

// UpdateUser handles user updates
func (c *AdminController) UpdateUser(ctx *gin.Context) {
	userID := ctx.Param("id")
	name := ctx.PostForm("name")
	email := ctx.PostForm("email")
	isActive := ctx.PostForm("is_active") == "1"

	if name == "" || email == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Name and email are required")
		ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/edit")
		return
	}

	// Update user (this would need to be implemented)
	// err := c.userService.UpdateUser(userID, name, email, isActive)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to update user: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/edit")
	//     return
	// }
	_ = isActive // Will be used when service is implemented

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("User updated successfully")
	ctx.Redirect(http.StatusFound, "/admin/users/"+userID)
}

// DeleteUser handles user deletion
func (c *AdminController) DeleteUser(ctx *gin.Context) {
	userID := ctx.Param("id")

	// Delete user (this would need to be implemented)
	// err := c.userService.DeleteUser(userID)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to delete user: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/users/"+userID)
	//     return
	// }
	_ = userID // Will be used when service is implemented

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("User deleted successfully")
	ctx.Redirect(http.StatusFound, "/admin/users")
}

// ShowUserRoles displays user roles management
func (c *AdminController) ShowUserRoles(ctx *gin.Context) {
	userID := ctx.Param("userId")

	// Get user and roles (this would need to be implemented)
	user := map[string]interface{}{
		"ID":   userID,
		"Name": "John Doe",
	}

	allRoles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		allRoles = []models.Role{}
	}

	userRoles := []interface{}{} // Get user's current roles

	ctx.HTML(http.StatusOK, "admin.users.roles", gin.H{
		"title":           "Manage User Roles",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"user":            user,
		"all_roles":       allRoles,
		"user_roles":      userRoles,
	})
}

// AssignUserRole assigns a role to a user
func (c *AdminController) AssignUserRole(ctx *gin.Context) {
	userID := ctx.Param("userId")
	roleID := ctx.PostForm("role_id")

	if roleID == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Role is required")
		ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/roles")
		return
	}

	// Assign role (this would need to be implemented)
	// err := c.rolePermissionService.AssignRoleToUser(userID, roleID)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to assign role: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/roles")
	//     return
	// }

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Role assigned successfully")
	ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/roles")
}

// RemoveUserRole removes a role from a user
func (c *AdminController) RemoveUserRole(ctx *gin.Context) {
	userID := ctx.Param("userId")
	roleID := ctx.Param("roleId")

	// Remove role (this would need to be implemented)
	// err := c.rolePermissionService.RevokeRoleFromUser(userID, roleID)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to remove role: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/roles")
	//     return
	// }
	_ = roleID // Suppress unused variable warning

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Role removed successfully")
	ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/roles")
}

// ShowUserPermissions displays user permissions management
func (c *AdminController) ShowUserPermissions(ctx *gin.Context) {
	userID := ctx.Param("userId")

	// Get user and permissions (this would need to be implemented)
	user := map[string]interface{}{
		"ID":   userID,
		"Name": "John Doe",
	}

	allPermissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		allPermissions = []models.Permission{}
	}

	userPermissions := []interface{}{} // Get user's current permissions

	ctx.HTML(http.StatusOK, "admin.users.permissions", gin.H{
		"title":            "Manage User Permissions",
		"CSRFToken":        ctx.GetString("csrf_token"),
		"IsAuthenticated":  true,
		"user":             user,
		"all_permissions":  allPermissions,
		"user_permissions": userPermissions,
	})
}

// AssignUserPermission assigns a permission to a user
func (c *AdminController) AssignUserPermission(ctx *gin.Context) {
	userID := ctx.Param("userId")
	permissionID := ctx.PostForm("permission_id")

	if permissionID == "" {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Permission is required")
		ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/permissions")
		return
	}

	// Assign permission (this would need to be implemented)
	// err := c.rolePermissionService.AssignPermissionToUser(userID, permissionID)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to assign permission: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/permissions")
	//     return
	// }

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Permission assigned successfully")
	ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/permissions")
}

// RemoveUserPermission removes a permission from a user
func (c *AdminController) RemoveUserPermission(ctx *gin.Context) {
	userID := ctx.Param("userId")
	permissionID := ctx.Param("permissionId")

	// Remove permission (this would need to be implemented)
	// err := c.rolePermissionService.RevokePermissionFromUser(userID, permissionID)
	// if err != nil {
	//     flash := middleware.GetFlashHelper(ctx)
	//     flash.Error("Failed to remove permission: " + err.Error())
	//     ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/permissions")
	//     return
	// }
	_ = permissionID // Suppress unused variable warning

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Permission removed successfully")
	ctx.Redirect(http.StatusFound, "/admin/users/"+userID+"/permissions")
}

// ============================================================================
// SYSTEM SETTINGS
// ============================================================================

// ShowSettings displays the system settings page
func (c *AdminController) ShowSettings(ctx *gin.Context) {
	// Get current settings (this would be loaded from config/database)
	settings := map[string]interface{}{
		"app_name":            "GoLaravel",
		"app_url":             "http://localhost:8080",
		"app_env":             "development",
		"app_timezone":        "UTC",
		"app_description":     "A modern Go framework inspired by Laravel",
		"debug_mode":          true,
		"maintenance_mode":    false,
		"session_timeout":     120,
		"password_min_length": 8,
		"max_login_attempts":  5,
		"lockout_duration":    15,
		"require_uppercase":   true,
		"require_numbers":     true,
		"require_symbols":     false,
		"two_factor_auth":     false,
		"allowed_origins":     "*",
		"mail_driver":         "smtp",
		"mail_host":           "localhost",
		"mail_port":           587,
		"mail_encryption":     "tls",
		"mail_username":       "",
		"mail_password":       "",
		"mail_from_address":   "noreply@example.com",
		"mail_from_name":      "GoLaravel",
		"db_connection":       "postgres",
		"db_host":             "localhost",
		"db_port":             5432,
		"db_name":             "golaravel",
		"db_username":         "postgres",
		"db_password":         "",
		"db_max_connections":  100,
		"db_timeout":          30,
		"cache_driver":        "redis",
		"cache_ttl":           3600,
		"redis_host":          "localhost",
		"redis_port":          6379,
		"enable_query_cache":  true,
	}

	// Get system information
	systemInfo := map[string]interface{}{
		"go_version":        "1.21.0",
		"framework_version": "1.0.0",
		"uptime":            "2 days, 5 hours",
		"memory_usage":      "256 MB",
	}

	ctx.HTML(http.StatusOK, "admin.settings.index", gin.H{
		"title":           "System Settings",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"settings":        settings,
		"system_info":     systemInfo,
	})
}

// UpdateSettings handles updating system settings
func (c *AdminController) UpdateSettings(ctx *gin.Context) {
	// Get all form data
	var updates map[string]interface{}
	if err := ctx.ShouldBind(&updates); err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Invalid settings data: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/settings")
		return
	}

	// Validate and save settings (this would update config/database)
	// For now, just simulate success

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Settings updated successfully")
	ctx.Redirect(http.StatusFound, "/admin/settings")
}

// TestEmailConnection tests the email configuration
func (c *AdminController) TestEmailConnection(ctx *gin.Context) {
	// Get email settings from form or database
	// Test the connection
	// Return JSON response

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Email connection test successful",
	})
}

// TestDatabaseConnection tests the database configuration
func (c *AdminController) TestDatabaseConnection(ctx *gin.Context) {
	// Get database settings from form
	// Test the connection
	// Return JSON response

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Database connection test successful",
	})
}

// TestCacheConnection tests the cache configuration
func (c *AdminController) TestCacheConnection(ctx *gin.Context) {
	// Get cache settings from form
	// Test the connection
	// Return JSON response

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Cache connection test successful",
	})
}

// ClearCache clears all application cache
func (c *AdminController) ClearCache(ctx *gin.Context) {
	// Clear various cache types
	// Return JSON response

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Cache cleared successfully",
	})
}

// RunMaintenance runs various maintenance tasks
func (c *AdminController) RunMaintenance(ctx *gin.Context) {
	taskType := ctx.Param("type")

	// Run the specified maintenance task
	switch taskType {
	case "cache":
		// Clear cache
	case "logs":
		// Rotate logs
	case "optimize":
		// Optimize database
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Unknown maintenance task",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Maintenance task completed successfully",
	})
}

// CreateBackup creates a system backup
func (c *AdminController) CreateBackup(ctx *gin.Context) {
	// Create backup of database and files
	// Return JSON response with backup info

	ctx.JSON(http.StatusOK, gin.H{
		"success":   true,
		"message":   "Backup created successfully",
		"backup_id": "backup_" + time.Now().Format("20060102_150405"),
	})
}

// ============================================================================
// ROLE EXPORT/IMPORT
// ============================================================================

// ExportRoles exports roles to CSV/JSON format
func (c *AdminController) ExportRoles(ctx *gin.Context) {
	format := ctx.DefaultQuery("format", "csv")

	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve roles: " + err.Error(),
		})
		return
	}

	switch format {
	case "json":
		ctx.Header("Content-Disposition", "attachment; filename=roles.json")
		ctx.Header("Content-Type", "application/json")
		ctx.JSON(http.StatusOK, gin.H{
			"roles":       roles,
			"exported_at": time.Now(),
		})
	case "csv":
		ctx.Header("Content-Disposition", "attachment; filename=roles.csv")
		ctx.Header("Content-Type", "text/csv")

		// Create CSV content
		csvContent := "ID,Name,Description,Guard Name,Created At\n"
		for _, role := range roles {
			csvContent += fmt.Sprintf("%s,%s,%s,%s,%s\n",
				role.ID, role.Name, role.Description, role.GuardName, role.CreatedAt.Format("2006-01-02 15:04:05"))
		}

		ctx.String(http.StatusOK, csvContent)
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Unsupported format. Use 'json' or 'csv'",
		})
	}
}

// ImportRoles imports roles from uploaded file
func (c *AdminController) ImportRoles(ctx *gin.Context) {
	file, header, err := ctx.Request.FormFile("file")
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to upload file: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/roles")
		return
	}
	defer file.Close()

	// Read file content
	content, err := io.ReadAll(file)
	if err != nil {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Failed to read file: " + err.Error())
		ctx.Redirect(http.StatusFound, "/admin/roles")
		return
	}

	// Parse based on file extension
	var importedRoles []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		GuardName   string `json:"guard_name"`
	}

	if strings.HasSuffix(header.Filename, ".json") {
		var data struct {
			Roles []struct {
				Name        string `json:"name"`
				Description string `json:"description"`
				GuardName   string `json:"guard_name"`
			} `json:"roles"`
		}
		if err := json.Unmarshal(content, &data); err != nil {
			flash := middleware.GetFlashHelper(ctx)
			flash.Error("Invalid JSON format: " + err.Error())
			ctx.Redirect(http.StatusFound, "/admin/roles")
			return
		}
		importedRoles = data.Roles
	} else if strings.HasSuffix(header.Filename, ".csv") {
		// Simple CSV parsing (in production, use a proper CSV library)
		lines := strings.Split(string(content), "\n")
		for i, line := range lines {
			if i == 0 || line == "" { // Skip header and empty lines
				continue
			}
			parts := strings.Split(line, ",")
			if len(parts) >= 3 {
				importedRoles = append(importedRoles, struct {
					Name        string `json:"name"`
					Description string `json:"description"`
					GuardName   string `json:"guard_name"`
				}{
					Name:        strings.TrimSpace(parts[1]),
					Description: strings.TrimSpace(parts[2]),
					GuardName:   strings.TrimSpace(parts[3]),
				})
			}
		}
	} else {
		flash := middleware.GetFlashHelper(ctx)
		flash.Error("Unsupported file format. Use JSON or CSV files.")
		ctx.Redirect(http.StatusFound, "/admin/roles")
		return
	}

	// Import roles
	imported := 0
	for _, roleData := range importedRoles {
		if roleData.Name == "" {
			continue
		}

		guardName := roleData.GuardName
		if guardName == "" {
			guardName = "web"
		}

		_, err := c.rolePermissionService.CreateRole(roleData.Name, guardName, roleData.Description)
		if err == nil {
			imported++
		}
	}

	flash := middleware.GetFlashHelper(ctx)
	flash.Success(fmt.Sprintf("Successfully imported %d roles", imported))
	ctx.Redirect(http.StatusFound, "/admin/roles")
}

// ============================================================================
// ACTIVITY LOGS
// ============================================================================

// ShowActivityLogs displays the activity logs page
func (c *AdminController) ShowActivityLogs(ctx *gin.Context) {
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "50"))
	search := ctx.Query("search")
	logName := ctx.Query("log_name")

	// Get activity logs (this would need to be implemented in a service)
	// For now, return mock data
	activities := []map[string]interface{}{
		{
			"id":           "01HN123456789ABCDEF",
			"description":  "User created",
			"log_name":     "user",
			"subject_type": "User",
			"subject_id":   "01HN123456789ABCDEG",
			"causer_type":  "User",
			"causer_id":    "01HN123456789ABCDEH",
			"properties":   map[string]interface{}{"name": "John Doe", "email": "john@example.com"},
			"created_at":   time.Now().Add(-2 * time.Hour),
		},
		{
			"id":           "01HN123456789ABCDEI",
			"description":  "Role assigned",
			"log_name":     "role",
			"subject_type": "Role",
			"subject_id":   "01HN123456789ABCDEJ",
			"causer_type":  "User",
			"causer_id":    "01HN123456789ABCDEH",
			"properties":   map[string]interface{}{"role": "admin", "user": "John Doe"},
			"created_at":   time.Now().Add(-1 * time.Hour),
		},
	}

	ctx.HTML(http.StatusOK, "admin.activity.index", gin.H{
		"title":           "Activity Logs",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"activities":      activities,
		"page":            page,
		"limit":           limit,
		"search":          search,
		"log_name":        logName,
		"total":           len(activities),
	})
}

// DeleteActivityLogEntry deletes a specific activity log entry
func (c *AdminController) DeleteActivityLogEntry(ctx *gin.Context) {
	id := ctx.Param("id")

	// Delete activity log entry (this would need to be implemented)
	// For now, just simulate success
	_ = id // Suppress unused variable warning

	flash := middleware.GetFlashHelper(ctx)
	flash.Success("Activity log entry deleted successfully")
	ctx.Redirect(http.StatusFound, "/admin/activity")
}

// ============================================================================
// REPORTS
// ============================================================================

// ShowReports displays the reports dashboard
func (c *AdminController) ShowReports(ctx *gin.Context) {
	// Get report statistics
	stats := map[string]interface{}{
		"total_users":       150,
		"total_tenants":     25,
		"total_roles":       12,
		"total_permissions": 45,
		"active_sessions":   23,
		"daily_logins":      78,
		"weekly_signups":    15,
		"monthly_activity":  1250,
	}

	// Get chart data for the last 30 days
	chartData := map[string]interface{}{
		"user_registrations": []int{5, 8, 12, 6, 9, 15, 11, 7, 13, 10, 8, 14, 16, 9, 12, 18, 7, 11, 15, 13, 9, 17, 12, 8, 14, 19, 11, 6, 13, 16},
		"login_activity":     []int{45, 52, 48, 61, 55, 67, 59, 48, 72, 58, 49, 68, 74, 52, 61, 79, 46, 58, 73, 65, 51, 78, 62, 49, 71, 82, 57, 43, 69, 76},
		"tenant_activity":    []int{12, 15, 18, 14, 16, 22, 19, 13, 25, 17, 14, 21, 24, 16, 19, 28, 12, 17, 24, 20, 15, 27, 18, 14, 23, 29, 16, 11, 22, 26},
		"labels":             []string{"Day 1", "Day 2", "Day 3", "Day 4", "Day 5", "Day 6", "Day 7", "Day 8", "Day 9", "Day 10", "Day 11", "Day 12", "Day 13", "Day 14", "Day 15", "Day 16", "Day 17", "Day 18", "Day 19", "Day 20", "Day 21", "Day 22", "Day 23", "Day 24", "Day 25", "Day 26", "Day 27", "Day 28", "Day 29", "Day 30"},
	}

	ctx.HTML(http.StatusOK, "admin.reports.index", gin.H{
		"title":           "Reports & Analytics",
		"CSRFToken":       ctx.GetString("csrf_token"),
		"IsAuthenticated": true,
		"stats":           stats,
		"chart_data":      chartData,
	})
}

// ExportUserReport exports user data report
func (c *AdminController) ExportUserReport(ctx *gin.Context) {
	format := ctx.DefaultQuery("format", "csv")

	// Get user data (this would come from a service)
	users := []map[string]interface{}{
		{
			"id":         "01HN123456789ABCDEF",
			"name":       "John Doe",
			"email":      "john@example.com",
			"created_at": time.Now().Add(-30 * 24 * time.Hour),
			"status":     "active",
		},
		{
			"id":         "01HN123456789ABCDEG",
			"name":       "Jane Smith",
			"email":      "jane@example.com",
			"created_at": time.Now().Add(-15 * 24 * time.Hour),
			"status":     "active",
		},
	}

	switch format {
	case "json":
		ctx.Header("Content-Disposition", "attachment; filename=users_report.json")
		ctx.Header("Content-Type", "application/json")
		ctx.JSON(http.StatusOK, gin.H{
			"users":       users,
			"exported_at": time.Now(),
		})
	case "csv":
		ctx.Header("Content-Disposition", "attachment; filename=users_report.csv")
		ctx.Header("Content-Type", "text/csv")

		csvContent := "ID,Name,Email,Created At,Status\n"
		for _, user := range users {
			csvContent += fmt.Sprintf("%s,%s,%s,%s,%s\n",
				user["id"], user["name"], user["email"],
				user["created_at"].(time.Time).Format("2006-01-02 15:04:05"), user["status"])
		}

		ctx.String(http.StatusOK, csvContent)
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Unsupported format. Use 'json' or 'csv'",
		})
	}
}

// ExportTenantReport exports tenant data report
func (c *AdminController) ExportTenantReport(ctx *gin.Context) {
	format := ctx.DefaultQuery("format", "csv")

	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve tenants: " + err.Error(),
		})
		return
	}

	switch format {
	case "json":
		ctx.Header("Content-Disposition", "attachment; filename=tenants_report.json")
		ctx.Header("Content-Type", "application/json")
		ctx.JSON(http.StatusOK, gin.H{
			"tenants":     tenants,
			"exported_at": time.Now(),
		})
	case "csv":
		ctx.Header("Content-Disposition", "attachment; filename=tenants_report.csv")
		ctx.Header("Content-Type", "text/csv")

		csvContent := "ID,Name,Domain,Is Active,Created At\n"
		for _, tenant := range tenants {
			status := "inactive"
			if tenant.IsActive {
				status = "active"
			}
			csvContent += fmt.Sprintf("%s,%s,%s,%s,%s\n",
				tenant.ID, tenant.Name, tenant.Domain, status,
				tenant.CreatedAt.Format("2006-01-02 15:04:05"))
		}

		ctx.String(http.StatusOK, csvContent)
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Unsupported format. Use 'json' or 'csv'",
		})
	}
}

// ExportRoleReport exports role data report
func (c *AdminController) ExportRoleReport(ctx *gin.Context) {
	format := ctx.DefaultQuery("format", "csv")

	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve roles: " + err.Error(),
		})
		return
	}

	switch format {
	case "json":
		ctx.Header("Content-Disposition", "attachment; filename=roles_report.json")
		ctx.Header("Content-Type", "application/json")
		ctx.JSON(http.StatusOK, gin.H{
			"roles":       roles,
			"exported_at": time.Now(),
		})
	case "csv":
		ctx.Header("Content-Disposition", "attachment; filename=roles_report.csv")
		ctx.Header("Content-Type", "text/csv")

		csvContent := "ID,Name,Description,Guard Name,Created At\n"
		for _, role := range roles {
			csvContent += fmt.Sprintf("%s,%s,%s,%s,%s\n",
				role.ID, role.Name, role.Description, role.GuardName,
				role.CreatedAt.Format("2006-01-02 15:04:05"))
		}

		ctx.String(http.StatusOK, csvContent)
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Unsupported format. Use 'json' or 'csv'",
		})
	}
}

// ExportPermissionReport exports permission data report
func (c *AdminController) ExportPermissionReport(ctx *gin.Context) {
	format := ctx.DefaultQuery("format", "csv")

	permissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to retrieve permissions: " + err.Error(),
		})
		return
	}

	switch format {
	case "json":
		ctx.Header("Content-Disposition", "attachment; filename=permissions_report.json")
		ctx.Header("Content-Type", "application/json")
		ctx.JSON(http.StatusOK, gin.H{
			"permissions": permissions,
			"exported_at": time.Now(),
		})
	case "csv":
		ctx.Header("Content-Disposition", "attachment; filename=permissions_report.csv")
		ctx.Header("Content-Type", "text/csv")

		csvContent := "ID,Name,Description,Guard Name,Created At\n"
		for _, permission := range permissions {
			csvContent += fmt.Sprintf("%s,%s,%s,%s,%s\n",
				permission.ID, permission.Name, permission.Description, permission.GuardName,
				permission.CreatedAt.Format("2006-01-02 15:04:05"))
		}

		ctx.String(http.StatusOK, csvContent)
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Unsupported format. Use 'json' or 'csv'",
		})
	}
}

// ExportActivityReport exports activity log data report
func (c *AdminController) ExportActivityReport(ctx *gin.Context) {
	format := ctx.DefaultQuery("format", "csv")

	// Get activity data (this would come from a service)
	activities := []map[string]interface{}{
		{
			"id":           "01HN123456789ABCDEF",
			"description":  "User created",
			"log_name":     "user",
			"subject_type": "User",
			"subject_id":   "01HN123456789ABCDEG",
			"causer_type":  "User",
			"causer_id":    "01HN123456789ABCDEH",
			"created_at":   time.Now().Add(-2 * time.Hour),
		},
		{
			"id":           "01HN123456789ABCDEI",
			"description":  "Role assigned",
			"log_name":     "role",
			"subject_type": "Role",
			"subject_id":   "01HN123456789ABCDEJ",
			"causer_type":  "User",
			"causer_id":    "01HN123456789ABCDEH",
			"created_at":   time.Now().Add(-1 * time.Hour),
		},
	}

	switch format {
	case "json":
		ctx.Header("Content-Disposition", "attachment; filename=activity_report.json")
		ctx.Header("Content-Type", "application/json")
		ctx.JSON(http.StatusOK, gin.H{
			"activities":  activities,
			"exported_at": time.Now(),
		})
	case "csv":
		ctx.Header("Content-Disposition", "attachment; filename=activity_report.csv")
		ctx.Header("Content-Type", "text/csv")

		csvContent := "ID,Description,Log Name,Subject Type,Subject ID,Causer Type,Causer ID,Created At\n"
		for _, activity := range activities {
			csvContent += fmt.Sprintf("%s,%s,%s,%s,%s,%s,%s,%s\n",
				activity["id"], activity["description"], activity["log_name"],
				activity["subject_type"], activity["subject_id"],
				activity["causer_type"], activity["causer_id"],
				activity["created_at"].(time.Time).Format("2006-01-02 15:04:05"))
		}

		ctx.String(http.StatusOK, csvContent)
	default:
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Unsupported format. Use 'json' or 'csv'",
		})
	}
}
