package seeders

import (
	"errors"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/database/factories"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// TenantSeeder seeds initial tenant data
type TenantSeeder struct {
	*BaseSeeder
}

// NewTenantSeeder creates a new tenant seeder
func NewTenantSeeder(log logger.Logger) *TenantSeeder {
	return &TenantSeeder{
		BaseSeeder: NewBaseSeeder("TenantSeeder", log),
	}
}

// Run executes the tenant seeder
func (s *TenantSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Starting tenant seeding...")

	// Check if default tenant already exists
	var defaultTenant models.Tenant
	err := db.Where("slug = ?", "default").First(&defaultTenant).Error
	if err == nil {
		s.LogInfo("Default tenant already exists, skipping creation")
	} else if errors.Is(err, gorm.ErrRecordNotFound) {
		// Create default tenant
		tenant, err := factories.MakeTenant(map[string]interface{}{
			"Name":        "Default Tenant",
			"Slug":        "default",
			"Domain":      "localhost",
			"IsActive":    true,
			"Description": "Default tenant for development",
			"Settings":    `{"theme": "default", "timezone": "UTC", "locale": "en", "plan": "basic"}`,
		})
		if err != nil {
			s.LogError("Failed to create default tenant", logger.ErrorField(err))
			return err
		}

		if err := db.Create(tenant).Error; err != nil {
			s.LogError("Failed to save default tenant", logger.ErrorField(err))
			return err
		}

		s.LogInfo("Default tenant created successfully", logger.String("slug", tenant.Slug))
	} else {
		s.LogError("Failed to check for existing default tenant", logger.ErrorField(err))
		return err
	}

	// Check if demo tenants already exist
	var tenantCount int64
	db.Model(&models.Tenant{}).Where("slug LIKE ?", "demo-%").Count(&tenantCount)

	if tenantCount > 0 {
		s.LogInfo("Demo tenants already exist, skipping creation", logger.Int64("count", tenantCount))
	} else {
		// Create demo tenants with different plans
		demoTenants := []map[string]interface{}{
			{
				"Name":        "Demo Basic Company",
				"Slug":        "demo-basic",
				"Domain":      "demo-basic.example.com",
				"IsActive":    true,
				"Description": "Demo tenant with basic plan",
				"Settings":    `{"theme": "default", "timezone": "UTC", "locale": "en", "plan": "basic"}`,
			},
			{
				"Name":        "Demo Premium Corp",
				"Slug":        "demo-premium",
				"Domain":      "demo-premium.example.com",
				"IsActive":    true,
				"Description": "Demo tenant with premium plan",
				"Settings":    `{"theme": "premium", "timezone": "UTC", "locale": "en", "plan": "premium"}`,
			},
			{
				"Name":        "Demo Enterprise Ltd",
				"Slug":        "demo-enterprise",
				"Domain":      "demo-enterprise.example.com",
				"IsActive":    true,
				"Description": "Demo tenant with enterprise plan",
				"Settings":    `{"theme": "enterprise", "timezone": "UTC", "locale": "en", "plan": "enterprise"}`,
			},
		}

		for _, tenantData := range demoTenants {
			tenant, err := factories.MakeTenant(tenantData)
			if err != nil {
				s.LogError("Failed to create demo tenant", logger.ErrorField(err))
				return err
			}

			if err := db.Create(tenant).Error; err != nil {
				s.LogError("Failed to save demo tenant", logger.ErrorField(err))
				return err
			}

			s.LogInfo("Demo tenant created", logger.String("slug", tenant.Slug), logger.String("name", tenant.Name))
		}
	}

	// Create some test tenants with different states
	specialTenants := []map[string]interface{}{
		{
			"Name":        "Inactive Tenant",
			"Slug":        "inactive-tenant",
			"Domain":      "inactive.example.com",
			"IsActive":    false,
			"Description": "Inactive tenant for testing",
			"Settings":    `{"theme": "default", "timezone": "UTC", "locale": "en", "plan": "basic"}`,
		},
		{
			"Name":        "Test Company",
			"Slug":        "test-company",
			"Domain":      "test.example.com",
			"IsActive":    true,
			"Description": "Test tenant for development",
			"Settings":    `{"theme": "default", "timezone": "UTC", "locale": "en", "plan": "premium"}`,
		},
	}

	for _, tenantData := range specialTenants {
		var existingTenant models.Tenant
		err := db.Where("slug = ?", tenantData["Slug"]).First(&existingTenant).Error
		if err == nil {
			s.LogInfo("Special tenant already exists", logger.String("slug", tenantData["Slug"].(string)))
			continue
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			s.LogError("Failed to check for existing special tenant", logger.ErrorField(err))
			return err
		}

		tenant, err := factories.MakeTenant(tenantData)
		if err != nil {
			s.LogError("Failed to create special tenant", logger.ErrorField(err))
			return err
		}

		if err := db.Create(tenant).Error; err != nil {
			s.LogError("Failed to save special tenant", logger.ErrorField(err))
			return err
		}

		s.LogInfo("Special tenant created", logger.String("slug", tenant.Slug), logger.String("name", tenant.Name))
	}

	s.LogInfo("Tenant seeding completed successfully")
	return nil
}

// Rollback removes seeded tenants
func (s *TenantSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back tenant seeder...")

	// Remove test tenants created by this seeder
	testSlugs := []string{
		"default",
		"demo-basic",
		"demo-premium",
		"demo-enterprise",
		"inactive-tenant",
		"test-company",
	}

	for _, slug := range testSlugs {
		if err := db.Where("slug = ?", slug).Delete(&models.Tenant{}).Error; err != nil {
			s.LogError("Failed to remove tenant", logger.ErrorField(err), logger.String("slug", slug))
		}
	}

	// Remove tenants with demo pattern
	if err := db.Where("slug LIKE ?", "demo-%").Delete(&models.Tenant{}).Error; err != nil {
		s.LogError("Failed to remove demo tenants", logger.ErrorField(err))
	}

	s.LogInfo("Tenant seeder rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *TenantSeeder) GetDependencies() []string {
	return []string{} // No dependencies
}
