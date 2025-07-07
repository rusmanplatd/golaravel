package resources

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

// ResourceBuilder provides a fluent API for building resources
type ResourceBuilder struct {
	data          interface{}
	fields        []string
	hiddenFields  []string
	relationships map[string]interface{}
	conditionals  map[string]func(*gin.Context) bool
	transformers  map[string]func(interface{}) interface{}
	wrapKey       string
	withMeta      map[string]interface{}
	withLinks     map[string]interface{}
	attributes    map[string]interface{}
	formatters    map[string]func(interface{}) interface{}
	when          func(*gin.Context) bool
	unless        func(*gin.Context) bool
}

// NewResourceBuilder creates a new resource builder
func NewResourceBuilder(data interface{}) *ResourceBuilder {
	return &ResourceBuilder{
		data:          data,
		fields:        []string{},
		hiddenFields:  []string{},
		relationships: make(map[string]interface{}),
		conditionals:  make(map[string]func(*gin.Context) bool),
		transformers:  make(map[string]func(interface{}) interface{}),
		wrapKey:       "data",
		withMeta:      make(map[string]interface{}),
		withLinks:     make(map[string]interface{}),
		attributes:    make(map[string]interface{}),
		formatters:    make(map[string]func(interface{}) interface{}),
	}
}

// Only specifies which fields to include
func (rb *ResourceBuilder) Only(fields ...string) *ResourceBuilder {
	rb.fields = append(rb.fields, fields...)
	return rb
}

// Except specifies which fields to exclude
func (rb *ResourceBuilder) Except(fields ...string) *ResourceBuilder {
	rb.hiddenFields = append(rb.hiddenFields, fields...)
	return rb
}

// With adds relationships to the resource
func (rb *ResourceBuilder) With(relationships map[string]interface{}) *ResourceBuilder {
	for key, value := range relationships {
		rb.relationships[key] = value
	}
	return rb
}

// WithRelation adds a single relationship
func (rb *ResourceBuilder) WithRelation(key string, value interface{}) *ResourceBuilder {
	rb.relationships[key] = value
	return rb
}

// WhenLoaded adds a relationship when it's loaded
func (rb *ResourceBuilder) WhenLoaded(key string, value interface{}) *ResourceBuilder {
	rb.relationships[key] = value
	rb.conditionals[key] = func(ctx *gin.Context) bool {
		return value != nil
	}
	return rb
}

// WhenAuth adds data when user is authenticated
func (rb *ResourceBuilder) WhenAuth(key string, value interface{}) *ResourceBuilder {
	rb.attributes[key] = value
	rb.conditionals[key] = func(ctx *gin.Context) bool {
		_, exists := ctx.Get("user_id")
		return exists
	}
	return rb
}

// WhenRole adds data when user has specific role
func (rb *ResourceBuilder) WhenRole(role string, key string, value interface{}) *ResourceBuilder {
	rb.attributes[key] = value
	rb.conditionals[key] = func(ctx *gin.Context) bool {
		userRole, exists := ctx.Get("user_role")
		return exists && userRole == role
	}
	return rb
}

// WhenPermission adds data when user has specific permission
func (rb *ResourceBuilder) WhenPermission(permission string, key string, value interface{}) *ResourceBuilder {
	rb.attributes[key] = value
	rb.conditionals[key] = func(ctx *gin.Context) bool {
		userPermissions, exists := ctx.Get("user_permissions")
		if !exists {
			return false
		}
		if perms, ok := userPermissions.([]string); ok {
			for _, perm := range perms {
				if perm == permission {
					return true
				}
			}
		}
		return false
	}
	return rb
}

// WhenCondition adds data when condition is met
func (rb *ResourceBuilder) WhenCondition(condition func(*gin.Context) bool, key string, value interface{}) *ResourceBuilder {
	rb.attributes[key] = value
	rb.conditionals[key] = condition
	return rb
}

// Transform adds a field transformer
func (rb *ResourceBuilder) Transform(field string, transformer func(interface{}) interface{}) *ResourceBuilder {
	rb.transformers[field] = transformer
	return rb
}

// Format adds a field formatter
func (rb *ResourceBuilder) Format(field string, formatter func(interface{}) interface{}) *ResourceBuilder {
	rb.formatters[field] = formatter
	return rb
}

// WrapIn sets the wrapper key
func (rb *ResourceBuilder) WrapIn(key string) *ResourceBuilder {
	rb.wrapKey = key
	return rb
}

// WithoutWrapping removes the wrapper
func (rb *ResourceBuilder) WithoutWrapping() *ResourceBuilder {
	rb.wrapKey = ""
	return rb
}

// AddMeta adds metadata to the resource
func (rb *ResourceBuilder) AddMeta(key string, value interface{}) *ResourceBuilder {
	rb.withMeta[key] = value
	return rb
}

// AddLink adds a link to the resource
func (rb *ResourceBuilder) AddLink(key string, value interface{}) *ResourceBuilder {
	rb.withLinks[key] = value
	return rb
}

// AddAttribute adds an attribute to the resource
func (rb *ResourceBuilder) AddAttribute(key string, value interface{}) *ResourceBuilder {
	rb.attributes[key] = value
	return rb
}

// When adds a global condition for the resource
func (rb *ResourceBuilder) When(condition func(*gin.Context) bool) *ResourceBuilder {
	rb.when = condition
	return rb
}

// Unless adds a global negative condition for the resource
func (rb *ResourceBuilder) Unless(condition func(*gin.Context) bool) *ResourceBuilder {
	rb.unless = condition
	return rb
}

// Build creates the final resource
func (rb *ResourceBuilder) Build() JsonResource {
	return &BuiltResource{
		builder: rb,
	}
}

// BuiltResource represents a resource built by ResourceBuilder
type BuiltResource struct {
	builder *ResourceBuilder
}

// ToArray converts the built resource to an array
func (br *BuiltResource) ToArray(ctx *gin.Context) map[string]interface{} {
	// Check global conditions
	if br.builder.when != nil && !br.builder.when(ctx) {
		return map[string]interface{}{}
	}
	if br.builder.unless != nil && br.builder.unless(ctx) {
		return map[string]interface{}{}
	}

	result := make(map[string]interface{})

	// Convert data to map
	dataMap := br.convertToMap(br.builder.data)

	// Apply field filtering
	if len(br.builder.fields) > 0 {
		// Only include specified fields
		for _, field := range br.builder.fields {
			if value, exists := dataMap[field]; exists {
				result[field] = br.processValue(ctx, field, value)
			}
		}
	} else {
		// Include all fields except hidden ones
		for field, value := range dataMap {
			if !br.isHiddenField(field) {
				result[field] = br.processValue(ctx, field, value)
			}
		}
	}

	// Add relationships
	for key, value := range br.builder.relationships {
		if condition, exists := br.builder.conditionals[key]; exists {
			if !condition(ctx) {
				continue
			}
		}
		result[key] = br.processRelationship(ctx, value)
	}

	// Add conditional attributes
	for key, value := range br.builder.attributes {
		if condition, exists := br.builder.conditionals[key]; exists {
			if !condition(ctx) {
				continue
			}
		}
		result[key] = br.processValue(ctx, key, value)
	}

	return result
}

// ToJSON converts the built resource to JSON
func (br *BuiltResource) ToJSON(ctx *gin.Context) ([]byte, error) {
	data := br.Wrap(ctx, br.ToArray(ctx))
	return jsonMarshal(data)
}

// With adds additional data to the resource
func (br *BuiltResource) With(ctx *gin.Context) map[string]interface{} {
	return br.builder.withMeta
}

// Additional adds additional data to the resource wrapper
func (br *BuiltResource) Additional(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	// Add meta data
	if len(br.builder.withMeta) > 0 {
		result["meta"] = br.builder.withMeta
	}

	// Add links
	if len(br.builder.withLinks) > 0 {
		result["links"] = br.builder.withLinks
	}

	return result
}

// Wrap wraps the resource data
func (br *BuiltResource) Wrap(ctx *gin.Context, data interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Add the main data
	if br.builder.wrapKey != "" {
		result[br.builder.wrapKey] = data
	} else {
		if dataMap, ok := data.(map[string]interface{}); ok {
			for k, v := range dataMap {
				result[k] = v
			}
		} else {
			result["data"] = data
		}
	}

	// Add additional data
	for k, v := range br.Additional(ctx) {
		result[k] = v
	}

	return result
}

// GetResource returns the underlying resource
func (br *BuiltResource) GetResource() interface{} {
	return br.builder.data
}

// SetResource sets the underlying resource
func (br *BuiltResource) SetResource(resource interface{}) {
	br.builder.data = resource
}

// Helper methods

// convertToMap converts data to map using reflection
func (br *BuiltResource) convertToMap(data interface{}) map[string]interface{} {
	if data == nil {
		return make(map[string]interface{})
	}

	// If already a map, return it
	if dataMap, ok := data.(map[string]interface{}); ok {
		return dataMap
	}

	// Use reflection to convert struct to map
	result := make(map[string]interface{})
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return map[string]interface{}{"value": data}
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Get field name (convert to snake_case)
		fieldName := br.toSnakeCase(field.Name)

		// Check JSON tag
		if jsonTag := field.Tag.Get("json"); jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" && parts[0] != "-" {
				fieldName = parts[0]
			}
			if jsonTag == "-" {
				continue
			}
		}

		// Get field value
		fieldValue := br.getFieldValue(value)
		result[fieldName] = fieldValue
	}

	return result
}

// processValue processes a field value with transformers and formatters
func (br *BuiltResource) processValue(ctx *gin.Context, field string, value interface{}) interface{} {
	// Apply transformer if exists
	if transformer, exists := br.builder.transformers[field]; exists {
		value = transformer(value)
	}

	// Apply formatter if exists
	if formatter, exists := br.builder.formatters[field]; exists {
		value = formatter(value)
	}

	return value
}

// processRelationship processes a relationship value
func (br *BuiltResource) processRelationship(ctx *gin.Context, value interface{}) interface{} {
	// If value is a JsonResource, convert it
	if resource, ok := value.(JsonResource); ok {
		return resource.ToArray(ctx)
	}

	// If value is a slice, process each item
	if reflect.TypeOf(value).Kind() == reflect.Slice {
		v := reflect.ValueOf(value)
		result := make([]interface{}, v.Len())
		for i := 0; i < v.Len(); i++ {
			item := v.Index(i).Interface()
			if resource, ok := item.(JsonResource); ok {
				result[i] = resource.ToArray(ctx)
			} else {
				result[i] = item
			}
		}
		return result
	}

	return value
}

// isHiddenField checks if a field should be hidden
func (br *BuiltResource) isHiddenField(field string) bool {
	for _, hiddenField := range br.builder.hiddenFields {
		if field == hiddenField {
			return true
		}
	}
	return false
}

// getFieldValue extracts value from reflect.Value
func (br *BuiltResource) getFieldValue(value reflect.Value) interface{} {
	if !value.IsValid() {
		return nil
	}

	switch value.Kind() {
	case reflect.Ptr:
		if value.IsNil() {
			return nil
		}
		return br.getFieldValue(value.Elem())
	case reflect.Interface:
		if value.IsNil() {
			return nil
		}
		return br.getFieldValue(value.Elem())
	case reflect.Struct:
		return br.convertToMap(value.Interface())
	case reflect.Slice, reflect.Array:
		result := make([]interface{}, value.Len())
		for i := 0; i < value.Len(); i++ {
			result[i] = br.getFieldValue(value.Index(i))
		}
		return result
	case reflect.Map:
		result := make(map[string]interface{})
		for _, key := range value.MapKeys() {
			keyStr := fmt.Sprintf("%v", key.Interface())
			result[keyStr] = br.getFieldValue(value.MapIndex(key))
		}
		return result
	default:
		return value.Interface()
	}
}

// toSnakeCase converts string to snake_case
func (br *BuiltResource) toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// CollectionBuilder provides a fluent API for building collections
type CollectionBuilder struct {
	data       interface{}
	resource   func(*gin.Context, interface{}) JsonResource
	wrapKey    string
	withMeta   map[string]interface{}
	withLinks  map[string]interface{}
	pagination *PaginationMeta
	when       func(*gin.Context) bool
	unless     func(*gin.Context) bool
}

// NewCollectionBuilder creates a new collection builder
func NewCollectionBuilder(data interface{}) *CollectionBuilder {
	return &CollectionBuilder{
		data:      data,
		wrapKey:   "data",
		withMeta:  make(map[string]interface{}),
		withLinks: make(map[string]interface{}),
	}
}

// Using specifies the resource to use for each item
func (cb *CollectionBuilder) Using(resource func(*gin.Context, interface{}) JsonResource) *CollectionBuilder {
	cb.resource = resource
	return cb
}

// WrapIn sets the wrapper key
func (cb *CollectionBuilder) WrapIn(key string) *CollectionBuilder {
	cb.wrapKey = key
	return cb
}

// WithoutWrapping removes the wrapper
func (cb *CollectionBuilder) WithoutWrapping() *CollectionBuilder {
	cb.wrapKey = ""
	return cb
}

// AddMeta adds metadata to the collection
func (cb *CollectionBuilder) AddMeta(key string, value interface{}) *CollectionBuilder {
	cb.withMeta[key] = value
	return cb
}

// AddLink adds a link to the collection
func (cb *CollectionBuilder) AddLink(key string, value interface{}) *CollectionBuilder {
	cb.withLinks[key] = value
	return cb
}

// WithPagination adds pagination metadata
func (cb *CollectionBuilder) WithPagination(pagination *PaginationMeta) *CollectionBuilder {
	cb.pagination = pagination
	return cb
}

// When adds a global condition for the collection
func (cb *CollectionBuilder) When(condition func(*gin.Context) bool) *CollectionBuilder {
	cb.when = condition
	return cb
}

// Unless adds a global negative condition for the collection
func (cb *CollectionBuilder) Unless(condition func(*gin.Context) bool) *CollectionBuilder {
	cb.unless = condition
	return cb
}

// Build creates the final collection
func (cb *CollectionBuilder) Build() ResourceCollection {
	if cb.pagination != nil {
		return &BuiltPaginatedCollection{
			builder: cb,
		}
	}
	return &BuiltCollection{
		builder: cb,
	}
}

// BuiltCollection represents a collection built by CollectionBuilder
type BuiltCollection struct {
	builder *CollectionBuilder
}

// ToArray converts the built collection to an array
func (bc *BuiltCollection) ToArray(ctx *gin.Context) map[string]interface{} {
	// Check global conditions
	if bc.builder.when != nil && !bc.builder.when(ctx) {
		return map[string]interface{}{}
	}
	if bc.builder.unless != nil && bc.builder.unless(ctx) {
		return map[string]interface{}{}
	}

	result := make(map[string]interface{})

	// Process collection data
	items := bc.processItems(ctx)

	if bc.builder.wrapKey != "" {
		result[bc.builder.wrapKey] = items
	} else {
		result["data"] = items
	}

	return result
}

// ToJSON converts the built collection to JSON
func (bc *BuiltCollection) ToJSON(ctx *gin.Context) ([]byte, error) {
	data := bc.Wrap(ctx, bc.ToArray(ctx))
	return jsonMarshal(data)
}

// With adds additional data to the collection
func (bc *BuiltCollection) With(ctx *gin.Context) map[string]interface{} {
	return bc.builder.withMeta
}

// Additional adds additional data to the collection wrapper
func (bc *BuiltCollection) Additional(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	// Add meta data
	if len(bc.builder.withMeta) > 0 {
		result["meta"] = bc.builder.withMeta
	}

	// Add links
	if len(bc.builder.withLinks) > 0 {
		result["links"] = bc.builder.withLinks
	}

	return result
}

// Wrap wraps the collection data
func (bc *BuiltCollection) Wrap(ctx *gin.Context, data interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Add the main data
	if dataMap, ok := data.(map[string]interface{}); ok {
		for k, v := range dataMap {
			result[k] = v
		}
	} else {
		result["data"] = data
	}

	// Add additional data
	for k, v := range bc.Additional(ctx) {
		result[k] = v
	}

	return result
}

// GetResource returns the underlying resource
func (bc *BuiltCollection) GetResource() interface{} {
	return bc.builder.data
}

// SetResource sets the underlying resource
func (bc *BuiltCollection) SetResource(resource interface{}) {
	bc.builder.data = resource
}

// GetCollection returns the underlying collection
func (bc *BuiltCollection) GetCollection() interface{} {
	return bc.builder.data
}

// SetCollection sets the underlying collection
func (bc *BuiltCollection) SetCollection(collection interface{}) {
	bc.builder.data = collection
}

// CollectResource processes each item in the collection
func (bc *BuiltCollection) CollectResource(ctx *gin.Context, resource interface{}) JsonResource {
	if bc.builder.resource != nil {
		return bc.builder.resource(ctx, resource)
	}
	return NewJsonResource(resource)
}

// processItems processes all items in the collection
func (bc *BuiltCollection) processItems(ctx *gin.Context) []interface{} {
	if bc.builder.data == nil {
		return []interface{}{}
	}

	v := reflect.ValueOf(bc.builder.data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return []interface{}{}
	}

	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		resource := bc.CollectResource(ctx, item)
		result[i] = resource.ToArray(ctx)
	}

	return result
}

// BuiltPaginatedCollection represents a paginated collection built by CollectionBuilder
type BuiltPaginatedCollection struct {
	builder *CollectionBuilder
}

// ToArray converts the built paginated collection to an array
func (bpc *BuiltPaginatedCollection) ToArray(ctx *gin.Context) map[string]interface{} {
	// Check global conditions
	if bpc.builder.when != nil && !bpc.builder.when(ctx) {
		return map[string]interface{}{}
	}
	if bpc.builder.unless != nil && bpc.builder.unless(ctx) {
		return map[string]interface{}{}
	}

	result := make(map[string]interface{})

	// Process collection data
	items := bpc.processItems(ctx)

	if bpc.builder.wrapKey != "" {
		result[bpc.builder.wrapKey] = items
	} else {
		result["data"] = items
	}

	// Add pagination metadata
	if bpc.builder.pagination != nil {
		result["meta"] = bpc.builder.pagination
		result["links"] = map[string]interface{}{
			"first": bpc.builder.pagination.FirstPageURL,
			"last":  bpc.builder.pagination.LastPageURL,
			"prev":  bpc.builder.pagination.PrevPageURL,
			"next":  bpc.builder.pagination.NextPageURL,
		}
	}

	return result
}

// ToJSON converts the built paginated collection to JSON
func (bpc *BuiltPaginatedCollection) ToJSON(ctx *gin.Context) ([]byte, error) {
	data := bpc.Wrap(ctx, bpc.ToArray(ctx))
	return jsonMarshal(data)
}

// With adds additional data to the paginated collection
func (bpc *BuiltPaginatedCollection) With(ctx *gin.Context) map[string]interface{} {
	return bpc.builder.withMeta
}

// Additional adds additional data to the paginated collection wrapper
func (bpc *BuiltPaginatedCollection) Additional(ctx *gin.Context) map[string]interface{} {
	result := make(map[string]interface{})

	// Add meta data
	if len(bpc.builder.withMeta) > 0 {
		result["meta"] = bpc.builder.withMeta
	}

	// Add links
	if len(bpc.builder.withLinks) > 0 {
		result["links"] = bpc.builder.withLinks
	}

	return result
}

// Wrap wraps the paginated collection data
func (bpc *BuiltPaginatedCollection) Wrap(ctx *gin.Context, data interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Add the main data
	if dataMap, ok := data.(map[string]interface{}); ok {
		for k, v := range dataMap {
			result[k] = v
		}
	} else {
		result["data"] = data
	}

	// Add additional data
	for k, v := range bpc.Additional(ctx) {
		result[k] = v
	}

	return result
}

// GetResource returns the underlying resource
func (bpc *BuiltPaginatedCollection) GetResource() interface{} {
	return bpc.builder.data
}

// SetResource sets the underlying resource
func (bpc *BuiltPaginatedCollection) SetResource(resource interface{}) {
	bpc.builder.data = resource
}

// GetCollection returns the underlying collection
func (bpc *BuiltPaginatedCollection) GetCollection() interface{} {
	return bpc.builder.data
}

// SetCollection sets the underlying collection
func (bpc *BuiltPaginatedCollection) SetCollection(collection interface{}) {
	bpc.builder.data = collection
}

// CollectResource processes each item in the paginated collection
func (bpc *BuiltPaginatedCollection) CollectResource(ctx *gin.Context, resource interface{}) JsonResource {
	if bpc.builder.resource != nil {
		return bpc.builder.resource(ctx, resource)
	}
	return NewJsonResource(resource)
}

// processItems processes all items in the paginated collection
func (bpc *BuiltPaginatedCollection) processItems(ctx *gin.Context) []interface{} {
	if bpc.builder.data == nil {
		return []interface{}{}
	}

	v := reflect.ValueOf(bpc.builder.data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return []interface{}{}
	}

	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		resource := bpc.CollectResource(ctx, item)
		result[i] = resource.ToArray(ctx)
	}

	return result
}

// Helper functions for creating resources with builder pattern

// BuildResource creates a resource builder
func BuildResource(data interface{}) *ResourceBuilder {
	return NewResourceBuilder(data)
}

// BuildCollection creates a collection builder
func BuildCollection(data interface{}) *CollectionBuilder {
	return NewCollectionBuilder(data)
}

// Quick resource creation functions

// QuickResource creates a resource with only specific fields
func QuickResource(data interface{}, fields ...string) JsonResource {
	return NewResourceBuilder(data).Only(fields...).Build()
}

// QuickResourceExcept creates a resource excluding specific fields
func QuickResourceExcept(data interface{}, fields ...string) JsonResource {
	return NewResourceBuilder(data).Except(fields...).Build()
}

// QuickCollection creates a collection with a resource transformer
func QuickCollection(data interface{}, transformer func(*gin.Context, interface{}) JsonResource) ResourceCollection {
	return NewCollectionBuilder(data).Using(transformer).Build()
}

// QuickPaginatedCollection creates a paginated collection
func QuickPaginatedCollection(data interface{}, pagination *PaginationMeta, transformer func(*gin.Context, interface{}) JsonResource) ResourceCollection {
	return NewCollectionBuilder(data).Using(transformer).WithPagination(pagination).Build()
}

// jsonMarshal is a helper function for JSON marshaling
func jsonMarshal(data interface{}) ([]byte, error) {
	return json.Marshal(data)
}

// Example usage:
//
// // Basic resource with field selection
// resource := BuildResource(user).
//     Only("id", "name", "email").
//     WhenAuth("phone", user.Phone).
//     WhenRole("admin", "internal_notes", user.InternalNotes).
//     AddMeta("version", "1.0").
//     Build()
//
// // Collection with custom transformer
// collection := BuildCollection(users).
//     Using(func(ctx *gin.Context, item interface{}) JsonResource {
//         return NewUserResource(item.(*User))
//     }).
//     AddMeta("total", len(users)).
//     Build()
//
// // Paginated collection
// paginatedCollection := BuildCollection(users).
//     Using(func(ctx *gin.Context, item interface{}) JsonResource {
//         return NewUserResource(item.(*User))
//     }).
//     WithPagination(&PaginationMeta{
//         CurrentPage: 1,
//         Total:       100,
//         PerPage:     10,
//     }).
//     Build()
