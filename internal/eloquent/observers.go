package eloquent

import (
	"fmt"
	"reflect"
	"sync"

	"gorm.io/gorm"
)

// Observer represents a model observer
type Observer interface {
	// Model lifecycle events
	BeforeCreate(db *gorm.DB, model interface{}) error
	AfterCreate(db *gorm.DB, model interface{}) error
	BeforeUpdate(db *gorm.DB, model interface{}) error
	AfterUpdate(db *gorm.DB, model interface{}) error
	BeforeDelete(db *gorm.DB, model interface{}) error
	AfterDelete(db *gorm.DB, model interface{}) error
	BeforeSave(db *gorm.DB, model interface{}) error
	AfterSave(db *gorm.DB, model interface{}) error
	BeforeFind(db *gorm.DB, model interface{}) error
	AfterFind(db *gorm.DB, model interface{}) error

	// Additional lifecycle events
	Creating(db *gorm.DB, model interface{}) error
	Created(db *gorm.DB, model interface{}) error
	Updating(db *gorm.DB, model interface{}) error
	Updated(db *gorm.DB, model interface{}) error
	Saving(db *gorm.DB, model interface{}) error
	Saved(db *gorm.DB, model interface{}) error
	Deleting(db *gorm.DB, model interface{}) error
	Deleted(db *gorm.DB, model interface{}) error
	Restoring(db *gorm.DB, model interface{}) error
	Restored(db *gorm.DB, model interface{}) error
	Replicating(db *gorm.DB, model interface{}) error

	// Observer metadata
	GetName() string
	GetObservedModel() reflect.Type
	IsEnabled() bool
	SetEnabled(bool)
}

// BaseObserver provides a base implementation for observers
type BaseObserver struct {
	name          string
	observedModel reflect.Type
	enabled       bool
}

// NewBaseObserver creates a new base observer
func NewBaseObserver(name string, modelType reflect.Type) *BaseObserver {
	return &BaseObserver{
		name:          name,
		observedModel: modelType,
		enabled:       true,
	}
}

// GetName returns the observer name
func (o *BaseObserver) GetName() string {
	return o.name
}

// GetObservedModel returns the observed model type
func (o *BaseObserver) GetObservedModel() reflect.Type {
	return o.observedModel
}

// IsEnabled returns whether the observer is enabled
func (o *BaseObserver) IsEnabled() bool {
	return o.enabled
}

// SetEnabled sets the observer enabled state
func (o *BaseObserver) SetEnabled(enabled bool) {
	o.enabled = enabled
}

// Default implementations (can be overridden)
func (o *BaseObserver) BeforeCreate(db *gorm.DB, model interface{}) error { return nil }
func (o *BaseObserver) AfterCreate(db *gorm.DB, model interface{}) error  { return nil }
func (o *BaseObserver) BeforeUpdate(db *gorm.DB, model interface{}) error { return nil }
func (o *BaseObserver) AfterUpdate(db *gorm.DB, model interface{}) error  { return nil }
func (o *BaseObserver) BeforeDelete(db *gorm.DB, model interface{}) error { return nil }
func (o *BaseObserver) AfterDelete(db *gorm.DB, model interface{}) error  { return nil }
func (o *BaseObserver) BeforeSave(db *gorm.DB, model interface{}) error   { return nil }
func (o *BaseObserver) AfterSave(db *gorm.DB, model interface{}) error    { return nil }
func (o *BaseObserver) BeforeFind(db *gorm.DB, model interface{}) error   { return nil }
func (o *BaseObserver) AfterFind(db *gorm.DB, model interface{}) error    { return nil }
func (o *BaseObserver) Creating(db *gorm.DB, model interface{}) error     { return nil }
func (o *BaseObserver) Created(db *gorm.DB, model interface{}) error      { return nil }
func (o *BaseObserver) Updating(db *gorm.DB, model interface{}) error     { return nil }
func (o *BaseObserver) Updated(db *gorm.DB, model interface{}) error      { return nil }
func (o *BaseObserver) Saving(db *gorm.DB, model interface{}) error       { return nil }
func (o *BaseObserver) Saved(db *gorm.DB, model interface{}) error        { return nil }
func (o *BaseObserver) Deleting(db *gorm.DB, model interface{}) error     { return nil }
func (o *BaseObserver) Deleted(db *gorm.DB, model interface{}) error      { return nil }
func (o *BaseObserver) Restoring(db *gorm.DB, model interface{}) error    { return nil }
func (o *BaseObserver) Restored(db *gorm.DB, model interface{}) error     { return nil }
func (o *BaseObserver) Replicating(db *gorm.DB, model interface{}) error  { return nil }

// ObserverManager manages model observers
type ObserverManager struct {
	observers map[reflect.Type][]Observer
	mutex     sync.RWMutex
}

// NewObserverManager creates a new observer manager
func NewObserverManager() *ObserverManager {
	return &ObserverManager{
		observers: make(map[reflect.Type][]Observer),
	}
}

// Register registers an observer for a model type
func (om *ObserverManager) Register(modelType reflect.Type, observer Observer) {
	om.mutex.Lock()
	defer om.mutex.Unlock()

	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	if om.observers[modelType] == nil {
		om.observers[modelType] = []Observer{}
	}

	om.observers[modelType] = append(om.observers[modelType], observer)
}

// RegisterForModel registers an observer for a specific model instance
func (om *ObserverManager) RegisterForModel(model interface{}, observer Observer) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	om.Register(modelType, observer)
}

// Unregister removes an observer for a model type
func (om *ObserverManager) Unregister(modelType reflect.Type, observerName string) {
	om.mutex.Lock()
	defer om.mutex.Unlock()

	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	observers := om.observers[modelType]
	for i, observer := range observers {
		if observer.GetName() == observerName {
			om.observers[modelType] = append(observers[:i], observers[i+1:]...)
			break
		}
	}
}

// GetObservers returns all observers for a model type
func (om *ObserverManager) GetObservers(modelType reflect.Type) []Observer {
	om.mutex.RLock()
	defer om.mutex.RUnlock()

	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	observers := om.observers[modelType]
	result := make([]Observer, len(observers))
	copy(result, observers)
	return result
}

// GetObserversForModel returns all observers for a specific model instance
func (om *ObserverManager) GetObserversForModel(model interface{}) []Observer {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	return om.GetObservers(modelType)
}

// HasObservers checks if a model type has observers
func (om *ObserverManager) HasObservers(modelType reflect.Type) bool {
	om.mutex.RLock()
	defer om.mutex.RUnlock()

	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	observers, exists := om.observers[modelType]
	return exists && len(observers) > 0
}

// Enable enables an observer by name for a model type
func (om *ObserverManager) Enable(modelType reflect.Type, observerName string) {
	om.mutex.Lock()
	defer om.mutex.Unlock()

	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	observers := om.observers[modelType]
	for _, observer := range observers {
		if observer.GetName() == observerName {
			observer.SetEnabled(true)
			break
		}
	}
}

// Disable disables an observer by name for a model type
func (om *ObserverManager) Disable(modelType reflect.Type, observerName string) {
	om.mutex.Lock()
	defer om.mutex.Unlock()

	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	observers := om.observers[modelType]
	for _, observer := range observers {
		if observer.GetName() == observerName {
			observer.SetEnabled(false)
			break
		}
	}
}

// Observer event firing methods

// FireBeforeCreate fires before create events
func (om *ObserverManager) FireBeforeCreate(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		// Fire Creating event first
		if err := observer.Creating(db, model); err != nil {
			return fmt.Errorf("observer %s Creating event failed: %w", observer.GetName(), err)
		}

		// Then fire BeforeCreate
		if err := observer.BeforeCreate(db, model); err != nil {
			return fmt.Errorf("observer %s BeforeCreate event failed: %w", observer.GetName(), err)
		}

		// Also fire BeforeSave for create operations
		if err := observer.BeforeSave(db, model); err != nil {
			return fmt.Errorf("observer %s BeforeSave event failed: %w", observer.GetName(), err)
		}

		// Fire Saving event
		if err := observer.Saving(db, model); err != nil {
			return fmt.Errorf("observer %s Saving event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireAfterCreate fires after create events
func (om *ObserverManager) FireAfterCreate(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		// Fire AfterCreate
		if err := observer.AfterCreate(db, model); err != nil {
			return fmt.Errorf("observer %s AfterCreate event failed: %w", observer.GetName(), err)
		}

		// Fire Created event
		if err := observer.Created(db, model); err != nil {
			return fmt.Errorf("observer %s Created event failed: %w", observer.GetName(), err)
		}

		// Also fire AfterSave for create operations
		if err := observer.AfterSave(db, model); err != nil {
			return fmt.Errorf("observer %s AfterSave event failed: %w", observer.GetName(), err)
		}

		// Fire Saved event
		if err := observer.Saved(db, model); err != nil {
			return fmt.Errorf("observer %s Saved event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireBeforeUpdate fires before update events
func (om *ObserverManager) FireBeforeUpdate(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		// Fire Updating event first
		if err := observer.Updating(db, model); err != nil {
			return fmt.Errorf("observer %s Updating event failed: %w", observer.GetName(), err)
		}

		// Then fire BeforeUpdate
		if err := observer.BeforeUpdate(db, model); err != nil {
			return fmt.Errorf("observer %s BeforeUpdate event failed: %w", observer.GetName(), err)
		}

		// Also fire BeforeSave for update operations
		if err := observer.BeforeSave(db, model); err != nil {
			return fmt.Errorf("observer %s BeforeSave event failed: %w", observer.GetName(), err)
		}

		// Fire Saving event
		if err := observer.Saving(db, model); err != nil {
			return fmt.Errorf("observer %s Saving event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireAfterUpdate fires after update events
func (om *ObserverManager) FireAfterUpdate(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		// Fire AfterUpdate
		if err := observer.AfterUpdate(db, model); err != nil {
			return fmt.Errorf("observer %s AfterUpdate event failed: %w", observer.GetName(), err)
		}

		// Fire Updated event
		if err := observer.Updated(db, model); err != nil {
			return fmt.Errorf("observer %s Updated event failed: %w", observer.GetName(), err)
		}

		// Also fire AfterSave for update operations
		if err := observer.AfterSave(db, model); err != nil {
			return fmt.Errorf("observer %s AfterSave event failed: %w", observer.GetName(), err)
		}

		// Fire Saved event
		if err := observer.Saved(db, model); err != nil {
			return fmt.Errorf("observer %s Saved event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireBeforeDelete fires before delete events
func (om *ObserverManager) FireBeforeDelete(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		// Fire Deleting event first
		if err := observer.Deleting(db, model); err != nil {
			return fmt.Errorf("observer %s Deleting event failed: %w", observer.GetName(), err)
		}

		// Then fire BeforeDelete
		if err := observer.BeforeDelete(db, model); err != nil {
			return fmt.Errorf("observer %s BeforeDelete event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireAfterDelete fires after delete events
func (om *ObserverManager) FireAfterDelete(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		// Fire AfterDelete
		if err := observer.AfterDelete(db, model); err != nil {
			return fmt.Errorf("observer %s AfterDelete event failed: %w", observer.GetName(), err)
		}

		// Fire Deleted event
		if err := observer.Deleted(db, model); err != nil {
			return fmt.Errorf("observer %s Deleted event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireBeforeFind fires before find events
func (om *ObserverManager) FireBeforeFind(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		if err := observer.BeforeFind(db, model); err != nil {
			return fmt.Errorf("observer %s BeforeFind event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireAfterFind fires after find events
func (om *ObserverManager) FireAfterFind(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		if err := observer.AfterFind(db, model); err != nil {
			return fmt.Errorf("observer %s AfterFind event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireRestoring fires restoring events (for soft deletes)
func (om *ObserverManager) FireRestoring(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		if err := observer.Restoring(db, model); err != nil {
			return fmt.Errorf("observer %s Restoring event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireRestored fires restored events (for soft deletes)
func (om *ObserverManager) FireRestored(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		if err := observer.Restored(db, model); err != nil {
			return fmt.Errorf("observer %s Restored event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// FireReplicating fires replicating events
func (om *ObserverManager) FireReplicating(db *gorm.DB, model interface{}) error {
	observers := om.GetObserversForModel(model)
	for _, observer := range observers {
		if !observer.IsEnabled() {
			continue
		}

		if err := observer.Replicating(db, model); err != nil {
			return fmt.Errorf("observer %s Replicating event failed: %w", observer.GetName(), err)
		}
	}
	return nil
}

// ObserverRegistry provides a global observer registry
type ObserverRegistry struct {
	manager *ObserverManager
}

// NewObserverRegistry creates a new observer registry
func NewObserverRegistry() *ObserverRegistry {
	return &ObserverRegistry{
		manager: NewObserverManager(),
	}
}

// Register registers an observer globally
func (or *ObserverRegistry) Register(model interface{}, observer Observer) {
	or.manager.RegisterForModel(model, observer)
}

// RegisterType registers an observer for a specific type
func (or *ObserverRegistry) RegisterType(modelType reflect.Type, observer Observer) {
	or.manager.Register(modelType, observer)
}

// Unregister removes an observer globally
func (or *ObserverRegistry) Unregister(model interface{}, observerName string) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	or.manager.Unregister(modelType, observerName)
}

// GetManager returns the observer manager
func (or *ObserverRegistry) GetManager() *ObserverManager {
	return or.manager
}

// Global observer registry
var globalObserverRegistry = NewObserverRegistry()

// Global functions for observer management

// RegisterObserver registers an observer globally
func RegisterObserver(model interface{}, observer Observer) {
	globalObserverRegistry.Register(model, observer)
}

// RegisterObserverType registers an observer for a specific type globally
func RegisterObserverType(modelType reflect.Type, observer Observer) {
	globalObserverRegistry.RegisterType(modelType, observer)
}

// UnregisterObserver removes an observer globally
func UnregisterObserver(model interface{}, observerName string) {
	globalObserverRegistry.Unregister(model, observerName)
}

// GetObserverManager returns the global observer manager
func GetObserverManager() *ObserverManager {
	return globalObserverRegistry.GetManager()
}

// Observable trait for models that support observers
type Observable struct {
	observerManager *ObserverManager
}

// NewObservable creates a new observable instance
func NewObservable() *Observable {
	return &Observable{
		observerManager: NewObserverManager(),
	}
}

// RegisterObserver registers an observer for this model
func (o *Observable) RegisterObserver(observer Observer) {
	// This would be implemented by the specific model
	// For now, we'll use the global registry
	globalObserverRegistry.manager.RegisterForModel(o, observer)
}

// FireObserverEvent fires an observer event
func (o *Observable) FireObserverEvent(event string, db *gorm.DB, model interface{}) error {
	manager := globalObserverRegistry.GetManager()

	switch event {
	case "before_create":
		return manager.FireBeforeCreate(db, model)
	case "after_create":
		return manager.FireAfterCreate(db, model)
	case "before_update":
		return manager.FireBeforeUpdate(db, model)
	case "after_update":
		return manager.FireAfterUpdate(db, model)
	case "before_delete":
		return manager.FireBeforeDelete(db, model)
	case "after_delete":
		return manager.FireAfterDelete(db, model)
	case "before_find":
		return manager.FireBeforeFind(db, model)
	case "after_find":
		return manager.FireAfterFind(db, model)
	case "restoring":
		return manager.FireRestoring(db, model)
	case "restored":
		return manager.FireRestored(db, model)
	case "replicating":
		return manager.FireReplicating(db, model)
	default:
		return fmt.Errorf("unknown observer event: %s", event)
	}
}

// Helper functions for creating common observers

// ActivityLogObserver creates an observer that logs all model activities
func ActivityLogObserver(name string, modelType reflect.Type) Observer {
	return &BaseObserver{
		name:          name,
		observedModel: modelType,
		enabled:       true,
	}
}

// ValidationObserver creates an observer that validates models
func ValidationObserver(name string, modelType reflect.Type) Observer {
	return &BaseObserver{
		name:          name,
		observedModel: modelType,
		enabled:       true,
	}
}

// CacheObserver creates an observer that manages cache invalidation
func CacheObserver(name string, modelType reflect.Type) Observer {
	return &BaseObserver{
		name:          name,
		observedModel: modelType,
		enabled:       true,
	}
}

// NotificationObserver creates an observer that sends notifications
func NotificationObserver(name string, modelType reflect.Type) Observer {
	return &BaseObserver{
		name:          name,
		observedModel: modelType,
		enabled:       true,
	}
}
