package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// TenantController handles tenant-related HTTP requests
type TenantController struct {
	tenantService services.TenantServiceInterface
}

// NewTenantController creates a new tenant controller instance
func NewTenantController(tenantService services.TenantServiceInterface) *TenantController {
	return &TenantController{
		tenantService: tenantService,
	}
}

// CreateTenant creates a new tenant
// @Summary Create a new tenant
// @Description Create a new tenant with the provided details
// @Tags tenants
// @Accept json
// @Produce json
// @Param request body services.CreateTenantRequest true "Tenant creation request"
// @Success 201 {object} helpers.APIResponse{data=models.Tenant}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 422 {object} helpers.APIResponse
// @Failure 500 {object} helpers.APIResponse
// @Router /api/tenants [post]
// @Security BearerAuth
func (ctrl *TenantController) CreateTenant(c *gin.Context) {
	var req services.CreateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, "Invalid request format")
		return
	}

	// Get authenticated user ID
	userID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "User not authenticated")
		return
	}

	tenant, err := ctrl.tenantService.CreateTenant(&req, userID.(string))
	if err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.CreatedWithMessage(c, "Tenant created successfully", tenant)
}

// GetTenant retrieves a tenant by ID
// @Summary Get tenant by ID
// @Description Retrieve a tenant by its ID
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} helpers.APIResponse{data=models.Tenant}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Router /api/tenants/{id} [get]
// @Security BearerAuth
func (ctrl *TenantController) GetTenant(c *gin.Context) {
	tenantID := c.Param("id")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	tenant, err := ctrl.tenantService.GetTenantByID(tenantID)
	if err != nil {
		helpers.NotFound(c, err.Error())
		return
	}

	helpers.Success(c, tenant)
}

// UpdateTenant updates an existing tenant
// @Summary Update tenant
// @Description Update tenant details
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param request body services.UpdateTenantRequest true "Tenant update request"
// @Success 200 {object} helpers.APIResponse{data=models.Tenant}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Failure 422 {object} helpers.APIResponse
// @Router /api/tenants/{id} [put]
// @Security BearerAuth
func (ctrl *TenantController) UpdateTenant(c *gin.Context) {
	tenantID := c.Param("id")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	var req services.UpdateTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, "Invalid request format")
		return
	}

	// Get authenticated user ID
	userID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "User not authenticated")
		return
	}

	tenant, err := ctrl.tenantService.UpdateTenant(tenantID, &req, userID.(string))
	if err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.Updated(c, tenant)
}

// DeleteTenant deletes a tenant
// @Summary Delete tenant
// @Description Delete a tenant (hard delete)
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} helpers.APIResponse
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Router /api/tenants/{id} [delete]
// @Security BearerAuth
func (ctrl *TenantController) DeleteTenant(c *gin.Context) {
	tenantID := c.Param("id")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	// Get authenticated user ID
	userID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "User not authenticated")
		return
	}

	if err := ctrl.tenantService.DeleteTenant(tenantID, userID.(string)); err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.Deleted(c)
}

// GetTenants retrieves all active tenants
// @Summary Get all active tenants
// @Description Retrieve all active tenants
// @Tags tenants
// @Accept json
// @Produce json
// @Success 200 {object} helpers.APIResponse{data=[]models.Tenant}
// @Failure 401 {object} helpers.APIResponse
// @Failure 500 {object} helpers.APIResponse
// @Router /api/tenants [get]
// @Security BearerAuth
func (ctrl *TenantController) GetTenants(c *gin.Context) {
	tenants, err := ctrl.tenantService.GetActiveTenants()
	if err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.Success(c, tenants)
}

// GetUserTenants retrieves all tenants for the authenticated user
// @Summary Get user tenants
// @Description Retrieve all tenants for the authenticated user
// @Tags tenants
// @Accept json
// @Produce json
// @Success 200 {object} helpers.APIResponse{data=[]models.Tenant}
// @Failure 401 {object} helpers.APIResponse
// @Failure 500 {object} helpers.APIResponse
// @Router /api/user/tenants [get]
// @Security BearerAuth
func (ctrl *TenantController) GetUserTenants(c *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "User not authenticated")
		return
	}

	tenants, err := ctrl.tenantService.GetUserTenants(userID.(string))
	if err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.Success(c, tenants)
}

// GetTenantUsers retrieves all users for a tenant
// @Summary Get tenant users
// @Description Retrieve all users for a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} helpers.APIResponse{data=[]models.User}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Router /api/tenants/{id}/users [get]
// @Security BearerAuth
func (ctrl *TenantController) GetTenantUsers(c *gin.Context) {
	tenantID := c.Param("id")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	users, err := ctrl.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.Success(c, users)
}

// AddUserToTenant adds a user to a tenant
// @Summary Add user to tenant
// @Description Add a user to a tenant with a specific role
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param request body services.AddUserToTenantRequest true "Add user request"
// @Success 200 {object} helpers.APIResponse
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Failure 422 {object} helpers.APIResponse
// @Router /api/tenants/{id}/users [post]
// @Security BearerAuth
func (ctrl *TenantController) AddUserToTenant(c *gin.Context) {
	tenantID := c.Param("id")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	var req services.AddUserToTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, "Invalid request format")
		return
	}

	// Get authenticated user ID
	userID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "User not authenticated")
		return
	}

	if err := ctrl.tenantService.AddUserToTenant(req.UserID, tenantID, req.Role, userID.(string)); err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.SuccessWithMessage(c, "User added to tenant successfully", nil)
}

// RemoveUserFromTenant removes a user from a tenant
// @Summary Remove user from tenant
// @Description Remove a user from a tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param userId path string true "User ID"
// @Success 200 {object} helpers.APIResponse
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Router /api/tenants/{id}/users/{userId} [delete]
// @Security BearerAuth
func (ctrl *TenantController) RemoveUserFromTenant(c *gin.Context) {
	tenantID := c.Param("id")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	userID := c.Param("userId")
	if userID == "" {
		helpers.BadRequest(c, "User ID is required")
		return
	}

	if err := ctrl.tenantService.RemoveUserFromTenant(userID, tenantID); err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.SuccessWithMessage(c, "User removed from tenant successfully", nil)
}

// UpdateUserRole updates a user's role in a tenant
// @Summary Update user role in tenant
// @Description Update a user's role in a tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param userId path string true "User ID"
// @Param request body services.UpdateUserRoleRequest true "Update role request"
// @Success 200 {object} helpers.APIResponse
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Failure 422 {object} helpers.APIResponse
// @Router /api/tenants/{id}/users/{userId}/role [put]
// @Security BearerAuth
func (ctrl *TenantController) UpdateUserRole(c *gin.Context) {
	tenantID := c.Param("id")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	userID := c.Param("userId")
	if userID == "" {
		helpers.BadRequest(c, "User ID is required")
		return
	}

	var req services.UpdateUserRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		helpers.BadRequest(c, "Invalid request format")
		return
	}

	// Get authenticated user ID
	authenticatedUserID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "User not authenticated")
		return
	}

	if err := ctrl.tenantService.UpdateUserRole(userID, tenantID, req.Role, authenticatedUserID.(string)); err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.SuccessWithMessage(c, "User role updated successfully", nil)
}

// GetCurrentTenant retrieves the current tenant from context
// @Summary Get current tenant
// @Description Retrieve the current tenant from the request context
// @Tags tenants
// @Accept json
// @Produce json
// @Success 200 {object} helpers.APIResponse{data=models.Tenant}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Router /api/tenant/current [get]
// @Security BearerAuth
func (ctrl *TenantController) GetCurrentTenant(c *gin.Context) {
	// Get tenant from context (should be set by tenant middleware)
	tenant, exists := middleware.GetTenantFromContext(c)
	if !exists {
		helpers.BadRequest(c, "Tenant context not found")
		return
	}

	helpers.Success(c, tenant)
}

// GetCurrentTenantUsers retrieves users for the current tenant
// @Summary Get current tenant users
// @Description Retrieve all users for the current tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param role query string false "Filter by role (owner, admin, member, viewer)"
// @Success 200 {object} helpers.APIResponse{data=[]models.User}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Router /api/tenant/users [get]
// @Security BearerAuth
func (ctrl *TenantController) GetCurrentTenantUsers(c *gin.Context) {
	// Get tenant ID from context
	tenantID, exists := middleware.GetTenantIDFromContext(c)
	if !exists {
		helpers.BadRequest(c, "Tenant context not found")
		return
	}

	// Check if role filter is provided
	role := c.Query("role")
	if role != "" {
		users, err := ctrl.tenantService.GetTenantUsersByRole(tenantID, role)
		if err != nil {
			helpers.InternalServerError(c, err.Error())
			return
		}
		helpers.Success(c, users)
		return
	}

	users, err := ctrl.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		helpers.InternalServerError(c, err.Error())
		return
	}

	helpers.Success(c, users)
}

// GetUserRole retrieves the current user's role in the current tenant
// @Summary Get user role in current tenant
// @Description Retrieve the authenticated user's role in the current tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Success 200 {object} helpers.APIResponse{data=string}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Router /api/tenant/user/role [get]
// @Security BearerAuth
func (ctrl *TenantController) GetUserRole(c *gin.Context) {
	// Get role from context (should be set by tenant middleware)
	role, exists := middleware.GetTenantRoleFromContext(c)
	if !exists {
		helpers.BadRequest(c, "Tenant role context not found")
		return
	}

	helpers.Success(c, gin.H{"role": role})
}

// SwitchTenant switches the user's active tenant
// @Summary Switch tenant
// @Description Switch the user's active tenant by tenant ID
// @Tags tenants
// @Accept json
// @Produce json
// @Param tenantId path string true "Tenant ID"
// @Success 200 {object} helpers.APIResponse{data=models.Tenant}
// @Failure 400 {object} helpers.APIResponse
// @Failure 401 {object} helpers.APIResponse
// @Failure 403 {object} helpers.APIResponse
// @Failure 404 {object} helpers.APIResponse
// @Router /api/user/tenants/{tenantId}/switch [post]
// @Security BearerAuth
func (ctrl *TenantController) SwitchTenant(c *gin.Context) {
	tenantID := c.Param("tenantId")
	if tenantID == "" {
		helpers.BadRequest(c, "Tenant ID is required")
		return
	}

	// Get authenticated user ID
	userID, exists := c.Get("user_id")
	if !exists {
		helpers.Unauthorized(c, "User not authenticated")
		return
	}

	// Validate user has access to this tenant
	if err := ctrl.tenantService.ValidateTenantAccess(userID.(string), tenantID); err != nil {
		helpers.Forbidden(c, "Access denied to this tenant")
		return
	}

	// Get the tenant details
	tenant, err := ctrl.tenantService.GetTenantByID(tenantID)
	if err != nil {
		helpers.NotFound(c, "Tenant not found")
		return
	}

	// Get user's role in this tenant
	role, err := ctrl.tenantService.GetUserTenantRole(userID.(string), tenantID)
	if err != nil {
		helpers.InternalServerError(c, "Failed to get user role")
		return
	}

	helpers.Success(c, gin.H{
		"tenant": tenant,
		"role":   role,
	})
}
