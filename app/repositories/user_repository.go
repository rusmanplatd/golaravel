package repositories

import (
	"fmt"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
)

// UserRepositoryInterface defines user-specific repository methods
type UserRepositoryInterface interface {
	BaseRepositoryInterface
	FindByEmail(email string) (*models.User, error)
	FindByEmailWithRoles(email string) (*models.User, error)
	FindByIDWithRoles(userID string) (*models.User, error)
	CreateUser(user *models.User) error
	UpdateUser(user *models.User) error
	FindUsersWithRoles(users *[]models.User) error
	AttachRole(userID, roleID string) error
	DetachRole(userID, roleID string) error
	GetUserRoles(userID string) ([]models.Role, error)
	HasRole(userID, roleName string) (bool, error)
	HasPermission(userID, permissionName string) (bool, error)
	ActivateUser(userID string) error
	DeactivateUser(userID string) error
	VerifyEmail(userID string) error
	UpdateLastLogin(userID string) error

	// Additional methods for comprehensive user management
	CountUsers() (int64, error)
	CountActiveUsers() (int64, error)
	CountRecentUsers(days int) (int64, error)
	SearchUsers(query string, page, limit int) (*PaginationResult, error)
	GetAllUsers() ([]models.User, error)
	BulkUpdateUsers(userIDs []string, updates map[string]interface{}) error
	BulkDeleteUsers(userIDs []string) error
	GetUserActivity(userID string, page, limit int) (*PaginationResult, error)
	GetUserLoginHistory(userID string, page, limit int) (*PaginationResult, error)
	GetUserSessions(userID string) ([]interface{}, error)
	GetUserTenants(userID string) ([]models.Tenant, error)
	GetUserTenantRole(userID, tenantID string) (*models.Role, error)
	RevokeUserSession(userID, sessionID string) error
	RevokeAllUserSessions(userID string) error
	GetActiveUsers(page, limit int) (*PaginationResult, error)
	GetInactiveUsers(page, limit int) (*PaginationResult, error)
	GetRecentUsers(days, limit int) ([]models.User, error)
	GetUserAuditLog(userID string, page, limit int) (*PaginationResult, error)
}

// UserRepository implements user-specific repository methods
type UserRepository struct {
	*BaseRepository
}

// NewUserRepository creates a new user repository instance
func NewUserRepository(db *database.Database) UserRepositoryInterface {
	return &UserRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// FindByEmail finds a user by email address
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var user models.User
	err := db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find user by email: %w", err)
	}

	return &user, nil
}

// FindByEmailWithRoles finds a user by email and preloads roles
func (r *UserRepository) FindByEmailWithRoles(email string) (*models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var user models.User
	err := db.Preload("Roles").Preload("Roles.Permissions").Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find user with roles by email: %w", err)
	}

	return &user, nil
}

// FindByIDWithRoles finds a user by ID and preloads roles
func (r *UserRepository) FindByIDWithRoles(userID string) (*models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var user models.User
	err := db.Preload("Roles").Preload("Roles.Permissions").Where("id = ?", userID).First(&user).Error
	if err != nil {
		return nil, fmt.Errorf("failed to find user with roles by ID: %w", err)
	}

	return &user, nil
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(user *models.User) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Create(user).Error; err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

// UpdateUser updates an existing user
func (r *UserRepository) UpdateUser(user *models.User) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Save(user).Error; err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

// FindUsersWithRoles finds users and preloads their roles
func (r *UserRepository) FindUsersWithRoles(users *[]models.User) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Preload("Roles").Preload("Roles.Permissions").Find(users).Error; err != nil {
		return fmt.Errorf("failed to find users with roles: %w", err)
	}

	return nil
}

// AttachRole attaches a role to a user
func (r *UserRepository) AttachRole(userID, roleID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Check if association already exists
	var count int64
	err := db.Table("user_roles").Where("user_id = ? AND role_id = ?", userID, roleID).Count(&count).Error
	if err != nil {
		return fmt.Errorf("failed to check existing role: %w", err)
	}

	if count > 0 {
		return fmt.Errorf("user already has this role")
	}

	// Create the association
	if err := db.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, roleID).Error; err != nil {
		return fmt.Errorf("failed to attach role to user: %w", err)
	}

	return nil
}

// DetachRole detaches a role from a user
func (r *UserRepository) DetachRole(userID, roleID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Exec("DELETE FROM user_roles WHERE user_id = ? AND role_id = ?", userID, roleID).Error; err != nil {
		return fmt.Errorf("failed to detach role from user: %w", err)
	}

	return nil
}

// GetUserRoles gets all roles for a user
func (r *UserRepository) GetUserRoles(userID string) ([]models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var roles []models.Role
	err := db.Joins("JOIN user_roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Find(&roles).Error

	if err != nil {
		return nil, fmt.Errorf("failed to get user roles: %w", err)
	}

	return roles, nil
}

// HasRole checks if a user has a specific role
func (r *UserRepository) HasRole(userID, roleName string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Table("user_roles").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ? AND roles.name = ?", userID, roleName).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check user role: %w", err)
	}

	return count > 0, nil
}

// HasPermission checks if a user has a specific permission
func (r *UserRepository) HasPermission(userID, permissionName string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Table("user_roles").
		Joins("JOIN role_permissions ON role_permissions.role_id = user_roles.role_id").
		Joins("JOIN permissions ON permissions.id = role_permissions.permission_id").
		Where("user_roles.user_id = ? AND permissions.name = ?", userID, permissionName).
		Count(&count).Error

	if err != nil {
		return false, fmt.Errorf("failed to check user permission: %w", err)
	}

	return count > 0, nil
}

// ActivateUser activates a user account
func (r *UserRepository) ActivateUser(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Model(&models.User{}).Where("id = ?", userID).Update("is_active", true).Error; err != nil {
		return fmt.Errorf("failed to activate user: %w", err)
	}

	return nil
}

// DeactivateUser deactivates a user account
func (r *UserRepository) DeactivateUser(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Model(&models.User{}).Where("id = ?", userID).Update("is_active", false).Error; err != nil {
		return fmt.Errorf("failed to deactivate user: %w", err)
	}

	return nil
}

// VerifyEmail marks a user's email as verified
func (r *UserRepository) VerifyEmail(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Model(&models.User{}).Where("id = ?", userID).Update("email_verified_at", "NOW()").Error; err != nil {
		return fmt.Errorf("failed to verify user email: %w", err)
	}

	return nil
}

// UpdateLastLogin updates the user's last login timestamp
func (r *UserRepository) UpdateLastLogin(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	if err := db.Model(&models.User{}).Where("id = ?", userID).Update("last_login_at", "NOW()").Error; err != nil {
		return fmt.Errorf("failed to update last login timestamp: %w", err)
	}

	return nil
}

// CountUsers returns the total number of users
func (r *UserRepository) CountUsers() (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	if err := db.Model(&models.User{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}

	return count, nil
}

// CountActiveUsers returns the number of active users
func (r *UserRepository) CountActiveUsers() (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	if err := db.Model(&models.User{}).Where("is_active = ?", true).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count active users: %w", err)
	}

	return count, nil
}

// CountRecentUsers returns the number of users created in the last N days
func (r *UserRepository) CountRecentUsers(days int) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	if err := db.Model(&models.User{}).
		Where("created_at >= NOW() - INTERVAL ? DAY", days).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count recent users: %w", err)
	}

	return count, nil
}

// SearchUsers searches for users by name or email
func (r *UserRepository) SearchUsers(query string, page, limit int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	var total int64

	// Count total matching records
	countQuery := db.Model(&models.User{}).
		Where("name LIKE ? OR email LIKE ?", "%"+query+"%", "%"+query+"%")
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count matching users: %w", err)
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := db.Where("name LIKE ? OR email LIKE ?", "%"+query+"%", "%"+query+"%").
		Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to search users: %w", err)
	}

	return &PaginationResult{
		Data:        users,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    int((total + int64(limit) - 1) / int64(limit)),
		From:        offset + 1,
		To:          offset + len(users),
	}, nil
}

// GetAllUsers returns all users
func (r *UserRepository) GetAllUsers() ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	if err := db.Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get all users: %w", err)
	}

	return users, nil
}

// BulkUpdateUsers updates multiple users with the same data
func (r *UserRepository) BulkUpdateUsers(userIDs []string, updates map[string]interface{}) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.User{}).Where("id IN ?", userIDs).Updates(updates).Error
}

// BulkDeleteUsers deletes multiple users
func (r *UserRepository) BulkDeleteUsers(userIDs []string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where("id IN ?", userIDs).Delete(&models.User{}).Error
}

// GetUserActivity returns user activity logs
func (r *UserRepository) GetUserActivity(userID string, page, limit int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var activities []models.ActivityLog
	var total int64

	// Count total records
	countQuery := db.Model(&models.ActivityLog{}).Where("causer_id = ?", userID)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := db.Where("causer_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).Find(&activities).Error; err != nil {
		return nil, err
	}

	return &PaginationResult{
		Data:        activities,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    int((total + int64(limit) - 1) / int64(limit)),
		From:        offset + 1,
		To:          offset + len(activities),
	}, nil
}

// GetUserLoginHistory returns user login history
func (r *UserRepository) GetUserLoginHistory(userID string, page, limit int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	// This would typically be from a login_history table
	// For now, return empty result
	return &PaginationResult{
		Data:        []interface{}{},
		Total:       0,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    1,
		From:        0,
		To:          0,
	}, nil
}

// GetUserSessions returns user active sessions
func (r *UserRepository) GetUserSessions(userID string) ([]interface{}, error) {
	// This would typically be from a sessions table
	// For now, return empty result
	return []interface{}{}, nil
}

// GetUserTenants returns user's tenants
func (r *UserRepository) GetUserTenants(userID string) ([]models.Tenant, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var tenants []models.Tenant
	err := db.Joins("JOIN user_tenants ON tenants.id = user_tenants.tenant_id").
		Where("user_tenants.user_id = ?", userID).
		Find(&tenants).Error

	return tenants, err
}

// GetUserTenantRole returns user's role in a specific tenant
func (r *UserRepository) GetUserTenantRole(userID, tenantID string) (*models.Role, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var role models.Role
	err := db.Joins("JOIN user_tenants ON roles.id = user_tenants.role_id").
		Where("user_tenants.user_id = ? AND user_tenants.tenant_id = ?", userID, tenantID).
		First(&role).Error

	return &role, err
}

// RevokeUserSession revokes a specific session
func (r *UserRepository) RevokeUserSession(userID, sessionID string) error {
	// This would typically update a sessions table
	// For now, return nil
	return nil
}

// RevokeAllUserSessions revokes all user sessions
func (r *UserRepository) RevokeAllUserSessions(userID string) error {
	// This would typically update a sessions table
	// For now, return nil
	return nil
}

// GetActiveUsers gets only active users
func (r *UserRepository) GetActiveUsers(page, limit int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	var total int64

	// Count total active users
	countQuery := db.Model(&models.User{}).Where("is_active = ?", true)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := db.Where("is_active = ?", true).
		Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}

	return &PaginationResult{
		Data:        users,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    int((total + int64(limit) - 1) / int64(limit)),
		From:        offset + 1,
		To:          offset + len(users),
	}, nil
}

// GetInactiveUsers gets only inactive users
func (r *UserRepository) GetInactiveUsers(page, limit int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	var total int64

	// Count total inactive users
	countQuery := db.Model(&models.User{}).Where("is_active = ?", false)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := db.Where("is_active = ?", false).
		Offset(offset).Limit(limit).Find(&users).Error; err != nil {
		return nil, err
	}

	return &PaginationResult{
		Data:        users,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    int((total + int64(limit) - 1) / int64(limit)),
		From:        offset + 1,
		To:          offset + len(users),
	}, nil
}

// GetRecentUsers gets recently created users
func (r *UserRepository) GetRecentUsers(days, limit int) ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	err := db.Where("created_at >= NOW() - INTERVAL ? DAY", days).
		Order("created_at DESC").
		Limit(limit).
		Find(&users).Error

	return users, err
}

// GetUserAuditLog returns detailed audit log for a user
func (r *UserRepository) GetUserAuditLog(userID string, page, limit int) (*PaginationResult, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var auditLogs []models.ActivityLog
	var total int64

	// Count total records
	countQuery := db.Model(&models.ActivityLog{}).
		Where("causer_id = ? OR subject_id = ?", userID, userID)
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, err
	}

	// Get paginated results
	offset := (page - 1) * limit
	if err := db.Where("causer_id = ? OR subject_id = ?", userID, userID).
		Order("created_at DESC").
		Offset(offset).Limit(limit).Find(&auditLogs).Error; err != nil {
		return nil, err
	}

	return &PaginationResult{
		Data:        auditLogs,
		Total:       total,
		PerPage:     limit,
		CurrentPage: page,
		LastPage:    int((total + int64(limit) - 1) / int64(limit)),
		From:        offset + 1,
		To:          offset + len(auditLogs),
	}, nil
}
