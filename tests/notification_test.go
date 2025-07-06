package tests

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/events"
)

// MockDatabase for testing
type MockDatabase struct {
	mock.Mock
}

func (m *MockDatabase) Create(value interface{}) *gorm.DB {
	args := m.Called(value)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Save(value interface{}) *gorm.DB {
	args := m.Called(value)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Find(dest interface{}, conds ...interface{}) *gorm.DB {
	args := m.Called(dest, conds)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) First(dest interface{}, conds ...interface{}) *gorm.DB {
	args := m.Called(dest, conds)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Where(query interface{}, args ...interface{}) *gorm.DB {
	mockArgs := m.Called(query, args)
	return mockArgs.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Delete(value interface{}, conds ...interface{}) *gorm.DB {
	args := m.Called(value, conds)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Updates(values interface{}) *gorm.DB {
	args := m.Called(values)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Model(value interface{}) *gorm.DB {
	args := m.Called(value)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Preload(query string, args ...interface{}) *gorm.DB {
	mockArgs := m.Called(query, args)
	return mockArgs.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Order(value interface{}) *gorm.DB {
	args := m.Called(value)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Limit(limit int) *gorm.DB {
	args := m.Called(limit)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Offset(offset int) *gorm.DB {
	args := m.Called(offset)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Count(count *int64) *gorm.DB {
	args := m.Called(count)
	return args.Get(0).(*gorm.DB)
}

func (m *MockDatabase) Error() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockDatabase) RowsAffected() int64 {
	args := m.Called()
	return args.Get(0).(int64)
}

// MockEventDispatcher for testing
type MockEventDispatcher struct {
	mock.Mock
	DispatchedEvents []events.Event
}

func (m *MockEventDispatcher) Dispatch(event events.Event) error {
	m.DispatchedEvents = append(m.DispatchedEvents, event)
	args := m.Called(event)
	return args.Error(0)
}

func (m *MockEventDispatcher) Listen(eventName string, listener events.Listener) {
	m.Called(eventName, listener)
}

func (m *MockEventDispatcher) ListenQueued(eventName string, listener events.Listener) {
	m.Called(eventName, listener)
}

func (m *MockEventDispatcher) Forget(eventName string) {
	m.Called(eventName)
}

func (m *MockEventDispatcher) HasListener(eventName string) bool {
	args := m.Called(eventName)
	return args.Bool(0)
}

func (m *MockEventDispatcher) GetListeners(eventName string) []events.Listener {
	args := m.Called(eventName)
	return args.Get(0).([]events.Listener)
}

func (m *MockEventDispatcher) SetBroadcaster(broadcaster interface{}) {
	m.Called(broadcaster)
}

func (m *MockEventDispatcher) SetQueueManager(queueManager interface{}) {
	m.Called(queueManager)
}

// NotificationTestSuite contains all notification tests
type NotificationTestSuite struct {
	suite.Suite
	mockDB         *MockDatabase
	mockLogger     *MockLogger
	mockDispatcher *MockEventDispatcher
	service        *services.NotificationService
}

func (suite *NotificationTestSuite) SetupTest() {
	suite.mockDB = &MockDatabase{}
	suite.mockLogger = &MockLogger{}
	suite.mockDispatcher = &MockEventDispatcher{}

	// Setup common mock expectations
	suite.mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Error", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Debug", mock.Anything, mock.Anything).Return()

	suite.mockDispatcher.On("Dispatch", mock.Anything).Return(nil)

	// Create service
	suite.service = services.NewNotificationService(
		suite.mockDB,
		suite.mockLogger,
		suite.mockDispatcher,
	)
}

func (suite *NotificationTestSuite) TestSendNotification() {
	// Create test notification data
	notification := &models.Notification{
		RecipientID:   "user-123",
		RecipientType: "user",
		Type:          "message",
		Title:         "Test Notification",
		Content:       "This is a test notification",
		Data:          map[string]interface{}{"key": "value"},
		Priority:      "normal",
		Status:        "pending",
	}

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Create", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)

	// Send notification
	err := suite.service.Send(notification)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Create", mock.AnythingOfType("*models.Notification"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationSentEvent"))
}

func (suite *NotificationTestSuite) TestSendNotificationToUser() {
	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Create", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)

	// Send notification to user
	err := suite.service.SendToUser(
		"user-123",
		"message",
		"User Notification",
		"This is a user notification",
		map[string]interface{}{"user_data": "test"},
	)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Create", mock.AnythingOfType("*models.Notification"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationSentEvent"))
}

func (suite *NotificationTestSuite) TestSendNotificationToMultipleUsers() {
	userIDs := []string{"user-1", "user-2", "user-3"}

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Create", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)

	// Send notification to multiple users
	err := suite.service.SendToUsers(
		userIDs,
		"broadcast",
		"Broadcast Notification",
		"This is a broadcast notification",
		map[string]interface{}{"broadcast_data": "test"},
	)

	// Assertions
	suite.NoError(err)

	// Verify create was called for each user
	suite.mockDB.AssertNumberOfCalls(suite.T(), "Create", len(userIDs))

	// Verify events were dispatched for each user
	suite.mockDispatcher.AssertNumberOfCalls(suite.T(), "Dispatch", len(userIDs))
}

func (suite *NotificationTestSuite) TestSendFromTemplate() {
	// Create test template
	template := &models.NotificationTemplate{
		Name:    "welcome",
		Type:    "email",
		Title:   "Welcome {{.Name}}!",
		Content: "Welcome to our platform, {{.Name}}!",
		Data:    map[string]interface{}{"default_key": "default_value"},
	}

	// Mock database operations for template retrieval
	mockResult := &gorm.DB{}
	suite.mockDB.On("First", mock.AnythingOfType("*models.NotificationTemplate"), mock.Anything).Return(mockResult).Run(func(args mock.Arguments) {
		dest := args.Get(0).(*models.NotificationTemplate)
		*dest = *template
	})
	suite.mockDB.On("Error").Return(nil)

	// Mock notification creation
	suite.mockDB.On("Create", mock.AnythingOfType("*models.Notification")).Return(mockResult)

	// Send from template
	err := suite.service.SendFromTemplate(
		"user-123",
		"welcome",
		map[string]interface{}{"Name": "John Doe"},
	)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "First", mock.AnythingOfType("*models.NotificationTemplate"), mock.Anything)
	suite.mockDB.AssertCalled(suite.T(), "Create", mock.AnythingOfType("*models.Notification"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationSentEvent"))
}

func (suite *NotificationTestSuite) TestGetNotificationsForUser() {
	userID := "user-123"

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Where", "recipient_id = ? AND recipient_type = ?", []interface{}{userID, "user"}).Return(suite.mockDB)
	suite.mockDB.On("Order", "created_at DESC").Return(suite.mockDB)
	suite.mockDB.On("Limit", 20).Return(suite.mockDB)
	suite.mockDB.On("Offset", 0).Return(suite.mockDB)
	suite.mockDB.On("Find", mock.AnythingOfType("*[]models.Notification")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)

	// Get notifications
	notifications, err := suite.service.GetNotificationsForUser(userID, 1, 20)

	// Assertions
	suite.NoError(err)
	suite.NotNil(notifications)
	suite.mockDB.AssertCalled(suite.T(), "Where", "recipient_id = ? AND recipient_type = ?", []interface{}{userID, "user"})
	suite.mockDB.AssertCalled(suite.T(), "Find", mock.AnythingOfType("*[]models.Notification"))
}

func (suite *NotificationTestSuite) TestMarkAsRead() {
	notificationID := "notification-123"
	userID := "user-123"

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Model", mock.AnythingOfType("*models.Notification")).Return(suite.mockDB)
	suite.mockDB.On("Where", "id = ? AND recipient_id = ?", notificationID, userID).Return(suite.mockDB)
	suite.mockDB.On("Updates", mock.AnythingOfType("map[string]interface {}")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)
	suite.mockDB.On("RowsAffected").Return(int64(1))

	// Mark as read
	err := suite.service.MarkAsRead(notificationID, userID)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Updates", mock.AnythingOfType("map[string]interface {}"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationReadEvent"))
}

func (suite *NotificationTestSuite) TestMarkAllAsRead() {
	userID := "user-123"

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Model", mock.AnythingOfType("*models.Notification")).Return(suite.mockDB)
	suite.mockDB.On("Where", "recipient_id = ? AND recipient_type = ? AND read_at IS NULL", userID, "user").Return(suite.mockDB)
	suite.mockDB.On("Updates", mock.AnythingOfType("map[string]interface {}")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)
	suite.mockDB.On("RowsAffected").Return(int64(5))

	// Mark all as read
	err := suite.service.MarkAllAsRead(userID)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Updates", mock.AnythingOfType("map[string]interface {}"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationBulkReadEvent"))
}

func (suite *NotificationTestSuite) TestDeleteNotification() {
	notificationID := "notification-123"
	userID := "user-123"

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Where", "id = ? AND recipient_id = ?", notificationID, userID).Return(suite.mockDB)
	suite.mockDB.On("Delete", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)
	suite.mockDB.On("RowsAffected").Return(int64(1))

	// Delete notification
	err := suite.service.DeleteNotification(notificationID, userID)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Delete", mock.AnythingOfType("*models.Notification"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationDeletedEvent"))
}

func (suite *NotificationTestSuite) TestGetUnreadCount() {
	userID := "user-123"

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Model", mock.AnythingOfType("*models.Notification")).Return(suite.mockDB)
	suite.mockDB.On("Where", "recipient_id = ? AND recipient_type = ? AND read_at IS NULL", userID, "user").Return(suite.mockDB)
	suite.mockDB.On("Count", mock.AnythingOfType("*int64")).Return(mockResult).Run(func(args mock.Arguments) {
		count := args.Get(0).(*int64)
		*count = 5
	})
	suite.mockDB.On("Error").Return(nil)

	// Get unread count
	count, err := suite.service.GetUnreadCount(userID)

	// Assertions
	suite.NoError(err)
	suite.Equal(int64(5), count)
	suite.mockDB.AssertCalled(suite.T(), "Count", mock.AnythingOfType("*int64"))
}

func (suite *NotificationTestSuite) TestCreateTemplate() {
	template := &models.NotificationTemplate{
		Name:    "test-template",
		Type:    "email",
		Title:   "Test Template",
		Content: "This is a test template",
		Data:    map[string]interface{}{"key": "value"},
	}

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Create", mock.AnythingOfType("*models.NotificationTemplate")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)

	// Create template
	err := suite.service.CreateTemplate(template)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Create", mock.AnythingOfType("*models.NotificationTemplate"))
}

func (suite *NotificationTestSuite) TestGetTemplate() {
	templateName := "test-template"

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("First", mock.AnythingOfType("*models.NotificationTemplate"), "name = ?", templateName).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)

	// Get template
	template, err := suite.service.GetTemplate(templateName)

	// Assertions
	suite.NoError(err)
	suite.NotNil(template)
	suite.mockDB.AssertCalled(suite.T(), "First", mock.AnythingOfType("*models.NotificationTemplate"), "name = ?", templateName)
}

func (suite *NotificationTestSuite) TestSetUserPreferences() {
	userID := "user-123"
	preferences := map[string]interface{}{
		"email_notifications": true,
		"push_notifications":  false,
		"sms_notifications":   true,
	}

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Where", "user_id = ?", userID).Return(suite.mockDB)
	suite.mockDB.On("First", mock.AnythingOfType("*models.NotificationPreference")).Return(mockResult)
	suite.mockDB.On("Error").Return(gorm.ErrRecordNotFound)
	suite.mockDB.On("Create", mock.AnythingOfType("*models.NotificationPreference")).Return(mockResult)

	// Set preferences
	err := suite.service.SetUserPreferences(userID, preferences)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Create", mock.AnythingOfType("*models.NotificationPreference"))
}

func (suite *NotificationTestSuite) TestGetUserPreferences() {
	userID := "user-123"

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Where", "user_id = ?", userID).Return(suite.mockDB)
	suite.mockDB.On("First", mock.AnythingOfType("*models.NotificationPreference")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)

	// Get preferences
	preferences, err := suite.service.GetUserPreferences(userID)

	// Assertions
	suite.NoError(err)
	suite.NotNil(preferences)
	suite.mockDB.AssertCalled(suite.T(), "First", mock.AnythingOfType("*models.NotificationPreference"))
}

func (suite *NotificationTestSuite) TestBulkMarkAsRead() {
	userID := "user-123"
	notificationIDs := []string{"notif-1", "notif-2", "notif-3"}

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Model", mock.AnythingOfType("*models.Notification")).Return(suite.mockDB)
	suite.mockDB.On("Where", "id IN ? AND recipient_id = ?", notificationIDs, userID).Return(suite.mockDB)
	suite.mockDB.On("Updates", mock.AnythingOfType("map[string]interface {}")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)
	suite.mockDB.On("RowsAffected").Return(int64(3))

	// Bulk mark as read
	err := suite.service.BulkMarkAsRead(notificationIDs, userID)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Updates", mock.AnythingOfType("map[string]interface {}"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationBulkReadEvent"))
}

func (suite *NotificationTestSuite) TestBulkDelete() {
	userID := "user-123"
	notificationIDs := []string{"notif-1", "notif-2", "notif-3"}

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Where", "id IN ? AND recipient_id = ?", notificationIDs, userID).Return(suite.mockDB)
	suite.mockDB.On("Delete", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)
	suite.mockDB.On("RowsAffected").Return(int64(3))

	// Bulk delete
	err := suite.service.BulkDelete(notificationIDs, userID)

	// Assertions
	suite.NoError(err)
	suite.mockDB.AssertCalled(suite.T(), "Delete", mock.AnythingOfType("*models.Notification"))
	suite.mockDispatcher.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.NotificationBulkDeletedEvent"))
}

func (suite *NotificationTestSuite) TestCleanupOldNotifications() {
	days := 30

	// Mock database operations
	mockResult := &gorm.DB{}
	suite.mockDB.On("Where", "created_at < ?", mock.AnythingOfType("time.Time")).Return(suite.mockDB)
	suite.mockDB.On("Delete", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	suite.mockDB.On("Error").Return(nil)
	suite.mockDB.On("RowsAffected").Return(int64(10))

	// Cleanup old notifications
	count, err := suite.service.CleanupOldNotifications(days)

	// Assertions
	suite.NoError(err)
	suite.Equal(int64(10), count)
	suite.mockDB.AssertCalled(suite.T(), "Delete", mock.AnythingOfType("*models.Notification"))
}

// Run the test suite
func TestNotificationTestSuite(t *testing.T) {
	suite.Run(t, new(NotificationTestSuite))
}

// Test notification events
func TestNotificationEvents(t *testing.T) {
	// Test NotificationSentEvent
	notification := &models.Notification{
		ID:            "notif-123",
		RecipientID:   "user-123",
		RecipientType: "user",
		Type:          "message",
		Title:         "Test Notification",
		Content:       "Test content",
	}

	event := events.NewNotificationSentEvent(notification)
	assert.Equal(t, "notification.sent", event.GetEventName())
	assert.Equal(t, []string{"user.user-123"}, event.GetChannels())
	assert.True(t, event.ShouldBroadcast())

	data := event.GetData()
	assert.Equal(t, "notif-123", data["notification_id"])
	assert.Equal(t, "user-123", data["recipient_id"])
	assert.Equal(t, "message", data["type"])
	assert.Equal(t, "Test Notification", data["title"])
	assert.Equal(t, "Test content", data["content"])
}

func TestNotificationReadEvent(t *testing.T) {
	event := events.NewNotificationReadEvent("notif-123", "user-123")
	assert.Equal(t, "notification.read", event.GetEventName())
	assert.Equal(t, []string{"user.user-123"}, event.GetChannels())
	assert.True(t, event.ShouldBroadcast())

	data := event.GetData()
	assert.Equal(t, "notif-123", data["notification_id"])
	assert.Equal(t, "user-123", data["recipient_id"])
}

func TestNotificationDeletedEvent(t *testing.T) {
	event := events.NewNotificationDeletedEvent("notif-123", "user-123")
	assert.Equal(t, "notification.deleted", event.GetEventName())
	assert.Equal(t, []string{"user.user-123"}, event.GetChannels())
	assert.True(t, event.ShouldBroadcast())

	data := event.GetData()
	assert.Equal(t, "notif-123", data["notification_id"])
	assert.Equal(t, "user-123", data["recipient_id"])
}

func TestNotificationBulkReadEvent(t *testing.T) {
	notificationIDs := []string{"notif-1", "notif-2", "notif-3"}
	event := events.NewNotificationBulkReadEvent(notificationIDs, "user-123")
	assert.Equal(t, "notification.bulk.read", event.GetEventName())
	assert.Equal(t, []string{"user.user-123"}, event.GetChannels())
	assert.True(t, event.ShouldBroadcast())

	data := event.GetData()
	assert.Equal(t, notificationIDs, data["notification_ids"])
	assert.Equal(t, "user-123", data["recipient_id"])
	assert.Equal(t, 3, data["count"])
}

func TestNotificationBulkDeletedEvent(t *testing.T) {
	notificationIDs := []string{"notif-1", "notif-2", "notif-3"}
	event := events.NewNotificationBulkDeletedEvent(notificationIDs, "user-123")
	assert.Equal(t, "notification.bulk.deleted", event.GetEventName())
	assert.Equal(t, []string{"user.user-123"}, event.GetChannels())
	assert.True(t, event.ShouldBroadcast())

	data := event.GetData()
	assert.Equal(t, notificationIDs, data["notification_ids"])
	assert.Equal(t, "user-123", data["recipient_id"])
	assert.Equal(t, 3, data["count"])
}

// Test notification models
func TestNotificationModel(t *testing.T) {
	notification := &models.Notification{
		RecipientID:   "user-123",
		RecipientType: "user",
		Type:          "message",
		Title:         "Test Notification",
		Content:       "Test content",
		Data:          map[string]interface{}{"key": "value"},
		Priority:      "high",
		Status:        "pending",
	}

	// Test JSON serialization
	jsonData, err := json.Marshal(notification)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "user-123")
	assert.Contains(t, string(jsonData), "Test Notification")

	// Test JSON deserialization
	var deserializedNotification models.Notification
	err = json.Unmarshal(jsonData, &deserializedNotification)
	assert.NoError(t, err)
	assert.Equal(t, "user-123", deserializedNotification.RecipientID)
	assert.Equal(t, "Test Notification", deserializedNotification.Title)
}

func TestNotificationTemplate(t *testing.T) {
	template := &models.NotificationTemplate{
		Name:    "welcome",
		Type:    "email",
		Title:   "Welcome {{.Name}}!",
		Content: "Welcome to our platform, {{.Name}}!",
		Data:    map[string]interface{}{"default_key": "default_value"},
	}

	// Test JSON serialization
	jsonData, err := json.Marshal(template)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "welcome")
	assert.Contains(t, string(jsonData), "Welcome {{.Name}}!")

	// Test JSON deserialization
	var deserializedTemplate models.NotificationTemplate
	err = json.Unmarshal(jsonData, &deserializedTemplate)
	assert.NoError(t, err)
	assert.Equal(t, "welcome", deserializedTemplate.Name)
	assert.Equal(t, "Welcome {{.Name}}!", deserializedTemplate.Title)
}

func TestNotificationPreference(t *testing.T) {
	preference := &models.NotificationPreference{
		UserID: "user-123",
		Preferences: map[string]interface{}{
			"email_notifications": true,
			"push_notifications":  false,
			"sms_notifications":   true,
		},
	}

	// Test JSON serialization
	jsonData, err := json.Marshal(preference)
	assert.NoError(t, err)
	assert.Contains(t, string(jsonData), "user-123")

	// Test JSON deserialization
	var deserializedPreference models.NotificationPreference
	err = json.Unmarshal(jsonData, &deserializedPreference)
	assert.NoError(t, err)
	assert.Equal(t, "user-123", deserializedPreference.UserID)
	assert.True(t, deserializedPreference.Preferences["email_notifications"].(bool))
}

// Benchmark tests
func BenchmarkNotificationSend(b *testing.B) {
	mockDB := &MockDatabase{}
	mockLogger := &MockLogger{}
	mockDispatcher := &MockEventDispatcher{}

	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockDispatcher.On("Dispatch", mock.Anything).Return(nil)

	mockResult := &gorm.DB{}
	mockDB.On("Create", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	mockDB.On("Error").Return(nil)

	service := services.NewNotificationService(mockDB, mockLogger, mockDispatcher)

	notification := &models.Notification{
		RecipientID:   "user-123",
		RecipientType: "user",
		Type:          "message",
		Title:         "Benchmark Notification",
		Content:       "Benchmark content",
		Priority:      "normal",
		Status:        "pending",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.Send(notification)
	}
}

func BenchmarkNotificationBulkSend(b *testing.B) {
	mockDB := &MockDatabase{}
	mockLogger := &MockLogger{}
	mockDispatcher := &MockEventDispatcher{}

	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockDispatcher.On("Dispatch", mock.Anything).Return(nil)

	mockResult := &gorm.DB{}
	mockDB.On("Create", mock.AnythingOfType("*models.Notification")).Return(mockResult)
	mockDB.On("Error").Return(nil)

	service := services.NewNotificationService(mockDB, mockLogger, mockDispatcher)

	userIDs := make([]string, 100)
	for i := 0; i < 100; i++ {
		userIDs[i] = fmt.Sprintf("user-%d", i)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		service.SendToUsers(
			userIDs,
			"broadcast",
			"Benchmark Notification",
			"Benchmark content",
			map[string]interface{}{"benchmark": true},
		)
	}
}
