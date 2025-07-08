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
			Description: "Default tenant for development and testing",
			Settings:    `{"theme": "default", "timezone": "UTC", "locale": "en", "plan": "basic", "features": ["basic_dashboard", "user_management"]}`,
		},
		{
			Name:        "Acme Corporation",
			Slug:        "acme-corp",
			Domain:      "acme.example.com",
			IsActive:    true,
			Description: "Acme Corporation - Leading technology solutions provider",
			Settings:    `{"theme": "corporate", "timezone": "America/New_York", "locale": "en", "plan": "enterprise", "features": ["analytics", "reporting", "api_access", "custom_branding"]}`,
		},
		{
			Name:        "TechStart Inc",
			Slug:        "techstart-inc",
			Domain:      "techstart.example.com",
			IsActive:    true,
			Description: "TechStart Inc - Innovative startup solutions",
			Settings:    `{"theme": "modern", "timezone": "America/Los_Angeles", "locale": "en", "plan": "premium", "features": ["analytics", "api_access", "integrations"]}`,
		},
		{
			Name:        "Global Solutions Ltd",
			Slug:        "global-solutions",
			Domain:      "global.example.com",
			IsActive:    true,
			Description: "Global Solutions - International consulting firm",
			Settings:    `{"theme": "professional", "timezone": "Europe/London", "locale": "en", "plan": "enterprise", "features": ["multi_language", "analytics", "reporting", "api_access"]}`,
		},
		{
			Name:        "StartupHub",
			Slug:        "startup-hub",
			Domain:      "startup.example.com",
			IsActive:    true,
			Description: "StartupHub - Incubator for emerging companies",
			Settings:    `{"theme": "creative", "timezone": "America/Chicago", "locale": "en", "plan": "premium", "features": ["collaboration", "project_management", "analytics"]}`,
		},
		{
			Name:        "EduTech Academy",
			Slug:        "edutech-academy",
			Domain:      "edutech.example.com",
			IsActive:    true,
			Description: "EduTech Academy - Educational technology platform",
			Settings:    `{"theme": "educational", "timezone": "America/New_York", "locale": "en", "plan": "basic", "features": ["student_portal", "course_management"]}`,
		},
		{
			Name:        "HealthCare Plus",
			Slug:        "healthcare-plus",
			Domain:      "healthcare.example.com",
			IsActive:    true,
			Description: "HealthCare Plus - Medical practice management",
			Settings:    `{"theme": "medical", "timezone": "America/Denver", "locale": "en", "plan": "premium", "features": ["patient_management", "appointments", "billing"]}`,
		},
		{
			Name:        "Demo Company",
			Slug:        "demo-company",
			Domain:      "demo.example.com",
			IsActive:    true,
			Description: "Demo Company - For testing and demonstrations",
			Settings:    `{"theme": "demo", "timezone": "UTC", "locale": "en", "plan": "trial", "features": ["basic_dashboard"]}`,
		},
		{
			Name:        "Test Organization",
			Slug:        "test-org",
			Domain:      "test.example.com",
			IsActive:    true,
			Description: "Test Organization - For development testing",
			Settings:    `{"theme": "testing", "timezone": "UTC", "locale": "en", "plan": "basic", "features": ["testing_tools"]}`,
		},
		{
			Name:        "Inactive Corp",
			Slug:        "inactive-corp",
			Domain:      "inactive.example.com",
			IsActive:    false,
			Description: "Inactive Corporation - Suspended tenant for testing",
			Settings:    `{"theme": "default", "timezone": "UTC", "locale": "en", "plan": "suspended", "features": []}`,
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
