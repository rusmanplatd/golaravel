package facades

import (
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/facades"
)

// UserFacade provides static access to user services
type UserFacade struct {
	*facades.FacadeRoot
}

// NewUserFacade creates a new User facade
func NewUserFacade() *UserFacade {
	return &UserFacade{
		FacadeRoot: facades.NewFacadeRoot("user.service"),
	}
}

// GetFacadeAccessor returns the service container binding key
func (f *UserFacade) GetFacadeAccessor() string {
	return "user.service"
}

// Global User facade instance
var User = NewUserFacade()

// GetUserByID retrieves a user by their ID
func GetUserByID(userID string) (*models.User, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return nil, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.GetUserByID(userID)
}

// GetUserByEmail retrieves a user by their email
func GetUserByEmail(email string) (*models.User, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return nil, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.GetUserByEmail(email)
}

// GetUsersWithPagination retrieves users with pagination
func GetUsersWithPagination(page, perPage int) (*repositories.PaginationResult, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return nil, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.GetUsersWithPagination(page, perPage)
}

// GetUsersWithCursor retrieves users with cursor-based pagination
func GetUsersWithCursor(cursor string, limit int) (*repositories.CursorPaginationResult, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return nil, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.GetUsersWithCursor(cursor, limit)
}

// UpdateUser updates an existing user
func UpdateUser(userID string, req *services.UpdateUserRequest) (*models.User, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return nil, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.UpdateUser(userID, req)
}

// ActivateUser activates a user account
func ActivateUser(userID string) error {
	instance, err := User.GetInstance()
	if err != nil {
		return err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.ActivateUser(userID)
}

// DeactivateUser deactivates a user account
func DeactivateUser(userID string) error {
	instance, err := User.GetInstance()
	if err != nil {
		return err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.DeactivateUser(userID)
}

// AssignRole assigns a role to a user
func AssignRole(userID, roleID string) error {
	instance, err := User.GetInstance()
	if err != nil {
		return err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.AssignRole(userID, roleID)
}

// RemoveRole removes a role from a user
func RemoveRole(userID, roleID string) error {
	instance, err := User.GetInstance()
	if err != nil {
		return err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.RemoveRole(userID, roleID)
}

// GetUserRoles retrieves all roles for a user
func GetUserRoles(userID string) ([]models.Role, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return nil, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.GetUserRoles(userID)
}

// HasRole checks if a user has a specific role
func HasRole(userID, roleName string) (bool, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return false, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.HasRole(userID, roleName)
}

// HasPermission checks if a user has a specific permission
func HasPermission(userID, permissionName string) (bool, error) {
	instance, err := User.GetInstance()
	if err != nil {
		return false, err
	}

	userService := instance.(services.UserServiceInterface)
	return userService.HasPermission(userID, permissionName)
}
