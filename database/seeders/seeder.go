package seeders

import (
	"fmt"
	"log"
	"sort"

	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"gorm.io/gorm"
)

// Seeder interface defines the contract for all seeders
type Seeder interface {
	// Run executes the seeder
	Run() error

	// Rollback removes seeded data (optional)
	Rollback() error

	// GetName returns the seeder name
	GetName() string

	// GetDependencies returns seeders that should run before this one
	GetDependencies() []string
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

// SeederManager manages the execution of seeders
type SeederManager struct {
	db      *database.Database
	seeders map[string]Seeder
}

// NewSeederManager creates a new seeder manager
func NewSeederManager(db *database.Database) *SeederManager {
	return &SeederManager{
		db:      db,
		seeders: make(map[string]Seeder),
	}
}

// Register registers a seeder
func (sm *SeederManager) Register(seeder Seeder) {
	sm.seeders[seeder.GetName()] = seeder
}

// RegisterAll registers multiple seeders
func (sm *SeederManager) RegisterAll(seeders ...Seeder) {
	for _, seeder := range seeders {
		sm.Register(seeder)
	}
}

// Run runs all registered seeders in dependency order
func (sm *SeederManager) Run() error {
	log.Println("Starting database seeding...")

	// Get execution order based on dependencies
	order, err := sm.getExecutionOrder()
	if err != nil {
		return fmt.Errorf("failed to determine seeder execution order: %w", err)
	}

	// Execute seeders in order
	for _, seederName := range order {
		seeder := sm.seeders[seederName]
		log.Printf("Running seeder: %s", seederName)

		if err := seeder.Run(); err != nil {
			return fmt.Errorf("seeder %s failed: %w", seederName, err)
		}

		log.Printf("Completed seeder: %s", seederName)
	}

	log.Println("Database seeding completed successfully")
	return nil
}

// RunSpecific runs a specific seeder by name
func (sm *SeederManager) RunSpecific(seederName string) error {
	seeder, exists := sm.seeders[seederName]
	if !exists {
		return fmt.Errorf("seeder %s not found", seederName)
	}

	log.Printf("Running specific seeder: %s", seederName)

	if err := seeder.Run(); err != nil {
		return fmt.Errorf("seeder %s failed: %w", seederName, err)
	}

	log.Printf("Completed seeder: %s", seederName)
	return nil
}

// Rollback rolls back all seeders in reverse order
func (sm *SeederManager) Rollback() error {
	log.Println("Starting seeder rollback...")

	// Get execution order and reverse it
	order, err := sm.getExecutionOrder()
	if err != nil {
		return fmt.Errorf("failed to determine seeder execution order: %w", err)
	}

	// Reverse the order for rollback
	for i := len(order) - 1; i >= 0; i-- {
		seederName := order[i]
		seeder := sm.seeders[seederName]

		log.Printf("Rolling back seeder: %s", seederName)

		if err := seeder.Rollback(); err != nil {
			log.Printf("Warning: Failed to rollback seeder %s: %v", seederName, err)
			// Continue with other rollbacks even if one fails
		} else {
			log.Printf("Completed rollback: %s", seederName)
		}
	}

	log.Println("Seeder rollback completed")
	return nil
}

// RollbackSpecific rolls back a specific seeder by name
func (sm *SeederManager) RollbackSpecific(seederName string) error {
	seeder, exists := sm.seeders[seederName]
	if !exists {
		return fmt.Errorf("seeder %s not found", seederName)
	}

	log.Printf("Rolling back specific seeder: %s", seederName)

	if err := seeder.Rollback(); err != nil {
		return fmt.Errorf("rollback of seeder %s failed: %w", seederName, err)
	}

	log.Printf("Completed rollback: %s", seederName)
	return nil
}

// GetSeeders returns all registered seeders
func (sm *SeederManager) GetSeeders() map[string]Seeder {
	return sm.seeders
}

// GetSeederNames returns all registered seeder names
func (sm *SeederManager) GetSeederNames() []string {
	names := make([]string, 0, len(sm.seeders))
	for name := range sm.seeders {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// getExecutionOrder determines the order to execute seeders based on dependencies
func (sm *SeederManager) getExecutionOrder() ([]string, error) {
	var order []string
	visited := make(map[string]bool)
	visiting := make(map[string]bool)

	var visit func(string) error
	visit = func(seederName string) error {
		if visiting[seederName] {
			return fmt.Errorf("circular dependency detected involving seeder: %s", seederName)
		}

		if visited[seederName] {
			return nil
		}

		seeder, exists := sm.seeders[seederName]
		if !exists {
			return fmt.Errorf("seeder %s not found (required as dependency)", seederName)
		}

		visiting[seederName] = true

		// Visit dependencies first
		for _, dep := range seeder.GetDependencies() {
			if err := visit(dep); err != nil {
				return err
			}
		}

		visiting[seederName] = false
		visited[seederName] = true
		order = append(order, seederName)

		return nil
	}

	// Visit all seeders
	for seederName := range sm.seeders {
		if err := visit(seederName); err != nil {
			return nil, err
		}
	}

	return order, nil
}

// DatabaseSeeder is the main seeder that orchestrates all other seeders
type DatabaseSeeder struct {
	db *database.Database
}

// NewDatabaseSeeder creates a new database seeder
func NewDatabaseSeeder(db *database.Database) *DatabaseSeeder {
	return &DatabaseSeeder{
		db: db,
	}
}

// Run executes all seeders
func (ds *DatabaseSeeder) Run() error {
	log.Println("Starting DatabaseSeeder...")

	// Get the GORM database instance
	gormDB := ds.db.Default()
	if gormDB == nil {
		return fmt.Errorf("failed to get database connection")
	}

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

	log.Println("DatabaseSeeder completed successfully")
	return nil
}

// Rollback rolls back all seeders
func (ds *DatabaseSeeder) Rollback() error {
	manager := NewSeederManager(ds.db)

	// Register the same seeders as in Run()
	// Example:
	// manager.Register(NewUserSeeder(ds.db))
	// manager.Register(NewRoleSeeder(ds.db))
	// manager.Register(NewTenantSeeder(ds.db))

	return manager.Rollback()
}

// GetName returns the seeder name
func (ds *DatabaseSeeder) GetName() string {
	return "DatabaseSeeder"
}

// GetDependencies returns no dependencies for the main seeder
func (ds *DatabaseSeeder) GetDependencies() []string {
	return []string{}
}
