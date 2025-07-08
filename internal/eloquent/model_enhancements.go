package eloquent

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Laravel-style Model Traits and Enhancements

// HasTimestamps trait for models with timestamps
type HasTimestamps struct {
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// GetCreatedAtColumn returns the created at column name
func (t *HasTimestamps) GetCreatedAtColumn() string {
	return "created_at"
}

// GetUpdatedAtColumn returns the updated at column name
func (t *HasTimestamps) GetUpdatedAtColumn() string {
	return "updated_at"
}

// HasSoftDeletes trait for models with soft deletes
type HasSoftDeletes struct {
	DeletedAt *time.Time `json:"deleted_at,omitempty" gorm:"index"`
	DeletedBy *string    `json:"deleted_by,omitempty" gorm:"type:char(26)"`
}

// GetDeletedAtColumn returns the deleted at column name
func (s *HasSoftDeletes) GetDeletedAtColumn() string {
	return "deleted_at"
}

// IsDeleted checks if the model is soft deleted
func (s *HasSoftDeletes) IsDeleted() bool {
	return s.DeletedAt != nil
}

// Restore restores a soft deleted model
func (s *HasSoftDeletes) Restore() {
	s.DeletedAt = nil
	s.DeletedBy = nil
}

// HasUUIDs trait for models with UUID primary keys
type HasUUIDs struct {
	ID string `json:"id" gorm:"primaryKey;type:char(36)"`
}

// HasULIDs trait for models with ULID primary keys (default in GoLaravel)
type HasULIDs struct {
	ID string `json:"id" gorm:"primaryKey;type:char(26)"`
}

// HasSlug trait for models with URL-friendly slugs
type HasSlug struct {
	Slug string `json:"slug" gorm:"unique;index"`
}

// GenerateSlug generates a slug from a title
func (s *HasSlug) GenerateSlug(title string) string {
	slug := strings.ToLower(title)
	slug = strings.ReplaceAll(slug, " ", "-")
	// Remove special characters (simplified)
	slug = strings.ReplaceAll(slug, "'", "")
	slug = strings.ReplaceAll(slug, "\"", "")
	return slug
}

// HasStatus trait for models with status field
type HasStatus struct {
	Status string `json:"status" gorm:"default:'active';index"`
}

// IsActive checks if the model is active
func (s *HasStatus) IsActive() bool {
	return s.Status == "active"
}

// IsInactive checks if the model is inactive
func (s *HasStatus) IsInactive() bool {
	return s.Status == "inactive"
}

// Activate activates the model
func (s *HasStatus) Activate() {
	s.Status = "active"
}

// Deactivate deactivates the model
func (s *HasStatus) Deactivate() {
	s.Status = "inactive"
}

// HasFactory trait for models with factory support
type HasFactory struct {
	factory Factory
}

// NewFactory creates a new factory for the model
func (f *HasFactory) NewFactory() Factory {
	return f.factory
}

// SetFactory sets the factory for the model
func (f *HasFactory) SetFactory(factory Factory) {
	f.factory = factory
}

// Notifiable trait for models that can receive notifications
type Notifiable struct {
	NotificationSettings map[string]interface{} `json:"notification_settings" gorm:"type:jsonb"`
}

// RouteNotificationForMail returns the email address for mail notifications
func (n *Notifiable) RouteNotificationForMail() string {
	// This would be implemented by specific models
	return ""
}

// RouteNotificationForSMS returns the phone number for SMS notifications
func (n *Notifiable) RouteNotificationForSMS() string {
	// This would be implemented by specific models
	return ""
}

// ModelBinding provides Laravel-style route model binding
type ModelBinding struct {
	RouteKeyName string
}

// GetRouteKeyName returns the route key name for model binding
func (mb *ModelBinding) GetRouteKeyName() string {
	if mb.RouteKeyName != "" {
		return mb.RouteKeyName
	}
	return "id"
}

// ResolveRouteBinding resolves a model instance from route binding
func (mb *ModelBinding) ResolveRouteBinding(value string, field string) (Model, error) {
	// This would be implemented by specific models with database access
	return nil, fmt.Errorf("route binding not implemented")
}

// ResolveChildRouteBinding resolves a child model from route binding
func (mb *ModelBinding) ResolveChildRouteBinding(childType string, value string, field string) (Model, error) {
	// This would be implemented by specific models
	return nil, fmt.Errorf("child route binding not implemented")
}

// Searchable trait for models with full-text search
type Searchable struct {
	SearchableFields []string
}

// GetSearchableFields returns the searchable fields
func (s *Searchable) GetSearchableFields() []string {
	return s.SearchableFields
}

// ToSearchableArray returns the searchable array representation
func (s *Searchable) ToSearchableArray() map[string]interface{} {
	// This would be implemented by specific models
	return make(map[string]interface{})
}

// Cacheable trait for models with caching support
type Cacheable struct {
	CacheKey    string
	CacheTTL    time.Duration
	CacheTags   []string
	CachePrefix string
}

// GetCacheKey returns the cache key for the model
func (c *Cacheable) GetCacheKey() string {
	if c.CacheKey != "" {
		return c.CacheKey
	}
	return "model_cache"
}

// GetCacheTTL returns the cache TTL
func (c *Cacheable) GetCacheTTL() time.Duration {
	if c.CacheTTL > 0 {
		return c.CacheTTL
	}
	return time.Hour // Default 1 hour
}

// GetCacheTags returns the cache tags
func (c *Cacheable) GetCacheTags() []string {
	return c.CacheTags
}

// FlushCache flushes the model cache
func (c *Cacheable) FlushCache() error {
	// This would integrate with the cache system
	return nil
}

// Auditable trait for models with audit trail
type Auditable struct {
	AuditEvents []string
	AuditExcept []string
}

// GetAuditEvents returns the events to audit
func (a *Auditable) GetAuditEvents() []string {
	if len(a.AuditEvents) > 0 {
		return a.AuditEvents
	}
	return []string{"created", "updated", "deleted"}
}

// GetAuditExcept returns the fields to exclude from audit
func (a *Auditable) GetAuditExcept() []string {
	return a.AuditExcept
}

// ShouldAuditEvent checks if an event should be audited
func (a *Auditable) ShouldAuditEvent(event string) bool {
	events := a.GetAuditEvents()
	for _, e := range events {
		if e == event {
			return true
		}
	}
	return false
}

// Versionable trait for models with versioning
type Versionable struct {
	Version     int       `json:"version" gorm:"default:1"`
	VersionedAt time.Time `json:"versioned_at"`
}

// IncrementVersion increments the model version
func (v *Versionable) IncrementVersion() {
	v.Version++
	v.VersionedAt = time.Now()
}

// GetVersion returns the current version
func (v *Versionable) GetVersion() int {
	return v.Version
}

// Translatable trait for models with translations
type Translatable struct {
	Locale           string                            `json:"locale" gorm:"default:'en'"`
	Translations     map[string]map[string]interface{} `json:"translations" gorm:"type:jsonb"`
	TranslatableKeys []string
}

// GetTranslatableKeys returns the translatable attributes
func (t *Translatable) GetTranslatableKeys() []string {
	return t.TranslatableKeys
}

// GetTranslation returns a translation for a key and locale
func (t *Translatable) GetTranslation(key string, locale string) interface{} {
	if t.Translations == nil {
		return nil
	}
	if localeTranslations, exists := t.Translations[locale]; exists {
		return localeTranslations[key]
	}
	return nil
}

// SetTranslation sets a translation for a key and locale
func (t *Translatable) SetTranslation(key string, locale string, value interface{}) {
	if t.Translations == nil {
		t.Translations = make(map[string]map[string]interface{})
	}
	if t.Translations[locale] == nil {
		t.Translations[locale] = make(map[string]interface{})
	}
	t.Translations[locale][key] = value
}

// Sortable trait for models with custom sorting
type Sortable struct {
	SortOrder int `json:"sort_order" gorm:"index"`
}

// GetSortOrder returns the sort order
func (s *Sortable) GetSortOrder() int {
	return s.SortOrder
}

// SetSortOrder sets the sort order
func (s *Sortable) SetSortOrder(order int) {
	s.SortOrder = order
}

// Taggable trait for models with tag support
type Taggable struct {
	Tags []string `json:"tags" gorm:"type:jsonb"`
}

// GetTags returns the tags
func (t *Taggable) GetTags() []string {
	return t.Tags
}

// SetTags sets the tags
func (t *Taggable) SetTags(tags []string) {
	t.Tags = tags
}

// AddTag adds a tag
func (t *Taggable) AddTag(tag string) {
	for _, existingTag := range t.Tags {
		if existingTag == tag {
			return // Tag already exists
		}
	}
	t.Tags = append(t.Tags, tag)
}

// RemoveTag removes a tag
func (t *Taggable) RemoveTag(tag string) {
	for i, existingTag := range t.Tags {
		if existingTag == tag {
			t.Tags = append(t.Tags[:i], t.Tags[i+1:]...)
			return
		}
	}
}

// HasTag checks if the model has a tag
func (t *Taggable) HasTag(tag string) bool {
	for _, existingTag := range t.Tags {
		if existingTag == tag {
			return true
		}
	}
	return false
}

// Enhanced Model Interface with Laravel patterns
type EnhancedModel interface {
	Model

	// Route model binding
	GetRouteKeyName() string
	ResolveRouteBinding(value string, field string) (Model, error)

	// Caching
	GetCacheKey() string
	FlushCache() error

	// Search
	ToSearchableArray() map[string]interface{}

	// Versioning
	GetVersion() int
	IncrementVersion()

	// Translations
	GetTranslation(key string, locale string) interface{}
	SetTranslation(key string, locale string, value interface{})
}

// ModelResolver provides Laravel-style model resolution
type ModelResolver struct {
	models map[string]reflect.Type
}

// NewModelResolver creates a new model resolver
func NewModelResolver() *ModelResolver {
	return &ModelResolver{
		models: make(map[string]reflect.Type),
	}
}

// Register registers a model type
func (mr *ModelResolver) Register(name string, modelType reflect.Type) {
	mr.models[name] = modelType
}

// Resolve resolves a model instance by name
func (mr *ModelResolver) Resolve(name string) (Model, error) {
	modelType, exists := mr.models[name]
	if !exists {
		return nil, fmt.Errorf("model %s not registered", name)
	}

	instance := reflect.New(modelType).Interface()
	if model, ok := instance.(Model); ok {
		return model, nil
	}

	return nil, fmt.Errorf("type %s does not implement Model interface", name)
}

// GetRegisteredModels returns all registered model names
func (mr *ModelResolver) GetRegisteredModels() []string {
	var names []string
	for name := range mr.models {
		names = append(names, name)
	}
	return names
}

// GlobalScopes provides Laravel-style global scopes
type GlobalScopes struct {
	scopes map[reflect.Type][]func(*Builder) *Builder
}

// NewGlobalScopes creates a new global scopes manager
func NewGlobalScopes() *GlobalScopes {
	return &GlobalScopes{
		scopes: make(map[reflect.Type][]func(*Builder) *Builder),
	}
}

// Add adds a global scope for a model type
func (gs *GlobalScopes) Add(modelType reflect.Type, scope func(*Builder) *Builder) {
	if gs.scopes[modelType] == nil {
		gs.scopes[modelType] = []func(*Builder) *Builder{}
	}
	gs.scopes[modelType] = append(gs.scopes[modelType], scope)
}

// Apply applies all global scopes for a model type
func (gs *GlobalScopes) Apply(builder *Builder, modelType reflect.Type) *Builder {
	scopes := gs.scopes[modelType]
	for _, scope := range scopes {
		builder = scope(builder)
	}
	return builder
}

// Remove removes all global scopes for a model type
func (gs *GlobalScopes) Remove(modelType reflect.Type) {
	delete(gs.scopes, modelType)
}

// ModelEvents provides Laravel-style model events
type ModelEvents struct {
	listeners map[string][]func(Model) error
}

// NewModelEvents creates a new model events manager
func NewModelEvents() *ModelEvents {
	return &ModelEvents{
		listeners: make(map[string][]func(Model) error),
	}
}

// Listen adds an event listener
func (me *ModelEvents) Listen(event string, listener func(Model) error) {
	if me.listeners[event] == nil {
		me.listeners[event] = []func(Model) error{}
	}
	me.listeners[event] = append(me.listeners[event], listener)
}

// Fire fires an event
func (me *ModelEvents) Fire(event string, model Model) error {
	listeners := me.listeners[event]
	for _, listener := range listeners {
		if err := listener(model); err != nil {
			return err
		}
	}
	return nil
}

// GetListeners returns all listeners for an event
func (me *ModelEvents) GetListeners(event string) []func(Model) error {
	return me.listeners[event]
}

// Laravel-style Query Scopes

// ScopeActive adds an active scope
func ScopeActive(builder *Builder) *Builder {
	return builder.Where("status", "=", "active")
}

// ScopeInactive adds an inactive scope
func ScopeInactive(builder *Builder) *Builder {
	return builder.Where("status", "=", "inactive")
}

// ScopePublished adds a published scope
func ScopePublished(builder *Builder) *Builder {
	return builder.Where("published", "=", true)
}

// ScopeDraft adds a draft scope
func ScopeDraft(builder *Builder) *Builder {
	return builder.Where("status", "=", "draft")
}

// ScopeRecent adds a recent scope (last 30 days)
func ScopeRecent(builder *Builder) *Builder {
	thirtyDaysAgo := time.Now().AddDate(0, 0, -30)
	return builder.Where("created_at", ">=", thirtyDaysAgo)
}

// ScopePopular adds a popular scope
func ScopePopular(builder *Builder) *Builder {
	return builder.Where("view_count", ">", 100).OrderBy("view_count", "desc")
}

// ScopeByUser adds a user scope
func ScopeByUser(userID string) func(*Builder) *Builder {
	return func(builder *Builder) *Builder {
		return builder.Where("user_id", "=", userID)
	}
}

// ScopeByDateRange adds a date range scope
func ScopeByDateRange(column string, start, end time.Time) func(*Builder) *Builder {
	return func(builder *Builder) *Builder {
		return builder.WhereBetween(column, []interface{}{start, end})
	}
}

// ScopeSearch adds a search scope
func ScopeSearch(term string, columns ...string) func(*Builder) *Builder {
	return func(builder *Builder) *Builder {
		if term == "" {
			return builder
		}

		if len(columns) == 0 {
			columns = []string{"name", "title", "description"}
		}

		searchTerm := "%" + term + "%"

		// Build OR conditions for each column
		for i, column := range columns {
			if i == 0 {
				builder = builder.Where(column, "LIKE", searchTerm)
			} else {
				builder = builder.OrWhere(column, "LIKE", searchTerm)
			}
		}

		return builder
	}
}

// ScopeWithTrashed includes soft deleted records
func ScopeWithTrashed(builder *Builder) *Builder {
	// This would remove the soft delete global scope
	return builder.WithoutGlobalScope("soft_delete")
}

// ScopeOnlyTrashed shows only soft deleted records
func ScopeOnlyTrashed(builder *Builder) *Builder {
	return builder.WithoutGlobalScope("soft_delete").WhereNotNull("deleted_at")
}

// Global instances
var (
	globalModelResolver = NewModelResolver()
	globalGlobalScopes  = NewGlobalScopes()
	globalModelEvents   = NewModelEvents()
)

// Global helper functions

// RegisterModel registers a model globally
func RegisterModel(name string, modelType reflect.Type) {
	globalModelResolver.Register(name, modelType)
}

// ResolveModel resolves a model by name globally
func ResolveModel(name string) (Model, error) {
	return globalModelResolver.Resolve(name)
}

// AddGlobalScope adds a global scope globally
func AddGlobalScope(modelType reflect.Type, scope func(*Builder) *Builder) {
	globalGlobalScopes.Add(modelType, scope)
}

// ListenModelEvent adds a model event listener globally
func ListenModelEvent(event string, listener func(Model) error) {
	globalModelEvents.Listen(event, listener)
}

// FireModelEvent fires a model event globally
func FireModelEvent(event string, model Model) error {
	return globalModelEvents.Fire(event, model)
}
