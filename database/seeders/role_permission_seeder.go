package seeders

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// RolePermissionSeeder handles seeding of roles and permissions
type RolePermissionSeeder struct {
	logger logger.Logger
}

// NewRolePermissionSeeder creates a new role permission seeder
func NewRolePermissionSeeder(logger logger.Logger) *RolePermissionSeeder {
	return &RolePermissionSeeder{
		logger: logger,
	}
}

// Run executes the role permission seeder
func (rps *RolePermissionSeeder) Run(db *gorm.DB) error {
	rps.logger.Info("Starting role and permission seeding...")

	// Seed permissions first
	if err := rps.seedPermissions(db); err != nil {
		return fmt.Errorf("failed to seed permissions: %w", err)
	}

	// Seed roles
	if err := rps.seedRoles(db); err != nil {
		return fmt.Errorf("failed to seed roles: %w", err)
	}

	// Assign permissions to roles
	if err := rps.assignPermissionsToRoles(db); err != nil {
		return fmt.Errorf("failed to assign permissions to roles: %w", err)
	}

	rps.logger.Info("Role and permission seeding completed successfully")
	return nil
}

// seedPermissions creates default permissions
func (rps *RolePermissionSeeder) seedPermissions(db *gorm.DB) error {
	permissions := []models.Permission{
		{Name: "users.view", GuardName: "web", Description: "View users"},
		{Name: "users.create", GuardName: "web", Description: "Create users"},
		{Name: "users.edit", GuardName: "web", Description: "Edit users"},
		{Name: "users.delete", GuardName: "web", Description: "Delete users"},
		{Name: "roles.view", GuardName: "web", Description: "View roles"},
		{Name: "roles.create", GuardName: "web", Description: "Create roles"},
		{Name: "roles.edit", GuardName: "web", Description: "Edit roles"},
		{Name: "roles.delete", GuardName: "web", Description: "Delete roles"},
		{Name: "permissions.view", GuardName: "web", Description: "View permissions"},
		{Name: "permissions.create", GuardName: "web", Description: "Create permissions"},
		{Name: "permissions.edit", GuardName: "web", Description: "Edit permissions"},
		{Name: "permissions.delete", GuardName: "web", Description: "Delete permissions"},
		{Name: "tenants.view", GuardName: "web", Description: "View tenants"},
		{Name: "tenants.create", GuardName: "web", Description: "Create tenants"},
		{Name: "tenants.edit", GuardName: "web", Description: "Edit tenants"},
		{Name: "tenants.delete", GuardName: "web", Description: "Delete tenants"},
		{Name: "system.admin", GuardName: "web", Description: "System administration"},
		{Name: "api.access", GuardName: "api", Description: "API access"},
		{Name: "api.read", GuardName: "api", Description: "API read access"},
		{Name: "api.write", GuardName: "api", Description: "API write access"},
		{Name: "notifications.view", GuardName: "web", Description: "View notifications"},
		{Name: "notifications.create", GuardName: "web", Description: "Create notifications"},
		{Name: "notifications.edit", GuardName: "web", Description: "Edit notifications"},
		{Name: "notifications.delete", GuardName: "web", Description: "Delete notifications"},
		{Name: "activity_logs.view", GuardName: "web", Description: "View activity logs"},
		{Name: "oauth.manage", GuardName: "web", Description: "Manage OAuth clients"},
	}

	for _, permission := range permissions {
		var existingPerm models.Permission
		err := db.Where("name = ? AND guard_name = ?", permission.Name, permission.GuardName).First(&existingPerm).Error
		if err == nil {
			continue // Permission already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing permission: %w", err)
		}

		permission.ID = ulid.Make().String()
		permission.CreatedBy = "system"
		permission.UpdatedBy = "system"

		if err := db.Create(&permission).Error; err != nil {
			return fmt.Errorf("failed to create permission %s: %w", permission.Name, err)
		}
	}

	return nil
}

// seedRoles creates default roles
func (rps *RolePermissionSeeder) seedRoles(db *gorm.DB) error {
	roles := []models.Role{
		{Name: "super_admin", GuardName: "web", Description: "Super Administrator with all permissions"},
		{Name: "admin", GuardName: "web", Description: "Administrator with most permissions"},
		{Name: "manager", GuardName: "web", Description: "Manager with limited admin permissions"},
		{Name: "user", GuardName: "web", Description: "Regular user"},
		{Name: "viewer", GuardName: "web", Description: "Read-only access"},
		{Name: "api_user", GuardName: "api", Description: "API user"},
	}

	for _, role := range roles {
		var existingRole models.Role
		err := db.Where("name = ? AND guard_name = ?", role.Name, role.GuardName).First(&existingRole).Error
		if err == nil {
			continue // Role already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing role: %w", err)
		}

		role.ID = ulid.Make().String()
		role.CreatedBy = "system"
		role.UpdatedBy = "system"

		if err := db.Create(&role).Error; err != nil {
			return fmt.Errorf("failed to create role %s: %w", role.Name, err)
		}
	}

	return nil
}

// assignPermissionsToRoles assigns permissions to roles
func (rps *RolePermissionSeeder) assignPermissionsToRoles(db *gorm.DB) error {
	rolePermissions := map[string][]string{
		"super_admin": {"*"}, // All permissions
		"admin": {
			"users.view", "users.create", "users.edit", "users.delete",
			"roles.view", "roles.create", "roles.edit",
			"permissions.view",
			"tenants.view", "tenants.create", "tenants.edit",
			"notifications.view", "notifications.create", "notifications.edit", "notifications.delete",
			"activity_logs.view",
			"oauth.manage",
		},
		"manager": {
			"users.view", "users.create", "users.edit",
			"roles.view",
			"permissions.view",
			"tenants.view",
			"notifications.view", "notifications.create", "notifications.edit",
			"activity_logs.view",
		},
		"user": {
			"users.view",
			"notifications.view",
		},
		"viewer": {
			"users.view", "roles.view", "permissions.view", "tenants.view",
			"notifications.view", "activity_logs.view",
		},
		"api_user": {
			"api.access", "api.read", "api.write",
		},
	}

	for roleName, permissionNames := range rolePermissions {
		var role models.Role
		if err := db.Where("name = ?", roleName).First(&role).Error; err != nil {
			continue // Role not found, skip
		}

		for _, permName := range permissionNames {
			if permName == "*" {
				// Assign all permissions
				var allPermissions []models.Permission
				if err := db.Find(&allPermissions).Error; err != nil {
					return fmt.Errorf("failed to fetch all permissions: %w", err)
				}

				for _, perm := range allPermissions {
					if err := rps.assignPermissionToRole(db, role.ID, perm.ID); err != nil {
						return fmt.Errorf("failed to assign permission %s to role %s: %w", perm.Name, role.Name, err)
					}
				}
			} else {
				var permission models.Permission
				if err := db.Where("name = ?", permName).First(&permission).Error; err != nil {
					continue // Permission not found, skip
				}

				if err := rps.assignPermissionToRole(db, role.ID, permission.ID); err != nil {
					return fmt.Errorf("failed to assign permission %s to role %s: %w", permission.Name, role.Name, err)
				}
			}
		}
	}

	return nil
}

// assignPermissionToRole assigns a permission to a role if not already assigned
func (rps *RolePermissionSeeder) assignPermissionToRole(db *gorm.DB, roleID, permissionID string) error {
	// Check if association already exists
	var count int64
	db.Model(&models.RolePermission{}).Where("role_id = ? AND permission_id = ?", roleID, permissionID).Count(&count)
	if count > 0 {
		return nil // Already assigned
	}

	rolePermission := models.RolePermission{
		RoleID:       roleID,
		PermissionID: permissionID,
	}

	return db.Create(&rolePermission).Error
}
