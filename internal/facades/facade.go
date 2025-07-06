package facades

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// FacadeManager manages the global application instance and facade resolution
type FacadeManager struct {
	app *framework.Application
	mu  sync.RWMutex
}

var (
	globalFacadeManager *FacadeManager
	facadeManagerOnce   sync.Once
)

// SetApplication sets the global application instance for facades
func SetApplication(app *framework.Application) {
	facadeManagerOnce.Do(func() {
		globalFacadeManager = &FacadeManager{
			app: app,
		}
	})

	if globalFacadeManager != nil {
		globalFacadeManager.mu.Lock()
		globalFacadeManager.app = app
		globalFacadeManager.mu.Unlock()
	}
}

// GetApplication returns the global application instance
func GetApplication() *framework.Application {
	if globalFacadeManager == nil {
		return nil
	}

	globalFacadeManager.mu.RLock()
	defer globalFacadeManager.mu.RUnlock()
	return globalFacadeManager.app
}

// Facade represents the base facade interface
type Facade interface {
	// GetFacadeAccessor returns the service container binding key
	GetFacadeAccessor() string
}

// BaseFacade provides common facade functionality
type BaseFacade struct {
	resolvedInstance interface{}
	mu               sync.RWMutex
}

// resolveFacadeInstance resolves the facade instance from the container
func (f *BaseFacade) resolveFacadeInstance(accessor string) (interface{}, error) {
	f.mu.RLock()
	if f.resolvedInstance != nil {
		defer f.mu.RUnlock()
		return f.resolvedInstance, nil
	}
	f.mu.RUnlock()

	app := GetApplication()
	if app == nil {
		return nil, fmt.Errorf("application not set for facade")
	}

	instance, err := app.Make(accessor)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve facade accessor '%s': %w", accessor, err)
	}

	f.mu.Lock()
	f.resolvedInstance = instance
	f.mu.Unlock()

	return instance, nil
}

// ClearResolvedInstance clears the resolved instance (useful for testing)
func (f *BaseFacade) ClearResolvedInstance() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resolvedInstance = nil
}

// FacadeRoot represents a facade root that can call methods on the underlying service
type FacadeRoot struct {
	BaseFacade
	accessor string
}

// NewFacadeRoot creates a new facade root
func NewFacadeRoot(accessor string) *FacadeRoot {
	return &FacadeRoot{
		accessor: accessor,
	}
}

// GetFacadeAccessor returns the service container binding key
func (f *FacadeRoot) GetFacadeAccessor() string {
	return f.accessor
}

// CallMethod calls a method on the underlying service instance
func (f *FacadeRoot) CallMethod(methodName string, args ...interface{}) ([]interface{}, error) {
	instance, err := f.resolveFacadeInstance(f.accessor)
	if err != nil {
		return nil, err
	}

	// Use reflection to call the method
	instanceValue := reflect.ValueOf(instance)
	method := instanceValue.MethodByName(methodName)

	if !method.IsValid() {
		return nil, fmt.Errorf("method '%s' not found on service '%s'", methodName, f.accessor)
	}

	// Convert arguments to reflect.Value
	methodType := method.Type()
	if len(args) != methodType.NumIn() {
		return nil, fmt.Errorf("method '%s' expects %d arguments, got %d", methodName, methodType.NumIn(), len(args))
	}

	reflectArgs := make([]reflect.Value, len(args))
	for i, arg := range args {
		reflectArgs[i] = reflect.ValueOf(arg)
	}

	// Call the method
	results := method.Call(reflectArgs)

	// Convert results back to interface{}
	returnValues := make([]interface{}, len(results))
	for i, result := range results {
		returnValues[i] = result.Interface()
	}

	return returnValues, nil
}

// GetInstance returns the resolved instance
func (f *FacadeRoot) GetInstance() (interface{}, error) {
	return f.resolveFacadeInstance(f.accessor)
}

// FacadeRegistry manages registered facades
type FacadeRegistry struct {
	facades map[string]Facade
	mu      sync.RWMutex
}

var (
	globalRegistry *FacadeRegistry
	registryOnce   sync.Once
)

// GetRegistry returns the global facade registry
func GetRegistry() *FacadeRegistry {
	registryOnce.Do(func() {
		globalRegistry = &FacadeRegistry{
			facades: make(map[string]Facade),
		}
	})
	return globalRegistry
}

// Register registers a facade with the given alias
func (r *FacadeRegistry) Register(alias string, facade Facade) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.facades[alias] = facade
}

// Get returns a facade by alias
func (r *FacadeRegistry) Get(alias string) (Facade, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	facade, exists := r.facades[alias]
	return facade, exists
}

// GetAll returns all registered facades
func (r *FacadeRegistry) GetAll() map[string]Facade {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(map[string]Facade)
	for alias, facade := range r.facades {
		result[alias] = facade
	}
	return result
}

// Remove removes a facade by alias
func (r *FacadeRegistry) Remove(alias string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.facades, alias)
}

// Clear removes all facades
func (r *FacadeRegistry) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.facades = make(map[string]Facade)
}

// RegisterFacade is a convenience function to register a facade globally
func RegisterFacade(alias string, facade Facade) {
	GetRegistry().Register(alias, facade)
}

// GetFacade is a convenience function to get a facade globally
func GetFacade(alias string) (Facade, bool) {
	return GetRegistry().Get(alias)
}

// ClearableInstance interface for facades that can clear their resolved instance
type ClearableInstance interface {
	ClearResolvedInstance()
}

// MockableInstance interface for facades that can be mocked
type MockableInstance interface {
	SetMockInstance(instance interface{})
}

// ClearAllResolvedInstances clears all resolved instances (useful for testing)
func ClearAllResolvedInstances() {
	registry := GetRegistry()
	facades := registry.GetAll()

	for _, facade := range facades {
		if clearable, ok := facade.(ClearableInstance); ok {
			clearable.ClearResolvedInstance()
		}
	}
}

// SetMockInstance sets a mock instance for the facade root
func (f *FacadeRoot) SetMockInstance(instance interface{}) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resolvedInstance = instance
}

// MockFacade allows mocking facades for testing
func MockFacade(alias string, mockInstance interface{}) {
	registry := GetRegistry()
	facade, exists := registry.Get(alias)
	if !exists {
		return
	}

	if mockable, ok := facade.(MockableInstance); ok {
		mockable.SetMockInstance(mockInstance)
	}
}
