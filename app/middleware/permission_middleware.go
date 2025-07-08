package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// PermissionMiddleware creates middleware to check if user has required permissions
func PermissionMiddleware(permissions ...string) gin.HandlerFunc {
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

		// Check if user has any of the required permissions
		if !user.HasAnyPermission(permissions...) {
			response.Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequirePermission creates middleware to check if user has a specific permission
func RequirePermission(permission string) gin.HandlerFunc {
	return PermissionMiddleware(permission)
}

// RequireAnyPermission creates middleware to check if user has any of the specified permissions
func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return PermissionMiddleware(permissions...)
}

// RequireAllPermissions creates middleware to check if user has all of the specified permissions
func RequireAllPermissions(permissions ...string) gin.HandlerFunc {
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

		// Check if user has all of the required permissions
		if !user.HasAllPermissions(permissions...) {
			response.Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// WildcardPermissionMiddleware creates middleware to check wildcard permissions
func WildcardPermissionMiddleware(permission string) gin.HandlerFunc {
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

		// Check if user has the permission (including wildcard matching)
		if !user.HasPermission(permission) {
			response.Error(c, http.StatusForbidden, "Insufficient permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// ResourcePermissionMiddleware creates middleware for resource-based permissions
func ResourcePermissionMiddleware(resource, action string) gin.HandlerFunc {
	permission := resource + "." + action
	return RequirePermission(permission)
}

// CRUDPermissionMiddleware creates middleware for CRUD operations
func CRUDPermissionMiddleware(resource string) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		var action string

		switch method {
		case "GET":
			if c.Param("id") != "" {
				action = "view"
			} else {
				action = "list"
			}
		case "POST":
			action = "create"
		case "PUT", "PATCH":
			action = "update"
		case "DELETE":
			action = "delete"
		default:
			action = "access"
		}

		permission := resource + "." + action
		RequirePermission(permission)(c)
	}
}

// AdminPermissionMiddleware creates middleware for admin permissions
func AdminPermissionMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("admin.*", "system.admin")
}

// UserManagementMiddleware creates middleware for user management permissions
func UserManagementMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("users.*", "users.manage", "admin.*")
}

// RoleManagementMiddleware creates middleware for role management permissions
func RoleManagementMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("roles.*", "roles.manage", "admin.*")
}

// PermissionManagementMiddleware creates middleware for permission management
func PermissionManagementMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("permissions.*", "permissions.manage", "admin.*")
}

// TenantManagementMiddleware creates middleware for tenant management permissions
func TenantManagementMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("tenants.*", "tenants.manage", "admin.*")
}

// FileManagementMiddleware creates middleware for file management permissions
func FileManagementMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("files.*", "files.manage", "admin.*")
}

// NotificationManagementMiddleware creates middleware for notification management
func NotificationManagementMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("notifications.*", "notifications.manage", "admin.*")
}

// SettingsManagementMiddleware creates middleware for settings management
func SettingsManagementMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("settings.*", "settings.manage", "admin.*")
}

// ActivityLogViewMiddleware creates middleware for activity log viewing
func ActivityLogViewMiddleware() gin.HandlerFunc {
	return RequireAnyPermission("activity-logs.*", "activity-logs.view", "admin.*")
}

// ConditionalPermissionMiddleware applies permission middleware based on a condition
func ConditionalPermissionMiddleware(condition func(*gin.Context) bool, permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if condition(c) {
			PermissionMiddleware(permissions...)(c)
		} else {
			c.Next()
		}
	}
}

// OptionalPermissionMiddleware applies permission middleware but continues if user is not authenticated
func OptionalPermissionMiddleware(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context
		userValue, exists := c.Get("user")
		if !exists {
			// No user, continue without permission check
			c.Next()
			return
		}

		user, ok := userValue.(*models.User)
		if !ok {
			c.Next()
			return
		}

		// Set permission context for later use
		userPermissions := user.GetPermissionNames()
		c.Set("user_permissions", userPermissions)
		c.Set("has_required_permissions", user.HasAnyPermission(permissions...))

		c.Next()
	}
}

// OwnershipMiddleware creates middleware to check resource ownership
func OwnershipMiddleware(resourceParam string) gin.HandlerFunc {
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

		// Get resource ID from URL parameter
		resourceID := c.Param(resourceParam)
		if resourceID == "" {
			response.Error(c, http.StatusBadRequest, "Resource ID required")
			c.Abort()
			return
		}

		// Check if user owns the resource or has admin permissions
		if resourceID != user.ID && !user.HasAnyPermission("admin.*", "*.admin") {
			response.Error(c, http.StatusForbidden, "Access denied")
			c.Abort()
			return
		}

		c.Next()
	}
}

// SelfOrAdminMiddleware allows access to own resources or admin users
func SelfOrAdminMiddleware() gin.HandlerFunc {
	return OwnershipMiddleware("id")
}

// MethodBasedPermissionMiddleware applies different permissions based on HTTP method
func MethodBasedPermissionMiddleware(permissions map[string][]string) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		requiredPermissions, exists := permissions[method]

		if !exists {
			// No specific permissions for this method, allow access
			c.Next()
			return
		}

		if len(requiredPermissions) == 0 {
			// Empty permissions array means no access
			response.Error(c, http.StatusMethodNotAllowed, "Method not allowed")
			c.Abort()
			return
		}

		// Apply permission check
		PermissionMiddleware(requiredPermissions...)(c)
	}
}

// TenantPermissionMiddleware creates middleware to check tenant-specific permissions
func TenantPermissionMiddleware(permissions ...string) gin.HandlerFunc {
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

		// Check if user has permissions in the tenant context
		// For now, use global permissions - can be enhanced with tenant-specific permissions later
		if !user.HasAnyPermission(permissions...) {
			response.Error(c, http.StatusForbidden, "Insufficient tenant permissions")
			c.Abort()
			return
		}

		c.Next()
	}
}

// ParsePermissions parses permission string into slice
func ParsePermissions(permissionString string) []string {
	if permissionString == "" {
		return []string{}
	}

	permissions := strings.Split(permissionString, ",")
	for i, permission := range permissions {
		permissions[i] = strings.TrimSpace(permission)
	}

	return permissions
}

// PermissionContextMiddleware adds permission information to context without enforcing
func PermissionContextMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user from context
		userValue, exists := c.Get("user")
		if exists {
			if user, ok := userValue.(*models.User); ok {
				// Set permission context
				c.Set("user_permissions", user.GetPermissionNames())

				// Set convenience flags for common permissions
				c.Set("can_manage_users", user.HasAnyPermission("users.*", "users.manage", "admin.*"))
				c.Set("can_manage_roles", user.HasAnyPermission("roles.*", "roles.manage", "admin.*"))
				c.Set("can_manage_permissions", user.HasAnyPermission("permissions.*", "permissions.manage", "admin.*"))
				c.Set("can_manage_tenants", user.HasAnyPermission("tenants.*", "tenants.manage", "admin.*"))
				c.Set("can_manage_files", user.HasAnyPermission("files.*", "files.manage", "admin.*"))
				c.Set("can_view_activity_logs", user.HasAnyPermission("activity-logs.*", "activity-logs.view", "admin.*"))
			}
		}

		c.Next()
	}
}
