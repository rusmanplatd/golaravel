package seeders

import (
	"errors"
	"fmt"
	"log"
	"time"

	"gorm.io/gorm"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/database/factories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// ComprehensiveSeeder is a complete seeder that seeds all data models
type ComprehensiveSeeder struct {
	db *database.Database
}

// NewComprehensiveSeeder creates a new comprehensive seeder
func NewComprehensiveSeeder(db *database.Database) *ComprehensiveSeeder {
	return &ComprehensiveSeeder{
		db: db,
	}
}

// Run executes the comprehensive seeder
func (cs *ComprehensiveSeeder) Run() error {
	log.Println("Starting comprehensive database seeding...")

	// Get the GORM database instance
	gormDB := cs.db.Default()
	if gormDB == nil {
		return fmt.Errorf("failed to get database connection")
	}

	// Test database connection
	sqlDB, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("failed to get SQL database instance: %w", err)
	}

	if err := sqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Database connection verified successfully")

	// Create logger for seeders
	appLogger, err := logger.NewLogger(&logger.Config{
		Level:       logger.InfoLevel,
		Environment: "development",
		Channels:    make(map[string]logger.ChannelConfig),
	})
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// Run seeders in dependency order
	seeders := []struct {
		name   string
		seeder interface{ Run(*gorm.DB) error }
	}{
		{"RolePermissionSeeder", NewRolePermissionSeeder(appLogger)},
		{"TenantSeeder", NewTenantSeeder(appLogger)},
		{"UserSeeder", NewUserSeeder(appLogger)},
		{"OAuthSeeder", NewOAuthSeeder(appLogger)},
		{"NotificationSeeder", NewNotificationSeeder(appLogger)},
		{"ActivityLogSeeder", NewActivityLogSeeder(appLogger)},
	}

	for _, s := range seeders {
		log.Printf("Running seeder: %s", s.name)
		if err := s.seeder.Run(gormDB); err != nil {
			return fmt.Errorf("seeder %s failed: %w", s.name, err)
		}
		log.Printf("Completed seeder: %s", s.name)
	}

	log.Println("Comprehensive database seeding completed successfully")
	return nil
}

// SeedRolesAndPermissions seeds the basic roles and permissions
func SeedRolesAndPermissions(db *gorm.DB) error {
	log.Println("Seeding roles and permissions...")

	// Default permissions
	permissions := []models.Permission{
		{Name: "users.view", GuardName: "web", Description: "View users"},
		{Name: "users.create", GuardName: "web", Description: "Create users"},
		{Name: "users.edit", GuardName: "web", Description: "Edit users"},
		{Name: "users.delete", GuardName: "web", Description: "Delete users"},
		{Name: "roles.view", GuardName: "web", Description: "View roles"},
		{Name: "roles.create", GuardName: "web", Description: "Create roles"},
		{Name: "roles.edit", GuardName: "web", Description: "Edit roles"},
		{Name: "roles.delete", GuardName: "web", Description: "Delete roles"},
		{Name: "permissions.view", GuardName: "web", Description: "View permissions"},
		{Name: "permissions.create", GuardName: "web", Description: "Create permissions"},
		{Name: "permissions.edit", GuardName: "web", Description: "Edit permissions"},
		{Name: "permissions.delete", GuardName: "web", Description: "Delete permissions"},
		{Name: "tenants.view", GuardName: "web", Description: "View tenants"},
		{Name: "tenants.create", GuardName: "web", Description: "Create tenants"},
		{Name: "tenants.edit", GuardName: "web", Description: "Edit tenants"},
		{Name: "tenants.delete", GuardName: "web", Description: "Delete tenants"},
		{Name: "system.admin", GuardName: "web", Description: "System administration"},
		{Name: "api.access", GuardName: "api", Description: "API access"},
		{Name: "api.read", GuardName: "api", Description: "API read access"},
		{Name: "api.write", GuardName: "api", Description: "API write access"},
	}

	for _, permission := range permissions {
		var existingPerm models.Permission
		err := db.Where("name = ? AND guard_name = ?", permission.Name, permission.GuardName).First(&existingPerm).Error
		if err == nil {
			continue // Permission already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing permission: %w", err)
		}

		permission.ID = ulid.Make().String()
		permission.CreatedBy = "system"
		permission.UpdatedBy = "system"

		if err := db.Create(&permission).Error; err != nil {
			return fmt.Errorf("failed to create permission %s: %w", permission.Name, err)
		}
	}

	// Default roles
	roles := []models.Role{
		{Name: "super_admin", GuardName: "web", Description: "Super Administrator with all permissions"},
		{Name: "admin", GuardName: "web", Description: "Administrator with most permissions"},
		{Name: "manager", GuardName: "web", Description: "Manager with limited admin permissions"},
		{Name: "user", GuardName: "web", Description: "Regular user"},
		{Name: "viewer", GuardName: "web", Description: "Read-only access"},
		{Name: "api_user", GuardName: "api", Description: "API user"},
	}

	for _, role := range roles {
		var existingRole models.Role
		err := db.Where("name = ? AND guard_name = ?", role.Name, role.GuardName).First(&existingRole).Error
		if err == nil {
			continue // Role already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing role: %w", err)
		}

		role.ID = ulid.Make().String()
		role.CreatedBy = "system"
		role.UpdatedBy = "system"

		if err := db.Create(&role).Error; err != nil {
			return fmt.Errorf("failed to create role %s: %w", role.Name, err)
		}
	}

	// Assign permissions to roles
	rolePermissions := map[string][]string{
		"super_admin": {"*"}, // All permissions
		"admin": {
			"users.view", "users.create", "users.edit", "users.delete",
			"roles.view", "roles.create", "roles.edit",
			"permissions.view",
			"tenants.view", "tenants.create", "tenants.edit",
		},
		"manager": {
			"users.view", "users.create", "users.edit",
			"roles.view",
			"permissions.view",
			"tenants.view",
		},
		"user": {
			"users.view",
		},
		"viewer": {
			"users.view", "roles.view", "permissions.view", "tenants.view",
		},
		"api_user": {
			"api.access", "api.read", "api.write",
		},
	}

	for roleName, permissionNames := range rolePermissions {
		var role models.Role
		if err := db.Where("name = ?", roleName).First(&role).Error; err != nil {
			continue // Role not found, skip
		}

		for _, permName := range permissionNames {
			if permName == "*" {
				// Assign all permissions
				var allPermissions []models.Permission
				if err := db.Find(&allPermissions).Error; err != nil {
					return fmt.Errorf("failed to fetch all permissions: %w", err)
				}

				for _, perm := range allPermissions {
					// Check if association already exists
					var count int64
					db.Model(&models.RolePermission{}).Where("role_id = ? AND permission_id = ?", role.ID, perm.ID).Count(&count)
					if count == 0 {
						rolePermission := models.RolePermission{
							RoleID:       role.ID,
							PermissionID: perm.ID,
						}
						if err := db.Create(&rolePermission).Error; err != nil {
							return fmt.Errorf("failed to assign permission %s to role %s: %w", perm.Name, role.Name, err)
						}
					}
				}
			} else {
				var permission models.Permission
				if err := db.Where("name = ?", permName).First(&permission).Error; err != nil {
					continue // Permission not found, skip
				}

				// Check if association already exists
				var count int64
				db.Model(&models.RolePermission{}).Where("role_id = ? AND permission_id = ?", role.ID, permission.ID).Count(&count)
				if count == 0 {
					rolePermission := models.RolePermission{
						RoleID:       role.ID,
						PermissionID: permission.ID,
					}
					if err := db.Create(&rolePermission).Error; err != nil {
						return fmt.Errorf("failed to assign permission %s to role %s: %w", permission.Name, role.Name, err)
					}
				}
			}
		}
	}

	log.Println("Roles and permissions seeded successfully")
	return nil
}

// SeedTenants seeds default tenants
func SeedTenants(db *gorm.DB) error {
	log.Println("Seeding tenants...")

	tenants := []models.Tenant{
		{
			Name:        "Default Tenant",
			Slug:        "default",
			Domain:      "localhost",
			IsActive:    true,
			Description: "Default tenant for development",
			Settings:    `{"theme": "default", "timezone": "UTC", "locale": "en", "plan": "basic"}`,
		},
		{
			Name:        "Demo Company",
			Slug:        "demo-company",
			Domain:      "demo.example.com",
			IsActive:    true,
			Description: "Demo company for testing",
			Settings:    `{"theme": "corporate", "timezone": "UTC", "locale": "en", "plan": "premium"}`,
		},
		{
			Name:        "Test Organization",
			Slug:        "test-org",
			Domain:      "test.example.com",
			IsActive:    true,
			Description: "Test organization for development",
			Settings:    `{"theme": "modern", "timezone": "America/New_York", "locale": "en", "plan": "enterprise"}`,
		},
	}

	for _, tenant := range tenants {
		var existingTenant models.Tenant
		err := db.Where("slug = ?", tenant.Slug).First(&existingTenant).Error
		if err == nil {
			continue // Tenant already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing tenant: %w", err)
		}

		tenant.ID = ulid.Make().String()
		tenant.CreatedBy = "system"
		tenant.UpdatedBy = "system"

		if err := db.Create(&tenant).Error; err != nil {
			return fmt.Errorf("failed to create tenant %s: %w", tenant.Name, err)
		}
	}

	log.Println("Tenants seeded successfully")
	return nil
}

// SeedUsers seeds default users
func SeedUsers(db *gorm.DB) error {
	log.Println("Seeding users...")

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

	// Create admin user using factory if available, otherwise create manually
	var adminUser models.User
	err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error
	if err == nil {
		log.Println("Admin user already exists")
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// Try to use factory first
		if user, err := factories.MakeUser(map[string]interface{}{
			"Name":            "System Administrator",
			"Email":           "admin@example.com",
			"Password":        "password123",
			"IsActive":        true,
			"IsEmailVerified": true,
		}); err == nil {
			adminUser = *user
		} else {
			// Fallback to manual creation
			adminUser = models.User{
				Name:     "System Administrator",
				Email:    "admin@example.com",
				IsActive: true,
			}
			adminUser.ID = ulid.Make().String()
			adminUser.CreatedBy = "system"
			adminUser.UpdatedBy = "system"

			// Set a hashed password (in real scenario, this should be properly hashed)
			adminUser.Password = "$2a$12$LQv3c1yqBWVHxkd0LHAkCOYz6TtxMQJqhN8/LewdBPj3bp.Txjyvq" // "password123"

			now := time.Now()
			adminUser.EmailVerifiedAt = &now
		}

		if err := db.Create(&adminUser).Error; err != nil {
			return fmt.Errorf("failed to create admin user: %w", err)
		}

		// Assign super admin role to admin user
		userRole := models.UserRole{
			UserID: adminUser.ID,
			RoleID: superAdminRole.ID,
		}
		if err := db.Create(&userRole).Error; err != nil {
			return fmt.Errorf("failed to assign super admin role to admin user: %w", err)
		}

		// Associate admin user with default tenant
		userTenant := models.UserTenant{
			UserID:   adminUser.ID,
			TenantID: defaultTenant.ID,
			Role:     "owner",
			IsActive: true,
			JoinedAt: time.Now(),
		}
		userTenant.CreatedBy = adminUser.ID
		userTenant.UpdatedBy = adminUser.ID

		if err := db.Create(&userTenant).Error; err != nil {
			return fmt.Errorf("failed to associate admin user with default tenant: %w", err)
		}

		log.Println("Admin user created successfully")
	} else {
		return fmt.Errorf("failed to check for existing admin user: %w", err)
	}

	log.Println("Users seeded successfully")
	return nil
}

// SeedOAuthClients seeds OAuth clients for API authentication
func SeedOAuthClients(db *gorm.DB) error {
	log.Println("Seeding OAuth clients...")

	clients := []models.OAuthClient{
		{
			Name:                 "GoLaravel Web App",
			PersonalAccessClient: false,
			PasswordClient:       false,
			Revoked:              false,
		},
		{
			Name:                 "GoLaravel Mobile App",
			PersonalAccessClient: false,
			PasswordClient:       false,
			Revoked:              false,
		},
		{
			Name:                 "Personal Access Client",
			PersonalAccessClient: true,
			PasswordClient:       false,
			Revoked:              false,
		},
		{
			Name:                 "Password Grant Client",
			PersonalAccessClient: false,
			PasswordClient:       true,
			Revoked:              false,
		},
	}

	for _, client := range clients {
		var existingClient models.OAuthClient
		err := db.Where("name = ?", client.Name).First(&existingClient).Error
		if err == nil {
			continue // Client already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing OAuth client: %w", err)
		}

		client.ID = ulid.Make().String()
		client.CreatedBy = "system"
		client.UpdatedBy = "system"

		// Generate secret for non-personal clients
		if !client.PersonalAccessClient {
			secret := "secret-" + ulid.Make().String()[:16]
			client.Secret = &secret
		}

		// Set redirect URI for web and mobile apps
		if client.Name == "GoLaravel Web App" {
			redirectURI := "http://localhost:3000/auth/callback"
			client.RedirectURI = &redirectURI
		} else if client.Name == "GoLaravel Mobile App" {
			redirectURI := "golaravel://auth/callback"
			client.RedirectURI = &redirectURI
		}

		if err := db.Create(&client).Error; err != nil {
			return fmt.Errorf("failed to create OAuth client %s: %w", client.Name, err)
		}

		// Create personal access client record if needed
		if client.PersonalAccessClient {
			personalClient := models.OAuthPersonalAccessClient{
				ClientID: client.ID,
			}
			personalClient.ID = ulid.Make().String()
			personalClient.CreatedBy = "system"
			personalClient.UpdatedBy = "system"

			if err := db.Create(&personalClient).Error; err != nil {
				return fmt.Errorf("failed to create personal access client record: %w", err)
			}
		}
	}

	log.Println("OAuth clients seeded successfully")
	return nil
}

// SeedNotificationTemplates seeds notification templates
func SeedNotificationTemplates(db *gorm.DB) error {
	log.Println("Seeding notification templates...")

	templates := []models.NotificationTemplate{
		{
			Name:       "welcome_email",
			Title:      "Welcome to {{.AppName}}!",
			Message:    "Hello {{.UserName}}, welcome to our platform. We're excited to have you on board!",
			Type:       models.NotificationTypeInfo,
			Channel:    "email",
			ActionURL:  "/dashboard",
			ActionText: "Get Started",
			IconURL:    "/icons/welcome.png",
			Priority:   5,
			Variables:  map[string]interface{}{"AppName": "string", "UserName": "string"},
			IsActive:   true,
		},
		{
			Name:       "password_reset",
			Title:      "Password Reset Request",
			Message:    "You requested a password reset. Click the link below to reset your password.",
			Type:       models.NotificationTypeWarning,
			Channel:    "email",
			ActionURL:  "/reset-password",
			ActionText: "Reset Password",
			IconURL:    "/icons/security.png",
			Priority:   8,
			Variables:  map[string]interface{}{"ResetToken": "string", "ExpiresAt": "datetime"},
			IsActive:   true,
		},
		{
			Name:       "email_verification",
			Title:      "Verify Your Email",
			Message:    "Please verify your email address by clicking the link below.",
			Type:       models.NotificationTypeInfo,
			Channel:    "email",
			ActionURL:  "/verify-email",
			ActionText: "Verify Email",
			IconURL:    "/icons/verify.png",
			Priority:   7,
			Variables:  map[string]interface{}{"VerificationToken": "string", "UserEmail": "string"},
			IsActive:   true,
		},
	}

	for _, template := range templates {
		var existingTemplate models.NotificationTemplate
		err := db.Where("name = ?", template.Name).First(&existingTemplate).Error
		if err == nil {
			continue // Template already exists
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("failed to check for existing notification template: %w", err)
		}

		template.ID = ulid.Make().String()
		template.CreatedBy = "system"
		template.UpdatedBy = "system"

		if err := db.Create(&template).Error; err != nil {
			return fmt.Errorf("failed to create notification template %s: %w", template.Name, err)
		}
	}

	log.Println("Notification templates seeded successfully")
	return nil
}

// SeedActivityLogs seeds sample activity logs
func SeedActivityLogs(db *gorm.DB) error {
	log.Println("Seeding activity logs...")

	// Get admin user for activity logs
	var adminUser models.User
	if err := db.Where("email = ?", "admin@example.com").First(&adminUser).Error; err != nil {
		log.Println("Admin user not found, skipping activity log seeding")
		return nil
	}

	activities := []models.ActivityLog{
		{
			LogName:     "system_events",
			Description: "System started successfully",
			SubjectType: "System",
			SubjectID:   "application",
			CauserType:  "System",
			CauserID:    "",
			Event:       "system_start",
			Properties: map[string]interface{}{
				"version":     "1.0.0",
				"environment": "development",
				"start_time":  time.Now().Format(time.RFC3339),
			},
		},
		{
			LogName:     "user_management",
			Description: "Admin user logged in",
			SubjectType: "User",
			SubjectID:   adminUser.ID,
			CauserType:  "User",
			CauserID:    adminUser.ID,
			Event:       "login",
			Properties: map[string]interface{}{
				"ip_address": "127.0.0.1",
				"user_agent": "GoLaravel/1.0.0",
				"method":     "password",
			},
		},
		{
			LogName:     "data_changes",
			Description: "Database seeding completed",
			SubjectType: "System",
			SubjectID:   "database",
			CauserType:  "System",
			CauserID:    "",
			Event:       "seeding_completed",
			Properties: map[string]interface{}{
				"tables_seeded": []string{"users", "roles", "permissions", "tenants", "oauth_clients"},
				"duration":      "30 seconds",
			},
		},
	}

	for _, activity := range activities {
		activity.ID = ulid.Make().String()
		activity.CreatedBy = adminUser.ID
		activity.UpdatedBy = adminUser.ID

		if err := db.Create(&activity).Error; err != nil {
			return fmt.Errorf("failed to create activity log: %w", err)
		}
	}

	log.Println("Activity logs seeded successfully")
	return nil
}
