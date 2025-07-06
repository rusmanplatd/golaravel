package eloquent

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
)

// Factory represents a model factory
type Factory interface {
	Definition() map[string]interface{}
	Make(attributes ...map[string]interface{}) Model
	MakeMany(count int, attributes ...map[string]interface{}) []Model
	Create(attributes ...map[string]interface{}) Model
	CreateMany(count int, attributes ...map[string]interface{}) []Model
	State(state string, attributes map[string]interface{}) Factory
	Sequence(callback func(int) map[string]interface{}) Factory
	AfterMaking(callback func(Model)) Factory
	AfterCreating(callback func(Model)) Factory
	Count(count int) Factory
	Times(count int) Factory
	For(relation string, factory Factory) Factory
	Has(relation string, count int, factory Factory) Factory
	Raw(attributes map[string]interface{}) Factory
}

// BaseFactory provides base factory functionality
type BaseFactory struct {
	model         Model
	count         int
	states        map[string]map[string]interface{}
	sequences     []func(int) map[string]interface{}
	afterMaking   []func(Model)
	afterCreating []func(Model)
	relations     map[string]RelationFactory
	faker         *Faker
	builder       *Builder
}

// RelationFactory represents a factory for relationships
type RelationFactory struct {
	Factory Factory
	Count   int
	Type    string // "for" or "has"
}

// NewFactory creates a new factory
func NewFactory(model Model, builder *Builder) Factory {
	return &BaseFactory{
		model:         model,
		count:         1,
		states:        make(map[string]map[string]interface{}),
		sequences:     []func(int) map[string]interface{}{},
		afterMaking:   []func(Model){},
		afterCreating: []func(Model){},
		relations:     make(map[string]RelationFactory),
		faker:         NewFaker(),
		builder:       builder,
	}
}

// Definition returns the default model definition
func (f *BaseFactory) Definition() map[string]interface{} {
	// This should be overridden by specific factories
	return map[string]interface{}{
		"id":         ulid.Make().String(),
		"created_at": time.Now(),
		"updated_at": time.Now(),
	}
}

// Make creates model instances without persisting them
func (f *BaseFactory) Make(attributes ...map[string]interface{}) Model {
	if f.count == 1 {
		return f.makeInstance(0, attributes...)
	}

	// Return first instance if multiple requested
	instances := f.MakeMany(f.count, attributes...)
	if len(instances) > 0 {
		return instances[0]
	}

	return nil
}

// MakeMany creates multiple model instances without persisting them
func (f *BaseFactory) MakeMany(count int, attributes ...map[string]interface{}) []Model {
	var instances []Model

	for i := 0; i < count; i++ {
		instance := f.makeInstance(i, attributes...)
		if instance != nil {
			instances = append(instances, instance)
		}
	}

	return instances
}

// Create creates and persists a model instance
func (f *BaseFactory) Create(attributes ...map[string]interface{}) Model {
	instance := f.Make(attributes...)
	if instance == nil {
		return nil
	}

	// Persist the instance
	if err := f.builder.NewQuery().SetModel(instance).Insert([]map[string]interface{}{instance.ToArray()}); err != nil {
		return nil
	}

	// Run after creating callbacks
	for _, callback := range f.afterCreating {
		callback(instance)
	}

	return instance
}

// CreateMany creates and persists multiple model instances
func (f *BaseFactory) CreateMany(count int, attributes ...map[string]interface{}) []Model {
	var instances []Model

	for i := 0; i < count; i++ {
		instance := f.Create(attributes...)
		if instance != nil {
			instances = append(instances, instance)
		}
	}

	return instances
}

// State applies a state to the factory
func (f *BaseFactory) State(state string, attributes map[string]interface{}) Factory {
	newFactory := f.clone()
	newFactory.states[state] = attributes
	return newFactory
}

// Sequence adds a sequence to the factory
func (f *BaseFactory) Sequence(callback func(int) map[string]interface{}) Factory {
	newFactory := f.clone()
	newFactory.sequences = append(newFactory.sequences, callback)
	return newFactory
}

// AfterMaking adds a callback to run after making instances
func (f *BaseFactory) AfterMaking(callback func(Model)) Factory {
	newFactory := f.clone()
	newFactory.afterMaking = append(newFactory.afterMaking, callback)
	return newFactory
}

// AfterCreating adds a callback to run after creating instances
func (f *BaseFactory) AfterCreating(callback func(Model)) Factory {
	newFactory := f.clone()
	newFactory.afterCreating = append(newFactory.afterCreating, callback)
	return newFactory
}

// Count sets the number of instances to create
func (f *BaseFactory) Count(count int) Factory {
	newFactory := f.clone()
	newFactory.count = count
	return newFactory
}

// Times sets the number of instances to create (alias for Count)
func (f *BaseFactory) Times(count int) Factory {
	return f.Count(count)
}

// For sets up a belongs-to relationship
func (f *BaseFactory) For(relation string, factory Factory) Factory {
	newFactory := f.clone()
	newFactory.relations[relation] = RelationFactory{
		Factory: factory,
		Count:   1,
		Type:    "for",
	}
	return newFactory
}

// Has sets up a has-many relationship
func (f *BaseFactory) Has(relation string, count int, factory Factory) Factory {
	newFactory := f.clone()
	newFactory.relations[relation] = RelationFactory{
		Factory: factory,
		Count:   count,
		Type:    "has",
	}
	return newFactory
}

// Raw adds raw attributes to the factory
func (f *BaseFactory) Raw(attributes map[string]interface{}) Factory {
	newFactory := f.clone()
	// Apply raw attributes to definition
	definition := newFactory.Definition()
	for key, value := range attributes {
		definition[key] = value
	}
	return newFactory
}

// Helper methods

// makeInstance creates a single model instance
func (f *BaseFactory) makeInstance(index int, attributes ...map[string]interface{}) Model {
	// Start with definition
	data := f.Definition()

	// Apply sequences
	for _, sequence := range f.sequences {
		sequenceData := sequence(index)
		for key, value := range sequenceData {
			data[key] = value
		}
	}

	// Apply states
	for _, stateData := range f.states {
		for key, value := range stateData {
			data[key] = value
		}
	}

	// Apply provided attributes
	for _, attrs := range attributes {
		for key, value := range attrs {
			data[key] = value
		}
	}

	// Create model instance
	instance := f.model.NewInstance(data)

	// Handle relationships
	f.handleRelationships(instance)

	// Run after making callbacks
	for _, callback := range f.afterMaking {
		callback(instance)
	}

	return instance
}

// handleRelationships handles factory relationships
func (f *BaseFactory) handleRelationships(instance Model) {
	for relation, relationFactory := range f.relations {
		switch relationFactory.Type {
		case "for":
			// Create related instance and set foreign key
			related := relationFactory.Factory.Make()
			if related != nil {
				foreignKey := relation + "_id"
				instance.(*BaseModel).setAttribute(foreignKey, related.GetID())
			}
		case "has":
			// This would be handled after the parent is created
			// For now, we'll skip it in the make phase
		}
	}
}

// clone creates a copy of the factory
func (f *BaseFactory) clone() *BaseFactory {
	clone := &BaseFactory{
		model:         f.model,
		count:         f.count,
		states:        make(map[string]map[string]interface{}),
		sequences:     make([]func(int) map[string]interface{}, len(f.sequences)),
		afterMaking:   make([]func(Model), len(f.afterMaking)),
		afterCreating: make([]func(Model), len(f.afterCreating)),
		relations:     make(map[string]RelationFactory),
		faker:         f.faker,
		builder:       f.builder,
	}

	// Copy maps and slices
	for k, v := range f.states {
		clone.states[k] = v
	}
	copy(clone.sequences, f.sequences)
	copy(clone.afterMaking, f.afterMaking)
	copy(clone.afterCreating, f.afterCreating)
	for k, v := range f.relations {
		clone.relations[k] = v
	}

	return clone
}

// FactoryRegistry manages model factories
type FactoryRegistry struct {
	factories map[string]Factory
	builder   *Builder
}

// NewFactoryRegistry creates a new factory registry
func NewFactoryRegistry(builder *Builder) *FactoryRegistry {
	return &FactoryRegistry{
		factories: make(map[string]Factory),
		builder:   builder,
	}
}

// Register registers a factory for a model
func (fr *FactoryRegistry) Register(modelName string, factory Factory) {
	fr.factories[modelName] = factory
}

// Get gets a factory for a model
func (fr *FactoryRegistry) Get(modelName string) Factory {
	return fr.factories[modelName]
}

// Make creates instances using a registered factory
func (fr *FactoryRegistry) Make(modelName string, count int, attributes ...map[string]interface{}) []Model {
	factory := fr.Get(modelName)
	if factory == nil {
		return []Model{}
	}

	return factory.Count(count).MakeMany(count, attributes...)
}

// Create creates and persists instances using a registered factory
func (fr *FactoryRegistry) Create(modelName string, count int, attributes ...map[string]interface{}) []Model {
	factory := fr.Get(modelName)
	if factory == nil {
		return []Model{}
	}

	return factory.Count(count).CreateMany(count, attributes...)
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

// String generates a random string
func (f *Faker) String(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[f.rand.Intn(len(charset))]
	}
	return string(b)
}

// Name generates a random name
func (f *Faker) Name() string {
	firstNames := []string{"John", "Jane", "Bob", "Alice", "Charlie", "Diana", "Edward", "Fiona", "George", "Helen"}
	lastNames := []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez"}

	firstName := firstNames[f.rand.Intn(len(firstNames))]
	lastName := lastNames[f.rand.Intn(len(lastNames))]

	return firstName + " " + lastName
}

// Email generates a random email
func (f *Faker) Email() string {
	domains := []string{"example.com", "test.com", "demo.com", "sample.org", "fake.net"}
	username := f.String(8)
	domain := domains[f.rand.Intn(len(domains))]

	return username + "@" + domain
}

// Phone generates a random phone number
func (f *Faker) Phone() string {
	return fmt.Sprintf("(%03d) %03d-%04d",
		f.rand.Intn(900)+100,
		f.rand.Intn(900)+100,
		f.rand.Intn(9000)+1000)
}

// Address generates a random address
func (f *Faker) Address() string {
	streets := []string{"Main St", "Oak Ave", "Pine Rd", "Elm Dr", "Maple Ln", "Cedar Blvd", "Birch Way", "Ash Ct"}
	street := streets[f.rand.Intn(len(streets))]
	number := f.rand.Intn(9999) + 1

	return fmt.Sprintf("%d %s", number, street)
}

// City generates a random city name
func (f *Faker) City() string {
	cities := []string{"New York", "Los Angeles", "Chicago", "Houston", "Phoenix", "Philadelphia", "San Antonio", "San Diego", "Dallas", "San Jose"}
	return cities[f.rand.Intn(len(cities))]
}

// State generates a random state
func (f *Faker) State() string {
	states := []string{"CA", "TX", "FL", "NY", "PA", "IL", "OH", "GA", "NC", "MI"}
	return states[f.rand.Intn(len(states))]
}

// ZipCode generates a random zip code
func (f *Faker) ZipCode() string {
	return fmt.Sprintf("%05d", f.rand.Intn(100000))
}

// Company generates a random company name
func (f *Faker) Company() string {
	companies := []string{"Tech Corp", "Data Systems", "Cloud Solutions", "Digital Services", "Innovation Labs", "Smart Technologies", "Future Systems", "Advanced Solutions"}
	return companies[f.rand.Intn(len(companies))]
}

// JobTitle generates a random job title
func (f *Faker) JobTitle() string {
	titles := []string{"Software Engineer", "Product Manager", "Data Scientist", "UX Designer", "DevOps Engineer", "Marketing Manager", "Sales Representative", "Customer Success Manager"}
	return titles[f.rand.Intn(len(titles))]
}

// Text generates random text
func (f *Faker) Text(sentences int) string {
	words := []string{"lorem", "ipsum", "dolor", "sit", "amet", "consectetur", "adipiscing", "elit", "sed", "do", "eiusmod", "tempor", "incididunt", "ut", "labore", "et", "dolore", "magna", "aliqua"}

	var text []string
	for i := 0; i < sentences; i++ {
		sentenceLength := f.rand.Intn(10) + 5
		var sentence []string

		for j := 0; j < sentenceLength; j++ {
			word := words[f.rand.Intn(len(words))]
			if j == 0 {
				word = strings.Title(word)
			}
			sentence = append(sentence, word)
		}

		text = append(text, strings.Join(sentence, " ")+".")
	}

	return strings.Join(text, " ")
}

// Paragraph generates a random paragraph
func (f *Faker) Paragraph() string {
	return f.Text(f.rand.Intn(5) + 3)
}

// Sentence generates a random sentence
func (f *Faker) Sentence() string {
	return f.Text(1)
}

// Word generates a random word
func (f *Faker) Word() string {
	words := []string{"amazing", "beautiful", "creative", "dynamic", "elegant", "fantastic", "gorgeous", "incredible", "magnificent", "outstanding"}
	return words[f.rand.Intn(len(words))]
}

// Number generates a random number
func (f *Faker) Number(min, max int) int {
	return f.rand.Intn(max-min+1) + min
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

// Time generates a random time
func (f *Faker) Time() time.Time {
	hour := f.rand.Intn(24)
	minute := f.rand.Intn(60)
	second := f.rand.Intn(60)

	return time.Date(2023, 1, 1, hour, minute, second, 0, time.UTC)
}

// UUID generates a random UUID-like string
func (f *Faker) UUID() string {
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		f.rand.Uint32(),
		f.rand.Uint32()&0xffff,
		f.rand.Uint32()&0xffff,
		f.rand.Uint32()&0xffff,
		f.rand.Uint64()&0xffffffffffff)
}

// ULID generates a random ULID
func (f *Faker) ULID() string {
	return ulid.Make().String()
}

// URL generates a random URL
func (f *Faker) URL() string {
	domains := []string{"example.com", "test.com", "demo.org", "sample.net"}
	paths := []string{"users", "posts", "articles", "products", "services"}

	domain := domains[f.rand.Intn(len(domains))]
	path := paths[f.rand.Intn(len(paths))]

	return fmt.Sprintf("https://%s/%s", domain, path)
}

// ImageURL generates a random image URL
func (f *Faker) ImageURL(width, height int) string {
	return fmt.Sprintf("https://picsum.photos/%d/%d", width, height)
}

// Color generates a random hex color
func (f *Faker) Color() string {
	return fmt.Sprintf("#%06x", f.rand.Intn(0xffffff))
}

// IP generates a random IP address
func (f *Faker) IP() string {
	return fmt.Sprintf("%d.%d.%d.%d",
		f.rand.Intn(256),
		f.rand.Intn(256),
		f.rand.Intn(256),
		f.rand.Intn(256))
}

// UserAgent generates a random user agent
func (f *Faker) UserAgent() string {
	agents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36",
	}
	return agents[f.rand.Intn(len(agents))]
}

// Example factory implementations

// UserFactory creates User model instances
type UserFactory struct {
	*BaseFactory
}

// NewUserFactory creates a new user factory
func NewUserFactory(builder *Builder) *UserFactory {
	factory := &UserFactory{
		BaseFactory: NewFactory(&BaseModel{}, builder).(*BaseFactory),
	}
	return factory
}

// Definition returns the user definition
func (uf *UserFactory) Definition() map[string]interface{} {
	return map[string]interface{}{
		"id":                uf.faker.ULID(),
		"name":              uf.faker.Name(),
		"email":             uf.faker.Email(),
		"email_verified_at": uf.faker.DateTime(),
		"password":          "$2y$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi", // password
		"phone":             uf.faker.Phone(),
		"address":           uf.faker.Address(),
		"city":              uf.faker.City(),
		"state":             uf.faker.State(),
		"zip_code":          uf.faker.ZipCode(),
		"is_active":         uf.faker.Boolean(),
		"created_at":        uf.faker.Date(),
		"updated_at":        time.Now(),
	}
}

// Admin state for admin users
func (uf *UserFactory) Admin() Factory {
	return uf.State("admin", map[string]interface{}{
		"role":      "admin",
		"is_active": true,
	})
}

// Verified state for verified users
func (uf *UserFactory) Verified() Factory {
	return uf.State("verified", map[string]interface{}{
		"email_verified_at": time.Now(),
	})
}

// Unverified state for unverified users
func (uf *UserFactory) Unverified() Factory {
	return uf.State("unverified", map[string]interface{}{
		"email_verified_at": nil,
	})
}

// PostFactory creates Post model instances
type PostFactory struct {
	*BaseFactory
}

// NewPostFactory creates a new post factory
func NewPostFactory(builder *Builder) *PostFactory {
	factory := &PostFactory{
		BaseFactory: NewFactory(&BaseModel{}, builder).(*BaseFactory),
	}
	return factory
}

// Definition returns the post definition
func (pf *PostFactory) Definition() map[string]interface{} {
	return map[string]interface{}{
		"id":           pf.faker.ULID(),
		"title":        pf.faker.Sentence(),
		"slug":         strings.ToLower(strings.ReplaceAll(pf.faker.String(10), " ", "-")),
		"content":      pf.faker.Paragraph(),
		"excerpt":      pf.faker.Text(2),
		"status":       "published",
		"view_count":   pf.faker.Number(0, 1000),
		"like_count":   pf.faker.Number(0, 100),
		"share_count":  pf.faker.Number(0, 50),
		"is_featured":  pf.faker.Boolean(),
		"published_at": pf.faker.Date(),
		"created_at":   pf.faker.Date(),
		"updated_at":   time.Now(),
	}
}

// Published state for published posts
func (pf *PostFactory) Published() Factory {
	return pf.State("published", map[string]interface{}{
		"status":       "published",
		"published_at": time.Now(),
	})
}

// Draft state for draft posts
func (pf *PostFactory) Draft() Factory {
	return pf.State("draft", map[string]interface{}{
		"status":       "draft",
		"published_at": nil,
	})
}

// Featured state for featured posts
func (pf *PostFactory) Featured() Factory {
	return pf.State("featured", map[string]interface{}{
		"is_featured": true,
	})
}

// Popular state for popular posts
func (pf *PostFactory) Popular() Factory {
	return pf.State("popular", map[string]interface{}{
		"view_count":  pf.faker.Number(1000, 10000),
		"like_count":  pf.faker.Number(100, 1000),
		"share_count": pf.faker.Number(50, 500),
	})
}
