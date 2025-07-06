package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// TenantContextKey is the key used to store tenant information in context
type TenantContextKey string

const (
	TenantIDKey   TenantContextKey = "tenant_id"
	TenantKey     TenantContextKey = "tenant"
	TenantRoleKey TenantContextKey = "tenant_role"
)

// TenantMiddleware handles tenant resolution and context injection
type TenantMiddleware struct {
	tenantService services.TenantServiceInterface
	logger        logger.Logger
}

// NewTenantMiddleware creates a new tenant middleware instance
func NewTenantMiddleware(tenantService services.TenantServiceInterface, logger logger.Logger) *TenantMiddleware {
	return &TenantMiddleware{
		tenantService: tenantService,
		logger:        logger,
	}
}

// ResolveTenantBySubdomain resolves tenant from subdomain
func (m *TenantMiddleware) ResolveTenantBySubdomain() gin.HandlerFunc {
	return func(c *gin.Context) {
		host := c.Request.Host

		// Extract subdomain from host
		parts := strings.Split(host, ".")
		if len(parts) < 3 {
			helpers.Error(c, http.StatusBadRequest, "Invalid host format")
			c.Abort()
			return
		}

		subdomain := parts[0]
		if subdomain == "www" || subdomain == "api" {
			helpers.Error(c, http.StatusBadRequest, "Reserved subdomain")
			c.Abort()
			return
		}

		// Find tenant by slug (subdomain)
		tenant, err := m.tenantService.GetTenantBySlug(subdomain)
		if err != nil {
			m.logger.Error("Failed to resolve tenant by subdomain",
				logger.String("subdomain", subdomain),
				logger.ErrorField(err))
			helpers.Error(c, http.StatusNotFound, "Tenant not found")
			c.Abort()
			return
		}

		// Check if tenant is valid
		if !tenant.IsValidForUser() {
			helpers.Error(c, http.StatusForbidden, "Tenant is not active or has expired")
			c.Abort()
			return
		}

		// Store tenant in context
		c.Set(string(TenantIDKey), tenant.ID)
		c.Set(string(TenantKey), tenant)

		// Add tenant to request context
		ctx := context.WithValue(c.Request.Context(), TenantIDKey, tenant.ID)
		ctx = context.WithValue(ctx, TenantKey, tenant)
		c.Request = c.Request.WithContext(ctx)

		m.logger.Info("Tenant resolved successfully",
			logger.String("tenant_id", tenant.ID),
			logger.String("tenant_name", tenant.Name))

		c.Next()
	}
}

// ResolveTenantByDomain resolves tenant from custom domain
func (m *TenantMiddleware) ResolveTenantByDomain() gin.HandlerFunc {
	return func(c *gin.Context) {
		host := c.Request.Host

		// Remove port if present
		if colonIndex := strings.Index(host, ":"); colonIndex != -1 {
			host = host[:colonIndex]
		}

		// Find tenant by domain
		tenant, err := m.tenantService.GetTenantByDomain(host)
		if err != nil {
			m.logger.Error("Failed to resolve tenant by domain",
				logger.String("domain", host),
				logger.ErrorField(err))
			helpers.Error(c, http.StatusNotFound, "Tenant not found")
			c.Abort()
			return
		}

		// Check if tenant is valid
		if !tenant.IsValidForUser() {
			helpers.Error(c, http.StatusForbidden, "Tenant is not active or has expired")
			c.Abort()
			return
		}

		// Store tenant in context
		c.Set(string(TenantIDKey), tenant.ID)
		c.Set(string(TenantKey), tenant)

		// Add tenant to request context
		ctx := context.WithValue(c.Request.Context(), TenantIDKey, tenant.ID)
		ctx = context.WithValue(ctx, TenantKey, tenant)
		c.Request = c.Request.WithContext(ctx)

		m.logger.Info("Tenant resolved by domain successfully",
			logger.String("tenant_id", tenant.ID),
			logger.String("tenant_name", tenant.Name),
			logger.String("domain", host))

		c.Next()
	}
}

// ResolveTenantByHeader resolves tenant from X-Tenant-ID header
func (m *TenantMiddleware) ResolveTenantByHeader() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := c.GetHeader("X-Tenant-ID")
		if tenantID == "" {
			helpers.Error(c, http.StatusBadRequest, "X-Tenant-ID header is required")
			c.Abort()
			return
		}

		// Find tenant by ID
		tenant, err := m.tenantService.GetTenantByID(tenantID)
		if err != nil {
			m.logger.Error("Failed to resolve tenant by header",
				logger.String("tenant_id", tenantID),
				logger.ErrorField(err))
			helpers.Error(c, http.StatusNotFound, "Tenant not found")
			c.Abort()
			return
		}

		// Check if tenant is valid
		if !tenant.IsValidForUser() {
			helpers.Error(c, http.StatusForbidden, "Tenant is not active or has expired")
			c.Abort()
			return
		}

		// Store tenant in context
		c.Set(string(TenantIDKey), tenant.ID)
		c.Set(string(TenantKey), tenant)

		// Add tenant to request context
		ctx := context.WithValue(c.Request.Context(), TenantIDKey, tenant.ID)
		ctx = context.WithValue(ctx, TenantKey, tenant)
		c.Request = c.Request.WithContext(ctx)

		m.logger.Info("Tenant resolved by header successfully",
			logger.String("tenant_id", tenant.ID),
			logger.String("tenant_name", tenant.Name))

		c.Next()
	}
}

// RequireTenantAccess ensures user has access to the current tenant
func (m *TenantMiddleware) RequireTenantAccess() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user ID from context (should be set by auth middleware)
		userID, exists := c.Get("user_id")
		if !exists {
			helpers.Error(c, http.StatusUnauthorized, "User not authenticated")
			c.Abort()
			return
		}

		// Get tenant ID from context
		tenantID, exists := c.Get(string(TenantIDKey))
		if !exists {
			helpers.Error(c, http.StatusBadRequest, "Tenant context not found")
			c.Abort()
			return
		}

		// Check if user has access to tenant
		if err := m.tenantService.ValidateTenantAccess(userID.(string), tenantID.(string)); err != nil {
			m.logger.Warn("User access denied to tenant",
				logger.String("user_id", userID.(string)),
				logger.String("tenant_id", tenantID.(string)),
				logger.ErrorField(err))
			helpers.Error(c, http.StatusForbidden, "Access denied to this tenant")
			c.Abort()
			return
		}

		// Get user's role in tenant
		role, err := m.tenantService.GetUserTenantRole(userID.(string), tenantID.(string))
		if err != nil {
			m.logger.Warn("Failed to get user tenant role",
				logger.String("user_id", userID.(string)),
				logger.String("tenant_id", tenantID.(string)),
				logger.ErrorField(err))
			role = "member" // Default role
		}

		// Store role in context
		c.Set(string(TenantRoleKey), role)
		ctx := context.WithValue(c.Request.Context(), TenantRoleKey, role)
		c.Request = c.Request.WithContext(ctx)

		m.logger.Info("Tenant access validated",
			logger.String("user_id", userID.(string)),
			logger.String("tenant_id", tenantID.(string)),
			logger.String("role", role))

		c.Next()
	}
}

// RequireTenantRole ensures user has a specific role in the current tenant
func (m *TenantMiddleware) RequireTenantRole(requiredRole string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user role from context
		role, exists := c.Get(string(TenantRoleKey))
		if !exists {
			helpers.Error(c, http.StatusForbidden, "Tenant role not found")
			c.Abort()
			return
		}

		userRole := role.(string)

		// Define role hierarchy
		roleHierarchy := map[string]int{
			"viewer": 1,
			"member": 2,
			"admin":  3,
			"owner":  4,
		}

		requiredLevel, requiredExists := roleHierarchy[requiredRole]
		userLevel, userExists := roleHierarchy[userRole]

		if !requiredExists || !userExists {
			helpers.Error(c, http.StatusInternalServerError, "Invalid role configuration")
			c.Abort()
			return
		}

		if userLevel < requiredLevel {
			userID, _ := c.Get("user_id")
			tenantID, _ := c.Get(string(TenantIDKey))

			m.logger.Warn("Insufficient tenant role",
				logger.String("user_id", userID.(string)),
				logger.String("tenant_id", tenantID.(string)),
				logger.String("user_role", userRole),
				logger.String("required_role", requiredRole))

			helpers.Error(c, http.StatusForbidden, "Insufficient permissions for this tenant")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireTenantOwner ensures user is an owner of the current tenant
func (m *TenantMiddleware) RequireTenantOwner() gin.HandlerFunc {
	return m.RequireTenantRole("owner")
}

// RequireTenantAdmin ensures user is an admin or owner of the current tenant
func (m *TenantMiddleware) RequireTenantAdmin() gin.HandlerFunc {
	return m.RequireTenantRole("admin")
}

// RequireTenantMember ensures user is at least a member of the current tenant
func (m *TenantMiddleware) RequireTenantMember() gin.HandlerFunc {
	return m.RequireTenantRole("member")
}

// Helper functions to extract tenant information from context

// GetTenantIDFromContext extracts tenant ID from Gin context
func GetTenantIDFromContext(c *gin.Context) (string, bool) {
	tenantID, exists := c.Get(string(TenantIDKey))
	if !exists {
		return "", false
	}
	return tenantID.(string), true
}

// GetTenantFromContext extracts tenant from Gin context
func GetTenantFromContext(c *gin.Context) (interface{}, bool) {
	tenant, exists := c.Get(string(TenantKey))
	return tenant, exists
}

// GetTenantRoleFromContext extracts tenant role from Gin context
func GetTenantRoleFromContext(c *gin.Context) (string, bool) {
	role, exists := c.Get(string(TenantRoleKey))
	if !exists {
		return "", false
	}
	return role.(string), true
}

// GetTenantIDFromRequestContext extracts tenant ID from request context
func GetTenantIDFromRequestContext(ctx context.Context) (string, bool) {
	tenantID := ctx.Value(TenantIDKey)
	if tenantID == nil {
		return "", false
	}
	return tenantID.(string), true
}

// GetTenantFromRequestContext extracts tenant from request context
func GetTenantFromRequestContext(ctx context.Context) (interface{}, bool) {
	tenant := ctx.Value(TenantKey)
	return tenant, tenant != nil
}

// GetTenantRoleFromRequestContext extracts tenant role from request context
func GetTenantRoleFromRequestContext(ctx context.Context) (string, bool) {
	role := ctx.Value(TenantRoleKey)
	if role == nil {
		return "", false
	}
	return role.(string), true
}
