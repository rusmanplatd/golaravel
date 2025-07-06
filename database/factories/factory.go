package factories

import (
	"fmt"
	"reflect"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// Factory represents a model factory interface
type Factory interface {
	// Create creates and saves model instances
	Create(attributes ...map[string]interface{}) (interface{}, error)
	// Make creates model instances without saving
	Make(attributes ...map[string]interface{}) (interface{}, error)
	// Count sets the number of models to create
	Count(count int) Factory
	// State applies a state transformation
	State(state string) Factory
	// Sequence applies a sequence transformation
	Sequence(callback func(int) map[string]interface{}) Factory
	// For sets relationships
	For(relationship string, factory Factory) Factory
	// Has sets has-many relationships
	Has(relationship string, factory Factory, count ...int) Factory
	// AfterMaking sets after making callback
	AfterMaking(callback func(interface{}) error) Factory
	// AfterCreating sets after creating callback
	AfterCreating(callback func(interface{}) error) Factory
	// Raw returns raw attributes without creating instances
	Raw(attributes ...map[string]interface{}) (interface{}, error)
}

// BaseFactory provides common factory functionality
type BaseFactory struct {
	count            int
	states           []string
	sequences        []func(int) map[string]interface{}
	relationships    map[string]Factory
	hasRelationships map[string]hasRelationship
	modelType        reflect.Type
	definition       map[string]interface{}
	stateMap         map[string]map[string]interface{}
	afterMaking      []func(interface{}) error
	afterCreating    []func(interface{}) error
	db               *gorm.DB
	mutex            sync.RWMutex
}

// hasRelationship represents a has-many relationship
type hasRelationship struct {
	factory Factory
	count   int
}

// NewBaseFactory creates a new base factory
func NewBaseFactory(modelType reflect.Type, definition map[string]interface{}) *BaseFactory {
	return &BaseFactory{
		count:            1,
		states:           []string{},
		sequences:        []func(int) map[string]interface{}{},
		relationships:    make(map[string]Factory),
		hasRelationships: make(map[string]hasRelationship),
		modelType:        modelType,
		definition:       definition,
		stateMap:         make(map[string]map[string]interface{}),
		afterMaking:      []func(interface{}) error{},
		afterCreating:    []func(interface{}) error{},
	}
}

// SetDB sets the database connection for the factory
func (f *BaseFactory) SetDB(db *gorm.DB) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.db = db
}

// Count sets the number of models to create
func (f *BaseFactory) Count(count int) Factory {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	newFactory := f.clone()
	newFactory.count = count
	return newFactory
}

// State applies a state transformation
func (f *BaseFactory) State(state string) Factory {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	newFactory := f.clone()
	newFactory.states = append(newFactory.states, state)
	return newFactory
}

// Sequence applies a sequence transformation
func (f *BaseFactory) Sequence(callback func(int) map[string]interface{}) Factory {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	newFactory := f.clone()
	newFactory.sequences = append(newFactory.sequences, callback)
	return newFactory
}

// For sets belongs-to relationships
func (f *BaseFactory) For(relationship string, factory Factory) Factory {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	newFactory := f.clone()
	newFactory.relationships[relationship] = factory
	return newFactory
}

// Has sets has-many relationships
func (f *BaseFactory) Has(relationship string, factory Factory, count ...int) Factory {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	relationshipCount := 1
	if len(count) > 0 {
		relationshipCount = count[0]
	}

	newFactory := f.clone()
	newFactory.hasRelationships[relationship] = hasRelationship{
		factory: factory,
		count:   relationshipCount,
	}
	return newFactory
}

// AfterMaking sets after making callback
func (f *BaseFactory) AfterMaking(callback func(interface{}) error) Factory {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	newFactory := f.clone()
	newFactory.afterMaking = append(newFactory.afterMaking, callback)
	return newFactory
}

// AfterCreating sets after creating callback
func (f *BaseFactory) AfterCreating(callback func(interface{}) error) Factory {
	f.mutex.Lock()
	defer f.mutex.Unlock()

	newFactory := f.clone()
	newFactory.afterCreating = append(newFactory.afterCreating, callback)
	return newFactory
}

// DefineState defines a state for the factory
func (f *BaseFactory) DefineState(name string, attributes map[string]interface{}) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	f.stateMap[name] = attributes
}

// Make creates model instances without saving
func (f *BaseFactory) Make(attributes ...map[string]interface{}) (interface{}, error) {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	if f.count == 1 {
		return f.makeOne(0, attributes...)
	}

	results := make([]interface{}, f.count)
	for i := 0; i < f.count; i++ {
		instance, err := f.makeOne(i, attributes...)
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

	// Save to database if DB connection is available
	if f.db != nil {
		if f.count == 1 {
			if err := f.db.Create(instances).Error; err != nil {
				return nil, fmt.Errorf("failed to create instance: %w", err)
			}

			// Execute after creating callbacks
			for _, callback := range f.afterCreating {
				if err := callback(instances); err != nil {
					return nil, fmt.Errorf("after creating callback failed: %w", err)
				}
			}
		} else {
			if instanceSlice, ok := instances.([]interface{}); ok {
				for _, instance := range instanceSlice {
					if err := f.db.Create(instance).Error; err != nil {
						return nil, fmt.Errorf("failed to create instance: %w", err)
					}

					// Execute after creating callbacks
					for _, callback := range f.afterCreating {
						if err := callback(instance); err != nil {
							return nil, fmt.Errorf("after creating callback failed: %w", err)
						}
					}
				}
			}
		}
	}

	return instances, nil
}

// Raw returns raw attributes without creating instances
func (f *BaseFactory) Raw(attributes ...map[string]interface{}) (interface{}, error) {
	f.mutex.RLock()
	defer f.mutex.RUnlock()

	if f.count == 1 {
		return f.generateAttributes(0, attributes...)
	}

	results := make([]map[string]interface{}, f.count)
	for i := 0; i < f.count; i++ {
		attrs, err := f.generateAttributes(i, attributes...)
		if err != nil {
			return nil, err
		}
		results[i] = attrs
	}
	return results, nil
}

// makeOne creates a single model instance
func (f *BaseFactory) makeOne(index int, attributes ...map[string]interface{}) (interface{}, error) {
	// Create new instance of the model type
	instance := reflect.New(f.modelType).Interface()

	// Generate and apply attributes
	attrs, err := f.generateAttributes(index, attributes...)
	if err != nil {
		return nil, err
	}

	if err := f.applyAttributes(instance, attrs); err != nil {
		return nil, err
	}

	// Apply belongs-to relationships
	for relationship, factory := range f.relationships {
		related, err := factory.Make()
		if err != nil {
			return nil, fmt.Errorf("failed to create relationship %s: %w", relationship, err)
		}

		if err := f.setRelationship(instance, relationship, related); err != nil {
			return nil, err
		}
	}

	// Execute after making callbacks
	for _, callback := range f.afterMaking {
		if err := callback(instance); err != nil {
			return nil, fmt.Errorf("after making callback failed: %w", err)
		}
	}

	return instance, nil
}

// generateAttributes generates attributes for a model instance
func (f *BaseFactory) generateAttributes(index int, attributes ...map[string]interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	// Apply base definition
	for key, value := range f.definition {
		result[key] = value
	}

	// Apply state transformations
	for _, state := range f.states {
		if stateAttrs, exists := f.stateMap[state]; exists {
			for key, value := range stateAttrs {
				result[key] = value
			}
		}
	}

	// Apply sequence transformations
	for _, sequence := range f.sequences {
		sequenceAttrs := sequence(index)
		for key, value := range sequenceAttrs {
			result[key] = value
		}
	}

	// Apply custom attributes
	for _, attrs := range attributes {
		for key, value := range attrs {
			result[key] = value
		}
	}

	// Evaluate function values (lazy evaluation)
	for key, value := range result {
		if fn, ok := value.(func() interface{}); ok {
			result[key] = fn()
		}
	}

	return result, nil
}

// applyAttributes applies attributes to a model instance
func (f *BaseFactory) applyAttributes(instance interface{}, attributes map[string]interface{}) error {
	instanceValue := reflect.ValueOf(instance).Elem()

	for key, value := range attributes {
		if err := f.setFieldValue(instanceValue, key, value); err != nil {
			return fmt.Errorf("failed to set field %s: %w", key, err)
		}
	}

	return nil
}

// setFieldValue sets a field value on a struct
func (f *BaseFactory) setFieldValue(instanceValue reflect.Value, fieldName string, value interface{}) error {
	field := instanceValue.FieldByName(fieldName)
	if !field.IsValid() {
		// Try to find field in embedded structs
		for i := 0; i < instanceValue.NumField(); i++ {
			structField := instanceValue.Type().Field(i)
			if structField.Anonymous {
				embeddedField := instanceValue.Field(i)
				if embeddedField.Kind() == reflect.Struct {
					if err := f.setFieldValue(embeddedField, fieldName, value); err == nil {
						return nil
					}
				}
			}
		}
		return fmt.Errorf("field %s not found", fieldName)
	}

	if !field.CanSet() {
		return fmt.Errorf("field %s cannot be set", fieldName)
	}

	// Convert value to appropriate type
	fieldType := field.Type()
	convertedValue, err := f.convertValue(value, fieldType)
	if err != nil {
		return fmt.Errorf("failed to convert value for field %s: %w", fieldName, err)
	}

	field.Set(convertedValue)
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

	// Handle string conversions
	if valueType.Kind() == reflect.String {
		stringValue := value.(string)
		switch targetType.Kind() {
		case reflect.String:
			return reflect.ValueOf(stringValue), nil
		}
	}

	// Handle time.Time conversions
	if targetType == reflect.TypeOf(time.Time{}) {
		switch v := value.(type) {
		case time.Time:
			return reflect.ValueOf(v), nil
		case string:
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				return reflect.ValueOf(t), nil
			}
		}
	}

	// Handle pointer to time.Time
	if targetType == reflect.TypeOf((*time.Time)(nil)) {
		switch v := value.(type) {
		case time.Time:
			return reflect.ValueOf(&v), nil
		case *time.Time:
			return reflect.ValueOf(v), nil
		case string:
			if t, err := time.Parse(time.RFC3339, v); err == nil {
				return reflect.ValueOf(&t), nil
			}
		}
	}

	return reflect.Zero(targetType), fmt.Errorf("cannot convert %v to %v", valueType, targetType)
}

// setRelationship sets a relationship on a model instance
func (f *BaseFactory) setRelationship(instance interface{}, relationship string, related interface{}) error {
	instanceValue := reflect.ValueOf(instance).Elem()

	// Try to find the relationship field
	field := instanceValue.FieldByName(relationship)
	if !field.IsValid() {
		// Try to find field with "ID" suffix for foreign key
		field = instanceValue.FieldByName(relationship + "ID")
		if !field.IsValid() {
			return fmt.Errorf("relationship field %s not found", relationship)
		}

		// Extract ID from related model
		relatedValue := reflect.ValueOf(related)
		if relatedValue.Kind() == reflect.Ptr {
			relatedValue = relatedValue.Elem()
		}

		idField := relatedValue.FieldByName("ID")
		if !idField.IsValid() {
			return fmt.Errorf("ID field not found in related model")
		}

		field.Set(idField)
		return nil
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

// clone creates a copy of the factory
func (f *BaseFactory) clone() *BaseFactory {
	newFactory := &BaseFactory{
		count:            f.count,
		states:           make([]string, len(f.states)),
		sequences:        make([]func(int) map[string]interface{}, len(f.sequences)),
		relationships:    make(map[string]Factory),
		hasRelationships: make(map[string]hasRelationship),
		modelType:        f.modelType,
		definition:       f.definition,
		stateMap:         f.stateMap,
		afterMaking:      make([]func(interface{}) error, len(f.afterMaking)),
		afterCreating:    make([]func(interface{}) error, len(f.afterCreating)),
		db:               f.db,
	}

	copy(newFactory.states, f.states)
	copy(newFactory.sequences, f.sequences)
	copy(newFactory.afterMaking, f.afterMaking)
	copy(newFactory.afterCreating, f.afterCreating)

	for k, v := range f.relationships {
		newFactory.relationships[k] = v
	}

	for k, v := range f.hasRelationships {
		newFactory.hasRelationships[k] = v
	}

	return newFactory
}

// FactoryManager manages all factories
type FactoryManager struct {
	factories map[string]Factory
	db        *gorm.DB
	mutex     sync.RWMutex
}

// NewFactoryManager creates a new factory manager
func NewFactoryManager() *FactoryManager {
	return &FactoryManager{
		factories: make(map[string]Factory),
	}
}

// SetDB sets the database connection for all factories
func (m *FactoryManager) SetDB(db *gorm.DB) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.db = db
	for _, factory := range m.factories {
		if baseFactory, ok := factory.(*BaseFactory); ok {
			baseFactory.SetDB(db)
		}
	}
}

// Register registers a factory
func (m *FactoryManager) Register(name string, factory Factory) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	m.factories[name] = factory

	// Set DB connection if available
	if m.db != nil {
		if baseFactory, ok := factory.(*BaseFactory); ok {
			baseFactory.SetDB(m.db)
		}
	}
}

// Get gets a factory by name
func (m *FactoryManager) Get(name string) (Factory, bool) {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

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

// Raw returns raw attributes using a named factory
func (m *FactoryManager) Raw(name string, attributes ...map[string]interface{}) (interface{}, error) {
	factory, exists := m.Get(name)
	if !exists {
		return nil, fmt.Errorf("factory %s not found", name)
	}

	return factory.Raw(attributes...)
}

// GetAll returns all registered factories
func (m *FactoryManager) GetAll() map[string]Factory {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	result := make(map[string]Factory)
	for name, factory := range m.factories {
		result[name] = factory
	}
	return result
}

// Global factory manager instance
var globalManager = NewFactoryManager()

// SetGlobalDB sets the database connection for the global factory manager
func SetGlobalDB(db *gorm.DB) {
	globalManager.SetDB(db)
}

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

// Raw returns raw attributes using a named factory globally
func Raw(name string, attributes ...map[string]interface{}) (interface{}, error) {
	return globalManager.Raw(name, attributes...)
}

// Helper functions for common data generation

// Sequence generates a sequence-based value
func Sequence(callback func(int) interface{}) func() interface{} {
	var counter int
	return func() interface{} {
		counter++
		return callback(counter)
	}
}

// LazyValue creates a lazy-evaluated value
func LazyValue(callback func() interface{}) func() interface{} {
	return callback
}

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

// FakeULID generates a fake ULID
func FakeULID() string {
	return ulid.Make().String()
}

// FakeText generates fake text of specified length
func FakeText(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 "
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().Nanosecond()%len(charset)]
	}
	return string(b)
}

// FakeNumber generates a fake number between min and max
func FakeNumber(min, max int) int {
	return min + (time.Now().Nanosecond() % (max - min + 1))
}

// FakeBoolean generates a random boolean
func FakeBoolean() bool {
	return time.Now().Nanosecond()%2 == 0
}
