package factories

import (
	"fmt"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"gorm.io/gorm"
)

// UserFactory creates User model instances for testing and seeding
type UserFactory struct {
	*database.Factory
}

// NewUserFactory creates a new user factory instance
func NewUserFactory(db *gorm.DB) *UserFactory {
	// Create base factory
	baseFactory := database.NewFactory(&models.User{}, db)

	// Define default attributes using the existing faker functions
	baseFactory.Define(func() map[string]interface{} {
		return map[string]interface{}{
			"Name":     database.FakeName(),
			"Email":    database.FakeEmail(),
			"Password": "password123", // Will be hashed by model
			"IsActive": true,
		}
	})

	// Define states
	baseFactory.State("admin", map[string]interface{}{
		"Name":     "Admin User",
		"Email":    "admin@example.com",
		"IsActive": true,
	})

	baseFactory.State("inactive", map[string]interface{}{
		"IsActive": false,
	})

	baseFactory.State("unverified", map[string]interface{}{
		"EmailVerifiedAt": nil,
	})

	return &UserFactory{
		Factory: baseFactory,
	}
}

// Admin creates an admin user
func (f *UserFactory) Admin() *UserFactory {
	f.AsState("admin")
	return f
}

// Inactive creates an inactive user
func (f *UserFactory) Inactive() *UserFactory {
	f.AsState("inactive")
	return f
}

// Unverified creates an unverified user
func (f *UserFactory) Unverified() *UserFactory {
	f.AsState("unverified")
	return f
}

// WithEmail creates a user with a specific email
func (f *UserFactory) WithEmail(email string) *UserFactory {
	f.With(map[string]interface{}{
		"Email": email,
	})
	return f
}

// WithName creates a user with a specific name
func (f *UserFactory) WithName(name string) *UserFactory {
	f.With(map[string]interface{}{
		"Name": name,
	})
	return f
}

// CreateUser creates a single user instance
func (f *UserFactory) CreateUser() (*models.User, error) {
	result, err := f.Create()
	if err != nil {
		return nil, err
	}
	return result.(*models.User), nil
}

// CreateUsers creates multiple user instances
func (f *UserFactory) CreateUsers(count int) ([]*models.User, error) {
	f.Count(count)
	result, err := f.Create()
	if err != nil {
		return nil, err
	}

	// Convert result to slice of users
	users := make([]*models.User, count)
	switch v := result.(type) {
	case []*models.User:
		return v, nil
	case []interface{}:
		for i, item := range v {
			users[i] = item.(*models.User)
		}
		return users, nil
	default:
		return nil, fmt.Errorf("unexpected result type")
	}
}

// MakeUser creates a user instance without saving to database
func (f *UserFactory) MakeUser() (*models.User, error) {
	result, err := f.Make()
	if err != nil {
		return nil, err
	}
	return result.(*models.User), nil
}

// MakeUsers creates multiple user instances without saving to database
func (f *UserFactory) MakeUsers(count int) ([]*models.User, error) {
	f.Count(count)
	result, err := f.Make()
	if err != nil {
		return nil, err
	}

	// Convert result to slice of users
	users := make([]*models.User, count)
	switch v := result.(type) {
	case []*models.User:
		return v, nil
	case []interface{}:
		for i, item := range v {
			users[i] = item.(*models.User)
		}
		return users, nil
	default:
		return nil, fmt.Errorf("unexpected result type")
	}
}
