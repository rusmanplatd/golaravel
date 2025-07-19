package events

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// Event represents the base event interface
type Event interface {
	// GetName returns the event name
	GetName() string
	// GetPayload returns the event payload
	GetPayload() interface{}
	// GetTimestamp returns when the event was created
	GetTimestamp() time.Time
	// ShouldBroadcast returns whether this event should be broadcast
	ShouldBroadcast() bool
	// BroadcastOn returns the channels this event should broadcast on
	BroadcastOn() []string
	// BroadcastWith returns the data to broadcast
	BroadcastWith() map[string]interface{}
}

// Listener represents an event listener
type Listener interface {
	// Handle processes the event
	Handle(event Event) error
	// ShouldQueue returns whether this listener should be queued
	ShouldQueue() bool
	// GetQueue returns the queue name for this listener
	GetQueue() string
}

// EventDispatcher manages event dispatching and listeners
type EventDispatcher interface {
	// Listen registers a listener for an event
	Listen(eventName string, listener Listener) error
	// ListenFunc registers a function as a listener
	ListenFunc(eventName string, handler func(Event) error) error
	// Dispatch dispatches an event to all registered listeners
	Dispatch(event Event) error
	// DispatchAsync dispatches an event asynchronously
	DispatchAsync(event Event) error
	// DispatchUntil dispatches an event until a listener returns false
	DispatchUntil(event Event) (bool, error)
	// Fire is an alias for Dispatch
	Fire(event Event) error
	// Subscribe registers multiple listeners from a subscriber
	Subscribe(subscriber EventSubscriber) error
	// Forget removes all listeners for an event
	Forget(eventName string)
	// ForgetAll removes all listeners
	ForgetAll()
	// GetListeners returns all listeners for an event
	GetListeners(eventName string) []Listener
	// HasListeners checks if an event has listeners
	HasListeners(eventName string) bool
}

// EventSubscriber allows grouping multiple event listeners
type EventSubscriber interface {
	// Subscribe registers the event listeners
	Subscribe(dispatcher EventDispatcher) error
}

// QueueableEvent represents an event that can be queued
type QueueableEvent interface {
	Event
	// GetQueue returns the queue name
	GetQueue() string
	// GetDelay returns the delay before processing
	GetDelay() time.Duration
	// GetMaxTries returns the maximum number of attempts
	GetMaxTries() int
}

// BaseEvent provides a base implementation of Event
type BaseEvent struct {
	name      string
	payload   interface{}
	timestamp time.Time
	broadcast bool
	channels  []string
}

// NewBaseEvent creates a new base event
func NewBaseEvent(name string, payload interface{}) *BaseEvent {
	return &BaseEvent{
		name:      name,
		payload:   payload,
		timestamp: time.Now(),
		broadcast: false,
		channels:  []string{},
	}
}

// GetName returns the event name
func (e *BaseEvent) GetName() string {
	return e.name
}

// GetPayload returns the event payload
func (e *BaseEvent) GetPayload() interface{} {
	return e.payload
}

// GetTimestamp returns when the event was created
func (e *BaseEvent) GetTimestamp() time.Time {
	return e.timestamp
}

// ShouldBroadcast returns whether this event should be broadcast
func (e *BaseEvent) ShouldBroadcast() bool {
	return e.broadcast
}

// BroadcastOn returns the channels this event should broadcast on
func (e *BaseEvent) BroadcastOn() []string {
	return e.channels
}

// BroadcastWith returns the data to broadcast
func (e *BaseEvent) BroadcastWith() map[string]interface{} {
	return map[string]interface{}{
		"event":     e.name,
		"payload":   e.payload,
		"timestamp": e.timestamp,
	}
}

// SetBroadcast sets whether this event should be broadcast
func (e *BaseEvent) SetBroadcast(broadcast bool, channels ...string) {
	e.broadcast = broadcast
	e.channels = channels
}

// FunctionListener wraps a function as a Listener
type FunctionListener struct {
	handler   func(Event) error
	queueable bool
	queue     string
}

// NewFunctionListener creates a new function listener
func NewFunctionListener(handler func(Event) error) *FunctionListener {
	return &FunctionListener{
		handler:   handler,
		queueable: false,
		queue:     "",
	}
}

// Handle processes the event
func (l *FunctionListener) Handle(event Event) error {
	return l.handler(event)
}

// ShouldQueue returns whether this listener should be queued
func (l *FunctionListener) ShouldQueue() bool {
	return l.queueable
}

// GetQueue returns the queue name for this listener
func (l *FunctionListener) GetQueue() string {
	return l.queue
}

// SetQueue sets the queue configuration
func (l *FunctionListener) SetQueue(queue string) {
	l.queueable = true
	l.queue = queue
}

// DefaultEventDispatcher implements EventDispatcher
type DefaultEventDispatcher struct {
	listeners map[string][]Listener
	logger    logger.Logger
	mutex     sync.RWMutex
}

// NewEventDispatcher creates a new event dispatcher
func NewEventDispatcher(logger logger.Logger) EventDispatcher {
	return &DefaultEventDispatcher{
		listeners: make(map[string][]Listener),
		logger:    logger,
	}
}

// Listen registers a listener for an event
func (d *DefaultEventDispatcher) Listen(eventName string, listener Listener) error {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.listeners[eventName] = append(d.listeners[eventName], listener)

	if d.logger != nil {
		d.logger.Debug("Event listener registered",
			logger.String("event", eventName),
			logger.String("listener", reflect.TypeOf(listener).String()),
		)
	}

	return nil
}

// ListenFunc registers a function as a listener
func (d *DefaultEventDispatcher) ListenFunc(eventName string, handler func(Event) error) error {
	listener := NewFunctionListener(handler)
	return d.Listen(eventName, listener)
}

// Dispatch dispatches an event to all registered listeners
func (d *DefaultEventDispatcher) Dispatch(event Event) error {
	d.mutex.RLock()
	listeners := d.listeners[event.GetName()]
	d.mutex.RUnlock()

	if len(listeners) == 0 {
		return nil
	}

	if d.logger != nil {
		d.logger.Info("Dispatching event",
			logger.String("event", event.GetName()),
			logger.Int("listeners", len(listeners)),
		)
	}

	for _, listener := range listeners {
		if err := d.handleListener(listener, event); err != nil {
			if d.logger != nil {
				d.logger.Error("Event listener failed",
					logger.String("event", event.GetName()),
					logger.String("listener", reflect.TypeOf(listener).String()),
					logger.ErrorField(err),
				)
			}
			// Continue processing other listeners even if one fails
		}
	}

	return nil
}

// DispatchAsync dispatches an event asynchronously
func (d *DefaultEventDispatcher) DispatchAsync(event Event) error {
	go func() {
		if err := d.Dispatch(event); err != nil && d.logger != nil {
			d.logger.Error("Async event dispatch failed",
				logger.String("event", event.GetName()),
				logger.ErrorField(err),
			)
		}
	}()
	return nil
}

// DispatchUntil dispatches an event until a listener returns false
func (d *DefaultEventDispatcher) DispatchUntil(event Event) (bool, error) {
	d.mutex.RLock()
	listeners := d.listeners[event.GetName()]
	d.mutex.RUnlock()

	if len(listeners) == 0 {
		return true, nil
	}

	for _, listener := range listeners {
		if err := d.handleListener(listener, event); err != nil {
			if d.logger != nil {
				d.logger.Error("Event listener failed in DispatchUntil",
					logger.String("event", event.GetName()),
					logger.String("listener", reflect.TypeOf(listener).String()),
					logger.ErrorField(err),
				)
			}
			return false, err
		}
	}

	return true, nil
}

// Fire is an alias for Dispatch
func (d *DefaultEventDispatcher) Fire(event Event) error {
	return d.Dispatch(event)
}

// Subscribe registers multiple listeners from a subscriber
func (d *DefaultEventDispatcher) Subscribe(subscriber EventSubscriber) error {
	return subscriber.Subscribe(d)
}

// Forget removes all listeners for an event
func (d *DefaultEventDispatcher) Forget(eventName string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	delete(d.listeners, eventName)

	if d.logger != nil {
		d.logger.Debug("Event listeners forgotten", logger.String("event", eventName))
	}
}

// ForgetAll removes all listeners
func (d *DefaultEventDispatcher) ForgetAll() {
	d.mutex.Lock()
	defer d.mutex.Unlock()

	d.listeners = make(map[string][]Listener)

	if d.logger != nil {
		d.logger.Debug("All event listeners forgotten")
	}
}

// GetListeners returns all listeners for an event
func (d *DefaultEventDispatcher) GetListeners(eventName string) []Listener {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	listeners := d.listeners[eventName]
	result := make([]Listener, len(listeners))
	copy(result, listeners)
	return result
}

// HasListeners checks if an event has listeners
func (d *DefaultEventDispatcher) HasListeners(eventName string) bool {
	d.mutex.RLock()
	defer d.mutex.RUnlock()

	listeners, exists := d.listeners[eventName]
	return exists && len(listeners) > 0
}

// handleListener handles a single listener
func (d *DefaultEventDispatcher) handleListener(listener Listener, event Event) error {
	// Laravel-style event queueing implementation for listeners that should be processed asynchronously
	// Integrate with queue system for queueable listeners
	if listener.ShouldQueue() {
		// Get queue name from listener or use default
		queueName := listener.GetQueue()
		if queueName == "" {
			queueName = "default"
		}

		// Create a serializable job payload
		payload := map[string]interface{}{
			"event_name":    event.GetName(),
			"event_id":      generateEventID(),
			"event_payload": event.GetPayload(),
			"listener":      getListenerName(listener),
			"timestamp":     time.Now().Unix(),
		}

		// Get queue manager from container
		container := container.GetContainer()
		queueManagerInterface, err := container.Make("queue.manager")
		if err != nil {
			if d.logger != nil {
				d.logger.Error("Failed to get queue manager for queueable listener",
					logger.String("event", event.GetName()),
					logger.String("listener", getListenerName(listener)),
					logger.ErrorField(err),
				)
			}
			// Fall back to synchronous execution
			return listener.Handle(event)
		}

		// Cast to queue manager
		queueManager, ok := queueManagerInterface.(*queue.Manager)
		if !ok {
			if d.logger != nil {
				d.logger.Error("Invalid queue manager type for queueable listener",
					logger.String("event", event.GetName()),
					logger.String("listener", getListenerName(listener)),
				)
			}
			// Fall back to synchronous execution
			return listener.Handle(event)
		}

		// Create a job to dispatch the event to the listener
		job := queue.NewCallbackJob("event.listener", func(data map[string]interface{}) error {
			// Extract event and listener information
			eventName, _ := data["event_name"].(string)
			eventPayload, _ := data["event_payload"]
			listenerName, _ := data["listener"].(string)

			// Find and execute the listener
			// In a real implementation, this would use a registry to find the listener
			// For now, just log that we would process it
			if d.logger != nil {
				d.logger.Info("Processing queued event listener",
					logger.String("event", eventName),
					logger.String("listener", listenerName),
				)
			}

			// In a real implementation, this would reconstruct the event and listener
			// and call listener.Handle(event)
			return nil
		}, payload)

		// Set job options
		job.SetQueue(queueName)

		// Set job options based on event/listener
		if queueableEvent, ok := event.(QueueableEvent); ok {
			job.SetDelay(queueableEvent.GetDelay())
			job.SetRetries(queueableEvent.GetMaxTries())
		}

		// Add event metadata to job
		job.SetMetadata("event_name", event.GetName())
		job.SetMetadata("listener", getListenerName(listener))

		// Push job to queue
		queue := queueManager.Queue(queueName)
		if queue == nil {
			if d.logger != nil {
				d.logger.Error("Queue not found for event listener",
					logger.String("event", event.GetName()),
					logger.String("listener", getListenerName(listener)),
					logger.String("queue", queueName),
				)
			}
			// Fall back to synchronous execution
			return listener.Handle(event)
		}

		// Push job to queue
		ctx := context.Background()
		if err := queue.Push(ctx, job); err != nil {
			if d.logger != nil {
				d.logger.Error("Failed to push event listener job to queue",
					logger.String("event", event.GetName()),
					logger.String("listener", getListenerName(listener)),
					logger.String("queue", queueName),
					logger.ErrorField(err),
				)
			}
			// Fall back to synchronous execution
			return listener.Handle(event)
		}

		if d.logger != nil {
			d.logger.Debug("Queued event listener",
				logger.String("event", event.GetName()),
				logger.String("listener", getListenerName(listener)),
				logger.String("queue", queueName),
			)
		}

		return nil
	}

	return listener.Handle(event)
}

// generateEventID generates a unique ID for an event
func generateEventID() string {
	// Generate a UUID-like ID
	return fmt.Sprintf("%d-%s", time.Now().UnixNano(),
		strings.ReplaceAll(uuid.New().String(), "-", "")[:12])
}

// getListenerName gets a string representation of the listener
func getListenerName(listener Listener) string {
	// Try to get the type name
	t := reflect.TypeOf(listener)
	if t.Kind() == reflect.Ptr {
		return t.Elem().String()
	}
	return t.String()
}

// EventManager provides a higher-level interface for event management
type EventManager struct {
	dispatcher EventDispatcher
	logger     logger.Logger
}

// NewEventManager creates a new event manager
func NewEventManager(logger logger.Logger) *EventManager {
	return &EventManager{
		dispatcher: NewEventDispatcher(logger),
		logger:     logger,
	}
}

// GetDispatcher returns the underlying dispatcher
func (m *EventManager) GetDispatcher() EventDispatcher {
	return m.dispatcher
}

// Listen registers a listener
func (m *EventManager) Listen(eventName string, listener Listener) error {
	return m.dispatcher.Listen(eventName, listener)
}

// ListenFunc registers a function listener
func (m *EventManager) ListenFunc(eventName string, handler func(Event) error) error {
	return m.dispatcher.ListenFunc(eventName, handler)
}

// Dispatch dispatches an event
func (m *EventManager) Dispatch(event Event) error {
	return m.dispatcher.Dispatch(event)
}

// Fire is an alias for Dispatch
func (m *EventManager) Fire(event Event) error {
	return m.dispatcher.Fire(event)
}

// DispatchAsync dispatches an event asynchronously
func (m *EventManager) DispatchAsync(event Event) error {
	return m.dispatcher.DispatchAsync(event)
}

// Subscribe registers an event subscriber
func (m *EventManager) Subscribe(subscriber EventSubscriber) error {
	return m.dispatcher.Subscribe(subscriber)
}

// Global event manager instance
var globalEventManager *EventManager

// SetGlobalEventManager sets the global event manager
func SetGlobalEventManager(manager *EventManager) {
	globalEventManager = manager
}

// GetGlobalEventManager returns the global event manager
func GetGlobalEventManager() *EventManager {
	if globalEventManager == nil {
		globalEventManager = NewEventManager(nil)
	}
	return globalEventManager
}

// Global helper functions
func Listen(eventName string, listener Listener) error {
	return GetGlobalEventManager().Listen(eventName, listener)
}

func ListenFunc(eventName string, handler func(Event) error) error {
	return GetGlobalEventManager().ListenFunc(eventName, handler)
}

func Dispatch(event Event) error {
	return GetGlobalEventManager().Dispatch(event)
}

func Fire(event Event) error {
	return GetGlobalEventManager().Fire(event)
}

func Subscribe(subscriber EventSubscriber) error {
	return GetGlobalEventManager().Subscribe(subscriber)
}
