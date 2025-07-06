package container

import (
	"fmt"
	"reflect"
	"sync"
)

// Container manages dependency injection for the application
type Container struct {
	bindings   map[string]binding
	singletons map[string]interface{}
	mu         sync.RWMutex
}

// binding represents a service binding
type binding struct {
	factory   interface{}
	singleton bool
}

// NewContainer creates a new dependency injection container
func NewContainer() *Container {
	return &Container{
		bindings:   make(map[string]binding),
		singletons: make(map[string]interface{}),
	}
}

// Bind registers a factory function for a service
func (c *Container) Bind(abstract string, factory interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.bindings[abstract] = binding{
		factory:   factory,
		singleton: false,
	}
}

// Singleton registers a singleton factory function for a service
func (c *Container) Singleton(abstract string, factory interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.bindings[abstract] = binding{
		factory:   factory,
		singleton: true,
	}
}

// Make resolves a service from the container
func (c *Container) Make(abstract string) (interface{}, error) {
	c.mu.RLock()
	binding, exists := c.bindings[abstract]
	c.mu.RUnlock()
	
	if !exists {
		return nil, fmt.Errorf("service %s not found in container", abstract)
	}
	
	// Check if it's a singleton and already instantiated
	if binding.singleton {
		c.mu.RLock()
		if instance, exists := c.singletons[abstract]; exists {
			c.mu.RUnlock()
			return instance, nil
		}
		c.mu.RUnlock()
	}
	
	// Create new instance
	instance, err := c.createInstance(binding.factory)
	if err != nil {
		return nil, fmt.Errorf("failed to create instance for %s: %w", abstract, err)
	}
	
	// Store singleton instance
	if binding.singleton {
		c.mu.Lock()
		c.singletons[abstract] = instance
		c.mu.Unlock()
	}
	
	return instance, nil
}

// MustMake resolves a service from the container and panics if it fails
func (c *Container) MustMake(abstract string) interface{} {
	instance, err := c.Make(abstract)
	if err != nil {
		panic(err)
	}
	return instance
}

// Resolve resolves dependencies for a given struct
func (c *Container) Resolve(target interface{}) error {
	targetValue := reflect.ValueOf(target)
	if targetValue.Kind() != reflect.Ptr {
		return fmt.Errorf("target must be a pointer")
	}
	
	targetValue = targetValue.Elem()
	if targetValue.Kind() != reflect.Struct {
		return fmt.Errorf("target must be a pointer to struct")
	}
	
	targetType := targetValue.Type()
	
	for i := 0; i < targetValue.NumField(); i++ {
		field := targetValue.Field(i)
		fieldType := targetType.Field(i)
		
		// Skip unexported fields
		if !field.CanSet() {
			continue
		}
		
		// Check for inject tag
		injectTag := fieldType.Tag.Get("inject")
		if injectTag == "" {
			continue
		}
		
		// Resolve the dependency
		dependency, err := c.Make(injectTag)
		if err != nil {
			return fmt.Errorf("failed to resolve dependency %s for field %s: %w", injectTag, fieldType.Name, err)
		}
		
		// Set the field value
		dependencyValue := reflect.ValueOf(dependency)
		if !dependencyValue.Type().AssignableTo(field.Type()) {
			return fmt.Errorf("dependency %s is not assignable to field %s", injectTag, fieldType.Name)
		}
		
		field.Set(dependencyValue)
	}
	
	return nil
}

// Instance binds an existing instance to the container
func (c *Container) Instance(abstract string, instance interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.singletons[abstract] = instance
	c.bindings[abstract] = binding{
		factory:   func() interface{} { return instance },
		singleton: true,
	}
}

// Bound checks if a service is bound in the container
func (c *Container) Bound(abstract string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	_, exists := c.bindings[abstract]
	return exists
}

// Forget removes a binding from the container
func (c *Container) Forget(abstract string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	delete(c.bindings, abstract)
	delete(c.singletons, abstract)
}

// createInstance creates a new instance using the factory function
func (c *Container) createInstance(factory interface{}) (interface{}, error) {
	factoryValue := reflect.ValueOf(factory)
	factoryType := factoryValue.Type()
	
	// If it's not a function, return it directly
	if factoryType.Kind() != reflect.Func {
		return factory, nil
	}
	
	// Get function parameters
	numIn := factoryType.NumIn()
	args := make([]reflect.Value, numIn)
	
	for i := 0; i < numIn; i++ {
		paramType := factoryType.In(i)
		
		// Try to resolve parameter from container
		// For now, we'll use the type name as the abstract
		abstract := paramType.String()
		
		param, err := c.Make(abstract)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve parameter %s: %w", abstract, err)
		}
		
		args[i] = reflect.ValueOf(param)
	}
	
	// Call the factory function
	results := factoryValue.Call(args)
	
	// Check if the function returned an error
	if len(results) == 2 && results[1].Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
		if !results[1].IsNil() {
			return nil, results[1].Interface().(error)
		}
		return results[0].Interface(), nil
	}
	
	if len(results) == 1 {
		return results[0].Interface(), nil
	}
	
	return nil, fmt.Errorf("factory function must return 1 or 2 values")
}

// Call invokes a function with dependency injection
func (c *Container) Call(fn interface{}) ([]interface{}, error) {
	fnValue := reflect.ValueOf(fn)
	fnType := fnValue.Type()
	
	if fnType.Kind() != reflect.Func {
		return nil, fmt.Errorf("argument must be a function")
	}
	
	// Get function parameters
	numIn := fnType.NumIn()
	args := make([]reflect.Value, numIn)
	
	for i := 0; i < numIn; i++ {
		paramType := fnType.In(i)
		abstract := paramType.String()
		
		param, err := c.Make(abstract)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve parameter %s: %w", abstract, err)
		}
		
		args[i] = reflect.ValueOf(param)
	}
	
	// Call the function
	results := fnValue.Call(args)
	
	// Convert results to interface slice
	output := make([]interface{}, len(results))
	for i, result := range results {
		output[i] = result.Interface()
	}
	
	return output, nil
}

// GetBindings returns all registered bindings (for debugging)
func (c *Container) GetBindings() map[string]binding {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	bindings := make(map[string]binding)
	for k, v := range c.bindings {
		bindings[k] = v
	}
	
	return bindings
}

// GetSingletons returns all singleton instances (for debugging)
func (c *Container) GetSingletons() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	singletons := make(map[string]interface{})
	for k, v := range c.singletons {
		singletons[k] = v
	}
	
	return singletons
} 