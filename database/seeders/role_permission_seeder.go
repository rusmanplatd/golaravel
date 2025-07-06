package seeders

import (
	"errors"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// RolePermissionSeeder seeds roles and permissions
type RolePermissionSeeder struct {
	*BaseSeeder
}

// NewRolePermissionSeeder creates a new role permission seeder
func NewRolePermissionSeeder(log logger.Logger) *RolePermissionSeeder {
	return &RolePermissionSeeder{
		BaseSeeder: NewBaseSeeder("RolePermissionSeeder", log),
	}
}

// Run executes the role permission seeder
func (s *RolePermissionSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Starting role and permission seeding...")

	// Create permissions first
	permissions := s.getDefaultPermissions()
	for _, permData := range permissions {
		var existingPerm models.Permission
		err := db.Where("name = ? AND guard_name = ?", permData["name"], permData["guard_name"]).First(&existingPerm).Error

		if err == nil {
			s.LogInfo("Permission already exists", logger.String("name", permData["name"].(string)))
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			s.LogError("Failed to check for existing permission", logger.ErrorField(err))
			return err
		}

		permission := &models.Permission{
			Name:      permData["name"].(string),
			GuardName: permData["guard_name"].(string),
		}

		if err := db.Create(permission).Error; err != nil {
			s.LogError("Failed to create permission", logger.ErrorField(err), logger.String("name", permission.Name))
			return err
		}

		s.LogInfo("Permission created", logger.String("name", permission.Name))
	}

	// Create roles
	roles := s.getDefaultRoles()
	for _, roleData := range roles {
		var existingRole models.Role
		err := db.Where("name = ? AND guard_name = ?", roleData["name"], roleData["guard_name"]).First(&existingRole).Error

		if err == nil {
			s.LogInfo("Role already exists", logger.String("name", roleData["name"].(string)))
			// Update permissions for existing role
			if err := s.assignPermissionsToRole(db, &existingRole, roleData["permissions"].([]string)); err != nil {
				s.LogError("Failed to update role permissions", logger.ErrorField(err))
				return err
			}
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			s.LogError("Failed to check for existing role", logger.ErrorField(err))
			return err
		}

		role := &models.Role{
			Name:      roleData["name"].(string),
			GuardName: roleData["guard_name"].(string),
		}

		if err := db.Create(role).Error; err != nil {
			s.LogError("Failed to create role", logger.ErrorField(err), logger.String("name", role.Name))
			return err
		}

		s.LogInfo("Role created", logger.String("name", role.Name))

		// Assign permissions to role
		if err := s.assignPermissionsToRole(db, role, roleData["permissions"].([]string)); err != nil {
			s.LogError("Failed to assign permissions to role", logger.ErrorField(err))
			return err
		}
	}

	s.LogInfo("Role and permission seeding completed successfully")
	return nil
}

// Rollback removes seeded roles and permissions
func (s *RolePermissionSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back role and permission seeder...")

	// Remove role-permission associations
	if err := db.Exec("DELETE FROM role_permissions").Error; err != nil {
		s.LogError("Failed to remove role-permission associations", logger.ErrorField(err))
		return err
	}

	// Remove roles
	roles := s.getDefaultRoles()
	for _, roleData := range roles {
		if err := db.Where("name = ?", roleData["name"]).Delete(&models.Role{}).Error; err != nil {
			s.LogError("Failed to remove role", logger.ErrorField(err), logger.String("name", roleData["name"].(string)))
		}
	}

	// Remove permissions
	permissions := s.getDefaultPermissions()
	for _, permData := range permissions {
		if err := db.Where("name = ?", permData["name"]).Delete(&models.Permission{}).Error; err != nil {
			s.LogError("Failed to remove permission", logger.ErrorField(err), logger.String("name", permData["name"].(string)))
		}
	}

	s.LogInfo("Role and permission rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *RolePermissionSeeder) GetDependencies() []string {
	return []string{} // No dependencies
}

// getDefaultPermissions returns the default permissions to create
func (s *RolePermissionSeeder) getDefaultPermissions() []map[string]interface{} {
	return []map[string]interface{}{
		// User management permissions
		{"name": "users.view", "guard_name": "web"},
		{"name": "users.create", "guard_name": "web"},
		{"name": "users.edit", "guard_name": "web"},
		{"name": "users.delete", "guard_name": "web"},
		{"name": "users.restore", "guard_name": "web"},
		{"name": "users.force-delete", "guard_name": "web"},

		// Role management permissions
		{"name": "roles.view", "guard_name": "web"},
		{"name": "roles.create", "guard_name": "web"},
		{"name": "roles.edit", "guard_name": "web"},
		{"name": "roles.delete", "guard_name": "web"},

		// Permission management permissions
		{"name": "permissions.view", "guard_name": "web"},
		{"name": "permissions.create", "guard_name": "web"},
		{"name": "permissions.edit", "guard_name": "web"},
		{"name": "permissions.delete", "guard_name": "web"},

		// Tenant management permissions
		{"name": "tenants.view", "guard_name": "web"},
		{"name": "tenants.create", "guard_name": "web"},
		{"name": "tenants.edit", "guard_name": "web"},
		{"name": "tenants.delete", "guard_name": "web"},
		{"name": "tenants.switch", "guard_name": "web"},

		// Settings permissions
		{"name": "settings.view", "guard_name": "web"},
		{"name": "settings.edit", "guard_name": "web"},

		// Dashboard permissions
		{"name": "dashboard.view", "guard_name": "web"},
		{"name": "dashboard.admin", "guard_name": "web"},

		// Activity log permissions
		{"name": "activity.view", "guard_name": "web"},
		{"name": "activity.delete", "guard_name": "web"},

		// API permissions
		{"name": "api.access", "guard_name": "api"},
		{"name": "api.users.read", "guard_name": "api"},
		{"name": "api.users.write", "guard_name": "api"},
		{"name": "api.tenants.read", "guard_name": "api"},
		{"name": "api.tenants.write", "guard_name": "api"},

		// File management permissions
		{"name": "files.view", "guard_name": "web"},
		{"name": "files.upload", "guard_name": "web"},
		{"name": "files.download", "guard_name": "web"},
		{"name": "files.delete", "guard_name": "web"},

		// Report permissions
		{"name": "reports.view", "guard_name": "web"},
		{"name": "reports.export", "guard_name": "web"},

		// Audit permissions
		{"name": "audit.view", "guard_name": "web"},
		{"name": "audit.export", "guard_name": "web"},
	}
}

// getDefaultRoles returns the default roles to create with their permissions
func (s *RolePermissionSeeder) getDefaultRoles() []map[string]interface{} {
	return []map[string]interface{}{
		{
			"name":       "super-admin",
			"guard_name": "web",
			"permissions": []string{
				"users.view", "users.create", "users.edit", "users.delete", "users.restore", "users.force-delete",
				"roles.view", "roles.create", "roles.edit", "roles.delete",
				"permissions.view", "permissions.create", "permissions.edit", "permissions.delete",
				"tenants.view", "tenants.create", "tenants.edit", "tenants.delete", "tenants.switch",
				"settings.view", "settings.edit",
				"dashboard.view", "dashboard.admin",
				"activity.view", "activity.delete",
				"files.view", "files.upload", "files.download", "files.delete",
				"reports.view", "reports.export",
				"audit.view", "audit.export",
			},
		},
		{
			"name":       "admin",
			"guard_name": "web",
			"permissions": []string{
				"users.view", "users.create", "users.edit", "users.delete",
				"roles.view", "roles.create", "roles.edit",
				"tenants.view", "tenants.edit", "tenants.switch",
				"settings.view", "settings.edit",
				"dashboard.view", "dashboard.admin",
				"activity.view",
				"files.view", "files.upload", "files.download", "files.delete",
				"reports.view", "reports.export",
			},
		},
		{
			"name":       "manager",
			"guard_name": "web",
			"permissions": []string{
				"users.view", "users.create", "users.edit",
				"roles.view",
				"tenants.view", "tenants.switch",
				"settings.view",
				"dashboard.view",
				"activity.view",
				"files.view", "files.upload", "files.download",
				"reports.view",
			},
		},
		{
			"name":       "user",
			"guard_name": "web",
			"permissions": []string{
				"dashboard.view",
				"files.view", "files.upload", "files.download",
			},
		},
		{
			"name":       "viewer",
			"guard_name": "web",
			"permissions": []string{
				"dashboard.view",
				"files.view",
			},
		},
		{
			"name":       "api-user",
			"guard_name": "api",
			"permissions": []string{
				"api.access",
				"api.users.read",
				"api.tenants.read",
			},
		},
		{
			"name":       "api-admin",
			"guard_name": "api",
			"permissions": []string{
				"api.access",
				"api.users.read", "api.users.write",
				"api.tenants.read", "api.tenants.write",
			},
		},
	}
}

// assignPermissionsToRole assigns permissions to a role
func (s *RolePermissionSeeder) assignPermissionsToRole(db *gorm.DB, role *models.Role, permissionNames []string) error {
	// Clear existing permissions
	if err := db.Model(role).Association("Permissions").Clear(); err != nil {
		return err
	}

	// Get permissions by names
	var permissions []models.Permission
	if err := db.Where("name IN ?", permissionNames).Find(&permissions).Error; err != nil {
		return err
	}

	// Assign permissions to role
	if err := db.Model(role).Association("Permissions").Append(permissions); err != nil {
		return err
	}

	s.LogInfo("Assigned permissions to role",
		logger.String("role", role.Name),
		logger.Int("permission_count", len(permissions)))

	return nil
}
