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

// RoleController handles API requests for role management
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
// @Summary List roles
// @Description Get a paginated list of roles
// @Tags roles
// @Accept json
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search term"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Summary Get role by ID
// @Description Get a specific role by ID
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Summary Create role
// @Description Create a new role
// @Tags roles
// @Accept json
// @Produce json
// @Param role body object true "Role data"
// @Success 201 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Update an existing role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param role body object true "Role data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Delete a role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Success 204 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Get permissions assigned to a role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Assign a permission to a role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param permission body object true "Permission data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Revoke a permission from a role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param permission_id path string true "Permission ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Get users assigned to a specific role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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
// @Description Create a copy of an existing role
// @Tags roles
// @Accept json
// @Produce json
// @Param id path string true "Role ID"
// @Param role body object true "New role data"
// @Success 201 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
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

	response.Created(ctx, newRole)
}
