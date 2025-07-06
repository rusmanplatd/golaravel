package tests

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

func TestBasicBroadcasting(t *testing.T) {
	// Create a simple logger that doesn't fail on unexpected calls
	simpleLogger, err := logger.NewLogger(nil)
	assert.NoError(t, err)

	// Create broadcaster
	broadcaster := broadcasting.NewBroadcastManager(simpleLogger)

	// Test that broadcaster was created
	assert.NotNil(t, broadcaster)

	// Create a simple event
	event := broadcasting.NewBaseBroadcastEvent(
		"test.event",
		[]string{"test-channel"},
		map[string]interface{}{"message": "hello"},
	)

	// Test event properties
	assert.Equal(t, "test.event", event.GetEventName())
	assert.Equal(t, []string{"test-channel"}, event.GetChannels())
	assert.Equal(t, map[string]interface{}{"message": "hello"}, event.GetData())
	assert.True(t, event.ShouldBroadcast())
}

func TestEventCreation(t *testing.T) {
	// Test creating different types of events
	event1 := broadcasting.NewBaseBroadcastEvent(
		"user.created",
		[]string{"users"},
		map[string]interface{}{"id": "123", "name": "John"},
	)

	assert.Equal(t, "user.created", event1.GetEventName())
	assert.Contains(t, event1.GetChannels(), "users")
	assert.Equal(t, "123", event1.GetData()["id"])

	// Test adding channels
	event1.AddChannel("admin")
	assert.Contains(t, event1.GetChannels(), "admin")

	// Test adding data
	event1.AddData("email", "john@example.com")
	assert.Equal(t, "john@example.com", event1.GetData()["email"])
}

func TestSimplePresenceManager(t *testing.T) {
	simpleLogger, err := logger.NewLogger(nil)
	assert.NoError(t, err)

	// Create presence manager
	pm := broadcasting.NewPresenceManager(simpleLogger)
	assert.NotNil(t, pm)

	// Test joining a presence channel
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
