package container

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"sync"
)

// Common errors
var (
	ErrServiceNotFound = errors.New("service not found")
)

// Global container instance
var instance *Container
var instanceMu sync.RWMutex

// GetInstance returns the global container instance
func GetInstance() *Container {
	instanceMu.RLock()
	if instance != nil {
		defer instanceMu.RUnlock()
		return instance
	}
	instanceMu.RUnlock()

	// Create a new container if none exists
	instanceMu.Lock()
	defer instanceMu.Unlock()
	if instance == nil {
		instance = NewContainer()
	}
	return instance
}

// SetInstance sets the global container instance
func SetInstance(container *Container) {
	instanceMu.Lock()
	defer instanceMu.Unlock()
	instance = container
}

// Container manages dependency injection for the application
type Container struct {
	bindings           map[string]binding
	singletons         map[string]interface{}
	instances          map[string]interface{}
	aliases            map[string]string
	contextualBindings map[string]map[string]interface{}
	resolving          map[string]bool
	methodBindings     map[string]interface{}
	extenders          map[string][]func(interface{}) interface{}
	rebindCallbacks    map[string][]func()
	beforeCallbacks    map[string][]func()
	afterCallbacks     map[string][]func(interface{})
	globalExtenders    []func(string, interface{}) interface{}
	mu                 sync.RWMutex
}

// binding represents a service binding
type binding struct {
	factory   interface{}
	singleton bool
	shared    bool
}

// ContextualBinding represents a contextual binding configuration
type ContextualBinding struct {
	concrete string
	needs    string
	give     interface{}
}

// NewContainer creates a new dependency injection container
func NewContainer() *Container {
	return &Container{
		bindings:           make(map[string]binding),
		singletons:         make(map[string]interface{}),
		instances:          make(map[string]interface{}),
		aliases:            make(map[string]string),
		contextualBindings: make(map[string]map[string]interface{}),
		resolving:          make(map[string]bool),
		methodBindings:     make(map[string]interface{}),
		extenders:          make(map[string][]func(interface{}) interface{}),
		rebindCallbacks:    make(map[string][]func()),
		beforeCallbacks:    make(map[string][]func()),
		afterCallbacks:     make(map[string][]func(interface{})),
		globalExtenders:    make([]func(string, interface{}) interface{}, 0),
	}
}

// Bind registers a factory function for a service
func (c *Container) Bind(abstract string, factory interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.bindings[abstract] = binding{
		factory:   factory,
		singleton: false,
		shared:    false,
	}
}

// BindIf registers a factory function only if not already bound
func (c *Container) BindIf(abstract string, factory interface{}) {
	if !c.Bound(abstract) {
		c.Bind(abstract, factory)
	}
}

// Singleton registers a singleton factory function for a service
func (c *Container) Singleton(abstract string, factory interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.bindings[abstract] = binding{
		factory:   factory,
		singleton: true,
		shared:    true,
	}
}

// SingletonIf registers a singleton factory function only if not already bound
func (c *Container) SingletonIf(abstract string, factory interface{}) {
	if !c.Bound(abstract) {
		c.Singleton(abstract, factory)
	}
}

// Scoped registers a scoped factory function for a service
func (c *Container) Scoped(abstract string, factory interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.bindings[abstract] = binding{
		factory:   factory,
		singleton: false,
		shared:    true,
	}
}

// Alias creates an alias for a service
func (c *Container) Alias(abstract, alias string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.aliases[alias] = abstract
}

// Tag assigns a tag to a service
func (c *Container) Tag(abstracts []string, tag string) {
	c.Bind(fmt.Sprintf("tag:%s", tag), func() interface{} {
		var services []interface{}
		for _, service := range abstracts {
			if instance, err := c.Make(service); err == nil {
				services = append(services, instance)
			}
		}
		return services
	})
}

// Tagged resolves all services with a given tag
func (c *Container) Tagged(tag string) ([]interface{}, error) {
	taggedServices, err := c.Make(fmt.Sprintf("tag:%s", tag))
	if err != nil {
		return nil, err
	}

	if services, ok := taggedServices.([]interface{}); ok {
		return services, nil
	}

	return nil, fmt.Errorf("tagged services not found for tag: %s", tag)
}

// When creates a contextual binding
func (c *Container) When(concrete string) *ContextualBindingBuilder {
	return &ContextualBindingBuilder{
		container: c,
		concrete:  concrete,
	}
}

// ContextualBindingBuilder helps build contextual bindings
type ContextualBindingBuilder struct {
	container *Container
	concrete  string
	needs     string
}

// Needs specifies what the concrete class needs
func (cb *ContextualBindingBuilder) Needs(abstract string) *ContextualBindingBuilder {
	cb.needs = abstract
	return cb
}

// Give specifies what to give when the need is encountered
func (cb *ContextualBindingBuilder) Give(implementation interface{}) {
	cb.container.mu.Lock()
	defer cb.container.mu.Unlock()

	if cb.container.contextualBindings[cb.concrete] == nil {
		cb.container.contextualBindings[cb.concrete] = make(map[string]interface{})
	}

	cb.container.contextualBindings[cb.concrete][cb.needs] = implementation
}

// GiveTagged gives all services with a specific tag
func (cb *ContextualBindingBuilder) GiveTagged(tag string) {
	cb.Give(func() interface{} {
		services, _ := cb.container.Tagged(tag)
		return services
	})
}

// Make resolves a service from the container with Laravel-like features
func (c *Container) Make(abstract string) (interface{}, error) {
	return c.MakeWith(abstract, nil)
}

// MakeWith resolves a service with additional parameters
func (c *Container) MakeWith(abstract string, parameters map[string]interface{}) (interface{}, error) {
	// Resolve alias
	if alias, exists := c.aliases[abstract]; exists {
		abstract = alias
	}

	// Run before callbacks
	c.runBeforeCallbacks(abstract)

	// Check for circular dependencies
	c.mu.Lock()
	if c.resolving[abstract] {
		c.mu.Unlock()
		return nil, fmt.Errorf("circular dependency detected for %s", abstract)
	}
	c.resolving[abstract] = true
	c.mu.Unlock()

	defer func() {
		c.mu.Lock()
		delete(c.resolving, abstract)
		c.mu.Unlock()
	}()

	// Check for existing instance
	c.mu.RLock()
	if instance, exists := c.instances[abstract]; exists {
		c.mu.RUnlock()
		// Apply extenders and callbacks even for existing instances
		instance = c.applyExtenders(abstract, instance)
		instance = c.applyGlobalExtenders(abstract, instance)
		c.runAfterCallbacks(abstract, instance)
		return instance, nil
	}
	c.mu.RUnlock()

	// Check for singleton
	c.mu.RLock()
	binding, exists := c.bindings[abstract]
	if exists && binding.singleton {
		if instance, exists := c.singletons[abstract]; exists {
			c.mu.RUnlock()
			// Apply extenders and callbacks even for singletons
			instance = c.applyExtenders(abstract, instance)
			instance = c.applyGlobalExtenders(abstract, instance)
			c.runAfterCallbacks(abstract, instance)
			return instance, nil
		}
	}
	c.mu.RUnlock()

	// Try to auto-resolve if not bound
	if !exists {
		if instance, err := c.autoResolve(abstract, parameters); err == nil {
			// Apply extenders and callbacks for auto-resolved instances
			instance = c.applyExtenders(abstract, instance)
			instance = c.applyGlobalExtenders(abstract, instance)
			c.runAfterCallbacks(abstract, instance)
			return instance, nil
		}
		return nil, fmt.Errorf("service %s not found in container", abstract)
	}

	// Create new instance
	instance, err := c.createInstance(binding.factory, parameters)
	if err != nil {
		return nil, fmt.Errorf("failed to create instance for %s: %w", abstract, err)
	}

	// Apply extenders
	instance = c.applyExtenders(abstract, instance)
	instance = c.applyGlobalExtenders(abstract, instance)

	// Store singleton instance
	if binding.singleton {
		c.mu.Lock()
		c.singletons[abstract] = instance
		c.mu.Unlock()
	}

	// Run after callbacks
	c.runAfterCallbacks(abstract, instance)

	return instance, nil
}

// autoResolve attempts to automatically resolve a service by its type
func (c *Container) autoResolve(abstract string, parameters map[string]interface{}) (interface{}, error) {
	// Try to resolve by reflection if it's a struct type
	if strings.Contains(abstract, ".") {
		// This is likely a full type name like "main.UserService"
		// For now, we'll return an error as we need more sophisticated type resolution
		return nil, fmt.Errorf("cannot auto-resolve %s", abstract)
	}

	return nil, fmt.Errorf("cannot auto-resolve %s", abstract)
}

// MustMake resolves a service from the container and panics if it fails
func (c *Container) MustMake(abstract string) interface{} {
	instance, err := c.Make(abstract)
	if err != nil {
		panic(err)
	}
	return instance
}

// MustMakeWith resolves a service with parameters and panics if it fails
func (c *Container) MustMakeWith(abstract string, parameters map[string]interface{}) interface{} {
	instance, err := c.MakeWith(abstract, parameters)
	if err != nil {
		panic(err)
	}
	return instance
}

// Resolve resolves dependencies for a given struct using field injection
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
			// Try to auto-resolve by type if no tag
			if c.shouldAutoInject(fieldType) {
				injectTag = fieldType.Type.String()
			} else {
				continue
			}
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

// shouldAutoInject determines if a field should be auto-injected
func (c *Container) shouldAutoInject(fieldType reflect.StructField) bool {
	// Auto-inject interfaces and pointers to structs
	fieldKind := fieldType.Type.Kind()
	return fieldKind == reflect.Interface ||
		(fieldKind == reflect.Ptr && fieldType.Type.Elem().Kind() == reflect.Struct)
}

// Instance binds an existing instance to the container
func (c *Container) Instance(abstract string, instance interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.instances[abstract] = instance
	c.bindings[abstract] = binding{
		factory:   func() interface{} { return instance },
		singleton: true,
		shared:    true,
	}
}

// Bound checks if a service is bound in the container
func (c *Container) Bound(abstract string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Check aliases first
	if alias, exists := c.aliases[abstract]; exists {
		abstract = alias
	}

	_, exists := c.bindings[abstract]
	return exists
}

// Resolved checks if a service has been resolved
func (c *Container) Resolved(abstract string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Check aliases first
	if alias, exists := c.aliases[abstract]; exists {
		abstract = alias
	}

	_, exists := c.instances[abstract]
	if exists {
		return true
	}

	_, exists = c.singletons[abstract]
	return exists
}

// Forget removes a binding from the container
func (c *Container) Forget(abstract string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.bindings, abstract)
	delete(c.singletons, abstract)
	delete(c.instances, abstract)

	// Remove aliases pointing to this abstract
	for alias, target := range c.aliases {
		if target == abstract {
			delete(c.aliases, alias)
		}
	}
}

// ForgetInstance removes an instance from the container
func (c *Container) ForgetInstance(abstract string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.instances, abstract)
	delete(c.singletons, abstract)
}

// Flush removes all bindings and instances
func (c *Container) Flush() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.bindings = make(map[string]binding)
	c.singletons = make(map[string]interface{})
	c.instances = make(map[string]interface{})
	c.aliases = make(map[string]string)
	c.contextualBindings = make(map[string]map[string]interface{})
}

// createInstance creates a new instance using the factory function with enhanced parameter resolution
func (c *Container) createInstance(factory interface{}, parameters map[string]interface{}) (interface{}, error) {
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
		paramName := fmt.Sprintf("param%d", i)

		// Check if parameter is provided in parameters map
		if parameters != nil {
			if param, exists := parameters[paramName]; exists {
				args[i] = reflect.ValueOf(param)
				continue
			}
		}

		// Try to resolve parameter from container
		abstract := c.getAbstractFromType(paramType)

		param, err := c.Make(abstract)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve parameter %s: %w", abstract, err)
		}

		args[i] = reflect.ValueOf(param)
	}

	// Call the factory function
	results := factoryValue.Call(args)

	// Return the first result (assuming factory returns one value)
	if len(results) == 0 {
		return nil, fmt.Errorf("factory function returned no values")
	}

	return results[0].Interface(), nil
}

// getAbstractFromType converts a reflect.Type to an abstract string
func (c *Container) getAbstractFromType(t reflect.Type) string {
	// For interfaces, use the interface name
	if t.Kind() == reflect.Interface {
		return t.String()
	}

	// For pointers, use the element type
	if t.Kind() == reflect.Ptr {
		return c.getAbstractFromType(t.Elem())
	}

	// For other types, use the full type name
	return t.String()
}

// Call invokes a function with dependency injection
func (c *Container) Call(fn interface{}) ([]interface{}, error) {
	return c.CallWith(fn, nil)
}

// CallWith invokes a function with dependency injection and additional parameters
func (c *Container) CallWith(fn interface{}, parameters map[string]interface{}) ([]interface{}, error) {
	fnValue := reflect.ValueOf(fn)
	fnType := fnValue.Type()

	if fnType.Kind() != reflect.Func {
		return nil, fmt.Errorf("provided value is not a function")
	}

	// Get function parameters
	numIn := fnType.NumIn()
	args := make([]reflect.Value, numIn)

	for i := 0; i < numIn; i++ {
		paramType := fnType.In(i)
		paramName := fmt.Sprintf("param%d", i)

		// Check if parameter is provided in parameters map
		if parameters != nil {
			if param, exists := parameters[paramName]; exists {
				args[i] = reflect.ValueOf(param)
				continue
			}
		}

		// Try to resolve parameter from container
		abstract := c.getAbstractFromType(paramType)

		param, err := c.Make(abstract)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve parameter %s: %w", abstract, err)
		}

		args[i] = reflect.ValueOf(param)
	}

	// Call the function
	results := fnValue.Call(args)

	// Convert results to []interface{}
	returnValues := make([]interface{}, len(results))
	for i, result := range results {
		returnValues[i] = result.Interface()
	}

	return returnValues, nil
}

// GetBindings returns all bindings
func (c *Container) GetBindings() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	bindings := make(map[string]interface{})
	for k, v := range c.bindings {
		bindings[k] = v
	}
	return bindings
}

// GetSingletons returns all singletons
func (c *Container) GetSingletons() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	singletons := make(map[string]interface{})
	for k, v := range c.singletons {
		singletons[k] = v
	}
	return singletons
}

// GetInstances returns all instances
func (c *Container) GetInstances() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	instances := make(map[string]interface{})
	for k, v := range c.instances {
		instances[k] = v
	}
	return instances
}

// GetAliases returns all aliases
func (c *Container) GetAliases() map[string]string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	aliases := make(map[string]string)
	for k, v := range c.aliases {
		aliases[k] = v
	}
	return aliases
}

// Extend allows extending a service after it's resolved
func (c *Container) Extend(abstract string, extender func(interface{}) interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if existingBinding, exists := c.bindings[abstract]; exists {
		originalFactory := existingBinding.factory

		c.bindings[abstract] = binding{
			factory: func() interface{} {
				original, err := c.createInstance(originalFactory, nil)
				if err != nil {
					panic(err)
				}
				return extender(original)
			},
			singleton: existingBinding.singleton,
			shared:    existingBinding.shared,
		}
	}
}

// Rebind replaces a binding in the container
func (c *Container) Rebind(abstract string, factory interface{}) {
	c.Forget(abstract)
	c.Bind(abstract, factory)
	c.runRebindCallbacks(abstract)
}

// Wrap wraps a service with additional functionality
func (c *Container) Wrap(abstract string, wrapper func(interface{}) interface{}) {
	c.Extend(abstract, wrapper)
}

// BindMethod binds a method to the container
func (c *Container) BindMethod(method string, callback interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.methodBindings[method] = callback
}

// CallMethod calls a bound method
func (c *Container) CallMethod(method string, parameters ...interface{}) ([]interface{}, error) {
	c.mu.RLock()
	callback, exists := c.methodBindings[method]
	c.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("method %s not bound", method)
	}

	return c.callFunction(callback, parameters...)
}

// ExtendService extends a service with additional functionality
func (c *Container) ExtendService(abstract string, extender func(interface{}) interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.extenders[abstract] == nil {
		c.extenders[abstract] = make([]func(interface{}) interface{}, 0)
	}
	c.extenders[abstract] = append(c.extenders[abstract], extender)
}

// AddGlobalExtender adds a global extender that applies to all services
func (c *Container) AddGlobalExtender(extender func(string, interface{}) interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.globalExtenders = append(c.globalExtenders, extender)
}

// BeforeResolving adds a callback to run before resolving a service
func (c *Container) BeforeResolving(abstract string, callback func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.beforeCallbacks[abstract] == nil {
		c.beforeCallbacks[abstract] = make([]func(), 0)
	}
	c.beforeCallbacks[abstract] = append(c.beforeCallbacks[abstract], callback)
}

// AfterResolving adds a callback to run after resolving a service
func (c *Container) AfterResolving(abstract string, callback func(interface{})) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.afterCallbacks[abstract] == nil {
		c.afterCallbacks[abstract] = make([]func(interface{}), 0)
	}
	c.afterCallbacks[abstract] = append(c.afterCallbacks[abstract], callback)
}

// Rebinding adds a callback to run when a service is rebound
func (c *Container) Rebinding(abstract string, callback func()) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.rebindCallbacks[abstract] == nil {
		c.rebindCallbacks[abstract] = make([]func(), 0)
	}
	c.rebindCallbacks[abstract] = append(c.rebindCallbacks[abstract], callback)
}

// Helper methods for container functionality

func (c *Container) runBeforeCallbacks(abstract string) {
	c.mu.RLock()
	callbacks := c.beforeCallbacks[abstract]
	c.mu.RUnlock()

	for _, callback := range callbacks {
		callback()
	}
}

func (c *Container) runAfterCallbacks(abstract string, instance interface{}) {
	c.mu.RLock()
	callbacks := c.afterCallbacks[abstract]
	c.mu.RUnlock()

	for _, callback := range callbacks {
		callback(instance)
	}
}

func (c *Container) runRebindCallbacks(abstract string) {
	c.mu.RLock()
	callbacks := c.rebindCallbacks[abstract]
	c.mu.RUnlock()

	for _, callback := range callbacks {
		callback()
	}
}

func (c *Container) applyExtenders(abstract string, instance interface{}) interface{} {
	c.mu.RLock()
	extenders := c.extenders[abstract]
	c.mu.RUnlock()

	for _, extender := range extenders {
		instance = extender(instance)
	}
	return instance
}

func (c *Container) applyGlobalExtenders(abstract string, instance interface{}) interface{} {
	c.mu.RLock()
	globalExtenders := c.globalExtenders
	c.mu.RUnlock()

	for _, extender := range globalExtenders {
		instance = extender(abstract, instance)
	}
	return instance
}

func (c *Container) callFunction(fn interface{}, parameters ...interface{}) ([]interface{}, error) {
	fnValue := reflect.ValueOf(fn)
	fnType := fnValue.Type()

	if fnType.Kind() != reflect.Func {
		return nil, fmt.Errorf("provided value is not a function")
	}

	// Prepare arguments
	args := make([]reflect.Value, len(parameters))
	for i, param := range parameters {
		args[i] = reflect.ValueOf(param)
	}

	// Call function
	results := fnValue.Call(args)

	// Convert results to interface slice
	resultInterfaces := make([]interface{}, len(results))
	for i, result := range results {
		resultInterfaces[i] = result.Interface()
	}

	return resultInterfaces, nil
}
