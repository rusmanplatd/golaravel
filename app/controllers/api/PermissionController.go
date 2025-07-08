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

// PermissionController handles API requests for permission management
// @Tags Permissions
// @Description Permission management endpoints for CRUD operations, role assignments, and user management
// @BasePath /api/v1
// @Security BearerAuth
type PermissionController struct {
	*controllers.BaseController
	rolePermissionService services.RolePermissionServiceInterface
}

// NewPermissionController creates a new permission controller
func NewPermissionController(
	rolePermissionService services.RolePermissionServiceInterface,
) *PermissionController {
	return &PermissionController{
		BaseController:        controllers.NewBaseController(),
		rolePermissionService: rolePermissionService,
	}
}

// Index returns a paginated list of permissions
// @Summary Get permissions list
// @Description Get paginated list of permissions with optional filters and search capabilities
// @Tags Permissions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(10) minimum(1) maximum(100)
// @Param search query string false "Search term for permission name or description"
// @Param guard_name query string false "Guard name filter" default("web")
// @Param category query string false "Permission category filter"
// @Param sort query string false "Sort field" Enums(name,created_at,updated_at) default("name")
// @Param order query string false "Sort order" Enums(asc,desc) default("asc")
// @Success 200 {object} response.PaginatedResponse{data=[]models.Permission} "Permissions retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to view permissions"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response 200 {"data": [{"id": "01H8XYZ123456789ABCDEF0123", "name": "users.create", "guard_name": "web", "description": "Create users", "created_at": "2024-01-01T00:00:00Z"}], "pagination": {"current_page": 1, "per_page": 10, "total": 50, "total_pages": 5}}
// @Router /api/v1/permissions [get]
func (c *PermissionController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.index") {
		return
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	search := ctx.Query("search")

	// Get permissions
	permissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Filter permissions if search is provided
	if search != "" {
		var filteredPermissions []models.Permission
		for _, permission := range permissions {
			if strings.Contains(strings.ToLower(permission.Name), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(permission.Description), strings.ToLower(search)) {
				filteredPermissions = append(filteredPermissions, permission)
			}
		}
		permissions = filteredPermissions
	}

	// Simple pagination
	start := (page - 1) * limit
	end := start + limit
	if start > len(permissions) {
		start = len(permissions)
	}
	if end > len(permissions) {
		end = len(permissions)
	}

	paginatedPermissions := permissions[start:end]

	response.Success(ctx, gin.H{
		"data": paginatedPermissions,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        len(permissions),
			"total_pages":  (len(permissions) + limit - 1) / limit,
		},
	})
}

// Show returns a specific permission by ID
// @Summary Get permission details
// @Description Retrieve detailed information about a specific permission including roles and users
// @Tags Permissions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Permission ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param include_roles query bool false "Include roles that have this permission" default(false)
// @Param include_users_count query bool false "Include count of users with this permission" default(false)
// @Success 200 {object} response.SuccessResponse{data=models.Permission} "Permission details retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to view permission details"
// @Failure 404 {object} response.ErrorResponse "Permission not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response 200 {"data": {"id": "01H8XYZ123456789ABCDEF0123", "name": "users.create", "guard_name": "web", "description": "Create users", "roles": [], "users_count": 15}}
// @Router /api/v1/permissions/{id} [get]
func (c *PermissionController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.show") {
		return
	}

	permissionID := ctx.Param("id")

	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Permission not found")
		return
	}

	response.Success(ctx, permission)
}

// Store creates a new permission
// @Summary Create new permission
// @Description Create a new permission with specified name, guard, and description
// @Tags Permissions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param permission body requests.CreatePermissionRequest true "Permission creation data"
// @Success 201 {object} response.SuccessResponse{data=models.Permission} "Permission created successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid JSON or missing required fields"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to create permissions"
// @Failure 409 {object} response.ErrorResponse "Conflict - permission with this name already exists"
// @Failure 422 {object} response.ValidationErrorResponse "Validation failed - invalid input data"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "posts.publish", "guard_name": "web", "description": "Publish posts and articles", "category": "content"}
// @Example response 201 {"data": {"id": "01H8XYZ123456789ABCDEF0123", "name": "posts.publish", "guard_name": "web", "description": "Publish posts", "created_at": "2024-01-01T00:00:00Z"}}
// @Router /api/v1/permissions [post]
func (c *PermissionController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.create") {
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

	// Create permission
	permission, err := c.rolePermissionService.CreatePermission(name, guardName, description)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Created(ctx, permission)
}

// Update updates an existing permission
// @Summary Update permission
// @Description Update an existing permission's name, description, or other properties
// @Tags Permissions
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Permission ID (ULID format)" format("ulid") example("01H8XYZ123456789ABCDEF0123")
// @Param permission body requests.UpdatePermissionRequest true "Permission update data"
// @Success 200 {object} response.SuccessResponse{data=models.Permission} "Permission updated successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid JSON or missing required fields"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing authentication token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions to update permissions"
// @Failure 404 {object} response.ErrorResponse "Permission not found"
// @Failure 409 {object} response.ErrorResponse "Conflict - permission name already exists"
// @Failure 422 {object} response.ValidationErrorResponse "Validation failed - invalid input data"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "posts.publish_advanced", "description": "Advanced post publishing with scheduling"}
// @Example response 200 {"data": {"id": "01H8XYZ123456789ABCDEF0123", "name": "posts.publish_advanced", "description": "Advanced publishing", "updated_at": "2024-01-01T00:00:00Z"}}
// @Router /api/v1/permissions/{id} [put]
func (c *PermissionController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.update") {
		return
	}

	permissionID := ctx.Param("id")

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	// Get name and description from data
	name, _ := data["name"].(string)
	description, _ := data["description"].(string)

	// Update permission
	permission, err := c.rolePermissionService.UpdatePermission(permissionID, name, description)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, permission)
}

// Destroy deletes a permission
// @Summary Delete permission
// @Description Delete a permission
// @Tags permissions
// @Accept json
// @Produce json
// @Param id path string true "Permission ID"
// @Success 204 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/permissions/{id} [delete]
func (c *PermissionController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.delete") {
		return
	}

	permissionID := ctx.Param("id")

	err := c.rolePermissionService.DeletePermission(permissionID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.NoContent(ctx)
}

// GetRoles returns roles that have a specific permission
// @Summary Get roles with permission
// @Description Get roles that have a specific permission
// @Tags permissions
// @Accept json
// @Produce json
// @Param id path string true "Permission ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/permissions/{id}/roles [get]
func (c *PermissionController) GetRoles(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.show") {
		return
	}

	permissionID := ctx.Param("id")

	// Get permission first
	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Permission not found")
		return
	}

	// Get all roles and filter those with this permission
	roles, err := c.rolePermissionService.GetAllRoles(permission.GuardName)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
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

	response.Success(ctx, rolesWithPermission)
}

// GetUsers returns users that have a specific permission
// @Summary Get users with permission
// @Description Get users that have a specific permission (directly or via roles)
// @Tags permissions
// @Accept json
// @Produce json
// @Param id path string true "Permission ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/permissions/{id}/users [get]
func (c *PermissionController) GetUsers(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.show") {
		return
	}

	permissionID := ctx.Param("id")

	// Get permission first
	permission, err := c.rolePermissionService.GetPermission(permissionID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Permission not found")
		return
	}

	// Get users with this permission
	users, err := c.rolePermissionService.GetUsersWithPermission(permission.Name, permission.GuardName)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, users)
}

// BulkCreate creates multiple permissions at once
// @Summary Bulk create permissions
// @Description Create multiple permissions at once
// @Tags permissions
// @Accept json
// @Produce json
// @Param permissions body object true "Permissions data"
// @Success 201 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/permissions/bulk [post]
func (c *PermissionController) BulkCreate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.create") {
		return
	}

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	// Get permission names
	namesInterface, ok := data["permission_names"]
	if !ok {
		response.Error(ctx, http.StatusUnprocessableEntity, "permission_names is required")
		return
	}

	var permissionNames []string
	switch names := namesInterface.(type) {
	case []interface{}:
		for _, name := range names {
			if nameStr, ok := name.(string); ok && nameStr != "" {
				permissionNames = append(permissionNames, strings.TrimSpace(nameStr))
			}
		}
	case []string:
		for _, name := range names {
			if name != "" {
				permissionNames = append(permissionNames, strings.TrimSpace(name))
			}
		}
	default:
		response.Error(ctx, http.StatusUnprocessableEntity, "permission_names must be an array of strings")
		return
	}

	if len(permissionNames) == 0 {
		response.Error(ctx, http.StatusUnprocessableEntity, "No valid permission names provided")
		return
	}

	guardName, ok := data["guard_name"].(string)
	if !ok || guardName == "" {
		guardName = "web"
	}

	var createdPermissions []models.Permission
	var failed []string

	for _, name := range permissionNames {
		permission, err := c.rolePermissionService.CreatePermission(name, guardName, "")
		if err != nil {
			failed = append(failed, name+": "+err.Error())
		} else {
			createdPermissions = append(createdPermissions, *permission)
		}
	}

	response.Success(ctx, gin.H{
		"message":     "Permissions created successfully",
		"permissions": createdPermissions,
	})
}

// Search searches for permissions
// @Summary Search permissions
// @Description Search for permissions by name, description, or guard name
// @Tags permissions
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/permissions/search [get]
func (c *PermissionController) Search(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.search") {
		return
	}

	query := ctx.Query("q")
	if query == "" {
		response.Error(ctx, http.StatusBadRequest, "Search query is required")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// Get all permissions and filter by search query
	permissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Filter permissions by search query
	var filteredPermissions []models.Permission
	for _, permission := range permissions {
		if strings.Contains(strings.ToLower(permission.Name), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(permission.Description), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(permission.GuardName), strings.ToLower(query)) {
			filteredPermissions = append(filteredPermissions, permission)
		}
	}

	// Simple pagination
	start := (page - 1) * limit
	end := start + limit
	if start > len(filteredPermissions) {
		start = len(filteredPermissions)
	}
	if end > len(filteredPermissions) {
		end = len(filteredPermissions)
	}

	paginatedPermissions := filteredPermissions[start:end]

	response.Success(ctx, gin.H{
		"data": paginatedPermissions,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        len(filteredPermissions),
			"total_pages":  (len(filteredPermissions) + limit - 1) / limit,
		},
		"query": query,
	})
}

// GetGroups returns permissions grouped by category
// @Summary Get permission groups
// @Description Get permissions organized by groups/categories
// @Tags permissions
// @Accept json
// @Produce json
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/permissions/groups [get]
func (c *PermissionController) GetGroups(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.groups") {
		return
	}

	// Get all permissions
	permissions, err := c.rolePermissionService.GetAllPermissions("web")
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Group permissions by prefix (e.g., user.create -> user group)
	groups := make(map[string][]models.Permission)
	for _, permission := range permissions {
		parts := strings.Split(permission.Name, ".")
		if len(parts) > 1 {
			group := parts[0]
			groups[group] = append(groups[group], permission)
		} else {
			// Permissions without prefix go to "general" group
			groups["general"] = append(groups["general"], permission)
		}
	}

	// Convert to structured response
	var result []map[string]interface{}
	for groupName, groupPermissions := range groups {
		result = append(result, map[string]interface{}{
			"name":        groupName,
			"permissions": groupPermissions,
			"count":       len(groupPermissions),
		})
	}

	response.Success(ctx, gin.H{
		"groups": result,
		"total":  len(result),
	})
}

// SyncAll syncs all permissions with predefined list
// @Summary Sync all permissions
// @Description Sync all permissions with a predefined list (useful for seeding)
// @Tags permissions
// @Accept json
// @Produce json
// @Param permissions body object true "Permissions data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/permissions/sync [post]
func (c *PermissionController) SyncAll(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "permission.sync-all") {
		return
	}

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	permissionsData, ok := data["permissions"].([]interface{})
	if !ok {
		response.Error(ctx, http.StatusUnprocessableEntity, "Permissions array is required")
		return
	}

	var syncedCount int
	var errors []string

	for _, permData := range permissionsData {
		permMap, ok := permData.(map[string]interface{})
		if !ok {
			continue
		}

		name, ok := permMap["name"].(string)
		if !ok || name == "" {
			errors = append(errors, "Permission name is required")
			continue
		}

		guardName, ok := permMap["guard_name"].(string)
		if !ok || guardName == "" {
			guardName = "web"
		}

		description, _ := permMap["description"].(string)

		// Find or create permission
		_, err := c.rolePermissionService.FindOrCreatePermission(name, guardName)
		if err != nil {
			errors = append(errors, fmt.Sprintf("Failed to sync permission %s: %s", name, err.Error()))
			continue
		}

		// Update description if provided
		if description != "" {
			permission, err := c.rolePermissionService.GetPermissionByName(name, guardName)
			if err == nil {
				c.rolePermissionService.UpdatePermission(permission.ID, name, description)
			}
		}

		syncedCount++
	}

	result := gin.H{
		"message": fmt.Sprintf("Synced %d permissions", syncedCount),
		"synced":  syncedCount,
	}

	if len(errors) > 0 {
		result["errors"] = errors
	}

	response.Success(ctx, result)
}
