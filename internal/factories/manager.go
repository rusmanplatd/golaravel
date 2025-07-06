package factories

import (
	"fmt"
	"reflect"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/database/factories"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"gorm.io/gorm"
)

// FactoryService provides factory management and integration with the application
type FactoryService struct {
	manager *factories.FactoryManager
	db      *database.Database
}

// NewFactoryService creates a new factory service
func NewFactoryService(db *database.Database) *FactoryService {
	service := &FactoryService{
		manager: factories.NewFactoryManager(),
		db:      db,
	}

	// Set database connection for the factory manager
	if db != nil {
		service.manager.SetDB(db.Default())
		factories.SetGlobalDB(db.Default())
	}

	// Register default factories
	service.registerDefaultFactories()

	return service
}

// registerDefaultFactories registers all available factories
func (s *FactoryService) registerDefaultFactories() {
	// Register User factory - use a simple factory that implements the interface
	userFactory := factories.NewBaseFactory(
		reflect.TypeOf(models.User{}),
		map[string]interface{}{
			"Name":     factories.FakeName(),
			"Email":    factories.FakeEmail(),
			"Password": "password123",
			"IsActive": true,
		},
	)
	userFactory.SetDB(s.GetDB())

	// Define states
	userFactory.DefineState("admin", map[string]interface{}{
		"Name":     "Admin User",
		"Email":    "admin@example.com",
		"IsActive": true,
	})

	userFactory.DefineState("inactive", map[string]interface{}{
		"IsActive": false,
	})

	s.manager.Register("User", userFactory)

	// Register Tenant factory
	tenantFactory := factories.NewTenantFactory()
	if s.db != nil {
		tenantFactory.SetDB(s.db.Default())
	}
	s.manager.Register("Tenant", tenantFactory)

	// Register other factories as they are created
	// s.manager.Register("Post", factories.NewPostFactory())
	// s.manager.Register("Comment", factories.NewCommentFactory())
}

// GetManager returns the underlying factory manager
func (s *FactoryService) GetManager() *factories.FactoryManager {
	return s.manager
}

// GetDB returns the database instance
func (s *FactoryService) GetDB() *gorm.DB {
	if s.db != nil {
		return s.db.Default()
	}
	return nil
}

// Register registers a new factory
func (s *FactoryService) Register(name string, factory factories.Factory) {
	s.manager.Register(name, factory)
}

// Get gets a factory by name
func (s *FactoryService) Get(name string) (factories.Factory, bool) {
	return s.manager.Get(name)
}

// Create creates instances using a named factory
func (s *FactoryService) Create(name string, attributes ...map[string]interface{}) (interface{}, error) {
	return s.manager.Create(name, attributes...)
}

// Make creates instances using a named factory without saving
func (s *FactoryService) Make(name string, attributes ...map[string]interface{}) (interface{}, error) {
	return s.manager.Make(name, attributes...)
}

// Raw returns raw attributes using a named factory
func (s *FactoryService) Raw(name string, attributes ...map[string]interface{}) (interface{}, error) {
	return s.manager.Raw(name, attributes...)
}

// CreateMany creates multiple instances using a named factory
func (s *FactoryService) CreateMany(name string, count int, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := s.manager.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	return factory.Count(count).Create(attributes...)
}

// MakeMany creates multiple instances using a named factory without saving
func (s *FactoryService) MakeMany(name string, count int, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := s.manager.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	return factory.Count(count).Make(attributes...)
}

// CreateWithState creates instances with a specific state
func (s *FactoryService) CreateWithState(name string, state string, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := s.manager.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	return factory.State(state).Create(attributes...)
}

// MakeWithState creates instances with a specific state without saving
func (s *FactoryService) MakeWithState(name string, state string, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := s.manager.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	return factory.State(state).Make(attributes...)
}

// CreateWithRelationship creates instances with relationships
func (s *FactoryService) CreateWithRelationship(name string, relationship string, relatedFactory string, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := s.manager.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	relatedFact, exists := s.manager.Get(relatedFactory)
	if !exists {
		return nil, fmt.Errorf("related factory %s not found", relatedFactory)
	}

	return factory.For(relationship, relatedFact).Create(attributes...)
}

// Seed runs seeding using factories
func (s *FactoryService) Seed() error {
	// Example seeding - this could be configurable
	if s.db == nil {
		return fmt.Errorf("database connection not available")
	}

	// Check if seeding has already been done
	var userCount int64
	if err := s.db.Default().Model(&struct{ ID string }{}).Table("users").Count(&userCount).Error; err == nil && userCount > 0 {
		return nil // Already seeded
	}

	// Create admin user
	if _, err := s.CreateWithState("User", "admin", map[string]interface{}{
		"Email": "admin@example.com",
		"Name":  "Administrator",
	}); err != nil {
		return fmt.Errorf("failed to create admin user: %w", err)
	}

	// Create test users
	if _, err := s.CreateMany("User", 10, map[string]interface{}{
		"IsActive":        true,
		"IsEmailVerified": true,
	}); err != nil {
		return fmt.Errorf("failed to create test users: %w", err)
	}

	// Create test tenants
	if _, err := s.CreateMany("Tenant", 5); err != nil {
		return fmt.Errorf("failed to create test tenants: %w", err)
	}

	return nil
}

// Reset clears all factory data (useful for testing)
func (s *FactoryService) Reset() error {
	if s.db == nil {
		return fmt.Errorf("database connection not available")
	}

	// This is a simple reset - in production you might want more sophisticated logic
	db := s.db.Default()

	// Delete all records (be careful with this!)
	if err := db.Exec("DELETE FROM users WHERE email LIKE '%@example.com'").Error; err != nil {
		return fmt.Errorf("failed to reset users: %w", err)
	}

	if err := db.Exec("DELETE FROM tenants WHERE domain LIKE '%example.com'").Error; err != nil {
		return fmt.Errorf("failed to reset tenants: %w", err)
	}

	return nil
}

// GetFactoryNames returns all registered factory names
func (s *FactoryService) GetFactoryNames() []string {
	factories := s.manager.GetAll()
	names := make([]string, 0, len(factories))
	for name := range factories {
		names = append(names, name)
	}
	return names
}

// ValidateFactories checks if all factories are properly configured
func (s *FactoryService) ValidateFactories() error {
	factories := s.manager.GetAll()

	for name, factory := range factories {
		// Try to make one instance to validate the factory
		_, err := factory.Make()
		if err != nil {
			return fmt.Errorf("factory %s validation failed: %w", name, err)
		}
	}

	return nil
}
