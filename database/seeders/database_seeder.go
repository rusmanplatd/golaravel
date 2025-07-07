package seeders

import (
	"fmt"
	"log"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// DatabaseSeeder orchestrates all database seeders
type DatabaseSeeder struct {
	db *database.Database
}

// NewDatabaseSeeder creates a new database seeder
func NewDatabaseSeeder(db *database.Database) *DatabaseSeeder {
	return &DatabaseSeeder{
		db: db,
	}
}

// Run executes all database seeders in the correct order
func (ds *DatabaseSeeder) Run() error {
	log.Println("Starting comprehensive database seeding...")

	// Get the GORM database instance
	gormDB := ds.db.Default()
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
