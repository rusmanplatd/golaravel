package tests

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/rusman-plat-d/golaravel/internal/events"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// MockEvent for testing
type MockEvent struct {
	Name                string
	Data                map[string]interface{}
	Channels            []string
	ShouldBroadcastFlag bool
	BroadcastAs         string
}

func (m *MockEvent) GetEventName() string {
	return m.Name
}

func (m *MockEvent) GetData() map[string]interface{} {
	return m.Data
}

func (m *MockEvent) GetChannels() []string {
	return m.Channels
}

func (m *MockEvent) ShouldBroadcast() bool {
	return m.ShouldBroadcastFlag
}

func (m *MockEvent) GetBroadcastAs() string {
	if m.BroadcastAs != "" {
		return m.BroadcastAs
	}
	return m.Name
}

// MockListener for testing
type MockListener struct {
	HandleFunc func(event events.Event) error
	CallCount  int
	mutex      sync.Mutex
}

func (m *MockListener) Handle(event events.Event) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.CallCount++
	if m.HandleFunc != nil {
		return m.HandleFunc(event)
	}
	return nil
}

func (m *MockListener) GetCallCount() int {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.CallCount
}

// MockBroadcaster for testing
type MockBroadcaster struct {
	mock.Mock
	BroadcastedEvents []events.Event
	mutex             sync.Mutex
}

func (m *MockBroadcaster) Broadcast(event events.Event) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.BroadcastedEvents = append(m.BroadcastedEvents, event)
	args := m.Called(event)
	return args.Error(0)
}

func (m *MockBroadcaster) BroadcastToChannel(channel string, event events.Event) error {
	args := m.Called(channel, event)
	return args.Error(0)
}

func (m *MockBroadcaster) BroadcastToUser(userID string, event events.Event) error {
	args := m.Called(userID, event)
	return args.Error(0)
}

func (m *MockBroadcaster) GetBroadcastedEvents() []events.Event {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.BroadcastedEvents
}

// MockQueueManager for testing
type MockQueueManager struct {
	mock.Mock
	QueuedJobs []queue.Job
	mutex      sync.Mutex
}

func (m *MockQueueManager) Dispatch(job queue.Job) error {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.QueuedJobs = append(m.QueuedJobs, job)
	args := m.Called(job)
	return args.Error(0)
}

func (m *MockQueueManager) DispatchAfter(job queue.Job, delay time.Duration) error {
	args := m.Called(job, delay)
	return args.Error(0)
}

func (m *MockQueueManager) DispatchAt(job queue.Job, when time.Time) error {
	args := m.Called(job, when)
	return args.Error(0)
}

func (m *MockQueueManager) GetQueuedJobs() []queue.Job {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	return m.QueuedJobs
}

// EventsTestSuite contains all event system tests
type EventsTestSuite struct {
	suite.Suite
	mockLogger      *MockLogger
	mockBroadcaster *MockBroadcaster
	mockQueue       *MockQueueManager
	dispatcher      events.Dispatcher
}

func (suite *EventsTestSuite) SetupTest() {
	suite.mockLogger = &MockLogger{}
	suite.mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Error", mock.Anything, mock.Anything).Return()
	suite.mockLogger.On("Debug", mock.Anything, mock.Anything).Return()

	suite.mockBroadcaster = &MockBroadcaster{}
	suite.mockBroadcaster.On("Broadcast", mock.Anything).Return(nil)

	suite.mockQueue = &MockQueueManager{}
	suite.mockQueue.On("Dispatch", mock.Anything).Return(nil)

	suite.dispatcher = events.NewEventDispatcher(suite.mockLogger)
	suite.dispatcher.SetBroadcaster(suite.mockBroadcaster)
	suite.dispatcher.SetQueueManager(suite.mockQueue)
}

func (suite *EventsTestSuite) TestEventDispatch() {
	// Create test event
	event := &MockEvent{
		Name: "test.event",
		Data: map[string]interface{}{"key": "value"},
	}

	// Create listener
	listener := &MockListener{}

	// Register listener
	suite.dispatcher.Listen("test.event", listener)

	// Dispatch event
	err := suite.dispatcher.Dispatch(event)
	suite.NoError(err)

	// Verify listener was called
	suite.Equal(1, listener.GetCallCount())
}

func (suite *EventsTestSuite) TestMultipleListeners() {
	// Create test event
	event := &MockEvent{
		Name: "multi.event",
		Data: map[string]interface{}{"test": "data"},
	}

	// Create multiple listeners
	listener1 := &MockListener{}
	listener2 := &MockListener{}
	listener3 := &MockListener{}

	// Register listeners
	suite.dispatcher.Listen("multi.event", listener1)
	suite.dispatcher.Listen("multi.event", listener2)
	suite.dispatcher.Listen("multi.event", listener3)

	// Dispatch event
	err := suite.dispatcher.Dispatch(event)
	suite.NoError(err)

	// Verify all listeners were called
	suite.Equal(1, listener1.GetCallCount())
	suite.Equal(1, listener2.GetCallCount())
	suite.Equal(1, listener3.GetCallCount())
}

func (suite *EventsTestSuite) TestEventBroadcasting() {
	// Create broadcastable event
	event := &MockEvent{
		Name:                "broadcast.event",
		Data:                map[string]interface{}{"broadcast": "data"},
		Channels:            []string{"channel1", "channel2"},
		ShouldBroadcastFlag: true,
	}

	// Dispatch event
	err := suite.dispatcher.Dispatch(event)
	suite.NoError(err)

	// Verify broadcaster was called
	suite.mockBroadcaster.AssertCalled(suite.T(), "Broadcast", event)

	// Verify event was broadcasted
	broadcastedEvents := suite.mockBroadcaster.GetBroadcastedEvents()
	suite.Len(broadcastedEvents, 1)
	suite.Equal("broadcast.event", broadcastedEvents[0].GetEventName())
}

func (suite *EventsTestSuite) TestEventNotBroadcasted() {
	// Create non-broadcastable event
	event := &MockEvent{
		Name:                "no.broadcast.event",
		Data:                map[string]interface{}{"data": "test"},
		ShouldBroadcastFlag: false,
	}

	// Dispatch event
	err := suite.dispatcher.Dispatch(event)
	suite.NoError(err)

	// Verify broadcaster was not called
	suite.mockBroadcaster.AssertNotCalled(suite.T(), "Broadcast")

	// Verify no events were broadcasted
	broadcastedEvents := suite.mockBroadcaster.GetBroadcastedEvents()
	suite.Len(broadcastedEvents, 0)
}

func (suite *EventsTestSuite) TestQueuedListener() {
	// Create test event
	event := &MockEvent{
		Name: "queued.event",
		Data: map[string]interface{}{"queued": "data"},
	}

	// Create queued listener
	listener := &MockListener{}

	// Register queued listener
	suite.dispatcher.ListenQueued("queued.event", listener)

	// Dispatch event
	err := suite.dispatcher.Dispatch(event)
	suite.NoError(err)

	// Verify job was queued
	suite.mockQueue.AssertCalled(suite.T(), "Dispatch", mock.AnythingOfType("*events.EventListenerJob"))

	// Verify listener was not called immediately
	suite.Equal(0, listener.GetCallCount())
}

func (suite *EventsTestSuite) TestListenerError() {
	// Create test event
	event := &MockEvent{
		Name: "error.event",
		Data: map[string]interface{}{"error": "test"},
	}

	// Create listener that returns error
	listener := &MockListener{
		HandleFunc: func(event events.Event) error {
			return errors.New("listener error")
		},
	}

	// Register listener
	suite.dispatcher.Listen("error.event", listener)

	// Dispatch event
	err := suite.dispatcher.Dispatch(event)
	suite.Error(err)
	suite.Contains(err.Error(), "listener error")

	// Verify listener was called
	suite.Equal(1, listener.GetCallCount())
}

func (suite *EventsTestSuite) TestWildcardListener() {
	// Create wildcard listener
	listener := &MockListener{}

	// Register wildcard listener
	suite.dispatcher.Listen("user.*", listener)

	// Create events
	event1 := &MockEvent{Name: "user.created", Data: map[string]interface{}{"id": "1"}}
	event2 := &MockEvent{Name: "user.updated", Data: map[string]interface{}{"id": "2"}}
	event3 := &MockEvent{Name: "post.created", Data: map[string]interface{}{"id": "3"}}

	// Dispatch events
	suite.dispatcher.Dispatch(event1)
	suite.dispatcher.Dispatch(event2)
	suite.dispatcher.Dispatch(event3)

	// Verify listener was called for matching events only
	suite.Equal(2, listener.GetCallCount())
}

func (suite *EventsTestSuite) TestForgetListener() {
	// Create test event
	event := &MockEvent{
		Name: "forget.event",
		Data: map[string]interface{}{"test": "data"},
	}

	// Create listener
	listener := &MockListener{}

	// Register listener
	suite.dispatcher.Listen("forget.event", listener)

	// Dispatch event
	err := suite.dispatcher.Dispatch(event)
	suite.NoError(err)
	suite.Equal(1, listener.GetCallCount())

	// Forget listener
	suite.dispatcher.Forget("forget.event")

	// Dispatch event again
	err = suite.dispatcher.Dispatch(event)
	suite.NoError(err)

	// Verify listener was not called again
	suite.Equal(1, listener.GetCallCount())
}

func (suite *EventsTestSuite) TestHasListener() {
	// Create listener
	listener := &MockListener{}

	// Test before registration
	suite.False(suite.dispatcher.HasListener("test.event"))

	// Register listener
	suite.dispatcher.Listen("test.event", listener)

	// Test after registration
	suite.True(suite.dispatcher.HasListener("test.event"))

	// Forget listener
	suite.dispatcher.Forget("test.event")

	// Test after forgetting
	suite.False(suite.dispatcher.HasListener("test.event"))
}

func (suite *EventsTestSuite) TestGetListeners() {
	// Create listeners
	listener1 := &MockListener{}
	listener2 := &MockListener{}

	// Register listeners
	suite.dispatcher.Listen("test.event", listener1)
	suite.dispatcher.Listen("test.event", listener2)

	// Get listeners
	listeners := suite.dispatcher.GetListeners("test.event")
	suite.Len(listeners, 2)
}

func (suite *EventsTestSuite) TestConcurrentDispatch() {
	// Create test event
	event := &MockEvent{
		Name: "concurrent.event",
		Data: map[string]interface{}{"concurrent": "test"},
	}

	// Create listener
	listener := &MockListener{}

	// Register listener
	suite.dispatcher.Listen("concurrent.event", listener)

	// Dispatch events concurrently
	var wg sync.WaitGroup
	numGoroutines := 10

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			suite.dispatcher.Dispatch(event)
		}()
	}

	wg.Wait()

	// Verify all dispatches were handled
	suite.Equal(numGoroutines, listener.GetCallCount())
}

// Run the test suite
func TestEventsTestSuite(t *testing.T) {
	suite.Run(t, new(EventsTestSuite))
}

// Test EventListenerJob
func TestEventListenerJob(t *testing.T) {
	// Create test event
	event := &MockEvent{
		Name: "job.event",
		Data: map[string]interface{}{"job": "test"},
	}

	// Create listener
	listener := &MockListener{}

	// Create job
	job := events.NewEventListenerJob(event, listener)

	// Test job properties
	assert.Equal(t, "event_listener", job.GetJobName())
	assert.Equal(t, "default", job.GetQueue())
	assert.Equal(t, 3, job.GetMaxRetries())

	// Execute job
	err := job.Handle(context.Background())
	assert.NoError(t, err)

	// Verify listener was called
	assert.Equal(t, 1, listener.GetCallCount())
}

func TestEventListenerJobError(t *testing.T) {
	// Create test event
	event := &MockEvent{
		Name: "job.error.event",
		Data: map[string]interface{}{"error": "test"},
	}

	// Create listener that returns error
	listener := &MockListener{
		HandleFunc: func(event events.Event) error {
			return errors.New("job error")
		},
	}

	// Create job
	job := events.NewEventListenerJob(event, listener)

	// Execute job
	err := job.Handle(context.Background())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "job error")

	// Verify listener was called
	assert.Equal(t, 1, listener.GetCallCount())
}

func TestBroadcastEventJob(t *testing.T) {
	// Create test event
	event := &MockEvent{
		Name:                "broadcast.job.event",
		Data:                map[string]interface{}{"broadcast": "job"},
		ShouldBroadcastFlag: true,
	}

	// Create mock broadcaster
	broadcaster := &MockBroadcaster{}
	broadcaster.On("Broadcast", mock.Anything).Return(nil)

	// Create job
	job := events.NewBroadcastEventJob(event, broadcaster)

	// Test job properties
	assert.Equal(t, "broadcast_event", job.GetJobName())
	assert.Equal(t, "default", job.GetQueue())
	assert.Equal(t, 3, job.GetMaxRetries())

	// Execute job
	err := job.Handle(context.Background())
	assert.NoError(t, err)

	// Verify broadcaster was called
	broadcaster.AssertCalled(t, "Broadcast", event)
}

func TestQueuedEventDispatcher(t *testing.T) {
	// Create mock dependencies
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	mockBroadcaster := &MockBroadcaster{}
	mockBroadcaster.On("Broadcast", mock.Anything).Return(nil)

	mockQueue := &MockQueueManager{}
	mockQueue.On("Dispatch", mock.Anything).Return(nil)

	// Create queued dispatcher
	dispatcher := events.NewQueuedEventDispatcher(mockLogger, mockQueue)
	dispatcher.SetBroadcaster(mockBroadcaster)

	// Create test event
	event := &MockEvent{
		Name:                "queued.dispatch.event",
		Data:                map[string]interface{}{"queued": "dispatch"},
		ShouldBroadcastFlag: true,
	}

	// Create listener
	listener := &MockListener{}

	// Register listener
	dispatcher.Listen("queued.dispatch.event", listener)

	// Dispatch event
	err := dispatcher.Dispatch(event)
	assert.NoError(t, err)

	// Verify listener was called immediately
	assert.Equal(t, 1, listener.GetCallCount())

	// Verify broadcasting was queued
	mockQueue.AssertCalled(t, "Dispatch", mock.AnythingOfType("*events.BroadcastEventJob"))
}

// Benchmark tests
func BenchmarkEventDispatch(b *testing.B) {
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	dispatcher := events.NewEventDispatcher(mockLogger)

	// Create test event
	event := &MockEvent{
		Name: "benchmark.event",
		Data: map[string]interface{}{"benchmark": "data"},
	}

	// Create listener
	listener := &MockListener{}

	// Register listener
	dispatcher.Listen("benchmark.event", listener)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dispatcher.Dispatch(event)
	}
}

func BenchmarkMultipleListeners(b *testing.B) {
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	dispatcher := events.NewEventDispatcher(mockLogger)

	// Create test event
	event := &MockEvent{
		Name: "benchmark.multi.event",
		Data: map[string]interface{}{"benchmark": "multi"},
	}

	// Register multiple listeners
	for i := 0; i < 10; i++ {
		listener := &MockListener{}
		dispatcher.Listen("benchmark.multi.event", listener)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dispatcher.Dispatch(event)
	}
}

func BenchmarkConcurrentDispatch(b *testing.B) {
	mockLogger := &MockLogger{}
	mockLogger.On("Info", mock.Anything, mock.Anything).Return()
	mockLogger.On("Error", mock.Anything, mock.Anything).Return()

	dispatcher := events.NewEventDispatcher(mockLogger)

	// Create test event
	event := &MockEvent{
		Name: "benchmark.concurrent.event",
		Data: map[string]interface{}{"benchmark": "concurrent"},
	}

	// Create listener
	listener := &MockListener{}

	// Register listener
	dispatcher.Listen("benchmark.concurrent.event", listener)

	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			dispatcher.Dispatch(event)
		}
	})
}
