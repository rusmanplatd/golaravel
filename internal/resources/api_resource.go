package resources

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// JsonResource represents a Laravel-like API resource
type JsonResource interface {
	// ToArray converts the resource to an array
	ToArray(ctx *gin.Context) map[string]interface{}
	// ToJSON converts the resource to JSON
	ToJSON(ctx *gin.Context) ([]byte, error)
	// With adds additional data to the resource
	With(ctx *gin.Context) map[string]interface{}
	// Additional adds additional data to the resource wrapper
	Additional(ctx *gin.Context) map[string]interface{}
	// Wrap wraps the resource data
	Wrap(ctx *gin.Context, data interface{}) map[string]interface{}
	// GetResource returns the underlying resource
	GetResource() interface{}
	// SetResource sets the underlying resource
	SetResource(resource interface{})
}

// ResourceCollection represents a collection of resources
type ResourceCollection interface {
	JsonResource
	// ToArray converts the collection to an array
	ToArray(ctx *gin.Context) map[string]interface{}
	// GetCollection returns the underlying collection
	GetCollection() interface{}
	// SetCollection sets the underlying collection
	SetCollection(collection interface{})
	// CollectResource processes each item in the collection
	CollectResource(ctx *gin.Context, resource interface{}) JsonResource
}

// BaseJsonResource provides base functionality for API resources
type BaseJsonResource struct {
	resource   interface{}
	additional map[string]interface{}
	wrap       string
}

// NewJsonResource creates a new JsonResource
func NewJsonResource(resource interface{}) *BaseJsonResource {
	return &BaseJsonResource{
		resource:   resource,
		additional: make(map[string]interface{}),
		wrap:       "data",
	}
}

// ToArray converts the resource to an array
func (r *BaseJsonResource) ToArray(ctx *gin.Context) map[string]interface{} {
	return r.resolveResource(ctx, r.resource)
}

// ToJSON converts the resource to JSON
func (r *BaseJsonResource) ToJSON(ctx *gin.Context) ([]byte, error) {
	data := r.Wrap(ctx, r.ToArray(ctx))
	return json.Marshal(data)
}

// With adds additional data to the resource
func (r *BaseJsonResource) With(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{}
}

// Additional adds additional data to the resource wrapper
func (r *BaseJsonResource) Additional(ctx *gin.Context) map[string]interface{} {
	return r.additional
}

// Wrap wraps the resource data
func (r *BaseJsonResource) Wrap(ctx *gin.Context, data interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	// Add the main data
	if r.wrap != "" {
		result[r.wrap] = data
	} else {
		if dataMap, ok := data.(map[string]interface{}); ok {
			for k, v := range dataMap {
				result[k] = v
			}
		} else {
			result["data"] = data
		}
	}

	// Add additional data from With method
	for k, v := range r.With(ctx) {
		result[k] = v
	}

	// Add additional data from Additional method
	for k, v := range r.Additional(ctx) {
		result[k] = v
	}

	return result
}

// GetResource returns the underlying resource
func (r *BaseJsonResource) GetResource() interface{} {
	return r.resource
}

// SetResource sets the underlying resource
func (r *BaseJsonResource) SetResource(resource interface{}) {
	r.resource = resource
}

// WithoutWrapping removes the data wrapper
func (r *BaseJsonResource) WithoutWrapping() *BaseJsonResource {
	r.wrap = ""
	return r
}

// SetWrap sets the wrapper key
func (r *BaseJsonResource) SetWrap(wrap string) *BaseJsonResource {
	r.wrap = wrap
	return r
}

// AddAdditional adds additional data to the resource
func (r *BaseJsonResource) AddAdditional(key string, value interface{}) *BaseJsonResource {
	r.additional[key] = value
	return r
}

// resolveResource resolves the resource data
func (r *BaseJsonResource) resolveResource(ctx *gin.Context, resource interface{}) map[string]interface{} {
	if resource == nil {
		return nil
	}

	// If resource implements JsonResource, use its ToArray method
	if jsonResource, ok := resource.(JsonResource); ok {
		return jsonResource.ToArray(ctx)
	}

	// Use reflection to convert struct to map
	return r.structToMap(resource)
}

// structToMap converts a struct to a map using reflection
func (r *BaseJsonResource) structToMap(obj interface{}) map[string]interface{} {
	result := make(map[string]interface{})

	if obj == nil {
		return result
	}

	v := reflect.ValueOf(obj)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return map[string]interface{}{"value": obj}
	}

	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		// Get JSON tag or use field name
		jsonTag := field.Tag.Get("json")
		fieldName := field.Name

		if jsonTag != "" {
			parts := strings.Split(jsonTag, ",")
			if parts[0] != "" {
				fieldName = parts[0]
			}
			// Skip fields with json:"-"
			if jsonTag == "-" {
				continue
			}
			// Skip empty fields with omitempty
			if len(parts) > 1 && parts[1] == "omitempty" && value.IsZero() {
				continue
			}
		}

		// Convert field name to snake_case
		fieldName = r.toSnakeCase(fieldName)

		// Get the field value
		fieldValue := r.getFieldValue(value)
		result[fieldName] = fieldValue
	}

	return result
}

// getFieldValue extracts the value from a reflect.Value
func (r *BaseJsonResource) getFieldValue(value reflect.Value) interface{} {
	if !value.IsValid() {
		return nil
	}

	switch value.Kind() {
	case reflect.Ptr:
		if value.IsNil() {
			return nil
		}
		return r.getFieldValue(value.Elem())
	case reflect.Interface:
		if value.IsNil() {
			return nil
		}
		return r.getFieldValue(value.Elem())
	case reflect.Struct:
		// Handle special types
		if value.Type() == reflect.TypeOf(time.Time{}) {
			return value.Interface().(time.Time).Format(time.RFC3339)
		}
		// Convert struct to map
		return r.structToMap(value.Interface())
	case reflect.Slice, reflect.Array:
		result := make([]interface{}, value.Len())
		for i := 0; i < value.Len(); i++ {
			result[i] = r.getFieldValue(value.Index(i))
		}
		return result
	case reflect.Map:
		result := make(map[string]interface{})
		for _, key := range value.MapKeys() {
			keyStr := fmt.Sprintf("%v", key.Interface())
			result[keyStr] = r.getFieldValue(value.MapIndex(key))
		}
		return result
	default:
		return value.Interface()
	}
}

// toSnakeCase converts a string to snake_case
func (r *BaseJsonResource) toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteRune('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}

// BaseResourceCollection provides base functionality for resource collections
type BaseResourceCollection struct {
	*BaseJsonResource
	collection interface{}
	collects   func(ctx *gin.Context, resource interface{}) JsonResource
}

// NewResourceCollection creates a new ResourceCollection
func NewResourceCollection(collection interface{}) *BaseResourceCollection {
	return &BaseResourceCollection{
		BaseJsonResource: NewJsonResource(collection),
		collection:       collection,
	}
}

// ToArray converts the collection to an array
func (rc *BaseResourceCollection) ToArray(ctx *gin.Context) map[string]interface{} {
	return map[string]interface{}{
		"data": rc.collectItems(ctx),
	}
}

// GetCollection returns the underlying collection
func (rc *BaseResourceCollection) GetCollection() interface{} {
	return rc.collection
}

// SetCollection sets the underlying collection
func (rc *BaseResourceCollection) SetCollection(collection interface{}) {
	rc.collection = collection
}

// CollectResource processes each item in the collection
func (rc *BaseResourceCollection) CollectResource(ctx *gin.Context, resource interface{}) JsonResource {
	if rc.collects != nil {
		return rc.collects(ctx, resource)
	}
	return NewJsonResource(resource)
}

// SetCollects sets the collection processor
func (rc *BaseResourceCollection) SetCollects(collects func(ctx *gin.Context, resource interface{}) JsonResource) *BaseResourceCollection {
	rc.collects = collects
	return rc
}

// collectItems processes all items in the collection
func (rc *BaseResourceCollection) collectItems(ctx *gin.Context) []interface{} {
	if rc.collection == nil {
		return []interface{}{}
	}

	v := reflect.ValueOf(rc.collection)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	if v.Kind() != reflect.Slice && v.Kind() != reflect.Array {
		return []interface{}{}
	}

	result := make([]interface{}, v.Len())
	for i := 0; i < v.Len(); i++ {
		item := v.Index(i).Interface()
		resource := rc.CollectResource(ctx, item)
		result[i] = resource.ToArray(ctx)
	}

	return result
}

// ConditionalResource provides conditional resource functionality
type ConditionalResource struct {
	*BaseJsonResource
	condition func(ctx *gin.Context) bool
}

// NewConditionalResource creates a new conditional resource
func NewConditionalResource(resource interface{}, condition func(ctx *gin.Context) bool) *ConditionalResource {
	return &ConditionalResource{
		BaseJsonResource: NewJsonResource(resource),
		condition:        condition,
	}
}

// ToArray converts the resource to an array only if condition is met
func (cr *ConditionalResource) ToArray(ctx *gin.Context) map[string]interface{} {
	if cr.condition != nil && !cr.condition(ctx) {
		return map[string]interface{}{}
	}
	return cr.BaseJsonResource.ToArray(ctx)
}

// MergeWhen conditionally merges data
func (cr *ConditionalResource) MergeWhen(condition bool, data map[string]interface{}) map[string]interface{} {
	if !condition {
		return map[string]interface{}{}
	}
	return data
}

// When conditionally includes data
func (cr *ConditionalResource) When(condition bool, value interface{}) interface{} {
	if !condition {
		return nil
	}
	return value
}

// WhenLoaded includes data when relationship is loaded
func (cr *ConditionalResource) WhenLoaded(relationship string, value interface{}) interface{} {
	// This would need to check if the relationship is loaded
	// For now, we'll assume it's always loaded
	return value
}

// PaginatedResourceCollection provides pagination functionality
type PaginatedResourceCollection struct {
	*BaseResourceCollection
	pagination *PaginationMeta
}

// PaginationMeta holds pagination metadata
type PaginationMeta struct {
	CurrentPage  int    `json:"current_page"`
	From         int    `json:"from"`
	LastPage     int    `json:"last_page"`
	Path         string `json:"path"`
	PerPage      int    `json:"per_page"`
	To           int    `json:"to"`
	Total        int    `json:"total"`
	FirstPageURL string `json:"first_page_url"`
	LastPageURL  string `json:"last_page_url"`
	NextPageURL  string `json:"next_page_url,omitempty"`
	PrevPageURL  string `json:"prev_page_url,omitempty"`
}

// NewPaginatedResourceCollection creates a new paginated resource collection
func NewPaginatedResourceCollection(collection interface{}, pagination *PaginationMeta) *PaginatedResourceCollection {
	return &PaginatedResourceCollection{
		BaseResourceCollection: NewResourceCollection(collection),
		pagination:             pagination,
	}
}

// ToArray converts the paginated collection to an array
func (prc *PaginatedResourceCollection) ToArray(ctx *gin.Context) map[string]interface{} {
	result := prc.BaseResourceCollection.ToArray(ctx)

	// Add pagination metadata
	result["meta"] = prc.pagination

	// Add pagination links
	result["links"] = map[string]interface{}{
		"first": prc.pagination.FirstPageURL,
		"last":  prc.pagination.LastPageURL,
		"prev":  prc.pagination.PrevPageURL,
		"next":  prc.pagination.NextPageURL,
	}

	return result
}

// ResourceResponse creates a JSON response from a resource
func ResourceResponse(ctx *gin.Context, resource JsonResource, status ...int) {
	statusCode := 200
	if len(status) > 0 {
		statusCode = status[0]
	}

	data, err := resource.ToJSON(ctx)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to serialize resource"})
		return
	}

	ctx.Data(statusCode, "application/json", data)
}

// CollectionResponse creates a JSON response from a collection
func CollectionResponse(ctx *gin.Context, collection ResourceCollection, status ...int) {
	statusCode := 200
	if len(status) > 0 {
		statusCode = status[0]
	}

	data, err := collection.ToJSON(ctx)
	if err != nil {
		ctx.JSON(500, gin.H{"error": "Failed to serialize collection"})
		return
	}

	ctx.Data(statusCode, "application/json", data)
}

// Helper functions for common resource patterns

// WhenFunc creates a conditional function
func WhenFunc(condition bool) func(ctx *gin.Context) bool {
	return func(ctx *gin.Context) bool {
		return condition
	}
}

// WhenAuthFunc creates a conditional function based on authentication
func WhenAuthFunc() func(ctx *gin.Context) bool {
	return func(ctx *gin.Context) bool {
		_, exists := ctx.Get("user_id")
		return exists
	}
}

// WhenRoleFunc creates a conditional function based on user role
func WhenRoleFunc(role string) func(ctx *gin.Context) bool {
	return func(ctx *gin.Context) bool {
		userRole, exists := ctx.Get("user_role")
		if !exists {
			return false
		}
		return userRole == role
	}
}

// MakeResource creates a resource from any data
func MakeResource(data interface{}) JsonResource {
	return NewJsonResource(data)
}

// MakeCollection creates a collection from any data
func MakeCollection(data interface{}) ResourceCollection {
	return NewResourceCollection(data)
}

// MakePaginatedCollection creates a paginated collection
func MakePaginatedCollection(data interface{}, pagination *PaginationMeta) *PaginatedResourceCollection {
	return NewPaginatedResourceCollection(data, pagination)
}
