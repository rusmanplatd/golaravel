package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// TenantServiceInterface defines tenant service methods
type TenantServiceInterface interface {
	BaseServiceInterface
	CreateTenant(req *CreateTenantRequest, createdBy string) (*models.Tenant, error)
	UpdateTenant(tenantID string, req *UpdateTenantRequest, updatedBy string) (*models.Tenant, error)
	GetTenantByID(tenantID string) (*models.Tenant, error)
	GetTenantBySlug(slug string) (*models.Tenant, error)
	GetTenantByDomain(domain string) (*models.Tenant, error)
	GetActiveTenants() ([]models.Tenant, error)
	DeleteTenant(tenantID string, deletedBy string) error
	SoftDeleteTenant(tenantID string, deletedBy string) error
	AddUserToTenant(userID, tenantID, role, createdBy string) error
	RemoveUserFromTenant(userID, tenantID string) error
	UpdateUserRole(userID, tenantID, role, updatedBy string) error
	GetUserTenants(userID string) ([]models.Tenant, error)
	GetTenantUsers(tenantID string) ([]models.User, error)
	GetTenantUsersByRole(tenantID, role string) ([]models.User, error)
	IsUserInTenant(userID, tenantID string) (bool, error)
	IsUserOwnerOfTenant(userID, tenantID string) (bool, error)
	IsUserAdminOfTenant(userID, tenantID string) (bool, error)
	GetUserTenantRole(userID, tenantID string) (string, error)
	ActivateUserInTenant(userID, tenantID string) error
	DeactivateUserInTenant(userID, tenantID string) error
	GetTenantWithUsers(tenantID string) (*models.Tenant, error)
	GetUserWithTenants(userID string) (*models.User, error)
	CountTenantUsers(tenantID string) (int64, error)
	CountUserTenants(userID string) (int64, error)
	ValidateTenantAccess(userID, tenantID string) error
	ValidateTenantOwnership(userID, tenantID string) error
	ValidateTenantAdminAccess(userID, tenantID string) error
	GenerateUniqueSlug(name string) (string, error)
}

// Request DTOs
type CreateTenantRequest struct {
	Name        string     `json:"name" validate:"required,min=2,max=255"`
	Slug        string     `json:"slug,omitempty" validate:"omitempty,min=2,max=255,alphanum"`
	Domain      string     `json:"domain,omitempty" validate:"omitempty,fqdn"`
	Description string     `json:"description,omitempty" validate:"omitempty,max=1000"`
	Logo        string     `json:"logo,omitempty" validate:"omitempty,url"`
	Settings    string     `json:"settings,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type UpdateTenantRequest struct {
	Name        *string    `json:"name,omitempty" validate:"omitempty,min=2,max=255"`
	Slug        *string    `json:"slug,omitempty" validate:"omitempty,min=2,max=255,alphanum"`
	Domain      *string    `json:"domain,omitempty" validate:"omitempty,fqdn"`
	Description *string    `json:"description,omitempty" validate:"omitempty,max=1000"`
	Logo        *string    `json:"logo,omitempty" validate:"omitempty,url"`
	Settings    *string    `json:"settings,omitempty"`
	IsActive    *bool      `json:"is_active,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
}

type AddUserToTenantRequest struct {
	UserID string `json:"user_id" validate:"required"`
	Role   string `json:"role" validate:"required,oneof=owner admin member viewer"`
}

type UpdateUserRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=owner admin member viewer"`
}

// TenantService implements tenant service methods
type TenantService struct {
	*BaseService
	tenantRepo repositories.TenantRepositoryInterface
	userRepo   repositories.UserRepositoryInterface
	validator  *validator.Validate
}

// NewTenantService creates a new tenant service instance
func NewTenantService(
	db *database.Database,
	logger logger.Logger,
	tenantRepo repositories.TenantRepositoryInterface,
	userRepo repositories.UserRepositoryInterface,
) TenantServiceInterface {
	return &TenantService{
		BaseService: NewBaseService(db, logger),
		tenantRepo:  tenantRepo,
		userRepo:    userRepo,
		validator:   validator.New(),
	}
}

// CreateTenant creates a new tenant
func (s *TenantService) CreateTenant(req *CreateTenantRequest, createdBy string) (*models.Tenant, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for tenant creation")
	}

	// Generate slug if not provided
	slug := req.Slug
	if slug == "" {
		var err error
		slug, err = s.GenerateUniqueSlug(req.Name)
		if err != nil {
			return nil, s.HandleError(err, "failed to generate unique slug")
		}
	} else {
		// Validate slug uniqueness
		existing, err := s.tenantRepo.FindBySlug(slug)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, s.HandleError(err, "failed to check slug uniqueness")
		}
		if existing != nil {
			return nil, fmt.Errorf("slug already exists")
		}
	}

	// Check domain uniqueness if provided
	if req.Domain != "" {
		existing, err := s.tenantRepo.FindByDomain(req.Domain)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, s.HandleError(err, "failed to check domain uniqueness")
		}
		if existing != nil {
			return nil, fmt.Errorf("domain already exists")
		}
	}

	// Create tenant
	tenant := &models.Tenant{
		Name:        req.Name,
		Slug:        slug,
		Domain:      req.Domain,
		Description: req.Description,
		Logo:        req.Logo,
		IsActive:    true,
		Settings:    req.Settings,
		ExpiresAt:   req.ExpiresAt,
	}
	tenant.CreatedBy = createdBy
	tenant.UpdatedBy = createdBy

	if err := s.tenantRepo.CreateTenant(tenant); err != nil {
		return nil, s.HandleError(err, "failed to create tenant")
	}

	// Add creator as owner
	if err := s.tenantRepo.AddUserToTenant(createdBy, tenant.ID, "owner", createdBy); err != nil {
		s.LogWarning("Failed to add creator as owner", logger.String("tenant_id", tenant.ID), logger.String("user_id", createdBy), logger.ErrorField(err))
	}

	s.LogInfo("Tenant created successfully", logger.String("tenant_id", tenant.ID), logger.String("name", tenant.Name))
	return tenant, nil
}

// UpdateTenant updates an existing tenant
func (s *TenantService) UpdateTenant(tenantID string, req *UpdateTenantRequest, updatedBy string) (*models.Tenant, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for tenant update")
	}

	// Find existing tenant
	tenant, err := s.GetTenantByID(tenantID)
	if err != nil {
		return nil, err
	}

	// Check slug uniqueness if provided
	if req.Slug != nil && *req.Slug != tenant.Slug {
		existing, err := s.tenantRepo.FindBySlug(*req.Slug)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, s.HandleError(err, "failed to check slug uniqueness")
		}
		if existing != nil {
			return nil, fmt.Errorf("slug already exists")
		}
		tenant.Slug = *req.Slug
	}

	// Check domain uniqueness if provided
	if req.Domain != nil && *req.Domain != tenant.Domain {
		existing, err := s.tenantRepo.FindByDomain(*req.Domain)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, s.HandleError(err, "failed to check domain uniqueness")
		}
		if existing != nil {
			return nil, fmt.Errorf("domain already exists")
		}
		tenant.Domain = *req.Domain
	}

	// Update fields if provided
	if req.Name != nil {
		tenant.Name = *req.Name
	}
	if req.Description != nil {
		tenant.Description = *req.Description
	}
	if req.Logo != nil {
		tenant.Logo = *req.Logo
	}
	if req.Settings != nil {
		tenant.Settings = *req.Settings
	}
	if req.IsActive != nil {
		tenant.IsActive = *req.IsActive
	}
	if req.ExpiresAt != nil {
		tenant.ExpiresAt = req.ExpiresAt
	}

	tenant.UpdatedBy = updatedBy

	if err := s.tenantRepo.UpdateTenant(tenant); err != nil {
		return nil, s.HandleError(err, "failed to update tenant")
	}

	s.LogInfo("Tenant updated successfully", logger.String("tenant_id", tenant.ID), logger.String("name", tenant.Name))
	return tenant, nil
}

// GetTenantByID retrieves a tenant by ID
func (s *TenantService) GetTenantByID(tenantID string) (*models.Tenant, error) {
	var tenant models.Tenant
	if err := s.tenantRepo.FindByID(tenantID, &tenant); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("tenant not found")
		}
		return nil, s.HandleError(err, "failed to find tenant")
	}
	return &tenant, nil
}

// GetTenantBySlug retrieves a tenant by slug
func (s *TenantService) GetTenantBySlug(slug string) (*models.Tenant, error) {
	tenant, err := s.tenantRepo.FindBySlug(slug)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("tenant not found")
		}
		return nil, s.HandleError(err, "failed to find tenant")
	}
	return tenant, nil
}

// GetTenantByDomain retrieves a tenant by domain
func (s *TenantService) GetTenantByDomain(domain string) (*models.Tenant, error) {
	tenant, err := s.tenantRepo.FindByDomain(domain)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("tenant not found")
		}
		return nil, s.HandleError(err, "failed to find tenant")
	}
	return tenant, nil
}

// GetActiveTenants retrieves all active tenants
func (s *TenantService) GetActiveTenants() ([]models.Tenant, error) {
	tenants, err := s.tenantRepo.FindActiveTenants()
	if err != nil {
		return nil, s.HandleError(err, "failed to get active tenants")
	}
	return tenants, nil
}

// DeleteTenant hard deletes a tenant
func (s *TenantService) DeleteTenant(tenantID string, deletedBy string) error {
	// Check if tenant exists
	if _, err := s.GetTenantByID(tenantID); err != nil {
		return err
	}

	if err := s.tenantRepo.DeleteTenant(tenantID); err != nil {
		return s.HandleError(err, "failed to delete tenant")
	}

	s.LogInfo("Tenant deleted successfully", logger.String("tenant_id", tenantID), logger.String("deleted_by", deletedBy))
	return nil
}

// SoftDeleteTenant soft deletes a tenant
func (s *TenantService) SoftDeleteTenant(tenantID string, deletedBy string) error {
	// Check if tenant exists
	if _, err := s.GetTenantByID(tenantID); err != nil {
		return err
	}

	if err := s.tenantRepo.SoftDeleteTenant(tenantID, deletedBy); err != nil {
		return s.HandleError(err, "failed to soft delete tenant")
	}

	s.LogInfo("Tenant soft deleted successfully", logger.String("tenant_id", tenantID), logger.String("deleted_by", deletedBy))
	return nil
}

// AddUserToTenant adds a user to a tenant with a specific role
func (s *TenantService) AddUserToTenant(userID, tenantID, role, createdBy string) error {
	// Validate role
	validRoles := []string{"owner", "admin", "member", "viewer"}
	isValidRole := false
	for _, validRole := range validRoles {
		if role == validRole {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		return fmt.Errorf("invalid role: %s", role)
	}

	// Check if user exists
	var user models.User
	if err := s.userRepo.FindByID(userID, &user); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("user not found")
		}
		return s.HandleError(err, "failed to find user")
	}

	// Check if tenant exists
	if _, err := s.GetTenantByID(tenantID); err != nil {
		return err
	}

	if err := s.tenantRepo.AddUserToTenant(userID, tenantID, role, createdBy); err != nil {
		return s.HandleError(err, "failed to add user to tenant")
	}

	s.LogInfo("User added to tenant successfully", logger.String("user_id", userID), logger.String("tenant_id", tenantID), logger.String("role", role))
	return nil
}

// RemoveUserFromTenant removes a user from a tenant
func (s *TenantService) RemoveUserFromTenant(userID, tenantID string) error {
	// Check if user is in tenant
	isInTenant, err := s.tenantRepo.IsUserInTenant(userID, tenantID)
	if err != nil {
		return s.HandleError(err, "failed to check user tenant membership")
	}
	if !isInTenant {
		return fmt.Errorf("user is not a member of this tenant")
	}

	if err := s.tenantRepo.RemoveUserFromTenant(userID, tenantID); err != nil {
		return s.HandleError(err, "failed to remove user from tenant")
	}

	s.LogInfo("User removed from tenant successfully", logger.String("user_id", userID), logger.String("tenant_id", tenantID))
	return nil
}

// UpdateUserRole updates a user's role in a tenant
func (s *TenantService) UpdateUserRole(userID, tenantID, role, updatedBy string) error {
	// Validate role
	validRoles := []string{"owner", "admin", "member", "viewer"}
	isValidRole := false
	for _, validRole := range validRoles {
		if role == validRole {
			isValidRole = true
			break
		}
	}
	if !isValidRole {
		return fmt.Errorf("invalid role: %s", role)
	}

	// Check if user is in tenant
	isInTenant, err := s.tenantRepo.IsUserInTenant(userID, tenantID)
	if err != nil {
		return s.HandleError(err, "failed to check user tenant membership")
	}
	if !isInTenant {
		return fmt.Errorf("user is not a member of this tenant")
	}

	if err := s.tenantRepo.UpdateUserRole(userID, tenantID, role, updatedBy); err != nil {
		return s.HandleError(err, "failed to update user role")
	}

	s.LogInfo("User role updated successfully", logger.String("user_id", userID), logger.String("tenant_id", tenantID), logger.String("role", role))
	return nil
}

// GetUserTenants retrieves all tenants for a user
func (s *TenantService) GetUserTenants(userID string) ([]models.Tenant, error) {
	tenants, err := s.tenantRepo.FindUserTenants(userID)
	if err != nil {
		return nil, s.HandleError(err, "failed to get user tenants")
	}
	return tenants, nil
}

// GetTenantUsers retrieves all users for a tenant
func (s *TenantService) GetTenantUsers(tenantID string) ([]models.User, error) {
	users, err := s.tenantRepo.FindTenantUsers(tenantID)
	if err != nil {
		return nil, s.HandleError(err, "failed to get tenant users")
	}
	return users, nil
}

// GetTenantUsersByRole retrieves users in a tenant with a specific role
func (s *TenantService) GetTenantUsersByRole(tenantID, role string) ([]models.User, error) {
	users, err := s.tenantRepo.FindTenantUsersByRole(tenantID, role)
	if err != nil {
		return nil, s.HandleError(err, "failed to get tenant users by role")
	}
	return users, nil
}

// IsUserInTenant checks if a user belongs to a tenant
func (s *TenantService) IsUserInTenant(userID, tenantID string) (bool, error) {
	return s.tenantRepo.IsUserInTenant(userID, tenantID)
}

// IsUserOwnerOfTenant checks if a user is an owner of a tenant
func (s *TenantService) IsUserOwnerOfTenant(userID, tenantID string) (bool, error) {
	return s.tenantRepo.IsUserOwnerOfTenant(userID, tenantID)
}

// IsUserAdminOfTenant checks if a user is an admin of a tenant
func (s *TenantService) IsUserAdminOfTenant(userID, tenantID string) (bool, error) {
	return s.tenantRepo.IsUserAdminOfTenant(userID, tenantID)
}

// GetUserTenantRole gets a user's role in a tenant
func (s *TenantService) GetUserTenantRole(userID, tenantID string) (string, error) {
	return s.tenantRepo.GetUserTenantRole(userID, tenantID)
}

// ActivateUserInTenant activates a user in a tenant
func (s *TenantService) ActivateUserInTenant(userID, tenantID string) error {
	return s.tenantRepo.ActivateUserInTenant(userID, tenantID)
}

// DeactivateUserInTenant deactivates a user in a tenant
func (s *TenantService) DeactivateUserInTenant(userID, tenantID string) error {
	return s.tenantRepo.DeactivateUserInTenant(userID, tenantID)
}

// GetTenantWithUsers retrieves a tenant with its users
func (s *TenantService) GetTenantWithUsers(tenantID string) (*models.Tenant, error) {
	return s.tenantRepo.FindTenantWithUsers(tenantID)
}

// GetUserWithTenants retrieves a user with their tenants
func (s *TenantService) GetUserWithTenants(userID string) (*models.User, error) {
	return s.tenantRepo.FindUserWithTenants(userID)
}

// CountTenantUsers counts the number of users in a tenant
func (s *TenantService) CountTenantUsers(tenantID string) (int64, error) {
	return s.tenantRepo.CountTenantUsers(tenantID)
}

// CountUserTenants counts the number of tenants a user belongs to
func (s *TenantService) CountUserTenants(userID string) (int64, error) {
	return s.tenantRepo.CountUserTenants(userID)
}

// ValidateTenantAccess validates that a user has access to a tenant
func (s *TenantService) ValidateTenantAccess(userID, tenantID string) error {
	isInTenant, err := s.tenantRepo.IsUserInTenant(userID, tenantID)
	if err != nil {
		return s.HandleError(err, "failed to check tenant access")
	}
	if !isInTenant {
		return fmt.Errorf("access denied: user is not a member of this tenant")
	}
	return nil
}

// ValidateTenantOwnership validates that a user is an owner of a tenant
func (s *TenantService) ValidateTenantOwnership(userID, tenantID string) error {
	isOwner, err := s.tenantRepo.IsUserOwnerOfTenant(userID, tenantID)
	if err != nil {
		return s.HandleError(err, "failed to check tenant ownership")
	}
	if !isOwner {
		return fmt.Errorf("access denied: user is not an owner of this tenant")
	}
	return nil
}

// ValidateTenantAdminAccess validates that a user has admin access to a tenant
func (s *TenantService) ValidateTenantAdminAccess(userID, tenantID string) error {
	isAdmin, err := s.tenantRepo.IsUserAdminOfTenant(userID, tenantID)
	if err != nil {
		return s.HandleError(err, "failed to check tenant admin access")
	}
	if !isAdmin {
		return fmt.Errorf("access denied: user is not an admin of this tenant")
	}
	return nil
}

// GenerateUniqueSlug generates a unique slug based on the name
func (s *TenantService) GenerateUniqueSlug(name string) (string, error) {
	baseSlug := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	slug := baseSlug
	counter := 1

	for {
		existing, err := s.tenantRepo.FindBySlug(slug)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return slug, nil
			}
			return "", s.HandleError(err, "failed to check slug uniqueness")
		}
		if existing == nil {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", baseSlug, counter)
		counter++
	}
}
