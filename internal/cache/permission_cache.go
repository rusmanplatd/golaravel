package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// PermissionCacheInterface defines the contract for permission caching
type PermissionCacheInterface interface {
	// User permissions
	GetUserPermissions(ctx context.Context, userID string, teamID ...string) ([]models.Permission, error)
	SetUserPermissions(ctx context.Context, userID string, permissions []models.Permission, teamID ...string) error
	ClearUserPermissions(ctx context.Context, userID string, teamID ...string) error

	// User roles
	GetUserRoles(ctx context.Context, userID string, teamID ...string) ([]models.Role, error)
	SetUserRoles(ctx context.Context, userID string, roles []models.Role, teamID ...string) error
	ClearUserRoles(ctx context.Context, userID string, teamID ...string) error

	// Role permissions
	GetRolePermissions(ctx context.Context, roleID string) ([]models.Permission, error)
	SetRolePermissions(ctx context.Context, roleID string, permissions []models.Permission) error
	ClearRolePermissions(ctx context.Context, roleID string) error

	// Permission checks
	HasPermission(ctx context.Context, userID, permissionName string, teamID ...string) (bool, bool, error) // value, exists, error
	CachePermissionCheck(ctx context.Context, userID, permissionName string, hasPermission bool, teamID ...string) error

	// Bulk operations
	ClearUserCache(ctx context.Context, userID string) error
	ClearRoleCache(ctx context.Context, roleID string) error
	ClearAllCache(ctx context.Context) error

	// Cache management
	GetCacheStats() map[string]interface{}
	RefreshCache(ctx context.Context) error
}

// PermissionCache implements permission caching using the cache system
type PermissionCache struct {
	cache  Cache
	logger logger.Logger
	ttl    time.Duration
}

// NewPermissionCache creates a new permission cache
func NewPermissionCache(cache Cache, logger logger.Logger, ttl time.Duration) PermissionCacheInterface {
	if ttl == 0 {
		ttl = 15 * time.Minute // Default TTL
	}

	return &PermissionCache{
		cache:  cache,
		logger: logger,
		ttl:    ttl,
	}
}

// GetUserPermissions retrieves user permissions from cache
func (c *PermissionCache) GetUserPermissions(ctx context.Context, userID string, teamID ...string) ([]models.Permission, error) {
	key := c.getUserPermissionsKey(userID, teamID...)

	data, err := c.cache.Get(ctx, key)
	if err != nil {
		return nil, nil // Cache miss, return nil without error
	}

	if data == nil {
		return nil, nil // Cache miss
	}

	var permissions []models.Permission
	if dataBytes, ok := data.([]byte); ok {
		if err := json.Unmarshal(dataBytes, &permissions); err != nil {
			c.logger.Error("Failed to unmarshal user permissions from cache", logger.ErrorField(err))
			return nil, err
		}
	} else if dataStr, ok := data.(string); ok {
		if err := json.Unmarshal([]byte(dataStr), &permissions); err != nil {
			c.logger.Error("Failed to unmarshal user permissions from cache", logger.ErrorField(err))
			return nil, err
		}
	} else {
		c.logger.Error("Invalid data type in cache for user permissions")
		return nil, fmt.Errorf("invalid data type in cache")
	}

	return permissions, nil
}

// SetUserPermissions stores user permissions in cache
func (c *PermissionCache) SetUserPermissions(ctx context.Context, userID string, permissions []models.Permission, teamID ...string) error {
	key := c.getUserPermissionsKey(userID, teamID...)

	data, err := json.Marshal(permissions)
	if err != nil {
		c.logger.Error("Failed to marshal user permissions for cache", logger.ErrorField(err))
		return err
	}

	return c.cache.Set(ctx, key, data, c.ttl)
}

// ClearUserPermissions removes user permissions from cache
func (c *PermissionCache) ClearUserPermissions(ctx context.Context, userID string, teamID ...string) error {
	key := c.getUserPermissionsKey(userID, teamID...)
	return c.cache.Delete(ctx, key)
}

// GetUserRoles retrieves user roles from cache
func (c *PermissionCache) GetUserRoles(ctx context.Context, userID string, teamID ...string) ([]models.Role, error) {
	key := c.getUserRolesKey(userID, teamID...)

	data, err := c.cache.Get(ctx, key)
	if err != nil {
		return nil, nil // Cache miss, return nil without error
	}

	if data == nil {
		return nil, nil // Cache miss
	}

	var roles []models.Role
	if dataBytes, ok := data.([]byte); ok {
		if err := json.Unmarshal(dataBytes, &roles); err != nil {
			c.logger.Error("Failed to unmarshal user roles from cache", logger.ErrorField(err))
			return nil, err
		}
	} else if dataStr, ok := data.(string); ok {
		if err := json.Unmarshal([]byte(dataStr), &roles); err != nil {
			c.logger.Error("Failed to unmarshal user roles from cache", logger.ErrorField(err))
			return nil, err
		}
	} else {
		c.logger.Error("Invalid data type in cache for user roles")
		return nil, fmt.Errorf("invalid data type in cache")
	}

	return roles, nil
}

// SetUserRoles stores user roles in cache
func (c *PermissionCache) SetUserRoles(ctx context.Context, userID string, roles []models.Role, teamID ...string) error {
	key := c.getUserRolesKey(userID, teamID...)

	data, err := json.Marshal(roles)
	if err != nil {
		c.logger.Error("Failed to marshal user roles for cache", logger.ErrorField(err))
		return err
	}

	return c.cache.Set(ctx, key, data, c.ttl)
}

// ClearUserRoles removes user roles from cache
func (c *PermissionCache) ClearUserRoles(ctx context.Context, userID string, teamID ...string) error {
	key := c.getUserRolesKey(userID, teamID...)
	return c.cache.Delete(ctx, key)
}

// GetRolePermissions retrieves role permissions from cache
func (c *PermissionCache) GetRolePermissions(ctx context.Context, roleID string) ([]models.Permission, error) {
	key := c.getRolePermissionsKey(roleID)

	data, err := c.cache.Get(ctx, key)
	if err != nil {
		return nil, nil // Cache miss, return nil without error
	}

	if data == nil {
		return nil, nil // Cache miss
	}

	var permissions []models.Permission
	if dataBytes, ok := data.([]byte); ok {
		if err := json.Unmarshal(dataBytes, &permissions); err != nil {
			c.logger.Error("Failed to unmarshal role permissions from cache", logger.ErrorField(err))
			return nil, err
		}
	} else if dataStr, ok := data.(string); ok {
		if err := json.Unmarshal([]byte(dataStr), &permissions); err != nil {
			c.logger.Error("Failed to unmarshal role permissions from cache", logger.ErrorField(err))
			return nil, err
		}
	} else {
		c.logger.Error("Invalid data type in cache for role permissions")
		return nil, fmt.Errorf("invalid data type in cache")
	}

	return permissions, nil
}

// SetRolePermissions stores role permissions in cache
func (c *PermissionCache) SetRolePermissions(ctx context.Context, roleID string, permissions []models.Permission) error {
	key := c.getRolePermissionsKey(roleID)

	data, err := json.Marshal(permissions)
	if err != nil {
		c.logger.Error("Failed to marshal role permissions for cache", logger.ErrorField(err))
		return err
	}

	return c.cache.Set(ctx, key, data, c.ttl)
}

// ClearRolePermissions removes role permissions from cache
func (c *PermissionCache) ClearRolePermissions(ctx context.Context, roleID string) error {
	key := c.getRolePermissionsKey(roleID)
	return c.cache.Delete(ctx, key)
}

// HasPermission checks if a user has a specific permission (cached)
func (c *PermissionCache) HasPermission(ctx context.Context, userID, permissionName string, teamID ...string) (bool, bool, error) {
	key := c.getPermissionCheckKey(userID, permissionName, teamID...)

	data, err := c.cache.Get(ctx, key)
	if err != nil {
		return false, false, nil // Cache miss, return false without error
	}

	if data == nil {
		return false, false, nil // Cache miss
	}

	var hasPermission bool
	if dataBytes, ok := data.([]byte); ok {
		if err := json.Unmarshal(dataBytes, &hasPermission); err != nil {
			c.logger.Error("Failed to unmarshal permission check from cache", logger.ErrorField(err))
			return false, false, err
		}
	} else if dataStr, ok := data.(string); ok {
		if err := json.Unmarshal([]byte(dataStr), &hasPermission); err != nil {
			c.logger.Error("Failed to unmarshal permission check from cache", logger.ErrorField(err))
			return false, false, err
		}
	} else {
		c.logger.Error("Invalid data type in cache for permission check")
		return false, false, fmt.Errorf("invalid data type in cache")
	}

	return hasPermission, true, nil
}

// CachePermissionCheck stores a permission check result in cache
func (c *PermissionCache) CachePermissionCheck(ctx context.Context, userID, permissionName string, hasPermission bool, teamID ...string) error {
	key := c.getPermissionCheckKey(userID, permissionName, teamID...)

	data, err := json.Marshal(hasPermission)
	if err != nil {
		c.logger.Error("Failed to marshal permission check for cache", logger.ErrorField(err))
		return err
	}

	return c.cache.Set(ctx, key, data, c.ttl)
}

// ClearUserCache removes all cache entries for a user
func (c *PermissionCache) ClearUserCache(ctx context.Context, userID string) error {
	// Since we can't do pattern deletion easily with the generic cache interface,
	// we'll clear specific known keys for the user
	keys := []string{
		c.getUserPermissionsKey(userID),
		c.getUserRolesKey(userID),
	}

	for _, key := range keys {
		c.cache.Delete(ctx, key)
	}

	return nil
}

// ClearRoleCache removes all cache entries for a role
func (c *PermissionCache) ClearRoleCache(ctx context.Context, roleID string) error {
	key := c.getRolePermissionsKey(roleID)
	return c.cache.Delete(ctx, key)
}

// ClearAllCache removes all permission cache entries
func (c *PermissionCache) ClearAllCache(ctx context.Context) error {
	// Use tags to clear all permission-related cache
	tagged := c.cache.Tags("permissions")
	return tagged.FlushTags(ctx, "permissions")
}

// GetCacheStats returns cache statistics
func (c *PermissionCache) GetCacheStats() map[string]interface{} {
	return map[string]interface{}{
		"ttl":  c.ttl.String(),
		"type": "permission_cache",
	}
}

// RefreshCache refreshes the entire cache
func (c *PermissionCache) RefreshCache(ctx context.Context) error {
	return c.ClearAllCache(ctx)
}

// Key generation methods

func (c *PermissionCache) getUserPermissionsKey(userID string, teamID ...string) string {
	if len(teamID) > 0 && teamID[0] != "" {
		return fmt.Sprintf("perm:user:%s:permissions:team:%s", userID, teamID[0])
	}
	return fmt.Sprintf("perm:user:%s:permissions", userID)
}

func (c *PermissionCache) getUserRolesKey(userID string, teamID ...string) string {
	if len(teamID) > 0 && teamID[0] != "" {
		return fmt.Sprintf("perm:user:%s:roles:team:%s", userID, teamID[0])
	}
	return fmt.Sprintf("perm:user:%s:roles", userID)
}

func (c *PermissionCache) getRolePermissionsKey(roleID string) string {
	return fmt.Sprintf("perm:role:%s:permissions", roleID)
}

func (c *PermissionCache) getPermissionCheckKey(userID, permissionName string, teamID ...string) string {
	if len(teamID) > 0 && teamID[0] != "" {
		return fmt.Sprintf("perm:check:%s:%s:team:%s", userID, permissionName, teamID[0])
	}
	return fmt.Sprintf("perm:check:%s:%s", userID, permissionName)
}
