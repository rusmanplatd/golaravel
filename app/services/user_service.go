package services

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"encoding/csv"
	"io"
	"mime/multipart"
	"path/filepath"

	"github.com/google/uuid"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// UserServiceInterface defines user service methods
type UserServiceInterface interface {
	BaseServiceInterface
	Register(req *RegisterRequest) (*models.User, error)
	Login(req *LoginRequest) (*models.User, error)
	GetUserByID(id string) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	UpdateUser(userID string, req *UpdateUserRequest) (*models.User, error)
	ChangePassword(userID string, req *ChangePasswordRequest) error
	ActivateUser(userID string) error
	DeactivateUser(userID string) error
	VerifyEmail(userID string) error
	AssignRole(userID, roleID string) error
	RemoveRole(userID, roleID string) error
	GetUserRoles(userID string) ([]models.Role, error)
	HasRole(userID, roleName string) (bool, error)
	HasPermission(userID, permissionName string) (bool, error)
	GetUsersWithPagination(page, perPage int) (*repositories.PaginationResult, error)
	GetUsersWithCursor(cursor string, limit int) (*repositories.CursorPaginationResult, error)
	AssignRoleToUser(userID, roleID string, teamID ...string) error
	RevokeRoleFromUser(userID, roleID string, teamID ...string) error
	SyncUserRoles(userID string, roleIDs []string, teamID ...string) error
	GivePermissionToUser(userID, permissionID string, teamID ...string) error
	RevokePermissionFromUser(userID, permissionID string, teamID ...string) error
	SyncUserPermissions(userID string, permissionIDs []string, teamID ...string) error
	GetUserRolesWithTeam(userID string, teamID ...string) ([]models.Role, error)
	GetUserPermissions(userID string, teamID ...string) ([]models.Permission, error)
	GetUserDirectPermissions(userID string, teamID ...string) ([]models.Permission, error)
	GetUserPermissionsViaRoles(userID string, teamID ...string) ([]models.Permission, error)
	HasRoleWithTeam(userID, roleName string, teamID ...string) (bool, error)
	HasPermissionWithTeam(userID, permissionName string, teamID ...string) (bool, error)
	GetUsersWithRole(roleName, guardName string) ([]models.User, error)
	GetUsersWithPermission(permissionName, guardName string) ([]models.User, error)
	ClearUserPermissionCache(userID string) error
	RefreshUserPermissionCache(userID string) error

	// Additional methods for user management
	AdminResetPassword(userID, newPassword string) error
	UpdateUserAvatar(userID, avatar string) error
	GetUserStats() (map[string]interface{}, error)
	SearchUsers(query string, page, limit int) (*repositories.PaginationResult, error)
	ExportUsers(format string) (interface{}, error)
	BulkActivateUsers(userIDs []string) error
	BulkDeactivateUsers(userIDs []string) error
	BulkAssignRole(userIDs []string, roleID string) error
	BulkRemoveRole(userIDs []string, roleID string) error
	BulkAssignPermission(userIDs []string, permissionID string) error
	BulkRemovePermission(userIDs []string, permissionID string) error
	BulkDeleteUsers(userIDs []string) error
	GetUserActivity(userID string, page, limit int) (*repositories.PaginationResult, error)
	GetUserLoginHistory(userID string, page, limit int) (*repositories.PaginationResult, error)
	GetUserSessions(userID string) ([]interface{}, error)
	GetUserTenants(userID string) ([]models.Tenant, error)
	GetUserTenantRole(userID, tenantID string) (*models.Role, error)
	RevokeUserSession(userID, sessionID string) error
	RevokeAllUserSessions(userID string) error
	GetActiveUsers(page, limit int) (*repositories.PaginationResult, error)
	GetInactiveUsers(page, limit int) (*repositories.PaginationResult, error)
	GetRecentUsers(days, limit int) ([]models.User, error)
	ImportUsersFromFile(file interface{}) (interface{}, error)
	GetImportTemplate() (interface{}, error)
	GetUserDashboard() (map[string]interface{}, error)
	GetUserAnalytics() (map[string]interface{}, error)
	GetUserReports() (map[string]interface{}, error)
	StartImpersonation(adminID, userID string) (string, error)
	StopImpersonation(token string) error
	ForceLogoutUser(userID string) error
	Reset2FA(userID string) error
	GetUserAuditLog(userID string, page, limit int) (*repositories.PaginationResult, error)
}

// RegisterRequest represents a user registration request
type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

// LoginRequest represents a user login request
type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

// UpdateUserRequest represents a user update request
type UpdateUserRequest struct {
	Name   *string `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Email  *string `json:"email,omitempty" validate:"omitempty,email"`
	Avatar *string `json:"avatar,omitempty"`
}

// ChangePasswordRequest represents a password change request
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

// UserService implements user service methods
type UserService struct {
	*BaseService
	userRepo              repositories.UserRepositoryInterface
	rolePermissionService RolePermissionServiceInterface
	validator             *validator.Validate
}

// NewUserService creates a new user service instance
func NewUserService(
	db *database.Database,
	logger logger.Logger,
	userRepo repositories.UserRepositoryInterface,
	rolePermissionService RolePermissionServiceInterface,
) UserServiceInterface {
	return &UserService{
		BaseService:           NewBaseService(db, logger),
		userRepo:              userRepo,
		rolePermissionService: rolePermissionService,
		validator:             validator.New(),
	}
}

// Register registers a new user
func (s *UserService) Register(req *RegisterRequest) (*models.User, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for user registration")
	}

	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, s.HandleError(err, "failed to check existing user")
	}
	if existingUser != nil {
		return nil, fmt.Errorf("user with email %s already exists", req.Email)
	}

	// Create new user
	user := &models.User{
		Name:     req.Name,
		Email:    strings.ToLower(req.Email),
		Password: req.Password, // Will be hashed in BeforeCreate hook
		IsActive: true,
	}

	// Create user in database
	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, s.HandleError(err, "failed to create user")
	}

	s.LogInfo("User registered successfully", logger.String("email", user.Email))
	return user, nil
}

// Login authenticates a user
func (s *UserService) Login(req *LoginRequest) (*models.User, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for user login")
	}

	// Find user by email
	user, err := s.userRepo.FindByEmailWithRoles(strings.ToLower(req.Email))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("invalid credentials")
		}
		return nil, s.HandleError(err, "failed to find user")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("user account is deactivated")
	}

	// Verify password
	if !user.CheckPassword(req.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Update last login
	if err := s.userRepo.UpdateLastLogin(user.ID); err != nil {
		s.LogWarning("Failed to update last login for user", logger.String("user_id", user.ID), logger.ErrorField(err))
	}

	s.LogInfo("User logged in successfully", logger.String("email", user.Email))
	return user, nil
}

// GetUserByID retrieves a user by ID
func (s *UserService) GetUserByID(id string) (*models.User, error) {
	var user models.User
	if err := s.userRepo.FindByID(id, &user); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, s.HandleError(err, "failed to find user")
	}

	return &user, nil
}

// GetUserByEmail retrieves a user by email
func (s *UserService) GetUserByEmail(email string) (*models.User, error) {
	user, err := s.userRepo.FindByEmailWithRoles(strings.ToLower(email))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, s.HandleError(err, "failed to find user")
	}

	return user, nil
}

// UpdateUser updates user information
func (s *UserService) UpdateUser(userID string, req *UpdateUserRequest) (*models.User, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for user update")
	}

	// Find existing user
	user, err := s.GetUserByID(userID)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		// Check if email is already taken by another user
		existingUser, err := s.userRepo.FindByEmail(*req.Email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, s.HandleError(err, "failed to check existing email")
		}
		if existingUser != nil && existingUser.ID != userID {
			return nil, fmt.Errorf("email already taken by another user")
		}
		user.Email = strings.ToLower(*req.Email)
		// Reset email verification if email changed
		user.EmailVerifiedAt = nil
	}
	if req.Avatar != nil {
		user.Avatar = *req.Avatar
	}

	// Update user in database
	if err := s.userRepo.UpdateUser(user); err != nil {
		return nil, s.HandleError(err, "failed to update user")
	}

	s.LogInfo("User updated successfully", logger.String("email", user.Email))
	return user, nil
}

// ChangePassword changes user password
func (s *UserService) ChangePassword(userID string, req *ChangePasswordRequest) error {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return s.HandleError(err, "validation failed for password change")
	}

	// Find user
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	// Verify current password
	if !user.CheckPassword(req.CurrentPassword) {
		return fmt.Errorf("current password is incorrect")
	}

	// Set new password
	if err := user.SetPassword(req.NewPassword); err != nil {
		return s.HandleError(err, "failed to hash new password")
	}

	// Update user in database
	if err := s.userRepo.UpdateUser(user); err != nil {
		return s.HandleError(err, "failed to update user password")
	}

	s.LogInfo("Password changed successfully for user", logger.String("email", user.Email))
	return nil
}

// ActivateUser activates a user account
func (s *UserService) ActivateUser(userID string) error {
	if err := s.userRepo.ActivateUser(userID); err != nil {
		return s.HandleError(err, "failed to activate user")
	}

	s.LogInfo("User activated successfully", logger.String("user_id", userID))
	return nil
}

// DeactivateUser deactivates a user account
func (s *UserService) DeactivateUser(userID string) error {
	if err := s.userRepo.DeactivateUser(userID); err != nil {
		return s.HandleError(err, "failed to deactivate user")
	}

	s.LogInfo("User deactivated successfully", logger.String("user_id", userID))
	return nil
}

// VerifyEmail marks user email as verified
func (s *UserService) VerifyEmail(userID string) error {
	if err := s.userRepo.VerifyEmail(userID); err != nil {
		return s.HandleError(err, "failed to verify email")
	}

	s.LogInfo("Email verified successfully for user", logger.String("user_id", userID))
	return nil
}

// AssignRole assigns a role to a user
func (s *UserService) AssignRole(userID, roleID string) error {
	if err := s.userRepo.AttachRole(userID, roleID); err != nil {
		return s.HandleError(err, "failed to assign role to user")
	}

	s.LogInfo("Role assigned successfully to user", logger.String("user_id", userID))
	return nil
}

// RemoveRole removes a role from a user
func (s *UserService) RemoveRole(userID, roleID string) error {
	if err := s.userRepo.DetachRole(userID, roleID); err != nil {
		return s.HandleError(err, "failed to remove role from user")
	}

	s.LogInfo("Role removed successfully from user", logger.String("user_id", userID))
	return nil
}

// GetUserRoles gets all roles for a user
func (s *UserService) GetUserRoles(userID string) ([]models.Role, error) {
	roles, err := s.userRepo.GetUserRoles(userID)
	if err != nil {
		return nil, s.HandleError(err, "failed to get user roles")
	}

	return roles, nil
}

// HasRole checks if a user has a specific role
func (s *UserService) HasRole(userID, roleName string) (bool, error) {
	hasRole, err := s.userRepo.HasRole(userID, roleName)
	if err != nil {
		return false, s.HandleError(err, "failed to check user role")
	}

	return hasRole, nil
}

// HasPermission checks if a user has a specific permission
func (s *UserService) HasPermission(userID, permissionName string) (bool, error) {
	hasPermission, err := s.userRepo.HasPermission(userID, permissionName)
	if err != nil {
		return false, s.HandleError(err, "failed to check user permission")
	}

	return hasPermission, nil
}

// GetUsersWithPagination gets users with offset-based pagination
func (s *UserService) GetUsersWithPagination(page, perPage int) (*repositories.PaginationResult, error) {
	var users []models.User
	result, err := s.userRepo.FindWithPagination(&users, page, perPage)
	if err != nil {
		return nil, s.HandleError(err, "failed to get users with pagination")
	}

	return result, nil
}

// GetUsersWithCursor gets users with cursor-based pagination
func (s *UserService) GetUsersWithCursor(cursor string, limit int) (*repositories.CursorPaginationResult, error) {
	var users []models.User
	result, err := s.userRepo.FindWithCursor(&users, cursor, limit)
	if err != nil {
		return nil, s.HandleError(err, "failed to get users with cursor pagination")
	}

	return result, nil
}

// ============================================================================
// ROLE AND PERMISSION METHODS WITH TEAM SUPPORT
// ============================================================================

// AssignRoleToUser assigns a role to a user using RolePermissionService
func (s *UserService) AssignRoleToUser(userID, roleID string, teamID ...string) error {
	if err := s.rolePermissionService.AssignRoleToUser(userID, roleID, teamID...); err != nil {
		return s.HandleError(err, "failed to assign role to user")
	}

	s.LogInfo("Role assigned to user via RolePermissionService", logger.String("user_id", userID), logger.String("role_id", roleID))
	return nil
}

// RevokeRoleFromUser revokes a role from a user using RolePermissionService
func (s *UserService) RevokeRoleFromUser(userID, roleID string, teamID ...string) error {
	if err := s.rolePermissionService.RevokeRoleFromUser(userID, roleID, teamID...); err != nil {
		return s.HandleError(err, "failed to revoke role from user")
	}

	s.LogInfo("Role revoked from user via RolePermissionService", logger.String("user_id", userID), logger.String("role_id", roleID))
	return nil
}

// SyncUserRoles synchronizes roles for a user
func (s *UserService) SyncUserRoles(userID string, roleIDs []string, teamID ...string) error {
	if err := s.rolePermissionService.SyncUserRoles(userID, roleIDs, teamID...); err != nil {
		return s.HandleError(err, "failed to sync user roles")
	}

	s.LogInfo("User roles synchronized", logger.String("user_id", userID), logger.Int("role_count", len(roleIDs)))
	return nil
}

// GivePermissionToUser gives a direct permission to a user
func (s *UserService) GivePermissionToUser(userID, permissionID string, teamID ...string) error {
	if err := s.rolePermissionService.GivePermissionToUser(userID, permissionID, teamID...); err != nil {
		return s.HandleError(err, "failed to give permission to user")
	}

	s.LogInfo("Permission given to user", logger.String("user_id", userID), logger.String("permission_id", permissionID))
	return nil
}

// RevokePermissionFromUser revokes a direct permission from a user
func (s *UserService) RevokePermissionFromUser(userID, permissionID string, teamID ...string) error {
	if err := s.rolePermissionService.RevokePermissionFromUser(userID, permissionID, teamID...); err != nil {
		return s.HandleError(err, "failed to revoke permission from user")
	}

	s.LogInfo("Permission revoked from user", logger.String("user_id", userID), logger.String("permission_id", permissionID))
	return nil
}

// SyncUserPermissions synchronizes direct permissions for a user
func (s *UserService) SyncUserPermissions(userID string, permissionIDs []string, teamID ...string) error {
	if err := s.rolePermissionService.SyncUserPermissions(userID, permissionIDs, teamID...); err != nil {
		return s.HandleError(err, "failed to sync user permissions")
	}

	s.LogInfo("User permissions synchronized", logger.String("user_id", userID), logger.Int("permission_count", len(permissionIDs)))
	return nil
}

// GetUserRolesWithTeam gets all roles for a user using RolePermissionService
func (s *UserService) GetUserRolesWithTeam(userID string, teamID ...string) ([]models.Role, error) {
	roles, err := s.rolePermissionService.GetUserRoles(userID, teamID...)
	if err != nil {
		return nil, s.HandleError(err, "failed to get user roles with team")
	}

	return roles, nil
}

// GetUserPermissions gets all permissions for a user (direct + via roles)
func (s *UserService) GetUserPermissions(userID string, teamID ...string) ([]models.Permission, error) {
	permissions, err := s.rolePermissionService.GetUserPermissions(userID, teamID...)
	if err != nil {
		return nil, s.HandleError(err, "failed to get user permissions")
	}

	return permissions, nil
}

// GetUserDirectPermissions gets only direct permissions for a user
func (s *UserService) GetUserDirectPermissions(userID string, teamID ...string) ([]models.Permission, error) {
	permissions, err := s.rolePermissionService.GetUserDirectPermissions(userID, teamID...)
	if err != nil {
		return nil, s.HandleError(err, "failed to get user direct permissions")
	}

	return permissions, nil
}

// GetUserPermissionsViaRoles gets permissions for a user via roles
func (s *UserService) GetUserPermissionsViaRoles(userID string, teamID ...string) ([]models.Permission, error) {
	permissions, err := s.rolePermissionService.GetUserPermissionsViaRoles(userID, teamID...)
	if err != nil {
		return nil, s.HandleError(err, "failed to get user permissions via roles")
	}

	return permissions, nil
}

// HasRoleWithTeam checks if a user has a specific role using RolePermissionService
func (s *UserService) HasRoleWithTeam(userID, roleName string, teamID ...string) (bool, error) {
	roles, err := s.rolePermissionService.GetUserRoles(userID, teamID...)
	if err != nil {
		return false, s.HandleError(err, "failed to check user role")
	}

	for _, role := range roles {
		if role.Name == roleName {
			return true, nil
		}
	}

	return false, nil
}

// HasPermissionWithTeam checks if a user has a specific permission using RolePermissionService
func (s *UserService) HasPermissionWithTeam(userID, permissionName string, teamID ...string) (bool, error) {
	permissions, err := s.rolePermissionService.GetUserPermissions(userID, teamID...)
	if err != nil {
		return false, s.HandleError(err, "failed to check user permission")
	}

	for _, permission := range permissions {
		if permission.Name == permissionName {
			return true, nil
		}
	}

	return false, nil
}

// GetUsersWithRole gets all users with a specific role
func (s *UserService) GetUsersWithRole(roleName, guardName string) ([]models.User, error) {
	users, err := s.rolePermissionService.GetUsersWithRole(roleName, guardName)
	if err != nil {
		return nil, s.HandleError(err, "failed to get users with role")
	}

	return users, nil
}

// GetUsersWithPermission gets all users with a specific permission
func (s *UserService) GetUsersWithPermission(permissionName, guardName string) ([]models.User, error) {
	users, err := s.rolePermissionService.GetUsersWithPermission(permissionName, guardName)
	if err != nil {
		return nil, s.HandleError(err, "failed to get users with permission")
	}

	return users, nil
}

// ClearUserPermissionCache clears permission cache for a user
func (s *UserService) ClearUserPermissionCache(userID string) error {
	if err := s.rolePermissionService.ClearPermissionCache(userID); err != nil {
		return s.HandleError(err, "failed to clear user permission cache")
	}

	s.LogInfo("User permission cache cleared", logger.String("user_id", userID))
	return nil
}

// RefreshUserPermissionCache refreshes permission cache for a user
func (s *UserService) RefreshUserPermissionCache(userID string) error {
	// Clear the cache first
	if err := s.rolePermissionService.ClearPermissionCache(userID); err != nil {
		return err
	}

	// The cache will be refreshed on next permission check
	return nil
}

// AdminResetPassword resets a user's password (admin action)
func (s *UserService) AdminResetPassword(userID, newPassword string) error {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	// Update password directly (will be hashed in BeforeUpdate hook)
	user.Password = newPassword
	if err := s.userRepo.UpdateUser(user); err != nil {
		return s.HandleError(err, "failed to reset user password")
	}

	s.LogInfo("Password reset by admin", logger.String("user_id", userID))
	return nil
}

// UpdateUserAvatar updates a user's avatar
func (s *UserService) UpdateUserAvatar(userID, avatar string) error {
	user, err := s.GetUserByID(userID)
	if err != nil {
		return err
	}

	user.Avatar = avatar
	if err := s.userRepo.UpdateUser(user); err != nil {
		return s.HandleError(err, "failed to update user avatar")
	}

	s.LogInfo("User avatar updated", logger.String("user_id", userID))
	return nil
}

// GetUserStats returns user statistics
func (s *UserService) GetUserStats() (map[string]interface{}, error) {
	stats := make(map[string]interface{})

	// Get total users
	total, err := s.userRepo.CountUsers()
	if err != nil {
		return nil, s.HandleError(err, "failed to count users")
	}
	stats["total_users"] = total

	// Get active users
	active, err := s.userRepo.CountActiveUsers()
	if err != nil {
		return nil, s.HandleError(err, "failed to count active users")
	}
	stats["active_users"] = active

	// Get inactive users
	stats["inactive_users"] = total - active

	// Get recent users (last 7 days)
	recent, err := s.userRepo.CountRecentUsers(7)
	if err != nil {
		return nil, s.HandleError(err, "failed to count recent users")
	}
	stats["recent_users"] = recent

	return stats, nil
}

// SearchUsers searches for users
func (s *UserService) SearchUsers(query string, page, limit int) (*repositories.PaginationResult, error) {
	return s.userRepo.SearchUsers(query, page, limit)
}

// ExportUsers exports users in the specified format
func (s *UserService) ExportUsers(format string) (interface{}, error) {
	// Get all users
	users, err := s.userRepo.GetAllUsers()
	if err != nil {
		return nil, s.HandleError(err, "failed to get users")
	}

	// Export users based on format
	switch strings.ToLower(format) {
	case "csv":
		return s.exportUsersToCSV(users)
	case "xlsx":
		return s.exportUsersToXLSX(users)
	default:
		return nil, fmt.Errorf("unsupported export format: %s", format)
	}
}

// BulkActivateUsers activates multiple users
func (s *UserService) BulkActivateUsers(userIDs []string) error {
	return s.userRepo.BulkUpdateUsers(userIDs, map[string]interface{}{
		"is_active": true,
	})
}

// BulkDeactivateUsers deactivates multiple users
func (s *UserService) BulkDeactivateUsers(userIDs []string) error {
	return s.userRepo.BulkUpdateUsers(userIDs, map[string]interface{}{
		"is_active": false,
	})
}

// BulkAssignRole assigns a role to multiple users
func (s *UserService) BulkAssignRole(userIDs []string, roleID string) error {
	for _, userID := range userIDs {
		if err := s.AssignRole(userID, roleID); err != nil {
			s.LogWarning("Failed to assign role to user",
				logger.String("user_id", userID),
				logger.String("role_id", roleID),
				logger.ErrorField(err))
		}
	}
	return nil
}

// BulkRemoveRole removes a role from multiple users
func (s *UserService) BulkRemoveRole(userIDs []string, roleID string) error {
	for _, userID := range userIDs {
		if err := s.RemoveRole(userID, roleID); err != nil {
			s.LogWarning("Failed to remove role from user",
				logger.String("user_id", userID),
				logger.String("role_id", roleID),
				logger.ErrorField(err))
		}
	}
	return nil
}

// BulkAssignPermission assigns a permission to multiple users
func (s *UserService) BulkAssignPermission(userIDs []string, permissionID string) error {
	for _, userID := range userIDs {
		if err := s.GivePermissionToUser(userID, permissionID); err != nil {
			s.LogWarning("Failed to assign permission to user",
				logger.String("user_id", userID),
				logger.String("permission_id", permissionID),
				logger.ErrorField(err))
		}
	}
	return nil
}

// BulkRemovePermission removes a permission from multiple users
func (s *UserService) BulkRemovePermission(userIDs []string, permissionID string) error {
	for _, userID := range userIDs {
		if err := s.RevokePermissionFromUser(userID, permissionID); err != nil {
			s.LogWarning("Failed to remove permission from user",
				logger.String("user_id", userID),
				logger.String("permission_id", permissionID),
				logger.ErrorField(err))
		}
	}
	return nil
}

// BulkDeleteUsers deletes multiple users
func (s *UserService) BulkDeleteUsers(userIDs []string) error {
	return s.userRepo.BulkDeleteUsers(userIDs)
}

// GetUserActivity returns user activity logs
func (s *UserService) GetUserActivity(userID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.userRepo.GetUserActivity(userID, page, limit)
}

// GetUserLoginHistory returns user login history
func (s *UserService) GetUserLoginHistory(userID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.userRepo.GetUserLoginHistory(userID, page, limit)
}

// GetUserSessions returns user active sessions
func (s *UserService) GetUserSessions(userID string) ([]interface{}, error) {
	return s.userRepo.GetUserSessions(userID)
}

// GetUserTenants returns user's tenants
func (s *UserService) GetUserTenants(userID string) ([]models.Tenant, error) {
	return s.userRepo.GetUserTenants(userID)
}

// GetUserTenantRole returns user's role in a specific tenant
func (s *UserService) GetUserTenantRole(userID, tenantID string) (*models.Role, error) {
	return s.userRepo.GetUserTenantRole(userID, tenantID)
}

// RevokeUserSession revokes a specific session
func (s *UserService) RevokeUserSession(userID, sessionID string) error {
	return s.userRepo.RevokeUserSession(userID, sessionID)
}

// RevokeAllUserSessions revokes all user sessions
func (s *UserService) RevokeAllUserSessions(userID string) error {
	return s.userRepo.RevokeAllUserSessions(userID)
}

// GetActiveUsers gets only active users
func (s *UserService) GetActiveUsers(page, limit int) (*repositories.PaginationResult, error) {
	return s.userRepo.GetActiveUsers(page, limit)
}

// GetInactiveUsers gets only inactive users
func (s *UserService) GetInactiveUsers(page, limit int) (*repositories.PaginationResult, error) {
	return s.userRepo.GetInactiveUsers(page, limit)
}

// GetRecentUsers gets recently created users
func (s *UserService) GetRecentUsers(days, limit int) ([]models.User, error) {
	return s.userRepo.GetRecentUsers(days, limit)
}

// ImportUsersFromFile imports users from file
func (s *UserService) ImportUsersFromFile(file interface{}) (interface{}, error) {
	// Check if file is a multipart file
	fileHeader, ok := file.(*multipart.FileHeader)
	if !ok {
		return nil, fmt.Errorf("invalid file format")
	}

	// Open the file
	fileContent, err := fileHeader.Open()
	if err != nil {
		return nil, s.HandleError(err, "failed to open file")
	}
	defer fileContent.Close()

	// Determine file type based on extension
	filename := fileHeader.Filename
	extension := strings.ToLower(filepath.Ext(filename))

	var users []map[string]interface{}
	var importErr error

	switch extension {
	case ".csv":
		users, importErr = s.parseCSVFile(fileContent)
	case ".xlsx":
		users, importErr = s.parseExcelFile(fileContent)
	default:
		return nil, fmt.Errorf("unsupported file format: %s", extension)
	}

	if importErr != nil {
		return nil, s.HandleError(importErr, "failed to parse file")
	}

	// Process the imported users
	results := make(map[string]interface{})
	successCount := 0
	failedImports := make([]map[string]interface{}, 0)

	for _, userData := range users {
		// Create user registration request
		registerReq := &RegisterRequest{
			Name:     fmt.Sprintf("%v", userData["name"]),
			Email:    fmt.Sprintf("%v", userData["email"]),
			Password: fmt.Sprintf("%v", userData["password"]),
		}

		// Validate required fields
		if registerReq.Name == "" || registerReq.Email == "" || registerReq.Password == "" {
			failedImports = append(failedImports, map[string]interface{}{
				"data":  userData,
				"error": "missing required fields",
			})
			continue
		}

		// Register the user
		user, err := s.Register(registerReq)
		if err != nil {
			failedImports = append(failedImports, map[string]interface{}{
				"data":  userData,
				"error": err.Error(),
			})
			continue
		}

		// Handle optional fields
		if isActive, ok := userData["is_active"].(bool); ok && !isActive {
			if err := s.DeactivateUser(user.ID); err != nil {
				s.LogWarning("Failed to set user active status",
					logger.String("user_id", user.ID),
					logger.ErrorField(err))
			}
		}

		// Handle roles if present
		if roles, ok := userData["roles"].(string); ok && roles != "" {
			roleNames := strings.Split(roles, ",")
			for _, roleName := range roleNames {
				roleName = strings.TrimSpace(roleName)
				if roleName == "" {
					continue
				}

				// Find role by name
				role, err := s.rolePermissionService.GetRoleByName(roleName, "web")
				if err != nil {
					s.LogWarning("Failed to find role",
						logger.String("role_name", roleName),
						logger.String("user_id", user.ID),
						logger.ErrorField(err))
					continue
				}

				// Assign role to user
				if err := s.AssignRole(user.ID, role.ID); err != nil {
					s.LogWarning("Failed to assign role to user",
						logger.String("role_id", role.ID),
						logger.String("user_id", user.ID),
						logger.ErrorField(err))
				}
			}
		}

		successCount++
	}

	// Prepare result
	results["total"] = len(users)
	results["success"] = successCount
	results["failed"] = len(failedImports)
	results["failed_imports"] = failedImports

	return results, nil
}

// parseCSVFile parses a CSV file and returns user data
func (s *UserService) parseCSVFile(file io.Reader) ([]map[string]interface{}, error) {
	// Read CSV file
	reader := csv.NewReader(file)

	// Read header row
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	// Validate required headers
	requiredHeaders := []string{"name", "email", "password"}
	for _, required := range requiredHeaders {
		found := false
		for _, h := range header {
			if strings.ToLower(h) == required {
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("required header '%s' not found in CSV", required)
		}
	}

	// Read data rows
	var users []map[string]interface{}
	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			s.LogWarning("Error reading CSV row", logger.ErrorField(err))
			continue
		}

		// Create user data map
		userData := make(map[string]interface{})
		for i, value := range record {
			if i >= len(header) {
				continue
			}

			fieldName := strings.ToLower(header[i])

			// Handle boolean fields
			if fieldName == "is_active" {
				switch strings.ToLower(value) {
				case "true", "yes", "1":
					userData[fieldName] = true
				case "false", "no", "0":
					userData[fieldName] = false
				default:
					userData[fieldName] = true // Default to active
				}
			} else {
				userData[fieldName] = value
			}
		}

		users = append(users, userData)
	}

	return users, nil
}

// parseExcelFile parses an Excel file and returns user data
func (s *UserService) parseExcelFile(file io.Reader) ([]map[string]interface{}, error) {
	// For now, we'll return an error as Excel parsing requires additional libraries
	// In a real implementation, you would use a library like "github.com/xuri/excelize/v2"
	return nil, fmt.Errorf("Excel file parsing not implemented")
}

// GetImportTemplate returns import template
func (s *UserService) GetImportTemplate() (interface{}, error) {
	template := map[string]interface{}{
		"headers": []string{"name", "email", "password", "is_active"},
		"sample_data": []map[string]interface{}{
			{
				"name":      "John Doe",
				"email":     "john@example.com",
				"password":  "password123",
				"is_active": true,
			},
		},
	}
	return template, nil
}

// GetUserDashboard returns user management dashboard data
func (s *UserService) GetUserDashboard() (map[string]interface{}, error) {
	stats, err := s.GetUserStats()
	if err != nil {
		return nil, err
	}

	recentUsers, err := s.GetRecentUsers(7, 5)
	if err != nil {
		return nil, err
	}

	dashboard := map[string]interface{}{
		"stats":        stats,
		"recent_users": recentUsers,
	}

	return dashboard, nil
}

// GetUserAnalytics returns user analytics
func (s *UserService) GetUserAnalytics() (map[string]interface{}, error) {
	analytics := map[string]interface{}{
		"user_growth": map[string]interface{}{
			"last_30_days": 0, // TODO: Implement actual analytics
		},
		"user_activity": map[string]interface{}{
			"daily_active": 0, // TODO: Implement actual analytics
		},
	}
	return analytics, nil
}

// GetUserReports returns user reports
func (s *UserService) GetUserReports() (map[string]interface{}, error) {
	reports := map[string]interface{}{
		"total_users":    0,
		"active_users":   0,
		"inactive_users": 0,
		"recent_signups": 0,
	}
	return reports, nil
}

// StartImpersonation starts user impersonation
func (s *UserService) StartImpersonation(adminID, userID string) (string, error) {
	// Verify admin user exists
	admin, err := s.GetUserByID(adminID)
	if err != nil {
		return "", s.HandleError(err, "admin user not found")
	}

	// Verify target user exists
	targetUser, err := s.GetUserByID(userID)
	if err != nil {
		return "", s.HandleError(err, "target user not found")
	}

	// Check if admin has permission to impersonate
	hasPermission, err := s.HasPermission(adminID, "impersonate-users")
	if err != nil {
		return "", s.HandleError(err, "failed to check permissions")
	}

	if !hasPermission {
		return "", fmt.Errorf("user does not have permission to impersonate")
	}

	// Generate impersonation token
	token := uuid.New().String()

	// Store impersonation info in database
	impersonation := map[string]interface{}{
		"token":       token,
		"admin_id":    adminID,
		"admin_name":  admin.Name,
		"admin_email": admin.Email,
		"user_id":     userID,
		"user_name":   targetUser.Name,
		"user_email":  targetUser.Email,
		"started_at":  time.Now(),
		"expires_at":  time.Now().Add(1 * time.Hour), // Token expires after 1 hour
		"is_active":   true,
		"ip_address":  "", // Would be populated from request in controller
		"user_agent":  "", // Would be populated from request in controller
	}

	// Create impersonation record
	err = s.GetDB().Default().Table("user_impersonations").Create(impersonation).Error
	if err != nil {
		return "", s.HandleError(err, "failed to create impersonation record")
	}

	// Log the impersonation action
	s.LogInfo("User impersonation started",
		logger.String("admin_id", adminID),
		logger.String("user_id", userID),
		logger.String("token", token))

	return token, nil
}

// StopImpersonation stops user impersonation
func (s *UserService) StopImpersonation(token string) error {
	// Find impersonation record
	var impersonation map[string]interface{}
	err := s.GetDB().Default().Table("user_impersonations").Where("token = ? AND is_active = ?", token, true).First(&impersonation).Error
	if err != nil {
		return s.HandleError(err, "impersonation record not found")
	}

	// Update impersonation record
	updates := map[string]interface{}{
		"is_active": false,
		"ended_at":  time.Now(),
	}

	err = s.GetDB().Default().Table("user_impersonations").Where("token = ?", token).Updates(updates).Error
	if err != nil {
		return s.HandleError(err, "failed to update impersonation record")
	}

	// Log the impersonation end
	s.LogInfo("User impersonation ended",
		logger.String("token", token),
		logger.String("admin_id", fmt.Sprintf("%v", impersonation["admin_id"])),
		logger.String("user_id", fmt.Sprintf("%v", impersonation["user_id"])))

	return nil
}

// ForceLogoutUser forces logout of a user
func (s *UserService) ForceLogoutUser(userID string) error {
	return s.RevokeAllUserSessions(userID)
}

// Reset2FA resets 2FA for a user
func (s *UserService) Reset2FA(userID string) error {
	// Verify user exists
	user, err := s.GetUserByID(userID)
	if err != nil {
		return s.HandleError(err, "user not found")
	}

	// Update user to disable 2FA
	updates := map[string]interface{}{
		"two_factor_enabled":   false,
		"two_factor_secret":    nil,
		"two_factor_recovery":  nil,
		"two_factor_confirmed": false,
		"two_factor_reset_at":  time.Now(),
		"two_factor_reset_by":  "admin", // In a real implementation, this would be the admin's ID
	}

	// Apply updates
	err = s.GetDB().Default().Model(&models.User{}).Where("id = ?", userID).Updates(updates).Error
	if err != nil {
		return s.HandleError(err, "failed to reset 2FA")
	}

	// Log the 2FA reset
	s.LogInfo("User 2FA reset",
		logger.String("user_id", userID),
		logger.String("user_email", user.Email))

	// Notify the user (in a real implementation, this would send an email)
	s.LogInfo("2FA reset notification would be sent to user",
		logger.String("user_id", userID),
		logger.String("user_email", user.Email))

	return nil
}

// GetUserAuditLog returns detailed audit log for a user
func (s *UserService) GetUserAuditLog(userID string, page, limit int) (*repositories.PaginationResult, error) {
	return s.userRepo.GetUserAuditLog(userID, page, limit)
}

// Helper methods for export functionality
func (s *UserService) exportUsersToCSV(users []models.User) (interface{}, error) {
	// Create a buffer to write to
	buf := new(bytes.Buffer)
	writer := csv.NewWriter(buf)

	// Write header row
	header := []string{"ID", "Name", "Email", "Is Active", "Created At", "Updated At"}
	if err := writer.Write(header); err != nil {
		return nil, s.HandleError(err, "failed to write CSV header")
	}

	// Write user data
	for _, user := range users {
		row := []string{
			user.ID,
			user.Name,
			user.Email,
			fmt.Sprintf("%t", user.IsActive),
			user.CreatedAt.Format(time.RFC3339),
			user.UpdatedAt.Format(time.RFC3339),
		}
		if err := writer.Write(row); err != nil {
			return nil, s.HandleError(err, "failed to write CSV row")
		}
	}

	// Flush the writer to ensure all data is written to the buffer
	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, s.HandleError(err, "failed to flush CSV writer")
	}

	// Return the CSV data
	return map[string]interface{}{
		"data":      buf.Bytes(),
		"mime_type": "text/csv",
		"filename":  fmt.Sprintf("users_export_%s.csv", time.Now().Format("20060102_150405")),
	}, nil
}

func (s *UserService) exportUsersToXLSX(users []models.User) (interface{}, error) {
	// For a real implementation, you would use a library like "github.com/xuri/excelize/v2"
	// to create an Excel file. For now, we'll just return CSV data with a different mime type.
	csvExport, err := s.exportUsersToCSV(users)
	if err != nil {
		return nil, err
	}

	exportData := csvExport.(map[string]interface{})
	exportData["mime_type"] = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	exportData["filename"] = strings.Replace(exportData["filename"].(string), ".csv", ".xlsx", 1)

	return exportData, nil
}
