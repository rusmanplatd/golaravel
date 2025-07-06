package eloquent

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Scope represents a query scope
type Scope interface {
	Apply(db *gorm.DB, model interface{}) *gorm.DB
}

// Note: ScopeFunc is already defined in model.go

// GlobalScope represents a global scope that is automatically applied
type GlobalScope interface {
	Scope
	GetName() string
}

// LocalScope represents a local scope that can be called explicitly
type LocalScope interface {
	Scope
	GetName() string
}

// ScopeManager manages scopes for models
type ScopeManager struct {
	globalScopes map[reflect.Type][]GlobalScope
	localScopes  map[reflect.Type]map[string]LocalScope
}

// NewScopeManager creates a new scope manager
func NewScopeManager() *ScopeManager {
	return &ScopeManager{
		globalScopes: make(map[reflect.Type][]GlobalScope),
		localScopes:  make(map[reflect.Type]map[string]LocalScope),
	}
}

// AddGlobalScope adds a global scope to a model
func (sm *ScopeManager) AddGlobalScope(modelType reflect.Type, scope GlobalScope) {
	if sm.globalScopes[modelType] == nil {
		sm.globalScopes[modelType] = []GlobalScope{}
	}
	sm.globalScopes[modelType] = append(sm.globalScopes[modelType], scope)
}

// AddLocalScope adds a local scope to a model
func (sm *ScopeManager) AddLocalScope(modelType reflect.Type, scope LocalScope) {
	if sm.localScopes[modelType] == nil {
		sm.localScopes[modelType] = make(map[string]LocalScope)
	}
	sm.localScopes[modelType][scope.GetName()] = scope
}

// ApplyGlobalScopes applies all global scopes to a query
func (sm *ScopeManager) ApplyGlobalScopes(db *gorm.DB, model interface{}) *gorm.DB {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	scopes := sm.globalScopes[modelType]
	for _, scope := range scopes {
		db = scope.Apply(db, model)
	}

	return db
}

// ApplyLocalScope applies a specific local scope to a query
func (sm *ScopeManager) ApplyLocalScope(db *gorm.DB, model interface{}, scopeName string, args ...interface{}) *gorm.DB {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	scopes := sm.localScopes[modelType]
	if scope, exists := scopes[scopeName]; exists {
		return scope.Apply(db, model)
	}

	return db
}

// GetLocalScopes returns all local scopes for a model
func (sm *ScopeManager) GetLocalScopes(modelType reflect.Type) map[string]LocalScope {
	return sm.localScopes[modelType]
}

// RemoveGlobalScope removes a global scope from a model
func (sm *ScopeManager) RemoveGlobalScope(modelType reflect.Type, scopeName string) {
	scopes := sm.globalScopes[modelType]
	for i, scope := range scopes {
		if scope.GetName() == scopeName {
			sm.globalScopes[modelType] = append(scopes[:i], scopes[i+1:]...)
			break
		}
	}
}

// WithoutGlobalScope creates a query without a specific global scope
func (sm *ScopeManager) WithoutGlobalScope(db *gorm.DB, model interface{}, scopeName string) *gorm.DB {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	scopes := sm.globalScopes[modelType]
	for _, scope := range scopes {
		if scope.GetName() != scopeName {
			db = scope.Apply(db, model)
		}
	}

	return db
}

// WithoutGlobalScopes creates a query without any global scopes
func (sm *ScopeManager) WithoutGlobalScopes(db *gorm.DB, model interface{}) *gorm.DB {
	// Return the query without applying any global scopes
	return db
}

// Built-in Global Scopes

// SoftDeleteScope implements soft delete functionality
type SoftDeleteScope struct{}

func (s *SoftDeleteScope) GetName() string {
	return "soft_delete"
}

func (s *SoftDeleteScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	// Check if model has deleted_at field
	modelValue := reflect.ValueOf(model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	if modelValue.Kind() == reflect.Struct {
		deletedAtField := modelValue.FieldByName("DeletedAt")
		if deletedAtField.IsValid() {
			return db.Where("deleted_at IS NULL")
		}
	}

	return db
}

// ActiveScope filters only active records
type ActiveScope struct{}

func (s *ActiveScope) GetName() string {
	return "active"
}

func (s *ActiveScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("active = ?", true)
}

// PublishedScope filters only published records
type PublishedScope struct{}

func (s *PublishedScope) GetName() string {
	return "published"
}

func (s *PublishedScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("published = ?", true)
}

// TenantScope filters records by tenant
type TenantScope struct {
	tenantID string
}

func NewTenantScope(tenantID string) *TenantScope {
	return &TenantScope{tenantID: tenantID}
}

func (s *TenantScope) GetName() string {
	return "tenant"
}

func (s *TenantScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("tenant_id = ?", s.tenantID)
}

// Built-in Local Scopes

// WhereActiveScope filters active records
type WhereActiveScope struct{}

func (s *WhereActiveScope) GetName() string {
	return "active"
}

func (s *WhereActiveScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("active = ?", true)
}

// WhereInactiveScope filters inactive records
type WhereInactiveScope struct{}

func (s *WhereInactiveScope) GetName() string {
	return "inactive"
}

func (s *WhereInactiveScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("active = ?", false)
}

// WherePublishedScope filters published records
type WherePublishedScope struct{}

func (s *WherePublishedScope) GetName() string {
	return "published"
}

func (s *WherePublishedScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("published = ?", true)
}

// WhereDraftScope filters draft records
type WhereDraftScope struct{}

func (s *WhereDraftScope) GetName() string {
	return "draft"
}

func (s *WhereDraftScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("status = ?", "draft")
}

// WhereRecentScope filters recent records
type WhereRecentScope struct {
	days int
}

func NewWhereRecentScope(days int) *WhereRecentScope {
	return &WhereRecentScope{days: days}
}

func (s *WhereRecentScope) GetName() string {
	return "recent"
}

func (s *WhereRecentScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	since := time.Now().AddDate(0, 0, -s.days)
	return db.Where("created_at >= ?", since)
}

// WherePopularScope filters popular records
type WherePopularScope struct {
	threshold int
}

func NewWherePopularScope(threshold int) *WherePopularScope {
	return &WherePopularScope{threshold: threshold}
}

func (s *WherePopularScope) GetName() string {
	return "popular"
}

func (s *WherePopularScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Where("view_count >= ?", s.threshold)
}

// OrderByScope adds ordering to queries
type OrderByScope struct {
	column    string
	direction string
}

func NewOrderByScope(column, direction string) *OrderByScope {
	return &OrderByScope{
		column:    column,
		direction: direction,
	}
}

func (s *OrderByScope) GetName() string {
	return fmt.Sprintf("order_by_%s_%s", s.column, s.direction)
}

func (s *OrderByScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	return db.Order(fmt.Sprintf("%s %s", s.column, s.direction))
}

// SearchScope adds search functionality
type SearchScope struct {
	term    string
	columns []string
}

func NewSearchScope(term string, columns []string) *SearchScope {
	return &SearchScope{
		term:    term,
		columns: columns,
	}
}

func (s *SearchScope) GetName() string {
	return "search"
}

func (s *SearchScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	if s.term == "" {
		return db
	}

	searchTerm := "%" + s.term + "%"

	if len(s.columns) == 0 {
		return db.Where("name LIKE ?", searchTerm)
	}

	var conditions []string
	var args []interface{}

	for _, column := range s.columns {
		conditions = append(conditions, fmt.Sprintf("%s LIKE ?", column))
		args = append(args, searchTerm)
	}

	whereClause := strings.Join(conditions, " OR ")
	return db.Where(whereClause, args...)
}

// FilterScope adds dynamic filtering
type FilterScope struct {
	filters map[string]interface{}
}

func NewFilterScope(filters map[string]interface{}) *FilterScope {
	return &FilterScope{filters: filters}
}

func (s *FilterScope) GetName() string {
	return "filter"
}

func (s *FilterScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	for column, value := range s.filters {
		if value != nil && value != "" {
			db = db.Where(fmt.Sprintf("%s = ?", column), value)
		}
	}
	return db
}

// DateRangeScope filters records within a date range
type DateRangeScope struct {
	column string
	from   *time.Time
	to     *time.Time
}

func NewDateRangeScope(column string, from, to *time.Time) *DateRangeScope {
	return &DateRangeScope{
		column: column,
		from:   from,
		to:     to,
	}
}

func (s *DateRangeScope) GetName() string {
	return fmt.Sprintf("date_range_%s", s.column)
}

func (s *DateRangeScope) Apply(db *gorm.DB, model interface{}) *gorm.DB {
	if s.from != nil {
		db = db.Where(fmt.Sprintf("%s >= ?", s.column), s.from)
	}
	if s.to != nil {
		db = db.Where(fmt.Sprintf("%s <= ?", s.column), s.to)
	}
	return db
}

// ScopeRegistry manages scope registration and application
type ScopeRegistry struct {
	manager *ScopeManager
}

// NewScopeRegistry creates a new scope registry
func NewScopeRegistry() *ScopeRegistry {
	return &ScopeRegistry{
		manager: NewScopeManager(),
	}
}

// RegisterGlobalScope registers a global scope for a model
func (sr *ScopeRegistry) RegisterGlobalScope(model interface{}, scope GlobalScope) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	sr.manager.AddGlobalScope(modelType, scope)
}

// RegisterLocalScope registers a local scope for a model
func (sr *ScopeRegistry) RegisterLocalScope(model interface{}, scope LocalScope) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	sr.manager.AddLocalScope(modelType, scope)
}

// RegisterBuiltInScopes registers commonly used scopes
func (sr *ScopeRegistry) RegisterBuiltInScopes(model interface{}) {
	// Register common local scopes
	sr.RegisterLocalScope(model, &WhereActiveScope{})
	sr.RegisterLocalScope(model, &WhereInactiveScope{})
	sr.RegisterLocalScope(model, &WherePublishedScope{})
	sr.RegisterLocalScope(model, &WhereDraftScope{})
	sr.RegisterLocalScope(model, NewWhereRecentScope(7))    // Recent 7 days
	sr.RegisterLocalScope(model, NewWherePopularScope(100)) // Popular with 100+ views
}

// ApplyGlobalScopes applies global scopes to a query
func (sr *ScopeRegistry) ApplyGlobalScopes(db *gorm.DB, model interface{}) *gorm.DB {
	return sr.manager.ApplyGlobalScopes(db, model)
}

// ApplyLocalScope applies a local scope to a query
func (sr *ScopeRegistry) ApplyLocalScope(db *gorm.DB, model interface{}, scopeName string, args ...interface{}) *gorm.DB {
	return sr.manager.ApplyLocalScope(db, model, scopeName, args...)
}

// WithoutGlobalScope creates a query without a specific global scope
func (sr *ScopeRegistry) WithoutGlobalScope(db *gorm.DB, model interface{}, scopeName string) *gorm.DB {
	return sr.manager.WithoutGlobalScope(db, model, scopeName)
}

// WithoutGlobalScopes creates a query without any global scopes
func (sr *ScopeRegistry) WithoutGlobalScopes(db *gorm.DB, model interface{}) *gorm.DB {
	return sr.manager.WithoutGlobalScopes(db, model)
}

// Global scope registry
var globalScopeRegistry = NewScopeRegistry()

// RegisterGlobalScope registers a global scope globally
func RegisterGlobalScope(model interface{}, scope GlobalScope) {
	globalScopeRegistry.RegisterGlobalScope(model, scope)
}

// RegisterLocalScope registers a local scope globally
func RegisterLocalScope(model interface{}, scope LocalScope) {
	globalScopeRegistry.RegisterLocalScope(model, scope)
}

// RegisterBuiltInScopes registers built-in scopes globally
func RegisterBuiltInScopes(model interface{}) {
	globalScopeRegistry.RegisterBuiltInScopes(model)
}

// ApplyGlobalScopes applies global scopes globally
func ApplyGlobalScopes(db *gorm.DB, model interface{}) *gorm.DB {
	return globalScopeRegistry.ApplyGlobalScopes(db, model)
}

// ApplyLocalScope applies a local scope globally
func ApplyLocalScope(db *gorm.DB, model interface{}, scopeName string, args ...interface{}) *gorm.DB {
	return globalScopeRegistry.ApplyLocalScope(db, model, scopeName, args...)
}

// Note: WithoutGlobalScope and WithoutGlobalScopes are already defined in model.go

// ScopedModel represents a model that can have scopes applied
type ScopedModel interface {
	// GetGlobalScopes returns the global scopes for this model
	GetGlobalScopes() []GlobalScope

	// GetLocalScopes returns the local scopes for this model
	GetLocalScopes() map[string]LocalScope
}

// Scopable provides scope functionality to models
type Scopable struct {
	globalScopes []GlobalScope
	localScopes  map[string]LocalScope
}

// NewScopable creates a new scopable instance
func NewScopable() *Scopable {
	return &Scopable{
		globalScopes: []GlobalScope{},
		localScopes:  make(map[string]LocalScope),
	}
}

// AddGlobalScope adds a global scope
func (s *Scopable) AddGlobalScope(scope GlobalScope) {
	s.globalScopes = append(s.globalScopes, scope)
}

// AddLocalScope adds a local scope
func (s *Scopable) AddLocalScope(scope LocalScope) {
	s.localScopes[scope.GetName()] = scope
}

// GetGlobalScopes returns global scopes
func (s *Scopable) GetGlobalScopes() []GlobalScope {
	return s.globalScopes
}

// GetLocalScopes returns local scopes
func (s *Scopable) GetLocalScopes() map[string]LocalScope {
	return s.localScopes
}

// Note: ApplyScopes and ApplyLocalScope methods for Builder integration
// are implemented in builder.go to avoid circular dependencies

// Helper functions for creating common scopes

// Active creates an active scope
func Active() LocalScope {
	return &WhereActiveScope{}
}

// Inactive creates an inactive scope
func Inactive() LocalScope {
	return &WhereInactiveScope{}
}

// Published creates a published scope
func Published() LocalScope {
	return &WherePublishedScope{}
}

// Draft creates a draft scope
func Draft() LocalScope {
	return &WhereDraftScope{}
}

// Recent creates a recent scope
func Recent(days int) LocalScope {
	return NewWhereRecentScope(days)
}

// Popular creates a popular scope
func Popular(threshold int) LocalScope {
	return NewWherePopularScope(threshold)
}

// OrderBy creates an order by scope
func OrderBy(column, direction string) LocalScope {
	return NewOrderByScope(column, direction)
}

// Search creates a search scope
func Search(term string, columns []string) LocalScope {
	return NewSearchScope(term, columns)
}

// Filter creates a filter scope
func Filter(filters map[string]interface{}) LocalScope {
	return NewFilterScope(filters)
}

// DateRange creates a date range scope
func DateRange(column string, from, to *time.Time) LocalScope {
	return NewDateRangeScope(column, from, to)
}
