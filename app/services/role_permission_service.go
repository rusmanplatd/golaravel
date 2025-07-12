package services

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/models/traits"
	"github.com/rusman-plat-d/golaravel/internal/cache"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// RolePermissionServiceInterface defines the contract for role and permission management
type RolePermissionServiceInterface interface {
	// Role management
	CreateRole(name, guardName, description string) (*models.Role, error)
	UpdateRole(roleID string, name, description string) (*models.Role, error)
	DeleteRole(roleID string) error
	GetRole(roleID string) (*models.Role, error)
	GetRoleByName(name, guardName string) (*models.Role, error)
	GetAllRoles(guardName string) ([]models.Role, error)
	ActivateRole(roleID string) error
	DeactivateRole(roleID string) error

	// Permission management
	CreatePermission(name, guardName, description string) (*models.Permission, error)
	UpdatePermission(permissionID string, name, description string) (*models.Permission, error)
	DeletePermission(permissionID string) error
	GetPermission(permissionID string) (*models.Permission, error)
	GetPermissionByName(name, guardName string) (*models.Permission, error)
	GetAllPermissions(guardName string) ([]models.Permission, error)

	// Role-Permission assignment
	AssignPermissionToRole(roleID, permissionID string) error
	RevokePermissionFromRole(roleID, permissionID string) error
	SyncRolePermissions(roleID string, permissionIDs []string) error

	// User-Role assignment
	AssignRoleToUser(userID, roleID string, teamID ...string) error
	RevokeRoleFromUser(userID, roleID string, teamID ...string) error
	SyncUserRoles(userID string, roleIDs []string, teamID ...string) error

	// User-Permission assignment (direct)
	GivePermissionToUser(userID, permissionID string, teamID ...string) error
	RevokePermissionFromUser(userID, permissionID string, teamID ...string) error
	SyncUserPermissions(userID string, permissionIDs []string, teamID ...string) error

	// Query methods
	GetUserRoles(userID string, teamID ...string) ([]models.Role, error)
	GetUserPermissions(userID string, teamID ...string) ([]models.Permission, error)
	GetUserDirectPermissions(userID string, teamID ...string) ([]models.Permission, error)
	GetUserPermissionsViaRoles(userID string, teamID ...string) ([]models.Permission, error)
	GetRolePermissions(roleID string) ([]models.Permission, error)
	GetUsersWithRole(roleName, guardName string) ([]models.User, error)
	GetUsersWithPermission(permissionName, guardName string) ([]models.User, error)

	// Utility methods
	CreateRoleWithPermissions(name, guardName, description string, permissionNames []string) (*models.Role, error)
	FindOrCreateRole(name, guardName string) (*models.Role, error)
	FindOrCreatePermission(name, guardName string) (*models.Permission, error)
	ValidateRoleName(name string) error
	ValidatePermissionName(name string) error

	// Cache methods
	ClearPermissionCache(userID string) error
	RefreshPermissionCache(userID string) error

	// Hierarchy methods
	SetRoleParent(roleID, parentID string) error
	RemoveRoleParent(roleID string) error
	GetRoleHierarchy(rootRoleID string) (*models.Role, error)
	GetRoleAncestors(roleID string) ([]models.Role, error)
	GetRoleDescendants(roleID string) ([]models.Role, error)
	GetRoleChildren(roleID string) ([]models.Role, error)
	HasPermissionThroughHierarchy(roleID, permissionName string) (bool, error)
	GetAllPermissionsWithHierarchy(roleID string) ([]models.Permission, error)
}

// RolePermissionService implements role and permission management
type RolePermissionService struct {
	*BaseService
	db    *database.Database
	cache cache.PermissionCacheInterface
}

// NewRolePermissionService creates a new role permission service
func NewRolePermissionService(db *database.Database, log logger.Logger, permCache cache.PermissionCacheInterface) RolePermissionServiceInterface {
	return &RolePermissionService{
		BaseService: NewBaseService(db, log),
		db:          db,
		cache:       permCache,
	}
}

// CreateRole creates a new role
func (s *RolePermissionService) CreateRole(name, guardName, description string) (*models.Role, error) {
	if err := s.ValidateRoleName(name); err != nil {
		return nil, err
	}

	if guardName == "" {
		guardName = "web"
	}

	// Check if role already exists
	existing, _ := s.GetRoleByName(name, guardName)
	if existing != nil {
		return nil, fmt.Errorf("role '%s' already exists for guard '%s'", name, guardName)
	}

	role := &models.Role{
		Name:        name,
		GuardName:   guardName,
		Description: description,
	}

	err := s.db.Default().Create(role).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to create role")
	}

	s.LogInfo("Role created successfully", logger.String("name", name), logger.String("guard", guardName))
	return role, nil
}

// UpdateRole updates an existing role
func (s *RolePermissionService) UpdateRole(roleID string, name, description string) (*models.Role, error) {
	if name != "" {
		if err := s.ValidateRoleName(name); err != nil {
			return nil, err
		}
	}

	role, err := s.GetRole(roleID)
	if err != nil {
		return nil, err
	}

	if name != "" {
		role.Name = name
	}
	role.Description = description

	err = s.db.Default().Save(role).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to update role")
	}

	s.LogInfo("Role updated successfully", logger.String("id", roleID))
	return role, nil
}

// DeleteRole deletes a role
func (s *RolePermissionService) DeleteRole(roleID string) error {
	role, err := s.GetRole(roleID)
	if err != nil {
		return err
	}

	// Remove all role-permission associations
	err = s.db.Default().Model(role).Association("Permissions").Clear()
	if err != nil {
		return s.HandleError(err, "failed to clear role permissions")
	}

	// Remove all user-role associations
	err = s.db.Default().Where("role_id = ?", roleID).Delete(&models.UserRole{}).Error
	if err != nil {
		return s.HandleError(err, "failed to clear user roles")
	}

	// Delete the role
	err = s.db.Default().Delete(role).Error
	if err != nil {
		return s.HandleError(err, "failed to delete role")
	}

	s.LogInfo("Role deleted successfully", logger.String("id", roleID))
	return nil
}

// GetRole gets a role by ID
func (s *RolePermissionService) GetRole(roleID string) (*models.Role, error) {
	var role models.Role
	err := s.db.Default().Preload("Permissions").Where("id = ?", roleID).First(&role).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("role not found")
		}
		return nil, s.HandleError(err, "failed to get role")
	}
	return &role, nil
}

// GetRoleByName gets a role by name and guard
func (s *RolePermissionService) GetRoleByName(name, guardName string) (*models.Role, error) {
	if guardName == "" {
		guardName = "web"
	}

	var role models.Role
	err := s.db.Default().Preload("Permissions").Where("name = ? AND guard_name = ?", name, guardName).First(&role).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("role not found")
		}
		return nil, s.HandleError(err, "failed to get role by name")
	}
	return &role, nil
}

// GetAllRoles gets all roles for a guard
func (s *RolePermissionService) GetAllRoles(guardName string) ([]models.Role, error) {
	if guardName == "" {
		guardName = "web"
	}

	var roles []models.Role
	err := s.db.Default().Preload("Permissions").Where("guard_name = ?", guardName).Find(&roles).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get all roles")
	}
	return roles, nil
}

// ActivateRole activates a role
func (s *RolePermissionService) ActivateRole(roleID string) error {
	role, err := s.GetRole(roleID)
	if err != nil {
		return err
	}

	if role.IsActive {
		return fmt.Errorf("role '%s' is already active", role.Name)
	}

	role.IsActive = true
	err = s.db.Default().Save(role).Error
	if err != nil {
		return s.HandleError(err, "failed to activate role")
	}

	s.LogInfo("Role activated successfully", logger.String("id", roleID))
	return nil
}

// DeactivateRole deactivates a role
func (s *RolePermissionService) DeactivateRole(roleID string) error {
	role, err := s.GetRole(roleID)
	if err != nil {
		return err
	}

	if !role.IsActive {
		return fmt.Errorf("role '%s' is already inactive", role.Name)
	}

	role.IsActive = false
	err = s.db.Default().Save(role).Error
	if err != nil {
		return s.HandleError(err, "failed to deactivate role")
	}

	s.LogInfo("Role deactivated successfully", logger.String("id", roleID))
	return nil
}

// CreatePermission creates a new permission
func (s *RolePermissionService) CreatePermission(name, guardName, description string) (*models.Permission, error) {
	if err := s.ValidatePermissionName(name); err != nil {
		return nil, err
	}

	if guardName == "" {
		guardName = "web"
	}

	// Check if permission already exists
	existing, _ := s.GetPermissionByName(name, guardName)
	if existing != nil {
		return nil, fmt.Errorf("permission '%s' already exists for guard '%s'", name, guardName)
	}

	permission := &models.Permission{
		Name:        name,
		GuardName:   guardName,
		Description: description,
	}

	err := s.db.Default().Create(permission).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to create permission")
	}

	s.LogInfo("Permission created successfully", logger.String("name", name), logger.String("guard", guardName))
	return permission, nil
}

// UpdatePermission updates an existing permission
func (s *RolePermissionService) UpdatePermission(permissionID string, name, description string) (*models.Permission, error) {
	if name != "" {
		if err := s.ValidatePermissionName(name); err != nil {
			return nil, err
		}
	}

	permission, err := s.GetPermission(permissionID)
	if err != nil {
		return nil, err
	}

	if name != "" {
		permission.Name = name
	}
	permission.Description = description

	err = s.db.Default().Save(permission).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to update permission")
	}

	s.LogInfo("Permission updated successfully", logger.String("id", permissionID))
	return permission, nil
}

// DeletePermission deletes a permission
func (s *RolePermissionService) DeletePermission(permissionID string) error {
	permission, err := s.GetPermission(permissionID)
	if err != nil {
		return err
	}

	// Remove all role-permission associations
	err = s.db.Default().Where("permission_id = ?", permissionID).Delete(&models.RolePermission{}).Error
	if err != nil {
		return s.HandleError(err, "failed to clear role permissions")
	}

	// Remove all user-permission associations
	err = s.db.Default().Where("permission_id = ?", permissionID).Delete(&models.UserPermission{}).Error
	if err != nil {
		return s.HandleError(err, "failed to clear user permissions")
	}

	// Delete the permission
	err = s.db.Default().Delete(permission).Error
	if err != nil {
		return s.HandleError(err, "failed to delete permission")
	}

	s.LogInfo("Permission deleted successfully", logger.String("id", permissionID))
	return nil
}

// GetPermission gets a permission by ID
func (s *RolePermissionService) GetPermission(permissionID string) (*models.Permission, error) {
	var permission models.Permission
	err := s.db.Default().Where("id = ?", permissionID).First(&permission).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("permission not found")
		}
		return nil, s.HandleError(err, "failed to get permission")
	}
	return &permission, nil
}

// GetPermissionByName gets a permission by name and guard
func (s *RolePermissionService) GetPermissionByName(name, guardName string) (*models.Permission, error) {
	if guardName == "" {
		guardName = "web"
	}

	var permission models.Permission
	err := s.db.Default().Where("name = ? AND guard_name = ?", name, guardName).First(&permission).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("permission not found")
		}
		return nil, s.HandleError(err, "failed to get permission by name")
	}
	return &permission, nil
}

// GetAllPermissions gets all permissions for a guard
func (s *RolePermissionService) GetAllPermissions(guardName string) ([]models.Permission, error) {
	if guardName == "" {
		guardName = "web"
	}

	var permissions []models.Permission
	err := s.db.Default().Where("guard_name = ?", guardName).Find(&permissions).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get all permissions")
	}
	return permissions, nil
}

// AssignPermissionToRole assigns a permission to a role
func (s *RolePermissionService) AssignPermissionToRole(roleID, permissionID string) error {
	role, err := s.GetRole(roleID)
	if err != nil {
		return err
	}

	permission, err := s.GetPermission(permissionID)
	if err != nil {
		return err
	}

	// Check if already assigned
	var count int64
	err = s.db.Default().Model(&models.RolePermission{}).
		Where("role_id = ? AND permission_id = ?", roleID, permissionID).
		Count(&count).Error
	if err != nil {
		return s.HandleError(err, "failed to check existing assignment")
	}

	if count > 0 {
		return fmt.Errorf("permission already assigned to role")
	}

	err = s.db.Default().Model(role).Association("Permissions").Append(permission)
	if err != nil {
		return s.HandleError(err, "failed to assign permission to role")
	}

	s.LogInfo("Permission assigned to role",
		logger.String("role_id", roleID),
		logger.String("permission_id", permissionID))
	return nil
}

// RevokePermissionFromRole revokes a permission from a role
func (s *RolePermissionService) RevokePermissionFromRole(roleID, permissionID string) error {
	err := s.db.Default().Where("role_id = ? AND permission_id = ?", roleID, permissionID).
		Delete(&models.RolePermission{}).Error
	if err != nil {
		return s.HandleError(err, "failed to revoke permission from role")
	}

	s.LogInfo("Permission revoked from role",
		logger.String("role_id", roleID),
		logger.String("permission_id", permissionID))
	return nil
}

// SyncRolePermissions syncs permissions for a role
func (s *RolePermissionService) SyncRolePermissions(roleID string, permissionIDs []string) error {
	role, err := s.GetRole(roleID)
	if err != nil {
		return err
	}

	// Get permissions
	var permissions []models.Permission
	if len(permissionIDs) > 0 {
		err = s.db.Default().Where("id IN ?", permissionIDs).Find(&permissions).Error
		if err != nil {
			return s.HandleError(err, "failed to get permissions")
		}
	}

	// Replace all permissions
	err = s.db.Default().Model(role).Association("Permissions").Replace(permissions)
	if err != nil {
		return s.HandleError(err, "failed to sync role permissions")
	}

	s.LogInfo("Role permissions synced",
		logger.String("role_id", roleID),
		logger.Int("permission_count", len(permissions)))
	return nil
}

// AssignRoleToUser assigns a role to a user
func (s *RolePermissionService) AssignRoleToUser(userID, roleID string, teamID ...string) error {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	// Check if association already exists
	query := s.db.Default().Model(&models.UserRole{}).
		Where("user_id = ? AND role_id = ?", userID, roleID)

	if team != "" {
		query = query.Where("team_id = ?", team)
	} else {
		query = query.Where("team_id IS NULL OR team_id = ''")
	}

	var count int64
	err := query.Count(&count).Error
	if err != nil {
		return s.HandleError(err, "failed to check existing user role")
	}

	if count > 0 {
		return fmt.Errorf("user already has this role")
	}

	// Create the association
	userRole := &models.UserRole{
		UserID: userID,
		RoleID: roleID,
	}

	if team != "" {
		userRole.TeamID = &team
	}

	err = s.db.Default().Create(userRole).Error
	if err != nil {
		return s.HandleError(err, "failed to assign role to user")
	}

	// Clear cache
	if s.cache != nil {
		ctx := context.Background()
		s.cache.ClearUserCache(ctx, userID)
	}

	s.LogInfo("Role assigned successfully to user",
		logger.String("user_id", userID),
		logger.String("role_id", roleID),
		logger.String("team_id", team))

	return nil
}

// RevokeRoleFromUser revokes a role from a user
func (s *RolePermissionService) RevokeRoleFromUser(userID, roleID string, teamID ...string) error {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	query := s.db.Default().Where("user_id = ? AND role_id = ?", userID, roleID)

	if team != "" {
		query = query.Where("team_id = ?", team)
	} else {
		query = query.Where("team_id IS NULL OR team_id = ''")
	}

	err := query.Delete(&models.UserRole{}).Error
	if err != nil {
		return s.HandleError(err, "failed to revoke role from user")
	}

	// Clear cache
	if s.cache != nil {
		ctx := context.Background()
		s.cache.ClearUserCache(ctx, userID)
	}

	s.LogInfo("Role revoked successfully from user",
		logger.String("user_id", userID),
		logger.String("role_id", roleID),
		logger.String("team_id", team))

	return nil
}

// SyncUserRoles syncs roles for a user
func (s *RolePermissionService) SyncUserRoles(userID string, roleIDs []string, teamID ...string) error {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	// Remove existing roles for this team
	query := s.db.Default().Where("user_id = ?", userID)
	if team != "" {
		query = query.Where("team_id = ?", team)
	} else {
		query = query.Where("team_id IS NULL OR team_id = ''")
	}

	err := query.Delete(&models.UserRole{}).Error
	if err != nil {
		return s.HandleError(err, "failed to clear user roles")
	}

	// Add new roles
	for _, roleID := range roleIDs {
		userRole := &models.UserRole{
			UserID: userID,
			RoleID: roleID,
		}
		if team != "" {
			userRole.TeamID = &team
		}

		err = s.db.Default().Create(userRole).Error
		if err != nil {
			return s.HandleError(err, "failed to create user role")
		}
	}

	s.LogInfo("User roles synced",
		logger.String("user_id", userID),
		logger.Int("role_count", len(roleIDs)),
		logger.String("team_id", team))
	return nil
}

// GivePermissionToUser gives a direct permission to a user
func (s *RolePermissionService) GivePermissionToUser(userID, permissionID string, teamID ...string) error {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	// Check if already assigned
	query := s.db.Default().Model(&models.UserPermission{}).
		Where("user_id = ? AND permission_id = ?", userID, permissionID)

	if team != "" {
		query = query.Where("team_id = ?", team)
	} else {
		query = query.Where("team_id IS NULL OR team_id = ''")
	}

	var count int64
	err := query.Count(&count).Error
	if err != nil {
		return s.HandleError(err, "failed to check existing permission assignment")
	}

	if count > 0 {
		return fmt.Errorf("permission already assigned to user")
	}

	userPermission := &models.UserPermission{
		UserID:       userID,
		PermissionID: permissionID,
	}
	if team != "" {
		userPermission.TeamID = &team
	}

	err = s.db.Default().Create(userPermission).Error
	if err != nil {
		return s.HandleError(err, "failed to give permission to user")
	}

	s.LogInfo("Permission given to user",
		logger.String("user_id", userID),
		logger.String("permission_id", permissionID),
		logger.String("team_id", team))
	return nil
}

// RevokePermissionFromUser revokes a direct permission from a user
func (s *RolePermissionService) RevokePermissionFromUser(userID, permissionID string, teamID ...string) error {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	query := s.db.Default().Where("user_id = ? AND permission_id = ?", userID, permissionID)

	if team != "" {
		query = query.Where("team_id = ?", team)
	} else {
		query = query.Where("team_id IS NULL OR team_id = ''")
	}

	err := query.Delete(&models.UserPermission{}).Error
	if err != nil {
		return s.HandleError(err, "failed to revoke permission from user")
	}

	s.LogInfo("Permission revoked from user",
		logger.String("user_id", userID),
		logger.String("permission_id", permissionID),
		logger.String("team_id", team))
	return nil
}

// SyncUserPermissions syncs direct permissions for a user
func (s *RolePermissionService) SyncUserPermissions(userID string, permissionIDs []string, teamID ...string) error {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	// Remove existing permissions for this team
	query := s.db.Default().Where("user_id = ?", userID)
	if team != "" {
		query = query.Where("team_id = ?", team)
	} else {
		query = query.Where("team_id IS NULL OR team_id = ''")
	}

	err := query.Delete(&models.UserPermission{}).Error
	if err != nil {
		return s.HandleError(err, "failed to clear user permissions")
	}

	// Add new permissions
	for _, permissionID := range permissionIDs {
		userPermission := &models.UserPermission{
			UserID:       userID,
			PermissionID: permissionID,
		}
		if team != "" {
			userPermission.TeamID = &team
		}

		err = s.db.Default().Create(userPermission).Error
		if err != nil {
			return s.HandleError(err, "failed to create user permission")
		}
	}

	s.LogInfo("User permissions synced",
		logger.String("user_id", userID),
		logger.Int("permission_count", len(permissionIDs)),
		logger.String("team_id", team))
	return nil
}

// GetUserRoles gets all roles for a user
func (s *RolePermissionService) GetUserRoles(userID string, teamID ...string) ([]models.Role, error) {
	ctx := context.Background()

	// Try to get from cache first
	if s.cache != nil {
		if cachedRoles, err := s.cache.GetUserRoles(ctx, userID, teamID...); err == nil && cachedRoles != nil {
			return cachedRoles, nil
		}
	}

	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	query := s.db.Default().Table("roles").
		Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID)

	if team != "" {
		query = query.Where("user_roles.team_id = ?", team)
	} else {
		query = query.Where("user_roles.team_id IS NULL OR user_roles.team_id = ''")
	}

	var roles []models.Role
	err := query.Preload("Permissions").Find(&roles).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get user roles")
	}

	// Cache the result
	if s.cache != nil {
		s.cache.SetUserRoles(ctx, userID, roles, teamID...)
	}

	return roles, nil
}

// GetUserPermissions gets all permissions for a user (direct + via roles)
func (s *RolePermissionService) GetUserPermissions(userID string, teamID ...string) ([]models.Permission, error) {
	ctx := context.Background()

	// Try to get from cache first
	if s.cache != nil {
		if cachedPermissions, err := s.cache.GetUserPermissions(ctx, userID, teamID...); err == nil && cachedPermissions != nil {
			return cachedPermissions, nil
		}
	}

	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	permissionMap := make(map[string]models.Permission)

	// Get direct permissions
	directQuery := s.db.Default().Table("permissions").
		Joins("JOIN user_permissions ON permissions.id = user_permissions.permission_id").
		Where("user_permissions.user_id = ?", userID)

	if team != "" {
		directQuery = directQuery.Where("user_permissions.team_id = ?", team)
	} else {
		directQuery = directQuery.Where("user_permissions.team_id IS NULL OR user_permissions.team_id = ''")
	}

	var directPermissions []models.Permission
	if err := directQuery.Find(&directPermissions).Error; err != nil {
		return nil, s.HandleError(err, "failed to get user direct permissions")
	}

	for _, permission := range directPermissions {
		permissionMap[permission.Name] = permission
	}

	// Get permissions via roles
	roleQuery := s.db.Default().Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID)

	if team != "" {
		roleQuery = roleQuery.Where("user_roles.team_id = ?", team)
	} else {
		roleQuery = roleQuery.Where("user_roles.team_id IS NULL OR user_roles.team_id = ''")
	}

	var rolePermissions []models.Permission
	if err := roleQuery.Distinct().Find(&rolePermissions).Error; err != nil {
		return nil, s.HandleError(err, "failed to get user permissions via roles")
	}

	for _, permission := range rolePermissions {
		permissionMap[permission.Name] = permission
	}

	// Convert map to slice
	permissions := make([]models.Permission, 0, len(permissionMap))
	for _, permission := range permissionMap {
		permissions = append(permissions, permission)
	}

	// Cache the result
	if s.cache != nil {
		s.cache.SetUserPermissions(ctx, userID, permissions, teamID...)
	}

	return permissions, nil
}

// GetUserDirectPermissions gets direct permissions for a user
func (s *RolePermissionService) GetUserDirectPermissions(userID string, teamID ...string) ([]models.Permission, error) {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	query := s.db.Default().Table("permissions").
		Joins("JOIN user_permissions ON permissions.id = user_permissions.permission_id").
		Where("user_permissions.user_id = ?", userID)

	if team != "" {
		query = query.Where("user_permissions.team_id = ?", team)
	} else {
		query = query.Where("user_permissions.team_id IS NULL OR user_permissions.team_id = ''")
	}

	var permissions []models.Permission
	err := query.Find(&permissions).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get user direct permissions")
	}

	return permissions, nil
}

// GetUserPermissionsViaRoles gets permissions via roles for a user
func (s *RolePermissionService) GetUserPermissionsViaRoles(userID string, teamID ...string) ([]models.Permission, error) {
	var team string
	if len(teamID) > 0 {
		team = teamID[0]
	}

	query := s.db.Default().Table("permissions").
		Joins("JOIN role_permissions ON permissions.id = role_permissions.permission_id").
		Joins("JOIN user_roles ON role_permissions.role_id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID)

	if team != "" {
		query = query.Where("user_roles.team_id = ?", team)
	} else {
		query = query.Where("user_roles.team_id IS NULL OR user_roles.team_id = ''")
	}

	var permissions []models.Permission
	err := query.Distinct().Find(&permissions).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get user permissions via roles")
	}

	return permissions, nil
}

// GetRolePermissions gets all permissions for a role
func (s *RolePermissionService) GetRolePermissions(roleID string) ([]models.Permission, error) {
	role, err := s.GetRole(roleID)
	if err != nil {
		return nil, err
	}

	return role.Permissions, nil
}

// GetUsersWithRole gets all users with a specific role
func (s *RolePermissionService) GetUsersWithRole(roleName, guardName string) ([]models.User, error) {
	if guardName == "" {
		guardName = "web"
	}

	var users []models.User
	err := s.db.Default().Table("users").
		Joins("JOIN user_roles ON users.id = user_roles.user_id").
		Joins("JOIN roles ON user_roles.role_id = roles.id").
		Where("roles.name = ? AND roles.guard_name = ?", roleName, guardName).
		Find(&users).Error

	if err != nil {
		return nil, s.HandleError(err, "failed to get users with role")
	}

	return users, nil
}

// GetUsersWithPermission gets all users with a specific permission
func (s *RolePermissionService) GetUsersWithPermission(permissionName, guardName string) ([]models.User, error) {
	if guardName == "" {
		guardName = "web"
	}

	userMap := make(map[string]models.User)

	// Get users with direct permission
	var directUsers []models.User
	err := s.db.Default().Table("users").
		Joins("JOIN user_permissions ON users.id = user_permissions.user_id").
		Joins("JOIN permissions ON user_permissions.permission_id = permissions.id").
		Where("permissions.name = ? AND permissions.guard_name = ?", permissionName, guardName).
		Find(&directUsers).Error

	if err != nil {
		return nil, s.HandleError(err, "failed to get users with direct permission")
	}

	for _, user := range directUsers {
		userMap[user.ID] = user
	}

	// Get users with permission via roles
	var roleUsers []models.User
	err = s.db.Default().Table("users").
		Joins("JOIN user_roles ON users.id = user_roles.user_id").
		Joins("JOIN role_permissions ON user_roles.role_id = role_permissions.role_id").
		Joins("JOIN permissions ON role_permissions.permission_id = permissions.id").
		Where("permissions.name = ? AND permissions.guard_name = ?", permissionName, guardName).
		Find(&roleUsers).Error

	if err != nil {
		return nil, s.HandleError(err, "failed to get users with permission via roles")
	}

	for _, user := range roleUsers {
		userMap[user.ID] = user
	}

	// Convert map to slice
	users := make([]models.User, 0, len(userMap))
	for _, user := range userMap {
		users = append(users, user)
	}

	return users, nil
}

// CreateRoleWithPermissions creates a role with specified permissions
func (s *RolePermissionService) CreateRoleWithPermissions(name, guardName, description string, permissionNames []string) (*models.Role, error) {
	role, err := s.CreateRole(name, guardName, description)
	if err != nil {
		return nil, err
	}

	// Get permissions by names
	var permissions []models.Permission
	if len(permissionNames) > 0 {
		err = s.db.Default().Where("name IN ? AND guard_name = ?", permissionNames, guardName).Find(&permissions).Error
		if err != nil {
			return nil, s.HandleError(err, "failed to get permissions")
		}

		// Assign permissions to role
		for _, permission := range permissions {
			err = s.AssignPermissionToRole(role.ID, permission.ID)
			if err != nil {
				s.LogError("Failed to assign permission to role",
					logger.ErrorField(err),
					logger.String("role_id", role.ID),
					logger.String("permission_id", permission.ID))
			}
		}
	}

	return role, nil
}

// FindOrCreateRole finds or creates a role
func (s *RolePermissionService) FindOrCreateRole(name, guardName string) (*models.Role, error) {
	if guardName == "" {
		guardName = "web"
	}

	role, err := s.GetRoleByName(name, guardName)
	if err == nil {
		return role, nil
	}

	return s.CreateRole(name, guardName, "")
}

// FindOrCreatePermission finds or creates a permission
func (s *RolePermissionService) FindOrCreatePermission(name, guardName string) (*models.Permission, error) {
	if guardName == "" {
		guardName = "web"
	}

	permission, err := s.GetPermissionByName(name, guardName)
	if err == nil {
		return permission, nil
	}

	return s.CreatePermission(name, guardName, "")
}

// ValidateRoleName validates a role name
func (s *RolePermissionService) ValidateRoleName(name string) error {
	if !traits.ValidateRoleName(name) {
		return fmt.Errorf("invalid role name: %s", name)
	}
	return nil
}

// ValidatePermissionName validates a permission name
func (s *RolePermissionService) ValidatePermissionName(name string) error {
	if !traits.ValidatePermissionName(name) {
		return fmt.Errorf("invalid permission name: %s", name)
	}
	return nil
}

// ClearPermissionCache clears permission cache for a user
func (s *RolePermissionService) ClearPermissionCache(userID string) error {
	ctx := context.Background()
	if s.cache != nil {
		return s.cache.ClearUserCache(ctx, userID)
	}
	s.LogInfo("Permission cache cleared", logger.String("user_id", userID))
	return nil
}

// RefreshPermissionCache refreshes permission cache for a user
func (s *RolePermissionService) RefreshPermissionCache(userID string) error {
	ctx := context.Background()
	if s.cache != nil {
		// Clear existing cache
		if err := s.cache.ClearUserCache(ctx, userID); err != nil {
			s.LogError("Failed to clear user cache", logger.ErrorField(err), logger.String("user_id", userID))
		}

		// Preload user data into cache
		if roles, err := s.GetUserRoles(userID); err == nil {
			s.cache.SetUserRoles(ctx, userID, roles)
		}

		if permissions, err := s.GetUserPermissions(userID); err == nil {
			s.cache.SetUserPermissions(ctx, userID, permissions)
		}
	}
	s.LogInfo("Permission cache refreshed", logger.String("user_id", userID))
	return nil
}

// Hierarchy methods implementation

// SetRoleParent sets a parent role for a role
func (s *RolePermissionService) SetRoleParent(roleID, parentID string) error {
	// Get the role and parent
	role, err := s.GetRole(roleID)
	if err != nil {
		return err
	}

	parent, err := s.GetRole(parentID)
	if err != nil {
		return err
	}

	// Check for circular reference
	if parent.IsDescendantOf(role) {
		return fmt.Errorf("circular reference detected: parent role cannot be a descendant of child role")
	}

	// Update role hierarchy
	role.ParentID = &parentID
	role.UpdatePath(parent.Path)

	// Save the role
	err = s.db.Default().Save(role).Error
	if err != nil {
		return s.HandleError(err, "failed to set role parent")
	}

	// Update all descendants
	if err := s.updateDescendantPaths(roleID); err != nil {
		return s.HandleError(err, "failed to update descendant paths")
	}

	s.LogInfo("Role parent set successfully", logger.String("role_id", roleID), logger.String("parent_id", parentID))
	return nil
}

// RemoveRoleParent removes the parent from a role
func (s *RolePermissionService) RemoveRoleParent(roleID string) error {
	role, err := s.GetRole(roleID)
	if err != nil {
		return err
	}

	role.ParentID = nil
	role.UpdatePath("")

	err = s.db.Default().Save(role).Error
	if err != nil {
		return s.HandleError(err, "failed to remove role parent")
	}

	// Update all descendants
	if err := s.updateDescendantPaths(roleID); err != nil {
		return s.HandleError(err, "failed to update descendant paths")
	}

	s.LogInfo("Role parent removed successfully", logger.String("role_id", roleID))
	return nil
}

// GetRoleHierarchy gets the complete hierarchy tree starting from a root role
func (s *RolePermissionService) GetRoleHierarchy(rootRoleID string) (*models.Role, error) {
	var role models.Role
	err := s.db.Default().Preload("Children").Preload("Permissions").Where("id = ?", rootRoleID).First(&role).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("role not found")
		}
		return nil, s.HandleError(err, "failed to get role hierarchy")
	}

	// Recursively load children
	if err := s.loadRoleChildren(&role); err != nil {
		return nil, err
	}

	return &role, nil
}

// GetRoleAncestors gets all ancestor roles for a role
func (s *RolePermissionService) GetRoleAncestors(roleID string) ([]models.Role, error) {
	role, err := s.GetRole(roleID)
	if err != nil {
		return nil, err
	}

	ancestorIDs := role.GetAncestors()
	if len(ancestorIDs) == 0 {
		return []models.Role{}, nil
	}

	var ancestors []models.Role
	err = s.db.Default().Where("id IN ?", ancestorIDs).Find(&ancestors).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get role ancestors")
	}

	return ancestors, nil
}

// GetRoleDescendants gets all descendant roles for a role
func (s *RolePermissionService) GetRoleDescendants(roleID string) ([]models.Role, error) {
	role, err := s.GetRole(roleID)
	if err != nil {
		return nil, err
	}

	var descendants []models.Role
	pathPattern := role.Path + "/%"
	if role.Path == "" {
		pathPattern = roleID + "/%"
	}

	err = s.db.Default().Where("path LIKE ?", pathPattern).Find(&descendants).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get role descendants")
	}

	return descendants, nil
}

// GetRoleChildren gets all children for a role
func (s *RolePermissionService) GetRoleChildren(roleID string) ([]models.Role, error) {
	var children []models.Role
	err := s.db.Default().Where("parent_id = ?", roleID).Find(&children).Error
	if err != nil {
		return nil, s.HandleError(err, "failed to get role children")
	}

	return children, nil
}

// HasPermissionThroughHierarchy checks if a role has permission through hierarchy
func (s *RolePermissionService) HasPermissionThroughHierarchy(roleID, permissionName string) (bool, error) {
	role, err := s.GetRole(roleID)
	if err != nil {
		return false, err
	}

	// Check direct permissions first
	if role.HasPermission(permissionName) || role.HasWildcardPermission(permissionName) {
		return true, nil
	}

	// Check through ancestors
	ancestors, err := s.GetRoleAncestors(roleID)
	if err != nil {
		return false, err
	}

	for _, ancestor := range ancestors {
		if ancestor.HasPermission(permissionName) || ancestor.HasWildcardPermission(permissionName) {
			return true, nil
		}
	}

	return false, nil
}

// GetAllPermissionsWithHierarchy gets all permissions for a role including inherited ones
func (s *RolePermissionService) GetAllPermissionsWithHierarchy(roleID string) ([]models.Permission, error) {
	role, err := s.GetRole(roleID)
	if err != nil {
		return nil, err
	}

	permissionMap := make(map[string]models.Permission)

	// Add direct permissions
	for _, permission := range role.Permissions {
		permissionMap[permission.Name] = permission
	}

	// Add inherited permissions from ancestors
	ancestors, err := s.GetRoleAncestors(roleID)
	if err != nil {
		return nil, err
	}

	for _, ancestor := range ancestors {
		ancestorWithPerms, err := s.GetRole(ancestor.ID)
		if err != nil {
			continue
		}

		for _, permission := range ancestorWithPerms.Permissions {
			permissionMap[permission.Name] = permission
		}
	}

	// Convert map to slice
	permissions := make([]models.Permission, 0, len(permissionMap))
	for _, permission := range permissionMap {
		permissions = append(permissions, permission)
	}

	return permissions, nil
}

// Helper methods

// updateDescendantPaths updates the paths for all descendant roles
func (s *RolePermissionService) updateDescendantPaths(roleID string) error {
	descendants, err := s.GetRoleDescendants(roleID)
	if err != nil {
		return err
	}

	for _, descendant := range descendants {
		if descendant.ParentID != nil {
			parent, err := s.GetRole(*descendant.ParentID)
			if err != nil {
				continue
			}
			descendant.UpdatePath(parent.Path)
			s.db.Default().Save(&descendant)
		}
	}

	return nil
}

// loadRoleChildren recursively loads children for a role
func (s *RolePermissionService) loadRoleChildren(role *models.Role) error {
	for i := range role.Children {
		child := &role.Children[i]

		// Load permissions for child
		err := s.db.Default().Model(child).Association("Permissions").Find(&child.Permissions)
		if err != nil {
			return err
		}

		// Load grandchildren
		err = s.db.Default().Model(child).Association("Children").Find(&child.Children)
		if err != nil {
			return err
		}

		// Recursively load deeper levels
		if len(child.Children) > 0 {
			if err := s.loadRoleChildren(child); err != nil {
				return err
			}
		}
	}

	return nil
}
