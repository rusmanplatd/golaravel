package factories

import (
	"fmt"
	"reflect"
	"time"

	"github.com/oklog/ulid/v2"
)

// Factory represents a model factory
type Factory interface {
	// Create creates and saves a model instance
	Create(attributes ...map[string]interface{}) (interface{}, error)
	// Make creates a model instance without saving
	Make(attributes ...map[string]interface{}) (interface{}, error)
	// Count sets the number of models to create
	Count(count int) Factory
	// State applies a state transformation
	State(state string) Factory
	// With sets relationships
	With(relationship string, factory Factory) Factory
}

// BaseFactory provides common factory functionality
type BaseFactory struct {
	count         int
	states        []string
	relationships map[string]Factory
	modelType     reflect.Type
	definition    map[string]interface{}
	stateMap      map[string]map[string]interface{}
}

// NewBaseFactory creates a new base factory
func NewBaseFactory(modelType reflect.Type, definition map[string]interface{}) *BaseFactory {
	return &BaseFactory{
		count:         1,
		states:        []string{},
		relationships: make(map[string]Factory),
		modelType:     modelType,
		definition:    definition,
		stateMap:      make(map[string]map[string]interface{}),
	}
}

// Count sets the number of models to create
func (f *BaseFactory) Count(count int) Factory {
	newFactory := *f
	newFactory.count = count
	return &newFactory
}

// State applies a state transformation
func (f *BaseFactory) State(state string) Factory {
	newFactory := *f
	newFactory.states = append(newFactory.states, state)
	return &newFactory
}

// With sets relationships
func (f *BaseFactory) With(relationship string, factory Factory) Factory {
	newFactory := *f
	newFactory.relationships[relationship] = factory
	return &newFactory
}

// DefineState defines a state for the factory
func (f *BaseFactory) DefineState(name string, attributes map[string]interface{}) {
	f.stateMap[name] = attributes
}

// Make creates model instances without saving
func (f *BaseFactory) Make(attributes ...map[string]interface{}) (interface{}, error) {
	if f.count == 1 {
		return f.makeOne(attributes...)
	}

	results := make([]interface{}, f.count)
	for i := 0; i < f.count; i++ {
		instance, err := f.makeOne(attributes...)
		if err != nil {
			return nil, err
		}
		results[i] = instance
	}
	return results, nil
}

// Create creates and saves model instances
func (f *BaseFactory) Create(attributes ...map[string]interface{}) (interface{}, error) {
	instances, err := f.Make(attributes...)
	if err != nil {
		return nil, err
	}

	// For now, just return the instances since we don't have a global DB connection
	// In a real implementation, this would save to the database
	return instances, nil
}

// makeOne creates a single model instance
func (f *BaseFactory) makeOne(attributes ...map[string]interface{}) (interface{}, error) {
	// Create new instance of the model type
	instance := reflect.New(f.modelType).Interface()

	// Apply base definition
	if err := f.applyAttributes(instance, f.definition); err != nil {
		return nil, err
	}

	// Apply state transformations
	for _, state := range f.states {
		if stateAttrs, exists := f.stateMap[state]; exists {
			if err := f.applyAttributes(instance, stateAttrs); err != nil {
				return nil, err
			}
		}
	}

	// Apply custom attributes
	for _, attrs := range attributes {
		if err := f.applyAttributes(instance, attrs); err != nil {
			return nil, err
		}
	}

	// Apply relationships
	for relationship, factory := range f.relationships {
		related, err := factory.Make()
		if err != nil {
			return nil, fmt.Errorf("failed to create relationship %s: %w", relationship, err)
		}

		if err := f.setRelationship(instance, relationship, related); err != nil {
			return nil, err
		}
	}

	return instance, nil
}

// applyAttributes applies attributes to a model instance
func (f *BaseFactory) applyAttributes(instance interface{}, attributes map[string]interface{}) error {
	instanceValue := reflect.ValueOf(instance).Elem()

	for key, value := range attributes {
		field := instanceValue.FieldByName(key)
		if !field.IsValid() {
			continue // Skip if field doesn't exist
		}

		if !field.CanSet() {
			continue // Skip if field can't be set
		}

		// Handle function values (lazy evaluation)
		if fn, ok := value.(func() interface{}); ok {
			value = fn()
		}

		// Convert value to appropriate type
		fieldType := field.Type()
		convertedValue, err := f.convertValue(value, fieldType)
		if err != nil {
			return fmt.Errorf("failed to convert value for field %s: %w", key, err)
		}

		field.Set(convertedValue)
	}

	return nil
}

// convertValue converts a value to the target type
func (f *BaseFactory) convertValue(value interface{}, targetType reflect.Type) (reflect.Value, error) {
	if value == nil {
		return reflect.Zero(targetType), nil
	}

	valueType := reflect.TypeOf(value)

	// If types match, return as-is
	if valueType.AssignableTo(targetType) {
		return reflect.ValueOf(value), nil
	}

	// Handle pointer types
	if targetType.Kind() == reflect.Ptr {
		elemType := targetType.Elem()
		if valueType.AssignableTo(elemType) {
			ptr := reflect.New(elemType)
			ptr.Elem().Set(reflect.ValueOf(value))
			return ptr, nil
		}
	}

	// Handle string to other types conversion
	if valueType.Kind() == reflect.String {
		stringValue := value.(string)
		switch targetType.Kind() {
		case reflect.String:
			return reflect.ValueOf(stringValue), nil
		}
	}

	return reflect.Zero(targetType), fmt.Errorf("cannot convert %v to %v", valueType, targetType)
}

// setRelationship sets a relationship on a model instance
func (f *BaseFactory) setRelationship(instance interface{}, relationship string, related interface{}) error {
	instanceValue := reflect.ValueOf(instance).Elem()
	field := instanceValue.FieldByName(relationship)

	if !field.IsValid() {
		return fmt.Errorf("relationship field %s not found", relationship)
	}

	if !field.CanSet() {
		return fmt.Errorf("relationship field %s cannot be set", relationship)
	}

	relatedValue := reflect.ValueOf(related)
	if relatedValue.Type().AssignableTo(field.Type()) {
		field.Set(relatedValue)
	}

	return nil
}

// FactoryManager manages all factories
type FactoryManager struct {
	factories map[string]Factory
}

// NewFactoryManager creates a new factory manager
func NewFactoryManager() *FactoryManager {
	return &FactoryManager{
		factories: make(map[string]Factory),
	}
}

// Register registers a factory
func (m *FactoryManager) Register(name string, factory Factory) {
	m.factories[name] = factory
}

// Get gets a factory by name
func (m *FactoryManager) Get(name string) (Factory, bool) {
	factory, exists := m.factories[name]
	return factory, exists
}

// Create creates instances using a named factory
func (m *FactoryManager) Create(name string, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := m.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	return factory.Create(attributes...)
}

// Make creates instances using a named factory without saving
func (m *FactoryManager) Make(name string, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := m.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	return factory.Make(attributes...)
}

// Global factory manager instance
var globalManager = NewFactoryManager()

// Register registers a factory globally
func Register(name string, factory Factory) {
	globalManager.Register(name, factory)
}

// Create creates instances using a named factory globally
func Create(name string, attributes ...map[string]interface{}) (interface{}, error) {
	return globalManager.Create(name, attributes...)
}

// Make creates instances using a named factory globally without saving
func Make(name string, attributes ...map[string]interface{}) (interface{}, error) {
	return globalManager.Make(name, attributes...)
}

// Helper functions for common data generation

// FakeEmail generates a fake email address
func FakeEmail() string {
	return fmt.Sprintf("user%s@example.com", ulid.Make().String()[:8])
}

// FakeName generates a fake name
func FakeName() string {
	names := []string{"John Doe", "Jane Smith", "Bob Johnson", "Alice Brown", "Charlie Wilson", "Diana Davis", "Eve Miller", "Frank Garcia", "Grace Rodriguez", "Henry Martinez"}
	return names[time.Now().Nanosecond()%len(names)]
}

// FakePassword generates a fake password
func FakePassword() string {
	return "password123"
}

// FakePhoneNumber generates a fake phone number
func FakePhoneNumber() string {
	return fmt.Sprintf("+1-555-%04d", time.Now().Nanosecond()%10000)
}

// FakeAddress generates a fake address
func FakeAddress() string {
	addresses := []string{
		"123 Main St, Anytown, USA",
		"456 Oak Ave, Springfield, USA",
		"789 Pine Rd, Hometown, USA",
		"321 Elm St, Cityville, USA",
		"654 Maple Dr, Townsburg, USA",
	}
	return addresses[time.Now().Nanosecond()%len(addresses)]
}

// FakeCompany generates a fake company name
func FakeCompany() string {
	companies := []string{"Acme Corp", "TechCorp Inc", "Global Solutions", "Innovation Labs", "Digital Dynamics", "Future Systems", "Smart Solutions", "Tech Innovations", "Digital Corp", "Modern Systems"}
	return companies[time.Now().Nanosecond()%len(companies)]
}
