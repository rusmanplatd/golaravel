package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
)

// TenantController handles web tenant management operations
type TenantController struct {
	*controllers.BaseController
	tenantService services.TenantServiceInterface
	userService   services.UserServiceInterface
}

// NewTenantController creates a new tenant controller instance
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

// Index displays a listing of tenants
func (c *TenantController) Index(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.view") {
		return
	}

	// Get query parameters
	search := c.InputString(ctx, "search")
	status := c.InputString(ctx, "status")

	// Get tenants
	var tenants []models.Tenant
	var err error

	if status == "active" {
		tenants, err = c.tenantService.GetActiveTenants()
	} else {
		// For now, get all active tenants (would need to implement GetAllTenants)
		tenants, err = c.tenantService.GetActiveTenants()
	}

	if err != nil {
		c.FlashError(ctx, "Failed to load tenants: "+err.Error())
		c.InternalServerError(ctx, "Failed to load tenants")
		return
	}

	// Filter tenants if search is provided
	if search != "" {
		var filteredTenants []models.Tenant
		for _, tenant := range tenants {
			if tenantContains(tenant.Name, search) ||
				tenantContains(tenant.Description, search) ||
				tenantContains(tenant.Domain, search) {
				filteredTenants = append(filteredTenants, tenant)
			}
		}
		tenants = filteredTenants
	}

	// Get tenant statistics
	stats := map[string]interface{}{
		"total_tenants":        len(tenants),
		"active_tenants":       0,
		"total_users":          0,
		"tenants_with_domains": 0,
	}

	// Calculate statistics
	for _, tenant := range tenants {
		if tenant.IsActive {
			stats["active_tenants"] = stats["active_tenants"].(int) + 1
		}
		if tenant.Domain != "" {
			stats["tenants_with_domains"] = stats["tenants_with_domains"].(int) + 1
		}

		// Count users in tenant
		userCount, err := c.tenantService.CountTenantUsers(tenant.ID)
		if err == nil {
			stats["total_users"] = stats["total_users"].(int) + int(userCount)
		}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/tenants/index.blade.php", gin.H{
		"tenants": tenants,
		"stats":   stats,
		"search":  search,
		"status":  status,
	})
}

// Show displays a specific tenant
func (c *TenantController) Show(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.view") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Get tenant by ID
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		c.NotFound(ctx, "Tenant not found")
		return
	}

	// Get tenant users
	users, err := c.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		c.FlashWarning(ctx, "Failed to load tenant users")
		users = []models.User{}
	}

	// Get user count by role
	roleStats := map[string]int{
		"owner":  0,
		"admin":  0,
		"member": 0,
		"viewer": 0,
	}

	for _, user := range users {
		role, err := c.tenantService.GetUserTenantRole(user.ID, tenantID)
		if err == nil && role != "" {
			if count, exists := roleStats[role]; exists {
				roleStats[role] = count + 1
			}
		}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/tenants/show.blade.php", gin.H{
		"tenant":    tenant,
		"users":     users,
		"roleStats": roleStats,
	})
}

// Create shows the form for creating a new tenant
func (c *TenantController) Create(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.create") {
		return
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/tenants/create.blade.php", gin.H{})
}

// Store handles the creation of a new tenant
func (c *TenantController) Store(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.create") {
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	slug := c.InputString(ctx, "slug")
	domain := c.InputString(ctx, "domain")
	description := c.InputString(ctx, "description")
	logo := c.InputString(ctx, "logo")

	// Validate required fields
	if name == "" {
		c.FlashError(ctx, "Tenant name is required")
		c.RedirectBack(ctx, "/admin/tenants/create")
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Create tenant request
	req := &services.CreateTenantRequest{
		Name:        name,
		Slug:        slug,
		Domain:      domain,
		Description: description,
		Logo:        logo,
	}

	// Create tenant
	tenant, err := c.tenantService.CreateTenant(req, currentUserID)
	if err != nil {
		c.FlashError(ctx, "Failed to create tenant: "+err.Error())
		c.RedirectBack(ctx, "/admin/tenants/create")
		return
	}

	c.FlashSuccess(ctx, "Tenant created successfully")
	c.Redirect(ctx, "/admin/tenants/"+tenant.ID)
}

// Edit shows the form for editing a tenant
func (c *TenantController) Edit(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Get tenant by ID
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		c.NotFound(ctx, "Tenant not found")
		return
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/tenants/edit.blade.php", gin.H{
		"tenant": tenant,
	})
}

// Update handles the update of a tenant
func (c *TenantController) Update(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	slug := c.InputString(ctx, "slug")
	domain := c.InputString(ctx, "domain")
	description := c.InputString(ctx, "description")
	logo := c.InputString(ctx, "logo")
	isActive := c.InputBool(ctx, "is_active")

	// Validate required fields
	if name == "" {
		c.FlashError(ctx, "Tenant name is required")
		c.RedirectBack(ctx, "/admin/tenants/"+tenantID+"/edit")
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Create update request
	req := &services.UpdateTenantRequest{
		Name:        &name,
		Slug:        &slug,
		Domain:      &domain,
		Description: &description,
		Logo:        &logo,
		IsActive:    &isActive,
	}

	// Update tenant
	_, err := c.tenantService.UpdateTenant(tenantID, req, currentUserID)
	if err != nil {
		c.FlashError(ctx, "Failed to update tenant: "+err.Error())
		c.RedirectBack(ctx, "/admin/tenants/"+tenantID+"/edit")
		return
	}

	c.FlashSuccess(ctx, "Tenant updated successfully")
	c.Redirect(ctx, "/admin/tenants/"+tenantID)
}

// Destroy handles the deletion of a tenant
func (c *TenantController) Destroy(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.delete") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Check if tenant exists
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		c.NotFound(ctx, "Tenant not found")
		return
	}

	// Check if tenant has users
	userCount, err := c.tenantService.CountTenantUsers(tenantID)
	if err == nil && userCount > 0 {
		c.FlashError(ctx, "Cannot delete tenant that has users. Please remove users first.")
		c.RedirectBack(ctx, "/admin/tenants")
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Delete tenant (soft delete)
	if err := c.tenantService.SoftDeleteTenant(tenantID, currentUserID); err != nil {
		c.FlashError(ctx, "Failed to delete tenant: "+err.Error())
		c.RedirectBack(ctx, "/admin/tenants")
		return
	}

	c.FlashSuccess(ctx, "Tenant '"+tenant.Name+"' deleted successfully")
	c.Redirect(ctx, "/admin/tenants")
}

// AddUser shows the form for adding a user to a tenant
func (c *TenantController) AddUser(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Get tenant
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		c.NotFound(ctx, "Tenant not found")
		return
	}

	// Get all users (for selection)
	// Note: In a real app, you'd want pagination here
	usersResult, err := c.userService.GetUsersWithPagination(1, 100)
	if err != nil {
		c.FlashError(ctx, "Failed to load users")
		c.RedirectBack(ctx, "/admin/tenants/"+tenantID)
		return
	}

	users := usersResult.Data.([]models.User)

	// Get current tenant users to exclude them
	tenantUsers, _ := c.tenantService.GetTenantUsers(tenantID)
	tenantUserMap := make(map[string]bool)
	for _, user := range tenantUsers {
		tenantUserMap[user.ID] = true
	}

	// Filter out users already in tenant
	var availableUsers []models.User
	for _, user := range users {
		if !tenantUserMap[user.ID] {
			availableUsers = append(availableUsers, user)
		}
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/tenants/add-user.blade.php", gin.H{
		"tenant":         tenant,
		"availableUsers": availableUsers,
	})
}

// StoreUser handles adding a user to a tenant
func (c *TenantController) StoreUser(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Get form data
	userID := c.InputString(ctx, "user_id")
	role := c.InputString(ctx, "role", "member")

	// Validate required fields
	if userID == "" {
		c.FlashError(ctx, "User is required")
		c.RedirectBack(ctx, "/admin/tenants/"+tenantID+"/add-user")
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Add user to tenant
	if err := c.tenantService.AddUserToTenant(userID, tenantID, role, currentUserID); err != nil {
		c.FlashError(ctx, "Failed to add user to tenant: "+err.Error())
		c.RedirectBack(ctx, "/admin/tenants/"+tenantID+"/add-user")
		return
	}

	c.FlashSuccess(ctx, "User added to tenant successfully")
	c.Redirect(ctx, "/admin/tenants/"+tenantID)
}

// RemoveUser removes a user from a tenant
func (c *TenantController) RemoveUser(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	userID := ctx.Param("user_id")

	if tenantID == "" || userID == "" {
		c.BadRequest(ctx, "Tenant ID and User ID are required")
		return
	}

	// Remove user from tenant
	if err := c.tenantService.RemoveUserFromTenant(userID, tenantID); err != nil {
		c.FlashError(ctx, "Failed to remove user from tenant: "+err.Error())
	} else {
		c.FlashSuccess(ctx, "User removed from tenant successfully")
	}

	c.RedirectBack(ctx, "/admin/tenants/"+tenantID)
}

// UpdateUserRole updates a user's role in a tenant
func (c *TenantController) UpdateUserRole(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	userID := ctx.Param("user_id")
	role := c.InputString(ctx, "role")

	if tenantID == "" || userID == "" || role == "" {
		c.BadRequest(ctx, "Tenant ID, User ID, and Role are required")
		return
	}

	// Get authenticated user for audit
	currentUserID, _ := c.UserID(ctx)

	// Update user role
	if err := c.tenantService.UpdateUserRole(userID, tenantID, role, currentUserID); err != nil {
		c.FlashError(ctx, "Failed to update user role: "+err.Error())
	} else {
		c.FlashSuccess(ctx, "User role updated successfully")
	}

	c.RedirectBack(ctx, "/admin/tenants/"+tenantID)
}

// GetTenantUsers returns users in a specific tenant
func (c *TenantController) GetTenantUsers(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.view") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Get tenant
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		c.NotFound(ctx, "Tenant not found")
		return
	}

	// Get tenant users
	users, err := c.tenantService.GetTenantUsers(tenantID)
	if err != nil {
		c.FlashError(ctx, "Failed to load users: "+err.Error())
		c.InternalServerError(ctx, "Failed to load users")
		return
	}

	// Return JSON response for AJAX requests
	if ctx.GetHeader("Accept") == "application/json" {
		c.JSON(ctx, http.StatusOK, gin.H{
			"users":  users,
			"tenant": tenant,
		})
		return
	}

	// Render template for regular requests
	ctx.HTML(http.StatusOK, "admin/tenants/users.blade.php", gin.H{
		"users":  users,
		"tenant": tenant,
	})
}

// Settings shows tenant settings page
func (c *TenantController) Settings(ctx *gin.Context) {
	// Check authorization
	if !c.AuthorizeOrFail(ctx, "tenant.update") {
		return
	}

	tenantID := ctx.Param("id")
	if tenantID == "" {
		c.BadRequest(ctx, "Tenant ID is required")
		return
	}

	// Get tenant by ID
	tenant, err := c.tenantService.GetTenantByID(tenantID)
	if err != nil {
		c.NotFound(ctx, "Tenant not found")
		return
	}

	// Render template
	ctx.HTML(http.StatusOK, "admin/tenants/settings.blade.php", gin.H{
		"tenant": tenant,
	})
}

// Helper function for case-insensitive string contains
func tenantContains(str, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(str) < len(substr) {
		return false
	}

	strLower := tenantStringToLower(str)
	substrLower := tenantStringToLower(substr)

	for i := 0; i <= len(strLower)-len(substrLower); i++ {
		if strLower[i:i+len(substrLower)] == substrLower {
			return true
		}
	}
	return false
}

func tenantStringToLower(s string) string {
	result := make([]byte, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] >= 'A' && s[i] <= 'Z' {
			result[i] = s[i] + 32
		} else {
			result[i] = s[i]
		}
	}
	return string(result)
}
