package services

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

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

// UserService implements user business logic
type UserService struct {
	*BaseService
	userRepo  repositories.UserRepositoryInterface
	validator *validator.Validate
}

// NewUserService creates a new user service instance
func NewUserService(db *database.Database, logger logger.Logger, userRepo repositories.UserRepositoryInterface) UserServiceInterface {
	return &UserService{
		BaseService: NewBaseService(db, logger),
		userRepo:    userRepo,
		validator:   validator.New(),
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
