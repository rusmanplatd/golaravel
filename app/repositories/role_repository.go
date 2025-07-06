package repositories

import (
	"fmt"
	"strings"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"gorm.io/gorm"
)

// RoleRepositoryInterface defines role-specific repository methods
type RoleRepositoryInterface interface {
	BaseRepositoryInterface
	FindByName(name, guardName string) (*models.Role, error)
	FindByGuard(guardName string) ([]models.Role, error)
	CreateRole(role *models.Role) error
	UpdateRole(role *models.Role) error
	DeleteRole(roleID string) error
	SoftDeleteRole(roleID, deletedBy string) error
	AssignPermission(roleID, permissionID string) error
	RevokePermission(roleID, permissionID string) error
	SyncPermissions(roleID string, permissionIDs []string) error
	GetRolePermissions(roleID string) ([]models.Permission, error)
	GetRoleUsers(roleID string) ([]models.User, error)
	HasPermission(roleID, permissionName string) (bool, error)

	// Hierarchy methods
	SetParent(roleID, parentID string) error
	RemoveParent(roleID string) error
	GetChildren(roleID string) ([]models.Role, error)
	GetAncestors(roleID string) ([]models.Role, error)
	GetDescendants(roleID string) ([]models.Role, error)
	UpdateHierarchyPath(roleID string) error
	GetRoleHierarchy(rootRoleID string) (*models.Role, error)

	// Advanced queries
	FindRolesWithPermission(permissionName, guardName string) ([]models.Role, error)
	FindOrCreateRole(name, guardName string) (*models.Role, error)
	DuplicateRole(sourceRoleID, newName string, createdBy string) (*models.Role, error)
	GetRoleStats(roleID string) (map[string]interface{}, error)
}

// RoleRepository implements role-specific repository methods
type RoleRepository struct {
	*BaseRepository
}

// NewRoleRepository creates a new role repository instance
func NewRoleRepository(db *database.Database) RoleRepositoryInterface {
	return &RoleRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// FindByName finds a role by name and guard
func (r *RoleRepository) FindByName(name, guardName string) (*models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var role models.Role
	err := db.Where("name = ? AND guard_name = ?", name, guardName).First(&role).Error
	if err != nil {
		return nil, err
	}

	return &role, nil
}

// FindByGuard finds all roles for a specific guard
func (r *RoleRepository) FindByGuard(guardName string) ([]models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var roles []models.Role
	err := db.Where("guard_name = ?", guardName).Order("level ASC, name ASC").Find(&roles).Error
	return roles, err
}

// CreateRole creates a new role
func (r *RoleRepository) CreateRole(role *models.Role) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Create the role
		if err := tx.Create(role).Error; err != nil {
			return err
		}

		// Update hierarchy path if parent is set
		if role.ParentID != nil {
			return r.updateHierarchyPathInTx(tx, role.ID)
		}

		return nil
	})
}

// UpdateRole updates an existing role
func (r *RoleRepository) UpdateRole(role *models.Role) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Update the role
		if err := tx.Save(role).Error; err != nil {
			return err
		}

		// Update hierarchy path
		return r.updateHierarchyPathInTx(tx, role.ID)
	})
}

// DeleteRole hard deletes a role
func (r *RoleRepository) DeleteRole(roleID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Remove all role-permission associations
		if err := tx.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}

		// Remove all user-role associations
		if err := tx.Where("role_id = ?", roleID).Delete(&models.UserRole{}).Error; err != nil {
			return err
		}

		// Set parent_id to NULL for child roles
		if err := tx.Model(&models.Role{}).Where("parent_id = ?", roleID).Update("parent_id", nil).Error; err != nil {
			return err
		}

		// Delete the role
		return tx.Delete(&models.Role{}, "id = ?", roleID).Error
	})
}

// SoftDeleteRole soft deletes a role
func (r *RoleRepository) SoftDeleteRole(roleID, deletedBy string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.Role{}).
		Where("id = ?", roleID).
		Updates(map[string]interface{}{
			"deleted_at": gorm.Expr("NOW()"),
			"deleted_by": deletedBy,
		}).Error
}

// AssignPermission assigns a permission to a role
func (r *RoleRepository) AssignPermission(roleID, permissionID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Check if association already exists
	var count int64
	err := db.Table("role_permissions").Where("role_id = ? AND permission_id = ?", roleID, permissionID).Count(&count).Error
	if err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("role already has this permission")
	}

	// Create the association
	rolePermission := models.RolePermission{
		RoleID:       roleID,
		PermissionID: permissionID,
	}

	return db.Create(&rolePermission).Error
}

// RevokePermission revokes a permission from a role
func (r *RoleRepository) RevokePermission(roleID, permissionID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).Delete(&models.RolePermission{}).Error
}

// SyncPermissions synchronizes permissions for a role
func (r *RoleRepository) SyncPermissions(roleID string, permissionIDs []string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Remove existing permissions
		if err := tx.Where("role_id = ?", roleID).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}

		// Add new permissions
		for _, permissionID := range permissionIDs {
			rolePermission := models.RolePermission{
				RoleID:       roleID,
				PermissionID: permissionID,
			}
			if err := tx.Create(&rolePermission).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetRolePermissions gets all permissions for a role
func (r *RoleRepository) GetRolePermissions(roleID string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	err := db.Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error

	return permissions, err
}

// GetRoleUsers gets all users with a specific role
func (r *RoleRepository) GetRoleUsers(roleID string) ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	err := db.Joins("JOIN user_roles ON users.id = user_roles.user_id").
		Where("user_roles.role_id = ?", roleID).
		Find(&users).Error

	return users, err
}

// HasPermission checks if a role has a specific permission
func (r *RoleRepository) HasPermission(roleID, permissionName string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Table("role_permissions").
		Joins("JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ? AND permissions.name = ?", roleID, permissionName).
		Count(&count).Error

	return count > 0, err
}

// SetParent sets a parent for a role
func (r *RoleRepository) SetParent(roleID, parentID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Update parent_id
		if err := tx.Model(&models.Role{}).Where("id = ?", roleID).Update("parent_id", parentID).Error; err != nil {
			return err
		}

		// Update hierarchy paths for this role and all descendants
		return r.updateHierarchyPathInTx(tx, roleID)
	})
}

// RemoveParent removes parent from a role
func (r *RoleRepository) RemoveParent(roleID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Update parent_id to NULL
		if err := tx.Model(&models.Role{}).Where("id = ?", roleID).Update("parent_id", nil).Error; err != nil {
			return err
		}

		// Update hierarchy paths
		return r.updateHierarchyPathInTx(tx, roleID)
	})
}

// GetChildren gets direct children of a role
func (r *RoleRepository) GetChildren(roleID string) ([]models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var roles []models.Role
	err := db.Where("parent_id = ?", roleID).Order("name ASC").Find(&roles).Error
	return roles, err
}

// GetAncestors gets all ancestor roles
func (r *RoleRepository) GetAncestors(roleID string) ([]models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	// Get the role to find its path
	var role models.Role
	if err := db.Where("id = ?", roleID).First(&role).Error; err != nil {
		return nil, err
	}

	if role.Path == "" {
		return []models.Role{}, nil
	}

	// Parse ancestor IDs from path
	ancestorIDs := strings.Split(strings.Trim(role.Path, "/"), "/")
	if len(ancestorIDs) == 1 && ancestorIDs[0] == "" {
		return []models.Role{}, nil
	}

	var ancestors []models.Role
	err := db.Where("id IN ?", ancestorIDs).Order("level ASC").Find(&ancestors).Error
	return ancestors, err
}

// GetDescendants gets all descendant roles
func (r *RoleRepository) GetDescendants(roleID string) ([]models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var descendants []models.Role
	err := db.Where("path LIKE ?", "%"+roleID+"%").Order("level ASC, name ASC").Find(&descendants).Error
	return descendants, err
}

// UpdateHierarchyPath updates the hierarchy path for a role
func (r *RoleRepository) UpdateHierarchyPath(roleID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		return r.updateHierarchyPathInTx(tx, roleID)
	})
}

// updateHierarchyPathInTx updates hierarchy path within a transaction
func (r *RoleRepository) updateHierarchyPathInTx(tx *gorm.DB, roleID string) error {
	// Get the role
	var role models.Role
	if err := tx.Where("id = ?", roleID).First(&role).Error; err != nil {
		return err
	}

	var newPath string
	var newLevel int

	if role.ParentID == nil {
		// Root role
		newPath = ""
		newLevel = 0
	} else {
		// Get parent role
		var parent models.Role
		if err := tx.Where("id = ?", *role.ParentID).First(&parent).Error; err != nil {
			return err
		}

		// Build new path
		if parent.Path == "" {
			newPath = *role.ParentID
		} else {
			newPath = parent.Path + "/" + *role.ParentID
		}
		newLevel = parent.Level + 1
	}

	// Update this role
	if err := tx.Model(&role).Updates(map[string]interface{}{
		"path":  newPath,
		"level": newLevel,
	}).Error; err != nil {
		return err
	}

	// Update all descendants recursively
	var children []models.Role
	if err := tx.Where("parent_id = ?", roleID).Find(&children).Error; err != nil {
		return err
	}

	for _, child := range children {
		if err := r.updateHierarchyPathInTx(tx, child.ID); err != nil {
			return err
		}
	}

	return nil
}

// GetRoleHierarchy gets the complete role hierarchy starting from a root role
func (r *RoleRepository) GetRoleHierarchy(rootRoleID string) (*models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var role models.Role
	err := db.Preload("Children").Preload("Permissions").Where("id = ?", rootRoleID).First(&role).Error
	if err != nil {
		return nil, err
	}

	return &role, nil
}

// FindRolesWithPermission finds all roles that have a specific permission
func (r *RoleRepository) FindRolesWithPermission(permissionName, guardName string) ([]models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var roles []models.Role
	err := db.Joins("JOIN role_permissions ON roles.id = role_permissions.role_id").
		Joins("JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("permissions.name = ? AND roles.guard_name = ?", permissionName, guardName).
		Find(&roles).Error

	return roles, err
}

// FindOrCreateRole finds an existing role or creates a new one
func (r *RoleRepository) FindOrCreateRole(name, guardName string) (*models.Role, error) {
	// Try to find existing role
	role, err := r.FindByName(name, guardName)
	if err == nil {
		return role, nil
	}

	if err != gorm.ErrRecordNotFound {
		return nil, err
	}

	// Create new role
	role = &models.Role{
		Name:      name,
		GuardName: guardName,
	}

	if err := r.CreateRole(role); err != nil {
		return nil, err
	}

	return role, nil
}

// DuplicateRole creates a copy of an existing role
func (r *RoleRepository) DuplicateRole(sourceRoleID, newName string, createdBy string) (*models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var newRole *models.Role
	err := db.Transaction(func(tx *gorm.DB) error {
		// Get source role with permissions
		var sourceRole models.Role
		if err := tx.Preload("Permissions").Where("id = ?", sourceRoleID).First(&sourceRole).Error; err != nil {
			return err
		}

		// Create new role
		newRole = &models.Role{
			Name:        newName,
			GuardName:   sourceRole.GuardName,
			Description: sourceRole.Description,
		}
		newRole.CreatedBy = createdBy
		newRole.UpdatedBy = createdBy

		if err := tx.Create(newRole).Error; err != nil {
			return err
		}

		// Copy permissions
		for _, permission := range sourceRole.Permissions {
			rolePermission := models.RolePermission{
				RoleID:       newRole.ID,
				PermissionID: permission.ID,
			}
			if err := tx.Create(&rolePermission).Error; err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return newRole, nil
}

// GetRoleStats gets statistics for a role
func (r *RoleRepository) GetRoleStats(roleID string) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	stats := make(map[string]interface{})

	// Count users with this role
	var userCount int64
	if err := db.Table("user_roles").Where("role_id = ?", roleID).Count(&userCount).Error; err != nil {
		return nil, err
	}
	stats["user_count"] = userCount

	// Count permissions
	var permissionCount int64
	if err := db.Table("role_permissions").Where("role_id = ?", roleID).Count(&permissionCount).Error; err != nil {
		return nil, err
	}
	stats["permission_count"] = permissionCount

	// Count children
	var childrenCount int64
	if err := db.Table("roles").Where("parent_id = ?", roleID).Count(&childrenCount).Error; err != nil {
		return nil, err
	}
	stats["children_count"] = childrenCount

	return stats, nil
}
