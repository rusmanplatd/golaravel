package api

import (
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
// @Summary List permissions
// @Description Get a paginated list of permissions
// @Tags permissions
// @Accept json
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search term"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Summary Get permission by ID
// @Description Get a specific permission by ID
// @Tags permissions
// @Accept json
// @Produce json
// @Param id path string true "Permission ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Summary Create permission
// @Description Create a new permission
// @Tags permissions
// @Accept json
// @Produce json
// @Param permission body object true "Permission data"
// @Success 201 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Update an existing permission
// @Tags permissions
// @Accept json
// @Produce json
// @Param id path string true "Permission ID"
// @Param permission body object true "Permission data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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

	var created []models.Permission
	var failed []string

	for _, name := range permissionNames {
		permission, err := c.rolePermissionService.CreatePermission(name, guardName, "")
		if err != nil {
			failed = append(failed, name+": "+err.Error())
		} else {
			created = append(created, *permission)
		}
	}

	result := gin.H{
		"created": created,
		"message": "Bulk creation completed",
	}

	if len(failed) > 0 {
		result["failed"] = failed
	}

	response.Created(ctx, result)
}
