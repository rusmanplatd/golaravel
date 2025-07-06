package eloquent

import (
	"reflect"
	"strings"
	"time"
)

// Scope represents a query scope function
type Scope func(*Builder) *Builder

// GlobalScope represents a global scope that applies to all queries
type GlobalScope interface {
	Apply(*Builder, Model) *Builder
	Extend(*Builder)
}

// ScopeManager manages query scopes
type ScopeManager struct {
	globalScopes map[string]GlobalScope
	localScopes  map[string]Scope
	model        Model
}

// NewScopeManager creates a new scope manager
func NewScopeManager(model Model) *ScopeManager {
	return &ScopeManager{
		globalScopes: make(map[string]GlobalScope),
		localScopes:  make(map[string]Scope),
		model:        model,
	}
}

// AddGlobalScope adds a global scope
func (sm *ScopeManager) AddGlobalScope(identifier string, scope GlobalScope) {
	sm.globalScopes[identifier] = scope
}

// RemoveGlobalScope removes a global scope
func (sm *ScopeManager) RemoveGlobalScope(identifier string) {
	delete(sm.globalScopes, identifier)
}

// AddLocalScope adds a local scope
func (sm *ScopeManager) AddLocalScope(name string, scope Scope) {
	sm.localScopes[name] = scope
}

// ApplyGlobalScopes applies all global scopes to a builder
func (sm *ScopeManager) ApplyGlobalScopes(builder *Builder) *Builder {
	for _, scope := range sm.globalScopes {
		builder = scope.Apply(builder, sm.model)
	}
	return builder
}

// ApplyScope applies a specific scope to a builder
func (sm *ScopeManager) ApplyScope(builder *Builder, name string, args ...interface{}) *Builder {
	if scope, exists := sm.localScopes[name]; exists {
		return scope(builder)
	}

	// Try to call scope method on model
	return sm.callModelScope(builder, name, args...)
}

// callModelScope calls a scope method on the model
func (sm *ScopeManager) callModelScope(builder *Builder, name string, args ...interface{}) *Builder {
	methodName := "Scope" + strings.Title(name)

	modelValue := reflect.ValueOf(sm.model)
	method := modelValue.MethodByName(methodName)

	if !method.IsValid() {
		return builder
	}

	// Prepare arguments
	methodArgs := []reflect.Value{reflect.ValueOf(builder)}
	for _, arg := range args {
		methodArgs = append(methodArgs, reflect.ValueOf(arg))
	}

	// Call the method
	results := method.Call(methodArgs)
	if len(results) > 0 {
		if builder, ok := results[0].Interface().(*Builder); ok {
			return builder
		}
	}

	return builder
}

// HasGlobalScope checks if a global scope exists
func (sm *ScopeManager) HasGlobalScope(identifier string) bool {
	_, exists := sm.globalScopes[identifier]
	return exists
}

// HasLocalScope checks if a local scope exists
func (sm *ScopeManager) HasLocalScope(name string) bool {
	_, exists := sm.localScopes[name]
	return exists
}

// GetGlobalScopes returns all global scopes
func (sm *ScopeManager) GetGlobalScopes() map[string]GlobalScope {
	return sm.globalScopes
}

// GetLocalScopes returns all local scopes
func (sm *ScopeManager) GetLocalScopes() map[string]Scope {
	return sm.localScopes
}

// Built-in Global Scopes

// SoftDeleteScope implements soft delete functionality
type SoftDeleteScope struct{}

// Apply applies the soft delete scope
func (s *SoftDeleteScope) Apply(builder *Builder, model Model) *Builder {
	if model.IsSoftDeleteEnabled() {
		return builder.WhereNull(model.GetDeletedAtColumn())
	}
	return builder
}

// Extend extends the builder with soft delete methods
func (s *SoftDeleteScope) Extend(builder *Builder) {
	// Add withTrashed, onlyTrashed, withoutTrashed methods
	builder.Macro("withTrashed", func(b *Builder, args ...interface{}) *Builder {
		return b.WithoutGlobalScope("soft_delete")
	})

	builder.Macro("onlyTrashed", func(b *Builder, args ...interface{}) *Builder {
		return b.WithoutGlobalScope("soft_delete").WhereNotNull(b.model.GetDeletedAtColumn())
	})

	builder.Macro("withoutTrashed", func(b *Builder, args ...interface{}) *Builder {
		return b.WhereNull(b.model.GetDeletedAtColumn())
	})
}

// TenantScope implements multi-tenancy
type TenantScope struct {
	TenantID string
	Column   string
}

// NewTenantScope creates a new tenant scope
func NewTenantScope(tenantID, column string) *TenantScope {
	if column == "" {
		column = "tenant_id"
	}
	return &TenantScope{
		TenantID: tenantID,
		Column:   column,
	}
}

// Apply applies the tenant scope
func (s *TenantScope) Apply(builder *Builder, model Model) *Builder {
	return builder.Where(s.Column, "=", s.TenantID)
}

// Extend extends the builder with tenant methods
func (s *TenantScope) Extend(builder *Builder) {
	builder.Macro("withoutTenant", func(b *Builder, args ...interface{}) *Builder {
		return b.WithoutGlobalScope("tenant")
	})

	builder.Macro("forTenant", func(b *Builder, args ...interface{}) *Builder {
		if len(args) > 0 {
			return b.WithoutGlobalScope("tenant").Where(s.Column, "=", args[0])
		}
		return b
	})
}

// PublishedScope implements published/draft functionality
type PublishedScope struct {
	Column string
}

// NewPublishedScope creates a new published scope
func NewPublishedScope(column string) *PublishedScope {
	if column == "" {
		column = "published_at"
	}
	return &PublishedScope{Column: column}
}

// Apply applies the published scope
func (s *PublishedScope) Apply(builder *Builder, model Model) *Builder {
	return builder.WhereNotNull(s.Column).Where(s.Column, "<=", time.Now())
}

// Extend extends the builder with published methods
func (s *PublishedScope) Extend(builder *Builder) {
	builder.Macro("withDrafts", func(b *Builder, args ...interface{}) *Builder {
		return b.WithoutGlobalScope("published")
	})

	builder.Macro("onlyDrafts", func(b *Builder, args ...interface{}) *Builder {
		return b.WithoutGlobalScope("published").WhereNull(s.Column)
	})

	builder.Macro("published", func(b *Builder, args ...interface{}) *Builder {
		return b.WhereNotNull(s.Column).Where(s.Column, "<=", time.Now())
	})

	builder.Macro("publishedAt", func(b *Builder, args ...interface{}) *Builder {
		if len(args) > 0 {
			return b.Where(s.Column, "=", args[0])
		}
		return b
	})
}

// ActiveScope implements active/inactive functionality
type ActiveScope struct {
	Column string
}

// NewActiveScope creates a new active scope
func NewActiveScope(column string) *ActiveScope {
	if column == "" {
		column = "is_active"
	}
	return &ActiveScope{Column: column}
}

// Apply applies the active scope
func (s *ActiveScope) Apply(builder *Builder, model Model) *Builder {
	return builder.Where(s.Column, "=", true)
}

// Extend extends the builder with active methods
func (s *ActiveScope) Extend(builder *Builder) {
	builder.Macro("withInactive", func(b *Builder, args ...interface{}) *Builder {
		return b.WithoutGlobalScope("active")
	})

	builder.Macro("onlyInactive", func(b *Builder, args ...interface{}) *Builder {
		return b.WithoutGlobalScope("active").Where(s.Column, "=", false)
	})

	builder.Macro("active", func(b *Builder, args ...interface{}) *Builder {
		return b.Where(s.Column, "=", true)
	})

	builder.Macro("inactive", func(b *Builder, args ...interface{}) *Builder {
		return b.Where(s.Column, "=", false)
	})
}

// Common Local Scopes

// OfType scope for filtering by type
func OfType(modelType string) Scope {
	return func(builder *Builder) *Builder {
		return builder.Where("type", "=", modelType)
	}
}

// Popular scope for popular items
func Popular(threshold int) Scope {
	return func(builder *Builder) *Builder {
		return builder.Where("views", ">=", threshold).OrderByDesc("views")
	}
}

// Recent scope for recent items
func Recent(days int) Scope {
	return func(builder *Builder) *Builder {
		since := time.Now().AddDate(0, 0, -days)
		return builder.Where("created_at", ">=", since)
	}
}

// ByStatus scope for filtering by status
func ByStatus(status string) Scope {
	return func(builder *Builder) *Builder {
		return builder.Where("status", "=", status)
	}
}

// ByUser scope for filtering by user
func ByUser(userID interface{}) Scope {
	return func(builder *Builder) *Builder {
		return builder.Where("user_id", "=", userID)
	}
}

// WithinDateRange scope for date range filtering
func WithinDateRange(start, end time.Time, column string) Scope {
	if column == "" {
		column = "created_at"
	}
	return func(builder *Builder) *Builder {
		return builder.WhereBetween(column, []interface{}{start, end})
	}
}

// Search scope for text search
func Search(query, column string) Scope {
	if column == "" {
		column = "name"
	}
	return func(builder *Builder) *Builder {
		return builder.Where(column, "like", "%"+query+"%")
	}
}

// OrderByPopularity scope for ordering by popularity
func OrderByPopularity() Scope {
	return func(builder *Builder) *Builder {
		return builder.OrderByDesc("views").OrderByDesc("likes").OrderByDesc("shares")
	}
}

// WithRelated scope for eager loading relationships
func WithRelated(relations ...string) Scope {
	return func(builder *Builder) *Builder {
		return builder.With(relations...)
	}
}

// Paginated scope for pagination
func Paginated(page, perPage int) Scope {
	return func(builder *Builder) *Builder {
		return builder.ForPage(page, perPage)
	}
}

// Limited scope for limiting results
func Limited(limit int) Scope {
	return func(builder *Builder) *Builder {
		return builder.Limit(limit)
	}
}

// Ordered scope for custom ordering
func Ordered(column, direction string) Scope {
	return func(builder *Builder) *Builder {
		return builder.OrderBy(column, direction)
	}
}

// Grouped scope for grouping
func Grouped(columns ...string) Scope {
	return func(builder *Builder) *Builder {
		return builder.GroupBy(columns...)
	}
}

// Having scope for having clauses
func Having(column, operator string, value interface{}) Scope {
	return func(builder *Builder) *Builder {
		return builder.Having(column, operator, value)
	}
}

// Distinct scope for distinct results
func Distinct() Scope {
	return func(builder *Builder) *Builder {
		return builder.Distinct()
	}
}

// Random scope for random ordering
func Random() Scope {
	return func(builder *Builder) *Builder {
		return builder.InRandomOrder()
	}
}

// ScopeBuilder helps build complex scopes
type ScopeBuilder struct {
	scopes []Scope
}

// NewScopeBuilder creates a new scope builder
func NewScopeBuilder() *ScopeBuilder {
	return &ScopeBuilder{
		scopes: []Scope{},
	}
}

// Add adds a scope to the builder
func (sb *ScopeBuilder) Add(scope Scope) *ScopeBuilder {
	sb.scopes = append(sb.scopes, scope)
	return sb
}

// When conditionally adds a scope
func (sb *ScopeBuilder) When(condition bool, scope Scope) *ScopeBuilder {
	if condition {
		sb.scopes = append(sb.scopes, scope)
	}
	return sb
}

// Unless conditionally adds a scope when condition is false
func (sb *ScopeBuilder) Unless(condition bool, scope Scope) *ScopeBuilder {
	if !condition {
		sb.scopes = append(sb.scopes, scope)
	}
	return sb
}

// Build builds the final scope
func (sb *ScopeBuilder) Build() Scope {
	return func(builder *Builder) *Builder {
		for _, scope := range sb.scopes {
			builder = scope(builder)
		}
		return builder
	}
}

// Utility functions for creating scopes

// CreateDateScope creates a date-based scope
func CreateDateScope(column, operator string, date time.Time) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereDate(column, operator, date)
	}
}

// CreateTimeScope creates a time-based scope
func CreateTimeScope(column, operator string, timeValue time.Time) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereTime(column, operator, timeValue)
	}
}

// CreateYearScope creates a year-based scope
func CreateYearScope(column string, year int) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereYear(column, "=", year)
	}
}

// CreateMonthScope creates a month-based scope
func CreateMonthScope(column string, month int) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereMonth(column, "=", month)
	}
}

// CreateDayScope creates a day-based scope
func CreateDayScope(column string, day int) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereDay(column, "=", day)
	}
}

// CreateBetweenScope creates a between scope
func CreateBetweenScope(column string, values []interface{}) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereBetween(column, values)
	}
}

// CreateInScope creates an IN scope
func CreateInScope(column string, values []interface{}) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereIn(column, values)
	}
}

// CreateNotInScope creates a NOT IN scope
func CreateNotInScope(column string, values []interface{}) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereNotIn(column, values)
	}
}

// CreateNullScope creates a NULL scope
func CreateNullScope(column string) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereNull(column)
	}
}

// CreateNotNullScope creates a NOT NULL scope
func CreateNotNullScope(column string) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereNotNull(column)
	}
}

// CreateRawScope creates a raw SQL scope
func CreateRawScope(sql string, bindings ...interface{}) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereRaw(sql, bindings...)
	}
}

// CreateExistsScope creates an EXISTS scope
func CreateExistsScope(callback func(*Builder)) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereExists(callback)
	}
}

// CreateNotExistsScope creates a NOT EXISTS scope
func CreateNotExistsScope(callback func(*Builder)) Scope {
	return func(builder *Builder) *Builder {
		return builder.WhereNotExists(callback)
	}
}

// Advanced scope combinations

// CombineScopes combines multiple scopes with AND logic
func CombineScopes(scopes ...Scope) Scope {
	return func(builder *Builder) *Builder {
		for _, scope := range scopes {
			builder = scope(builder)
		}
		return builder
	}
}

// CombineScopesOr combines multiple scopes with OR logic
func CombineScopesOr(scopes ...Scope) Scope {
	return func(builder *Builder) *Builder {
		if len(scopes) == 0 {
			return builder
		}

		// Apply first scope normally
		builder = scopes[0](builder)

		// Apply remaining scopes with OR
		for i := 1; i < len(scopes); i++ {
			// This would require more complex query building
			// For now, just apply the scope
			builder = scopes[i](builder)
		}

		return builder
	}
}

// ConditionalScope applies a scope based on a condition
func ConditionalScope(condition bool, scope Scope) Scope {
	return func(builder *Builder) *Builder {
		if condition {
			return scope(builder)
		}
		return builder
	}
}

// DynamicScope creates a scope from a map of conditions
func DynamicScope(conditions map[string]interface{}) Scope {
	return func(builder *Builder) *Builder {
		for column, value := range conditions {
			if value != nil {
				builder = builder.Where(column, "=", value)
			} else {
				builder = builder.WhereNull(column)
			}
		}
		return builder
	}
}

// FilterScope creates a scope from filter parameters
func FilterScope(filters map[string]interface{}) Scope {
	return func(builder *Builder) *Builder {
		for key, value := range filters {
			switch v := value.(type) {
			case string:
				if v != "" {
					if strings.Contains(v, "%") {
						builder = builder.Where(key, "like", v)
					} else {
						builder = builder.Where(key, "=", v)
					}
				}
			case []interface{}:
				if len(v) > 0 {
					builder = builder.WhereIn(key, v)
				}
			case map[string]interface{}:
				// Handle range filters
				if min, hasMin := v["min"]; hasMin {
					builder = builder.Where(key, ">=", min)
				}
				if max, hasMax := v["max"]; hasMax {
					builder = builder.Where(key, "<=", max)
				}
			default:
				if v != nil {
					builder = builder.Where(key, "=", v)
				}
			}
		}
		return builder
	}
}

// SortScope creates a sorting scope
func SortScope(sorts []map[string]string) Scope {
	return func(builder *Builder) *Builder {
		for _, sort := range sorts {
			if column, hasColumn := sort["column"]; hasColumn {
				direction := "ASC"
				if dir, hasDir := sort["direction"]; hasDir {
					direction = strings.ToUpper(dir)
				}
				builder = builder.OrderBy(column, direction)
			}
		}
		return builder
	}
}

// Example model scopes (these would be defined on specific models)

// UserScopes example scopes for a User model
type UserScopes struct{}

// ScopeActive filters active users
func (us *UserScopes) ScopeActive(builder *Builder) *Builder {
	return builder.Where("is_active", "=", true)
}

// ScopeVerified filters verified users
func (us *UserScopes) ScopeVerified(builder *Builder) *Builder {
	return builder.WhereNotNull("email_verified_at")
}

// ScopeAdmins filters admin users
func (us *UserScopes) ScopeAdmins(builder *Builder) *Builder {
	return builder.Where("role", "=", "admin")
}

// ScopeCreatedAfter filters users created after a date
func (us *UserScopes) ScopeCreatedAfter(builder *Builder, date time.Time) *Builder {
	return builder.Where("created_at", ">", date)
}

// ScopeWithEmail filters users with a specific email pattern
func (us *UserScopes) ScopeWithEmail(builder *Builder, pattern string) *Builder {
	return builder.Where("email", "like", pattern)
}

// PostScopes example scopes for a Post model
type PostScopes struct{}

// ScopePublished filters published posts
func (ps *PostScopes) ScopePublished(builder *Builder) *Builder {
	return builder.WhereNotNull("published_at").Where("published_at", "<=", time.Now())
}

// ScopeFeatured filters featured posts
func (ps *PostScopes) ScopeFeatured(builder *Builder) *Builder {
	return builder.Where("is_featured", "=", true)
}

// ScopeByCategory filters posts by category
func (ps *PostScopes) ScopeByCategory(builder *Builder, categoryID interface{}) *Builder {
	return builder.Where("category_id", "=", categoryID)
}

// ScopeByAuthor filters posts by author
func (ps *PostScopes) ScopeByAuthor(builder *Builder, authorID interface{}) *Builder {
	return builder.Where("author_id", "=", authorID)
}

// ScopePopular filters popular posts
func (ps *PostScopes) ScopePopular(builder *Builder, threshold int) *Builder {
	return builder.Where("view_count", ">=", threshold).OrderByDesc("view_count")
}

// ScopeRecent filters recent posts
func (ps *PostScopes) ScopeRecent(builder *Builder, days int) *Builder {
	since := time.Now().AddDate(0, 0, -days)
	return builder.Where("created_at", ">=", since).OrderByDesc("created_at")
}

// ScopeWithTag filters posts with a specific tag
func (ps *PostScopes) ScopeWithTag(builder *Builder, tag string) *Builder {
	return builder.WhereHas("tags", func(q *Builder) {
		q.Where("name", "=", tag)
	})
}

// ScopeSearchTitle searches posts by title
func (ps *PostScopes) ScopeSearchTitle(builder *Builder, query string) *Builder {
	return builder.Where("title", "like", "%"+query+"%")
}

// ScopeSearchContent searches posts by content
func (ps *PostScopes) ScopeSearchContent(builder *Builder, query string) *Builder {
	return builder.Where("content", "like", "%"+query+"%")
}

// ScopeSearch searches posts by title or content
func (ps *PostScopes) ScopeSearch(builder *Builder, query string) *Builder {
	pattern := "%" + query + "%"
	return builder.WhereNested(func(q *Builder) *Builder {
		return q.Where("title", "like", pattern).OrWhere("content", "like", pattern)
	})
}
