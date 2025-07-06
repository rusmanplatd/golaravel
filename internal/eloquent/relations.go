package eloquent

import (
	"fmt"
	"reflect"
)

// Relation represents a base relationship
type Relation interface {
	AddConstraints()
	AddEagerConstraints([]Model)
	InitRelation([]Model, string) []Model
	Match([]Model, Collection, string) []Model
	GetResults() interface{}
	GetQuery() *Builder
	GetParent() Model
	GetRelated() Model
	GetForeignKeyName() string
	GetQualifiedParentKeyName() string
}

// BaseRelation provides common functionality for all relations
type BaseRelation struct {
	query   *Builder
	parent  Model
	related Model
}

// GetQuery returns the query builder
func (r *BaseRelation) GetQuery() *Builder {
	return r.query
}

// GetParent returns the parent model
func (r *BaseRelation) GetParent() Model {
	return r.parent
}

// GetRelated returns the related model
func (r *BaseRelation) GetRelated() Model {
	return r.related
}

// HasOneRelation represents a one-to-one relationship
type HasOneRelation struct {
	*BaseRelation
	foreignKey string
	localKey   string
}

// NewHasOneRelation creates a new has-one relation
func NewHasOneRelation(query *Builder, parent Model, foreignKey, localKey string) *HasOneRelation {
	return &HasOneRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: query.model,
		},
		foreignKey: foreignKey,
		localKey:   localKey,
	}
}

// AddConstraints adds constraints to the relation query
func (r *HasOneRelation) AddConstraints() {
	if r.parent != nil {
		r.query.Where(r.foreignKey, "=", r.getParentKey())
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *HasOneRelation) AddEagerConstraints(models []Model) {
	keys := r.getKeys(models, r.localKey)
	r.query.WhereIn(r.foreignKey, keys)
}

// InitRelation initializes the relation on models
func (r *HasOneRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty relation
		model.(*BaseModel).relations[relation] = nil
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *HasOneRelation) Match(models []Model, results Collection, relation string) []Model {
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
func (r *HasOneRelation) GetResults() interface{} {
	return r.query.First()
}

// GetForeignKeyName returns the foreign key name
func (r *HasOneRelation) GetForeignKeyName() string {
	return r.foreignKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *HasOneRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// HasManyRelation represents a one-to-many relationship
type HasManyRelation struct {
	*BaseRelation
	foreignKey string
	localKey   string
}

// NewHasManyRelation creates a new has-many relation
func NewHasManyRelation(query *Builder, parent Model, foreignKey, localKey string) *HasManyRelation {
	return &HasManyRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: query.model,
		},
		foreignKey: foreignKey,
		localKey:   localKey,
	}
}

// AddConstraints adds constraints to the relation query
func (r *HasManyRelation) AddConstraints() {
	if r.parent != nil {
		r.query.Where(r.foreignKey, "=", r.getParentKey())
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *HasManyRelation) AddEagerConstraints(models []Model) {
	keys := r.getKeys(models, r.localKey)
	r.query.WhereIn(r.foreignKey, keys)
}

// InitRelation initializes the relation on models
func (r *HasManyRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty collection
		model.(*BaseModel).relations[relation] = NewCollection([]Model{})
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *HasManyRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.localKey))
		if related, exists := dictionary[key]; exists {
			model.(*BaseModel).relations[relation] = NewCollection(related)
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *HasManyRelation) GetResults() interface{} {
	return r.query.Get()
}

// GetForeignKeyName returns the foreign key name
func (r *HasManyRelation) GetForeignKeyName() string {
	return r.foreignKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *HasManyRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// BelongsToRelation represents a belongs-to relationship
type BelongsToRelation struct {
	*BaseRelation
	foreignKey string
	ownerKey   string
	child      Model
}

// NewBelongsToRelation creates a new belongs-to relation
func NewBelongsToRelation(query *Builder, child Model, foreignKey, ownerKey string) *BelongsToRelation {
	return &BelongsToRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  child,
			related: query.model,
		},
		foreignKey: foreignKey,
		ownerKey:   ownerKey,
		child:      child,
	}
}

// AddConstraints adds constraints to the relation query
func (r *BelongsToRelation) AddConstraints() {
	if r.child != nil {
		r.query.Where(r.ownerKey, "=", r.getForeignKeyValue())
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *BelongsToRelation) AddEagerConstraints(models []Model) {
	keys := r.getKeys(models, r.foreignKey)
	r.query.WhereIn(r.ownerKey, keys)
}

// InitRelation initializes the relation on models
func (r *BelongsToRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty relation
		model.(*BaseModel).relations[relation] = nil
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *BelongsToRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.foreignKey))
		if related, exists := dictionary[key]; exists && len(related) > 0 {
			model.(*BaseModel).relations[relation] = related[0]
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *BelongsToRelation) GetResults() interface{} {
	return r.query.First()
}

// GetForeignKeyName returns the foreign key name
func (r *BelongsToRelation) GetForeignKeyName() string {
	return r.foreignKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *BelongsToRelation) GetQualifiedParentKeyName() string {
	return r.child.GetTable() + "." + r.foreignKey
}

// BelongsToManyRelation represents a many-to-many relationship
type BelongsToManyRelation struct {
	*BaseRelation
	table           string
	foreignPivotKey string
	relatedPivotKey string
	parentKey       string
	relatedKey      string
	relationName    string
	pivotColumns    []string
	pivotWheres     []PivotWhere
	pivotWhereIns   []PivotWhereIn
	pivotWhereNulls []string
	withTimestamps  bool
	pivotCreatedAt  string
	pivotUpdatedAt  string
	using           string
	accessor        string
}

// PivotWhere represents a pivot where clause
type PivotWhere struct {
	Column   string
	Operator string
	Value    interface{}
	Boolean  string
}

// PivotWhereIn represents a pivot where in clause
type PivotWhereIn struct {
	Column  string
	Values  []interface{}
	Boolean string
	Not     bool
}

// NewBelongsToManyRelation creates a new belongs-to-many relation
func NewBelongsToManyRelation(query *Builder, parent Model, table, foreignPivotKey, relatedPivotKey, parentKey, relatedKey, relationName string) *BelongsToManyRelation {
	return &BelongsToManyRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: query.model,
		},
		table:           table,
		foreignPivotKey: foreignPivotKey,
		relatedPivotKey: relatedPivotKey,
		parentKey:       parentKey,
		relatedKey:      relatedKey,
		relationName:    relationName,
		pivotColumns:    []string{},
		pivotWheres:     []PivotWhere{},
		pivotWhereIns:   []PivotWhereIn{},
		pivotWhereNulls: []string{},
		withTimestamps:  false,
		pivotCreatedAt:  "created_at",
		pivotUpdatedAt:  "updated_at",
	}
}

// AddConstraints adds constraints to the relation query
func (r *BelongsToManyRelation) AddConstraints() {
	r.performJoin()
	if r.parent != nil {
		r.addWhereConstraints()
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *BelongsToManyRelation) AddEagerConstraints(models []Model) {
	r.performJoin()
	keys := r.getKeys(models, r.parentKey)
	r.query.WhereIn(r.getQualifiedForeignPivotKeyName(), keys)
}

// InitRelation initializes the relation on models
func (r *BelongsToManyRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty collection
		model.(*BaseModel).relations[relation] = NewCollection([]Model{})
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *BelongsToManyRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.parentKey))
		if related, exists := dictionary[key]; exists {
			model.(*BaseModel).relations[relation] = NewCollection(related)
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *BelongsToManyRelation) GetResults() interface{} {
	return r.query.Get()
}

// GetForeignKeyName returns the foreign key name
func (r *BelongsToManyRelation) GetForeignKeyName() string {
	return r.foreignPivotKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *BelongsToManyRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.parentKey
}

// WithPivot specifies additional pivot columns to retrieve
func (r *BelongsToManyRelation) WithPivot(columns ...string) *BelongsToManyRelation {
	r.pivotColumns = append(r.pivotColumns, columns...)
	return r
}

// WherePivot adds a where clause to the pivot table
func (r *BelongsToManyRelation) WherePivot(column, operator string, value interface{}) *BelongsToManyRelation {
	r.pivotWheres = append(r.pivotWheres, PivotWhere{
		Column:   column,
		Operator: operator,
		Value:    value,
		Boolean:  "and",
	})
	return r
}

// OrWherePivot adds an or where clause to the pivot table
func (r *BelongsToManyRelation) OrWherePivot(column, operator string, value interface{}) *BelongsToManyRelation {
	r.pivotWheres = append(r.pivotWheres, PivotWhere{
		Column:   column,
		Operator: operator,
		Value:    value,
		Boolean:  "or",
	})
	return r
}

// WherePivotIn adds a where in clause to the pivot table
func (r *BelongsToManyRelation) WherePivotIn(column string, values []interface{}) *BelongsToManyRelation {
	r.pivotWhereIns = append(r.pivotWhereIns, PivotWhereIn{
		Column:  column,
		Values:  values,
		Boolean: "and",
		Not:     false,
	})
	return r
}

// WherePivotNotIn adds a where not in clause to the pivot table
func (r *BelongsToManyRelation) WherePivotNotIn(column string, values []interface{}) *BelongsToManyRelation {
	r.pivotWhereIns = append(r.pivotWhereIns, PivotWhereIn{
		Column:  column,
		Values:  values,
		Boolean: "and",
		Not:     true,
	})
	return r
}

// WherePivotNull adds a where null clause to the pivot table
func (r *BelongsToManyRelation) WherePivotNull(column string) *BelongsToManyRelation {
	r.pivotWhereNulls = append(r.pivotWhereNulls, column)
	return r
}

// WithTimestamps enables timestamps on the pivot table
func (r *BelongsToManyRelation) WithTimestamps(createdAt, updatedAt string) *BelongsToManyRelation {
	r.withTimestamps = true
	if createdAt != "" {
		r.pivotCreatedAt = createdAt
	}
	if updatedAt != "" {
		r.pivotUpdatedAt = updatedAt
	}
	return r
}

// Using specifies a custom pivot model
func (r *BelongsToManyRelation) Using(pivot string) *BelongsToManyRelation {
	r.using = pivot
	return r
}

// As specifies the accessor for the pivot
func (r *BelongsToManyRelation) As(accessor string) *BelongsToManyRelation {
	r.accessor = accessor
	return r
}

// HasManyThroughRelation represents a has-many-through relationship
type HasManyThroughRelation struct {
	*BaseRelation
	through        Model
	firstKey       string
	secondKey      string
	localKey       string
	secondLocalKey string
}

// NewHasManyThroughRelation creates a new has-many-through relation
func NewHasManyThroughRelation(query *Builder, parent Model, through Model, firstKey, secondKey, localKey, secondLocalKey string) *HasManyThroughRelation {
	return &HasManyThroughRelation{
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
func (r *HasManyThroughRelation) AddConstraints() {
	r.performJoin()
	if r.parent != nil {
		r.query.Where(r.getQualifiedFirstKeyName(), "=", r.getParentKey())
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *HasManyThroughRelation) AddEagerConstraints(models []Model) {
	r.performJoin()
	keys := r.getKeys(models, r.localKey)
	r.query.WhereIn(r.getQualifiedFirstKeyName(), keys)
}

// InitRelation initializes the relation on models
func (r *HasManyThroughRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty collection
		model.(*BaseModel).relations[relation] = NewCollection([]Model{})
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *HasManyThroughRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.localKey))
		if related, exists := dictionary[key]; exists {
			model.(*BaseModel).relations[relation] = NewCollection(related)
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *HasManyThroughRelation) GetResults() interface{} {
	return r.query.Get()
}

// GetForeignKeyName returns the foreign key name
func (r *HasManyThroughRelation) GetForeignKeyName() string {
	return r.firstKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *HasManyThroughRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// MorphToRelation represents a polymorphic belongs-to relationship
type MorphToRelation struct {
	*BaseRelation
	child      Model
	name       string
	typeColumn string
	idColumn   string
	models     map[string]Model
}

// NewMorphToRelation creates a new morph-to relation
func NewMorphToRelation(query *Builder, child Model, name, typeColumn, idColumn string) *MorphToRelation {
	return &MorphToRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  child,
			related: query.model,
		},
		child:      child,
		name:       name,
		typeColumn: typeColumn,
		idColumn:   idColumn,
		models:     make(map[string]Model),
	}
}

// AddConstraints adds constraints to the relation query
func (r *MorphToRelation) AddConstraints() {
	// Morph-to relations don't have constraints in the traditional sense
}

// AddEagerConstraints adds eager loading constraints
func (r *MorphToRelation) AddEagerConstraints(models []Model) {
	// Group models by type
	grouped := r.groupByType(models)

	for morphType, typeModels := range grouped {
		if relatedModel, exists := r.models[morphType]; exists {
			keys := r.getKeys(typeModels, r.idColumn)
			// Create query for this specific type
			query := NewBuilder(r.query.db, relatedModel)
			query.WhereIn(relatedModel.GetKeyName(), keys)
			// Execute and store results
		}
	}
}

// InitRelation initializes the relation on models
func (r *MorphToRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty relation
		model.(*BaseModel).relations[relation] = nil
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *MorphToRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		morphType := model.(*BaseModel).getAttribute(r.typeColumn)
		morphId := model.(*BaseModel).getAttribute(r.idColumn)

		if morphType != nil && morphId != nil {
			key := r.getDictionaryKey(morphId)
			if related, exists := dictionary[key]; exists && len(related) > 0 {
				model.(*BaseModel).relations[relation] = related[0]
			}
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *MorphToRelation) GetResults() interface{} {
	morphType := r.child.(*BaseModel).getAttribute(r.typeColumn)
	morphId := r.child.(*BaseModel).getAttribute(r.idColumn)

	if morphType == nil || morphId == nil {
		return nil
	}

	if relatedModel, exists := r.models[morphType.(string)]; exists {
		query := NewBuilder(r.query.db, relatedModel)
		return query.Where(relatedModel.GetKeyName(), "=", morphId).First()
	}

	return nil
}

// GetForeignKeyName returns the foreign key name
func (r *MorphToRelation) GetForeignKeyName() string {
	return r.idColumn
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *MorphToRelation) GetQualifiedParentKeyName() string {
	return r.child.GetTable() + "." + r.idColumn
}

// MorphOneRelation represents a polymorphic one-to-one relationship
type MorphOneRelation struct {
	*BaseRelation
	name       string
	typeColumn string
	idColumn   string
	localKey   string
}

// NewMorphOneRelation creates a new morph-one relation
func NewMorphOneRelation(query *Builder, parent Model, name, typeColumn, idColumn, localKey string) *MorphOneRelation {
	return &MorphOneRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: query.model,
		},
		name:       name,
		typeColumn: typeColumn,
		idColumn:   idColumn,
		localKey:   localKey,
	}
}

// AddConstraints adds constraints to the relation query
func (r *MorphOneRelation) AddConstraints() {
	if r.parent != nil {
		r.query.Where(r.typeColumn, "=", r.getMorphClass())
		r.query.Where(r.idColumn, "=", r.getParentKey())
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *MorphOneRelation) AddEagerConstraints(models []Model) {
	keys := r.getKeys(models, r.localKey)
	r.query.Where(r.typeColumn, "=", r.getMorphClass())
	r.query.WhereIn(r.idColumn, keys)
}

// InitRelation initializes the relation on models
func (r *MorphOneRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty relation
		model.(*BaseModel).relations[relation] = nil
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *MorphOneRelation) Match(models []Model, results Collection, relation string) []Model {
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
func (r *MorphOneRelation) GetResults() interface{} {
	return r.query.First()
}

// GetForeignKeyName returns the foreign key name
func (r *MorphOneRelation) GetForeignKeyName() string {
	return r.idColumn
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *MorphOneRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// MorphManyRelation represents a polymorphic one-to-many relationship
type MorphManyRelation struct {
	*BaseRelation
	name       string
	typeColumn string
	idColumn   string
	localKey   string
}

// NewMorphManyRelation creates a new morph-many relation
func NewMorphManyRelation(query *Builder, parent Model, name, typeColumn, idColumn, localKey string) *MorphManyRelation {
	return &MorphManyRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: query.model,
		},
		name:       name,
		typeColumn: typeColumn,
		idColumn:   idColumn,
		localKey:   localKey,
	}
}

// AddConstraints adds constraints to the relation query
func (r *MorphManyRelation) AddConstraints() {
	if r.parent != nil {
		r.query.Where(r.typeColumn, "=", r.getMorphClass())
		r.query.Where(r.idColumn, "=", r.getParentKey())
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *MorphManyRelation) AddEagerConstraints(models []Model) {
	keys := r.getKeys(models, r.localKey)
	r.query.Where(r.typeColumn, "=", r.getMorphClass())
	r.query.WhereIn(r.idColumn, keys)
}

// InitRelation initializes the relation on models
func (r *MorphManyRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty collection
		model.(*BaseModel).relations[relation] = NewCollection([]Model{})
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *MorphManyRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.localKey))
		if related, exists := dictionary[key]; exists {
			model.(*BaseModel).relations[relation] = NewCollection(related)
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *MorphManyRelation) GetResults() interface{} {
	return r.query.Get()
}

// GetForeignKeyName returns the foreign key name
func (r *MorphManyRelation) GetForeignKeyName() string {
	return r.idColumn
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *MorphManyRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

// MorphToManyRelation represents a polymorphic many-to-many relationship
type MorphToManyRelation struct {
	*BaseRelation
	name            string
	table           string
	foreignPivotKey string
	relatedPivotKey string
	parentKey       string
	relatedKey      string
	morphType       string
	morphClass      string
	inverse         bool
	pivotColumns    []string
	pivotWheres     []PivotWhere
	withTimestamps  bool
	pivotCreatedAt  string
	pivotUpdatedAt  string
}

// NewMorphToManyRelation creates a new morph-to-many relation
func NewMorphToManyRelation(query *Builder, parent Model, name, table, foreignPivotKey, relatedPivotKey, parentKey, relatedKey, morphType, morphClass string, inverse bool) *MorphToManyRelation {
	return &MorphToManyRelation{
		BaseRelation: &BaseRelation{
			query:   query,
			parent:  parent,
			related: query.model,
		},
		name:            name,
		table:           table,
		foreignPivotKey: foreignPivotKey,
		relatedPivotKey: relatedPivotKey,
		parentKey:       parentKey,
		relatedKey:      relatedKey,
		morphType:       morphType,
		morphClass:      morphClass,
		inverse:         inverse,
		pivotColumns:    []string{},
		pivotWheres:     []PivotWhere{},
		withTimestamps:  false,
		pivotCreatedAt:  "created_at",
		pivotUpdatedAt:  "updated_at",
	}
}

// AddConstraints adds constraints to the relation query
func (r *MorphToManyRelation) AddConstraints() {
	r.performJoin()
	if r.parent != nil {
		r.addWhereConstraints()
	}
}

// AddEagerConstraints adds eager loading constraints
func (r *MorphToManyRelation) AddEagerConstraints(models []Model) {
	r.performJoin()
	keys := r.getKeys(models, r.parentKey)
	r.query.Where(r.table+"."+r.morphType, "=", r.morphClass)
	r.query.WhereIn(r.getQualifiedForeignPivotKeyName(), keys)
}

// InitRelation initializes the relation on models
func (r *MorphToManyRelation) InitRelation(models []Model, relation string) []Model {
	for _, model := range models {
		// Set empty collection
		model.(*BaseModel).relations[relation] = NewCollection([]Model{})
		model.(*BaseModel).relationLoaded[relation] = true
	}
	return models
}

// Match matches models with their relations
func (r *MorphToManyRelation) Match(models []Model, results Collection, relation string) []Model {
	dictionary := r.buildDictionary(results)

	for _, model := range models {
		key := r.getDictionaryKey(model.(*BaseModel).getAttribute(r.parentKey))
		if related, exists := dictionary[key]; exists {
			model.(*BaseModel).relations[relation] = NewCollection(related)
		}
	}

	return models
}

// GetResults gets the results of the relation
func (r *MorphToManyRelation) GetResults() interface{} {
	return r.query.Get()
}

// GetForeignKeyName returns the foreign key name
func (r *MorphToManyRelation) GetForeignKeyName() string {
	return r.foreignPivotKey
}

// GetQualifiedParentKeyName returns the qualified parent key name
func (r *MorphToManyRelation) GetQualifiedParentKeyName() string {
	return r.parent.GetTable() + "." + r.parentKey
}

// MorphedByManyRelation represents an inverse polymorphic many-to-many relationship
type MorphedByManyRelation struct {
	*MorphToManyRelation
}

// NewMorphedByManyRelation creates a new morphed-by-many relation
func NewMorphedByManyRelation(query *Builder, parent Model, name, table, foreignPivotKey, relatedPivotKey, parentKey, relatedKey, morphType, morphClass string) *MorphedByManyRelation {
	return &MorphedByManyRelation{
		MorphToManyRelation: NewMorphToManyRelation(query, parent, name, table, foreignPivotKey, relatedPivotKey, parentKey, relatedKey, morphType, morphClass, true),
	}
}

// Helper methods for relations

func (r *BaseRelation) getParentKey() interface{} {
	if r.parent == nil {
		return nil
	}
	return r.parent.GetID()
}

func (r *BaseRelation) getKeys(models []Model, key string) []interface{} {
	keys := make([]interface{}, 0, len(models))
	for _, model := range models {
		if value := model.(*BaseModel).getAttribute(key); value != nil {
			keys = append(keys, value)
		}
	}
	return keys
}

func (r *BaseRelation) buildDictionary(results Collection) map[string][]Model {
	dictionary := make(map[string][]Model)

	for _, result := range results.All() {
		key := r.getDictionaryKey(result.(*BaseModel).getAttribute(r.getForeignKey()))
		dictionary[key] = append(dictionary[key], result)
	}

	return dictionary
}

func (r *BaseRelation) getDictionaryKey(value interface{}) string {
	if value == nil {
		return ""
	}
	return fmt.Sprintf("%v", value)
}

func (r *BaseRelation) getForeignKey() string {
	// This should be implemented by specific relations
	return ""
}

func (r *BelongsToRelation) getForeignKeyValue() interface{} {
	return r.child.(*BaseModel).getAttribute(r.foreignKey)
}

func (r *BelongsToManyRelation) performJoin() {
	baseTable := r.related.GetTable()
	r.query.Join(r.table, baseTable+"."+r.relatedKey, "=", r.table+"."+r.relatedPivotKey)
}

func (r *BelongsToManyRelation) addWhereConstraints() {
	r.query.Where(r.getQualifiedForeignPivotKeyName(), "=", r.getParentKey())
	r.addPivotConstraints()
}

func (r *BelongsToManyRelation) addPivotConstraints() {
	for _, where := range r.pivotWheres {
		r.query.Where(r.table+"."+where.Column, where.Operator, where.Value)
	}

	for _, whereIn := range r.pivotWhereIns {
		if whereIn.Not {
			r.query.WhereNotIn(r.table+"."+whereIn.Column, whereIn.Values)
		} else {
			r.query.WhereIn(r.table+"."+whereIn.Column, whereIn.Values)
		}
	}

	for _, whereNull := range r.pivotWhereNulls {
		r.query.WhereNull(r.table + "." + whereNull)
	}
}

func (r *BelongsToManyRelation) getQualifiedForeignPivotKeyName() string {
	return r.table + "." + r.foreignPivotKey
}

func (r *BelongsToManyRelation) getQualifiedRelatedPivotKeyName() string {
	return r.table + "." + r.relatedPivotKey
}

func (r *HasManyThroughRelation) performJoin() {
	throughTable := r.through.GetTable()
	r.query.Join(throughTable, r.GetQualifiedParentKeyName(), "=", r.getQualifiedFirstKeyName())
}

func (r *HasManyThroughRelation) getQualifiedFirstKeyName() string {
	return r.through.GetTable() + "." + r.firstKey
}

func (r *HasManyThroughRelation) getQualifiedSecondKeyName() string {
	return r.related.GetTable() + "." + r.secondKey
}

func (r *HasManyThroughRelation) getQualifiedLocalKeyName() string {
	return r.parent.GetTable() + "." + r.localKey
}

func (r *HasManyThroughRelation) getQualifiedSecondLocalKeyName() string {
	return r.through.GetTable() + "." + r.secondLocalKey
}

func (r *MorphToRelation) groupByType(models []Model) map[string][]Model {
	grouped := make(map[string][]Model)

	for _, model := range models {
		morphType := model.(*BaseModel).getAttribute(r.typeColumn)
		if morphType != nil {
			typeStr := morphType.(string)
			grouped[typeStr] = append(grouped[typeStr], model)
		}
	}

	return grouped
}

func (r *MorphOneRelation) getMorphClass() string {
	return reflect.TypeOf(r.parent).Elem().Name()
}

func (r *MorphManyRelation) getMorphClass() string {
	return reflect.TypeOf(r.parent).Elem().Name()
}

func (r *MorphToManyRelation) performJoin() {
	baseTable := r.related.GetTable()
	r.query.Join(r.table, baseTable+"."+r.relatedKey, "=", r.table+"."+r.relatedPivotKey)
}

func (r *MorphToManyRelation) addWhereConstraints() {
	r.query.Where(r.table+"."+r.morphType, "=", r.morphClass)
	r.query.Where(r.getQualifiedForeignPivotKeyName(), "=", r.getParentKey())
	r.addPivotConstraints()
}

func (r *MorphToManyRelation) addPivotConstraints() {
	for _, where := range r.pivotWheres {
		r.query.Where(r.table+"."+where.Column, where.Operator, where.Value)
	}
}

func (r *MorphToManyRelation) getQualifiedForeignPivotKeyName() string {
	return r.table + "." + r.foreignPivotKey
}

func (r *MorphToManyRelation) getQualifiedRelatedPivotKeyName() string {
	return r.table + "." + r.relatedPivotKey
}
