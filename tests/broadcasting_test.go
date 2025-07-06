package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// MockLogger implements logger.Logger for testing
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Debug(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Info(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Warn(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Error(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Fatal(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Emergency(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Alert(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Critical(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Notice(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) Log(level logger.LogLevel, msg string, fields ...logger.Field) {
	m.Called(level, msg, fields)
}

func (m *MockLogger) WithContext(ctx context.Context) logger.Logger {
	return m
}

func (m *MockLogger) WithFields(fields ...logger.Field) logger.Logger {
	return m
}

func (m *MockLogger) WithChannel(channel string) logger.Logger {
	return m
}

func (m *MockLogger) Channel(name string) logger.Logger {
	return m
}

func (m *MockLogger) Stack(channels ...string) logger.Logger {
	return m
}

func (m *MockLogger) Write(level logger.LogLevel, msg string, context map[string]interface{}) {
	m.Called(level, msg, context)
}

func (m *MockLogger) Listen(callback func(logger.LogEntry)) {
	m.Called(callback)
}

func (m *MockLogger) Profile(name string) func() {
	return func() {}
}

func (m *MockLogger) Deprecation(msg string, fields ...logger.Field) {
	m.Called(msg, fields)
}

func (m *MockLogger) When(condition bool) logger.ConditionalLogger {
	return &mockConditionalLogger{}
}

func (m *MockLogger) Unless(condition bool) logger.ConditionalLogger {
	return &mockConditionalLogger{}
}

func (m *MockLogger) Sync() error {
	return nil
}

type mockConditionalLogger struct{}

func (m *mockConditionalLogger) Debug(msg string, fields ...logger.Field)                      {}
func (m *mockConditionalLogger) Info(msg string, fields ...logger.Field)                       {}
func (m *mockConditionalLogger) Warn(msg string, fields ...logger.Field)                       {}
func (m *mockConditionalLogger) Error(msg string, fields ...logger.Field)                      {}
func (m *mockConditionalLogger) Fatal(msg string, fields ...logger.Field)                      {}
func (m *mockConditionalLogger) Log(level logger.LogLevel, msg string, fields ...logger.Field) {}

// MockBroadcastEvent for testing
type MockBroadcastEvent struct {
	EventName   string
	Channels    []string
	Data        map[string]interface{}
	ShouldBcast bool
	BcastAs     string
}

func (m *MockBroadcastEvent) GetEventName() string {
	return m.EventName
}

func (m *MockBroadcastEvent) GetChannels() []string {
	return m.Channels
}

func (m *MockBroadcastEvent) GetData() map[string]interface{} {
	return m.Data
}

func (m *MockBroadcastEvent) ShouldBroadcast() bool {
	return m.ShouldBcast
}

func (m *MockBroadcastEvent) GetBroadcastAs() string {
	if m.BcastAs != "" {
		return m.BcastAs
	}
	return m.EventName
}

// MockConnection for testing
type MockConnection struct {
	ID       string
	UserID   string
	Channels []string
	Active   bool
	SentData [][]byte
}

func (m *MockConnection) GetID() string {
	return m.ID
}

func (m *MockConnection) GetUserID() string {
	return m.UserID
}

func (m *MockConnection) Send(data []byte) error {
	m.SentData = append(m.SentData, data)
	return nil
}

func (m *MockConnection) Close() error {
	m.Active = false
	return nil
}

func (m *MockConnection) IsActive() bool {
	return m.Active
}

func (m *MockConnection) GetChannels() []string {
	return m.Channels
}

func (m *MockConnection) SetChannels(channels []string) {
	m.Channels = channels
}

// BroadcastingTestSuite contains all broadcasting tests
type BroadcastingTestSuite struct {
	suite.Suite
	mockLogger     *MockLogger
	broadcaster    *broadcasting.BroadcastManager
	testConnection *MockConnection
}

func (suite *BroadcastingTestSuite) SetupTest() {
	suite.mockLogger = &MockLogger{}
	suite.mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Error", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Warn", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Debug", mock.Anything, mock.Anything).Return()

	suite.broadcaster = broadcasting.NewBroadcastManager(suite.mockLogger)

	suite.testConnection = &MockConnection{
		ID:       "test-conn-1",
		UserID:   "user-123",
		Channels: []string{},
		Active:   true,
		SentData: [][]byte{},
	}
}

func (suite *BroadcastingTestSuite) TestBroadcastEvent() {
	// Create test event
	event := &MockBroadcastEvent{
		EventName:   "test.event",
		Channels:    []string{"test-channel"},
		Data:        map[string]interface{}{"message": "hello"},
		ShouldBcast: true,
		BcastAs:     "TestEvent",
	}

	// Subscribe connection to channel
	err := suite.broadcaster.Subscribe(suite.testConnection, []string{"test-channel"})
	suite.NoError(err)

	// Broadcast event
	err = suite.broadcaster.Broadcast(event)
	suite.NoError(err)

	// Verify data was sent
	suite.Len(suite.testConnection.SentData, 1)

	// Parse sent data
	var sentMessage map[string]interface{}
	err = json.Unmarshal(suite.testConnection.SentData[0], &sentMessage)
	suite.NoError(err)

	suite.Equal("TestEvent", sentMessage["event"])
	suite.Equal(event.Data, sentMessage["data"])
}

func (suite *BroadcastingTestSuite) TestBroadcastToSpecificChannel() {
	// Create test event
	event := &MockBroadcastEvent{
		EventName:   "channel.specific",
		Channels:    []string{"specific-channel"},
		Data:        map[string]interface{}{"data": "specific"},
		ShouldBcast: true,
	}

	// Subscribe to different channels
	err := suite.broadcaster.Subscribe(suite.testConnection, []string{"other-channel"})
	suite.NoError(err)

	// Broadcast to specific channel
	err = suite.broadcaster.BroadcastToChannel("specific-channel", event)
	suite.NoError(err)

	// Should not receive data (not subscribed to specific-channel)
	suite.Len(suite.testConnection.SentData, 0)

	// Subscribe to specific channel
	err = suite.broadcaster.Subscribe(suite.testConnection, []string{"specific-channel"})
	suite.NoError(err)

	// Broadcast again
	err = suite.broadcaster.BroadcastToChannel("specific-channel", event)
	suite.NoError(err)

	// Should receive data now
	suite.Len(suite.testConnection.SentData, 1)
}

func (suite *BroadcastingTestSuite) TestBroadcastToUser() {
	// Create test event
	event := &MockBroadcastEvent{
		EventName:   "user.message",
		Channels:    []string{},
		Data:        map[string]interface{}{"message": "personal"},
		ShouldBcast: true,
	}

	// Broadcast to user
	err := suite.broadcaster.BroadcastToUser("user-123", event)
	suite.NoError(err)

	// Should receive data
	suite.Len(suite.testConnection.SentData, 1)

	// Broadcast to different user
	suite.testConnection.SentData = [][]byte{} // Reset
	err = suite.broadcaster.BroadcastToUser("user-456", event)
	suite.NoError(err)

	// Should not receive data
	suite.Len(suite.testConnection.SentData, 0)
}

func (suite *BroadcastingTestSuite) TestChannelSubscription() {
	// Test subscription
	err := suite.broadcaster.Subscribe(suite.testConnection, []string{"channel1", "channel2"})
	suite.NoError(err)

	// Verify channels
	channels := suite.testConnection.GetChannels()
	suite.Contains(channels, "channel1")
	suite.Contains(channels, "channel2")

	// Test unsubscription
	err = suite.broadcaster.Unsubscribe(suite.testConnection, []string{"channel1"})
	suite.NoError(err)

	// Verify channel removed
	channels = suite.testConnection.GetChannels()
	suite.NotContains(channels, "channel1")
	suite.Contains(channels, "channel2")
}

func (suite *BroadcastingTestSuite) TestPresenceChannelJoin() {
	// Join presence channel
	user, err := suite.broadcaster.JoinPresenceChannel(
		"presence-chat",
		suite.testConnection.GetID(),
		suite.testConnection.GetUserID(),
		map[string]interface{}{
			"name":   "Test User",
			"avatar": "avatar.jpg",
		},
	)

	suite.NoError(err)
	suite.NotNil(user)
	suite.Equal("user-123", user.UserID)
	suite.Equal("Test User", user.UserInfo["name"])
}

func (suite *BroadcastingTestSuite) TestPresenceChannelLeave() {
	// First join
	_, err := suite.broadcaster.JoinPresenceChannel(
		"presence-chat",
		suite.testConnection.GetID(),
		suite.testConnection.GetUserID(),
		map[string]interface{}{"name": "Test User"},
	)
	suite.NoError(err)

	// Then leave
	user, err := suite.broadcaster.LeavePresenceChannel("presence-chat", suite.testConnection.GetID())
	suite.NoError(err)
	suite.NotNil(user)
}

func (suite *BroadcastingTestSuite) TestGetChannelConnections() {
	// Subscribe connection
	err := suite.broadcaster.Subscribe(suite.testConnection, []string{"test-channel"})
	suite.NoError(err)

	// Get connections
	connections := suite.broadcaster.GetChannelConnections("test-channel")
	suite.Len(connections, 1)
	suite.Equal(suite.testConnection.GetID(), connections[0].GetID())
}

func (suite *BroadcastingTestSuite) TestEventShouldNotBroadcast() {
	// Create event that should not broadcast
	event := &MockBroadcastEvent{
		EventName:   "no.broadcast",
		Channels:    []string{"test-channel"},
		Data:        map[string]interface{}{"test": "data"},
		ShouldBcast: false,
	}

	// Subscribe connection
	err := suite.broadcaster.Subscribe(suite.testConnection, []string{"test-channel"})
	suite.NoError(err)

	// Try to broadcast
	err = suite.broadcaster.Broadcast(event)
	suite.NoError(err)

	// Should not receive any data
	suite.Len(suite.testConnection.SentData, 0)
}

func (suite *BroadcastingTestSuite) TestMultipleConnections() {
	// Create second connection
	conn2 := &MockConnection{
		ID:       "test-conn-2",
		UserID:   "user-456",
		Channels: []string{},
		Active:   true,
		SentData: [][]byte{},
	}

	// Subscribe both to same channel
	err := suite.broadcaster.Subscribe(suite.testConnection, []string{"shared-channel"})
	suite.NoError(err)

	err = suite.broadcaster.Subscribe(conn2, []string{"shared-channel"})
	suite.NoError(err)

	// Broadcast event
	event := &MockBroadcastEvent{
		EventName:   "shared.event",
		Channels:    []string{"shared-channel"},
		Data:        map[string]interface{}{"shared": "data"},
		ShouldBcast: true,
	}

	err = suite.broadcaster.Broadcast(event)
	suite.NoError(err)

	// Both should receive data
	suite.Len(suite.testConnection.SentData, 1)
	suite.Len(conn2.SentData, 1)
}

// WebSocket integration tests
func (suite *BroadcastingTestSuite) TestWebSocketHandler() {
	// Create WebSocket handler
	handler := broadcasting.NewWebSocketHandler(suite.broadcaster, suite.mockLogger)

	// Create test server
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.GET("/ws", func(c *gin.Context) {
		handler.HandleWebSocket(c.Writer, c.Request)
	})

	server := httptest.NewServer(router)
	defer server.Close()

	// Convert HTTP URL to WebSocket URL
	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Test connection by sending a ping
	err = conn.WriteMessage(websocket.TextMessage, []byte(`{"type":"ping"}`))
	suite.NoError(err)

	// Read response
	_, message, err := conn.ReadMessage()
	suite.NoError(err)

	var response map[string]interface{}
	err = json.Unmarshal(message, &response)
	suite.NoError(err)

	suite.Equal("pong", response["type"])
}

func (suite *BroadcastingTestSuite) TestWebSocketSubscription() {
	// This would require a more complex setup with actual WebSocket connections
	// For now, we test the subscription logic through the broadcaster directly

	handler := broadcasting.NewWebSocketHandler(suite.broadcaster, suite.mockLogger)
	suite.NotNil(handler)

	// Create a mock WebSocket connection wrapper
	wsConn := broadcasting.NewWebSocketConnection(nil, "test-user", suite.mockLogger)
	suite.NotNil(wsConn)
}

// Run the test suite
func TestBroadcastingTestSuite(t *testing.T) {
	suite.Run(t, new(BroadcastingTestSuite))
}

// Additional unit tests
func TestBaseBroadcastEvent(t *testing.T) {
	event := broadcasting.NewBaseBroadcastEvent(
		"test.event",
		[]string{"channel1", "channel2"},
		map[string]interface{}{"key": "value"},
	)

	assert.Equal(t, "test.event", event.GetEventName())
	assert.Equal(t, []string{"channel1", "channel2"}, event.GetChannels())
	assert.Equal(t, map[string]interface{}{"key": "value"}, event.GetData())
	assert.True(t, event.ShouldBroadcast())
	assert.Equal(t, "test.event", event.GetBroadcastAs())

	// Test setting broadcast name
	event.SetBroadcastAs("CustomEvent")
	assert.Equal(t, "CustomEvent", event.GetBroadcastAs())

	// Test adding channels and data
	event.AddChannel("channel3")
	assert.Contains(t, event.GetChannels(), "channel3")

	event.AddData("new_key", "new_value")
	assert.Equal(t, "new_value", event.GetData()["new_key"])
}

func TestPresenceManager(t *testing.T) {
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	pm := broadcasting.NewPresenceManager(mockLogger)
	assert.NotNil(t, pm)

	// Test joining presence channel
	user, err := pm.JoinChannel("presence-test", "conn1", "user1", map[string]interface{}{
		"name": "User One",
	})

	assert.NoError(t, err)
	assert.NotNil(t, user)
	assert.Equal(t, "user1", user.UserID)
	assert.Equal(t, "User One", user.UserInfo["name"])

	// Test getting channel users
	users, err := pm.GetChannelUsers("presence-test")
	assert.NoError(t, err)
	assert.Len(t, users, 1)

	// Test leaving channel
	leftUser, err := pm.LeaveChannel("presence-test", "conn1")
	assert.NoError(t, err)
	assert.NotNil(t, leftUser)

	// Channel should be empty now
	users, err = pm.GetChannelUsers("presence-test")
	assert.NoError(t, err)
	assert.Len(t, users, 0)
}

func TestChannelManagement(t *testing.T) {
	// Test channel creation
	channel := broadcasting.NewChannel("test-channel", false, false)
	assert.Equal(t, "test-channel", channel.Name)
	assert.False(t, channel.Private)
	assert.False(t, channel.Presence)

	// Test private channel
	privateChannel := broadcasting.NewChannel("private-channel", true, false)
	assert.True(t, privateChannel.Private)

	// Test presence channel
	presenceChannel := broadcasting.NewChannel("presence-channel", true, true)
	assert.True(t, presenceChannel.Private)
	assert.True(t, presenceChannel.Presence)

	// Test adding/removing connections
	mockConn := &MockConnection{ID: "conn1", Active: true}

	channel.AddConnection(mockConn)
	assert.Equal(t, 1, channel.GetConnectionCount())

	connections := channel.GetConnections()
	assert.Len(t, connections, 1)
	assert.Equal(t, "conn1", connections[0].GetID())

	channel.RemoveConnection("conn1")
	assert.Equal(t, 0, channel.GetConnectionCount())
}

// Benchmark tests
func BenchmarkBroadcastToChannel(b *testing.B) {
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	broadcaster := broadcasting.NewBroadcastManager(mockLogger)

	// Create test connections
	connections := make([]*MockConnection, 100)
	for i := 0; i < 100; i++ {
		conn := &MockConnection{
			ID:     fmt.Sprintf("conn-%d", i),
			Active: true,
		}
		connections[i] = conn
		broadcaster.Subscribe(conn, []string{"benchmark-channel"})
	}

	event := &MockBroadcastEvent{
		EventName:   "benchmark.event",
		Channels:    []string{"benchmark-channel"},
		Data:        map[string]interface{}{"test": "data"},
		ShouldBcast: true,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		broadcaster.Broadcast(event)
	}
}

func BenchmarkPresenceChannelJoin(b *testing.B) {
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()

	broadcaster := broadcasting.NewBroadcastManager(mockLogger)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		broadcaster.JoinPresenceChannel(
			"presence-benchmark",
			fmt.Sprintf("conn-%d", i),
			fmt.Sprintf("user-%d", i),
			map[string]interface{}{"name": fmt.Sprintf("User %d", i)},
		)
	}
}
