package router

import (
	"errors"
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
// Note: This function is deprecated, use GetModel instead
func GetBoundModel(c *gin.Context, param string) (interface{}, bool) {
	return GetModel(c, param)
}

// MustGetBoundModel retrieves a bound model from the context and panics if not found
// Note: This function is deprecated, use MustGetModel instead
func MustGetBoundModel(c *gin.Context, param string) interface{} {
	return MustGetModel(c, param)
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
				return nil, fmt.Errorf("%s", options.NotFoundMsg)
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

// ModelResolver represents a function that resolves a model from a route parameter
type ModelResolver func(value string, c *gin.Context) (interface{}, error)

// ModelBindingConfig configures model binding for a specific model
type ModelBindingConfig struct {
	ModelType    reflect.Type
	KeyName      string // The field name to use for binding (default: "id")
	RouteKey     string // The route parameter name (default: model name)
	Resolver     ModelResolver
	NotFoundFunc func(*gin.Context) // Custom 404 handler
}

// ModelBinder manages route model binding
type ModelBinder struct {
	db        *gorm.DB
	bindings  map[string]*ModelBindingConfig
	resolvers map[reflect.Type]ModelResolver
}

// NewModelBinder creates a new model binder
func NewModelBinder(db *gorm.DB) *ModelBinder {
	return &ModelBinder{
		db:        db,
		bindings:  make(map[string]*ModelBindingConfig),
		resolvers: make(map[reflect.Type]ModelResolver),
	}
}

// Bind registers a model for route binding
func (mb *ModelBinder) Bind(routeKey string, model interface{}, options ...BindingOption) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	config := &ModelBindingConfig{
		ModelType: modelType,
		KeyName:   "id", // Default to ID field
		RouteKey:  routeKey,
		Resolver:  mb.defaultResolver,
	}

	// Apply options
	for _, option := range options {
		option(config)
	}

	mb.bindings[routeKey] = config
}

// BindingOption represents an option for model binding configuration
type BindingOption func(*ModelBindingConfig)

// WithKeyName sets the field name to use for binding
func WithKeyName(keyName string) BindingOption {
	return func(config *ModelBindingConfig) {
		config.KeyName = keyName
	}
}

// WithResolver sets a custom resolver function
func WithResolver(resolver ModelResolver) BindingOption {
	return func(config *ModelBindingConfig) {
		config.Resolver = resolver
	}
}

// WithNotFoundHandler sets a custom 404 handler
func WithNotFoundHandler(handler func(*gin.Context)) BindingOption {
	return func(config *ModelBindingConfig) {
		config.NotFoundFunc = handler
	}
}

// RegisterGlobalResolver registers a global resolver for a model type
func (mb *ModelBinder) RegisterGlobalResolver(model interface{}, resolver ModelResolver) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	mb.resolvers[modelType] = resolver
}

// Middleware creates a middleware that performs model binding
func (mb *ModelBinder) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get route parameters
		params := c.Params

		// Process each binding
		for routeKey, config := range mb.bindings {
			// Check if this route parameter exists
			value := ""
			for _, param := range params {
				if param.Key == routeKey {
					value = param.Value
					break
				}
			}

			if value != "" {
				// Resolve the model
				model, err := config.Resolver(value, c)
				if err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						// Handle 404
						if config.NotFoundFunc != nil {
							config.NotFoundFunc(c)
						} else {
							c.JSON(404, gin.H{"error": "Resource not found"})
						}
						c.Abort()
						return
					}
					// Handle other errors
					c.JSON(500, gin.H{"error": "Internal server error"})
					c.Abort()
					return
				}

				// Store the resolved model in context
				c.Set(routeKey, model)
				c.Set(fmt.Sprintf("%s_model", routeKey), model)
			}
		}

		c.Next()
	}
}

// defaultResolver is the default model resolver
func (mb *ModelBinder) defaultResolver(value string, c *gin.Context) (interface{}, error) {
	// This should be implemented based on the specific binding configuration
	// For now, return an error
	return nil, errors.New("no resolver configured")
}

// CreateResolver creates a resolver for a specific model type
func (mb *ModelBinder) CreateResolver(model interface{}, keyName string) ModelResolver {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	return func(value string, c *gin.Context) (interface{}, error) {
		// Create a new instance of the model
		modelPtr := reflect.New(modelType)
		modelInstance := modelPtr.Interface()

		// Build the query
		query := mb.db.Model(modelInstance)

		// Apply scopes if the model supports them
		if scopable, ok := modelInstance.(interface{ ApplyScopes(*gorm.DB) *gorm.DB }); ok {
			query = scopable.ApplyScopes(query)
		}

		// Perform the query based on key type
		switch keyName {
		case "id":
			// Try to parse as integer first, then as string
			if id, err := strconv.Atoi(value); err == nil {
				query = query.Where("id = ?", id)
			} else {
				// Assume it's a ULID or UUID
				query = query.Where("id = ?", value)
			}
		case "slug":
			query = query.Where("slug = ?", value)
		case "uuid":
			query = query.Where("uuid = ?", value)
		default:
			query = query.Where(fmt.Sprintf("%s = ?", keyName), value)
		}

		// Execute the query
		if err := query.First(modelInstance).Error; err != nil {
			return nil, err
		}

		return modelInstance, nil
	}
}

// ImplicitBinding enables implicit binding for a model
func (mb *ModelBinder) ImplicitBinding(model interface{}, keyName ...string) {
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	// Determine the route key (model name in snake_case)
	routeKey := toSnakeCase(modelType.Name())

	// Determine the key name
	key := "id"
	if len(keyName) > 0 {
		key = keyName[0]
	}

	// Create resolver
	resolver := mb.CreateResolver(model, key)

	// Register the binding
	mb.Bind(routeKey, model, WithKeyName(key), WithResolver(resolver))
}

// ExplicitBinding enables explicit binding with custom configuration
func (mb *ModelBinder) ExplicitBinding(routeKey string, model interface{}, options ...BindingOption) {
	mb.Bind(routeKey, model, options...)
}

// GetModel retrieves a bound model from the context
func GetModel(c *gin.Context, key string) (interface{}, bool) {
	value, exists := c.Get(key)
	return value, exists
}

// GetModelAs retrieves a bound model from the context and casts it to the specified type
func GetModelAs[T any](c *gin.Context, key string) (*T, bool) {
	if value, exists := c.Get(key); exists {
		if model, ok := value.(*T); ok {
			return model, true
		}
	}
	return nil, false
}

// MustGetModel retrieves a bound model from the context or panics
func MustGetModel(c *gin.Context, key string) interface{} {
	value, exists := c.Get(key)
	if !exists {
		panic(fmt.Sprintf("Model '%s' not found in context", key))
	}
	return value
}

// MustGetModelAs retrieves a bound model from the context and casts it to the specified type or panics
func MustGetModelAs[T any](c *gin.Context, key string) *T {
	model, ok := GetModelAs[T](c, key)
	if !ok {
		panic(fmt.Sprintf("Model '%s' not found or invalid type in context", key))
	}
	return model
}

// AdvancedModelBinder provides advanced model binding features
type AdvancedModelBinder struct {
	*ModelBinder
	cache      map[string]interface{}
	middleware []gin.HandlerFunc
}

// NewAdvancedModelBinder creates a new advanced model binder
func NewAdvancedModelBinder(db *gorm.DB) *AdvancedModelBinder {
	return &AdvancedModelBinder{
		ModelBinder: NewModelBinder(db),
		cache:       make(map[string]interface{}),
		middleware:  []gin.HandlerFunc{},
	}
}

// WithCache enables caching for model binding
func (amb *AdvancedModelBinder) WithCache(enabled bool) *AdvancedModelBinder {
	// Cache implementation would go here
	return amb
}

// WithMiddleware adds middleware to be executed during model binding
func (amb *AdvancedModelBinder) WithMiddleware(middleware ...gin.HandlerFunc) *AdvancedModelBinder {
	amb.middleware = append(amb.middleware, middleware...)
	return amb
}

// BindWithPolicy binds a model with a policy check
func (amb *AdvancedModelBinder) BindWithPolicy(routeKey string, model interface{}, policy string, options ...BindingOption) {
	// Create a resolver that includes policy checking
	originalResolver := amb.CreateResolver(model, "id")

	policyResolver := func(value string, c *gin.Context) (interface{}, error) {
		// First resolve the model
		modelInstance, err := originalResolver(value, c)
		if err != nil {
			return nil, err
		}

		// Then check the policy
		if err := amb.checkPolicy(c, policy, modelInstance); err != nil {
			return nil, err
		}

		return modelInstance, nil
	}

	options = append(options, WithResolver(policyResolver))
	amb.Bind(routeKey, model, options...)
}

// checkPolicy checks if the current user has permission for the given policy
func (amb *AdvancedModelBinder) checkPolicy(c *gin.Context, policy string, model interface{}) error {
	// Policy checking implementation would go here
	// For now, just return nil (allow all)
	return nil
}

// BindWithScope binds a model with a specific scope
func (amb *AdvancedModelBinder) BindWithScope(routeKey string, model interface{}, scope string, options ...BindingOption) {
	// Create a resolver that applies the scope
	modelType := reflect.TypeOf(model)
	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}

	scopedResolver := func(value string, c *gin.Context) (interface{}, error) {
		// Create a new instance of the model
		modelPtr := reflect.New(modelType)
		modelInstance := modelPtr.Interface()

		// Build the query with scope
		query := amb.db.Model(modelInstance)

		// Apply the specific scope
		query = amb.applyScope(query, scope, c)

		// Perform the query
		if err := query.Where("id = ?", value).First(modelInstance).Error; err != nil {
			return nil, err
		}

		return modelInstance, nil
	}

	options = append(options, WithResolver(scopedResolver))
	amb.Bind(routeKey, model, options...)
}

// applyScope applies a named scope to the query
func (amb *AdvancedModelBinder) applyScope(query *gorm.DB, scope string, c *gin.Context) *gorm.DB {
	// Scope application implementation would go here
	// For now, just return the query unchanged
	return query
}

// MultiBinding allows binding multiple models from a single route parameter
type MultiBinding struct {
	binder   *ModelBinder
	bindings []MultiBindingConfig
}

// MultiBindingConfig configures a multi-model binding
type MultiBindingConfig struct {
	Key      string
	Model    interface{}
	Resolver ModelResolver
}

// NewMultiBinding creates a new multi-binding
func NewMultiBinding(binder *ModelBinder) *MultiBinding {
	return &MultiBinding{
		binder:   binder,
		bindings: []MultiBindingConfig{},
	}
}

// Add adds a model to the multi-binding
func (mb *MultiBinding) Add(key string, model interface{}, resolver ModelResolver) *MultiBinding {
	mb.bindings = append(mb.bindings, MultiBindingConfig{
		Key:      key,
		Model:    model,
		Resolver: resolver,
	})
	return mb
}

// Resolve resolves all models in the multi-binding
func (mb *MultiBinding) Resolve(value string, c *gin.Context) error {
	for _, binding := range mb.bindings {
		model, err := binding.Resolver(value, c)
		if err != nil {
			return err
		}
		c.Set(binding.Key, model)
	}
	return nil
}

// Utility functions

// toSnakeCase converts a string to snake_case
func toSnakeCase(str string) string {
	var result []rune
	for i, r := range str {
		if i > 0 && 'A' <= r && r <= 'Z' {
			result = append(result, '_')
		}
		result = append(result, r)
	}
	return strings.ToLower(string(result))
}

// Helper functions for common binding patterns

// BindUser binds a User model to the "user" route parameter
func BindUser(binder *ModelBinder, userModel interface{}) {
	binder.ImplicitBinding(userModel)
}

// BindUserBySlug binds a User model by slug
func BindUserBySlug(binder *ModelBinder, userModel interface{}) {
	binder.ImplicitBinding(userModel, "slug")
}

// BindTenant binds a Tenant model to the "tenant" route parameter
func BindTenant(binder *ModelBinder, tenantModel interface{}) {
	binder.ImplicitBinding(tenantModel)
}

// BindPost binds a Post model to the "post" route parameter
func BindPost(binder *ModelBinder, postModel interface{}) {
	binder.ImplicitBinding(postModel)
}

// RouteModelBindingServiceProvider provides route model binding services
type RouteModelBindingServiceProvider struct {
	binder *ModelBinder
}

// NewRouteModelBindingServiceProvider creates a new service provider
func NewRouteModelBindingServiceProvider(db *gorm.DB) *RouteModelBindingServiceProvider {
	return &RouteModelBindingServiceProvider{
		binder: NewModelBinder(db),
	}
}

// GetBinder returns the model binder
func (rmbsp *RouteModelBindingServiceProvider) GetBinder() *ModelBinder {
	return rmbsp.binder
}

// RegisterBindings registers all model bindings
func (rmbsp *RouteModelBindingServiceProvider) RegisterBindings() {
	// This would be called from a service provider to register all bindings
	// Example:
	// rmbsp.binder.ImplicitBinding(&models.User{})
	// rmbsp.binder.ImplicitBinding(&models.Post{})
	// rmbsp.binder.BindWithPolicy("admin_user", &models.User{}, "admin")
}

// ApplyToRouter applies model binding middleware to a router
func (rmbsp *RouteModelBindingServiceProvider) ApplyToRouter(router *gin.Engine) {
	router.Use(rmbsp.binder.Middleware())
}

// Example usage patterns

// ExampleController demonstrates how to use model binding in controllers
type ExampleController struct{}

// ShowUser demonstrates accessing a bound user model
func (ec *ExampleController) ShowUser(c *gin.Context) {
	// Get the bound user model
	user, exists := GetModel(c, "user")
	if !exists {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	c.JSON(200, gin.H{"user": user})
}

// ShowUserTyped demonstrates accessing a bound user model with type safety
func (ec *ExampleController) ShowUserTyped(c *gin.Context) {
	// This would work if we had a User type defined
	// user := MustGetModelAs[models.User](c, "user")
	// c.JSON(200, gin.H{"user": user})
}

// UpdateUser demonstrates updating a bound model
func (ec *ExampleController) UpdateUser(c *gin.Context) {
	user, exists := GetModel(c, "user")
	if !exists {
		c.JSON(404, gin.H{"error": "User not found"})
		return
	}

	// Update the user model
	// ... update logic here

	c.JSON(200, gin.H{"user": user})
}

// NestedBinding demonstrates nested model binding
func (ec *ExampleController) ShowUserPost(c *gin.Context) {
	user, _ := GetModel(c, "user")
	post, _ := GetModel(c, "post")

	c.JSON(200, gin.H{
		"user": user,
		"post": post,
	})
}
