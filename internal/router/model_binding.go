package router

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// ModelBindingInterface defines the interface for model binding
type ModelBindingInterface interface {
	GetRouteKeyName() string
	GetRouteKey() interface{}
	ResolveRouteBinding(value string) (interface{}, error)
}

// DefaultModelBinding provides default model binding functionality
type DefaultModelBinding struct {
	Model interface{}
	DB    *gorm.DB
}

// NewDefaultModelBinding creates a new default model binding
func NewDefaultModelBinding(model interface{}, db *gorm.DB) *DefaultModelBinding {
	return &DefaultModelBinding{
		Model: model,
		DB:    db,
	}
}

// GetRouteKeyName returns the default route key name
func (dmb *DefaultModelBinding) GetRouteKeyName() string {
	return "id"
}

// GetRouteKey returns the route key value
func (dmb *DefaultModelBinding) GetRouteKey() interface{} {
	return dmb.getFieldValue(dmb.GetRouteKeyName())
}

// ResolveRouteBinding resolves a model from a route parameter
func (dmb *DefaultModelBinding) ResolveRouteBinding(value string) (interface{}, error) {
	// Get the model type
	modelType := reflect.TypeOf(dmb.Model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	// Create a new instance of the model
	modelValue := reflect.New(modelType)
	model := modelValue.Interface()

	// Build the query
	query := dmb.DB.Model(model)

	// Determine the field to search by
	keyName := dmb.GetRouteKeyName()

	// Handle different key types
	if keyName == "id" {
		// Try to parse as integer first, then as string
		if id, err := strconv.Atoi(value); err == nil {
			query = query.Where("id = ?", id)
		} else {
			// Assume it's a ULID or UUID
			query = query.Where("id = ?", value)
		}
	} else {
		query = query.Where(keyName+" = ?", value)
	}

	// Execute the query
	if err := query.First(model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("model not found")
		}
		return nil, err
	}

	return model, nil
}

// getFieldValue gets a field value from the model using reflection
func (dmb *DefaultModelBinding) getFieldValue(fieldName string) interface{} {
	modelValue := reflect.ValueOf(dmb.Model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	fieldValue := modelValue.FieldByName(strings.Title(fieldName))
	if !fieldValue.IsValid() {
		return nil
	}

	return fieldValue.Interface()
}

// UlidModelBinding provides ULID-based model binding
type UlidModelBinding struct {
	*DefaultModelBinding
}

// NewUlidModelBinding creates a new ULID model binding
func NewUlidModelBinding(model interface{}, db *gorm.DB) *UlidModelBinding {
	return &UlidModelBinding{
		DefaultModelBinding: NewDefaultModelBinding(model, db),
	}
}

// GetRouteKeyName returns the ULID route key name
func (umb *UlidModelBinding) GetRouteKeyName() string {
	return "id"
}

// ResolveRouteBinding resolves a model using ULID
func (umb *UlidModelBinding) ResolveRouteBinding(value string) (interface{}, error) {
	// Validate ULID format
	if len(value) != 26 {
		return nil, fmt.Errorf("invalid ULID format")
	}

	return umb.DefaultModelBinding.ResolveRouteBinding(value)
}

// SlugModelBinding provides slug-based model binding
type SlugModelBinding struct {
	*DefaultModelBinding
	SlugField string
}

// NewSlugModelBinding creates a new slug model binding
func NewSlugModelBinding(model interface{}, db *gorm.DB, slugField string) *SlugModelBinding {
	return &SlugModelBinding{
		DefaultModelBinding: NewDefaultModelBinding(model, db),
		SlugField:           slugField,
	}
}

// GetRouteKeyName returns the slug route key name
func (smb *SlugModelBinding) GetRouteKeyName() string {
	return smb.SlugField
}

// ResolveRouteBinding resolves a model using slug
func (smb *SlugModelBinding) ResolveRouteBinding(value string) (interface{}, error) {
	// Get the model type
	modelType := reflect.TypeOf(smb.Model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	// Create a new instance of the model
	modelValue := reflect.New(modelType)
	model := modelValue.Interface()

	// Build the query using slug field
	query := smb.DB.Model(model).Where(smb.SlugField+" = ?", value)

	// Execute the query
	if err := query.First(model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("model not found")
		}
		return nil, err
	}

	return model, nil
}

// CustomModelBinding allows custom model binding logic
type CustomModelBinding struct {
	Model    interface{}
	Resolver func(string) (interface{}, error)
	KeyName  string
}

// NewCustomModelBinding creates a new custom model binding
func NewCustomModelBinding(model interface{}, keyName string, resolver func(string) (interface{}, error)) *CustomModelBinding {
	return &CustomModelBinding{
		Model:    model,
		Resolver: resolver,
		KeyName:  keyName,
	}
}

// GetRouteKeyName returns the custom route key name
func (cmb *CustomModelBinding) GetRouteKeyName() string {
	return cmb.KeyName
}

// GetRouteKey returns the route key value
func (cmb *CustomModelBinding) GetRouteKey() interface{} {
	modelValue := reflect.ValueOf(cmb.Model)
	if modelValue.Kind() == reflect.Ptr {
		modelValue = modelValue.Elem()
	}

	fieldValue := modelValue.FieldByName(strings.Title(cmb.KeyName))
	if !fieldValue.IsValid() {
		return nil
	}

	return fieldValue.Interface()
}

// ResolveRouteBinding resolves a model using custom resolver
func (cmb *CustomModelBinding) ResolveRouteBinding(value string) (interface{}, error) {
	return cmb.Resolver(value)
}

// ModelBindingMiddleware creates middleware for automatic model binding
func ModelBindingMiddleware(bindings map[string]ModelBindingInterface) gin.HandlerFunc {
	return func(c *gin.Context) {
		for param, binding := range bindings {
			value := c.Param(param)
			if value != "" {
				if model, err := binding.ResolveRouteBinding(value); err == nil {
					c.Set(param, model)
				} else {
					c.JSON(404, gin.H{"error": "Resource not found"})
					c.Abort()
					return
				}
			}
		}
		c.Next()
	}
}

// BindModel is a helper function to bind a model to a route parameter
func BindModel(c *gin.Context, param string, model interface{}) error {
	value := c.Param(param)
	if value == "" {
		return fmt.Errorf("parameter %s not found", param)
	}

	// Check if model implements ModelBindingInterface
	if binding, ok := model.(ModelBindingInterface); ok {
		resolved, err := binding.ResolveRouteBinding(value)
		if err != nil {
			return err
		}
		c.Set(param, resolved)
		return nil
	}

	// Default binding logic
	return fmt.Errorf("model does not implement ModelBindingInterface")
}

// GetBoundModel retrieves a bound model from the context
func GetBoundModel(c *gin.Context, param string) (interface{}, bool) {
	return c.Get(param)
}

// MustGetBoundModel retrieves a bound model from the context and panics if not found
func MustGetBoundModel(c *gin.Context, param string) interface{} {
	value, exists := c.Get(param)
	if !exists {
		panic(fmt.Sprintf("bound model %s not found in context", param))
	}
	return value
}

// GetBoundModelAs retrieves a bound model from the context and casts it to the specified type
func GetBoundModelAs[T any](c *gin.Context, param string) (T, bool) {
	var zero T
	value, exists := c.Get(param)
	if !exists {
		return zero, false
	}

	if typed, ok := value.(T); ok {
		return typed, true
	}

	return zero, false
}

// MustGetBoundModelAs retrieves a bound model from the context, casts it to the specified type, and panics if not found
func MustGetBoundModelAs[T any](c *gin.Context, param string) T {
	value, ok := GetBoundModelAs[T](c, param)
	if !ok {
		panic(fmt.Sprintf("bound model %s not found or invalid type in context", param))
	}
	return value
}

// RouteModelBindingOptions provides options for route model binding
type RouteModelBindingOptions struct {
	KeyName     string
	NotFoundMsg string
	Transformer func(interface{}) interface{}
}

// DefaultRouteModelBindingOptions returns default options
func DefaultRouteModelBindingOptions() RouteModelBindingOptions {
	return RouteModelBindingOptions{
		KeyName:     "id",
		NotFoundMsg: "Resource not found",
		Transformer: nil,
	}
}

// CreateModelBindingResolver creates a resolver function for model binding
func CreateModelBindingResolver(db *gorm.DB, model interface{}, options RouteModelBindingOptions) func(string) (interface{}, error) {
	return func(value string) (interface{}, error) {
		// Get the model type
		modelType := reflect.TypeOf(model)
		if modelType.Kind() == reflect.Ptr {
			modelType = modelType.Elem()
		}

		// Create a new instance of the model
		modelValue := reflect.New(modelType)
		instance := modelValue.Interface()

		// Build the query
		query := db.Model(instance).Where(options.KeyName+" = ?", value)

		// Execute the query
		if err := query.First(instance).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil, fmt.Errorf(options.NotFoundMsg)
			}
			return nil, err
		}

		// Apply transformer if provided
		if options.Transformer != nil {
			instance = options.Transformer(instance)
		}

		return instance, nil
	}
}

// SoftDeleteModelBinding provides soft delete aware model binding
type SoftDeleteModelBinding struct {
	*DefaultModelBinding
	IncludeDeleted bool
}

// NewSoftDeleteModelBinding creates a new soft delete model binding
func NewSoftDeleteModelBinding(model interface{}, db *gorm.DB, includeDeleted bool) *SoftDeleteModelBinding {
	return &SoftDeleteModelBinding{
		DefaultModelBinding: NewDefaultModelBinding(model, db),
		IncludeDeleted:      includeDeleted,
	}
}

// ResolveRouteBinding resolves a model with soft delete awareness
func (sdmb *SoftDeleteModelBinding) ResolveRouteBinding(value string) (interface{}, error) {
	// Get the model type
	modelType := reflect.TypeOf(sdmb.Model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	// Create a new instance of the model
	modelValue := reflect.New(modelType)
	model := modelValue.Interface()

	// Build the query
	query := sdmb.DB.Model(model)

	// Include deleted records if specified
	if sdmb.IncludeDeleted {
		query = query.Unscoped()
	}

	// Determine the field to search by
	keyName := sdmb.GetRouteKeyName()

	// Handle different key types
	if keyName == "id" {
		// Try to parse as integer first, then as string
		if id, err := strconv.Atoi(value); err == nil {
			query = query.Where("id = ?", id)
		} else {
			// Assume it's a ULID or UUID
			query = query.Where("id = ?", value)
		}
	} else {
		query = query.Where(keyName+" = ?", value)
	}

	// Execute the query
	if err := query.First(model).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("model not found")
		}
		return nil, err
	}

	return model, nil
}
