package seeders

import (
	"errors"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/database/factories"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// UserSeeder seeds initial user data
type UserSeeder struct {
	*BaseSeeder
	factoryManager *factories.FactoryManager
}

// NewUserSeeder creates a new user seeder
func NewUserSeeder(log logger.Logger) *UserSeeder {
	return &UserSeeder{
		BaseSeeder:     NewBaseSeeder("UserSeeder", log),
		factoryManager: factories.NewFactoryManager(),
	}
}

// SetFactoryManager sets the factory manager
func (s *UserSeeder) SetFactoryManager(fm *factories.FactoryManager) {
	s.factoryManager = fm
}

// Run executes the user seeder
func (s *UserSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Starting user seeding...")

	// Set database connection for factory manager
	s.factoryManager.SetDB(db)

	// Check if admin user already exists
	var adminUser models.User
	err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error
	if err == nil {
		s.LogInfo("Admin user already exists, skipping creation")
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// Create admin user using factory
		admin, err := s.factoryManager.Make("User", map[string]interface{}{
			"Name":            "Administrator",
			"Email":           "admin@example.com",
			"Password":        "admin123", // Will be hashed by model
			"IsActive":        true,
			"IsEmailVerified": true,
		})
		if err != nil {
			s.LogError("Failed to create admin user", logger.ErrorField(err))
			return err
		}

		// Convert to User model
		adminModel, ok := admin.(*models.User)
		if !ok {
			s.LogError("Failed to convert admin user to model")
			return errors.New("failed to convert admin user to model")
		}

		if err := db.Create(adminModel).Error; err != nil {
			s.LogError("Failed to save admin user", logger.ErrorField(err))
			return err
		}

		s.LogInfo("Admin user created successfully", logger.String("email", adminModel.Email))
	} else {
		s.LogError("Failed to check for existing admin user", logger.ErrorField(err))
		return err
	}

	// Check if test users already exist
	var userCount int64
	db.Model(&models.User{}).Where("email LIKE ?", "user%@example.com").Count(&userCount)

	if userCount > 0 {
		s.LogInfo("Test users already exist, skipping creation", logger.Int64("count", userCount))
	} else {
		// Create test users using factory with count
		userFactory, exists := s.factoryManager.Get("User")
		if !exists {
			s.LogError("User factory not found")
			return errors.New("user factory not found")
		}

		testUsersInterface, err := userFactory.Count(10).Make(map[string]interface{}{
			"IsActive":        true,
			"IsEmailVerified": true,
		})
		if err != nil {
			s.LogError("Failed to create test users", logger.ErrorField(err))
			return err
		}

		// Convert to slice of User models
		testUsers, ok := testUsersInterface.([]interface{})
		if !ok {
			s.LogError("Failed to convert test users to slice")
			return errors.New("failed to convert test users to slice")
		}

		for _, userInterface := range testUsers {
			user, ok := userInterface.(*models.User)
			if !ok {
				s.LogError("Failed to convert test user to model")
				return errors.New("failed to convert test user to model")
			}

			if err := db.Create(user).Error; err != nil {
				s.LogError("Failed to save test user", logger.ErrorField(err), logger.String("email", user.Email))
				return err
			}
		}

		s.LogInfo("Test users created successfully", logger.Int("count", len(testUsers)))
	}

	// Create some users with different states
	specialUsers := []map[string]interface{}{
		{
			"Name":            "Inactive User",
			"Email":           "inactive@example.com",
			"Password":        "password123",
			"IsActive":        false,
			"IsEmailVerified": false,
		},
		{
			"Name":            "Unverified User",
			"Email":           "unverified@example.com",
			"Password":        "password123",
			"IsActive":        true,
			"IsEmailVerified": false,
		},
		{
			"Name":            "Premium User",
			"Email":           "premium@example.com",
			"Password":        "password123",
			"IsActive":        true,
			"IsEmailVerified": true,
		},
	}

	for _, userData := range specialUsers {
		var existingUser models.User
		err := db.Where("email = ?", userData["Email"]).First(&existingUser).Error
		if err == nil {
			s.LogInfo("Special user already exists", logger.String("email", userData["Email"].(string)))
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			s.LogError("Failed to check for existing special user", logger.ErrorField(err))
			return err
		}

		user, err := s.factoryManager.Make("User", userData)
		if err != nil {
			s.LogError("Failed to create special user", logger.ErrorField(err))
			return err
		}

		// Convert to User model
		userModel, ok := user.(*models.User)
		if !ok {
			s.LogError("Failed to convert special user to model")
			return errors.New("failed to convert special user to model")
		}

		if err := db.Create(userModel).Error; err != nil {
			s.LogError("Failed to save special user", logger.ErrorField(err))
			return err
		}

		s.LogInfo("Special user created", logger.String("email", userModel.Email), logger.String("type", userData["Name"].(string)))
	}

	s.LogInfo("User seeding completed successfully")
	return nil
}

// Rollback removes seeded users
func (s *UserSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back user seeder...")

	// Remove test users created by this seeder
	testEmails := []string{
		"admin@example.com",
		"inactive@example.com",
		"unverified@example.com",
		"premium@example.com",
	}

	for _, email := range testEmails {
		if err := db.Where("email = ?", email).Delete(&models.User{}).Error; err != nil {
			s.LogError("Failed to remove user", logger.ErrorField(err), logger.String("email", email))
		}
	}

	// Remove users with test email pattern
	if err := db.Where("email LIKE ?", "user%@example.com").Delete(&models.User{}).Error; err != nil {
		s.LogError("Failed to remove test users", logger.ErrorField(err))
	}

	s.LogInfo("User seeder rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *UserSeeder) GetDependencies() []string {
	return []string{"TenantSeeder", "RolePermissionSeeder"}
}
