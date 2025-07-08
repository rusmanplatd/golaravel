package seeders

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// UserSeeder handles seeding of users
type UserSeeder struct {
	logger logger.Logger
}

// NewUserSeeder creates a new user seeder
func NewUserSeeder(logger logger.Logger) *UserSeeder {
	return &UserSeeder{
		logger: logger,
	}
}

// Run executes the user seeder
func (us *UserSeeder) Run(db *gorm.DB) error {
	us.logger.Info("Starting user seeding...")

	// Get default tenant
	var defaultTenant models.Tenant
	if err := db.Where("slug = ?", "default").First(&defaultTenant).Error; err != nil {
		return fmt.Errorf("default tenant not found: %w", err)
	}

	// Get super admin role
	var superAdminRole models.Role
	if err := db.Where("name = ?", "super_admin").First(&superAdminRole).Error; err != nil {
		return fmt.Errorf("super admin role not found: %w", err)
	}

	// Get admin role
	var adminRole models.Role
	if err := db.Where("name = ?", "admin").First(&adminRole).Error; err != nil {
		return fmt.Errorf("admin role not found: %w", err)
	}

	// Get user role
	var userRole models.Role
	if err := db.Where("name = ?", "user").First(&userRole).Error; err != nil {
		return fmt.Errorf("user role not found: %w", err)
	}

	// Create users with more realistic and diverse data
	users := []struct {
		user   models.User
		roleID string
	}{
		{
			user: models.User{
				Name:     "System Administrator",
				Email:    "admin@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: superAdminRole.ID,
		},
		{
			user: models.User{
				Name:     "John Doe",
				Email:    "john.doe@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: adminRole.ID,
		},
		{
			user: models.User{
				Name:     "Jane Smith",
				Email:    "jane.smith@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: adminRole.ID,
		},
		{
			user: models.User{
				Name:     "Alice Johnson",
				Email:    "alice.johnson@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Bob Wilson",
				Email:    "bob.wilson@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Carol Davis",
				Email:    "carol.davis@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "David Miller",
				Email:    "david.miller@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Eva Rodriguez",
				Email:    "eva.rodriguez@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Frank Thompson",
				Email:    "frank.thompson@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Grace Lee",
				Email:    "grace.lee@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Test User",
				Email:    "test@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Demo User",
				Email:    "demo@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: true,
			},
			roleID: userRole.ID,
		},
		{
			user: models.User{
				Name:     "Inactive User",
				Email:    "inactive@example.com",
				Password: "$2a$10$48rdgaQePV81cYfwrEWir.x9Em25s05WVOm.jhhIiMVtvW8a7JNyO", // "password123"
				IsActive: false,
			},
			roleID: userRole.ID,
		},
	}

	for _, userData := range users {
		var existingUser models.User
		err := db.Where("email = ?", userData.user.Email).First(&existingUser).Error
		if err == nil {
			continue // User already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing user: %w", err)
		}

		user := userData.user
		user.ID = ulid.Make().String()
		user.CreatedBy = "system"
		user.UpdatedBy = "system"

		// Set email verification
		now := time.Now()
		user.EmailVerifiedAt = &now

		if err := db.Create(&user).Error; err != nil {
			return fmt.Errorf("failed to create user %s: %w", user.Name, err)
		}

		// Assign role to user
		userRole := models.UserRole{
			UserID: user.ID,
			RoleID: userData.roleID,
		}
		if err := db.Create(&userRole).Error; err != nil {
			return fmt.Errorf("failed to assign role to user %s: %w", user.Name, err)
		}

		// Associate user with default tenant
		userTenant := models.UserTenant{
			UserID:   user.ID,
			TenantID: defaultTenant.ID,
			Role:     "member",
			IsActive: true,
			JoinedAt: time.Now(),
		}
		userTenant.CreatedBy = user.ID
		userTenant.UpdatedBy = user.ID

		// Set admin user as owner of default tenant
		if user.Email == "admin@example.com" {
			userTenant.Role = "owner"
		}

		if err := db.Create(&userTenant).Error; err != nil {
			return fmt.Errorf("failed to associate user %s with default tenant: %w", user.Name, err)
		}

		us.logger.Info("User created successfully", logger.String("name", user.Name), logger.String("email", user.Email))
	}

	us.logger.Info("User seeding completed successfully")
	return nil
}
