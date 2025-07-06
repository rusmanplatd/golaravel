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
		return nil, err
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
		return nil, err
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
		return nil, err
	}

	return &user, nil
}

// CreateUser creates a new user
func (r *UserRepository) CreateUser(user *models.User) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Create(user).Error
}

// UpdateUser updates an existing user
func (r *UserRepository) UpdateUser(user *models.User) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Save(user).Error
}

// FindUsersWithRoles finds users and preloads their roles
func (r *UserRepository) FindUsersWithRoles(users *[]models.User) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Preload("Roles").Preload("Roles.Permissions").Find(users).Error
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
		return err
	}

	if count > 0 {
		return fmt.Errorf("user already has this role")
	}

	// Create the association
	return db.Exec("INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)", userID, roleID).Error
}

// DetachRole detaches a role from a user
func (r *UserRepository) DetachRole(userID, roleID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Exec("DELETE FROM user_roles WHERE user_id = ? AND role_id = ?", userID, roleID).Error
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

	return roles, err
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

	return count > 0, err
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

	return count > 0, err
}

// ActivateUser activates a user account
func (r *UserRepository) ActivateUser(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.User{}).Where("id = ?", userID).Update("is_active", true).Error
}

// DeactivateUser deactivates a user account
func (r *UserRepository) DeactivateUser(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.User{}).Where("id = ?", userID).Update("is_active", false).Error
}

// VerifyEmail marks a user's email as verified
func (r *UserRepository) VerifyEmail(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.User{}).Where("id = ?", userID).Update("email_verified_at", "NOW()").Error
}

// UpdateLastLogin updates the user's last login timestamp
func (r *UserRepository) UpdateLastLogin(userID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.User{}).Where("id = ?", userID).Update("last_login_at", "NOW()").Error
}
