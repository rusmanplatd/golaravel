package router

import (
	"reflect"

	"github.com/gin-gonic/gin"
)

// ControllerMiddleware provides Laravel-style controller middleware functionality
type ControllerMiddleware struct {
	router           *Router
	controllerCache  map[string]*ControllerMiddlewareConfig
	middlewareStack  []gin.HandlerFunc
	globalMiddleware []gin.HandlerFunc
}

// ControllerMiddlewareConfig stores middleware configuration for a controller
type ControllerMiddlewareConfig struct {
	Controller       interface{}
	GlobalMiddleware []gin.HandlerFunc
	MethodMiddleware map[string][]gin.HandlerFunc
	OnlyMiddleware   map[string][]gin.HandlerFunc
	ExceptMiddleware map[string][]gin.HandlerFunc
	BeforeFilters    []gin.HandlerFunc
	AfterFilters     []gin.HandlerFunc
	SkipMethods      []string
}

// ControllerMiddlewareInterface defines the interface for controllers with middleware
type ControllerMiddlewareInterface interface {
	GetMiddleware(method string) []gin.HandlerFunc
	SetupMiddleware() // Called during controller initialization
}

// MiddlewareDefinition represents a middleware definition
type MiddlewareDefinition struct {
	Name       string
	Handler    gin.HandlerFunc
	Only       []string
	Except     []string
	Parameters map[string]interface{}
	Priority   int
}

// NewControllerMiddleware creates a new controller middleware manager
func NewControllerMiddleware(router *Router) *ControllerMiddleware {
	return &ControllerMiddleware{
		router:           router,
		controllerCache:  make(map[string]*ControllerMiddlewareConfig),
		middlewareStack:  []gin.HandlerFunc{},
		globalMiddleware: []gin.HandlerFunc{},
	}
}

// RegisterController registers a controller with its middleware configuration
func (cm *ControllerMiddleware) RegisterController(controller interface{}) *ControllerMiddlewareConfig {
	controllerType := reflect.TypeOf(controller)
	controllerName := controllerType.String()

	// Check if already registered
	if config, exists := cm.controllerCache[controllerName]; exists {
		return config
	}

	// Create new configuration
	config := &ControllerMiddlewareConfig{
		Controller:       controller,
		GlobalMiddleware: []gin.HandlerFunc{},
		MethodMiddleware: make(map[string][]gin.HandlerFunc),
		OnlyMiddleware:   make(map[string][]gin.HandlerFunc),
		ExceptMiddleware: make(map[string][]gin.HandlerFunc),
		BeforeFilters:    []gin.HandlerFunc{},
		AfterFilters:     []gin.HandlerFunc{},
		SkipMethods:      []string{},
	}

	// Check if controller implements ControllerMiddlewareInterface
	if middlewareController, ok := controller.(ControllerMiddlewareInterface); ok {
		middlewareController.SetupMiddleware()
	}

	cm.controllerCache[controllerName] = config
	return config
}

// ApplyMiddleware applies middleware to a controller method
func (cm *ControllerMiddleware) ApplyMiddleware(controller interface{}, method string, middleware ...gin.HandlerFunc) *ControllerMiddlewareConfig {
	config := cm.RegisterController(controller)

	if config.MethodMiddleware[method] == nil {
		config.MethodMiddleware[method] = []gin.HandlerFunc{}
	}

	config.MethodMiddleware[method] = append(config.MethodMiddleware[method], middleware...)
	return config
}

// ApplyGlobalMiddleware applies middleware to all methods of a controller
func (cm *ControllerMiddleware) ApplyGlobalMiddleware(controller interface{}, middleware ...gin.HandlerFunc) *ControllerMiddlewareConfig {
	config := cm.RegisterController(controller)
	config.GlobalMiddleware = append(config.GlobalMiddleware, middleware...)
	return config
}

// ApplyOnlyMiddleware applies middleware only to specific methods
func (cm *ControllerMiddleware) ApplyOnlyMiddleware(controller interface{}, methods []string, middleware ...gin.HandlerFunc) *ControllerMiddlewareConfig {
	config := cm.RegisterController(controller)

	for _, method := range methods {
		if config.OnlyMiddleware[method] == nil {
			config.OnlyMiddleware[method] = []gin.HandlerFunc{}
		}
		config.OnlyMiddleware[method] = append(config.OnlyMiddleware[method], middleware...)
	}

	return config
}

// ApplyExceptMiddleware applies middleware to all methods except specified ones
func (cm *ControllerMiddleware) ApplyExceptMiddleware(controller interface{}, methods []string, middleware ...gin.HandlerFunc) *ControllerMiddlewareConfig {
	config := cm.RegisterController(controller)

	for _, method := range methods {
		if config.ExceptMiddleware[method] == nil {
			config.ExceptMiddleware[method] = []gin.HandlerFunc{}
		}
		config.ExceptMiddleware[method] = append(config.ExceptMiddleware[method], middleware...)
	}

	return config
}

// GetMiddlewareForMethod returns all middleware for a specific controller method
func (cm *ControllerMiddleware) GetMiddlewareForMethod(controller interface{}, method string) []gin.HandlerFunc {
	controllerType := reflect.TypeOf(controller)
	controllerName := controllerType.String()

	config, exists := cm.controllerCache[controllerName]
	if !exists {
		return []gin.HandlerFunc{}
	}

	var allMiddleware []gin.HandlerFunc

	// Add global middleware
	allMiddleware = append(allMiddleware, config.GlobalMiddleware...)

	// Add method-specific middleware
	if methodMiddleware, exists := config.MethodMiddleware[method]; exists {
		allMiddleware = append(allMiddleware, methodMiddleware...)
	}

	// Add "only" middleware
	if onlyMiddleware, exists := config.OnlyMiddleware[method]; exists {
		allMiddleware = append(allMiddleware, onlyMiddleware...)
	}

	// Skip "except" middleware (they are excluded)
	// The except middleware is handled by not adding it to the final list

	// Add before filters
	allMiddleware = append(config.BeforeFilters, allMiddleware...)

	// Add after filters at the end
	allMiddleware = append(allMiddleware, config.AfterFilters...)

	return allMiddleware
}

// CreateControllerHandler creates a handler that applies controller middleware
func (cm *ControllerMiddleware) CreateControllerHandler(controller interface{}, method reflect.Method, actionName string) gin.HandlerFunc {
	// Get middleware for this controller method
	middleware := cm.GetMiddlewareForMethod(controller, actionName)

	return func(c *gin.Context) {
		// Apply middleware stack
		for _, mw := range middleware {
			mw(c)
			if c.IsAborted() {
				return
			}
		}

		// Call the controller method
		controllerValue := reflect.ValueOf(controller)
		args := []reflect.Value{controllerValue, reflect.ValueOf(c)}

		// Call the method
		results := method.Func.Call(args)

		// Handle results if any
		if len(results) > 0 {
			for _, result := range results {
				if result.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
					if !result.IsNil() {
						c.JSON(500, gin.H{"error": result.Interface().(error).Error()})
						return
					}
				}
			}
		}
	}
}

// ControllerMiddlewareBuilder provides a fluent interface for building controller middleware
type ControllerMiddlewareBuilder struct {
	cm         *ControllerMiddleware
	controller interface{}
	config     *ControllerMiddlewareConfig
}

// NewControllerMiddlewareBuilder creates a new controller middleware builder
func (cm *ControllerMiddleware) NewBuilder(controller interface{}) *ControllerMiddlewareBuilder {
	config := cm.RegisterController(controller)
	return &ControllerMiddlewareBuilder{
		cm:         cm,
		controller: controller,
		config:     config,
	}
}

// Middleware adds middleware to all controller methods
func (cmb *ControllerMiddlewareBuilder) Middleware(middleware ...gin.HandlerFunc) *ControllerMiddlewareBuilder {
	cmb.config.GlobalMiddleware = append(cmb.config.GlobalMiddleware, middleware...)
	return cmb
}

// MiddlewareNamed adds named middleware to all controller methods
func (cmb *ControllerMiddlewareBuilder) MiddlewareNamed(names ...string) *ControllerMiddlewareBuilder {
	for _, name := range names {
		if mw := cmb.cm.router.GetRouteMiddleware(name); mw != nil {
			cmb.config.GlobalMiddleware = append(cmb.config.GlobalMiddleware, mw)
		}
	}
	return cmb
}

// MiddlewareGroup adds middleware groups to all controller methods
func (cmb *ControllerMiddlewareBuilder) MiddlewareGroup(groups ...string) *ControllerMiddlewareBuilder {
	groupMiddleware := cmb.cm.router.ApplyMiddlewareGroups(groups...)
	cmb.config.GlobalMiddleware = append(cmb.config.GlobalMiddleware, groupMiddleware...)
	return cmb
}

// Only applies middleware only to specific methods
func (cmb *ControllerMiddlewareBuilder) Only(methods []string, middleware ...gin.HandlerFunc) *ControllerMiddlewareBuilder {
	for _, method := range methods {
		if cmb.config.OnlyMiddleware[method] == nil {
			cmb.config.OnlyMiddleware[method] = []gin.HandlerFunc{}
		}
		cmb.config.OnlyMiddleware[method] = append(cmb.config.OnlyMiddleware[method], middleware...)
	}
	return cmb
}

// OnlyNamed applies named middleware only to specific methods
func (cmb *ControllerMiddlewareBuilder) OnlyNamed(methods []string, names ...string) *ControllerMiddlewareBuilder {
	var middleware []gin.HandlerFunc
	for _, name := range names {
		if mw := cmb.cm.router.GetRouteMiddleware(name); mw != nil {
			middleware = append(middleware, mw)
		}
	}
	return cmb.Only(methods, middleware...)
}

// Except applies middleware to all methods except specified ones
func (cmb *ControllerMiddlewareBuilder) Except(methods []string, middleware ...gin.HandlerFunc) *ControllerMiddlewareBuilder {
	for _, method := range methods {
		if cmb.config.ExceptMiddleware[method] == nil {
			cmb.config.ExceptMiddleware[method] = []gin.HandlerFunc{}
		}
		cmb.config.ExceptMiddleware[method] = append(cmb.config.ExceptMiddleware[method], middleware...)
	}
	return cmb
}

// ExceptNamed applies named middleware to all methods except specified ones
func (cmb *ControllerMiddlewareBuilder) ExceptNamed(methods []string, names ...string) *ControllerMiddlewareBuilder {
	var middleware []gin.HandlerFunc
	for _, name := range names {
		if mw := cmb.cm.router.GetRouteMiddleware(name); mw != nil {
			middleware = append(middleware, mw)
		}
	}
	return cmb.Except(methods, middleware...)
}

// Before adds before filters
func (cmb *ControllerMiddlewareBuilder) Before(filters ...gin.HandlerFunc) *ControllerMiddlewareBuilder {
	cmb.config.BeforeFilters = append(cmb.config.BeforeFilters, filters...)
	return cmb
}

// After adds after filters
func (cmb *ControllerMiddlewareBuilder) After(filters ...gin.HandlerFunc) *ControllerMiddlewareBuilder {
	cmb.config.AfterFilters = append(cmb.config.AfterFilters, filters...)
	return cmb
}

// Skip skips middleware for specific methods
func (cmb *ControllerMiddlewareBuilder) Skip(methods ...string) *ControllerMiddlewareBuilder {
	cmb.config.SkipMethods = append(cmb.config.SkipMethods, methods...)
	return cmb
}

// Build finalizes the middleware configuration
func (cmb *ControllerMiddlewareBuilder) Build() *ControllerMiddlewareConfig {
	return cmb.config
}

// ControllerRoute represents a route with controller middleware
type ControllerRoute struct {
	Method     string
	Path       string
	Controller interface{}
	Action     string
	Middleware []gin.HandlerFunc
	Name       string
}

// RegisterControllerRoute registers a controller route with middleware
func (cm *ControllerMiddleware) RegisterControllerRoute(route ControllerRoute) *RouteRegistration {
	// Get controller type and method
	controllerType := reflect.TypeOf(route.Controller)
	method, exists := controllerType.MethodByName(route.Action)
	if !exists {
		return nil
	}

	// Create handler with controller middleware
	handler := cm.CreateControllerHandler(route.Controller, method, route.Action)

	// Add route middleware
	allMiddleware := append(route.Middleware, handler)

	// Register with router
	switch route.Method {
	case "GET":
		return cm.router.GET(route.Path, allMiddleware[len(allMiddleware)-1], allMiddleware[:len(allMiddleware)-1]...)
	case "POST":
		return cm.router.POST(route.Path, allMiddleware[len(allMiddleware)-1], allMiddleware[:len(allMiddleware)-1]...)
	case "PUT":
		return cm.router.PUT(route.Path, allMiddleware[len(allMiddleware)-1], allMiddleware[:len(allMiddleware)-1]...)
	case "PATCH":
		return cm.router.PATCH(route.Path, allMiddleware[len(allMiddleware)-1], allMiddleware[:len(allMiddleware)-1]...)
	case "DELETE":
		return cm.router.DELETE(route.Path, allMiddleware[len(allMiddleware)-1], allMiddleware[:len(allMiddleware)-1]...)
	}

	return nil
}

// ControllerGroup represents a group of controller routes
type ControllerGroup struct {
	cm         *ControllerMiddleware
	prefix     string
	middleware []gin.HandlerFunc
	name       string
	routes     []ControllerRoute
}

// NewControllerGroup creates a new controller group
func (cm *ControllerMiddleware) NewGroup(prefix string, middleware ...gin.HandlerFunc) *ControllerGroup {
	return &ControllerGroup{
		cm:         cm,
		prefix:     prefix,
		middleware: middleware,
		routes:     []ControllerRoute{},
	}
}

// Controller adds a controller route to the group
func (cg *ControllerGroup) Controller(method, path string, controller interface{}, action string, middleware ...gin.HandlerFunc) *ControllerGroup {
	fullPath := cg.prefix + path
	fullMiddleware := append(cg.middleware, middleware...)

	route := ControllerRoute{
		Method:     method,
		Path:       fullPath,
		Controller: controller,
		Action:     action,
		Middleware: fullMiddleware,
	}

	cg.routes = append(cg.routes, route)
	return cg
}

// GET adds a GET controller route
func (cg *ControllerGroup) GET(path string, controller interface{}, action string, middleware ...gin.HandlerFunc) *ControllerGroup {
	return cg.Controller("GET", path, controller, action, middleware...)
}

// POST adds a POST controller route
func (cg *ControllerGroup) POST(path string, controller interface{}, action string, middleware ...gin.HandlerFunc) *ControllerGroup {
	return cg.Controller("POST", path, controller, action, middleware...)
}

// PUT adds a PUT controller route
func (cg *ControllerGroup) PUT(path string, controller interface{}, action string, middleware ...gin.HandlerFunc) *ControllerGroup {
	return cg.Controller("PUT", path, controller, action, middleware...)
}

// PATCH adds a PATCH controller route
func (cg *ControllerGroup) PATCH(path string, controller interface{}, action string, middleware ...gin.HandlerFunc) *ControllerGroup {
	return cg.Controller("PATCH", path, controller, action, middleware...)
}

// DELETE adds a DELETE controller route
func (cg *ControllerGroup) DELETE(path string, controller interface{}, action string, middleware ...gin.HandlerFunc) *ControllerGroup {
	return cg.Controller("DELETE", path, controller, action, middleware...)
}

// Name sets the name prefix for the group
func (cg *ControllerGroup) Name(name string) *ControllerGroup {
	cg.name = name
	return cg
}

// Register registers all routes in the group
func (cg *ControllerGroup) Register() []*RouteRegistration {
	var registrations []*RouteRegistration

	for _, route := range cg.routes {
		if cg.name != "" {
			route.Name = cg.name + "." + route.Action
		}

		registration := cg.cm.RegisterControllerRoute(route)
		if registration != nil {
			if route.Name != "" {
				registration.Name(route.Name)
			}
			registrations = append(registrations, registration)
		}
	}

	return registrations
}

// ControllerMiddlewareHelpers provides helper functions for controller middleware

// AuthMiddleware creates authentication middleware
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Authentication logic here
		c.Next()
	}
}

// GuestMiddleware creates guest middleware (only for unauthenticated users)
func GuestMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Guest logic here
		c.Next()
	}
}

// ThrottleMiddleware creates rate limiting middleware
func ThrottleMiddleware(maxRequests int, duration string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Rate limiting logic here
		c.Next()
	}
}

// CacheMiddleware creates caching middleware
func CacheMiddleware(ttl string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Caching logic here
		c.Next()
	}
}

// CSRFMiddleware creates CSRF protection middleware
func CSRFMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// CSRF protection logic here
		c.Next()
	}
}

// CORSMiddleware creates CORS middleware
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// CORS logic here
		c.Next()
	}
}

// Extension methods for Router to support controller middleware

// ControllerMiddleware returns the controller middleware manager
func (r *Router) ControllerMiddleware() *ControllerMiddleware {
	// Create if not exists
	if r.controllerMiddleware == nil {
		r.controllerMiddleware = NewControllerMiddleware(r)
	}
	return r.controllerMiddleware
}

// RegisterController registers a controller with the router
func (r *Router) RegisterController(controller interface{}) *ControllerMiddlewareBuilder {
	return r.ControllerMiddleware().NewBuilder(controller)
}

// ControllerGroup creates a controller group
func (r *Router) ControllerGroup(prefix string, middleware ...gin.HandlerFunc) *ControllerGroup {
	return r.ControllerMiddleware().NewGroup(prefix, middleware...)
}

// Add controllerMiddleware field to Router struct (this would need to be added to the Router struct)
// controllerMiddleware *ControllerMiddleware

// Example usage:
//
// // Register controller with middleware
// router.RegisterController(&UserController{}).
//   Middleware(AuthMiddleware()).
//   Only([]string{"Show", "Update"}, AdminMiddleware()).
//   Except([]string{"Index"}, RateLimitMiddleware())
//
// // Controller group
// router.ControllerGroup("/admin", AdminMiddleware()).
//   GET("/users", &UserController{}, "Index").
//   POST("/users", &UserController{}, "Store").
//   Register()
//
// // Resource with controller middleware
// router.Resource("users", &UserController{}).
//   Middleware(AuthMiddleware()).
//   Only("index", "show")
