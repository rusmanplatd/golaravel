package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// RoleMiddleware creates middleware to check if user has required roles
func RoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userValue, exists := c.Get("user")
		if !exists {
			response.Error(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		user, ok := userValue.(*models.User)
		if !ok {
			response.Error(c, http.StatusInternalServerError, "Invalid user context")
			c.Abort()
			return
		}

		// Check if user has any of the required roles
		if !user.HasAnyRole(roles...) {
			response.Error(c, http.StatusForbidden, "Insufficient role permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRole creates middleware to check if user has a specific role
func RequireRole(role string) gin.HandlerFunc {
	return RoleMiddleware(role)
}

// RequireAnyRole creates middleware to check if user has any of the specified roles
func RequireAnyRole(roles ...string) gin.HandlerFunc {
	return RoleMiddleware(roles...)
}

// RequireAllRoles creates middleware to check if user has all of the specified roles
func RequireAllRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userValue, exists := c.Get("user")
		if !exists {
			response.Error(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		user, ok := userValue.(*models.User)
		if !ok {
			response.Error(c, http.StatusInternalServerError, "Invalid user context")
			c.Abort()
			return
		}

		// Check if user has all of the required roles
		if !user.HasAllRoles(roles...) {
			response.Error(c, http.StatusForbidden, "Insufficient role permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminMiddleware creates middleware to check if user is an admin
func AdminMiddleware() gin.HandlerFunc {
	return RequireRole("admin")
}

// SuperAdminMiddleware creates middleware to check if user is a super admin
func SuperAdminMiddleware() gin.HandlerFunc {
	return RequireRole("super-admin")
}

// OwnerMiddleware creates middleware to check if user is an owner
func OwnerMiddleware() gin.HandlerFunc {
	return RequireRole("owner")
}

// ModeratorMiddleware creates middleware to check if user is a moderator or higher
func ModeratorMiddleware() gin.HandlerFunc {
	return RequireAnyRole("moderator", "admin", "super-admin", "owner")
}

// StaffMiddleware creates middleware to check if user is staff (moderator, admin, etc.)
func StaffMiddleware() gin.HandlerFunc {
	return RequireAnyRole("staff", "moderator", "admin", "super-admin", "owner")
}

// RoleOrPermissionMiddleware creates middleware to check if user has role OR permission
func RoleOrPermissionMiddleware(roles []string, permissions []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userValue, exists := c.Get("user")
		if !exists {
			response.Error(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		user, ok := userValue.(*models.User)
		if !ok {
			response.Error(c, http.StatusInternalServerError, "Invalid user context")
			c.Abort()
			return
		}

		// Check if user has any of the required roles OR permissions
		hasRole := len(roles) == 0 || user.HasAnyRole(roles...)
		hasPermission := len(permissions) == 0 || user.HasAnyPermission(permissions...)

		if !hasRole && !hasPermission {
			response.Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RoleAndPermissionMiddleware creates middleware to check if user has role AND permission
func RoleAndPermissionMiddleware(roles []string, permissions []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context (set by auth middleware)
		userValue, exists := c.Get("user")
		if !exists {
			response.Error(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		user, ok := userValue.(*models.User)
		if !ok {
			response.Error(c, http.StatusInternalServerError, "Invalid user context")
			c.Abort()
			return
		}

		// Check if user has any of the required roles AND permissions
		hasRole := len(roles) == 0 || user.HasAnyRole(roles...)
		hasPermission := len(permissions) == 0 || user.HasAnyPermission(permissions...)

		if !hasRole || !hasPermission {
			response.Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// TenantRoleMiddleware creates middleware to check if user has role in specific tenant
func TenantRoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context
		userValue, exists := c.Get("user")
		if !exists {
			response.Error(c, http.StatusUnauthorized, "Authentication required")
			c.Abort()
			return
		}

		user, ok := userValue.(*models.User)
		if !ok {
			response.Error(c, http.StatusInternalServerError, "Invalid user context")
			c.Abort()
			return
		}

		// Get tenant from context or URL parameter
		tenantID := c.Param("tenant_id")
		if tenantID == "" {
			tenantValue, exists := c.Get("tenant")
			if exists {
				if tenant, ok := tenantValue.(*models.Tenant); ok {
					tenantID = tenant.ID
				}
			}
		}

		if tenantID == "" {
			response.Error(c, http.StatusBadRequest, "Tenant context required")
			c.Abort()
			return
		}

		// Check if user has any of the required roles in the tenant
		// For now, check if user has global roles - can be enhanced with tenant-specific roles later
		if !user.HasAnyRole(roles...) {
			response.Error(c, http.StatusForbidden, "Insufficient tenant permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// TenantOwnerMiddleware creates middleware to check if user is owner of tenant
func TenantOwnerMiddleware() gin.HandlerFunc {
	return TenantRoleMiddleware("owner")
}

// TenantAdminMiddleware creates middleware to check if user is admin of tenant
func TenantAdminMiddleware() gin.HandlerFunc {
	return TenantRoleMiddleware("admin", "owner")
}

// TenantMemberMiddleware creates middleware to check if user is member of tenant
func TenantMemberMiddleware() gin.HandlerFunc {
	return TenantRoleMiddleware("member", "admin", "owner")
}

// RoleGuard creates a guard function for checking roles
func RoleGuard(roles ...string) func(*models.User) bool {
	return func(user *models.User) bool {
		return user.HasAnyRole(roles...)
	}
}

// PermissionGuard creates a guard function for checking permissions
func PermissionGuard(permissions ...string) func(*models.User) bool {
	return func(user *models.User) bool {
		return user.HasAnyPermission(permissions...)
	}
}

// ConditionalRoleMiddleware applies role middleware based on a condition
func ConditionalRoleMiddleware(condition func(*gin.Context) bool, roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if condition(c) {
			RoleMiddleware(roles...)(c)
		} else {
			c.Next()
		}
	}
}

// OptionalRoleMiddleware applies role middleware but continues if user is not authenticated
func OptionalRoleMiddleware(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context
		userValue, exists := c.Get("user")
		if !exists {
			// No user, continue without role check
			c.Next()
			return
		}

		user, ok := userValue.(*models.User)
		if !ok {
			c.Next()
			return
		}

		// Set role context for later use
		userRoles := user.GetRoleNames()
		c.Set("user_roles", userRoles)
		c.Set("has_required_roles", user.HasAnyRole(roles...))

		c.Next()
	}
}

// RoleContextMiddleware adds role information to context without enforcing
func RoleContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context
		userValue, exists := c.Get("user")
		if exists {
			if user, ok := userValue.(*models.User); ok {
				// Set role context
				c.Set("user_roles", user.GetRoleNames())
				c.Set("user_permissions", user.GetPermissionNames())

				// Set convenience flags
				c.Set("is_admin", user.HasRole("admin"))
				c.Set("is_super_admin", user.HasRole("super-admin"))
				c.Set("is_moderator", user.HasAnyRole("moderator", "admin", "super-admin"))
				c.Set("is_staff", user.HasAnyRole("staff", "moderator", "admin", "super-admin"))
			}
		}

		c.Next()
	}
}

// ParseRoles parses role string into slice
func ParseRoles(roleString string) []string {
	if roleString == "" {
		return []string{}
	}

	roles := strings.Split(roleString, ",")
	for i, role := range roles {
		roles[i] = strings.TrimSpace(role)
	}

	return roles
}
