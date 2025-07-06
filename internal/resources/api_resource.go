package resources

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// APIResource represents a Laravel-like API resource
type APIResource interface {
	// ToArray converts the resource to a map
	ToArray(ctx *gin.Context) map[string]interface{}
	// ToJSON converts the resource to JSON
	ToJSON(ctx *gin.Context) ([]byte, error)
	// With adds additional data to the resource
	With(data map[string]interface{}) APIResource
	// Additional returns additional data for the resource
	Additional() map[string]interface{}
	// Wrap returns the resource wrapper key
	Wrap() string
	// SetWrap sets the resource wrapper key
	SetWrap(key string) APIResource
}

// ResourceCollection represents a collection of API resources
type ResourceCollection interface {
	APIResource
	// ToArray converts the collection to a map with pagination info
	ToArray(ctx *gin.Context) map[string]interface{}
	// GetData returns the underlying data
	GetData() interface{}
	// GetPagination returns pagination info
	GetPagination() *PaginationInfo
	// SetPagination sets pagination info
	SetPagination(info *PaginationInfo) ResourceCollection
}

// BaseResource provides base functionality for API resources
type BaseResource struct {
	resource   interface{}
	additional map[string]interface{}
	wrapper    string
	when       map[string]func(*gin.Context) bool
	merge      map[string]func(*gin.Context) map[string]interface{}
}

// NewResource creates a new API resource
func NewResource(resource interface{}) *BaseResource {
	return &BaseResource{
		resource:   resource,
		additional: make(map[string]interface{}),
		wrapper:    "data",
		when:       make(map[string]func(*gin.Context) bool),
		merge:      make(map[string]func(*gin.Context) map[string]interface{}),
	}
}

// ToArray converts the resource to a map
func (r *BaseResource) ToArray(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	// Convert the resource using reflection or custom method
	if transformer, ok := r.resource.(ResourceTransformer); ok {
		result = transformer.Transform(ctx)
	} else {
		result = r.defaultTransform(ctx)
	}

	// Apply conditional attributes
	for key, condition := range r.when {
		if !condition(ctx) {
			delete(result, key)
		}
	}

	// Merge additional data
	for _, merger := range r.merge {
		merged := merger(ctx)
		for k, v := range merged {
			result[k] = v
		}
	}

	// Add additional data
	for key, value := range r.additional {
		result[key] = value
	}

	return result
}

// ToJSON converts the resource to JSON
func (r *BaseResource) ToJSON(ctx *gin.Context) ([]byte, error) {
	data := r.ToArray(ctx)
	if r.wrapper != "" {
		wrapped := map[string]interface{}{
			r.wrapper: data,
		}
		return json.Marshal(wrapped)
	}
	return json.Marshal(data)
}

// With adds additional data to the resource
func (r *BaseResource) With(data map[string]interface{}) APIResource {
	for key, value := range data {
		r.additional[key] = value
	}
	return r
}

// Additional returns additional data for the resource
func (r *BaseResource) Additional() map[string]interface{} {
	return r.additional
}

// Wrap returns the resource wrapper key
func (r *BaseResource) Wrap() string {
	return r.wrapper
}

// SetWrap sets the resource wrapper key
func (r *BaseResource) SetWrap(key string) APIResource {
	r.wrapper = key
	return r
}

// When adds conditional attributes
func (r *BaseResource) When(key string, condition func(*gin.Context) bool) *BaseResource {
	r.when[key] = condition
	return r
}

// WhenLoaded adds attributes when a relationship is loaded
func (r *BaseResource) WhenLoaded(relationship string, _ interface{}) *BaseResource {
	return r.When(relationship, func(ctx *gin.Context) bool {
		return r.isRelationshipLoaded(relationship)
	})
}

// Merge adds conditional data merger
func (r *BaseResource) Merge(merger func(*gin.Context) map[string]interface{}) *BaseResource {
	mergeKey := fmt.Sprintf("merge_%d", len(r.merge))
	r.merge[mergeKey] = merger
	return r
}

// MergeWhen adds conditional data merger with condition
func (r *BaseResource) MergeWhen(condition func(*gin.Context) bool, merger func(*gin.Context) map[string]interface{}) *BaseResource {
	return r.Merge(func(ctx *gin.Context) map[string]interface{} {
		if condition(ctx) {
			return merger(ctx)
		}
		return make(map[string]interface{})
	})
}

// defaultTransform provides default transformation using reflection
func (r *BaseResource) defaultTransform(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	value := reflect.ValueOf(r.resource)
	if value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return result
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		result["value"] = r.resource
		return result
	}

	valueType := value.Type()
	for i := 0; i < value.NumField(); i++ {
		field := value.Field(i)
		fieldType := valueType.Field(i)

		// Skip unexported fields
		if !field.CanInterface() {
			continue
		}

		// Get JSON tag or use field name
		tag := fieldType.Tag.Get("json")
		if tag == "-" {
			continue
		}

		fieldName := fieldType.Name
		if tag != "" {
			parts := strings.Split(tag, ",")
			if parts[0] != "" {
				fieldName = parts[0]
			}
		}

		// Convert field name to snake_case
		fieldName = toSnakeCase(fieldName)

		// Handle different field types
		fieldValue := field.Interface()
		if field.Kind() == reflect.Ptr && field.IsNil() {
			if !strings.Contains(tag, "omitempty") {
				result[fieldName] = nil
			}
			continue
		}

		// Handle time.Time specially
		if t, ok := fieldValue.(time.Time); ok {
			result[fieldName] = t.Format(time.RFC3339)
			continue
		}

		// Handle *time.Time specially
		if field.Kind() == reflect.Ptr {
			if t, ok := fieldValue.(*time.Time); ok && t != nil {
				result[fieldName] = t.Format(time.RFC3339)
				continue
			}
		}

		result[fieldName] = fieldValue
	}

	return result
}

// isRelationshipLoaded checks if a relationship is loaded
func (r *BaseResource) isRelationshipLoaded(relationship string) bool {
	// This would need to be implemented based on your ORM
	// For now, we'll assume relationships are loaded if they're not nil
	value := reflect.ValueOf(r.resource)
	if value.Kind() == reflect.Ptr {
		if value.IsNil() {
			return false
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		return false
	}

	field := value.FieldByName(strings.Title(relationship))
	if !field.IsValid() {
		return false
	}

	if field.Kind() == reflect.Ptr {
		return !field.IsNil()
	}

	if field.Kind() == reflect.Slice {
		return field.Len() > 0
	}

	return true
}

// Collection represents a collection of resources
type Collection struct {
	*BaseResource
	data       interface{}
	pagination *PaginationInfo
}

// NewCollection creates a new resource collection
func NewCollection(data interface{}) *Collection {
	return &Collection{
		BaseResource: NewResource(data),
		data:         data,
	}
}

// ToArray converts the collection to a map with pagination info
func (c *Collection) ToArray(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	// Transform collection data
	if slice := reflect.ValueOf(c.data); slice.Kind() == reflect.Slice {
		items := make([]map[string]interface{}, slice.Len())
		for i := 0; i < slice.Len(); i++ {
			item := slice.Index(i).Interface()
			resource := NewResource(item)
			items[i] = resource.ToArray(ctx)
		}
		result[c.wrapper] = items
	} else {
		result[c.wrapper] = c.BaseResource.ToArray(ctx)
	}

	// Add pagination info
	if c.pagination != nil {
		result["meta"] = c.pagination.ToMap()
		result["links"] = c.pagination.GetLinks()
	}

	// Add additional data
	for key, value := range c.additional {
		result[key] = value
	}

	return result
}

// GetData returns the underlying data
func (c *Collection) GetData() interface{} {
	return c.data
}

// GetPagination returns pagination info
func (c *Collection) GetPagination() *PaginationInfo {
	return c.pagination
}

// SetPagination sets pagination info
func (c *Collection) SetPagination(info *PaginationInfo) ResourceCollection {
	c.pagination = info
	return c
}

// PaginationInfo represents pagination information
type PaginationInfo struct {
	CurrentPage int    `json:"current_page"`
	From        int    `json:"from"`
	LastPage    int    `json:"last_page"`
	Path        string `json:"path"`
	PerPage     int    `json:"per_page"`
	To          int    `json:"to"`
	Total       int    `json:"total"`
}

// ToMap converts pagination info to a map
func (p *PaginationInfo) ToMap() map[string]interface{} {
	return map[string]interface{}{
		"current_page": p.CurrentPage,
		"from":         p.From,
		"last_page":    p.LastPage,
		"path":         p.Path,
		"per_page":     p.PerPage,
		"to":           p.To,
		"total":        p.Total,
	}
}

// GetLinks returns pagination links
func (p *PaginationInfo) GetLinks() map[string]interface{} {
	links := map[string]interface{}{
		"first": fmt.Sprintf("%s?page=1", p.Path),
		"last":  fmt.Sprintf("%s?page=%d", p.Path, p.LastPage),
	}

	if p.CurrentPage > 1 {
		links["prev"] = fmt.Sprintf("%s?page=%d", p.Path, p.CurrentPage-1)
	} else {
		links["prev"] = nil
	}

	if p.CurrentPage < p.LastPage {
		links["next"] = fmt.Sprintf("%s?page=%d", p.Path, p.CurrentPage+1)
	} else {
		links["next"] = nil
	}

	return links
}

// ResourceTransformer interface for custom resource transformation
type ResourceTransformer interface {
	Transform(ctx *gin.Context) map[string]interface{}
}

// AnonymousResource creates a resource with custom transformation
type AnonymousResource struct {
	*BaseResource
	transformer func(*gin.Context, interface{}) map[string]interface{}
}

// NewAnonymousResource creates a new anonymous resource
func NewAnonymousResource(resource interface{}, transformer func(*gin.Context, interface{}) map[string]interface{}) *AnonymousResource {
	return &AnonymousResource{
		BaseResource: NewResource(resource),
		transformer:  transformer,
	}
}

// Transform implements ResourceTransformer
func (ar *AnonymousResource) Transform(ctx *gin.Context) map[string]interface{} {
	return ar.transformer(ctx, ar.resource)
}

// Helper functions

// toSnakeCase converts PascalCase to snake_case
func toSnakeCase(str string) string {
	var result strings.Builder
	for i, r := range str {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// ResourceResponse helper for sending API resource responses
func ResourceResponse(ctx *gin.Context, resource APIResource, status ...int) {
	statusCode := 200
	if len(status) > 0 {
		statusCode = status[0]
	}

	data := resource.ToArray(ctx)
	ctx.JSON(statusCode, data)
}

// CollectionResponse helper for sending collection responses
func CollectionResponse(ctx *gin.Context, collection ResourceCollection, status ...int) {
	statusCode := 200
	if len(status) > 0 {
		statusCode = status[0]
	}

	data := collection.ToArray(ctx)
	ctx.JSON(statusCode, data)
}

// JsonResource creates a resource with automatic JSON serialization
func JsonResource(resource interface{}) APIResource {
	return NewResource(resource)
}

// JsonCollection creates a collection with automatic JSON serialization
func JsonCollection(data interface{}) ResourceCollection {
	return NewCollection(data)
}

// ConditionalResource creates a resource with conditional attributes
func ConditionalResource(resource interface{}, conditions map[string]func(*gin.Context) bool) APIResource {
	r := NewResource(resource)
	for key, condition := range conditions {
		r.When(key, condition)
	}
	return r
}

// NestedResource creates a resource with nested relationships
func NestedResource(resource interface{}, relationships map[string]APIResource) APIResource {
	r := NewResource(resource)
	return r.Merge(func(ctx *gin.Context) map[string]interface{} {
		result := make(map[string]interface{})
		for key, rel := range relationships {
			result[key] = rel.ToArray(ctx)
		}
		return result
	})
}

// Advanced API Resource Features

// ResourceInheritance allows resources to inherit from other resources
type ResourceInheritance struct {
	*BaseResource
	parent APIResource
}

// NewResourceWithInheritance creates a resource that inherits from another resource
func NewResourceWithInheritance(resource interface{}, parent APIResource) *ResourceInheritance {
	return &ResourceInheritance{
		BaseResource: NewResource(resource),
		parent:       parent,
	}
}

// ToArray converts the resource to a map, inheriting from parent
func (ri *ResourceInheritance) ToArray(ctx *gin.Context) map[string]interface{} {
	// Get parent data first
	result := ri.parent.ToArray(ctx)

	// Get current resource data
	current := ri.BaseResource.ToArray(ctx)

	// Merge current data over parent data
	for key, value := range current {
		result[key] = value
	}

	return result
}

// HiddenResource allows hiding specific attributes based on conditions
type HiddenResource struct {
	*BaseResource
	hidden map[string]func(*gin.Context) bool
}

// NewHiddenResource creates a resource with hidden attributes
func NewHiddenResource(resource interface{}) *HiddenResource {
	return &HiddenResource{
		BaseResource: NewResource(resource),
		hidden:       make(map[string]func(*gin.Context) bool),
	}
}

// Hide hides an attribute unconditionally
func (hr *HiddenResource) Hide(attributes ...string) *HiddenResource {
	for _, attr := range attributes {
		hr.hidden[attr] = func(*gin.Context) bool { return true }
	}
	return hr
}

// HideWhen hides attributes based on a condition
func (hr *HiddenResource) HideWhen(condition func(*gin.Context) bool, attributes ...string) *HiddenResource {
	for _, attr := range attributes {
		hr.hidden[attr] = condition
	}
	return hr
}

// ToArray converts the resource to a map, hiding specified attributes
func (hr *HiddenResource) ToArray(ctx *gin.Context) map[string]interface{} {
	result := hr.BaseResource.ToArray(ctx)

	// Remove hidden attributes
	for attr, condition := range hr.hidden {
		if condition(ctx) {
			delete(result, attr)
		}
	}

	return result
}

// PivotResource handles pivot table data in many-to-many relationships
type PivotResource struct {
	*BaseResource
	pivotData map[string]interface{}
}

// NewPivotResource creates a resource with pivot data
func NewPivotResource(resource interface{}, pivotData map[string]interface{}) *PivotResource {
	return &PivotResource{
		BaseResource: NewResource(resource),
		pivotData:    pivotData,
	}
}

// ToArray converts the resource to a map, including pivot data
func (pr *PivotResource) ToArray(ctx *gin.Context) map[string]interface{} {
	result := pr.BaseResource.ToArray(ctx)

	if len(pr.pivotData) > 0 {
		result["pivot"] = pr.pivotData
	}

	return result
}

// ResourceState allows stateful resources with computed attributes
type ResourceState struct {
	*BaseResource
	state     map[string]interface{}
	computed  map[string]func(*gin.Context, interface{}) interface{}
	cached    map[string]interface{}
	cacheable bool
}

// NewResourceState creates a stateful resource
func NewResourceState(resource interface{}) *ResourceState {
	return &ResourceState{
		BaseResource: NewResource(resource),
		state:        make(map[string]interface{}),
		computed:     make(map[string]func(*gin.Context, interface{}) interface{}),
		cached:       make(map[string]interface{}),
		cacheable:    false,
	}
}

// SetState sets state values
func (rs *ResourceState) SetState(key string, value interface{}) *ResourceState {
	rs.state[key] = value
	return rs
}

// GetState gets a state value
func (rs *ResourceState) GetState(key string) (interface{}, bool) {
	value, exists := rs.state[key]
	return value, exists
}

// Computed adds computed attributes
func (rs *ResourceState) Computed(key string, fn func(*gin.Context, interface{}) interface{}) *ResourceState {
	rs.computed[key] = fn
	return rs
}

// EnableCaching enables caching for computed attributes
func (rs *ResourceState) EnableCaching() *ResourceState {
	rs.cacheable = true
	return rs
}

// ToArray converts the resource to a map with computed attributes
func (rs *ResourceState) ToArray(ctx *gin.Context) map[string]interface{} {
	result := rs.BaseResource.ToArray(ctx)

	// Add state values
	for key, value := range rs.state {
		result[key] = value
	}

	// Add computed attributes
	for key, fn := range rs.computed {
		if rs.cacheable {
			if cached, exists := rs.cached[key]; exists {
				result[key] = cached
			} else {
				computed := fn(ctx, rs.resource)
				rs.cached[key] = computed
				result[key] = computed
			}
		} else {
			result[key] = fn(ctx, rs.resource)
		}
	}

	return result
}

// ResourceLinks handles HATEOAS links
type ResourceLinks struct {
	*BaseResource
	links map[string]interface{}
}

// NewResourceLinks creates a resource with HATEOAS links
func NewResourceLinks(resource interface{}) *ResourceLinks {
	return &ResourceLinks{
		BaseResource: NewResource(resource),
		links:        make(map[string]interface{}),
	}
}

// Link adds a link
func (rl *ResourceLinks) Link(rel string, href string) *ResourceLinks {
	rl.links[rel] = href
	return rl
}

// LinkWhen adds a conditional link
func (rl *ResourceLinks) LinkWhen(condition func(*gin.Context) bool, rel string, href string) *ResourceLinks {
	rl.MergeWhen(condition, func(ctx *gin.Context) map[string]interface{} {
		return map[string]interface{}{
			"links": map[string]interface{}{
				rel: href,
			},
		}
	})
	return rl
}

// ToArray converts the resource to a map with links
func (rl *ResourceLinks) ToArray(ctx *gin.Context) map[string]interface{} {
	result := rl.BaseResource.ToArray(ctx)

	if len(rl.links) > 0 {
		result["links"] = rl.links
	}

	return result
}

// ResourceCollection with advanced features
type AdvancedCollection struct {
	*Collection
	collects       func(interface{}) APIResource
	preserveKeys   bool
	resourceClass  string
	additionalMeta map[string]interface{}
}

// NewAdvancedCollection creates an advanced collection
func NewAdvancedCollection(data interface{}) *AdvancedCollection {
	return &AdvancedCollection{
		Collection:     NewCollection(data),
		collects:       nil,
		preserveKeys:   false,
		resourceClass:  "",
		additionalMeta: make(map[string]interface{}),
	}
}

// Collects sets the resource class for collection items
func (ac *AdvancedCollection) Collects(fn func(interface{}) APIResource) *AdvancedCollection {
	ac.collects = fn
	return ac
}

// PreserveKeys preserves array keys in the collection
func (ac *AdvancedCollection) PreserveKeys() *AdvancedCollection {
	ac.preserveKeys = true
	return ac
}

// AddMeta adds metadata to the collection
func (ac *AdvancedCollection) AddMeta(key string, value interface{}) *AdvancedCollection {
	ac.additionalMeta[key] = value
	return ac
}

// ToArray converts the advanced collection to a map
func (ac *AdvancedCollection) ToArray(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	// Transform collection data using custom resource class if provided
	if slice := reflect.ValueOf(ac.data); slice.Kind() == reflect.Slice {
		if ac.collects != nil {
			items := make([]map[string]interface{}, slice.Len())
			for i := 0; i < slice.Len(); i++ {
				item := slice.Index(i).Interface()
				resource := ac.collects(item)
				items[i] = resource.ToArray(ctx)
			}
			result[ac.wrapper] = items
		} else {
			items := make([]map[string]interface{}, slice.Len())
			for i := 0; i < slice.Len(); i++ {
				item := slice.Index(i).Interface()
				resource := NewResource(item)
				items[i] = resource.ToArray(ctx)
			}
			result[ac.wrapper] = items
		}
	} else {
		result[ac.wrapper] = ac.BaseResource.ToArray(ctx)
	}

	// Add pagination info
	if ac.pagination != nil {
		meta := ac.pagination.ToMap()
		// Add additional meta
		for key, value := range ac.additionalMeta {
			meta[key] = value
		}
		result["meta"] = meta
		result["links"] = ac.pagination.GetLinks()
	} else if len(ac.additionalMeta) > 0 {
		result["meta"] = ac.additionalMeta
	}

	// Add additional data
	for key, value := range ac.additional {
		result[key] = value
	}

	return result
}

// ResourceFactory for creating resources dynamically
type ResourceFactory struct {
	registry map[string]func(interface{}) APIResource
}

// NewResourceFactory creates a new resource factory
func NewResourceFactory() *ResourceFactory {
	return &ResourceFactory{
		registry: make(map[string]func(interface{}) APIResource),
	}
}

// Register registers a resource creator
func (rf *ResourceFactory) Register(name string, creator func(interface{}) APIResource) {
	rf.registry[name] = creator
}

// Create creates a resource by name
func (rf *ResourceFactory) Create(name string, data interface{}) APIResource {
	if creator, exists := rf.registry[name]; exists {
		return creator(data)
	}
	return NewResource(data)
}

// CreateCollection creates a collection by name
func (rf *ResourceFactory) CreateCollection(name string, data interface{}) ResourceCollection {
	if creator, exists := rf.registry[name]; exists {
		collection := NewAdvancedCollection(data)
		collection.Collects(creator)
		return collection
	}
	return NewCollection(data)
}

// Global resource factory instance
var DefaultResourceFactory = NewResourceFactory()

// RegisterResource registers a resource type globally
func RegisterResource(name string, creator func(interface{}) APIResource) {
	DefaultResourceFactory.Register(name, creator)
}

// CreateResource creates a resource using the global factory
func CreateResource(name string, data interface{}) APIResource {
	return DefaultResourceFactory.Create(name, data)
}

// CreateResourceCollection creates a collection using the global factory
func CreateResourceCollection(name string, data interface{}) ResourceCollection {
	return DefaultResourceFactory.CreateCollection(name, data)
}

// Helper functions for advanced features

// WithPivot creates a resource with pivot data
func WithPivot(resource interface{}, pivotData map[string]interface{}) APIResource {
	return NewPivotResource(resource, pivotData)
}

// WithLinks creates a resource with HATEOAS links
func WithLinks(resource interface{}, links map[string]string) APIResource {
	rl := NewResourceLinks(resource)
	for rel, href := range links {
		rl.Link(rel, href)
	}
	return rl
}

// WithHidden creates a resource with hidden attributes
func WithHidden(resource interface{}, hidden ...string) APIResource {
	hr := NewHiddenResource(resource)
	hr.Hide(hidden...)
	return hr
}

// WithState creates a stateful resource
func WithState(resource interface{}, state map[string]interface{}) APIResource {
	rs := NewResourceState(resource)
	for key, value := range state {
		rs.SetState(key, value)
	}
	return rs
}

// WithComputed creates a resource with computed attributes
func WithComputed(resource interface{}, computed map[string]func(*gin.Context, interface{}) interface{}) APIResource {
	rs := NewResourceState(resource)
	for key, fn := range computed {
		rs.Computed(key, fn)
	}
	return rs
}

// ResourceMiddleware for automatic resource wrapping
func ResourceMiddleware(resourceName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("resource_name", resourceName)
		c.Next()
	}
}

// AutoResourceResponse automatically wraps response data in a resource
func AutoResourceResponse(ctx *gin.Context, data interface{}, status ...int) {
	if resourceName, exists := ctx.Get("resource_name"); exists {
		if name, ok := resourceName.(string); ok {
			resource := CreateResource(name, data)
			ResourceResponse(ctx, resource, status...)
			return
		}
	}

	// Fallback to regular resource response
	resource := NewResource(data)
	ResourceResponse(ctx, resource, status...)
}

// AutoCollectionResponse automatically wraps response data in a collection
func AutoCollectionResponse(ctx *gin.Context, data interface{}, status ...int) {
	if resourceName, exists := ctx.Get("resource_name"); exists {
		if name, ok := resourceName.(string); ok {
			collection := CreateResourceCollection(name, data)
			CollectionResponse(ctx, collection, status...)
			return
		}
	}

	// Fallback to regular collection response
	collection := NewCollection(data)
	CollectionResponse(ctx, collection, status...)
}
