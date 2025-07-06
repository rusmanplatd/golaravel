package repositories

import (
	"fmt"
	"strings"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"gorm.io/gorm"
)

// TenantRepositoryInterface defines tenant-specific repository methods
type TenantRepositoryInterface interface {
	BaseRepositoryInterface
	FindBySlug(slug string) (*models.Tenant, error)
	FindByDomain(domain string) (*models.Tenant, error)
	FindActiveTenants() ([]models.Tenant, error)
	FindUserTenants(userID string) ([]models.Tenant, error)
	FindTenantUsers(tenantID string) ([]models.User, error)
	FindTenantUsersByRole(tenantID, role string) ([]models.User, error)
	AddUserToTenant(userID, tenantID, role, createdBy string) error
	RemoveUserFromTenant(userID, tenantID string) error
	UpdateUserRole(userID, tenantID, role, updatedBy string) error
	GetUserTenantRole(userID, tenantID string) (string, error)
	IsUserInTenant(userID, tenantID string) (bool, error)
	IsUserOwnerOfTenant(userID, tenantID string) (bool, error)
	IsUserAdminOfTenant(userID, tenantID string) (bool, error)
	ActivateUserInTenant(userID, tenantID string) error
	DeactivateUserInTenant(userID, tenantID string) error
	FindTenantWithUsers(tenantID string) (*models.Tenant, error)
	FindUserWithTenants(userID string) (*models.User, error)
	CountTenantUsers(tenantID string) (int64, error)
	CountUserTenants(userID string) (int64, error)
	CreateTenant(tenant *models.Tenant) error
	UpdateTenant(tenant *models.Tenant) error
	DeleteTenant(tenantID string) error
	SoftDeleteTenant(tenantID, deletedBy string) error
}

// TenantRepository implements tenant-specific repository methods
type TenantRepository struct {
	*BaseRepository
}

// NewTenantRepository creates a new tenant repository instance
func NewTenantRepository(db *database.Database) TenantRepositoryInterface {
	return &TenantRepository{
		BaseRepository: NewBaseRepository(db),
	}
}

// FindBySlug finds a tenant by slug
func (r *TenantRepository) FindBySlug(slug string) (*models.Tenant, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var tenant models.Tenant
	err := db.Where("slug = ? AND is_active = true AND (expires_at IS NULL OR expires_at > NOW())", slug).First(&tenant).Error
	if err != nil {
		return nil, err
	}

	return &tenant, nil
}

// FindByDomain finds a tenant by domain
func (r *TenantRepository) FindByDomain(domain string) (*models.Tenant, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var tenant models.Tenant
	err := db.Where("domain = ? AND is_active = true AND (expires_at IS NULL OR expires_at > NOW())", domain).First(&tenant).Error
	if err != nil {
		return nil, err
	}

	return &tenant, nil
}

// FindActiveTenants finds all active tenants
func (r *TenantRepository) FindActiveTenants() ([]models.Tenant, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var tenants []models.Tenant
	err := db.Where("is_active = true AND (expires_at IS NULL OR expires_at > NOW())").Find(&tenants).Error
	return tenants, err
}

// FindUserTenants finds all tenants for a user
func (r *TenantRepository) FindUserTenants(userID string) ([]models.Tenant, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var tenants []models.Tenant
	err := db.Joins("JOIN user_tenants ON tenants.id = user_tenants.tenant_id").
		Where("user_tenants.user_id = ? AND user_tenants.is_active = true AND tenants.is_active = true", userID).
		Find(&tenants).Error
	return tenants, err
}

// FindTenantUsers finds all users for a tenant
func (r *TenantRepository) FindTenantUsers(tenantID string) ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	err := db.Joins("JOIN user_tenants ON users.id = user_tenants.user_id").
		Where("user_tenants.tenant_id = ? AND user_tenants.is_active = true", tenantID).
		Find(&users).Error
	return users, err
}

// FindTenantUsersByRole finds users in a tenant with a specific role
func (r *TenantRepository) FindTenantUsersByRole(tenantID, role string) ([]models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var users []models.User
	err := db.Joins("JOIN user_tenants ON users.id = user_tenants.user_id").
		Where("user_tenants.tenant_id = ? AND user_tenants.role = ? AND user_tenants.is_active = true", tenantID, role).
		Find(&users).Error
	return users, err
}

// AddUserToTenant adds a user to a tenant with a specific role
func (r *TenantRepository) AddUserToTenant(userID, tenantID, role, createdBy string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Check if association already exists
	var count int64
	err := db.Table("user_tenants").Where("user_id = ? AND tenant_id = ?", userID, tenantID).Count(&count).Error
	if err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("user already belongs to this tenant")
	}

	// Create the association
	userTenant := models.UserTenant{
		UserID:    userID,
		TenantID:  tenantID,
		Role:      role,
		IsActive:  true,
		CreatedBy: createdBy,
		UpdatedBy: createdBy,
	}

	return db.Create(&userTenant).Error
}

// RemoveUserFromTenant removes a user from a tenant
func (r *TenantRepository) RemoveUserFromTenant(userID, tenantID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Where("user_id = ? AND tenant_id = ?", userID, tenantID).Delete(&models.UserTenant{}).Error
}

// UpdateUserRole updates a user's role in a tenant
func (r *TenantRepository) UpdateUserRole(userID, tenantID, role, updatedBy string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.UserTenant{}).
		Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		Updates(map[string]interface{}{
			"role":       role,
			"updated_by": updatedBy,
		}).Error
}

// GetUserTenantRole gets a user's role in a tenant
func (r *TenantRepository) GetUserTenantRole(userID, tenantID string) (string, error) {
	db := r.GetDB()
	if db == nil {
		return "", fmt.Errorf("database connection not available")
	}

	var userTenant models.UserTenant
	err := db.Where("user_id = ? AND tenant_id = ? AND is_active = true", userID, tenantID).First(&userTenant).Error
	if err != nil {
		return "", err
	}

	return userTenant.Role, nil
}

// IsUserInTenant checks if a user belongs to a tenant
func (r *TenantRepository) IsUserInTenant(userID, tenantID string) (bool, error) {
	db := r.GetDB()
	if db == nil {
		return false, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Table("user_tenants").
		Where("user_id = ? AND tenant_id = ? AND is_active = true", userID, tenantID).
		Count(&count).Error

	return count > 0, err
}

// IsUserOwnerOfTenant checks if a user is an owner of a tenant
func (r *TenantRepository) IsUserOwnerOfTenant(userID, tenantID string) (bool, error) {
	role, err := r.GetUserTenantRole(userID, tenantID)
	if err != nil {
		return false, err
	}
	return role == "owner", nil
}

// IsUserAdminOfTenant checks if a user is an admin of a tenant
func (r *TenantRepository) IsUserAdminOfTenant(userID, tenantID string) (bool, error) {
	role, err := r.GetUserTenantRole(userID, tenantID)
	if err != nil {
		return false, err
	}
	return role == "owner" || role == "admin", nil
}

// ActivateUserInTenant activates a user in a tenant
func (r *TenantRepository) ActivateUserInTenant(userID, tenantID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.UserTenant{}).
		Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		Update("is_active", true).Error
}

// DeactivateUserInTenant deactivates a user in a tenant
func (r *TenantRepository) DeactivateUserInTenant(userID, tenantID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.UserTenant{}).
		Where("user_id = ? AND tenant_id = ?", userID, tenantID).
		Update("is_active", false).Error
}

// FindTenantWithUsers finds a tenant with its users
func (r *TenantRepository) FindTenantWithUsers(tenantID string) (*models.Tenant, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var tenant models.Tenant
	err := db.Preload("Users").Where("id = ?", tenantID).First(&tenant).Error
	if err != nil {
		return nil, err
	}

	return &tenant, nil
}

// FindUserWithTenants finds a user with their tenants
func (r *TenantRepository) FindUserWithTenants(userID string) (*models.User, error) {
	db := r.GetDB()
	if db == nil {
		return nil, fmt.Errorf("database connection not available")
	}

	var user models.User
	err := db.Preload("Tenants").Where("id = ?", userID).First(&user).Error
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// CountTenantUsers counts the number of users in a tenant
func (r *TenantRepository) CountTenantUsers(tenantID string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Table("user_tenants").
		Where("tenant_id = ? AND is_active = true", tenantID).
		Count(&count).Error
	return count, err
}

// CountUserTenants counts the number of tenants a user belongs to
func (r *TenantRepository) CountUserTenants(userID string) (int64, error) {
	db := r.GetDB()
	if db == nil {
		return 0, fmt.Errorf("database connection not available")
	}

	var count int64
	err := db.Table("user_tenants").
		Where("user_id = ? AND is_active = true", userID).
		Count(&count).Error
	return count, err
}

// CreateTenant creates a new tenant
func (r *TenantRepository) CreateTenant(tenant *models.Tenant) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Ensure slug is lowercase and URL-friendly
	tenant.Slug = strings.ToLower(tenant.Slug)
	return db.Create(tenant).Error
}

// UpdateTenant updates an existing tenant
func (r *TenantRepository) UpdateTenant(tenant *models.Tenant) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Save(tenant).Error
}

// DeleteTenant hard deletes a tenant
func (r *TenantRepository) DeleteTenant(tenantID string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// Delete all user-tenant associations
		if err := tx.Where("tenant_id = ?", tenantID).Delete(&models.UserTenant{}).Error; err != nil {
			return err
		}

		// Delete the tenant
		return tx.Delete(&models.Tenant{}, "id = ?", tenantID).Error
	})
}

// SoftDeleteTenant soft deletes a tenant
func (r *TenantRepository) SoftDeleteTenant(tenantID, deletedBy string) error {
	db := r.GetDB()
	if db == nil {
		return fmt.Errorf("database connection not available")
	}

	return db.Model(&models.Tenant{}).
		Where("id = ?", tenantID).
		Updates(map[string]interface{}{
			"deleted_at": gorm.Expr("NOW()"),
			"deleted_by": deletedBy,
		}).Error
}
