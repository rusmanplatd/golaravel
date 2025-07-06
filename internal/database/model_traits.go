package database

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"gorm.io/gorm"
)

// EloquentModel provides Laravel-like Eloquent model functionality
type EloquentModel struct {
	db *gorm.DB
}

// SetDB sets the database connection for the model
func (e *EloquentModel) SetDB(db *gorm.DB) {
	e.db = db
}

// GetDB returns the database connection
func (e *EloquentModel) GetDB() *gorm.DB {
	return e.db
}

// NewQuery creates a new query builder for the model
func (e *EloquentModel) NewQuery(model interface{}) *QueryBuilder {
	return NewQueryBuilder(e.db, model)
}

// Query creates a new query builder (alias for NewQuery)
func (e *EloquentModel) Query(model interface{}) *QueryBuilder {
	return e.NewQuery(model)
}

// Scope applies a query scope
func (e *EloquentModel) Scope(model interface{}, scope func(*QueryBuilder) *QueryBuilder) *QueryBuilder {
	return scope(e.NewQuery(model))
}

// ScopeInterface defines the interface for model scopes
type ScopeInterface interface {
	Apply(*QueryBuilder) *QueryBuilder
}

// GlobalScope defines a global scope that applies to all queries
type GlobalScope interface {
	ScopeInterface
	Name() string
}

// SoftDeleteScope implements soft delete functionality
type SoftDeleteScope struct{}

// Apply applies the soft delete scope
func (s *SoftDeleteScope) Apply(query *QueryBuilder) *QueryBuilder {
	return query.WhereNull("deleted_at")
}

// Name returns the scope name
func (s *SoftDeleteScope) Name() string {
	return "soft_delete"
}

// RelationshipType represents the type of relationship
type RelationshipType string

const (
	BelongsTo   RelationshipType = "belongs_to"
	HasOne      RelationshipType = "has_one"
	HasMany     RelationshipType = "has_many"
	ManyToMany  RelationshipType = "many_to_many"
	MorphTo     RelationshipType = "morph_to"
	MorphOne    RelationshipType = "morph_one"
	MorphMany   RelationshipType = "morph_many"
	MorphToMany RelationshipType = "morph_to_many"
)

// Relationship represents a model relationship
type Relationship struct {
	Type         RelationshipType
	RelatedModel interface{}
	ForeignKey   string
	LocalKey     string
	PivotTable   string
	PivotFields  []string
	MorphType    string
	MorphID      string
	Through      interface{}
	Constraints  func(*QueryBuilder) *QueryBuilder
}

// RelationshipManager manages model relationships
type RelationshipManager struct {
	relationships map[string]*Relationship
	model         interface{}
	db            *gorm.DB
	builder       *RelationshipBuilder
	loader        *RelationshipLoader
	attacher      *RelationshipAttacher
}

// NewRelationshipManager creates a new relationship manager
func NewRelationshipManager(model interface{}, db *gorm.DB) *RelationshipManager {
	return &RelationshipManager{
		relationships: make(map[string]*Relationship),
		model:         model,
		db:            db,
		builder:       NewRelationshipBuilder(db, model),
		loader:        NewRelationshipLoader(db, model),
		attacher:      NewRelationshipAttacher(db, model),
	}
}

// BelongsTo defines a belongs-to relationship
func (rm *RelationshipManager) BelongsTo(name string, relatedModel interface{}, foreignKey ...string) *RelationshipBuilder {
	builder := rm.builder.BelongsTo(relatedModel, foreignKey...)
	rm.relationships[name] = builder.Build()
	return builder
}

// HasOne defines a has-one relationship
func (rm *RelationshipManager) HasOne(name string, relatedModel interface{}, foreignKey ...string) *RelationshipBuilder {
	builder := rm.builder.HasOne(relatedModel, foreignKey...)
	rm.relationships[name] = builder.Build()
	return builder
}

// HasMany defines a has-many relationship
func (rm *RelationshipManager) HasMany(name string, relatedModel interface{}, foreignKey ...string) *RelationshipBuilder {
	builder := rm.builder.HasMany(relatedModel, foreignKey...)
	rm.relationships[name] = builder.Build()
	return builder
}

// BelongsToMany defines a many-to-many relationship
func (rm *RelationshipManager) BelongsToMany(name string, relatedModel interface{}, pivotTable string, foreignKey, relatedKey string) *RelationshipBuilder {
	builder := rm.builder.BelongsToMany(relatedModel, pivotTable, foreignKey, relatedKey)
	rm.relationships[name] = builder.Build()
	return builder
}

// MorphTo defines a polymorphic belongs-to relationship
func (rm *RelationshipManager) MorphTo(name string, morphType, morphID string) *RelationshipBuilder {
	builder := rm.builder.MorphTo(morphType, morphID)
	rm.relationships[name] = builder.Build()
	return builder
}

// MorphOne defines a polymorphic has-one relationship
func (rm *RelationshipManager) MorphOne(name string, relatedModel interface{}, morphType, morphID string) *RelationshipBuilder {
	builder := rm.builder.MorphOne(relatedModel, morphType, morphID)
	rm.relationships[name] = builder.Build()
	return builder
}

// MorphMany defines a polymorphic has-many relationship
func (rm *RelationshipManager) MorphMany(name string, relatedModel interface{}, morphType, morphID string) *RelationshipBuilder {
	builder := rm.builder.MorphMany(relatedModel, morphType, morphID)
	rm.relationships[name] = builder.Build()
	return builder
}

// HasManyThrough defines a has-many-through relationship
func (rm *RelationshipManager) HasManyThrough(name string, relatedModel, throughModel interface{}, firstKey, secondKey string) *RelationshipBuilder {
	builder := rm.builder.HasManyThrough(relatedModel, throughModel, firstKey, secondKey)
	rm.relationships[name] = builder.Build()
	return builder
}

// GetRelationship returns a relationship by name
func (rm *RelationshipManager) GetRelationship(name string) (*Relationship, bool) {
	rel, exists := rm.relationships[name]
	return rel, exists
}

// LoadRelation loads a relationship for the model
func (rm *RelationshipManager) LoadRelation(name string, dest interface{}) error {
	rel, exists := rm.GetRelationship(name)
	if !exists {
		return fmt.Errorf("relationship %s not found", name)
	}

	return rm.loader.Load(name, rel, dest)
}

// LoadRelations loads multiple relationships for the model
func (rm *RelationshipManager) LoadRelations(relations map[string]interface{}) error {
	relationshipMap := make(map[string]*Relationship)
	for name := range relations {
		rel, exists := rm.GetRelationship(name)
		if !exists {
			return fmt.Errorf("relationship %s not found", name)
		}
		relationshipMap[name] = rel
	}

	return rm.loader.LoadMany(relationshipMap, relations)
}

// Attach attaches a model to a many-to-many relationship
func (rm *RelationshipManager) Attach(relationName string, relatedID interface{}, pivotData ...map[string]interface{}) error {
	rel, exists := rm.GetRelationship(relationName)
	if !exists {
		return fmt.Errorf("relationship %s not found", relationName)
	}

	return rm.attacher.Attach(rel, relatedID, pivotData...)
}

// Detach detaches a model from a many-to-many relationship
func (rm *RelationshipManager) Detach(relationName string, relatedIDs ...interface{}) error {
	rel, exists := rm.GetRelationship(relationName)
	if !exists {
		return fmt.Errorf("relationship %s not found", relationName)
	}

	return rm.attacher.Detach(rel, relatedIDs...)
}

// Sync synchronizes a many-to-many relationship
func (rm *RelationshipManager) Sync(relationName string, relatedIDs []interface{}, pivotData ...map[string]interface{}) error {
	rel, exists := rm.GetRelationship(relationName)
	if !exists {
		return fmt.Errorf("relationship %s not found", relationName)
	}

	return rm.attacher.Sync(rel, relatedIDs, pivotData...)
}

// Toggle toggles a many-to-many relationship
func (rm *RelationshipManager) Toggle(relationName string, relatedIDs []interface{}) error {
	rel, exists := rm.GetRelationship(relationName)
	if !exists {
		return fmt.Errorf("relationship %s not found", relationName)
	}

	return rm.attacher.Toggle(rel, relatedIDs)
}

// executeRelationQuery executes the relationship query
func (rm *RelationshipManager) executeRelationQuery(rel *Relationship, dest interface{}) error {
	query := NewQueryBuilder(rm.db, rel.RelatedModel)

	// Apply relationship constraints
	if rel.Constraints != nil {
		query = rel.Constraints(query)
	}

	switch rel.Type {
	case BelongsTo:
		return rm.loadBelongsTo(rel, query, dest)
	case HasOne:
		return rm.loadHasOne(rel, query, dest)
	case HasMany:
		return rm.loadHasMany(rel, query, dest)
	case ManyToMany:
		return rm.loadManyToMany(rel, query, dest)
	case MorphTo:
		return rm.loadMorphTo(rel, query, dest)
	case MorphOne:
		return rm.loadMorphOne(rel, query, dest)
	case MorphMany:
		return rm.loadMorphMany(rel, query, dest)
	default:
		return fmt.Errorf("unsupported relationship type: %s", rel.Type)
	}
}

// loadBelongsTo loads a belongs-to relationship
func (rm *RelationshipManager) loadBelongsTo(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	// Get foreign key value from current model
	modelValue := reflect.ValueOf(rm.model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	foreignKeyField := modelValue.FieldByName(rel.ForeignKey)
	if !foreignKeyField.IsValid() {
		return fmt.Errorf("foreign key field %s not found", rel.ForeignKey)
	}

	foreignKeyValue := foreignKeyField.Interface()
	return query.Where(rel.LocalKey, foreignKeyValue).First(dest)
}

// loadHasOne loads a has-one relationship
func (rm *RelationshipManager) loadHasOne(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	// Get local key value from current model
	modelValue := reflect.ValueOf(rm.model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	localKeyField := modelValue.FieldByName(rel.LocalKey)
	if !localKeyField.IsValid() {
		return fmt.Errorf("local key field %s not found", rel.LocalKey)
	}

	localKeyValue := localKeyField.Interface()
	return query.Where(rel.ForeignKey, localKeyValue).First(dest)
}

// loadHasMany loads a has-many relationship
func (rm *RelationshipManager) loadHasMany(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	// Get local key value from current model
	modelValue := reflect.ValueOf(rm.model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	localKeyField := modelValue.FieldByName(rel.LocalKey)
	if !localKeyField.IsValid() {
		return fmt.Errorf("local key field %s not found", rel.LocalKey)
	}

	localKeyValue := localKeyField.Interface()
	return query.Where(rel.ForeignKey, localKeyValue).Get(dest)
}

// loadManyToMany loads a many-to-many relationship
func (rm *RelationshipManager) loadManyToMany(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	// Get local key value from current model
	modelValue := reflect.ValueOf(rm.model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	localKeyField := modelValue.FieldByName("ID") // Assuming ID is the local key
	if !localKeyField.IsValid() {
		return fmt.Errorf("local key field ID not found")
	}

	localKeyValue := localKeyField.Interface()

	// Get the table name for the related model
	relatedModelType := reflect.TypeOf(rel.RelatedModel)
	if relatedModelType.Kind() == reflect.Ptr {
		relatedModelType = relatedModelType.Elem()
	}
	relatedTable := strings.ToLower(relatedModelType.Name()) + "s" // Simple pluralization

	// Build the many-to-many query
	return query.
		Join(rel.PivotTable, fmt.Sprintf("%s.id", relatedTable), "=", fmt.Sprintf("%s.%s", rel.PivotTable, rel.LocalKey)).
		Where(fmt.Sprintf("%s.%s", rel.PivotTable, rel.ForeignKey), localKeyValue).
		Get(dest)
}

// loadMorphTo loads a polymorphic belongs-to relationship
func (rm *RelationshipManager) loadMorphTo(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	// Get morph type and ID from current model
	modelValue := reflect.ValueOf(rm.model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	morphTypeField := modelValue.FieldByName(rel.MorphType)
	morphIDField := modelValue.FieldByName(rel.MorphID)

	if !morphTypeField.IsValid() || !morphIDField.IsValid() {
		return fmt.Errorf("morph fields not found")
	}

	morphTypeValue := morphTypeField.Interface().(string)
	morphIDValue := morphIDField.Interface()

	// This would need a registry of morph types to models
	// For now, we'll return an error as this requires more setup
	return fmt.Errorf("morph relationships require additional setup - morph type: %s, ID: %v", morphTypeValue, morphIDValue)
}

// loadMorphOne loads a polymorphic has-one relationship
func (rm *RelationshipManager) loadMorphOne(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	// Get local key value and model type
	modelValue := reflect.ValueOf(rm.model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	localKeyField := modelValue.FieldByName("ID")
	if !localKeyField.IsValid() {
		return fmt.Errorf("local key field ID not found")
	}

	localKeyValue := localKeyField.Interface()
	modelType := reflect.TypeOf(rm.model).Elem().Name()

	return query.
		Where(rel.MorphType, modelType).
		Where(rel.MorphID, localKeyValue).
		First(dest)
}

// loadMorphMany loads a polymorphic has-many relationship
func (rm *RelationshipManager) loadMorphMany(rel *Relationship, query *QueryBuilder, dest interface{}) error {
	// Get local key value and model type
	modelValue := reflect.ValueOf(rm.model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	localKeyField := modelValue.FieldByName("ID")
	if !localKeyField.IsValid() {
		return fmt.Errorf("local key field ID not found")
	}

	localKeyValue := localKeyField.Interface()
	modelType := reflect.TypeOf(rm.model).Elem().Name()

	return query.
		Where(rel.MorphType, modelType).
		Where(rel.MorphID, localKeyValue).
		Get(dest)
}

// WithPivot adds pivot fields to many-to-many relationships
func (r *Relationship) WithPivot(fields ...string) *Relationship {
	r.PivotFields = append(r.PivotFields, fields...)
	return r
}

// Where adds constraints to the relationship
func (r *Relationship) Where(callback func(*QueryBuilder) *QueryBuilder) *Relationship {
	r.Constraints = callback
	return r
}

// ScopeManager manages query scopes for models
type ScopeManager struct {
	globalScopes map[string]GlobalScope
	localScopes  map[string]func(*QueryBuilder) *QueryBuilder
}

// NewScopeManager creates a new scope manager
func NewScopeManager() *ScopeManager {
	return &ScopeManager{
		globalScopes: make(map[string]GlobalScope),
		localScopes:  make(map[string]func(*QueryBuilder) *QueryBuilder),
	}
}

// AddGlobalScope adds a global scope
func (sm *ScopeManager) AddGlobalScope(scope GlobalScope) {
	sm.globalScopes[scope.Name()] = scope
}

// RemoveGlobalScope removes a global scope
func (sm *ScopeManager) RemoveGlobalScope(name string) {
	delete(sm.globalScopes, name)
}

// AddLocalScope adds a local scope
func (sm *ScopeManager) AddLocalScope(name string, scope func(*QueryBuilder) *QueryBuilder) {
	sm.localScopes[name] = scope
}

// ApplyGlobalScopes applies all global scopes to a query
func (sm *ScopeManager) ApplyGlobalScopes(query *QueryBuilder) *QueryBuilder {
	for _, scope := range sm.globalScopes {
		query = scope.Apply(query)
	}
	return query
}

// ApplyLocalScope applies a local scope to a query
func (sm *ScopeManager) ApplyLocalScope(query *QueryBuilder, name string, args ...interface{}) *QueryBuilder {
	if scope, exists := sm.localScopes[name]; exists {
		return scope(query)
	}
	return query
}

// GetGlobalScopes returns all global scopes
func (sm *ScopeManager) GetGlobalScopes() map[string]GlobalScope {
	return sm.globalScopes
}

// GetLocalScopes returns all local scopes
func (sm *ScopeManager) GetLocalScopes() map[string]func(*QueryBuilder) *QueryBuilder {
	return sm.localScopes
}

// Common scopes

// ActiveScope filters only active records
func ActiveScope(query *QueryBuilder) *QueryBuilder {
	return query.Where("is_active", true)
}

// InactiveScope filters only inactive records
func InactiveScope(query *QueryBuilder) *QueryBuilder {
	return query.Where("is_active", false)
}

// VerifiedScope filters only verified records
func VerifiedScope(query *QueryBuilder) *QueryBuilder {
	return query.WhereNotNull("email_verified_at")
}

// UnverifiedScope filters only unverified records
func UnverifiedScope(query *QueryBuilder) *QueryBuilder {
	return query.WhereNull("email_verified_at")
}

// RecentScope filters records created in the last N days
func RecentScope(days int) func(*QueryBuilder) *QueryBuilder {
	return func(query *QueryBuilder) *QueryBuilder {
		return query.Where("created_at", ">=", time.Now().AddDate(0, 0, -days))
	}
}

// OlderThanScope filters records older than N days
func OlderThanScope(days int) func(*QueryBuilder) *QueryBuilder {
	return func(query *QueryBuilder) *QueryBuilder {
		return query.Where("created_at", "<", time.Now().AddDate(0, 0, -days))
	}
}

// SearchScope adds a search condition
func SearchScope(column, term string) func(*QueryBuilder) *QueryBuilder {
	return func(query *QueryBuilder) *QueryBuilder {
		return query.WhereLike(column, fmt.Sprintf("%%%s%%", term))
	}
}

// DateRangeScope filters records within a date range
func DateRangeScope(column string, start, end time.Time) func(*QueryBuilder) *QueryBuilder {
	return func(query *QueryBuilder) *QueryBuilder {
		return query.WhereBetween(column, []interface{}{start, end})
	}
}
