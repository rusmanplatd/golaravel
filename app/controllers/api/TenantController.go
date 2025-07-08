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

// TenantController handles API requests for tenant management
type TenantController struct {
	*controllers.BaseController
	tenantService services.TenantServiceInterface
	userService   services.UserServiceInterface
}

// NewTenantController creates a new tenant controller
func NewTenantController(
	tenantService services.TenantServiceInterface,
	userService services.UserServiceInterface,
) *TenantController {
	return &TenantController{
		BaseController: controllers.NewBaseController(),
		tenantService:  tenantService,
		userService:    userService,
	}
}

// Index returns a paginated list of tenants
// @Summary List tenants
// @Description Get a paginated list of tenants
// @Tags tenants
// @Accept json
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search term"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants [get]
func (c *TenantController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.index") {
		return
	}

	// Get pagination parameters
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))
	search := ctx.Query("search")

	// Get tenants
	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Filter tenants if search is provided
	if search != "" {
		var filteredTenants []models.Tenant
		for _, tenant := range tenants {
			if strings.Contains(strings.ToLower(tenant.Name), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(tenant.Description), strings.ToLower(search)) ||
				strings.Contains(strings.ToLower(tenant.Slug), strings.ToLower(search)) {
				filteredTenants = append(filteredTenants, tenant)
			}
		}
		tenants = filteredTenants
	}

	// Simple pagination
	start := (page - 1) * limit
	end := start + limit
	if start > len(tenants) {
		start = len(tenants)
	}
	if end > len(tenants) {
		end = len(tenants)
	}

	paginatedTenants := tenants[start:end]

	response.Success(ctx, gin.H{
		"data": paginatedTenants,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        len(tenants),
			"total_pages":  (len(tenants) + limit - 1) / limit,
		},
	})
}

// Show returns a specific tenant by ID
// @Summary Get tenant by ID
// @Description Get a specific tenant by ID
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id} [get]
func (c *TenantController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.show") {
		return
	}

	tenantID := ctx.Param("id")

	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Tenant not found")
		return
	}

	response.Success(ctx, tenant)
}

// Store creates a new tenant
// @Summary Create tenant
// @Description Create a new tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param tenant body services.CreateTenantRequest true "Tenant data"
// @Success 201 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants [post]
func (c *TenantController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.create") {
		return
	}

	var req services.CreateTenantRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Create tenant
	tenant, err := c.tenantService.CreateTenant(&req, currentUserID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Created(ctx, tenant)
}

// Update updates an existing tenant
// @Summary Update tenant
// @Description Update an existing tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param tenant body services.UpdateTenantRequest true "Tenant data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 422 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id} [put]
func (c *TenantController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")

	var req services.UpdateTenantRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Update tenant
	tenant, err := c.tenantService.UpdateTenant(tenantID, &req, currentUserID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, tenant)
}

// Destroy deletes a tenant
// @Summary Delete tenant
// @Description Delete a tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 204 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id} [delete]
func (c *TenantController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.delete") {
		return
	}

	tenantID := ctx.Param("id")

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	err := c.tenantService.DeleteTenant(tenantID, currentUserID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.NoContent(ctx)
}

// GetUsers returns users in a specific tenant
// @Summary Get tenant users
// @Description Get users that belong to a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id}/users [get]
func (c *TenantController) GetUsers(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.show") {
		return
	}

	tenantID := ctx.Param("id")
	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// Get tenant users
	users, err := c.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Simple pagination
	start := (page - 1) * limit
	end := start + limit
	if start > len(users) {
		start = len(users)
	}
	if end > len(users) {
		end = len(users)
	}

	paginatedUsers := users[start:end]

	response.Success(ctx, gin.H{
		"data": paginatedUsers,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        len(users),
			"total_pages":  (len(users) + limit - 1) / limit,
		},
	})
}

// AddUser adds a user to a tenant
// @Summary Add user to tenant
// @Description Add a user to a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param user body object true "User data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id}/users [post]
func (c *TenantController) AddUser(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	userID, ok := data["user_id"].(string)
	if !ok || userID == "" {
		response.Error(ctx, http.StatusUnprocessableEntity, "User ID is required")
		return
	}

	roleID, _ := data["role_id"].(string)

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	err := c.tenantService.AddUserToTenant(tenantID, userID, roleID, currentUserID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User added to tenant successfully"})
}

// RemoveUser removes a user from a tenant
// @Summary Remove user from tenant
// @Description Remove a user from a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param user_id path string true "User ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id}/users/{user_id} [delete]
func (c *TenantController) RemoveUser(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	userID := ctx.Param("user_id")

	err := c.tenantService.RemoveUserFromTenant(userID, tenantID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User removed from tenant successfully"})
}

// UpdateUserRole updates a user's role within a tenant
// @Summary Update user role in tenant
// @Description Update a user's role within a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param user_id path string true "User ID"
// @Param role body object true "Role data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id}/users/{user_id}/role [put]
func (c *TenantController) UpdateUserRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	userID := ctx.Param("user_id")

	var data map[string]interface{}
	if err := ctx.ShouldBindJSON(&data); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	roleID, ok := data["role_id"].(string)
	if !ok || roleID == "" {
		response.Error(ctx, http.StatusUnprocessableEntity, "Role ID is required")
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	err := c.tenantService.UpdateUserRole(userID, tenantID, roleID, currentUserID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "User role updated successfully"})
}

// GetSettings returns tenant settings
// @Summary Get tenant settings
// @Description Get settings for a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id}/settings [get]
func (c *TenantController) GetSettings(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.show") {
		return
	}

	tenantID := ctx.Param("id")

	// Get tenant first to ensure it exists
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Tenant not found")
		return
	}

	// Return tenant settings from the tenant model
	settings := map[string]interface{}{
		"tenant_id":   tenant.ID,
		"name":        tenant.Name,
		"description": tenant.Description,
		"settings":    tenant.Settings,
		"is_active":   tenant.IsActive,
	}

	response.Success(ctx, settings)
}

// UpdateSettings updates tenant settings
// @Summary Update tenant settings
// @Description Update settings for a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Param settings body object true "Settings data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id}/settings [put]
func (c *TenantController) UpdateSettings(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")

	var settings map[string]interface{}
	if err := ctx.ShouldBindJSON(&settings); err != nil {
		response.Error(ctx, http.StatusBadRequest, "Invalid JSON data")
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Update tenant with new settings
	updateReq := &services.UpdateTenantRequest{}
	if settingsStr, ok := settings["settings"].(string); ok {
		updateReq.Settings = &settingsStr
	}

	_, err := c.tenantService.UpdateTenant(tenantID, updateReq, currentUserID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Tenant settings updated successfully"})
}

// GetStats returns tenant statistics
// @Summary Get tenant statistics
// @Description Get statistics for a specific tenant
// @Tags tenants
// @Accept json
// @Produce json
// @Param id path string true "Tenant ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/{id}/stats [get]
func (c *TenantController) GetStats(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.show") {
		return
	}

	tenantID := ctx.Param("id")

	// Get tenant first to ensure it exists
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		response.Error(ctx, http.StatusNotFound, "Tenant not found")
		return
	}

	// Get tenant users count
	users, err := c.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Create basic stats
	stats := map[string]interface{}{
		"tenant_id":   tenant.ID,
		"tenant_name": tenant.Name,
		"users_count": len(users),
		"is_active":   tenant.IsActive,
		"created_at":  tenant.CreatedAt,
		"updated_at":  tenant.UpdatedAt,
	}

	response.Success(ctx, stats)
}

// BulkActions performs bulk operations on tenants
// @Summary Bulk tenant actions
// @Description Perform bulk operations on multiple tenants
// @Tags tenants
// @Accept json
// @Produce json
// @Param bulk body object true "Bulk action data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/bulk [post]
func (c *TenantController) BulkActions(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.bulk") {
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

	tenantIDs, ok := data["tenant_ids"].([]interface{})
	if !ok || len(tenantIDs) == 0 {
		response.Error(ctx, http.StatusUnprocessableEntity, "Tenant IDs are required")
		return
	}

	// Convert interface{} slice to string slice
	var tenantIDStrings []string
	for _, id := range tenantIDs {
		if idStr, ok := id.(string); ok {
			tenantIDStrings = append(tenantIDStrings, idStr)
		}
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	switch action {
	case "delete":
		err := c.bulkDeleteTenants(tenantIDStrings, currentUserID)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(ctx, gin.H{
			"message": fmt.Sprintf("Successfully deleted %d tenants", len(tenantIDStrings)),
		})

	case "activate":
		err := c.bulkActivateTenants(tenantIDStrings, currentUserID)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(ctx, gin.H{
			"message": fmt.Sprintf("Successfully activated %d tenants", len(tenantIDStrings)),
		})

	case "deactivate":
		err := c.bulkDeactivateTenants(tenantIDStrings, currentUserID)
		if err != nil {
			response.Error(ctx, http.StatusInternalServerError, err.Error())
			return
		}
		response.Success(ctx, gin.H{
			"message": fmt.Sprintf("Successfully deactivated %d tenants", len(tenantIDStrings)),
		})

	default:
		response.Error(ctx, http.StatusUnprocessableEntity, "Invalid action")
	}
}

// Search searches for tenants
// @Summary Search tenants
// @Description Search for tenants by name, description, or slug
// @Tags tenants
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.PaginatedResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/search [get]
func (c *TenantController) Search(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.search") {
		return
	}

	query := ctx.Query("q")
	if query == "" {
		response.Error(ctx, http.StatusBadRequest, "Search query is required")
		return
	}

	page, _ := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(ctx.DefaultQuery("limit", "10"))

	// Get all tenants and filter by search query
	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	// Filter tenants by search query
	var filteredTenants []models.Tenant
	for _, tenant := range tenants {
		if strings.Contains(strings.ToLower(tenant.Name), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(tenant.Description), strings.ToLower(query)) ||
			strings.Contains(strings.ToLower(tenant.Slug), strings.ToLower(query)) {
			filteredTenants = append(filteredTenants, tenant)
		}
	}

	// Simple pagination
	start := (page - 1) * limit
	end := start + limit
	if start > len(filteredTenants) {
		start = len(filteredTenants)
	}
	if end > len(filteredTenants) {
		end = len(filteredTenants)
	}

	paginatedTenants := filteredTenants[start:end]

	response.Success(ctx, gin.H{
		"data": paginatedTenants,
		"pagination": gin.H{
			"current_page": page,
			"per_page":     limit,
			"total":        len(filteredTenants),
			"total_pages":  (len(filteredTenants) + limit - 1) / limit,
		},
		"query": query,
	})
}

// Export exports tenants data
// @Summary Export tenants
// @Description Export tenants data in various formats
// @Tags tenants
// @Accept json
// @Produce json
// @Param format query string false "Export format (csv, json)" default(json)
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 403 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /api/v1/tenants/export [get]
func (c *TenantController) Export(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.export") {
		return
	}

	format := ctx.DefaultQuery("format", "json")

	// Get all tenants
	tenants, err := c.tenantService.GetActiveTenants()
	if err != nil {
		response.Error(ctx, http.StatusInternalServerError, err.Error())
		return
	}

	switch format {
	case "json":
		ctx.Header("Content-Disposition", "attachment; filename=tenants.json")
		ctx.Header("Content-Type", "application/json")
		response.Success(ctx, gin.H{
			"tenants": tenants,
			"count":   len(tenants),
		})

	case "csv":
		ctx.Header("Content-Disposition", "attachment; filename=tenants.csv")
		ctx.Header("Content-Type", "text/csv")

		// Simple CSV format
		csvData := "ID,Name,Slug,Description,IsActive,CreatedAt\n"
		for _, tenant := range tenants {
			csvData += fmt.Sprintf("%s,%s,%s,%s,%t,%s\n",
				tenant.ID, tenant.Name, tenant.Slug, tenant.Description,
				tenant.IsActive, tenant.CreatedAt.Format("2006-01-02 15:04:05"))
		}

		ctx.String(http.StatusOK, csvData)

	default:
		response.Error(ctx, http.StatusBadRequest, "Invalid export format. Supported: json, csv")
	}
}

// Helper methods for bulk operations

func (c *TenantController) bulkDeleteTenants(tenantIDs []string, currentUserID string) error {
	for _, tenantID := range tenantIDs {
		if err := c.tenantService.DeleteTenant(tenantID, currentUserID); err != nil {
			return err
		}
	}
	return nil
}

func (c *TenantController) bulkActivateTenants(tenantIDs []string, currentUserID string) error {
	for _, tenantID := range tenantIDs {
		// Get tenant
		tenant, err := c.tenantService.GetTenantByID(tenantID)
		if err != nil {
			return err
		}

		// Activate tenant
		if !tenant.IsActive {
			updateReq := &services.UpdateTenantRequest{
				IsActive: &[]bool{true}[0], // Convert to pointer
			}
			_, err = c.tenantService.UpdateTenant(tenantID, updateReq, currentUserID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (c *TenantController) bulkDeactivateTenants(tenantIDs []string, currentUserID string) error {
	for _, tenantID := range tenantIDs {
		// Get tenant
		tenant, err := c.tenantService.GetTenantByID(tenantID)
		if err != nil {
			return err
		}

		// Deactivate tenant
		if tenant.IsActive {
			updateReq := &services.UpdateTenantRequest{
				IsActive: &[]bool{false}[0], // Convert to pointer
			}
			_, err = c.tenantService.UpdateTenant(tenantID, updateReq, currentUserID)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
