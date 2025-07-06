package middleware

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/events"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// EventBroadcastingMiddleware automatically broadcasts events that should be broadcast
type EventBroadcastingMiddleware struct {
	broadcaster broadcasting.Broadcaster
	logger      logger.Logger
	enabled     bool
}

// NewEventBroadcastingMiddleware creates a new event broadcasting middleware
func NewEventBroadcastingMiddleware(broadcaster broadcasting.Broadcaster, logger logger.Logger) *EventBroadcastingMiddleware {
	return &EventBroadcastingMiddleware{
		broadcaster: broadcaster,
		logger:      logger,
		enabled:     true,
	}
}

// SetEnabled enables or disables the middleware
func (m *EventBroadcastingMiddleware) SetEnabled(enabled bool) {
	m.enabled = enabled
}

// Handle processes events and broadcasts them if they should be broadcast
func (m *EventBroadcastingMiddleware) Handle(ctx context.Context, event events.Event, next func() error) error {
	// Execute the next middleware/handler first
	if err := next(); err != nil {
		return err
	}

	// If middleware is disabled, skip broadcasting
	if !m.enabled {
		return nil
	}

	// Check if the event should be broadcast
	if !event.ShouldBroadcast() {
		return nil
	}

	// Check if broadcaster is available
	if m.broadcaster == nil {
		if m.logger != nil {
			m.logger.Warn("Event should be broadcast but no broadcaster is available",
				logger.String("event", event.GetName()))
		}
		return nil
	}

	// Try to cast to BroadcastEvent interface
	broadcastEvent, ok := event.(broadcasting.BroadcastEvent)
	if !ok {
		// If it's not a BroadcastEvent, try to create one from the base event
		broadcastEvent = m.createBroadcastEventFromBase(event)
		if broadcastEvent == nil {
			if m.logger != nil {
				m.logger.Warn("Event should be broadcast but doesn't implement BroadcastEvent interface",
					logger.String("event", event.GetName()),
					logger.String("type", fmt.Sprintf("%T", event)))
			}
			return nil
		}
	}

	// Broadcast the event
	if err := m.broadcaster.Broadcast(broadcastEvent); err != nil {
		if m.logger != nil {
			m.logger.Error("Failed to broadcast event",
				logger.String("event", event.GetName()),
				logger.ErrorField(err))
		}
		// Don't return error to avoid breaking the event flow
		return nil
	}

	if m.logger != nil {
		m.logger.Debug("Event broadcasted successfully",
			logger.String("event", event.GetName()),
			logger.Any("channels", broadcastEvent.GetChannels()))
	}

	return nil
}

// createBroadcastEventFromBase creates a BroadcastEvent from a base event
func (m *EventBroadcastingMiddleware) createBroadcastEventFromBase(event events.Event) broadcasting.BroadcastEvent {
	// Extract data from the event payload
	var data map[string]interface{}
	if payload := event.GetPayload(); payload != nil {
		if payloadMap, ok := payload.(map[string]interface{}); ok {
			data = payloadMap
		} else {
			data = map[string]interface{}{
				"payload": payload,
			}
		}
	} else {
		data = make(map[string]interface{})
	}

	// Add common event data
	data["timestamp"] = event.GetTimestamp()

	// Determine channels based on event type and name
	channels := m.determineChannelsForEvent(event)

	// Create a basic broadcast event
	return broadcasting.NewBaseBroadcastEvent(
		event.GetName(),
		channels,
		data,
	)
}

// determineChannelsForEvent determines which channels an event should broadcast to
func (m *EventBroadcastingMiddleware) determineChannelsForEvent(event events.Event) []string {
	eventName := event.GetName()

	// Default channel mapping based on event patterns
	switch {
	case eventName == "user.online" || eventName == "user.offline":
		return []string{"presence-global"}

	case eventName == "user.registered" || eventName == "user.login":
		return []string{"public-users"}

	case eventName == "system.announcement":
		return []string{"public-announcements"}

	case eventName == "notification.sent":
		// For user-specific notifications, try to extract user ID
		if userEvent, ok := event.(*events.UserEvent); ok {
			return []string{fmt.Sprintf("private-user.%s", userEvent.UserID)}
		}
		return []string{"public-notifications"}

	case eventName == "message.sent":
		// For messages, broadcast to the specific channel
		if payload := event.GetPayload(); payload != nil {
			if payloadMap, ok := payload.(map[string]interface{}); ok {
				if channel, exists := payloadMap["channel"]; exists {
					if channelStr, ok := channel.(string); ok {
						return []string{fmt.Sprintf("private-chat.%s", channelStr)}
					}
				}
			}
		}
		return []string{"public-messages"}

	default:
		// Default to a public channel based on event name
		return []string{fmt.Sprintf("public-%s", eventName)}
	}
}

// EventMiddleware represents middleware for event processing
type EventMiddleware func(ctx context.Context, event events.Event, next func() error) error

// EventDispatcherMiddleware wraps the event dispatcher with broadcasting middleware
type EventDispatcherMiddleware struct {
	dispatcher events.Dispatcher
	middleware []EventMiddleware
}

// NewEventDispatcherMiddleware creates a new event dispatcher with middleware support
func NewEventDispatcherMiddleware(dispatcher events.Dispatcher) *EventDispatcherMiddleware {
	return &EventDispatcherMiddleware{
		dispatcher: dispatcher,
		middleware: make([]EventMiddleware, 0),
	}
}

// AddMiddleware adds middleware to the dispatcher
func (m *EventDispatcherMiddleware) AddMiddleware(middleware EventMiddleware) {
	m.middleware = append(m.middleware, middleware)
}

// Dispatch dispatches an event through the middleware stack
func (m *EventDispatcherMiddleware) Dispatch(ctx context.Context, event events.Event) error {
	// Create the middleware chain
	var next func() error
	next = func() error {
		return m.dispatcher.Dispatch(ctx, event)
	}

	// Apply middleware in reverse order
	for i := len(m.middleware) - 1; i >= 0; i-- {
		middleware := m.middleware[i]
		currentNext := next
		next = func() error {
			return middleware(ctx, event, currentNext)
		}
	}

	// Execute the middleware chain
	return next()
}

// Forward other Dispatcher methods to the underlying dispatcher
func (m *EventDispatcherMiddleware) Listen(eventName string, listener events.Listener) error {
	return m.dispatcher.Listen(eventName, listener)
}

func (m *EventDispatcherMiddleware) DispatchUntil(ctx context.Context, event events.Event) (interface{}, error) {
	return m.dispatcher.DispatchUntil(ctx, event)
}

func (m *EventDispatcherMiddleware) Forget(eventName string) error {
	return m.dispatcher.Forget(eventName)
}

func (m *EventDispatcherMiddleware) ForgetListener(eventName, listenerName string) error {
	return m.dispatcher.ForgetListener(eventName, listenerName)
}

func (m *EventDispatcherMiddleware) GetListeners(eventName string) []events.Listener {
	return m.dispatcher.GetListeners(eventName)
}

func (m *EventDispatcherMiddleware) HasListeners(eventName string) bool {
	return m.dispatcher.HasListeners(eventName)
}

func (m *EventDispatcherMiddleware) Flush() error {
	return m.dispatcher.Flush()
}

func (m *EventDispatcherMiddleware) SetQueueManager(queueManager *queue.QueueManager) {
	m.dispatcher.SetQueueManager(queueManager)
}

func (m *EventDispatcherMiddleware) SetBroadcaster(broadcaster broadcasting.Broadcaster) {
	m.dispatcher.SetBroadcaster(broadcaster)
}

// BroadcastingEventListener is a special listener that handles broadcasting
type BroadcastingEventListener struct {
	broadcaster broadcasting.Broadcaster
	logger      logger.Logger
}

// NewBroadcastingEventListener creates a new broadcasting listener
func NewBroadcastingEventListener(broadcaster broadcasting.Broadcaster, logger logger.Logger) *BroadcastingEventListener {
	return &BroadcastingEventListener{
		broadcaster: broadcaster,
		logger:      logger,
	}
}

// Handle processes events and broadcasts them if needed
func (l *BroadcastingEventListener) Handle(ctx context.Context, event events.Event) error {
	// Only handle events that should be broadcast
	if !event.ShouldBroadcast() {
		return nil
	}

	// Try to cast to BroadcastEvent
	broadcastEvent, ok := event.(broadcasting.BroadcastEvent)
	if !ok {
		// Skip if not a broadcast event
		return nil
	}

	// Broadcast the event
	if err := l.broadcaster.Broadcast(broadcastEvent); err != nil {
		if l.logger != nil {
			l.logger.Error("Failed to broadcast event in listener",
				logger.String("event", event.GetName()),
				logger.ErrorField(err))
		}
		return err
	}

	if l.logger != nil {
		l.logger.Debug("Event broadcasted by listener",
			logger.String("event", event.GetName()),
			logger.Any("channels", broadcastEvent.GetChannels()))
	}

	return nil
}

// GetName returns the listener name
func (l *BroadcastingEventListener) GetName() string {
	return "broadcasting_event_listener"
}

// ShouldQueue returns whether this listener should be queued
func (l *BroadcastingEventListener) ShouldQueue() bool {
	return false // Broadcasting should be immediate
}

// GetQueue returns the queue name
func (l *BroadcastingEventListener) GetQueue() string {
	return ""
}

// GetDelay returns the delay before processing
func (l *BroadcastingEventListener) GetDelay() time.Duration {
	return 0
}

// AutoBroadcastMiddleware is a convenience function to create broadcasting middleware
func AutoBroadcastMiddleware(broadcaster broadcasting.Broadcaster, logger logger.Logger) EventMiddleware {
	middleware := NewEventBroadcastingMiddleware(broadcaster, logger)
	return middleware.Handle
}

// SetupEventBroadcasting sets up automatic event broadcasting for a dispatcher
func SetupEventBroadcasting(dispatcher events.Dispatcher, broadcaster broadcasting.Broadcaster, logger logger.Logger) {
	// Set the broadcaster on the dispatcher
	dispatcher.SetBroadcaster(broadcaster)

	// If the dispatcher supports middleware, add broadcasting middleware
	if middlewareDispatcher, ok := dispatcher.(*EventDispatcherMiddleware); ok {
		middlewareDispatcher.AddMiddleware(AutoBroadcastMiddleware(broadcaster, logger))
	} else {
		// Otherwise, add a global listener for broadcasting
		listener := NewBroadcastingEventListener(broadcaster, logger)

		// Listen to all events using wildcard
		dispatcher.Listen("*", listener)
	}
}
