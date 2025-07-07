package repositories

import (
	"fmt"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// PermissionRepositoryInterface defines the interface for permission repository
type PermissionRepositoryInterface interface {
	// Basic CRUD operations
	Create(permission *models.Permission) error
	FindByID(id string) (*models.Permission, error)
	FindByName(name, guardName string) (*models.Permission, error)
	Update(permission *models.Permission) error
	Delete(id string) error
	GetAll(guardName string) ([]models.Permission, error)
	GetAllWithPagination(guardName string, page, limit int) ([]models.Permission, int64, error)

	// Permission assignment operations
	AssignToUser(userID, permissionID string, teamID ...string) error
	RemoveFromUser(userID, permissionID string, teamID ...string) error
	AssignToRole(roleID, permissionID string) error
	RemoveFromRole(roleID, permissionID string) error

	// User permission queries
	GetUserPermissions(userID string, teamID ...string) ([]models.Permission, error)
	GetUserDirectPermissions(userID string, teamID ...string) ([]models.Permission, error)
	GetUserPermissionsViaRoles(userID string, teamID ...string) ([]models.Permission, error)
	HasUserPermission(userID, permissionName string, teamID ...string) (bool, error)

	// Role permission queries
	GetRolePermissions(roleID string) ([]models.Permission, error)
	GetRolesWithPermission(permissionName, guardName string) ([]models.Role, error)
	HasRolePermission(roleID, permissionName string) (bool, error)

	// User queries
	GetUsersWithPermission(permissionName, guardName string) ([]models.User, error)
	GetUsersWithDirectPermission(permissionName, guardName string) ([]models.User, error)
	GetUsersWithPermissionViaRole(permissionName, guardName string) ([]models.User, error)

	// Bulk operations
	SyncUserPermissions(userID string, permissionIDs []string, teamID ...string) error
	SyncRolePermissions(roleID string, permissionIDs []string) error
	BulkAssignToUsers(userIDs []string, permissionIDs []string, teamID ...string) error
	BulkRemoveFromUsers(userIDs []string, permissionIDs []string, teamID ...string) error

	// Advanced queries
	FindByPattern(pattern, guardName string) ([]models.Permission, error)
	GetPermissionGroups(guardName string) (map[string][]models.Permission, error)
	GetPermissionStats(guardName string) (map[string]interface{}, error)
	GetUnusedPermissions(guardName string) ([]models.Permission, error)
	GetMostUsedPermissions(guardName string, limit int) ([]models.Permission, error)

	// Search and filter
	Search(query, guardName string, page, limit int) ([]models.Permission, int64, error)
	FilterByGuard(guardName string) ([]models.Permission, error)
	FilterByRole(roleID string) ([]models.Permission, error)
	FilterByUser(userID string) ([]models.Permission, error)

	// Utility methods
	Exists(name, guardName string) (bool, error)
	ExistsByID(id string) (bool, error)
	Count(guardName string) (int64, error)
	CountByGuard() (map[string]int64, error)
	Duplicate(permissionID, newName string) (*models.Permission, error)
}

// PermissionRepository implements the permission repository interface
type PermissionRepository struct {
	*BaseRepository
	db *database.Database
}

// NewPermissionRepository creates a new permission repository
func NewPermissionRepository(db *database.Database) PermissionRepositoryInterface {
	return &PermissionRepository{
		BaseRepository: NewBaseRepository(db),
		db:             db,
	}
}

// ============================================================================
// BASIC CRUD OPERATIONS
// ============================================================================

// Create creates a new permission
func (r *PermissionRepository) Create(permission *models.Permission) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Generate ULID if not provided
	if permission.ID == "" {
		permission.ID = ulid.Make().String()
	}

	// Set timestamps
	now := time.Now()
	permission.CreatedAt = now
	permission.UpdatedAt = now

	return db.Create(permission).Error
}

// FindByID finds a permission by ID
func (r *PermissionRepository) FindByID(id string) (*models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permission models.Permission
	err := db.Where("id = ?", id).First(&permission).Error
	if err != nil {
		return nil, err
	}

	return &permission, nil
}

// FindByName finds a permission by name and guard
func (r *PermissionRepository) FindByName(name, guardName string) (*models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permission models.Permission
	err := db.Where("name = ? AND guard_name = ?", name, guardName).First(&permission).Error
	if err != nil {
		return nil, err
	}

	return &permission, nil
}

// Update updates a permission
func (r *PermissionRepository) Update(permission *models.Permission) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	permission.UpdatedAt = time.Now()
	return db.Save(permission).Error
}

// Delete deletes a permission by ID
func (r *PermissionRepository) Delete(id string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Remove from all roles
		if err := tx.Where("permission_id = ?", id).Delete(&models.RolePermission{}).Error; err != nil {
			return err
		}

		// Remove from all users
		if err := tx.Where("permission_id = ?", id).Delete(&models.UserPermission{}).Error; err != nil {
			return err
		}

		// Delete the permission
		return tx.Delete(&models.Permission{}, "id = ?", id).Error
	})
}

// GetAll retrieves all permissions for a guard
func (r *PermissionRepository) GetAll(guardName string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	query := db.Order("name ASC")

	if guardName != "" {
		query = query.Where("guard_name = ?", guardName)
	}

	err := query.Find(&permissions).Error
	return permissions, err
}

// GetAllWithPagination retrieves permissions with pagination
func (r *PermissionRepository) GetAllWithPagination(guardName string, page, limit int) ([]models.Permission, int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, 0, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	var total int64

	query := db.Model(&models.Permission{})
	if guardName != "" {
		query = query.Where("guard_name = ?", guardName)
	}

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (page - 1) * limit
	err := query.Order("name ASC").Offset(offset).Limit(limit).Find(&permissions).Error

	return permissions, total, err
}

// ============================================================================
// PERMISSION ASSIGNMENT OPERATIONS
// ============================================================================

// AssignToUser assigns a permission to a user
func (r *PermissionRepository) AssignToUser(userID, permissionID string, teamID ...string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Check if assignment already exists
	var count int64
	query := db.Model(&models.UserPermission{}).Where("user_id = ? AND permission_id = ?", userID, permissionID)

	if len(teamID) > 0 && teamID[0] != "" {
		query = query.Where("team_id = ?", teamID[0])
	}

	if err := query.Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("permission already assigned to user")
	}

	// Create assignment
	userPermission := models.UserPermission{
		UserID:       userID,
		PermissionID: permissionID,
	}

	if len(teamID) > 0 && teamID[0] != "" {
		userPermission.TeamID = &teamID[0]
	}

	return db.Create(&userPermission).Error
}

// RemoveFromUser removes a permission from a user
func (r *PermissionRepository) RemoveFromUser(userID, permissionID string, teamID ...string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Where("user_id = ? AND permission_id = ?", userID, permissionID)

	if len(teamID) > 0 && teamID[0] != "" {
		query = query.Where("team_id = ?", teamID[0])
	}

	return query.Delete(&models.UserPermission{}).Error
}

// AssignToRole assigns a permission to a role
func (r *PermissionRepository) AssignToRole(roleID, permissionID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Check if assignment already exists
	var count int64
	if err := db.Model(&models.RolePermission{}).Where("role_id = ? AND permission_id = ?", roleID, permissionID).Count(&count).Error; err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("permission already assigned to role")
	}

	// Create assignment
	rolePermission := models.RolePermission{
		RoleID:       roleID,
		PermissionID: permissionID,
	}

	return db.Create(&rolePermission).Error
}

// RemoveFromRole removes a permission from a role
func (r *PermissionRepository) RemoveFromRole(roleID, permissionID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where("role_id = ? AND permission_id = ?", roleID, permissionID).Delete(&models.RolePermission{}).Error
}

// ============================================================================
// USER PERMISSION QUERIES
// ============================================================================

// GetUserPermissions gets all permissions for a user (direct + via roles)
func (r *PermissionRepository) GetUserPermissions(userID string, teamID ...string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission

	// Use a simpler approach with a single query using UNION
	query := `
		SELECT DISTINCT p.* FROM permissions p
		JOIN user_permissions up ON p.id = up.permission_id
		WHERE up.user_id = ?
	`
	args := []interface{}{userID}

	if len(teamID) > 0 && teamID[0] != "" {
		query += " AND up.team_id = ?"
		args = append(args, teamID[0])
	}

	query += `
		UNION
		SELECT DISTINCT p.* FROM permissions p
		JOIN role_permissions rp ON p.id = rp.permission_id
		JOIN user_roles ur ON rp.role_id = ur.role_id
		WHERE ur.user_id = ?
	`
	args = append(args, userID)

	if len(teamID) > 0 && teamID[0] != "" {
		query += " AND ur.team_id = ?"
		args = append(args, teamID[0])
	}

	query += " ORDER BY name ASC"

	err := db.Raw(query, args...).Scan(&permissions).Error
	return permissions, err
}

// GetUserDirectPermissions gets only direct permissions for a user
func (r *PermissionRepository) GetUserDirectPermissions(userID string, teamID ...string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	query := db.Table("permissions").
		Joins("JOIN user_permissions ON permissions.id = user_permissions.permission_id").
		Where("user_permissions.user_id = ?", userID)

	if len(teamID) > 0 && teamID[0] != "" {
		query = query.Where("user_permissions.team_id = ?", teamID[0])
	}

	err := query.Find(&permissions).Error
	return permissions, err
}

// GetUserPermissionsViaRoles gets permissions for a user via roles
func (r *PermissionRepository) GetUserPermissionsViaRoles(userID string, teamID ...string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	query := db.Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID)

	if len(teamID) > 0 && teamID[0] != "" {
		query = query.Where("user_roles.team_id = ?", teamID[0])
	}

	err := query.Find(&permissions).Error
	return permissions, err
}

// HasUserPermission checks if a user has a specific permission
func (r *PermissionRepository) HasUserPermission(userID, permissionName string, teamID ...string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64

	// Check direct permissions
	directQuery := db.Table("user_permissions").
		Joins("JOIN permissions ON user_permissions.permission_id = permissions.id").
		Where("user_permissions.user_id = ? AND permissions.name = ?", userID, permissionName)

	if len(teamID) > 0 && teamID[0] != "" {
		directQuery = directQuery.Where("user_permissions.team_id = ?", teamID[0])
	}

	if err := directQuery.Count(&count).Error; err != nil {
		return false, err
	}

	if count > 0 {
		return true, nil
	}

	// Check permissions via roles
	roleQuery := db.Table("user_roles").
		Joins("JOIN role_permissions ON user_roles.role_id = role_permissions.role_id").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("user_roles.user_id = ? AND permissions.name = ?", userID, permissionName)

	if len(teamID) > 0 && teamID[0] != "" {
		roleQuery = roleQuery.Where("user_roles.team_id = ?", teamID[0])
	}

	if err := roleQuery.Count(&count).Error; err != nil {
		return false, err
	}

	return count > 0, nil
}

// ============================================================================
// ROLE PERMISSION QUERIES
// ============================================================================

// GetRolePermissions gets all permissions for a role
func (r *PermissionRepository) GetRolePermissions(roleID string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	err := db.Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Where("role_permissions.role_id = ?", roleID).
		Find(&permissions).Error

	return permissions, err
}

// GetRolesWithPermission gets all roles that have a specific permission
func (r *PermissionRepository) GetRolesWithPermission(permissionName, guardName string) ([]models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var roles []models.Role
	query := db.Table("roles").
		Joins("JOIN role_permissions ON roles.id = role_permissions.role_id").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("permissions.name = ?", permissionName)

	if guardName != "" {
		query = query.Where("roles.guard_name = ?", guardName)
	}

	err := query.Find(&roles).Error
	return roles, err
}

// HasRolePermission checks if a role has a specific permission
func (r *PermissionRepository) HasRolePermission(roleID, permissionName string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Table("role_permissions").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("role_permissions.role_id = ? AND permissions.name = ?", roleID, permissionName).
		Count(&count).Error

	return count > 0, err
}

// ============================================================================
// USER QUERIES
// ============================================================================

// GetUsersWithPermission gets all users that have a specific permission (direct + via roles)
func (r *PermissionRepository) GetUsersWithPermission(permissionName, guardName string) ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User

	// Use a simpler approach with a single query using UNION
	query := `
		SELECT DISTINCT u.* FROM users u
		JOIN user_permissions up ON u.id = up.user_id
		JOIN permissions p ON up.permission_id = p.id
		WHERE p.name = ?
	`
	args := []interface{}{permissionName}

	if guardName != "" {
		query += " AND p.guard_name = ?"
		args = append(args, guardName)
	}

	query += `
		UNION
		SELECT DISTINCT u.* FROM users u
		JOIN user_roles ur ON u.id = ur.user_id
		JOIN role_permissions rp ON ur.role_id = rp.role_id
		JOIN permissions p ON rp.permission_id = p.id
		WHERE p.name = ?
	`
	args = append(args, permissionName)

	if guardName != "" {
		query += " AND p.guard_name = ?"
		args = append(args, guardName)
	}

	query += " ORDER BY name ASC"

	err := db.Raw(query, args...).Scan(&users).Error
	return users, err
}

// GetUsersWithDirectPermission gets users with direct permission assignment
func (r *PermissionRepository) GetUsersWithDirectPermission(permissionName, guardName string) ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	query := db.Table("users").
		Joins("JOIN user_permissions ON users.id = user_permissions.user_id").
		Joins("JOIN permissions ON user_permissions.permission_id = permissions.id").
		Where("permissions.name = ?", permissionName)

	if guardName != "" {
		query = query.Where("permissions.guard_name = ?", guardName)
	}

	err := query.Find(&users).Error
	return users, err
}

// GetUsersWithPermissionViaRole gets users with permission via roles
func (r *PermissionRepository) GetUsersWithPermissionViaRole(permissionName, guardName string) ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	query := db.Table("users").
		Joins("JOIN user_roles ON users.id = user_roles.user_id").
		Joins("JOIN role_permissions ON user_roles.role_id = role_permissions.role_id").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("permissions.name = ?", permissionName)

	if guardName != "" {
		query = query.Where("permissions.guard_name = ?", guardName)
	}

	err := query.Find(&users).Error
	return users, err
}

// ============================================================================
// BULK OPERATIONS
// ============================================================================

// SyncUserPermissions syncs user permissions (removes old, adds new)
func (r *PermissionRepository) SyncUserPermissions(userID string, permissionIDs []string, teamID ...string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Remove existing permissions
		query := tx.Where("user_id = ?", userID)
		if len(teamID) > 0 && teamID[0] != "" {
			query = query.Where("team_id = ?", teamID[0])
		}

		if err := query.Delete(&models.UserPermission{}).Error; err != nil {
			return err
		}

		// Add new permissions
		for _, permissionID := range permissionIDs {
			userPermission := models.UserPermission{
				UserID:       userID,
				PermissionID: permissionID,
			}

			if len(teamID) > 0 && teamID[0] != "" {
				userPermission.TeamID = &teamID[0]
			}

			if err := tx.Create(&userPermission).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// SyncRolePermissions syncs role permissions (removes old, adds new)
func (r *PermissionRepository) SyncRolePermissions(roleID string, permissionIDs []string) error {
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

// BulkAssignToUsers assigns permissions to multiple users
func (r *PermissionRepository) BulkAssignToUsers(userIDs []string, permissionIDs []string, teamID ...string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		for _, userID := range userIDs {
			for _, permissionID := range permissionIDs {
				// Check if already exists
				var count int64
				query := tx.Model(&models.UserPermission{}).Where("user_id = ? AND permission_id = ?", userID, permissionID)

				if len(teamID) > 0 && teamID[0] != "" {
					query = query.Where("team_id = ?", teamID[0])
				}

				if err := query.Count(&count).Error; err != nil {
					return err
				}

				if count == 0 {
					userPermission := models.UserPermission{
						UserID:       userID,
						PermissionID: permissionID,
					}

					if len(teamID) > 0 && teamID[0] != "" {
						userPermission.TeamID = &teamID[0]
					}

					if err := tx.Create(&userPermission).Error; err != nil {
						return err
					}
				}
			}
		}
		return nil
	})
}

// BulkRemoveFromUsers removes permissions from multiple users
func (r *PermissionRepository) BulkRemoveFromUsers(userIDs []string, permissionIDs []string, teamID ...string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	query := db.Where("user_id IN ? AND permission_id IN ?", userIDs, permissionIDs)

	if len(teamID) > 0 && teamID[0] != "" {
		query = query.Where("team_id = ?", teamID[0])
	}

	return query.Delete(&models.UserPermission{}).Error
}

// ============================================================================
// ADVANCED QUERIES
// ============================================================================

// FindByPattern finds permissions matching a pattern
func (r *PermissionRepository) FindByPattern(pattern, guardName string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	query := db.Where("name LIKE ?", "%"+pattern+"%")

	if guardName != "" {
		query = query.Where("guard_name = ?", guardName)
	}

	err := query.Order("name ASC").Find(&permissions).Error
	return permissions, err
}

// GetPermissionGroups groups permissions by their prefix (e.g., "users", "roles")
func (r *PermissionRepository) GetPermissionGroups(guardName string) (map[string][]models.Permission, error) {
	permissions, err := r.GetAll(guardName)
	if err != nil {
		return nil, err
	}

	groups := make(map[string][]models.Permission)
	for _, permission := range permissions {
		// Extract group from permission name (e.g., "users.create" -> "users")
		group := "other"
		if len(permission.Name) > 0 {
			parts := strings.Split(permission.Name, ".")
			if len(parts) > 1 {
				group = parts[0]
			}
		}

		groups[group] = append(groups[group], permission)
	}

	return groups, nil
}

// GetPermissionStats returns statistics about permissions
func (r *PermissionRepository) GetPermissionStats(guardName string) (map[string]interface{}, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	stats := make(map[string]interface{})

	// Total permissions
	var totalCount int64
	query := db.Model(&models.Permission{})
	if guardName != "" {
		query = query.Where("guard_name = ?", guardName)
	}
	query.Count(&totalCount)
	stats["total_permissions"] = totalCount

	// Permissions by guard
	var guardCounts []struct {
		GuardName string `json:"guard_name"`
		Count     int64  `json:"count"`
	}
	db.Model(&models.Permission{}).
		Select("guard_name, COUNT(*) as count").
		Group("guard_name").
		Scan(&guardCounts)
	stats["by_guard"] = guardCounts

	// Most assigned permissions
	var mostAssigned []struct {
		PermissionName  string `json:"permission_name"`
		AssignmentCount int64  `json:"assignment_count"`
	}
	db.Table("permissions").
		Select("permissions.name as permission_name, COUNT(role_permissions.permission_id) + COUNT(user_permissions.permission_id) as assignment_count").
		Joins("LEFT JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("LEFT JOIN user_permissions ON permissions.id = user_permissions.permission_id").
		Group("permissions.id, permissions.name").
		Order("assignment_count DESC").
		Limit(10).
		Scan(&mostAssigned)
	stats["most_assigned"] = mostAssigned

	return stats, nil
}

// GetUnusedPermissions returns permissions that are not assigned to any user or role
func (r *PermissionRepository) GetUnusedPermissions(guardName string) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	query := db.Where("id NOT IN (SELECT DISTINCT permission_id FROM role_permissions) AND id NOT IN (SELECT DISTINCT permission_id FROM user_permissions)")

	if guardName != "" {
		query = query.Where("guard_name = ?", guardName)
	}

	err := query.Find(&permissions).Error
	return permissions, err
}

// GetMostUsedPermissions returns the most frequently assigned permissions
func (r *PermissionRepository) GetMostUsedPermissions(guardName string, limit int) ([]models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	query := db.Table("permissions").
		Select("permissions.*, COUNT(role_permissions.permission_id) + COUNT(user_permissions.permission_id) as usage_count").
		Joins("LEFT JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("LEFT JOIN user_permissions ON permissions.id = user_permissions.permission_id").
		Group("permissions.id").
		Order("usage_count DESC").
		Limit(limit)

	if guardName != "" {
		query = query.Where("permissions.guard_name = ?", guardName)
	}

	err := query.Scan(&permissions).Error
	return permissions, err
}

// ============================================================================
// SEARCH AND FILTER
// ============================================================================

// Search searches permissions by name or description
func (r *PermissionRepository) Search(query, guardName string, page, limit int) ([]models.Permission, int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, 0, fmt.Errorf("database connection not available")
	}

	var permissions []models.Permission
	var total int64

	dbQuery := db.Model(&models.Permission{}).Where("name ILIKE ? OR description ILIKE ?", "%"+query+"%", "%"+query+"%")

	if guardName != "" {
		dbQuery = dbQuery.Where("guard_name = ?", guardName)
	}

	// Count total
	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated results
	offset := (page - 1) * limit
	err := dbQuery.Order("name ASC").Offset(offset).Limit(limit).Find(&permissions).Error

	return permissions, total, err
}

// FilterByGuard filters permissions by guard name
func (r *PermissionRepository) FilterByGuard(guardName string) ([]models.Permission, error) {
	return r.GetAll(guardName)
}

// FilterByRole filters permissions assigned to a specific role
func (r *PermissionRepository) FilterByRole(roleID string) ([]models.Permission, error) {
	return r.GetRolePermissions(roleID)
}

// FilterByUser filters permissions assigned to a specific user
func (r *PermissionRepository) FilterByUser(userID string) ([]models.Permission, error) {
	return r.GetUserPermissions(userID)
}

// ============================================================================
// UTILITY METHODS
// ============================================================================

// Exists checks if a permission exists by name and guard
func (r *PermissionRepository) Exists(name, guardName string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(&models.Permission{}).Where("name = ? AND guard_name = ?", name, guardName).Count(&count).Error
	return count > 0, err
}

// ExistsByID checks if a permission exists by ID
func (r *PermissionRepository) ExistsByID(id string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Model(&models.Permission{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Count counts permissions for a guard
func (r *PermissionRepository) Count(guardName string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	query := db.Model(&models.Permission{})

	if guardName != "" {
		query = query.Where("guard_name = ?", guardName)
	}

	err := query.Count(&count).Error
	return count, err
}

// CountByGuard counts permissions grouped by guard
func (r *PermissionRepository) CountByGuard() (map[string]int64, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var results []struct {
		GuardName string `json:"guard_name"`
		Count     int64  `json:"count"`
	}

	err := db.Model(&models.Permission{}).
		Select("guard_name, COUNT(*) as count").
		Group("guard_name").
		Scan(&results).Error

	if err != nil {
		return nil, err
	}

	counts := make(map[string]int64)
	for _, result := range results {
		counts[result.GuardName] = result.Count
	}

	return counts, nil
}

// Duplicate creates a copy of a permission with a new name
func (r *PermissionRepository) Duplicate(permissionID, newName string) (*models.Permission, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	// Find original permission
	original, err := r.FindByID(permissionID)
	if err != nil {
		return nil, err
	}

	// Create duplicate
	duplicate := &models.Permission{
		BaseModel: models.BaseModel{
			ID:        ulid.Make().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Name:        newName,
		GuardName:   original.GuardName,
		Description: original.Description,
	}

	if err := db.Create(duplicate).Error; err != nil {
		return nil, err
	}

	return duplicate, nil
}
