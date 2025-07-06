package seeders

import (
	"fmt"

	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// Seeder represents a database seeder
type Seeder interface {
	// Run executes the seeder
	Run(db *gorm.DB) error
	// GetName returns the seeder name
	GetName() string
}

// BaseSeeder provides common seeder functionality
type BaseSeeder struct {
	name   string
	logger logger.Logger
}

// NewBaseSeeder creates a new base seeder
func NewBaseSeeder(name string, logger logger.Logger) *BaseSeeder {
	return &BaseSeeder{
		name:   name,
		logger: logger,
	}
}

// GetName returns the seeder name
func (s *BaseSeeder) GetName() string {
	return s.name
}

// LogInfo logs an info message
func (s *BaseSeeder) LogInfo(message string, fields ...logger.Field) {
	if s.logger != nil {
		s.logger.Info(message, fields...)
	}
}

// LogError logs an error message
func (s *BaseSeeder) LogError(message string, fields ...logger.Field) {
	if s.logger != nil {
		s.logger.Error(message, fields...)
	}
}

// LogWarning logs a warning message
func (s *BaseSeeder) LogWarning(message string, fields ...logger.Field) {
	if s.logger != nil {
		s.logger.Warn(message, fields...)
	}
}

// SeederRunner manages and runs seeders
type SeederRunner struct {
	db      *database.Database
	logger  logger.Logger
	seeders []Seeder
}

// NewSeederRunner creates a new seeder runner
func NewSeederRunner(db *database.Database, logger logger.Logger) *SeederRunner {
	return &SeederRunner{
		db:      db,
		logger:  logger,
		seeders: []Seeder{},
	}
}

// Register registers a seeder
func (r *SeederRunner) Register(seeder Seeder) {
	r.seeders = append(r.seeders, seeder)
}

// Run runs all registered seeders
func (r *SeederRunner) Run() error {
	r.logger.Info("Starting database seeding...")

	for _, seeder := range r.seeders {
		r.logger.Info(fmt.Sprintf("Running seeder: %s", seeder.GetName()))

		err := seeder.Run(r.db.Default())
		if err != nil {
			r.logger.Error(fmt.Sprintf("Failed to run seeder %s: %v", seeder.GetName(), err))
			return fmt.Errorf("seeder %s failed: %w", seeder.GetName(), err)
		}

		r.logger.Info(fmt.Sprintf("Seeder %s completed successfully", seeder.GetName()))
	}

	r.logger.Info("Database seeding completed successfully")
	return nil
}

// RunSeeder runs a specific seeder by name
func (r *SeederRunner) RunSeeder(name string) error {
	for _, seeder := range r.seeders {
		if seeder.GetName() == name {
			r.logger.Info(fmt.Sprintf("Running seeder: %s", name))

			err := seeder.Run(r.db.Default())
			if err != nil {
				r.logger.Error(fmt.Sprintf("Failed to run seeder %s: %v", name, err))
				return fmt.Errorf("seeder %s failed: %w", name, err)
			}

			r.logger.Info(fmt.Sprintf("Seeder %s completed successfully", name))
			return nil
		}
	}

	return fmt.Errorf("seeder %s not found", name)
}

// GetSeeders returns all registered seeders
func (r *SeederRunner) GetSeeders() []Seeder {
	return r.seeders
}

// HasSeeder checks if a seeder is registered
func (r *SeederRunner) HasSeeder(name string) bool {
	for _, seeder := range r.seeders {
		if seeder.GetName() == name {
			return true
		}
	}
	return false
}

// SeederManager provides a global seeder management interface
type SeederManager struct {
	runner *SeederRunner
}

// NewSeederManager creates a new seeder manager
func NewSeederManager(db *database.Database, logger logger.Logger) *SeederManager {
	return &SeederManager{
		runner: NewSeederRunner(db, logger),
	}
}

// Register registers a seeder
func (m *SeederManager) Register(seeder Seeder) {
	m.runner.Register(seeder)
}

// Run runs all seeders
func (m *SeederManager) Run() error {
	return m.runner.Run()
}

// RunSeeder runs a specific seeder
func (m *SeederManager) RunSeeder(name string) error {
	return m.runner.RunSeeder(name)
}

// GetSeeders returns all seeders
func (m *SeederManager) GetSeeders() []Seeder {
	return m.runner.GetSeeders()
}

// HasSeeder checks if a seeder exists
func (m *SeederManager) HasSeeder(name string) bool {
	return m.runner.HasSeeder(name)
}

// Global seeder manager instance
var globalManager *SeederManager

// SetGlobalManager sets the global seeder manager
func SetGlobalManager(manager *SeederManager) {
	globalManager = manager
}

// Register registers a seeder globally
func Register(seeder Seeder) {
	if globalManager != nil {
		globalManager.Register(seeder)
	}
}

// Run runs all seeders globally
func Run() error {
	if globalManager != nil {
		return globalManager.Run()
	}
	return fmt.Errorf("no global seeder manager set")
}

// RunSeeder runs a specific seeder globally
func RunSeeder(name string) error {
	if globalManager != nil {
		return globalManager.RunSeeder(name)
	}
	return fmt.Errorf("no global seeder manager set")
}

// GetSeeders returns all seeders globally
func GetSeeders() []Seeder {
	if globalManager != nil {
		return globalManager.GetSeeders()
	}
	return []Seeder{}
}

// HasSeeder checks if a seeder exists globally
func HasSeeder(name string) bool {
	if globalManager != nil {
		return globalManager.HasSeeder(name)
	}
	return false
}
