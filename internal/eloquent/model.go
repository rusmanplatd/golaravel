package eloquent

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// Model represents the base Eloquent model
type Model interface {
	GetID() string
	SetID(string)
	GetTable() string
	SetTable(string)
	GetConnection() string
	SetConnection(string)
	GetKeyName() string
	SetKeyName(string)
	GetCreatedAtColumn() string
	GetUpdatedAtColumn() string
	GetDeletedAtColumn() string
	IsTimestampsEnabled() bool
	SetTimestampsEnabled(bool)
	IsSoftDeleteEnabled() bool
	SetSoftDeleteEnabled(bool)
	GetFillable() []string
	SetFillable([]string)
	GetGuarded() []string
	SetGuarded([]string)
	GetHidden() []string
	SetHidden([]string)
	GetVisible() []string
	SetVisible([]string)
	GetCasts() map[string]string
	SetCasts(map[string]string)
	GetAttributes() map[string]interface{}
	SetAttributes(map[string]interface{})
	GetOriginal() map[string]interface{}
	SetOriginal(map[string]interface{})
	GetChanges() map[string]interface{}
	GetDirty() map[string]interface{}
	IsDirty(...string) bool
	IsClean(...string) bool
	WasChanged(...string) bool
	GetOriginalValue(string) interface{}
	Fill(map[string]interface{}) Model
	ForceFill(map[string]interface{}) Model
	NewInstance(map[string]interface{}) Model
	NewCollection([]Model) Collection
	ToArray() map[string]interface{}
	ToJSON() ([]byte, error)
	BeforeCreate(*gorm.DB) error
	AfterCreate(*gorm.DB) error
	BeforeUpdate(*gorm.DB) error
	AfterUpdate(*gorm.DB) error
	BeforeDelete(*gorm.DB) error
	AfterDelete(*gorm.DB) error
	BeforeSave(*gorm.DB) error
	AfterSave(*gorm.DB) error
	BeforeFind(*gorm.DB) error
	AfterFind(*gorm.DB) error
}

// BaseModel provides the base implementation for Eloquent models
type BaseModel struct {
	ID        string     `json:"id" gorm:"primaryKey;type:char(26)"`
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy string     `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time  `json:"updated_at"`
	UpdatedBy string     `json:"updated_by" gorm:"type:char(26)"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
	DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`

	// Model configuration
	table              string
	connection         string
	keyName            string
	timestamps         bool
	softDeletes        bool
	fillable           []string
	guarded            []string
	hidden             []string
	visible            []string
	casts              map[string]string
	attributes         map[string]interface{}
	original           map[string]interface{}
	changes            map[string]interface{}
	relations          map[string]interface{}
	relationLoaded     map[string]bool
	exists             bool
	wasRecentlyCreated bool
	incrementing       bool
	perPage            int
	dateFormat         string
	appends            []string
	with               []string
	withCount          []string
	touches            []string
	observables        []string
	dispatchesEvents   map[string]string
}

// NewBaseModel creates a new base model instance
func NewBaseModel() *BaseModel {
	return &BaseModel{
		keyName:          "id",
		timestamps:       true,
		softDeletes:      true,
		fillable:         []string{},
		guarded:          []string{"*"},
		hidden:           []string{},
		visible:          []string{},
		casts:            make(map[string]string),
		attributes:       make(map[string]interface{}),
		original:         make(map[string]interface{}),
		changes:          make(map[string]interface{}),
		relations:        make(map[string]interface{}),
		relationLoaded:   make(map[string]bool),
		incrementing:     false,
		perPage:          15,
		dateFormat:       "2006-01-02 15:04:05",
		appends:          []string{},
		with:             []string{},
		withCount:        []string{},
		touches:          []string{},
		observables:      []string{},
		dispatchesEvents: make(map[string]string),
	}
}

// Implement Model interface

func (m *BaseModel) GetID() string                                   { return m.ID }
func (m *BaseModel) SetID(id string)                                 { m.ID = id }
func (m *BaseModel) GetTable() string                                { return m.table }
func (m *BaseModel) SetTable(table string)                           { m.table = table }
func (m *BaseModel) GetConnection() string                           { return m.connection }
func (m *BaseModel) SetConnection(connection string)                 { m.connection = connection }
func (m *BaseModel) GetKeyName() string                              { return m.keyName }
func (m *BaseModel) SetKeyName(keyName string)                       { m.keyName = keyName }
func (m *BaseModel) GetCreatedAtColumn() string                      { return "created_at" }
func (m *BaseModel) GetUpdatedAtColumn() string                      { return "updated_at" }
func (m *BaseModel) GetDeletedAtColumn() string                      { return "deleted_at" }
func (m *BaseModel) IsTimestampsEnabled() bool                       { return m.timestamps }
func (m *BaseModel) SetTimestampsEnabled(enabled bool)               { m.timestamps = enabled }
func (m *BaseModel) IsSoftDeleteEnabled() bool                       { return m.softDeletes }
func (m *BaseModel) SetSoftDeleteEnabled(enabled bool)               { m.softDeletes = enabled }
func (m *BaseModel) GetFillable() []string                           { return m.fillable }
func (m *BaseModel) SetFillable(fillable []string)                   { m.fillable = fillable }
func (m *BaseModel) GetGuarded() []string                            { return m.guarded }
func (m *BaseModel) SetGuarded(guarded []string)                     { m.guarded = guarded }
func (m *BaseModel) GetHidden() []string                             { return m.hidden }
func (m *BaseModel) SetHidden(hidden []string)                       { m.hidden = hidden }
func (m *BaseModel) GetVisible() []string                            { return m.visible }
func (m *BaseModel) SetVisible(visible []string)                     { m.visible = visible }
func (m *BaseModel) GetCasts() map[string]string                     { return m.casts }
func (m *BaseModel) SetCasts(casts map[string]string)                { m.casts = casts }
func (m *BaseModel) GetAttributes() map[string]interface{}           { return m.attributes }
func (m *BaseModel) SetAttributes(attributes map[string]interface{}) { m.attributes = attributes }
func (m *BaseModel) GetOriginal() map[string]interface{}             { return m.original }
func (m *BaseModel) SetOriginal(original map[string]interface{})     { m.original = original }

// GetChanges returns the changed attributes
func (m *BaseModel) GetChanges() map[string]interface{} {
	return m.changes
}

// GetDirty returns the dirty attributes
func (m *BaseModel) GetDirty() map[string]interface{} {
	dirty := make(map[string]interface{})
	for key, value := range m.attributes {
		if original, exists := m.original[key]; !exists || !reflect.DeepEqual(value, original) {
			dirty[key] = value
		}
	}
	return dirty
}

// IsDirty checks if the model or specific attributes are dirty
func (m *BaseModel) IsDirty(attributes ...string) bool {
	dirty := m.GetDirty()
	if len(attributes) == 0 {
		return len(dirty) > 0
	}

	for _, attr := range attributes {
		if _, exists := dirty[attr]; exists {
			return true
		}
	}
	return false
}

// IsClean checks if the model or specific attributes are clean
func (m *BaseModel) IsClean(attributes ...string) bool {
	return !m.IsDirty(attributes...)
}

// WasChanged checks if attributes were changed
func (m *BaseModel) WasChanged(attributes ...string) bool {
	if len(attributes) == 0 {
		return len(m.changes) > 0
	}

	for _, attr := range attributes {
		if _, exists := m.changes[attr]; exists {
			return true
		}
	}
	return false
}

// GetOriginalValue returns the original value of an attribute
func (m *BaseModel) GetOriginalValue(key string) interface{} {
	return m.original[key]
}

// Fill fills the model with attributes
func (m *BaseModel) Fill(attributes map[string]interface{}) Model {
	for key, value := range attributes {
		if m.isFillable(key) {
			m.setAttribute(key, value)
		}
	}
	return m
}

// ForceFill fills the model with attributes without checking fillable
func (m *BaseModel) ForceFill(attributes map[string]interface{}) Model {
	for key, value := range attributes {
		m.setAttribute(key, value)
	}
	return m
}

// NewInstance creates a new model instance
func (m *BaseModel) NewInstance(attributes map[string]interface{}) Model {
	model := NewBaseModel()
	model.SetTable(m.GetTable())
	model.SetConnection(m.GetConnection())
	model.SetFillable(m.GetFillable())
	model.SetGuarded(m.GetGuarded())
	model.SetHidden(m.GetHidden())
	model.SetVisible(m.GetVisible())
	model.SetCasts(m.GetCasts())

	if attributes != nil {
		model.Fill(attributes)
	}

	return model
}

// NewCollection creates a new collection
func (m *BaseModel) NewCollection(models []Model) Collection {
	return NewCollection(models)
}

// ToArray converts the model to an array
func (m *BaseModel) ToArray() map[string]interface{} {
	result := make(map[string]interface{})

	// Add attributes
	for key, value := range m.attributes {
		if !m.isHidden(key) && (len(m.visible) == 0 || m.isVisible(key)) {
			result[key] = m.castAttribute(key, value)
		}
	}

	// Add base model fields
	if !m.isHidden("id") {
		result["id"] = m.ID
	}
	if !m.isHidden("created_at") && m.timestamps {
		result["created_at"] = m.CreatedAt
	}
	if !m.isHidden("updated_at") && m.timestamps {
		result["updated_at"] = m.UpdatedAt
	}
	if !m.isHidden("deleted_at") && m.softDeletes && m.DeletedAt != nil {
		result["deleted_at"] = m.DeletedAt
	}

	// Add relations
	for key, relation := range m.relations {
		if m.relationLoaded[key] {
			result[key] = relation
		}
	}

	// Add appends
	for _, append := range m.appends {
		if method := m.getAccessor(append); method != nil {
			result[append] = method()
		}
	}

	return result
}

// ToJSON converts the model to JSON
func (m *BaseModel) ToJSON() ([]byte, error) {
	return json.Marshal(m.ToArray())
}

// GORM Hooks

func (m *BaseModel) BeforeCreate(tx *gorm.DB) error {
	if m.ID == "" {
		m.ID = ulid.Make().String()
	}

	if m.timestamps {
		now := time.Now()
		m.CreatedAt = now
		m.UpdatedAt = now
	}

	// Set created_by and updated_by from context if available
	if userID := getUserIDFromContext(tx.Statement.Context); userID != "" {
		m.CreatedBy = userID
		m.UpdatedBy = userID
	}

	return nil
}

func (m *BaseModel) AfterCreate(tx *gorm.DB) error {
	m.exists = true
	m.wasRecentlyCreated = true
	m.syncOriginal()
	return nil
}

func (m *BaseModel) BeforeUpdate(tx *gorm.DB) error {
	if m.timestamps {
		m.UpdatedAt = time.Now()
	}

	// Set updated_by from context if available
	if userID := getUserIDFromContext(tx.Statement.Context); userID != "" {
		m.UpdatedBy = userID
	}

	return nil
}

func (m *BaseModel) AfterUpdate(tx *gorm.DB) error {
	m.syncOriginal()
	return nil
}

func (m *BaseModel) BeforeDelete(tx *gorm.DB) error {
	if m.softDeletes {
		// Set deleted_by from context if available
		if userID := getUserIDFromContext(tx.Statement.Context); userID != "" {
			deletedBy := userID
			m.DeletedBy = &deletedBy
		}
	}
	return nil
}

func (m *BaseModel) AfterDelete(tx *gorm.DB) error { return nil }
func (m *BaseModel) BeforeSave(tx *gorm.DB) error  { return nil }
func (m *BaseModel) AfterSave(tx *gorm.DB) error   { return nil }
func (m *BaseModel) BeforeFind(tx *gorm.DB) error  { return nil }
func (m *BaseModel) AfterFind(tx *gorm.DB) error   { return nil }

// Helper methods

func (m *BaseModel) isFillable(key string) bool {
	if len(m.fillable) > 0 {
		return contains(m.fillable, key)
	}

	if len(m.guarded) > 0 {
		if contains(m.guarded, "*") {
			return false
		}
		return !contains(m.guarded, key)
	}

	return true
}

func (m *BaseModel) isHidden(key string) bool {
	return contains(m.hidden, key)
}

func (m *BaseModel) isVisible(key string) bool {
	if len(m.visible) == 0 {
		return true
	}
	return contains(m.visible, key)
}

func (m *BaseModel) setAttribute(key string, value interface{}) {
	if m.attributes == nil {
		m.attributes = make(map[string]interface{})
	}

	// Check for mutator
	if mutator := m.getMutator(key); mutator != nil {
		value = mutator(value)
	}

	m.attributes[key] = value
}

func (m *BaseModel) getAttribute(key string) interface{} {
	if value, exists := m.attributes[key]; exists {
		return m.castAttribute(key, value)
	}

	// Check for accessor
	if accessor := m.getAccessor(key); accessor != nil {
		return accessor()
	}

	return nil
}

func (m *BaseModel) castAttribute(key string, value interface{}) interface{} {
	if castType, exists := m.casts[key]; exists {
		return m.castValue(castType, value)
	}
	return value
}

func (m *BaseModel) castValue(castType string, value interface{}) interface{} {
	switch castType {
	case "string":
		return fmt.Sprintf("%v", value)
	case "int":
		if v, ok := value.(int); ok {
			return v
		}
		return 0
	case "float":
		if v, ok := value.(float64); ok {
			return v
		}
		return 0.0
	case "bool":
		if v, ok := value.(bool); ok {
			return v
		}
		return false
	case "json":
		if str, ok := value.(string); ok {
			var result interface{}
			json.Unmarshal([]byte(str), &result)
			return result
		}
		return value
	case "array":
		if str, ok := value.(string); ok {
			var result []interface{}
			json.Unmarshal([]byte(str), &result)
			return result
		}
		return value
	case "object":
		if str, ok := value.(string); ok {
			var result map[string]interface{}
			json.Unmarshal([]byte(str), &result)
			return result
		}
		return value
	case "datetime":
		if str, ok := value.(string); ok {
			if t, err := time.Parse(m.dateFormat, str); err == nil {
				return t
			}
		}
		return value
	case "date":
		if str, ok := value.(string); ok {
			if t, err := time.Parse("2006-01-02", str); err == nil {
				return t
			}
		}
		return value
	case "timestamp":
		if str, ok := value.(string); ok {
			if t, err := time.Parse(time.RFC3339, str); err == nil {
				return t
			}
		}
		return value
	default:
		return value
	}
}

func (m *BaseModel) getMutator(key string) func(interface{}) interface{} {
	// This would be implemented by specific models
	// For now, return nil
	return nil
}

func (m *BaseModel) getAccessor(key string) func() interface{} {
	// This would be implemented by specific models
	// For now, return nil
	return nil
}

func (m *BaseModel) syncOriginal() {
	m.original = make(map[string]interface{})
	for key, value := range m.attributes {
		m.original[key] = value
	}
	m.changes = make(map[string]interface{})
}

// Relationship methods

// HasOne defines a one-to-one relationship
func (m *BaseModel) HasOne(related Model, foreignKey, localKey string) *HasOneRelation {
	if foreignKey == "" {
		foreignKey = strings.ToLower(reflect.TypeOf(m).Elem().Name()) + "_id"
	}
	if localKey == "" {
		localKey = m.GetKeyName()
	}

	return &HasOneRelation{
		parent:     m,
		related:    related,
		foreignKey: foreignKey,
		localKey:   localKey,
	}
}

// HasMany defines a one-to-many relationship
func (m *BaseModel) HasMany(related Model, foreignKey, localKey string) *HasManyRelation {
	if foreignKey == "" {
		foreignKey = strings.ToLower(reflect.TypeOf(m).Elem().Name()) + "_id"
	}
	if localKey == "" {
		localKey = m.GetKeyName()
	}

	return &HasManyRelation{
		parent:     m,
		related:    related,
		foreignKey: foreignKey,
		localKey:   localKey,
	}
}

// BelongsTo defines a belongs-to relationship
func (m *BaseModel) BelongsTo(related Model, foreignKey, ownerKey string) *BelongsToRelation {
	if foreignKey == "" {
		foreignKey = strings.ToLower(reflect.TypeOf(related).Elem().Name()) + "_id"
	}
	if ownerKey == "" {
		ownerKey = related.GetKeyName()
	}

	return &BelongsToRelation{
		child:      m,
		related:    related,
		foreignKey: foreignKey,
		ownerKey:   ownerKey,
	}
}

// BelongsToMany defines a many-to-many relationship
func (m *BaseModel) BelongsToMany(related Model, table, foreignPivotKey, relatedPivotKey string) *BelongsToManyRelation {
	if table == "" {
		// Generate pivot table name
		table = generatePivotTableName(m.GetTable(), related.GetTable())
	}
	if foreignPivotKey == "" {
		foreignPivotKey = strings.ToLower(reflect.TypeOf(m).Elem().Name()) + "_id"
	}
	if relatedPivotKey == "" {
		relatedPivotKey = strings.ToLower(reflect.TypeOf(related).Elem().Name()) + "_id"
	}

	return &BelongsToManyRelation{
		parent:          m,
		related:         related,
		table:           table,
		foreignPivotKey: foreignPivotKey,
		relatedPivotKey: relatedPivotKey,
		pivotColumns:    []string{},
		pivotWheres:     []PivotWhere{},
		withTimestamps:  false,
		pivotCreatedAt:  "created_at",
		pivotUpdatedAt:  "updated_at",
	}
}

// HasManyThrough defines a has-many-through relationship
func (m *BaseModel) HasManyThrough(related, through Model, firstKey, secondKey, localKey, secondLocalKey string) *HasManyThroughRelation {
	if firstKey == "" {
		firstKey = strings.ToLower(reflect.TypeOf(m).Elem().Name()) + "_id"
	}
	if secondKey == "" {
		secondKey = strings.ToLower(reflect.TypeOf(through).Elem().Name()) + "_id"
	}
	if localKey == "" {
		localKey = m.GetKeyName()
	}
	if secondLocalKey == "" {
		secondLocalKey = through.GetKeyName()
	}

	return &HasManyThroughRelation{
		parent:         m,
		related:        related,
		through:        through,
		firstKey:       firstKey,
		secondKey:      secondKey,
		localKey:       localKey,
		secondLocalKey: secondLocalKey,
	}
}

// MorphTo defines a polymorphic belongs-to relationship
func (m *BaseModel) MorphTo(name, typeColumn, idColumn string) *MorphToRelation {
	if typeColumn == "" {
		typeColumn = name + "_type"
	}
	if idColumn == "" {
		idColumn = name + "_id"
	}

	return &MorphToRelation{
		child:      m,
		name:       name,
		typeColumn: typeColumn,
		idColumn:   idColumn,
	}
}

// MorphOne defines a polymorphic one-to-one relationship
func (m *BaseModel) MorphOne(related Model, name, typeColumn, idColumn string) *MorphOneRelation {
	if typeColumn == "" {
		typeColumn = name + "_type"
	}
	if idColumn == "" {
		idColumn = name + "_id"
	}

	return &MorphOneRelation{
		parent:     m,
		related:    related,
		name:       name,
		typeColumn: typeColumn,
		idColumn:   idColumn,
	}
}

// MorphMany defines a polymorphic one-to-many relationship
func (m *BaseModel) MorphMany(related Model, name, typeColumn, idColumn string) *MorphManyRelation {
	if typeColumn == "" {
		typeColumn = name + "_type"
	}
	if idColumn == "" {
		idColumn = name + "_id"
	}

	return &MorphManyRelation{
		parent:     m,
		related:    related,
		name:       name,
		typeColumn: typeColumn,
		idColumn:   idColumn,
	}
}

// MorphToMany defines a polymorphic many-to-many relationship
func (m *BaseModel) MorphToMany(related Model, name, table, foreignPivotKey, relatedPivotKey string) *MorphToManyRelation {
	if table == "" {
		table = name + "ables"
	}
	if foreignPivotKey == "" {
		foreignPivotKey = name + "_id"
	}
	if relatedPivotKey == "" {
		relatedPivotKey = strings.ToLower(reflect.TypeOf(related).Elem().Name()) + "_id"
	}

	return &MorphToManyRelation{
		parent:          m,
		related:         related,
		name:            name,
		table:           table,
		foreignPivotKey: foreignPivotKey,
		relatedPivotKey: relatedPivotKey,
		morphType:       name + "_type",
		morphClass:      reflect.TypeOf(m).Elem().Name(),
	}
}

// MorphedByMany defines an inverse polymorphic many-to-many relationship
func (m *BaseModel) MorphedByMany(related Model, name, table, foreignPivotKey, relatedPivotKey string) *MorphedByManyRelation {
	if table == "" {
		table = name + "ables"
	}
	if foreignPivotKey == "" {
		foreignPivotKey = strings.ToLower(reflect.TypeOf(m).Elem().Name()) + "_id"
	}
	if relatedPivotKey == "" {
		relatedPivotKey = name + "_id"
	}

	return &MorphedByManyRelation{
		parent:          m,
		related:         related,
		name:            name,
		table:           table,
		foreignPivotKey: foreignPivotKey,
		relatedPivotKey: relatedPivotKey,
		morphType:       name + "_type",
		morphClass:      reflect.TypeOf(related).Elem().Name(),
	}
}

// Utility functions

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func generatePivotTableName(table1, table2 string) string {
	if table1 > table2 {
		table1, table2 = table2, table1
	}
	return table1 + "_" + table2
}

func getUserIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	if userID, ok := ctx.Value("user_id").(string); ok {
		return userID
	}

	return ""
}

// JSONField represents a JSON field type
type JSONField map[string]interface{}

// Scan implements the Scanner interface
func (j *JSONField) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into JSONField", value)
	}

	return json.Unmarshal(bytes, j)
}

// Value implements the driver Valuer interface
func (j JSONField) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// StringArray represents a string array field
type StringArray []string

// Scan implements the Scanner interface
func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}

	var bytes []byte
	switch v := value.(type) {
	case []byte:
		bytes = v
	case string:
		bytes = []byte(v)
	default:
		return fmt.Errorf("cannot scan %T into StringArray", value)
	}

	return json.Unmarshal(bytes, s)
}

// Value implements the driver Valuer interface
func (s StringArray) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

// Scope represents a query scope
type Scope func(*Builder) *Builder

// ScopeFunc represents a scope function
type ScopeFunc func(*Builder) *Builder

// GlobalScope represents a global scope
type GlobalScope interface {
	Apply(*Builder) *Builder
}

// SoftDeleteScope implements soft delete global scope
type SoftDeleteScope struct{}

// Apply applies the soft delete scope
func (s *SoftDeleteScope) Apply(builder *Builder) *Builder {
	return builder.WhereNull("deleted_at")
}

// ModelScope represents model-specific scopes
type ModelScope interface {
	Apply(*Builder, Model) *Builder
}

// WithoutGlobalScope removes a global scope
func WithoutGlobalScope(scope GlobalScope) ScopeFunc {
	return func(builder *Builder) *Builder {
		// Implementation would remove the scope
		return builder
	}
}

// WithoutGlobalScopes removes all global scopes
func WithoutGlobalScopes() ScopeFunc {
	return func(builder *Builder) *Builder {
		// Implementation would remove all scopes
		return builder
	}
}

// OnlyTrashed scope for soft deletes
func OnlyTrashed() ScopeFunc {
	return func(builder *Builder) *Builder {
		return builder.WhereNotNull("deleted_at")
	}
}

// WithTrashed scope for soft deletes
func WithTrashed() ScopeFunc {
	return func(builder *Builder) *Builder {
		// Implementation would include soft deleted records
		return builder
	}
}

// WithoutTrashed scope for soft deletes
func WithoutTrashed() ScopeFunc {
	return func(builder *Builder) *Builder {
		return builder.WhereNull("deleted_at")
	}
}
