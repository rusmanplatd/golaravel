package api

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/facades"
	"github.com/rusman-plat-d/golaravel/app/mail"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// UserController handles API user management operations
// @Tags Users
// @Description User management endpoints for CRUD operations, roles, and permissions
// @BasePath /api/v1
// @Security BearerAuth
type UserController struct {
	*controllers.BaseController
	userService           services.UserServiceInterface
	rolePermissionService services.RolePermissionServiceInterface
	tenantService         services.TenantServiceInterface
}

// NewUserController creates a new API user controller instance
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

// Index returns a paginated list of users
// @Summary Get users list
// @Description Get paginated list of users with optional filters and search
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(15) minimum(1) maximum(100)
// @Param search query string false "Search term for name or email"
// @Param status query string false "User status filter" Enums(active,inactive,all)
// @Param role query string false "Role filter"
// @Param sort query string false "Sort field" Enums(name,email,created_at,updated_at)
// @Param order query string false "Sort order" Enums(asc,desc) default(asc)
// @Success 200 {object} response.PaginatedResponse "Users retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response {"data": [{"id": "01H8XYZ123456789ABCDEF0123", "name": "John Doe", "email": "john@example.com", "is_active": true}], "pagination": {"current_page": 1, "per_page": 15, "total": 50, "total_pages": 4}}
// @Router /api/v1/users [get]
func (c *UserController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "15"))
	search := ctx.Query("search")

	// Validate pagination
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 15
	}

	var result interface{}
	var err error

	// Search users if search query provided
	if search != "" {
		result, err = c.userService.SearchUsers(search, page, limit)
	} else {
		result, err = c.userService.GetUsersWithPagination(page, limit)
	}

	if err != nil {
		response.InternalServerError(ctx, "Failed to get users: "+err.Error())
		return
	}

	response.Success(ctx, result)
}

// Show returns a specific user by ID
// @Summary Get user by ID
// @Description Get detailed information about a specific user including roles, permissions, and tenants
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} map[string]interface{} "User details retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response {"user": {"id": "01H8XYZ123456789ABCDEF0123", "name": "John Doe", "email": "john@example.com"}, "roles": [{"id": "role1", "name": "admin"}], "permissions": [{"id": "perm1", "name": "user.view"}], "tenants": [{"id": "tenant1", "name": "Company A"}]}
// @Router /api/v1/users/{id} [get]
func (c *UserController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user by ID
	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		response.NotFound(ctx, "User not found")
		return
	}

	// Get user roles
	roles, err := c.userService.GetUserRoles(userID)
	if err != nil {
		roles = nil
	}

	// Get user permissions
	permissions, err := c.userService.GetUserPermissions(userID)
	if err != nil {
		permissions = nil
	}

	// Get user tenants
	tenants, err := c.userService.GetUserTenants(userID)
	if err != nil {
		tenants = nil
	}

	response.Success(ctx, gin.H{
		"user":        user,
		"roles":       roles,
		"permissions": permissions,
		"tenants":     tenants,
	})
}

// Store creates a new user
// @Summary Create a new user
// @Description Create a new user with provided information and optionally assign roles
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user body services.RegisterRequest true "User creation data"
// @Success 201 {object} response.CreatedResponse "User created successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "Jane Smith", "email": "jane@example.com", "password": "SecurePass123!"}
// @Router /api/v1/users [post]
func (c *UserController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.create") {
		return
	}

	var req services.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Create user
	user, err := c.userService.Register(&req)
	if err != nil {
		response.BadRequest(ctx, "Failed to create user: "+err.Error())
		return
	}

	response.Created(ctx, user)
}

// Update updates an existing user
// @Summary Update user
// @Description Update an existing user's information
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Param user body services.UpdateUserRequest true "User update data"
// @Success 200 {object} models.User "User updated successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "John Updated", "email": "john.updated@example.com"}
// @Router /api/v1/users/{id} [put]
func (c *UserController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	var req services.UpdateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Update user
	user, err := c.userService.UpdateUser(userID, &req)
	if err != nil {
		response.BadRequest(ctx, "Failed to update user: "+err.Error())
		return
	}

	response.Success(ctx, user)
}

// Destroy deletes a user
// @Summary Delete user
// @Description Delete a user account (soft delete)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "User deleted successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id} [delete]
func (c *UserController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.delete") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Delete user (soft delete)
	err := c.userService.DeactivateUser(userID)
	if err != nil {
		response.BadRequest(ctx, "Failed to delete user: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User deleted successfully"})
}

// GetRoles returns user roles
// @Summary Get user roles
// @Description Get all roles assigned to a specific user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {array} models.Role "User roles retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/roles [get]
func (c *UserController) GetRoles(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user roles
	roles, err := c.userService.GetUserRoles(userID)
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user roles: "+err.Error())
		return
	}

	response.Success(ctx, roles)
}

// AssignRole assigns a role to user
// @Summary Assign role to user
// @Description Assign a specific role to a user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Param role body map[string]string true "Role assignment data" example({"role_id": "01H8XYZ123456789ABCDEF0124"})
// @Success 200 {object} response.SuccessResponse "Role assigned successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User or role not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/roles [post]
func (c *UserController) AssignRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.assign_role") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	var req map[string]string
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	roleID, exists := req["role_id"]
	if !exists || roleID == "" {
		response.BadRequest(ctx, "Role ID is required")
		return
	}

	// Assign role to user
	err := c.userService.AssignRoleToUser(userID, roleID)
	if err != nil {
		response.BadRequest(ctx, "Failed to assign role: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Role assigned successfully"})
}

// RevokeRole removes a role from user
// @Summary Remove role from user
// @Description Remove a specific role from a user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Param role_id path string true "Role ID (ULID format)" example("01H8XYZ123456789ABCDEF0124")
// @Success 200 {object} response.SuccessResponse "Role removed successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User or role not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/roles/{role_id} [delete]
func (c *UserController) RevokeRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.revoke_role") {
		return
	}

	userID := ctx.Param("id")
	roleID := ctx.Param("role_id")

	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}
	if roleID == "" {
		response.BadRequest(ctx, "Role ID is required")
		return
	}

	// Revoke role from user
	err := c.userService.RevokeRoleFromUser(userID, roleID)
	if err != nil {
		response.BadRequest(ctx, "Failed to revoke role: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Role removed successfully"})
}

// GetPermissions returns user permissions
// @Summary Get user permissions
// @Description Get all permissions for a specific user (direct and via roles)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {array} models.Permission "User permissions retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/permissions [get]
func (c *UserController) GetPermissions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user permissions
	permissions, err := c.userService.GetUserPermissions(userID)
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user permissions: "+err.Error())
		return
	}

	response.Success(ctx, permissions)
}

// GetTenants returns user tenants
// @Summary Get user tenants
// @Description Get all tenants that a user belongs to
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {array} models.Tenant "User tenants retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/tenants [get]
func (c *UserController) GetTenants(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user tenants
	tenants, err := c.userService.GetUserTenants(userID)
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user tenants: "+err.Error())
		return
	}

	response.Success(ctx, tenants)
}

// BulkActions performs bulk operations on users
// @Summary Bulk user operations
// @Description Perform bulk operations on multiple users (activate, deactivate, assign role, etc.)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param bulk body map[string]interface{} true "Bulk operation data" example({"action": "activate", "user_ids": ["01H8XYZ123456789ABCDEF0123", "01H8XYZ123456789ABCDEF0124"]})
// @Success 200 {object} response.SuccessResponse "Bulk operation completed successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/bulk [post]
func (c *UserController) BulkActions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.bulk_operations") {
		return
	}

	var req map[string]interface{}
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	action, exists := req["action"].(string)
	if !exists {
		response.BadRequest(ctx, "Action is required")
		return
	}

	userIDsInterface, exists := req["user_ids"]
	if !exists {
		response.BadRequest(ctx, "User IDs are required")
		return
	}

	// Convert user IDs to string slice
	userIDsSlice, ok := userIDsInterface.([]interface{})
	if !ok {
		response.BadRequest(ctx, "Invalid user IDs format")
		return
	}

	userIDs := make([]string, len(userIDsSlice))
	for i, id := range userIDsSlice {
		if idStr, ok := id.(string); ok {
			userIDs[i] = idStr
		} else {
			response.BadRequest(ctx, "Invalid user ID format")
			return
		}
	}

	var err error
	switch action {
	case "activate":
		err = c.userService.BulkActivateUsers(userIDs)
	case "deactivate":
		err = c.userService.BulkDeactivateUsers(userIDs)
	case "delete":
		err = c.userService.BulkDeleteUsers(userIDs)
	case "assign_role":
		roleID, exists := req["role_id"].(string)
		if !exists {
			response.BadRequest(ctx, "Role ID is required for assign_role action")
			return
		}
		err = c.userService.BulkAssignRole(userIDs, roleID)
	case "remove_role":
		roleID, exists := req["role_id"].(string)
		if !exists {
			response.BadRequest(ctx, "Role ID is required for remove_role action")
			return
		}
		err = c.userService.BulkRemoveRole(userIDs, roleID)
	default:
		response.BadRequest(ctx, "Invalid action: "+action)
		return
	}

	if err != nil {
		response.InternalServerError(ctx, "Failed to perform bulk action: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Bulk operation completed successfully"})
}

// ChangePassword changes user password (admin action)
// @Summary Change user password (admin)
// @Description Change a user's password as an administrator
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Param password body map[string]string true "New password data" example({"password": "NewSecurePass123!"})
// @Success 200 {object} response.SuccessResponse "Password changed successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/password [put]
func (c *UserController) ChangePassword(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.reset_password") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	var req map[string]string
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	password, exists := req["password"]
	if !exists || password == "" {
		response.BadRequest(ctx, "Password is required")
		return
	}

	// Reset user password
	err := c.userService.AdminResetPassword(userID, password)
	if err != nil {
		response.BadRequest(ctx, "Failed to change password: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Password changed successfully"})
}

// GetStats returns user statistics
// @Summary Get user statistics
// @Description Get comprehensive user statistics and metrics
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "User statistics retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example response {"total_users": 150, "active_users": 140, "inactive_users": 10, "recent_users": 25, "growth_rate": 15.5}
// @Router /api/v1/users/stats [get]
func (c *UserController) GetStats(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view_stats") {
		return
	}

	// Get user statistics
	stats, err := c.userService.GetUserStats()
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user statistics: "+err.Error())
		return
	}

	response.Success(ctx, stats)
}

// Search searches for users
// @Summary Search users
// @Description Search for users by name, email, or other criteria
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param q query string true "Search query"
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(15) minimum(1) maximum(100)
// @Success 200 {object} response.PaginatedResponse "Search results retrieved successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - missing search query"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/search [get]
func (c *UserController) Search(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	query := ctx.Query("q")
	if query == "" {
		response.BadRequest(ctx, "Search query is required")
		return
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "15"))

	// Validate pagination
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 15
	}

	// Search users
	result, err := c.userService.SearchUsers(query, page, limit)
	if err != nil {
		response.InternalServerError(ctx, "Failed to search users: "+err.Error())
		return
	}

	response.Success(ctx, result)
}

// Export exports users data
// @Summary Export users
// @Description Export users data in specified format (CSV, Excel, JSON)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param format query string false "Export format" Enums(csv,excel,json) default(csv)
// @Success 200 {object} response.SuccessResponse "Export completed successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/export [get]
func (c *UserController) Export(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.export") {
		return
	}

	format := ctx.DefaultQuery("format", "csv")

	// Export users
	result, err := c.userService.ExportUsers(format)
	if err != nil {
		response.InternalServerError(ctx, "Failed to export users: "+err.Error())
		return
	}

	response.Success(ctx, result)
}

// Import imports users from file
// @Summary Import users
// @Description Import users from uploaded file (CSV, Excel)
// @Tags Users
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "Users data file (CSV or Excel)"
// @Success 200 {object} response.SuccessResponse "Import completed successfully"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid file"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/import [post]
func (c *UserController) Import(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.import") {
		return
	}

	// Get uploaded file
	file, err := ctx.FormFile("file")
	if err != nil {
		response.BadRequest(ctx, "File is required")
		return
	}

	// Import users
	result, err := c.userService.ImportUsersFromFile(file)
	if err != nil {
		response.BadRequest(ctx, "Failed to import users: "+err.Error())
		return
	}

	response.Success(ctx, result)
}

// Activate activates a user account
// @Summary Activate user
// @Description Activate a deactivated user account
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "User activated successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/activate [post]
func (c *UserController) Activate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.activate") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Activate user
	err := c.userService.ActivateUser(userID)
	if err != nil {
		response.BadRequest(ctx, "Failed to activate user: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User activated successfully"})
}

// Deactivate deactivates a user account
// @Summary Deactivate user
// @Description Deactivate an active user account
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "User deactivated successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/deactivate [post]
func (c *UserController) Deactivate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.deactivate") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Deactivate user
	err := c.userService.DeactivateUser(userID)
	if err != nil {
		response.BadRequest(ctx, "Failed to deactivate user: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User deactivated successfully"})
}

// Restore restores a deleted user
// @Summary Restore deleted user
// @Description Restore a soft-deleted user account
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "User restored successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/restore [post]
func (c *UserController) Restore(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.restore") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Restore user (reactivate)
	err := c.userService.ActivateUser(userID)
	if err != nil {
		response.BadRequest(ctx, "Failed to restore user: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User restored successfully"})
}

// ForceDelete permanently deletes a user
// @Summary Force delete user
// @Description Permanently delete a user account (hard delete)
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "User permanently deleted"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/force [delete]
func (c *UserController) ForceDelete(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.force_delete") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Force delete user
	err := c.userService.BulkDeleteUsers([]string{userID})
	if err != nil {
		response.BadRequest(ctx, "Failed to permanently delete user: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User permanently deleted"})
}

// GetActivity returns user activity logs
// @Summary Get user activity
// @Description Get activity logs for a specific user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Param page query int false "Page number" default(1) minimum(1)
// @Param limit query int false "Items per page" default(15) minimum(1) maximum(100)
// @Success 200 {object} response.PaginatedResponse "User activity retrieved successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/activity [get]
func (c *UserController) GetActivity(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view_activity") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Parse pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "15"))

	// Validate pagination
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 15
	}

	// Get user activity
	result, err := c.userService.GetUserActivity(userID, page, limit)
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user activity: "+err.Error())
		return
	}

	response.Success(ctx, result)
}

// SendVerificationEmail sends verification email to user
// @Summary Send verification email
// @Description Send email verification to a specific user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "Verification email sent successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/send-verification [post]
func (c *UserController) SendVerificationEmail(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.send_verification") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user from database
	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		response.NotFound(ctx, "User not found")
		return
	}

	// Create a new verification token
	token := &models.EmailVerificationToken{
		Email:  user.Email,
		UserID: user.ID,
	}

	// Save token to database
	if err := c.userService.GetDB().Default().Create(token).Error; err != nil {
		response.InternalServerError(ctx, "Failed to create verification token")
		return
	}

	// Generate verification URL
	baseURL := ctx.Request.Header.Get("Origin")
	if baseURL == "" {
		baseURL = "http://localhost:8080" // Fallback
	}
	verificationURL := fmt.Sprintf("%s/verify-email?token=%s", baseURL, token.Token)

	// Create verification email
	emailVerification := mail.NewEmailVerificationMail(user, token.Token, verificationURL)

	// Send the email using the mail facade
	if err := facades.SendMail(ctx, emailVerification); err != nil {
		response.InternalServerError(ctx, "Failed to send verification email")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Verification email sent successfully",
		"email":   user.Email,
	})
}

// SendPasswordReset sends password reset email to user
// @Summary Send password reset email
// @Description Send password reset email to a specific user
// @Tags Users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "User ID (ULID format)" example("01H8XYZ123456789ABCDEF0123")
// @Success 200 {object} response.SuccessResponse "Password reset email sent successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 403 {object} response.ErrorResponse "Forbidden - insufficient permissions"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/users/{id}/send-reset [post]
func (c *UserController) SendPasswordReset(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.send_password_reset") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Get user from database
	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		response.NotFound(ctx, "User not found")
		return
	}

	// Create a new password reset token
	token := &models.PasswordResetToken{
		Email:  user.Email,
		UserID: user.ID,
	}

	// Save token to database
	if err := c.userService.GetDB().Default().Create(token).Error; err != nil {
		response.InternalServerError(ctx, "Failed to create password reset token")
		return
	}

	// Generate reset URL
	baseURL := ctx.Request.Header.Get("Origin")
	if baseURL == "" {
		baseURL = "http://localhost:8080" // Fallback
	}
	resetURL := fmt.Sprintf("%s/reset-password?token=%s", baseURL, token.Token)

	// Create password reset email
	passwordResetMail := mail.NewPasswordResetMail(user, token.Token, resetURL)

	// Send the email using the mail facade
	if err := facades.SendMail(ctx, passwordResetMail); err != nil {
		response.InternalServerError(ctx, "Failed to send password reset email")
		return
	}

	response.Success(ctx, gin.H{
		"message": "Password reset email sent successfully",
		"email":   user.Email,
	})
}
