package factories

import (
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
	"gorm.io/gorm"
)

// Factory interface defines common factory methods
type Factory interface {
	Count(count int) Factory
	Make() []interface{}
	Create() []interface{}
}

// BaseFactory provides common functionality for all factories
type BaseFactory struct {
	db *gorm.DB
}

// NewBaseFactory creates a new base factory
func NewBaseFactory(db *gorm.DB) *BaseFactory {
	return &BaseFactory{db: db}
}

// Helper functions for factories

// GenerateULID generates a new ULID
func GenerateULID() string {
	return ulid.Make().String()
}

// GenerateTimestamp generates a timestamp within a range
func GenerateTimestamp(from, to time.Time) time.Time {
	if from.IsZero() {
		from = time.Now().AddDate(-1, 0, 0) // 1 year ago
	}
	if to.IsZero() {
		to = time.Now()
	}

	delta := to.Unix() - from.Unix()
	if delta <= 0 {
		return from
	}

	return time.Unix(from.Unix()+int64(delta/2), 0)
}

// GenerateRecentTimestamp generates a timestamp within the last month
func GenerateRecentTimestamp() time.Time {
	from := time.Now().AddDate(0, -1, 0)
	to := time.Now()
	return GenerateTimestamp(from, to)
}

// GenerateOldTimestamp generates a timestamp within the last year
func GenerateOldTimestamp() time.Time {
	from := time.Now().AddDate(-1, 0, 0)
	to := time.Now().AddDate(0, -1, 0)
	return GenerateTimestamp(from, to)
}

// GenerateFutureTimestamp generates a timestamp in the future
func GenerateFutureTimestamp() time.Time {
	from := time.Now()
	to := time.Now().AddDate(0, 1, 0)
	return GenerateTimestamp(from, to)
}

// FactoryState represents a factory state configuration
type FactoryState struct {
	Name       string
	Attributes map[string]interface{}
	Callback   func(interface{})
}

// FactorySequence represents a factory sequence configuration
type FactorySequence struct {
	Attribute string
	Callback  func(int) interface{}
}

// FactoryConfig holds factory configuration
type FactoryConfig struct {
	Count      int
	States     []string
	Attributes map[string]interface{}
	Sequences  map[string]func(int) interface{}
}

// NewFactoryConfig creates a new factory configuration
func NewFactoryConfig() *FactoryConfig {
	return &FactoryConfig{
		Count:      1,
		States:     []string{},
		Attributes: make(map[string]interface{}),
		Sequences:  make(map[string]func(int) interface{}),
	}
}

// SetCount sets the number of models to create
func (c *FactoryConfig) SetCount(count int) *FactoryConfig {
	c.Count = count
	return c
}

// AddState adds a state to the configuration
func (c *FactoryConfig) AddState(state string) *FactoryConfig {
	c.States = append(c.States, state)
	return c
}

// SetAttribute sets an attribute value
func (c *FactoryConfig) SetAttribute(key string, value interface{}) *FactoryConfig {
	c.Attributes[key] = value
	return c
}

// SetAttributes sets multiple attributes
func (c *FactoryConfig) SetAttributes(attributes map[string]interface{}) *FactoryConfig {
	for key, value := range attributes {
		c.Attributes[key] = value
	}
	return c
}

// SetSequence sets a sequence function for an attribute
func (c *FactoryConfig) SetSequence(attribute string, fn func(int) interface{}) *FactoryConfig {
	c.Sequences[attribute] = fn
	return c
}

// HasState checks if a state is applied
func (c *FactoryConfig) HasState(state string) bool {
	for _, s := range c.States {
		if s == state {
			return true
		}
	}
	return false
}

// GetAttribute gets an attribute value
func (c *FactoryConfig) GetAttribute(key string) (interface{}, bool) {
	value, exists := c.Attributes[key]
	return value, exists
}

// GetSequence gets a sequence function
func (c *FactoryConfig) GetSequence(attribute string) (func(int) interface{}, bool) {
	fn, exists := c.Sequences[attribute]
	return fn, exists
}

// DatabaseSeeder provides methods for seeding the database
type DatabaseSeeder struct {
	db *gorm.DB
}

// NewDatabaseSeeder creates a new database seeder
func NewDatabaseSeeder(db *gorm.DB) *DatabaseSeeder {
	return &DatabaseSeeder{db: db}
}

// Seed runs all seeders
func (s *DatabaseSeeder) Seed() error {
	// Run seeders in order
	if err := s.SeedUsers(); err != nil {
		return err
	}

	if err := s.SeedNotifications(); err != nil {
		return err
	}

	if err := s.SeedActivityLogs(); err != nil {
		return err
	}

	if err := s.SeedFiles(); err != nil {
		return err
	}

	if err := s.SeedSettings(); err != nil {
		return err
	}

	if err := s.SeedSessions(); err != nil {
		return err
	}

	return nil
}

// SeedUsers seeds user data
func (s *DatabaseSeeder) SeedUsers() error {
	// Create admin user
	adminUser := NewUserFactory().Admin().WithEmail("admin@example.com").CreateOne()
	if err := s.db.Create(adminUser).Error; err != nil {
		return err
	}

	// Create regular users
	users := NewUserFactory().Count(10).Create()
	for _, user := range users {
		if err := s.db.Create(user).Error; err != nil {
			return err
		}
	}

	// Create users with specific states
	unverifiedUsers := NewUserFactory().Count(5).Unverified().Create()
	for _, user := range unverifiedUsers {
		if err := s.db.Create(user).Error; err != nil {
			return err
		}
	}

	return nil
}

// SeedNotifications seeds notification data
func (s *DatabaseSeeder) SeedNotifications() error {
	// Get some user IDs for notifications
	var userIDs []string
	if err := s.db.Model(&models.User{}).Select("id").Limit(10).Find(&userIDs).Error; err != nil {
		return err
	}

	if len(userIDs) == 0 {
		return nil // No users to create notifications for
	}

	// Create notifications for each user
	for _, userID := range userIDs {
		// Create read notifications
		readNotifications := NewNotificationFactory().Count(5).Read().ForUser(userID).Create()
		for _, notification := range readNotifications {
			if err := s.db.Create(notification).Error; err != nil {
				return err
			}
		}

		// Create unread notifications
		unreadNotifications := NewNotificationFactory().Count(3).Unread().ForUser(userID).Create()
		for _, notification := range unreadNotifications {
			if err := s.db.Create(notification).Error; err != nil {
				return err
			}
		}

		// Create system notifications
		systemNotifications := NewNotificationFactory().Count(2).System().ForUser(userID).Create()
		for _, notification := range systemNotifications {
			if err := s.db.Create(notification).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// SeedActivityLogs seeds activity log data
func (s *DatabaseSeeder) SeedActivityLogs() error {
	// Get some user IDs for activity logs
	var userIDs []string
	if err := s.db.Model(&models.User{}).Select("id").Limit(10).Find(&userIDs).Error; err != nil {
		return err
	}

	if len(userIDs) == 0 {
		return nil // No users to create activity logs for
	}

	// Create activity logs for each user
	for _, userID := range userIDs {
		activities := NewActivityLogFactory().Count(10).ForUser(userID).Create()
		for _, activity := range activities {
			if err := s.db.Create(activity).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// SeedFiles seeds file data
func (s *DatabaseSeeder) SeedFiles() error {
	// Get some user IDs for files
	var userIDs []string
	if err := s.db.Model(&models.User{}).Select("id").Limit(10).Find(&userIDs).Error; err != nil {
		return err
	}

	if len(userIDs) == 0 {
		return nil // No users to create files for
	}

	// Create files for each user
	for _, userID := range userIDs {
		files := NewFileFactory().Count(5).ForUser(userID).Create()
		for _, file := range files {
			if err := s.db.Create(file).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// SeedSettings seeds settings data
func (s *DatabaseSeeder) SeedSettings() error {
	// Create global settings
	globalSettings := NewSettingFactory().Count(10).Global().Create()
	for _, setting := range globalSettings {
		if err := s.db.Create(setting).Error; err != nil {
			return err
		}
	}

	// Get some user IDs for user settings
	var userIDs []string
	if err := s.db.Model(&models.User{}).Select("id").Limit(5).Find(&userIDs).Error; err != nil {
		return err
	}

	// Create user-specific settings
	for _, userID := range userIDs {
		userSettings := NewSettingFactory().Count(5).ForUser(userID).Create()
		for _, setting := range userSettings {
			if err := s.db.Create(setting).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// SeedSessions seeds session data
func (s *DatabaseSeeder) SeedSessions() error {
	// Get some user IDs for sessions
	var userIDs []string
	if err := s.db.Model(&models.User{}).Select("id").Limit(10).Find(&userIDs).Error; err != nil {
		return err
	}

	if len(userIDs) == 0 {
		return nil // No users to create sessions for
	}

	// Create sessions for each user
	for _, userID := range userIDs {
		// Create active sessions
		activeSessions := NewSessionFactory(s.db).Count(2).Active().ForUser(userID).Create()
		for _, session := range activeSessions {
			if err := s.db.Create(session).Error; err != nil {
				return err
			}
		}

		// Create expired sessions
		expiredSessions := NewSessionFactory(s.db).Count(3).Expired().ForUser(userID).Create()
		for _, session := range expiredSessions {
			if err := s.db.Create(session).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// TestDataSeeder provides methods for seeding test data
type TestDataSeeder struct {
	db *gorm.DB
}

// NewTestDataSeeder creates a new test data seeder
func NewTestDataSeeder(db *gorm.DB) *TestDataSeeder {
	return &TestDataSeeder{db: db}
}

// SeedTestData seeds data for testing
func (s *TestDataSeeder) SeedTestData() error {
	// Create test users
	testUsers := NewUserFactory().Count(3).WithEmail("test@example.com").Create()
	for _, user := range testUsers {
		if err := s.db.Create(user).Error; err != nil {
			return err
		}
	}

	// Create test notifications
	if len(testUsers) > 0 {
		testNotifications := NewNotificationFactory().Count(5).ForUser(testUsers[0].ID).Create()
		for _, notification := range testNotifications {
			if err := s.db.Create(notification).Error; err != nil {
				return err
			}
		}
	}

	return nil
}

// CleanTestData cleans up test data
func (s *TestDataSeeder) CleanTestData() error {
	// Delete test data in reverse order of creation
	if err := s.db.Where("email LIKE ?", "test%").Delete(&models.User{}).Error; err != nil {
		return err
	}

	return nil
}

// FactoryRegistry holds all factory instances
type FactoryRegistry struct {
	factories map[string]interface{}
}

// NewFactoryRegistry creates a new factory registry
func NewFactoryRegistry() *FactoryRegistry {
	return &FactoryRegistry{
		factories: make(map[string]interface{}),
	}
}

// Register registers a factory
func (r *FactoryRegistry) Register(name string, factory interface{}) {
	r.factories[name] = factory
}

// Get gets a factory by name
func (r *FactoryRegistry) Get(name string) (interface{}, bool) {
	factory, exists := r.factories[name]
	return factory, exists
}

// GetUserFactory gets the user factory
func (r *FactoryRegistry) GetUserFactory() *UserFactory {
	if factory, exists := r.factories["user"]; exists {
		return factory.(*UserFactory)
	}
	return NewUserFactory()
}

// GetNotificationFactory gets the notification factory
func (r *FactoryRegistry) GetNotificationFactory() *NotificationFactory {
	if factory, exists := r.factories["notification"]; exists {
		return factory.(*NotificationFactory)
	}
	return NewNotificationFactory()
}

// Initialize initializes the factory registry with default factories
func (r *FactoryRegistry) Initialize() {
	r.Register("user", NewUserFactory())
	r.Register("notification", NewNotificationFactory())
	// Add more factories as they are created
}

// Global factory registry instance
var GlobalFactoryRegistry = NewFactoryRegistry()

// Initialize the global registry
func init() {
	GlobalFactoryRegistry.Initialize()
}
