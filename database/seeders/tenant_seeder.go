package seeders

import (
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// TenantSeeder handles seeding of tenants
type TenantSeeder struct {
	logger logger.Logger
}

// NewTenantSeeder creates a new tenant seeder
func NewTenantSeeder(logger logger.Logger) *TenantSeeder {
	return &TenantSeeder{
		logger: logger,
	}
}

// Run executes the tenant seeder
func (ts *TenantSeeder) Run(db *gorm.DB) error {
	ts.logger.Info("Starting tenant seeding...")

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
		{
			Name:        "Acme Corporation",
			Slug:        "acme-corp",
			Domain:      "acme.example.com",
			IsActive:    true,
			Description: "Acme Corporation - Sample enterprise tenant",
			Settings:    `{"theme": "enterprise", "timezone": "America/Los_Angeles", "locale": "en", "plan": "enterprise"}`,
		},
		{
			Name:        "Startup Inc",
			Slug:        "startup-inc",
			Domain:      "startup.example.com",
			IsActive:    true,
			Description: "Startup Inc - Sample startup tenant",
			Settings:    `{"theme": "startup", "timezone": "America/New_York", "locale": "en", "plan": "basic"}`,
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

		ts.logger.Info("Tenant created successfully", logger.String("name", tenant.Name), logger.String("slug", tenant.Slug))
	}

	ts.logger.Info("Tenant seeding completed successfully")
	return nil
}
