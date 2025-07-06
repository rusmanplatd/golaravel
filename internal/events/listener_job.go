package events

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/broadcasting"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/queue"
)

// EventListenerJob represents a job that processes an event listener
type EventListenerJob struct {
	queue.BaseJob
	Event    Event
	Listener Listener
}

// NewEventListenerJob creates a new event listener job
func NewEventListenerJob(event Event, listener Listener) *EventListenerJob {
	return &EventListenerJob{
		BaseJob: queue.BaseJob{
			Name:       fmt.Sprintf("event_listener_%s", event.GetName()),
			Payload:    event,
			Queue:      "events",
			MaxRetries: 3,
			RetryDelay: time.Minute,
		},
		Event:    event,
		Listener: listener,
	}
}

// Handle processes the event listener
func (j *EventListenerJob) Handle(ctx context.Context) error {
	return j.Listener.Handle(ctx, j.Event)
}

// Failed is called when the job fails permanently
func (j *EventListenerJob) Failed(ctx context.Context, err error) error {
	// Log the failure
	if globalLogger := logger.GetGlobalLogger(); globalLogger != nil {
		globalLogger.Error("Event listener job failed permanently",
			logger.String("event", j.Event.GetName()),
			logger.String("listener", fmt.Sprintf("%T", j.Listener)),
			logger.ErrorField(err))
	}
	return j.BaseJob.Failed(ctx, err)
}

// BroadcastEventJob represents a job that broadcasts an event
type BroadcastEventJob struct {
	queue.BaseJob
	Event       broadcasting.BroadcastEvent
	Broadcaster broadcasting.Broadcaster
}

// NewBroadcastEventJob creates a new broadcast event job
func NewBroadcastEventJob(event broadcasting.BroadcastEvent, broadcaster broadcasting.Broadcaster) *BroadcastEventJob {
	return &BroadcastEventJob{
		BaseJob: queue.BaseJob{
			Name:       fmt.Sprintf("broadcast_event_%s", event.GetEventName()),
			Payload:    event,
			Queue:      "broadcasts",
			MaxRetries: 3,
			RetryDelay: time.Minute,
		},
		Event:       event,
		Broadcaster: broadcaster,
	}
}

// Handle processes the broadcast event
func (j *BroadcastEventJob) Handle(ctx context.Context) error {
	return j.Broadcaster.Broadcast(j.Event)
}

// Failed is called when the job fails permanently
func (j *BroadcastEventJob) Failed(ctx context.Context, err error) error {
	// Log the failure
	if globalLogger := logger.GetGlobalLogger(); globalLogger != nil {
		globalLogger.Error("Broadcast event job failed permanently",
			logger.String("event", j.Event.GetEventName()),
			logger.String("channels", fmt.Sprintf("%v", j.Event.GetChannels())),
			logger.ErrorField(err))
	}
	return j.BaseJob.Failed(ctx, err)
}

// EventJobRegistry manages event listener jobs
type EventJobRegistry struct {
	listeners map[string][]Listener
	mu        sync.RWMutex
}

// NewEventJobRegistry creates a new event job registry
func NewEventJobRegistry() *EventJobRegistry {
	return &EventJobRegistry{
		listeners: make(map[string][]Listener),
	}
}

// Register registers an event listener
func (r *EventJobRegistry) Register(eventName string, listener Listener) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.listeners[eventName] == nil {
		r.listeners[eventName] = make([]Listener, 0)
	}
	r.listeners[eventName] = append(r.listeners[eventName], listener)
}

// GetListeners returns all listeners for an event
func (r *EventJobRegistry) GetListeners(eventName string) []Listener {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if listeners, exists := r.listeners[eventName]; exists {
		// Return a copy to avoid race conditions
		result := make([]Listener, len(listeners))
		copy(result, listeners)
		return result
	}
	return nil
}

// CreateJobs creates jobs for all listeners of an event
func (r *EventJobRegistry) CreateJobs(event Event) []queue.Job {
	listeners := r.GetListeners(event.GetName())
	if len(listeners) == 0 {
		return nil
	}

	jobs := make([]queue.Job, 0, len(listeners))
	for _, listener := range listeners {
		job := NewEventListenerJob(event, listener)
		jobs = append(jobs, job)
	}
	return jobs
}

// QueuedEventDispatcher extends the basic event dispatcher with queue support
type QueuedEventDispatcher struct {
	*EventDispatcher
	queueManager *queue.QueueManager
	jobRegistry  *EventJobRegistry
}

// NewQueuedEventDispatcher creates a new queued event dispatcher
func NewQueuedEventDispatcher(queueManager *queue.QueueManager) *QueuedEventDispatcher {
	return &QueuedEventDispatcher{
		EventDispatcher: NewEventDispatcher(),
		queueManager:    queueManager,
		jobRegistry:     NewEventJobRegistry(),
	}
}

// RegisterQueuedListener registers a listener to be processed via queue
func (d *QueuedEventDispatcher) RegisterQueuedListener(eventName string, listener Listener) {
	d.jobRegistry.Register(eventName, listener)
}

// DispatchQueued dispatches an event with queued listeners
func (d *QueuedEventDispatcher) DispatchQueued(ctx context.Context, event Event) error {
	// First dispatch synchronous listeners
	if err := d.EventDispatcher.Dispatch(ctx, event); err != nil {
		return err
	}

	// Then queue the jobs for async listeners
	jobs := d.jobRegistry.CreateJobs(event)
	if len(jobs) == 0 {
		return nil
	}

	// Get the default queue
	queue := d.queueManager.Default()
	if queue == nil {
		return fmt.Errorf("no default queue available")
	}

	// Push jobs to queue
	for _, job := range jobs {
		if err := queue.Push(ctx, job); err != nil {
			return fmt.Errorf("failed to queue event listener job: %w", err)
		}
	}

	return nil
}

// DispatchBroadcastQueued dispatches a broadcast event via queue
func (d *QueuedEventDispatcher) DispatchBroadcastQueued(ctx context.Context, event broadcasting.BroadcastEvent, broadcaster broadcasting.Broadcaster) error {
	if !event.ShouldBroadcast() {
		return nil
	}

	// Create broadcast job
	job := NewBroadcastEventJob(event, broadcaster)

	// Get the default queue
	queue := d.queueManager.Default()
	if queue == nil {
		return fmt.Errorf("no default queue available")
	}

	// Push job to queue
	return queue.Push(ctx, job)
}

// Global instances for convenience
var (
	globalJobRegistry *EventJobRegistry
	globalDispatcher  *QueuedEventDispatcher
)

// SetGlobalJobRegistry sets the global job registry
func SetGlobalJobRegistry(registry *EventJobRegistry) {
	globalJobRegistry = registry
}

// GetGlobalJobRegistry returns the global job registry
func GetGlobalJobRegistry() *EventJobRegistry {
	return globalJobRegistry
}

// SetGlobalQueuedDispatcher sets the global queued dispatcher
func SetGlobalQueuedDispatcher(dispatcher *QueuedEventDispatcher) {
	globalDispatcher = dispatcher
}

// GetGlobalQueuedDispatcher returns the global queued dispatcher
func GetGlobalQueuedDispatcher() *QueuedEventDispatcher {
	return globalDispatcher
}
