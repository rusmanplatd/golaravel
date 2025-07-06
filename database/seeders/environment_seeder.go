package seeders

import (
	"os"
	"strings"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// EnvironmentSeeder runs different seeders based on the environment
type EnvironmentSeeder struct {
	*BaseSeeder
	environment string
}

// NewEnvironmentSeeder creates a new environment-specific seeder
func NewEnvironmentSeeder(log logger.Logger) *EnvironmentSeeder {
	env := strings.ToLower(os.Getenv("APP_ENV"))
	if env == "" {
		env = "development"
	}

	return &EnvironmentSeeder{
		BaseSeeder:  NewBaseSeeder("EnvironmentSeeder", log),
		environment: env,
	}
}

// Run executes seeders based on the current environment
func (s *EnvironmentSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Starting environment-specific seeding", logger.String("environment", s.environment))

	switch s.environment {
	case "production":
		return s.runProductionSeeders(db)
	case "staging":
		return s.runStagingSeeders(db)
	case "testing":
		return s.runTestingSeeders(db)
	default:
		return s.runDevelopmentSeeders(db)
	}
}

// Rollback rolls back environment-specific seeders
func (s *EnvironmentSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back environment-specific seeders", logger.String("environment", s.environment))

	switch s.environment {
	case "production":
		return s.rollbackProductionSeeders(db)
	case "staging":
		return s.rollbackStagingSeeders(db)
	case "testing":
		return s.rollbackTestingSeeders(db)
	default:
		return s.rollbackDevelopmentSeeders(db)
	}
}

// GetDependencies returns dependencies for this seeder
func (s *EnvironmentSeeder) GetDependencies() []string {
	return []string{} // No dependencies
}

// runProductionSeeders runs seeders for production environment
func (s *EnvironmentSeeder) runProductionSeeders(db *gorm.DB) error {
	s.LogInfo("Running production seeders...")

	// Only run essential seeders in production
	seeders := []struct {
		name   string
		seeder interface{ Run(*gorm.DB) error }
	}{
		{"RolePermissionSeeder", NewRolePermissionSeeder(s.BaseSeeder.logger)},
		// Add other production-safe seeders here
	}

	for _, seeder := range seeders {
		s.LogInfo("Running production seeder", logger.String("seeder", seeder.name))
		if err := seeder.seeder.Run(db); err != nil {
			s.LogError("Production seeder failed", logger.String("seeder", seeder.name), logger.ErrorField(err))
			return err
		}
	}

	s.LogInfo("Production seeders completed successfully")
	return nil
}

// runStagingSeeders runs seeders for staging environment
func (s *EnvironmentSeeder) runStagingSeeders(db *gorm.DB) error {
	s.LogInfo("Running staging seeders...")

	// Run production seeders first
	if err := s.runProductionSeeders(db); err != nil {
		return err
	}

	// Add staging-specific seeders
	seeders := []struct {
		name   string
		seeder interface{ Run(*gorm.DB) error }
	}{
		{"TenantSeeder", NewTenantSeeder(s.BaseSeeder.logger)},
		{"StagingDataSeeder", NewStagingDataSeeder(s.BaseSeeder.logger)},
	}

	for _, seeder := range seeders {
		s.LogInfo("Running staging seeder", logger.String("seeder", seeder.name))
		if err := seeder.seeder.Run(db); err != nil {
			s.LogError("Staging seeder failed", logger.String("seeder", seeder.name), logger.ErrorField(err))
			return err
		}
	}

	s.LogInfo("Staging seeders completed successfully")
	return nil
}

// runTestingSeeders runs seeders for testing environment
func (s *EnvironmentSeeder) runTestingSeeders(db *gorm.DB) error {
	s.LogInfo("Running testing seeders...")

	// Run minimal seeders for testing
	seeders := []struct {
		name   string
		seeder interface{ Run(*gorm.DB) error }
	}{
		{"RolePermissionSeeder", NewRolePermissionSeeder(s.BaseSeeder.logger)},
		{"TestDataSeeder", NewTestDataSeeder(s.BaseSeeder.logger)},
	}

	for _, seeder := range seeders {
		s.LogInfo("Running testing seeder", logger.String("seeder", seeder.name))
		if err := seeder.seeder.Run(db); err != nil {
			s.LogError("Testing seeder failed", logger.String("seeder", seeder.name), logger.ErrorField(err))
			return err
		}
	}

	s.LogInfo("Testing seeders completed successfully")
	return nil
}

// runDevelopmentSeeders runs seeders for development environment
func (s *EnvironmentSeeder) runDevelopmentSeeders(db *gorm.DB) error {
	s.LogInfo("Running development seeders...")

	// Run all seeders in development
	seeders := []struct {
		name   string
		seeder interface{ Run(*gorm.DB) error }
	}{
		{"RolePermissionSeeder", NewRolePermissionSeeder(s.BaseSeeder.logger)},
		{"TenantSeeder", NewTenantSeeder(s.BaseSeeder.logger)},
		{"UserSeeder", NewUserSeeder(s.BaseSeeder.logger)},
		{"DevelopmentDataSeeder", NewDevelopmentDataSeeder(s.BaseSeeder.logger)},
	}

	for _, seeder := range seeders {
		s.LogInfo("Running development seeder", logger.String("seeder", seeder.name))
		if err := seeder.seeder.Run(db); err != nil {
			s.LogError("Development seeder failed", logger.String("seeder", seeder.name), logger.ErrorField(err))
			return err
		}
	}

	s.LogInfo("Development seeders completed successfully")
	return nil
}

// rollbackProductionSeeders rolls back production seeders
func (s *EnvironmentSeeder) rollbackProductionSeeders(db *gorm.DB) error {
	s.LogInfo("Rolling back production seeders...")

	// Rollback in reverse order
	if roleSeeder := NewRolePermissionSeeder(s.BaseSeeder.logger); roleSeeder != nil {
		if err := roleSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback RolePermissionSeeder", logger.ErrorField(err))
		}
	}

	return nil
}

// rollbackStagingSeeders rolls back staging seeders
func (s *EnvironmentSeeder) rollbackStagingSeeders(db *gorm.DB) error {
	s.LogInfo("Rolling back staging seeders...")

	// Rollback staging-specific seeders first
	if stagingSeeder := NewStagingDataSeeder(s.BaseSeeder.logger); stagingSeeder != nil {
		if err := stagingSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback StagingDataSeeder", logger.ErrorField(err))
		}
	}

	// Then rollback production seeders
	return s.rollbackProductionSeeders(db)
}

// rollbackTestingSeeders rolls back testing seeders
func (s *EnvironmentSeeder) rollbackTestingSeeders(db *gorm.DB) error {
	s.LogInfo("Rolling back testing seeders...")

	if testSeeder := NewTestDataSeeder(s.BaseSeeder.logger); testSeeder != nil {
		if err := testSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback TestDataSeeder", logger.ErrorField(err))
		}
	}

	if roleSeeder := NewRolePermissionSeeder(s.BaseSeeder.logger); roleSeeder != nil {
		if err := roleSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback RolePermissionSeeder", logger.ErrorField(err))
		}
	}

	return nil
}

// rollbackDevelopmentSeeders rolls back development seeders
func (s *EnvironmentSeeder) rollbackDevelopmentSeeders(db *gorm.DB) error {
	s.LogInfo("Rolling back development seeders...")

	// Rollback in reverse order
	if devSeeder := NewDevelopmentDataSeeder(s.BaseSeeder.logger); devSeeder != nil {
		if err := devSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback DevelopmentDataSeeder", logger.ErrorField(err))
		}
	}

	if userSeeder := NewUserSeeder(s.BaseSeeder.logger); userSeeder != nil {
		if err := userSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback UserSeeder", logger.ErrorField(err))
		}
	}

	if tenantSeeder := NewTenantSeeder(s.BaseSeeder.logger); tenantSeeder != nil {
		if err := tenantSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback TenantSeeder", logger.ErrorField(err))
		}
	}

	if roleSeeder := NewRolePermissionSeeder(s.BaseSeeder.logger); roleSeeder != nil {
		if err := roleSeeder.Rollback(db); err != nil {
			s.LogError("Failed to rollback RolePermissionSeeder", logger.ErrorField(err))
		}
	}

	return nil
}

// StagingDataSeeder seeds data for staging environment
type StagingDataSeeder struct {
	*BaseSeeder
}

// NewStagingDataSeeder creates a new staging data seeder
func NewStagingDataSeeder(log logger.Logger) *StagingDataSeeder {
	return &StagingDataSeeder{
		BaseSeeder: NewBaseSeeder("StagingDataSeeder", log),
	}
}

// Run executes the staging data seeder
func (s *StagingDataSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Running staging data seeder...")
	// Add staging-specific data seeding logic here
	s.LogInfo("Staging data seeder completed")
	return nil
}

// Rollback removes staging data
func (s *StagingDataSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back staging data seeder...")
	// Add staging data rollback logic here
	s.LogInfo("Staging data rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *StagingDataSeeder) GetDependencies() []string {
	return []string{"TenantSeeder"}
}

// TestDataSeeder seeds data for testing environment
type TestDataSeeder struct {
	*BaseSeeder
}

// NewTestDataSeeder creates a new test data seeder
func NewTestDataSeeder(log logger.Logger) *TestDataSeeder {
	return &TestDataSeeder{
		BaseSeeder: NewBaseSeeder("TestDataSeeder", log),
	}
}

// Run executes the test data seeder
func (s *TestDataSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Running test data seeder...")
	// Add test-specific data seeding logic here
	s.LogInfo("Test data seeder completed")
	return nil
}

// Rollback removes test data
func (s *TestDataSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back test data seeder...")
	// Add test data rollback logic here
	s.LogInfo("Test data rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *TestDataSeeder) GetDependencies() []string {
	return []string{"RolePermissionSeeder"}
}

// DevelopmentDataSeeder seeds data for development environment
type DevelopmentDataSeeder struct {
	*BaseSeeder
}

// NewDevelopmentDataSeeder creates a new development data seeder
func NewDevelopmentDataSeeder(log logger.Logger) *DevelopmentDataSeeder {
	return &DevelopmentDataSeeder{
		BaseSeeder: NewBaseSeeder("DevelopmentDataSeeder", log),
	}
}

// Run executes the development data seeder
func (s *DevelopmentDataSeeder) Run(db *gorm.DB) error {
	s.LogInfo("Running development data seeder...")
	// Add development-specific data seeding logic here
	// This could include sample blog posts, demo content, etc.
	s.LogInfo("Development data seeder completed")
	return nil
}

// Rollback removes development data
func (s *DevelopmentDataSeeder) Rollback(db *gorm.DB) error {
	s.LogInfo("Rolling back development data seeder...")
	// Add development data rollback logic here
	s.LogInfo("Development data rollback completed")
	return nil
}

// GetDependencies returns dependencies for this seeder
func (s *DevelopmentDataSeeder) GetDependencies() []string {
	return []string{"UserSeeder", "TenantSeeder"}
}
