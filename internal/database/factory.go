package database

import (
	"fmt"
	"log"
	"math/rand"
	"reflect"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// Factory represents a model factory
type Factory struct {
	model         interface{}
	modelType     reflect.Type
	attributes    map[string]interface{}
	states        map[string]map[string]interface{}
	afterMaking   []func(interface{})
	afterCreating []func(interface{})
	count         int
	db            *gorm.DB
	stateManager  *FactoryStateManager
}

// FactoryDefinition represents a factory definition function
type FactoryDefinition func() map[string]interface{}

// FactoryRegistry manages all registered factories
type FactoryRegistry struct {
	factories map[string]FactoryDefinition
}

// NewFactoryRegistry creates a new factory registry
func NewFactoryRegistry() *FactoryRegistry {
	return &FactoryRegistry{
		factories: make(map[string]FactoryDefinition),
	}
}

// Register registers a factory definition
func (r *FactoryRegistry) Register(name string, definition FactoryDefinition) {
	r.factories[name] = definition
}

// Get returns a factory definition
func (r *FactoryRegistry) Get(name string) (FactoryDefinition, bool) {
	definition, exists := r.factories[name]
	return definition, exists
}

// NewFactory creates a new factory instance
func NewFactory(model interface{}, db *gorm.DB) *Factory {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	return &Factory{
		model:         model,
		modelType:     modelType,
		attributes:    make(map[string]interface{}),
		states:        make(map[string]map[string]interface{}),
		afterMaking:   []func(interface{}){},
		afterCreating: []func(interface{}){},
		count:         1,
		db:            db,
		stateManager:  nil, // Will be set by factory manager
	}
}

// NewFactoryWithStateManager creates a new factory instance with state manager
func NewFactoryWithStateManager(model interface{}, db *gorm.DB, stateManager *FactoryStateManager) *Factory {
	factory := NewFactory(model, db)
	factory.stateManager = stateManager
	return factory
}

// SetStateManager sets the state manager for the factory
func (f *Factory) SetStateManager(stateManager *FactoryStateManager) *Factory {
	f.stateManager = stateManager
	return f
}

// Define sets the factory definition
func (f *Factory) Define(definition FactoryDefinition) *Factory {
	f.attributes = definition()
	return f
}

// State adds a state to the factory
func (f *Factory) State(name string, attributes map[string]interface{}) *Factory {
	f.states[name] = attributes
	return f
}

// With sets attributes for the factory
func (f *Factory) With(attributes map[string]interface{}) *Factory {
	for key, value := range attributes {
		f.attributes[key] = value
	}
	return f
}

// Count sets the number of models to create
func (f *Factory) Count(count int) *Factory {
	f.count = count
	return f
}

// Times is an alias for Count
func (f *Factory) Times(count int) *Factory {
	return f.Count(count)
}

// AsState applies a state to the factory
func (f *Factory) AsState(stateName string) *Factory {
	if state, exists := f.states[stateName]; exists {
		return f.With(state)
	}
	return f
}

// AfterMaking adds a callback to run after making a model
func (f *Factory) AfterMaking(callback func(interface{})) *Factory {
	f.afterMaking = append(f.afterMaking, callback)
	return f
}

// AfterCreating adds a callback to run after creating a model
func (f *Factory) AfterCreating(callback func(interface{})) *Factory {
	f.afterCreating = append(f.afterCreating, callback)
	return f
}

// Make creates model instances without saving to database
func (f *Factory) Make() (interface{}, error) {
	if f.count == 1 {
		return f.makeOne()
	}
	return f.makeMany()
}

// Create creates model instances and saves to database
func (f *Factory) Create() (interface{}, error) {
	if f.count == 1 {
		return f.createOne()
	}
	return f.createMany()
}

// makeOne creates a single model instance
func (f *Factory) makeOne() (interface{}, error) {
	instance := f.newInstance()

	// Apply attributes
	if err := f.applyAttributes(instance); err != nil {
		return nil, err
	}

	// Run after making callbacks
	for _, callback := range f.afterMaking {
		callback(instance)
	}

	return instance, nil
}

// makeMany creates multiple model instances
func (f *Factory) makeMany() (interface{}, error) {
	instanceType := reflect.SliceOf(reflect.TypeOf(f.model))
	instances := reflect.MakeSlice(instanceType, 0, f.count)

	for i := 0; i < f.count; i++ {
		instance, err := f.makeOne()
		if err != nil {
			return nil, err
		}
		instances = reflect.Append(instances, reflect.ValueOf(instance))
	}

	return instances.Interface(), nil
}

// createOne creates and saves a single model instance
func (f *Factory) createOne() (interface{}, error) {
	instance, err := f.makeOne()
	if err != nil {
		return nil, err
	}

	// Save to database
	if err := f.db.Create(instance).Error; err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}

	// Run after creating callbacks
	for _, callback := range f.afterCreating {
		callback(instance)
	}

	return instance, nil
}

// createMany creates and saves multiple model instances
func (f *Factory) createMany() (interface{}, error) {
	instanceType := reflect.SliceOf(reflect.TypeOf(f.model))
	instances := reflect.MakeSlice(instanceType, 0, f.count)

	for i := 0; i < f.count; i++ {
		instance, err := f.createOne()
		if err != nil {
			return nil, err
		}
		instances = reflect.Append(instances, reflect.ValueOf(instance))
	}

	return instances.Interface(), nil
}

// newInstance creates a new instance of the model
func (f *Factory) newInstance() interface{} {
	return reflect.New(f.modelType).Interface()
}

// applyAttributes applies factory attributes to a model instance
func (f *Factory) applyAttributes(instance interface{}) error {
	instanceValue := reflect.ValueOf(instance).Elem()

	for fieldName, value := range f.attributes {
		if err := f.setFieldValue(instanceValue, fieldName, value); err != nil {
			return err
		}
	}

	return nil
}

// setFieldValue sets a field value on a struct
func (f *Factory) setFieldValue(structValue reflect.Value, fieldName string, value interface{}) error {
	field := structValue.FieldByName(fieldName)
	if !field.IsValid() {
		return fmt.Errorf("field %s not found", fieldName)
	}

	if !field.CanSet() {
		return fmt.Errorf("field %s cannot be set", fieldName)
	}

	// Handle function values (lazy evaluation)
	if fn, ok := value.(func() interface{}); ok {
		value = fn()
	}

	// Convert value to field type
	fieldValue := reflect.ValueOf(value)
	if fieldValue.Type().ConvertibleTo(field.Type()) {
		field.Set(fieldValue.Convert(field.Type()))
	} else {
		field.Set(fieldValue)
	}

	return nil
}

// Faker provides fake data generation
type Faker struct {
	rand *rand.Rand
}

// NewFaker creates a new faker instance
func NewFaker() *Faker {
	return &Faker{
		rand: rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Name generates a fake name
func (f *Faker) Name() string {
	firstNames := []string{"John", "Jane", "Bob", "Alice", "Charlie", "Diana", "Eve", "Frank", "Grace", "Henry"}
	lastNames := []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez"}

	firstName := firstNames[f.rand.Intn(len(firstNames))]
	lastName := lastNames[f.rand.Intn(len(lastNames))]

	return fmt.Sprintf("%s %s", firstName, lastName)
}

// Email generates a fake email
func (f *Faker) Email() string {
	domains := []string{"example.com", "test.com", "sample.org", "demo.net"}
	username := f.Username()
	domain := domains[f.rand.Intn(len(domains))]

	return fmt.Sprintf("%s@%s", username, domain)
}

// Username generates a fake username
func (f *Faker) Username() string {
	adjectives := []string{"happy", "clever", "brave", "kind", "smart", "cool", "nice", "good", "great", "awesome"}
	nouns := []string{"user", "person", "player", "member", "guest", "visitor", "friend", "buddy", "pal", "mate"}

	adjective := adjectives[f.rand.Intn(len(adjectives))]
	noun := nouns[f.rand.Intn(len(nouns))]
	number := f.rand.Intn(1000)

	return fmt.Sprintf("%s%s%d", adjective, noun, number)
}

// Password generates a fake password
func (f *Faker) Password() string {
	chars := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	length := 8 + f.rand.Intn(8) // 8-15 characters

	password := make([]byte, length)
	for i := range password {
		password[i] = chars[f.rand.Intn(len(chars))]
	}

	return string(password)
}

// Text generates fake text
func (f *Faker) Text(maxLength int) string {
	words := []string{"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit", "sed", "do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore", "magna", "aliqua"}

	var text string
	for len(text) < maxLength {
		word := words[f.rand.Intn(len(words))]
		if len(text)+len(word)+1 <= maxLength {
			if text != "" {
				text += " "
			}
			text += word
		} else {
			break
		}
	}

	return text
}

// Sentence generates a fake sentence
func (f *Faker) Sentence() string {
	return f.Text(50) + "."
}

// Paragraph generates a fake paragraph
func (f *Faker) Paragraph() string {
	sentences := 3 + f.rand.Intn(3) // 3-5 sentences
	var paragraph string

	for i := 0; i < sentences; i++ {
		if i > 0 {
			paragraph += " "
		}
		paragraph += f.Sentence()
	}

	return paragraph
}

// Number generates a random number
func (f *Faker) Number(min, max int) int {
	return min + f.rand.Intn(max-min+1)
}

// Float generates a random float
func (f *Faker) Float(min, max float64) float64 {
	return min + f.rand.Float64()*(max-min)
}

// Boolean generates a random boolean
func (f *Faker) Boolean() bool {
	return f.rand.Intn(2) == 1
}

// Date generates a random date
func (f *Faker) Date() time.Time {
	min := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC).Unix()
	max := time.Now().Unix()
	delta := max - min

	sec := f.rand.Int63n(delta) + min
	return time.Unix(sec, 0)
}

// DateTime generates a random datetime
func (f *Faker) DateTime() time.Time {
	return f.Date().Add(time.Duration(f.rand.Intn(24)) * time.Hour)
}

// ULID generates a random ULID
func (f *Faker) ULID() string {
	return ulid.Make().String()
}

// UUID generates a random UUID (simplified)
func (f *Faker) UUID() string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		f.rand.Uint32(),
		f.rand.Uint32()&0xffff,
		f.rand.Uint32()&0xffff,
		f.rand.Uint32()&0xffff,
		f.rand.Uint64()&0xffffffffffff,
	)
}

// Address generates a fake address
func (f *Faker) Address() string {
	streets := []string{"Main St", "Oak Ave", "Pine Rd", "Elm St", "Maple Ave", "Cedar Ln", "Park Ave", "First St", "Second St", "Third St"}
	number := f.Number(1, 9999)
	street := streets[f.rand.Intn(len(streets))]

	return fmt.Sprintf("%d %s", number, street)
}

// City generates a fake city
func (f *Faker) City() string {
	cities := []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix", "Philadelphia", "San Antonio", "San Diego", "Dallas", "San Jose"}
	return cities[f.rand.Intn(len(cities))]
}

// State generates a fake state
func (f *Faker) State() string {
	states := []string{"California", "Texas", "Florida", "New York", "Pennsylvania", "Illinois", "Ohio", "Georgia", "North Carolina", "Michigan"}
	return states[f.rand.Intn(len(states))]
}

// Country generates a fake country
func (f *Faker) Country() string {
	countries := []string{"United States", "Canada", "United Kingdom", "Germany", "France", "Italy", "Spain", "Australia", "Japan", "Brazil"}
	return countries[f.rand.Intn(len(countries))]
}

// PhoneNumber generates a fake phone number
func (f *Faker) PhoneNumber() string {
	return fmt.Sprintf("(%03d) %03d-%04d", f.Number(100, 999), f.Number(100, 999), f.Number(1000, 9999))
}

// CompanyName generates a fake company name
func (f *Faker) CompanyName() string {
	prefixes := []string{"Tech", "Global", "Advanced", "Digital", "Smart", "Modern", "Future", "Next", "Pro", "Elite"}
	suffixes := []string{"Solutions", "Systems", "Corp", "Inc", "LLC", "Ltd", "Group", "Associates", "Partners", "Enterprises"}

	prefix := prefixes[f.rand.Intn(len(prefixes))]
	suffix := suffixes[f.rand.Intn(len(suffixes))]

	return fmt.Sprintf("%s %s", prefix, suffix)
}

// URL generates a fake URL
func (f *Faker) URL() string {
	protocols := []string{"http", "https"}
	domains := []string{"example.com", "test.org", "sample.net", "demo.io"}

	protocol := protocols[f.rand.Intn(len(protocols))]
	domain := domains[f.rand.Intn(len(domains))]

	return fmt.Sprintf("%s://%s", protocol, domain)
}

// Global faker instance
var GlobalFaker = NewFaker()

// Convenience functions using global faker
func FakeName() string                   { return GlobalFaker.Name() }
func FakeEmail() string                  { return GlobalFaker.Email() }
func FakeUsername() string               { return GlobalFaker.Username() }
func FakePassword() string               { return GlobalFaker.Password() }
func FakeText(maxLength int) string      { return GlobalFaker.Text(maxLength) }
func FakeSentence() string               { return GlobalFaker.Sentence() }
func FakeParagraph() string              { return GlobalFaker.Paragraph() }
func FakeNumber(min, max int) int        { return GlobalFaker.Number(min, max) }
func FakeFloat(min, max float64) float64 { return GlobalFaker.Float(min, max) }
func FakeBoolean() bool                  { return GlobalFaker.Boolean() }
func FakeDate() time.Time                { return GlobalFaker.Date() }
func FakeDateTime() time.Time            { return GlobalFaker.DateTime() }
func FakeULID() string                   { return GlobalFaker.ULID() }
func FakeUUID() string                   { return GlobalFaker.UUID() }
func FakeAddress() string                { return GlobalFaker.Address() }
func FakeCity() string                   { return GlobalFaker.City() }
func FakeState() string                  { return GlobalFaker.State() }
func FakeCountry() string                { return GlobalFaker.Country() }
func FakePhoneNumber() string            { return GlobalFaker.PhoneNumber() }
func FakeCompanyName() string            { return GlobalFaker.CompanyName() }
func FakeURL() string                    { return GlobalFaker.URL() }

// Sequence generates sequential values
type Sequence struct {
	current int
	step    int
}

// NewSequence creates a new sequence
func NewSequence(start, step int) *Sequence {
	return &Sequence{
		current: start,
		step:    step,
	}
}

// Next returns the next value in the sequence
func (s *Sequence) Next() int {
	value := s.current
	s.current += s.step
	return value
}

// NextString returns the next value as a string
func (s *Sequence) NextString() string {
	return fmt.Sprintf("%d", s.Next())
}

// NextWithPrefix returns the next value with a prefix
func (s *Sequence) NextWithPrefix(prefix string) string {
	return fmt.Sprintf("%s%d", prefix, s.Next())
}

// Global sequences
var (
	UserSequence    = NewSequence(1, 1)
	ProductSequence = NewSequence(1, 1)
	OrderSequence   = NewSequence(1000, 1)
)

// Factory helper functions
func FactoryFunc(fn func() interface{}) func() interface{} {
	return fn
}

func LazyFunc(fn func() interface{}) func() interface{} {
	return fn
}

// RelatedFactory creates a related model using a factory
func RelatedFactory(factoryName string, registry *FactoryRegistry) func() interface{} {
	return func() interface{} {
		if definition, exists := registry.Get(factoryName); exists {
			// Laravel-style related model creation
			// Create the related model
			attributes := definition()

			// Get the factory for this model type
			factory, err := registry.GetFactory(factoryName)
			if err != nil || factory == nil {
				// Fallback to creating the model without factory
				return createModelFromAttributes(attributes)
			}

			// Create the model using the factory
			model, err := factory.makeModel(attributes)
			if err != nil {
				// Log the error but don't fail
				log.Printf("Failed to create related model %s: %v", factoryName, err)
				return nil
			}

			// Save the model to the database if it implements the right interface
			if persistable, ok := model.(interface{ Save() error }); ok {
				if err := persistable.Save(); err != nil {
					log.Printf("Failed to save related model %s: %v", factoryName, err)
				}
			} else if factory.db != nil {
				// Try to save using the factory's DB connection
				if err := factory.db.Create(model).Error; err != nil {
					log.Printf("Failed to save related model %s: %v", factoryName, err)
				}
			}

			return model
		}
		return nil
	}
}

// createModelFromAttributes creates a model instance from attributes map
func createModelFromAttributes(attributes map[string]interface{}) interface{} {
	// Try to determine model type from attributes
	var modelType string
	if mt, ok := attributes["__model_type"]; ok {
		if mtStr, ok := mt.(string); ok {
			modelType = mtStr
		}
	}

	// Create a new instance of the model
	var model interface{}

	switch modelType {
	case "user":
		model = &User{} // Replace with your actual model types
	case "product":
		model = &Product{}
	case "order":
		model = &Order{}
	default:
		// Create a generic model as map
		return attributes
	}

	// Apply attributes to the model
	modelValue := reflect.ValueOf(model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	// Set fields from attributes
	for key, value := range attributes {
		if key == "__model_type" {
			continue
		}

		field := modelValue.FieldByName(key)
		if field.IsValid() && field.CanSet() {
			valueVal := reflect.ValueOf(value)
			if valueVal.Type().AssignableTo(field.Type()) {
				field.Set(valueVal)
			} else if valueVal.Type().ConvertibleTo(field.Type()) {
				field.Set(valueVal.Convert(field.Type()))
			}
		}
	}

	return model
}

// User represents a user model (placeholder)
type User struct {
	ID    string
	Name  string
	Email string
}

// Product represents a product model (placeholder)
type Product struct {
	ID    string
	Name  string
	Price float64
}

// Order represents an order model (placeholder)
type Order struct {
	ID        string
	UserID    string
	Total     float64
	CreatedAt time.Time
}

// Add GetFactory method to FactoryRegistry
func (r *FactoryRegistry) GetFactory(name string) (*Factory, error) {
	// This is a simplified implementation - in a real app,
	// you would have a registry of factories
	return nil, fmt.Errorf("factory not found: %s", name)
}

// HasManyFactory creates multiple related models
func HasManyFactory(factoryName string, count int, registry *FactoryRegistry) func() interface{} {
	return func() interface{} {
		var results []interface{}
		for i := 0; i < count; i++ {
			if definition, exists := registry.Get(factoryName); exists {
				results = append(results, definition())
			}
		}
		return results
	}
}

// generateAttributes generates attributes for a model
func (f *Factory) generateAttributes() map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range f.attributes {
		result[key] = value
	}
	return result
}

// createModel creates a model with attributes
func (f *Factory) createModel(attributes map[string]interface{}) (interface{}, error) {
	instance := f.newInstance()

	// Apply attributes
	if err := f.applyAttributesMap(instance, attributes); err != nil {
		return nil, err
	}

	// Save to database
	if err := f.db.Create(instance).Error; err != nil {
		return nil, fmt.Errorf("failed to create model: %w", err)
	}

	// Run after creating callbacks
	for _, callback := range f.afterCreating {
		callback(instance)
	}

	return instance, nil
}

// makeModel creates a model without persisting to database
func (f *Factory) makeModel(attributes map[string]interface{}) (interface{}, error) {
	instance := f.newInstance()

	// Apply attributes
	if err := f.applyAttributesMap(instance, attributes); err != nil {
		return nil, err
	}

	// Run after making callbacks
	for _, callback := range f.afterMaking {
		callback(instance)
	}

	return instance, nil
}

// applyAttributesMap applies a map of attributes to an instance
func (f *Factory) applyAttributesMap(instance interface{}, attributes map[string]interface{}) error {
	structValue := reflect.ValueOf(instance)
	if structValue.Kind() == reflect.Ptr {
		structValue = structValue.Elem()
	}

	for fieldName, value := range attributes {
		if err := f.setFieldValue(structValue, fieldName, value); err != nil {
			return err
		}
	}

	return nil
}
