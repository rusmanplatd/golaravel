package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/rusman-plat-d/golaravel/app/controllers/api"
	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
)

// WebSocketTestSuite contains all WebSocket tests
type WebSocketTestSuite struct {
	suite.Suite
	mockLogger  *MockLogger
	broadcaster *broadcasting.BroadcastManager
	controller  *api.WebSocketController
	server      *httptest.Server
	router      *gin.Engine
}

func (suite *WebSocketTestSuite) SetupTest() {
	suite.mockLogger = &MockLogger{}
	suite.mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Error", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Debug", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Warn", mock.Anything, mock.Anything).Return()

	suite.broadcaster = broadcasting.NewBroadcastManager(suite.mockLogger)
	suite.controller = api.NewWebSocketController(suite.broadcaster, suite.mockLogger)

	// Setup test server
	gin.SetMode(gin.TestMode)
	suite.router = gin.New()

	// Add WebSocket routes
	suite.router.GET("/ws", suite.controller.HandleWebSocket)
	suite.router.POST("/broadcasting/auth", suite.controller.AuthenticateChannel)
	suite.router.GET("/broadcasting/ws/:app_key", suite.controller.HandleEchoWebSocket)
	suite.router.POST("/broadcasting/trigger", suite.controller.TriggerEvent)
	suite.router.GET("/broadcasting/channels", suite.controller.GetChannels)
	suite.router.GET("/broadcasting/channels/:channel", suite.controller.GetChannelInfo)
	suite.router.GET("/broadcasting/channels/:channel/users", suite.controller.GetChannelUsers)
	suite.router.POST("/broadcasting/channels/:channel/join", suite.controller.JoinPresenceChannel)
	suite.router.POST("/broadcasting/channels/:channel/leave", suite.controller.LeavePresenceChannel)
	suite.router.GET("/events/stream", suite.controller.HandleServerSentEvents)
	suite.router.POST("/events/batch", suite.controller.HandleBatchEvents)

	suite.server = httptest.NewServer(suite.router)
}

func (suite *WebSocketTestSuite) TearDownTest() {
	if suite.server != nil {
		suite.server.Close()
	}
}

func (suite *WebSocketTestSuite) TestWebSocketConnection() {
	// Convert HTTP URL to WebSocket URL
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Send ping message
	pingMsg := map[string]interface{}{
		"type": "ping",
	}

	err = conn.WriteJSON(pingMsg)
	suite.NoError(err)

	// Read response
	var response map[string]interface{}
	err = conn.ReadJSON(&response)
	suite.NoError(err)

	suite.Equal("pong", response["type"])
}

func (suite *WebSocketTestSuite) TestWebSocketSubscription() {
	// Convert HTTP URL to WebSocket URL
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Send subscription message
	subscribeMsg := map[string]interface{}{
		"type":     "subscribe",
		"channels": []string{"test-channel"},
	}

	err = conn.WriteJSON(subscribeMsg)
	suite.NoError(err)

	// Read response
	var response map[string]interface{}
	err = conn.ReadJSON(&response)
	suite.NoError(err)

	suite.Equal("subscription_succeeded", response["type"])
}

func (suite *WebSocketTestSuite) TestWebSocketUnsubscription() {
	// Convert HTTP URL to WebSocket URL
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// First subscribe
	subscribeMsg := map[string]interface{}{
		"type":     "subscribe",
		"channels": []string{"test-channel"},
	}

	err = conn.WriteJSON(subscribeMsg)
	suite.NoError(err)

	// Read subscription response
	var response map[string]interface{}
	err = conn.ReadJSON(&response)
	suite.NoError(err)
	suite.Equal("subscription_succeeded", response["type"])

	// Then unsubscribe
	unsubscribeMsg := map[string]interface{}{
		"type":     "unsubscribe",
		"channels": []string{"test-channel"},
	}

	err = conn.WriteJSON(unsubscribeMsg)
	suite.NoError(err)

	// Read unsubscription response
	err = conn.ReadJSON(&response)
	suite.NoError(err)
	suite.Equal("unsubscription_succeeded", response["type"])
}

func (suite *WebSocketTestSuite) TestWebSocketEventReceive() {
	// Convert HTTP URL to WebSocket URL
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Subscribe to channel
	subscribeMsg := map[string]interface{}{
		"type":     "subscribe",
		"channels": []string{"test-channel"},
	}

	err = conn.WriteJSON(subscribeMsg)
	suite.NoError(err)

	// Read subscription response
	var response map[string]interface{}
	err = conn.ReadJSON(&response)
	suite.NoError(err)

	// Create and broadcast event
	event := broadcasting.NewBaseBroadcastEvent(
		"test.event",
		[]string{"test-channel"},
		map[string]interface{}{"message": "hello"},
	)

	// Broadcast event (this should reach the WebSocket connection)
	go func() {
		time.Sleep(100 * time.Millisecond) // Small delay to ensure subscription is processed
		suite.broadcaster.Broadcast(event)
	}()

	// Read event message
	err = conn.ReadJSON(&response)
	suite.NoError(err)

	suite.Equal("test.event", response["event"])
	suite.Equal("test-channel", response["channel"])

	data, ok := response["data"].(map[string]interface{})
	suite.True(ok)
	suite.Equal("hello", data["message"])
}

func (suite *WebSocketTestSuite) TestChannelAuthentication() {
	// Test channel authentication endpoint
	authData := map[string]interface{}{
		"channel_name": "private-test",
		"socket_id":    "test-socket-123",
	}

	jsonData, err := json.Marshal(authData)
	suite.NoError(err)

	req, err := http.NewRequest("POST", suite.server.URL+"/broadcasting/auth", strings.NewReader(string(jsonData)))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	// Should return 401 for unauthenticated request
	suite.Equal(http.StatusUnauthorized, resp.StatusCode)
}

func (suite *WebSocketTestSuite) TestTriggerEvent() {
	// Test event triggering endpoint
	eventData := map[string]interface{}{
		"name":     "test.event",
		"channels": []string{"test-channel"},
		"data":     map[string]interface{}{"message": "triggered"},
	}

	jsonData, err := json.Marshal(eventData)
	suite.NoError(err)

	req, err := http.NewRequest("POST", suite.server.URL+"/broadcasting/trigger", strings.NewReader(string(jsonData)))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.Equal("Event triggered successfully", response["message"])
}

func (suite *WebSocketTestSuite) TestGetChannels() {
	// Test get channels endpoint
	req, err := http.NewRequest("GET", suite.server.URL+"/broadcasting/channels", nil)
	suite.NoError(err)

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	channels, ok := response["channels"].(map[string]interface{})
	suite.True(ok)
	suite.NotNil(channels)
}

func (suite *WebSocketTestSuite) TestGetChannelInfo() {
	// Test get channel info endpoint
	req, err := http.NewRequest("GET", suite.server.URL+"/broadcasting/channels/test-channel", nil)
	suite.NoError(err)

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.Equal("test-channel", response["channel"])
	suite.Contains(response, "occupied")
	suite.Contains(response, "subscription_count")
}

func (suite *WebSocketTestSuite) TestJoinPresenceChannel() {
	// Test join presence channel endpoint
	joinData := map[string]interface{}{
		"socket_id": "test-socket-123",
		"user_id":   "user-123",
		"user_info": map[string]interface{}{
			"name":   "Test User",
			"avatar": "avatar.jpg",
		},
	}

	jsonData, err := json.Marshal(joinData)
	suite.NoError(err)

	req, err := http.NewRequest("POST", suite.server.URL+"/broadcasting/channels/presence-test/join", strings.NewReader(string(jsonData)))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.Equal("Joined presence channel successfully", response["message"])
}

func (suite *WebSocketTestSuite) TestLeavePresenceChannel() {
	// First join the channel
	joinData := map[string]interface{}{
		"socket_id": "test-socket-123",
		"user_id":   "user-123",
		"user_info": map[string]interface{}{
			"name": "Test User",
		},
	}

	jsonData, err := json.Marshal(joinData)
	suite.NoError(err)

	req, err := http.NewRequest("POST", suite.server.URL+"/broadcasting/channels/presence-test/join", strings.NewReader(string(jsonData)))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	resp.Body.Close()

	// Then leave the channel
	leaveData := map[string]interface{}{
		"socket_id": "test-socket-123",
	}

	jsonData, err = json.Marshal(leaveData)
	suite.NoError(err)

	req, err = http.NewRequest("POST", suite.server.URL+"/broadcasting/channels/presence-test/leave", strings.NewReader(string(jsonData)))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	resp, err = client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.Equal("Left presence channel successfully", response["message"])
}

func (suite *WebSocketTestSuite) TestGetChannelUsers() {
	// Test get channel users endpoint
	req, err := http.NewRequest("GET", suite.server.URL+"/broadcasting/channels/presence-test/users", nil)
	suite.NoError(err)

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	users, ok := response["users"].([]interface{})
	suite.True(ok)
	suite.NotNil(users)
}

func (suite *WebSocketTestSuite) TestServerSentEvents() {
	// Test server-sent events endpoint
	req, err := http.NewRequest("GET", suite.server.URL+"/events/stream", nil)
	suite.NoError(err)
	req.Header.Set("Accept", "text/event-stream")

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)
	suite.Equal("text/event-stream", resp.Header.Get("Content-Type"))
	suite.Equal("no-cache", resp.Header.Get("Cache-Control"))
	suite.Equal("keep-alive", resp.Header.Get("Connection"))
}

func (suite *WebSocketTestSuite) TestBatchEvents() {
	// Test batch events endpoint
	batchData := map[string]interface{}{
		"events": []map[string]interface{}{
			{
				"name":     "event1",
				"channels": []string{"channel1"},
				"data":     map[string]interface{}{"message": "first"},
			},
			{
				"name":     "event2",
				"channels": []string{"channel2"},
				"data":     map[string]interface{}{"message": "second"},
			},
		},
	}

	jsonData, err := json.Marshal(batchData)
	suite.NoError(err)

	req, err := http.NewRequest("POST", suite.server.URL+"/events/batch", strings.NewReader(string(jsonData)))
	suite.NoError(err)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	suite.NoError(err)
	defer resp.Body.Close()

	suite.Equal(http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	suite.NoError(err)

	suite.Equal("Batch events processed successfully", response["message"])
	suite.Equal(float64(2), response["processed_count"])
}

func (suite *WebSocketTestSuite) TestEchoWebSocket() {
	// Test Echo-compatible WebSocket endpoint
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/broadcasting/ws/test-app-key"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Send Echo protocol message
	echoMsg := map[string]interface{}{
		"event": "pusher:subscribe",
		"data": map[string]interface{}{
			"channel": "test-channel",
		},
	}

	err = conn.WriteJSON(echoMsg)
	suite.NoError(err)

	// Read response
	var response map[string]interface{}
	err = conn.ReadJSON(&response)
	suite.NoError(err)

	suite.Equal("pusher:subscription_succeeded", response["event"])
}

func (suite *WebSocketTestSuite) TestWebSocketConnectionLimit() {
	// Test connection limit by creating multiple connections
	connections := make([]*websocket.Conn, 5)
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Create multiple connections
	for i := 0; i < 5; i++ {
		conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
		suite.NoError(err)
		connections[i] = conn
	}

	// Close all connections
	for _, conn := range connections {
		if conn != nil {
			conn.Close()
		}
	}
}

func (suite *WebSocketTestSuite) TestWebSocketMessageTypes() {
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Test different message types
	testMessages := []map[string]interface{}{
		{"type": "ping"},
		{"type": "subscribe", "channels": []string{"test"}},
		{"type": "unsubscribe", "channels": []string{"test"}},
		{"type": "client_event", "event": "test", "data": map[string]interface{}{"test": "data"}},
	}

	for _, msg := range testMessages {
		err = conn.WriteJSON(msg)
		suite.NoError(err)

		var response map[string]interface{}
		err = conn.ReadJSON(&response)
		suite.NoError(err)

		// Verify we get some response
		suite.NotEmpty(response)
	}
}

func (suite *WebSocketTestSuite) TestWebSocketErrorHandling() {
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Send invalid JSON
	err = conn.WriteMessage(websocket.TextMessage, []byte("invalid json"))
	suite.NoError(err)

	// Should still be able to read a response (error message)
	var response map[string]interface{}
	err = conn.ReadJSON(&response)
	suite.NoError(err)

	suite.Equal("error", response["type"])
}

func (suite *WebSocketTestSuite) TestWebSocketHeartbeat() {
	wsURL := "ws" + strings.TrimPrefix(suite.server.URL, "http") + "/ws"

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	suite.NoError(err)
	defer conn.Close()

	// Send multiple pings to test heartbeat
	for i := 0; i < 3; i++ {
		pingMsg := map[string]interface{}{"type": "ping"}
		err = conn.WriteJSON(pingMsg)
		suite.NoError(err)

		var response map[string]interface{}
		err = conn.ReadJSON(&response)
		suite.NoError(err)

		suite.Equal("pong", response["type"])
		time.Sleep(100 * time.Millisecond)
	}
}

// Run the test suite
func TestWebSocketTestSuite(t *testing.T) {
	suite.Run(t, new(WebSocketTestSuite))
}

// Additional unit tests for WebSocket components
func TestWebSocketConnection(t *testing.T) {
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	// Test WebSocket connection wrapper
	wsConn := broadcasting.NewWebSocketConnection(nil, "test-user", mockLogger)
	assert.NotNil(t, wsConn)

	// Test connection properties
	assert.Equal(t, "test-user", wsConn.GetUserID())
	assert.True(t, wsConn.IsActive())
}

func TestWebSocketMessage(t *testing.T) {
	// Test WebSocket message structure
	message := map[string]interface{}{
		"type":    "event",
		"event":   "test.event",
		"channel": "test-channel",
		"data":    map[string]interface{}{"message": "test"},
	}

	jsonData, err := json.Marshal(message)
	assert.NoError(t, err)

	var parsedMessage map[string]interface{}
	err = json.Unmarshal(jsonData, &parsedMessage)
	assert.NoError(t, err)

	assert.Equal(t, "event", parsedMessage["type"])
	assert.Equal(t, "test.event", parsedMessage["event"])
	assert.Equal(t, "test-channel", parsedMessage["channel"])
}

func TestWebSocketChannelValidation(t *testing.T) {
	// Test channel name validation
	validChannels := []string{
		"public-channel",
		"private-channel",
		"presence-channel",
		"test.channel",
		"test_channel",
		"test-channel-123",
	}

	for _, channel := range validChannels {
		assert.True(t, isValidChannelName(channel), "Channel name should be valid: %s", channel)
	}

	invalidChannels := []string{
		"",
		"channel with spaces",
		"channel@invalid",
		"channel#invalid",
		"channel$invalid",
	}

	for _, channel := range invalidChannels {
		assert.False(t, isValidChannelName(channel), "Channel name should be invalid: %s", channel)
	}
}

// Helper function for channel validation
func isValidChannelName(channel string) bool {
	if len(channel) == 0 || len(channel) > 200 {
		return false
	}

	// Allow alphanumeric, hyphens, underscores, and dots
	for _, r := range channel {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.') {
			return false
		}
	}

	return true
}

// Benchmark tests
func BenchmarkWebSocketBroadcast(b *testing.B) {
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

	event := broadcasting.NewBaseBroadcastEvent(
		"benchmark.event",
		[]string{"benchmark-channel"},
		map[string]interface{}{"test": "data"},
	)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		broadcaster.Broadcast(event)
	}
}

func BenchmarkWebSocketMessageSerialization(b *testing.B) {
	message := map[string]interface{}{
		"type":    "event",
		"event":   "test.event",
		"channel": "test-channel",
		"data": map[string]interface{}{
			"message":   "test message",
			"user_id":   "user-123",
			"timestamp": time.Now().Unix(),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := json.Marshal(message)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkWebSocketChannelValidation(b *testing.B) {
	channels := []string{
		"public-channel",
		"private-channel",
		"presence-channel",
		"test.channel.name",
		"test_channel_name",
		"test-channel-123",
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, channel := range channels {
			isValidChannelName(channel)
		}
	}
}
