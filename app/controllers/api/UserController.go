package api

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// UserController handles API user management operations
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
// @Description Get paginated list of users with optional filters
// @Tags users
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(15)
// @Param search query string false "Search term"
// @Param status query string false "User status filter"
// @Param role query string false "Role filter"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/users [get]
func (c *UserController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	// Get query parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "15"))
	search := ctx.Query("search")
	status := ctx.Query("status")
	role := ctx.Query("role")

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 15
	}

	// Get users with pagination
	result, err := c.userService.GetUsersWithPagination(page, limit)
	if err != nil {
		response.JSONInternalServerError(ctx, "Failed to retrieve users")
		return
	}

	// Apply filters if provided (this would be better done in the service layer)
	// TODO: Implement filtering by search, status, and role
	_ = search
	_ = status
	_ = role

	// For now, just return the paginated result
	response.JSONPaginated(ctx, result.Data, &response.Pagination{
		CurrentPage: result.CurrentPage,
		LastPage:    result.LastPage,
		PerPage:     result.PerPage,
		Total:       result.Total,
		From:        result.From,
		To:          result.To,
	})
}

// Show returns a specific user
// @Summary Get user by ID
// @Description Get detailed information about a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id} [get]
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
// @Description Create a new user with provided information
// @Tags users
// @Accept json
// @Produce json
// @Param user body services.RegisterRequest true "User data"
// @Success 201 {object} response.CreatedResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/users [post]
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
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param user body services.UpdateUserRequest true "Updated user data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/users/{id} [put]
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
// @Description Delete a user (soft delete)
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id} [delete]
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

	// Check if user exists
	_, err := c.userService.GetUserByID(userID)
	if err != nil {
		response.NotFound(ctx, "User not found")
		return
	}

	// Prevent deleting current user
	currentUserID, _ := c.UserID(ctx)
	if userID == currentUserID {
		response.BadRequest(ctx, "You cannot delete your own account")
		return
	}

	// Delete user
	if err := c.userService.BulkDeleteUsers([]string{userID}); err != nil {
		response.InternalServerError(ctx, "Failed to delete user")
		return
	}

	response.Success(ctx, gin.H{"message": "User deleted successfully"})
}

// GetRoles returns user's roles
// @Summary Get user roles
// @Description Get all roles assigned to a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/roles [get]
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
		response.InternalServerError(ctx, "Failed to get user roles")
		return
	}

	response.Success(ctx, roles)
}

// AssignRole assigns a role to a user
// @Summary Assign role to user
// @Description Assign a role to a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param role body object{role_id=string} true "Role assignment data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/roles [post]
func (c *UserController) AssignRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	var req struct {
		RoleID string `json:"role_id" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Assign role
	if err := c.userService.AssignRoleToUser(userID, req.RoleID); err != nil {
		response.BadRequest(ctx, "Failed to assign role: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Role assigned successfully"})
}

// RevokeRole revokes a role from a user
// @Summary Revoke role from user
// @Description Remove a role from a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param role_id path string true "Role ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/roles/{role_id} [delete]
func (c *UserController) RevokeRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	roleID := ctx.Param("role_id")

	if userID == "" || roleID == "" {
		response.BadRequest(ctx, "User ID and Role ID are required")
		return
	}

	// Revoke role
	if err := c.userService.RevokeRoleFromUser(userID, roleID); err != nil {
		response.BadRequest(ctx, "Failed to revoke role: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Role revoked successfully"})
}

// GetPermissions returns user's permissions
// @Summary Get user permissions
// @Description Get all permissions for a specific user (direct + via roles)
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/permissions [get]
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
		response.InternalServerError(ctx, "Failed to get user permissions")
		return
	}

	response.Success(ctx, permissions)
}

// GetTenants returns user's tenants
// @Summary Get user tenants
// @Description Get all tenants a user belongs to
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/tenants [get]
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
		response.InternalServerError(ctx, "Failed to get user tenants")
		return
	}

	response.Success(ctx, tenants)
}

// BulkActions handles bulk operations on users
// @Summary Bulk user operations
// @Description Perform bulk operations on multiple users
// @Tags users
// @Accept json
// @Produce json
// @Param bulk body object{action=string,user_ids=[]string} true "Bulk operation data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Router /api/users/bulk [post]
func (c *UserController) BulkActions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	var req struct {
		Action  string   `json:"action" binding:"required"`
		UserIDs []string `json:"user_ids" binding:"required"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	if len(req.UserIDs) == 0 {
		response.BadRequest(ctx, "No users specified")
		return
	}

	var err error
	switch req.Action {
	case "activate":
		err = c.userService.BulkActivateUsers(req.UserIDs)
	case "deactivate":
		err = c.userService.BulkDeactivateUsers(req.UserIDs)
	case "delete":
		if !c.AuthorizeOrFail(ctx, "user.delete") {
			return
		}
		err = c.userService.BulkDeleteUsers(req.UserIDs)
	default:
		response.BadRequest(ctx, "Invalid action")
		return
	}

	if err != nil {
		response.InternalServerError(ctx, "Bulk operation failed: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{
		"message": "Bulk operation completed successfully",
		"action":  req.Action,
		"count":   len(req.UserIDs),
	})
}

// ChangePassword changes a user's password
// @Summary Change user password
// @Description Change password for a specific user (admin action)
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param password body object{new_password=string} true "New password data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/password [put]
func (c *UserController) ChangePassword(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	var req struct {
		NewPassword string `json:"new_password" binding:"required,min=8"`
	}

	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Change password
	if err := c.userService.AdminResetPassword(userID, req.NewPassword); err != nil {
		response.BadRequest(ctx, "Failed to change password: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Password changed successfully"})
}

// GetStats returns user statistics
// @Summary Get user statistics
// @Description Get overall user statistics and metrics
// @Tags users
// @Accept json
// @Produce json
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Router /api/users/stats [get]
func (c *UserController) GetStats(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	// Get user statistics
	stats, err := c.userService.GetUserStats()
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user statistics")
		return
	}

	response.Success(ctx, stats)
}

// Search searches users with advanced filtering
// @Summary Search users
// @Description Search users with advanced filtering options
// @Tags users
// @Accept json
// @Produce json
// @Param q query string false "Search query"
// @Param status query string false "User status filter"
// @Param role query string false "Role filter"
// @Param tenant query string false "Tenant filter"
// @Param verified query bool false "Email verified filter"
// @Param created_from query string false "Created from date (YYYY-MM-DD)"
// @Param created_to query string false "Created to date (YYYY-MM-DD)"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(15)
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Router /api/users/search [get]
func (c *UserController) Search(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	// Get search parameters
	query := ctx.Query("q")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "15"))

	// Search users (simplified to match interface)
	result, err := c.userService.SearchUsers(query, page, limit)
	if err != nil {
		response.InternalServerError(ctx, "Failed to search users")
		return
	}

	response.JSONPaginated(ctx, result.Data, &response.Pagination{
		CurrentPage: result.CurrentPage,
		LastPage:    result.LastPage,
		PerPage:     result.PerPage,
		Total:       result.Total,
		From:        result.From,
		To:          result.To,
	})
}

// Export exports users to various formats
// @Summary Export users
// @Description Export users to CSV, Excel, or PDF format
// @Tags users
// @Accept json
// @Produce json
// @Param format query string false "Export format (csv, excel, pdf)" default(csv)
// @Success 200 {file} file
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Router /api/users/export [get]
func (c *UserController) Export(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.export") {
		return
	}

	format := ctx.DefaultQuery("format", "csv")

	// Export users
	result, err := c.userService.ExportUsers(format)
	if err != nil {
		response.InternalServerError(ctx, "Failed to export users")
		return
	}

	// For now, return the result as JSON
	// In a real implementation, this would generate and serve the actual file
	response.Success(ctx, gin.H{
		"message": "Export completed",
		"format":  format,
		"result":  result,
	})
}

// Import imports users from uploaded file
// @Summary Import users
// @Description Import users from CSV or Excel file
// @Tags users
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Import file"
// @Param update_existing formData bool false "Update existing users"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Router /api/users/import [post]
func (c *UserController) Import(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.import") {
		return
	}

	// Get uploaded file
	file, err := ctx.FormFile("file")
	if err != nil {
		response.BadRequest(ctx, "No file uploaded")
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
// @Description Activate a user account
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/activate [post]
func (c *UserController) Activate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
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
// @Description Deactivate a user account
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/deactivate [post]
func (c *UserController) Deactivate(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Prevent deactivating current user
	currentUserID, _ := c.UserID(ctx)
	if userID == currentUserID {
		response.BadRequest(ctx, "You cannot deactivate your own account")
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

// Restore restores a soft-deleted user
// @Summary Restore user
// @Description Restore a soft-deleted user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/restore [post]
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

	// For now, return not implemented since this method is not in the interface
	response.Success(ctx, gin.H{"message": "Restore functionality not yet implemented"})
}

// ForceDelete permanently deletes a user
// @Summary Force delete user
// @Description Permanently delete a user (cannot be undone)
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/force [delete]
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

	// Prevent deleting current user
	currentUserID, _ := c.UserID(ctx)
	if userID == currentUserID {
		response.BadRequest(ctx, "You cannot permanently delete your own account")
		return
	}

	// For now, return not implemented since this method is not in the interface
	response.Success(ctx, gin.H{"message": "Force delete functionality not yet implemented"})
}

// GetActivity returns user activity logs
// @Summary Get user activity
// @Description Get activity logs for a specific user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(15)
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/activity [get]
func (c *UserController) GetActivity(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.view") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "15"))

	// Get user activity
	result, err := c.userService.GetUserActivity(userID, page, limit)
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user activity")
		return
	}

	response.JSONPaginated(ctx, result.Data, &response.Pagination{
		CurrentPage: result.CurrentPage,
		LastPage:    result.LastPage,
		PerPage:     result.PerPage,
		Total:       result.Total,
		From:        result.From,
		To:          result.To,
	})
}

// SendVerificationEmail sends email verification to user
// @Summary Send verification email
// @Description Send email verification link to user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/send-verification [post]
func (c *UserController) SendVerificationEmail(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// For now, return not implemented since this method is not in the interface
	response.Success(ctx, gin.H{"message": "Verification email functionality not yet implemented"})
}

// SendPasswordReset sends password reset email to user
// @Summary Send password reset email
// @Description Send password reset link to user
// @Tags users
// @Accept json
// @Produce json
// @Param id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/users/{id}/send-reset [post]
func (c *UserController) SendPasswordReset(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "user.update") {
		return
	}

	userID := ctx.Param("id")
	if userID == "" {
		response.BadRequest(ctx, "User ID is required")
		return
	}

	// For now, return not implemented since this method is not in the interface
	response.Success(ctx, gin.H{"message": "Password reset email functionality not yet implemented"})
}
