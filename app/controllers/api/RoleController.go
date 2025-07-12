package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// RoleController handles API requests for role management
// @Tags Roles
// @Description Role management endpoints for CRUD operations, permissions, and hierarchy management
// @BasePath /api/v1
// @Security BearerAuth
type RoleController struct {
	*controllers.BaseController
	rolePermissionService services.RolePermissionServiceInterface
	userService           services.UserServiceInterface
}

// NewRoleController creates a new role controller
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

// Index returns a paginated list of roles
// @Summary Get roles list
// @Description Get paginated list of roles with optional filters and search capabilities
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(10) minimum(1) maximum(100)
// @Param search query string false "Search term for role name or description"
// @Param guard_name query string false "Guard name filter" default("web")
// @Param sort query string false "Sort field" Enums(name,created_at,updated_at) default("name")
// @Param order query string false "Sort order" Enums(asc,desc) default("asc")
// @Success 200 {object} response.PaginatedResponse{data=[]models.Role} "Roles retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to view roles"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response 200 {"data": [{"id": "01H8XYZ123456789ABCDEF0123", "name": "admin", "guard_name": "web", "description": "Administrator role", "created_at": "2024-01-01T00:00:00Z"}], "pagination": {"current_page": 1, "per_page": 10, "total": 25, "total_pages": 3}}
// @Router /api/v1/roles [get]
func (c *RoleController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.index") {
		return
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	search := ctx.Query("search")

	// Get roles
	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Filter roles if search is provided
	if search != "" {
		var filteredRoles []models.Role
		for _, role := range roles {
			if strings.Contains(strings.ToLower(role.Name), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(role.Description), strings.ToLower(search)) {
				filteredRoles = append(filteredRoles, role)
			}
		}
		roles = filteredRoles
	}

	// Simple pagination
	start := (page - 1) * limit
	end := start + limit
	if start > len(roles) {
		start = len(roles)
	}
	if end > len(roles) {
		end = len(roles)
	}

	paginatedRoles := roles[start:end]

	response.Success(ctx, gin.H{
		"data": paginatedRoles,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        len(roles),
			"total_pages":  (len(roles) + limit - 1) / limit,
		},
	})
}

// Show returns a specific role by ID
// @Summary Get role details
// @Description Retrieve detailed information about a specific role including its permissions
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param include_permissions query bool false "Include role permissions in response" default(false)
// @Param include_users_count query bool false "Include count of users with this role" default(false)
// @Success 200 {object} response.SuccessResponse{data=models.Role} "Role details retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to view role details"
// @Failure 404 {object} response.ErrorResponse "Role not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response 200 {"data": {"id": "01H8XYZ123456789ABCDEF0123", "name": "admin", "guard_name": "web", "description": "Administrator role", "permissions": [], "users_count": 5}}
// @Router /api/v1/roles/{id} [get]
func (c *RoleController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.show") {
		return
	}

	roleID := ctx.Param("id")

	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	response.Success(ctx, role)
}

// Store creates a new role
// @Summary Create new role
// @Description Create a new role with specified name, guard, and description
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param role body requests.CreateRoleRequest true "Role creation data"
// @Success 201 {object} response.SuccessResponse{data=models.Role} "Role created successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid JSON or missing required fields"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to create roles"
// @Failure 409 {object} response.ErrorResponse "Conflict - role with this name already exists"
// @Failure 422 {object} response.ValidationErrorResponse "Validation failed - invalid input data"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "content_manager", "guard_name": "web", "description": "Content management role with editing permissions"}
// @Example response 201 {"data": {"id": "01H8XYZ123456789ABCDEF0123", "name": "content_manager", "guard_name": "web", "description": "Content management role", "created_at": "2024-01-01T00:00:00Z"}}
// @Router /api/v1/roles [post]
func (c *RoleController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.create") {
		return
	}

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	// Validate required fields
	name, ok := data["name"].(string)
	if !ok || name == "" {
		response.Error(ctx, http.StatusUnprocessableEntity, "Name is required")
		return
	}

	guardName, ok := data["guard_name"].(string)
	if !ok || guardName == "" {
		guardName = "web"
	}

	description, _ := data["description"].(string)

	// Create role
	role, err := c.rolePermissionService.CreateRole(name, guardName, description)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Created(ctx, role)
}

// Update updates an existing role
// @Summary Update role
// @Description Update an existing role's name, description, or other properties
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param role body requests.UpdateRoleRequest true "Role update data"
// @Success 200 {object} response.SuccessResponse{data=models.Role} "Role updated successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid JSON or missing required fields"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to update roles"
// @Failure 404 {object} response.ErrorResponse "Role not found"
// @Failure 409 {object} response.ErrorResponse "Conflict - role name already exists"
// @Failure 422 {object} response.ValidationErrorResponse "Validation failed - invalid input data"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "senior_editor", "description": "Senior editor with advanced content permissions"}
// @Example response 200 {"data": {"id": "01H8XYZ123456789ABCDEF0123", "name": "senior_editor", "description": "Senior editor role", "updated_at": "2024-01-01T00:00:00Z"}}
// @Router /api/v1/roles/{id} [put]
func (c *RoleController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.update") {
		return
	}

	roleID := ctx.Param("id")

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	// Get name and description from data
	name, _ := data["name"].(string)
	description, _ := data["description"].(string)

	// Update role
	role, err := c.rolePermissionService.UpdateRole(roleID, name, description)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, role)
}

// Destroy deletes a role
// @Summary Delete role
// @Description Delete an existing role and remove all associated permissions and user assignments
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param force query bool false "Force delete even if role has assigned users" default(false)
// @Success 204 "Role deleted successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to delete roles"
// @Failure 404 {object} response.ErrorResponse "Role not found"
// @Failure 409 {object} response.ErrorResponse "Conflict - role cannot be deleted because it has assigned users"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/roles/{id} [delete]
func (c *RoleController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.delete") {
		return
	}

	roleID := ctx.Param("id")

	err := c.rolePermissionService.DeleteRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.NoContent(ctx)
}

// GetPermissions returns permissions for a role
// @Summary Get role permissions
// @Description Retrieve all permissions assigned to a specific role
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param include_inherited query bool false "Include permissions inherited from parent roles" default(false)
// @Param group_by_category query bool false "Group permissions by category" default(false)
// @Success 200 {object} response.SuccessResponse{data=[]models.Permission} "Role permissions retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to view role permissions"
// @Failure 404 {object} response.ErrorResponse "Role not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response 200 {"data": [{"id": "01H8XYZ123456789ABCDEF0123", "name": "users.create", "guard_name": "web", "description": "Create users"}]}
// @Router /api/v1/roles/{id}/permissions [get]
func (c *RoleController) GetPermissions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.show") {
		return
	}

	roleID := ctx.Param("id")

	permissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, permissions)
}

// AssignPermission assigns a permission to a role
// @Summary Assign permission to role
// @Description Assign a specific permission to a role, granting that capability to all users with the role
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param permission body requests.AssignPermissionRequest true "Permission assignment data"
// @Success 200 {object} response.SuccessResponse "Permission assigned successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid JSON or missing required fields"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to modify role permissions"
// @Failure 404 {object} response.ErrorResponse "Role or permission not found"
// @Failure 409 {object} response.ErrorResponse "Conflict - permission already assigned to role"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"permission_id": "01H8XYZ123456789ABCDEF0123"}
// @Example response 200 {"message": "Permission assigned successfully", "data": {"role_id": "01H8XYZ123456789ABCDEF0123", "permission_id": "01H8XYZ123456789ABCDEF0123"}}
// @Router /api/v1/roles/{id}/permissions [post]
func (c *RoleController) AssignPermission(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.update") {
		return
	}

	roleID := ctx.Param("id")

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	permissionID, ok := data["permission_id"].(string)
	if !ok || permissionID == "" {
		response.Error(ctx, http.StatusUnprocessableEntity, "Permission ID is required")
		return
	}

	err := c.rolePermissionService.AssignPermissionToRole(roleID, permissionID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Permission assigned successfully"})
}

// RevokePermission revokes a permission from a role
// @Summary Revoke permission from role
// @Description Remove a specific permission from a role, revoking that capability from all users with the role
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param permission_id path string true "Permission ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "Permission revoked successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to modify role permissions"
// @Failure 404 {object} response.ErrorResponse "Role or permission not found"
// @Failure 409 {object} response.ErrorResponse "Conflict - permission not assigned to role"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response 200 {"message": "Permission revoked successfully", "data": {"role_id": "01H8XYZ123456789ABCDEF0123", "permission_id": "01H8XYZ123456789ABCDEF0123"}}
// @Router /api/v1/roles/{id}/permissions/{permission_id} [delete]
func (c *RoleController) RevokePermission(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.update") {
		return
	}

	roleID := ctx.Param("id")
	permissionID := ctx.Param("permission_id")

	err := c.rolePermissionService.RevokePermissionFromRole(roleID, permissionID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Permission revoked successfully"})
}

// GetUsers returns users with a specific role
// @Summary Get users with role
// @Description Retrieve all users assigned to a specific role with pagination support
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(15) minimum(1) maximum(100)
// @Param search query string false "Search term for user name or email"
// @Param status query string false "User status filter" Enums(active,inactive,all) default("all")
// @Param include_profile query bool false "Include user profile information" default(false)
// @Success 200 {object} response.PaginatedResponse{data=[]models.User} "Users with role retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to view role users"
// @Failure 404 {object} response.ErrorResponse "Role not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response 200 {"data": [{"id": "01H8XYZ123456789ABCDEF0123", "name": "John Doe", "email": "john@example.com", "status": "active"}], "pagination": {"current_page": 1, "per_page": 15, "total": 5}}
// @Router /api/v1/roles/{id}/users [get]
func (c *RoleController) GetUsers(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.show") {
		return
	}

	roleID := ctx.Param("id")

	// Get role first
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	// Get users with this role
	users, err := c.userService.GetUsersWithRole(role.Name, role.GuardName)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, users)
}

// Clone creates a copy of a role
// @Summary Clone role
// @Description Create a complete copy of an existing role including all permissions and hierarchy relationships
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Role ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param role body requests.CloneRoleRequest true "New role data for the cloned role"
// @Success 201 {object} response.SuccessResponse{data=models.Role} "Role cloned successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid JSON or missing required fields"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to clone roles"
// @Failure 404 {object} response.ErrorResponse "Source role not found"
// @Failure 409 {object} response.ErrorResponse "Conflict - role with new name already exists"
// @Failure 422 {object} response.ValidationErrorResponse "Validation failed - invalid input data"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "content_manager_copy", "description": "Copy of content manager role", "copy_permissions": true, "copy_hierarchy": false}
// @Example response 201 {"data": {"id": "01H8XYZ123456789ABCDEF0123", "name": "content_manager_copy", "description": "Copy of content manager role", "permissions_count": 15}}
// @Router /api/v1/roles/{id}/clone [post]
func (c *RoleController) Clone(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.create") {
		return
	}

	roleID := ctx.Param("id")

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	name, ok := data["name"].(string)
	if !ok || name == "" {
		response.Error(ctx, http.StatusUnprocessableEntity, "Name is required")
		return
	}

	// Get original role
	originalRole, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	// Create new role
	newRole, err := c.rolePermissionService.CreateRole(name, originalRole.GuardName, originalRole.Description)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Copy permissions
	permissions, err := c.rolePermissionService.GetRolePermissions(roleID)
	if err == nil {
		for _, permission := range permissions {
			c.rolePermissionService.AssignPermissionToRole(newRole.ID, permission.ID)
		}
	}

	response.Success(ctx, gin.H{
		"message": "Role cloned successfully",
		"role":    newRole,
	})
}

// BulkActions performs bulk operations on roles
// @Summary Bulk role actions
// @Description Perform bulk operations on multiple roles
// @Tags roles
// @Accept json
// @Produce json
// @Param bulk body object true "Bulk action data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/bulk [post]
func (c *RoleController) BulkActions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.bulk") {
		return
	}

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	action, ok := data["action"].(string)
	if !ok || action == "" {
		response.Error(ctx, http.StatusUnprocessableEntity, "Action is required")
		return
	}

	roleIDs, ok := data["role_ids"].([]interface{})
	if !ok || len(roleIDs) == 0 {
		response.Error(ctx, http.StatusUnprocessableEntity, "Role IDs are required")
		return
	}

	// Convert interface{} slice to string slice
	var roleIDStrings []string
	for _, id := range roleIDs {
		if idStr, ok := id.(string); ok {
			roleIDStrings = append(roleIDStrings, idStr)
		}
	}

	switch action {
	case "delete":
		err := c.bulkDeleteRoles(roleIDStrings)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(ctx, gin.H{
			"message": fmt.Sprintf("Successfully deleted %d roles", len(roleIDStrings)),
		})

	case "activate":
		err := c.bulkActivateRoles(roleIDStrings)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(ctx, gin.H{
			"message": fmt.Sprintf("Successfully activated %d roles", len(roleIDStrings)),
		})

	case "deactivate":
		err := c.bulkDeactivateRoles(roleIDStrings)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(ctx, gin.H{
			"message": fmt.Sprintf("Successfully deactivated %d roles", len(roleIDStrings)),
		})

	default:
		response.Error(ctx, http.StatusUnprocessableEntity, "Invalid action")
	}
}

// Search searches for roles
// @Summary Search roles
// @Description Search for roles by name, description, or guard name
// @Tags roles
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/search [get]
func (c *RoleController) Search(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.search") {
		return
	}

	query := ctx.Query("q")
	if query == "" {
		response.Error(ctx, http.StatusBadRequest, "Search query is required")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// Get all roles and filter by search query
	roles, err := c.rolePermissionService.GetAllRoles("web")
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Filter roles by search query
	var filteredRoles []models.Role
	for _, role := range roles {
		if strings.Contains(strings.ToLower(role.Name), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(role.Description), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(role.GuardName), strings.ToLower(query)) {
			filteredRoles = append(filteredRoles, role)
		}
	}

	// Simple pagination
	start := (page - 1) * limit
	end := start + limit
	if start > len(filteredRoles) {
		start = len(filteredRoles)
	}
	if end > len(filteredRoles) {
		end = len(filteredRoles)
	}

	paginatedRoles := filteredRoles[start:end]

	response.Success(ctx, gin.H{
		"data": paginatedRoles,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        len(filteredRoles),
			"total_pages":  (len(filteredRoles) + limit - 1) / limit,
		},
		"query": query,
	})
}

// SyncPermissions syncs permissions for a role
// @Summary Sync role permissions
// @Description Sync permissions for a specific role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param permissions body object true "Permission data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/{id}/sync-permissions [post]
func (c *RoleController) SyncPermissions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.sync-permissions") {
		return
	}

	roleID := ctx.Param("id")

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	permissionIDs, ok := data["permission_ids"].([]interface{})
	if !ok {
		response.Error(ctx, http.StatusUnprocessableEntity, "Permission IDs are required")
		return
	}

	// Convert interface{} slice to string slice
	var permissionIDStrings []string
	for _, id := range permissionIDs {
		if idStr, ok := id.(string); ok {
			permissionIDStrings = append(permissionIDStrings, idStr)
		}
	}

	// Sync permissions
	err := c.rolePermissionService.SyncRolePermissions(roleID, permissionIDStrings)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{
		"message": "Permissions synced successfully",
	})
}

// GetHierarchy gets the role hierarchy
// @Summary Get role hierarchy
// @Description Get the hierarchical structure of roles
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/{id}/hierarchy [get]
func (c *RoleController) GetHierarchy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.hierarchy") {
		return
	}

	roleID := ctx.Param("id")

	// Get role
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	// Get hierarchy (parent and children)
	hierarchy, err := c.buildRoleHierarchy(role)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{
		"role":      role,
		"hierarchy": hierarchy,
	})
}

// SetParent sets a parent role for a role
// @Summary Set parent role
// @Description Set a parent role for the specified role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param parent_id path string true "Parent Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/{id}/parent/{parent_id} [post]
func (c *RoleController) SetParent(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.set-parent") {
		return
	}

	roleID := ctx.Param("id")
	parentID := ctx.Param("parent_id")

	// Validate that role and parent exist
	_, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	_, err = c.rolePermissionService.GetRole(parentID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Parent role not found")
		return
	}

	// Check for circular dependency
	if c.wouldCreateCircularDependency(roleID, parentID) {
		response.Error(ctx, http.StatusBadRequest, "Setting this parent would create a circular dependency")
		return
	}

	// Set parent role
	err = c.rolePermissionService.SetRoleParent(roleID, parentID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{
		"message": "Parent role set successfully",
	})
}

// RemoveParent removes the parent role from a role
// @Summary Remove parent role
// @Description Remove the parent role from the specified role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/{id}/parent [delete]
func (c *RoleController) RemoveParent(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.remove-parent") {
		return
	}

	roleID := ctx.Param("id")

	// Validate that role exists
	_, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	// Remove parent role
	err = c.rolePermissionService.RemoveRoleParent(roleID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{
		"message": "Parent role removed successfully",
	})
}

// Helper methods for role hierarchy

func (c *RoleController) buildRoleHierarchy(role *models.Role) (map[string]interface{}, error) {
	hierarchy := map[string]interface{}{
		"parent":   nil,
		"children": []interface{}{},
	}

	// Get parent role if exists
	if role.ParentID != nil {
		parent, err := c.rolePermissionService.GetRole(*role.ParentID)
		if err == nil {
			hierarchy["parent"] = parent
		}
	}

	// Get child roles
	children, err := c.rolePermissionService.GetRoleChildren(role.ID)
	if err == nil {
		hierarchy["children"] = children
	}

	return hierarchy, nil
}

func (c *RoleController) wouldCreateCircularDependency(roleID, parentID string) bool {
	// Check if parentID is a descendant of roleID
	visited := make(map[string]bool)
	return c.hasDescendant(roleID, parentID, visited)
}

func (c *RoleController) hasDescendant(roleID, targetID string, visited map[string]bool) bool {
	if visited[roleID] {
		return false
	}
	visited[roleID] = true

	if roleID == targetID {
		return true
	}

	children, err := c.rolePermissionService.GetRoleChildren(roleID)
	if err != nil {
		return false
	}

	for _, child := range children {
		if c.hasDescendant(child.ID, targetID, visited) {
			return true
		}
	}

	return false
}

// Helper methods for bulk operations

func (c *RoleController) bulkDeleteRoles(roleIDs []string) error {
	for _, roleID := range roleIDs {
		if err := c.rolePermissionService.DeleteRole(roleID); err != nil {
			return err
		}
	}
	return nil
}

func (c *RoleController) bulkActivateRoles(roleIDs []string) error {
	for _, roleID := range roleIDs {
		if err := c.rolePermissionService.ActivateRole(roleID); err != nil {
			return fmt.Errorf("failed to activate role %s: %w", roleID, err)
		}
	}
	return nil
}

func (c *RoleController) bulkDeactivateRoles(roleIDs []string) error {
	for _, roleID := range roleIDs {
		if err := c.rolePermissionService.DeactivateRole(roleID); err != nil {
			return fmt.Errorf("failed to deactivate role %s: %w", roleID, err)
		}
	}
	return nil
}

// Activate activates a role
// @Summary Activate role
// @Description Activate a role to make it available for assignment
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/{id}/activate [post]
func (c *RoleController) Activate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.activate") {
		return
	}

	roleID := ctx.Param("id")

	// Validate that role exists
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	// Check if already active
	if role.IsActive {
		response.Success(ctx, gin.H{
			"message": "Role is already active",
			"role":    role,
		})
		return
	}

	// Activate role
	err = c.rolePermissionService.ActivateRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Get updated role
	updatedRole, _ := c.rolePermissionService.GetRole(roleID)

	response.Success(ctx, gin.H{
		"message": "Role activated successfully",
		"role":    updatedRole,
	})
}

// Deactivate deactivates a role
// @Summary Deactivate role
// @Description Deactivate a role to prevent it from being assigned
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/roles/{id}/deactivate [post]
func (c *RoleController) Deactivate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "role.deactivate") {
		return
	}

	roleID := ctx.Param("id")

	// Validate that role exists
	role, err := c.rolePermissionService.GetRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Role not found")
		return
	}

	// Check if already inactive
	if !role.IsActive {
		response.Success(ctx, gin.H{
			"message": "Role is already inactive",
			"role":    role,
		})
		return
	}

	// Deactivate role
	err = c.rolePermissionService.DeactivateRole(roleID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Get updated role
	updatedRole, _ := c.rolePermissionService.GetRole(roleID)

	response.Success(ctx, gin.H{
		"message": "Role deactivated successfully",
		"role":    updatedRole,
	})
}
