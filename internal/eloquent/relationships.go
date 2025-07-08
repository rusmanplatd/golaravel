package eloquent

import (
	"fmt"
	"reflect"
	"strings"
)

// RelationshipManager provides relationship management
type RelationshipManager struct {
	model         Model
	relationships map[string]Relation
	loaded        map[string]bool
	eagerLoads    []string
}

// NewRelationshipManager creates a new relationship manager
func NewRelationshipManager(model Model) *RelationshipManager {
	return &RelationshipManager{
		model:         model,
		relationships: make(map[string]Relation),
		loaded:        make(map[string]bool),
		eagerLoads:    make([]string, 0),
	}
}

// Register registers a relationship
func (rm *RelationshipManager) Register(name string, relation Relation) {
	rm.relationships[name] = relation
}

// Load loads a relationship
func (rm *RelationshipManager) Load(name string) (interface{}, error) {
	if rm.loaded[name] {
		return rm.model.(*BaseModel).relations[name], nil
	}

	relation, exists := rm.relationships[name]
	if !exists {
		return nil, fmt.Errorf("relationship %s not found", name)
	}

	result := relation.GetResults()
	rm.model.(*BaseModel).relations[name] = result
	rm.loaded[name] = true

	return result, nil
}

// IsLoaded checks if a relationship is loaded
func (rm *RelationshipManager) IsLoaded(name string) bool {
	return rm.loaded[name]
}

// GetEagerLoads returns the eager loads
func (rm *RelationshipManager) GetEagerLoads() []string {
	return rm.eagerLoads
}

// AddEagerLoad adds an eager load
func (rm *RelationshipManager) AddEagerLoad(name string) {
	rm.eagerLoads = append(rm.eagerLoads, name)
}

// RelationBuilder provides relationship building capabilities
type RelationBuilder struct {
	model   Model
	builder *Builder
}

// NewRelationBuilder creates a new relation builder
func NewRelationBuilder(model Model, builder *Builder) *RelationBuilder {
	return &RelationBuilder{
		model:   model,
		builder: builder,
	}
}

// HasOneThrough creates a has-one-through relationship
func (arb *RelationBuilder) HasOneThrough(related, through Model, firstKey, secondKey, localKey, secondLocalKey string) *HasOneThroughRelation {
	if firstKey == "" {
		firstKey = strings.ToLower(reflect.TypeOf(arb.model).Elem().Name()) + "_id"
	}
	if secondKey == "" {
		secondKey = strings.ToLower(reflect.TypeOf(through).Elem().Name()) + "_id"
	}
	if localKey == "" {
		localKey = arb.model.GetKeyName()
	}
	if secondLocalKey == "" {
		secondLocalKey = through.GetKeyName()
	}

	return NewHasOneThroughRelation(arb.builder, arb.model, through, firstKey, secondKey, localKey, secondLocalKey)
}

// HasManyDeep creates a deep has-many relationship
func (arb *RelationBuilder) HasManyDeep(related Model, through []Model, foreignKeys, localKeys []string) *HasManyDeepRelation {
	return NewHasManyDeepRelation(arb.builder, arb.model, related, through, foreignKeys, localKeys)
}

// BelongsToThrough creates a belongs-to-through relationship
func (arb *RelationBuilder) BelongsToThrough(related, through Model, firstKey, secondKey, localKey, secondLocalKey string) *BelongsToThroughRelation {
	return NewBelongsToThroughRelation(arb.builder, arb.model, related, through, firstKey, secondKey, localKey, secondLocalKey)
}

// HasOneThroughRelation represents a has-one-through relationship
type HasOneThroughRelation struct {
	*BaseRelation
	through        Model
	firstKey       string
	secondKey      string
	localKey       string
	secondLocalKey string
}

// NewHasOneThroughRelation creates a new has-one-through relation
func NewHasOneThroughRelation(query *Builder, parent Model, through Model, firstKey, secondKey, localKey, secondLocalKey string) *HasOneThroughRelation {
	return &HasOneThroughRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: query.model,
		},
		through:        through,
		firstKey:       firstKey,
		secondKey:      secondKey,
		localKey:       localKey,
		secondLocalKey: secondLocalKey,
	}
}

// AddConstraints adds constraints to the relation query
func (r *HasOneThroughRelation) AddConstraints() {
	r.performJoin()
	if r.parent != nil {
		r.query.Where(r.getQualifiedFirstKeyName(), "=", r.getParentKey())
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *HasOneThroughRelation) AddEagerConstraints(models []Model) {
	r.performJoin()
	keys := r.getKeys(models, r.localKey)
	r.query.WhereIn(r.getQualifiedFirstKeyName(), keys)
}

// InitRelation initializes the relation on models
func (r *HasOneThroughRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		model.(*BaseModel).relations[relation] = nil
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *HasOneThroughRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.localKey))
		if related, exists := dictionary[key]; exists && len(related) > 0 {
			model.(*BaseModel).relations[relation] = related[0]
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *HasOneThroughRelation) GetResults() interface{} {
	return r.query.First()
}

// GetForeignKeyName returns the foreign key name
func (r *HasOneThroughRelation) GetForeignKeyName() string {
	return r.firstKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *HasOneThroughRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// performJoin performs the join for the through relationship
func (r *HasOneThroughRelation) performJoin() {
	throughTable := r.through.GetTable()
	r.query.Join(throughTable, r.GetQualifiedParentKeyName(), "=", r.getQualifiedFirstKeyName())
}

// getQualifiedFirstKeyName returns the qualified first key name
func (r *HasOneThroughRelation) getQualifiedFirstKeyName() string {
	return r.through.GetTable() + "." + r.firstKey
}

// HasManyDeepRelation represents a deep has-many relationship through multiple models
type HasManyDeepRelation struct {
	*BaseRelation
	related     Model
	through     []Model
	foreignKeys []string
	localKeys   []string
}

// NewHasManyDeepRelation creates a new has-many-deep relation
func NewHasManyDeepRelation(query *Builder, parent Model, related Model, through []Model, foreignKeys, localKeys []string) *HasManyDeepRelation {
	return &HasManyDeepRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: related,
		},
		related:     related,
		through:     through,
		foreignKeys: foreignKeys,
		localKeys:   localKeys,
	}
}

// AddConstraints adds constraints to the relation query
func (r *HasManyDeepRelation) AddConstraints() {
	r.performDeepJoins()
	if r.parent != nil {
		r.addWhereConstraints()
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *HasManyDeepRelation) AddEagerConstraints(models []Model) {
	r.performDeepJoins()
	keys := r.getKeys(models, r.localKeys[0])
	r.query.WhereIn(r.getQualifiedFirstKeyName(), keys)
}

// InitRelation initializes the relation on models
func (r *HasManyDeepRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		model.(*BaseModel).relations[relation] = NewCollection([]Model{})
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *HasManyDeepRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.localKeys[0]))
		if related, exists := dictionary[key]; exists {
			model.(*BaseModel).relations[relation] = NewCollection(related)
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *HasManyDeepRelation) GetResults() interface{} {
	return r.query.Get()
}

// GetForeignKeyName returns the foreign key name
func (r *HasManyDeepRelation) GetForeignKeyName() string {
	if len(r.foreignKeys) > 0 {
		return r.foreignKeys[0]
	}
	return ""
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *HasManyDeepRelation) GetQualifiedParentKeyName() string {
	if len(r.localKeys) > 0 {
		return r.parent.GetTable() + "." + r.localKeys[0]
	}
	return ""
}

// performDeepJoins performs the deep joins for the relationship
func (r *HasManyDeepRelation) performDeepJoins() {
	for i, through := range r.through {
		if i == 0 {
			// First join: parent to first through
			r.query.Join(through.GetTable(), r.GetQualifiedParentKeyName(), "=", through.GetTable()+"."+r.foreignKeys[i])
		} else {
			// Subsequent joins: through to through
			prevThrough := r.through[i-1]
			r.query.Join(through.GetTable(), prevThrough.GetTable()+"."+r.localKeys[i], "=", through.GetTable()+"."+r.foreignKeys[i])
		}
	}

	// Final join: last through to related
	if len(r.through) > 0 {
		lastThrough := r.through[len(r.through)-1]
		lastLocalKey := r.localKeys[len(r.localKeys)-1]
		lastForeignKey := r.foreignKeys[len(r.foreignKeys)-1]
		r.query.Join(r.related.GetTable(), lastThrough.GetTable()+"."+lastLocalKey, "=", r.related.GetTable()+"."+lastForeignKey)
	}
}

// addWhereConstraints adds where constraints for the deep relationship
func (r *HasManyDeepRelation) addWhereConstraints() {
	if len(r.through) > 0 {
		firstThrough := r.through[0]
		r.query.Where(firstThrough.GetTable()+"."+r.foreignKeys[0], "=", r.getParentKey())
	}
}

// getQualifiedFirstKeyName returns the qualified first key name
func (r *HasManyDeepRelation) getQualifiedFirstKeyName() string {
	if len(r.through) > 0 && len(r.foreignKeys) > 0 {
		return r.through[0].GetTable() + "." + r.foreignKeys[0]
	}
	return ""
}

// BelongsToThroughRelation represents a belongs-to-through relationship
type BelongsToThroughRelation struct {
	*BaseRelation
	related        Model
	through        Model
	firstKey       string
	secondKey      string
	localKey       string
	secondLocalKey string
}

// NewBelongsToThroughRelation creates a new belongs-to-through relation
func NewBelongsToThroughRelation(query *Builder, parent Model, related Model, through Model, firstKey, secondKey, localKey, secondLocalKey string) *BelongsToThroughRelation {
	return &BelongsToThroughRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: related,
		},
		related:        related,
		through:        through,
		firstKey:       firstKey,
		secondKey:      secondKey,
		localKey:       localKey,
		secondLocalKey: secondLocalKey,
	}
}

// AddConstraints adds constraints to the relation query
func (r *BelongsToThroughRelation) AddConstraints() {
	r.performJoin()
	if r.parent != nil {
		r.addWhereConstraints()
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *BelongsToThroughRelation) AddEagerConstraints(models []Model) {
	r.performJoin()
	keys := r.getKeys(models, r.localKey)
	r.query.WhereIn(r.getQualifiedLocalKeyName(), keys)
}

// InitRelation initializes the relation on models
func (r *BelongsToThroughRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		model.(*BaseModel).relations[relation] = nil
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *BelongsToThroughRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.localKey))
		if related, exists := dictionary[key]; exists && len(related) > 0 {
			model.(*BaseModel).relations[relation] = related[0]
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *BelongsToThroughRelation) GetResults() interface{} {
	return r.query.First()
}

// GetForeignKeyName returns the foreign key name
func (r *BelongsToThroughRelation) GetForeignKeyName() string {
	return r.firstKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *BelongsToThroughRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// performJoin performs the join for the through relationship
func (r *BelongsToThroughRelation) performJoin() {
	throughTable := r.through.GetTable()
	relatedTable := r.related.GetTable()

	// Join parent to through
	r.query.Join(throughTable, r.GetQualifiedParentKeyName(), "=", throughTable+"."+r.firstKey)
	// Join through to related
	r.query.Join(relatedTable, throughTable+"."+r.secondLocalKey, "=", relatedTable+"."+r.secondKey)
}

// addWhereConstraints adds where constraints
func (r *BelongsToThroughRelation) addWhereConstraints() {
	r.query.Where(r.getQualifiedLocalKeyName(), "=", r.getParentKey())
}

// getQualifiedLocalKeyName returns the qualified local key name
func (r *BelongsToThroughRelation) getQualifiedLocalKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// RelationshipResolver provides advanced relationship resolution
type RelationshipResolver struct {
	model   Model
	builder *Builder
}

// NewRelationshipResolver creates a new relationship resolver
func NewRelationshipResolver(model Model, builder *Builder) *RelationshipResolver {
	return &RelationshipResolver{
		model:   model,
		builder: builder,
	}
}

// ResolveRelation resolves a relationship by name
func (rr *RelationshipResolver) ResolveRelation(name string) (Relation, error) {
	// Use reflection to find the relationship method
	modelValue := reflect.ValueOf(rr.model)
	method := modelValue.MethodByName(strings.Title(name))

	if !method.IsValid() {
		return nil, fmt.Errorf("relationship method %s not found", name)
	}

	// Call the method to get the relationship
	results := method.Call([]reflect.Value{})
	if len(results) == 0 {
		return nil, fmt.Errorf("relationship method %s returned no results", name)
	}

	relation, ok := results[0].Interface().(Relation)
	if !ok {
		return nil, fmt.Errorf("relationship method %s did not return a Relation", name)
	}

	return relation, nil
}

// LoadRelationship loads a relationship
func (rr *RelationshipResolver) LoadRelationship(name string) (interface{}, error) {
	relation, err := rr.ResolveRelation(name)
	if err != nil {
		return nil, err
	}

	return relation.GetResults(), nil
}

// RelationshipCache provides caching for relationships
type RelationshipCache struct {
	cache map[string]interface{}
	model Model
}

// NewRelationshipCache creates a new relationship cache
func NewRelationshipCache(model Model) *RelationshipCache {
	return &RelationshipCache{
		cache: make(map[string]interface{}),
		model: model,
	}
}

// Get gets a cached relationship
func (rc *RelationshipCache) Get(name string) (interface{}, bool) {
	value, exists := rc.cache[name]
	return value, exists
}

// Set sets a cached relationship
func (rc *RelationshipCache) Set(name string, value interface{}) {
	rc.cache[name] = value
}

// Has checks if a relationship is cached
func (rc *RelationshipCache) Has(name string) bool {
	_, exists := rc.cache[name]
	return exists
}

// Clear clears the cache
func (rc *RelationshipCache) Clear() {
	rc.cache = make(map[string]interface{})
}

// Remove removes a specific relationship from cache
func (rc *RelationshipCache) Remove(name string) {
	delete(rc.cache, name)
}

// Helper methods for advanced relationships

// Note: The following helper methods are already defined in relations.go
// We don't need to redefine them here as they cause conflicts

// RelationshipHelper provides utility methods for relationships
type RelationshipHelper struct{}

// NewRelationshipHelper creates a new relationship helper
func NewRelationshipHelper() *RelationshipHelper {
	return &RelationshipHelper{}
}

// GuessRelationshipName guesses the relationship name from method name
func (rh *RelationshipHelper) GuessRelationshipName(methodName string) string {
	return strings.ToLower(methodName)
}

// GuessTableName guesses the table name for a model
func (rh *RelationshipHelper) GuessTableName(model Model) string {
	return model.GetTable()
}

// GuessKeyName guesses the key name for a model
func (rh *RelationshipHelper) GuessKeyName(model Model) string {
	return model.GetKeyName()
}

// GuessOwnerKeyName guesses the owner key name for a belongs-to relationship
func (rh *RelationshipHelper) GuessOwnerKeyName(related Model) string {
	return related.GetKeyName()
}

// GuessForeignKeyName guesses the foreign key name for a relationship
func (rh *RelationshipHelper) GuessForeignKeyName(model Model) string {
	modelType := reflect.TypeOf(model).Elem()
	return strings.ToLower(modelType.Name()) + "_id"
}

// GuessPivotTableName guesses the pivot table name for a many-to-many relationship
func (rh *RelationshipHelper) GuessPivotTableName(model1, model2 Model) string {
	table1 := model1.GetTable()
	table2 := model2.GetTable()

	if table1 > table2 {
		table1, table2 = table2, table1
	}

	return table1 + "_" + table2
}

// GuessRelatedPivotKeyName guesses the related pivot key name
func (rh *RelationshipHelper) GuessRelatedPivotKeyName(related Model) string {
	return rh.GuessForeignKeyName(related)
}

// GuessParentPivotKeyName guesses the parent pivot key name
func (rh *RelationshipHelper) GuessParentPivotKeyName(parent Model) string {
	return rh.GuessForeignKeyName(parent)
}
