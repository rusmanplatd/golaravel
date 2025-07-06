package events

import (
	"context"
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// Event represents an event that can be dispatched
type Event interface {
	GetName() string
	GetPayload() interface{}
	GetTimestamp() time.Time
	ShouldBroadcast() bool
}

// BaseEvent provides a base implementation for events
type BaseEvent struct {
	Name      string      `json:"name"`
	Payload   interface{} `json:"payload"`
	Timestamp time.Time   `json:"timestamp"`
	Broadcast bool        `json:"broadcast"`
}

// GetName returns the event name
func (e *BaseEvent) GetName() string {
	return e.Name
}

// GetPayload returns the event payload
func (e *BaseEvent) GetPayload() interface{} {
	return e.Payload
}

// GetTimestamp returns the event timestamp
func (e *BaseEvent) GetTimestamp() time.Time {
	return e.Timestamp
}

// ShouldBroadcast returns whether the event should be broadcast
func (e *BaseEvent) ShouldBroadcast() bool {
	return e.Broadcast
}

// NewEvent creates a new event
func NewEvent(name string, payload interface{}) Event {
	return &BaseEvent{
		Name:      name,
		Payload:   payload,
		Timestamp: time.Now(),
		Broadcast: false,
	}
}

// NewBroadcastEvent creates a new broadcast event
func NewBroadcastEvent(name string, payload interface{}) Event {
	return &BaseEvent{
		Name:      name,
		Payload:   payload,
		Timestamp: time.Now(),
		Broadcast: true,
	}
}

// Listener represents an event listener
type Listener interface {
	Handle(ctx context.Context, event Event) error
	GetName() string
	ShouldQueue() bool
	GetQueue() string
	GetDelay() time.Duration
}

// BaseListener provides a base implementation for listeners
type BaseListener struct {
	Name  string
	Queue string
	Delay time.Duration
}

// GetName returns the listener name
func (l *BaseListener) GetName() string {
	return l.Name
}

// ShouldQueue returns whether the listener should be queued
func (l *BaseListener) ShouldQueue() bool {
	return l.Queue != ""
}

// GetQueue returns the queue name
func (l *BaseListener) GetQueue() string {
	return l.Queue
}

// GetDelay returns the delay before processing
func (l *BaseListener) GetDelay() time.Duration {
	return l.Delay
}

// FunctionListener wraps a function as a listener
type FunctionListener struct {
	BaseListener
	HandlerFunc func(ctx context.Context, event Event) error
}

// Handle executes the handler function
func (f *FunctionListener) Handle(ctx context.Context, event Event) error {
	return f.HandlerFunc(ctx, event)
}

// NewFunctionListener creates a new function listener
func NewFunctionListener(name string, handler func(ctx context.Context, event Event) error) Listener {
	return &FunctionListener{
		BaseListener: BaseListener{Name: name},
		HandlerFunc:  handler,
	}
}

// NewQueuedFunctionListener creates a new queued function listener
func NewQueuedFunctionListener(name, queueName string, delay time.Duration, handler func(ctx context.Context, event Event) error) Listener {
	return &FunctionListener{
		BaseListener: BaseListener{
			Name:  name,
			Queue: queueName,
			Delay: delay,
		},
		HandlerFunc: handler,
	}
}

// Dispatcher manages event dispatching
type Dispatcher interface {
	Listen(eventName string, listener Listener) error
	Dispatch(ctx context.Context, event Event) error
	DispatchUntil(ctx context.Context, event Event) (interface{}, error)
	Forget(eventName string) error
	ForgetListener(eventName, listenerName string) error
	GetListeners(eventName string) []Listener
	HasListeners(eventName string) bool
	Flush() error
	SetQueueManager(queueManager *queue.QueueManager)
	SetBroadcaster(broadcaster broadcasting.Broadcaster)
}

// EventDispatcher implements the Dispatcher interface
type EventDispatcher struct {
	mu           sync.RWMutex
	listeners    map[string][]Listener
	wildcards    map[string][]Listener
	queueManager *queue.QueueManager
	broadcaster  broadcasting.Broadcaster
	async        bool
	maxWorkers   int
	workers      chan struct{}
}

// NewEventDispatcher creates a new event dispatcher
func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{
		listeners:  make(map[string][]Listener),
		wildcards:  make(map[string][]Listener),
		async:      false,
		maxWorkers: 10,
		workers:    make(chan struct{}, 10),
	}
}

// NewAsyncEventDispatcher creates a new async event dispatcher
func NewAsyncEventDispatcher(maxWorkers int) *EventDispatcher {
	return &EventDispatcher{
		listeners:  make(map[string][]Listener),
		wildcards:  make(map[string][]Listener),
		async:      true,
		maxWorkers: maxWorkers,
		workers:    make(chan struct{}, maxWorkers),
	}
}

// SetQueueManager sets the queue manager for queued listeners
func (d *EventDispatcher) SetQueueManager(queueManager *queue.QueueManager) {
	d.queueManager = queueManager
}

// SetBroadcaster sets the broadcaster for broadcast events
func (d *EventDispatcher) SetBroadcaster(broadcaster broadcasting.Broadcaster) {
	d.broadcaster = broadcaster
}

// Listen registers a listener for an event
func (d *EventDispatcher) Listen(eventName string, listener Listener) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if isWildcard(eventName) {
		d.wildcards[eventName] = append(d.wildcards[eventName], listener)
	} else {
		d.listeners[eventName] = append(d.listeners[eventName], listener)
	}

	return nil
}

// Dispatch dispatches an event to all listeners
func (d *EventDispatcher) Dispatch(ctx context.Context, event Event) error {
	// Handle broadcasting first if the event should be broadcast
	if event.ShouldBroadcast() && d.broadcaster != nil {
		if broadcastEvent, ok := event.(broadcasting.BroadcastEvent); ok {
			if err := d.broadcaster.Broadcast(broadcastEvent); err != nil {
				// Log error but don't fail the entire dispatch
				fmt.Printf("Failed to broadcast event %s: %v\n", event.GetName(), err)
			}
		}
	}

	listeners := d.getListenersForEvent(event.GetName())

	if len(listeners) == 0 {
		return nil
	}

	if d.async {
		return d.dispatchAsync(ctx, event, listeners)
	}

	return d.dispatchSync(ctx, event, listeners)
}

// DispatchUntil dispatches an event until a listener returns a non-nil result
func (d *EventDispatcher) DispatchUntil(ctx context.Context, event Event) (interface{}, error) {
	listeners := d.getListenersForEvent(event.GetName())

	for _, listener := range listeners {
		if listener.ShouldQueue() && d.queueManager != nil {
			continue // Skip queued listeners for until dispatch
		}

		if err := listener.Handle(ctx, event); err != nil {
			return nil, err
		}
	}

	return nil, nil
}

// dispatchSync dispatches event synchronously
func (d *EventDispatcher) dispatchSync(ctx context.Context, event Event, listeners []Listener) error {
	for _, listener := range listeners {
		if listener.ShouldQueue() && d.queueManager != nil {
			if err := d.queueListener(ctx, listener, event); err != nil {
				return fmt.Errorf("failed to queue listener %s: %w", listener.GetName(), err)
			}
			continue
		}

		if err := listener.Handle(ctx, event); err != nil {
			return fmt.Errorf("listener %s failed: %w", listener.GetName(), err)
		}
	}

	return nil
}

// dispatchAsync dispatches event asynchronously
func (d *EventDispatcher) dispatchAsync(ctx context.Context, event Event, listeners []Listener) error {
	var wg sync.WaitGroup
	errorChan := make(chan error, len(listeners))

	for _, listener := range listeners {
		if listener.ShouldQueue() && d.queueManager != nil {
			if err := d.queueListener(ctx, listener, event); err != nil {
				errorChan <- fmt.Errorf("failed to queue listener %s: %w", listener.GetName(), err)
			}
			continue
		}

		wg.Add(1)
		go func(l Listener) {
			defer wg.Done()

			// Acquire worker slot
			d.workers <- struct{}{}
			defer func() { <-d.workers }()

			if err := l.Handle(ctx, event); err != nil {
				errorChan <- fmt.Errorf("listener %s failed: %w", l.GetName(), err)
			}
		}(listener)
	}

	// Wait for all listeners to complete
	go func() {
		wg.Wait()
		close(errorChan)
	}()

	// Collect errors
	var errors []error
	for err := range errorChan {
		errors = append(errors, err)
	}

	if len(errors) > 0 {
		return fmt.Errorf("async dispatch failed with %d errors: %v", len(errors), errors)
	}

	return nil
}

// queueListener queues a listener for async processing
func (d *EventDispatcher) queueListener(ctx context.Context, listener Listener, event Event) error {
	if d.queueManager == nil {
		return fmt.Errorf("queue manager not set")
	}

	// Create a job that will handle the event
	job := queue.NewFunctionJob(
		fmt.Sprintf("event_listener_%s", listener.GetName()),
		map[string]interface{}{
			"event_name": event.GetName(),
			"event_data": event.GetPayload(),
			"timestamp":  event.GetTimestamp(),
		},
		func(ctx context.Context, payload interface{}) error {
			return listener.Handle(ctx, event)
		},
	)

	// Set delay if specified
	if listener.GetDelay() > 0 {
		return d.queueManager.Default().PushAfter(ctx, listener.GetDelay(), job)
	}

	// Push to specified queue or default
	queueName := listener.GetQueue()
	if queueName == "" {
		queueName = "default"
	}

	return d.queueManager.Get(queueName).Push(ctx, job)
}

// getListenersForEvent returns all listeners for an event
func (d *EventDispatcher) getListenersForEvent(eventName string) []Listener {
	d.mu.RLock()
	defer d.mu.RUnlock()

	var listeners []Listener

	// Add exact match listeners
	if eventListeners, exists := d.listeners[eventName]; exists {
		listeners = append(listeners, eventListeners...)
	}

	// Add wildcard listeners
	for pattern, wildcardListeners := range d.wildcards {
		if matchesWildcard(pattern, eventName) {
			listeners = append(listeners, wildcardListeners...)
		}
	}

	return listeners
}

// Forget removes all listeners for an event
func (d *EventDispatcher) Forget(eventName string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	delete(d.listeners, eventName)

	// Remove from wildcards if it's a wildcard pattern
	if isWildcard(eventName) {
		delete(d.wildcards, eventName)
	}

	return nil
}

// ForgetListener removes a specific listener for an event
func (d *EventDispatcher) ForgetListener(eventName, listenerName string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if isWildcard(eventName) {
		if listeners, exists := d.wildcards[eventName]; exists {
			d.wildcards[eventName] = removeListener(listeners, listenerName)
		}
	} else {
		if listeners, exists := d.listeners[eventName]; exists {
			d.listeners[eventName] = removeListener(listeners, listenerName)
		}
	}

	return nil
}

// GetListeners returns all listeners for an event
func (d *EventDispatcher) GetListeners(eventName string) []Listener {
	return d.getListenersForEvent(eventName)
}

// HasListeners checks if an event has listeners
func (d *EventDispatcher) HasListeners(eventName string) bool {
	return len(d.getListenersForEvent(eventName)) > 0
}

// Flush removes all listeners
func (d *EventDispatcher) Flush() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	d.listeners = make(map[string][]Listener)
	d.wildcards = make(map[string][]Listener)

	return nil
}

// GetStats returns dispatcher statistics
func (d *EventDispatcher) GetStats() map[string]interface{} {
	d.mu.RLock()
	defer d.mu.RUnlock()

	stats := make(map[string]interface{})
	stats["total_events"] = len(d.listeners)
	stats["total_wildcards"] = len(d.wildcards)
	stats["async"] = d.async
	stats["max_workers"] = d.maxWorkers

	// Count total listeners
	totalListeners := 0
	for _, listeners := range d.listeners {
		totalListeners += len(listeners)
	}
	for _, listeners := range d.wildcards {
		totalListeners += len(listeners)
	}
	stats["total_listeners"] = totalListeners

	return stats
}

// Helper functions

// isWildcard checks if an event name is a wildcard pattern
func isWildcard(eventName string) bool {
	return len(eventName) > 0 && eventName[len(eventName)-1] == '*'
}

// matchesWildcard checks if an event name matches a wildcard pattern
func matchesWildcard(pattern, eventName string) bool {
	if !isWildcard(pattern) {
		return pattern == eventName
	}

	prefix := pattern[:len(pattern)-1]
	return len(eventName) >= len(prefix) && eventName[:len(prefix)] == prefix
}

// removeListener removes a listener from a slice by name
func removeListener(listeners []Listener, listenerName string) []Listener {
	for i, listener := range listeners {
		if listener.GetName() == listenerName {
			return append(listeners[:i], listeners[i+1:]...)
		}
	}
	return listeners
}

// Common event types

// UserEvent represents a user-related event
type UserEvent struct {
	BaseEvent
	UserID string                 `json:"user_id"`
	User   interface{}            `json:"user"`
	Data   map[string]interface{} `json:"data"`
}

// NewUserEvent creates a new user event
func NewUserEvent(name, userID string, user interface{}, data map[string]interface{}) Event {
	return &UserEvent{
		BaseEvent: BaseEvent{
			Name:      name,
			Payload:   data,
			Timestamp: time.Now(),
			Broadcast: false,
		},
		UserID: userID,
		User:   user,
		Data:   data,
	}
}

// ModelEvent represents a model-related event
type ModelEvent struct {
	BaseEvent
	ModelType string      `json:"model_type"`
	ModelID   string      `json:"model_id"`
	Model     interface{} `json:"model"`
	Action    string      `json:"action"`
	Changes   interface{} `json:"changes,omitempty"`
}

// NewModelEvent creates a new model event
func NewModelEvent(action, modelType, modelID string, model interface{}, changes interface{}) Event {
	return &ModelEvent{
		BaseEvent: BaseEvent{
			Name:      fmt.Sprintf("model.%s.%s", modelType, action),
			Payload:   model,
			Timestamp: time.Now(),
			Broadcast: false,
		},
		ModelType: modelType,
		ModelID:   modelID,
		Model:     model,
		Action:    action,
		Changes:   changes,
	}
}

// SystemEvent represents a system-related event
type SystemEvent struct {
	BaseEvent
	Level   string                 `json:"level"`
	Message string                 `json:"message"`
	Context map[string]interface{} `json:"context"`
}

// NewSystemEvent creates a new system event
func NewSystemEvent(name, level, message string, context map[string]interface{}) Event {
	return &SystemEvent{
		BaseEvent: BaseEvent{
			Name:      name,
			Payload:   context,
			Timestamp: time.Now(),
			Broadcast: false,
		},
		Level:   level,
		Message: message,
		Context: context,
	}
}

// EventBuilder helps build events with a fluent interface
type EventBuilder struct {
	event *BaseEvent
}

// NewEventBuilder creates a new event builder
func NewEventBuilder(name string) *EventBuilder {
	return &EventBuilder{
		event: &BaseEvent{
			Name:      name,
			Timestamp: time.Now(),
			Broadcast: false,
		},
	}
}

// WithPayload sets the event payload
func (b *EventBuilder) WithPayload(payload interface{}) *EventBuilder {
	b.event.Payload = payload
	return b
}

// WithBroadcast sets the event as broadcast
func (b *EventBuilder) WithBroadcast() *EventBuilder {
	b.event.Broadcast = true
	return b
}

// Build returns the built event
func (b *EventBuilder) Build() Event {
	return b.event
}

// ReflectionListener uses reflection to call methods on objects
type ReflectionListener struct {
	BaseListener
	Target interface{}
	Method string
}

// Handle calls the method on the target object
func (r *ReflectionListener) Handle(ctx context.Context, event Event) error {
	targetValue := reflect.ValueOf(r.Target)
	methodValue := targetValue.MethodByName(r.Method)

	if !methodValue.IsValid() {
		return fmt.Errorf("method %s not found on target", r.Method)
	}

	// Call the method with context and event
	args := []reflect.Value{
		reflect.ValueOf(ctx),
		reflect.ValueOf(event),
	}

	results := methodValue.Call(args)

	// Check if method returned an error
	if len(results) > 0 && !results[0].IsNil() {
		if err, ok := results[0].Interface().(error); ok {
			return err
		}
	}

	return nil
}

// NewReflectionListener creates a new reflection listener
func NewReflectionListener(name string, target interface{}, method string) Listener {
	return &ReflectionListener{
		BaseListener: BaseListener{Name: name},
		Target:       target,
		Method:       method,
	}
}
