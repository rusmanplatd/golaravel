package router

import (
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
)

// ResourceController represents a Laravel-style resource controller interface
type ResourceController interface {
	// Standard CRUD operations
	Index(c *gin.Context)   // GET /resource
	Create(c *gin.Context)  // GET /resource/create
	Store(c *gin.Context)   // POST /resource
	Show(c *gin.Context)    // GET /resource/:id
	Edit(c *gin.Context)    // GET /resource/:id/edit
	Update(c *gin.Context)  // PUT/PATCH /resource/:id
	Destroy(c *gin.Context) // DELETE /resource/:id
}

// ResourceControllerOptions provides options for resource controller configuration
type ResourceControllerOptions struct {
	// Only includes only specific actions
	Only []string
	// Except excludes specific actions
	Except []string
	// Names provides custom names for routes
	Names map[string]string
	// Parameters provides custom parameter names
	Parameters map[string]string
	// Middleware applies middleware to all actions
	Middleware []gin.HandlerFunc
	// MiddlewareMap applies middleware to specific actions
	MiddlewareMap map[string][]gin.HandlerFunc
	// APIOnly creates API-only routes (excludes create/edit)
	APIOnly bool
	// Shallow creates shallow nested routes
	Shallow bool
	// As provides a custom route name prefix
	As string
	// Path provides a custom path prefix
	Path string
	// Missing provides a custom handler for missing models
	Missing gin.HandlerFunc
}

// DefaultResourceControllerOptions returns default options
func DefaultResourceControllerOptions() ResourceControllerOptions {
	return ResourceControllerOptions{
		Only:          []string{},
		Except:        []string{},
		Names:         make(map[string]string),
		Parameters:    make(map[string]string),
		Middleware:    []gin.HandlerFunc{},
		MiddlewareMap: make(map[string][]gin.HandlerFunc),
		APIOnly:       false,
		Shallow:       false,
		As:            "",
		Path:          "",
		Missing:       nil,
	}
}

// ResourceAction represents a single resource action
type ResourceAction struct {
	Method     string
	Path       string
	Action     string
	Name       string
	Middleware []gin.HandlerFunc
}

// EnhancedResourceRegistration provides enhanced resource route registration
type EnhancedResourceRegistration struct {
	router     *Router
	name       string
	controller interface{}
	options    ResourceControllerOptions
	actions    []ResourceAction
	routes     []Route
}

// NewEnhancedResourceRegistration creates a new enhanced resource registration
func NewEnhancedResourceRegistration(router *Router, name string, controller interface{}, options ResourceControllerOptions) *EnhancedResourceRegistration {
	return &EnhancedResourceRegistration{
		router:     router,
		name:       name,
		controller: controller,
		options:    options,
		actions:    []ResourceAction{},
		routes:     []Route{},
	}
}

// StandardResourceActions returns the standard resource actions
func StandardResourceActions(name string, apiOnly bool) []ResourceAction {
	singularName := getSingularName(name)
	idParam := singularName + "Id"

	actions := []ResourceAction{
		{Method: "GET", Path: "/" + name, Action: "Index", Name: name + ".index"},
		{Method: "POST", Path: "/" + name, Action: "Store", Name: name + ".store"},
		{Method: "GET", Path: "/" + name + "/:" + idParam, Action: "Show", Name: name + ".show"},
		{Method: "PUT", Path: "/" + name + "/:" + idParam, Action: "Update", Name: name + ".update"},
		{Method: "PATCH", Path: "/" + name + "/:" + idParam, Action: "Update", Name: name + ".update"},
		{Method: "DELETE", Path: "/" + name + "/:" + idParam, Action: "Destroy", Name: name + ".destroy"},
	}

	// Add form routes for web applications
	if !apiOnly {
		actions = append(actions,
			ResourceAction{Method: "GET", Path: "/" + name + "/create", Action: "Create", Name: name + ".create"},
			ResourceAction{Method: "GET", Path: "/" + name + "/:" + idParam + "/edit", Action: "Edit", Name: name + ".edit"},
		)
	}

	return actions
}

// Resource creates enhanced RESTful resource routes
func (r *Router) Resource(name string, controller interface{}, options ...ResourceControllerOptions) *EnhancedResourceRegistration {
	opts := DefaultResourceControllerOptions()
	if len(options) > 0 {
		opts = options[0]
	}

	registration := NewEnhancedResourceRegistration(r, name, controller, opts)
	return registration.register()
}

// APIResource creates API-only resource routes
func (r *Router) APIResource(name string, controller interface{}, options ...ResourceControllerOptions) *EnhancedResourceRegistration {
	opts := DefaultResourceControllerOptions()
	if len(options) > 0 {
		opts = options[0]
	}
	opts.APIOnly = true

	registration := NewEnhancedResourceRegistration(r, name, controller, opts)
	return registration.register()
}

// register registers the resource routes
func (err *EnhancedResourceRegistration) register() *EnhancedResourceRegistration {
	// Get standard actions
	actions := StandardResourceActions(err.name, err.options.APIOnly)

	// Apply custom path if specified
	if err.options.Path != "" {
		for i := range actions {
			actions[i].Path = strings.Replace(actions[i].Path, "/"+err.name, "/"+err.options.Path, 1)
		}
	}

	// Apply custom names if specified
	if err.options.As != "" {
		for i := range actions {
			parts := strings.Split(actions[i].Name, ".")
			if len(parts) == 2 {
				actions[i].Name = err.options.As + "." + parts[1]
			}
		}
	}

	// Apply custom route names
	for i := range actions {
		if customName, exists := err.options.Names[actions[i].Action]; exists {
			actions[i].Name = customName
		}
	}

	// Apply custom parameters
	for i := range actions {
		for oldParam, newParam := range err.options.Parameters {
			actions[i].Path = strings.Replace(actions[i].Path, ":"+oldParam, ":"+newParam, -1)
		}
	}

	// Filter actions based on Only/Except
	actions = err.filterActions(actions)

	// Apply middleware
	for i := range actions {
		// Global middleware for all actions
		actions[i].Middleware = append(actions[i].Middleware, err.options.Middleware...)

		// Specific middleware for this action
		if middleware, exists := err.options.MiddlewareMap[actions[i].Action]; exists {
			actions[i].Middleware = append(actions[i].Middleware, middleware...)
		}
	}

	err.actions = actions

	// Register routes with the router
	err.registerRoutes()

	return err
}

// filterActions filters actions based on Only/Except options
func (err *EnhancedResourceRegistration) filterActions(actions []ResourceAction) []ResourceAction {
	if len(err.options.Only) > 0 {
		var filtered []ResourceAction
		for _, action := range actions {
			for _, only := range err.options.Only {
				if strings.EqualFold(action.Action, only) {
					filtered = append(filtered, action)
					break
				}
			}
		}
		return filtered
	}

	if len(err.options.Except) > 0 {
		var filtered []ResourceAction
		for _, action := range actions {
			shouldInclude := true
			for _, except := range err.options.Except {
				if strings.EqualFold(action.Action, except) {
					shouldInclude = false
					break
				}
			}
			if shouldInclude {
				filtered = append(filtered, action)
			}
		}
		return filtered
	}

	return actions
}

// registerRoutes registers the routes with the router
func (err *EnhancedResourceRegistration) registerRoutes() {
	controllerType := reflect.TypeOf(err.controller)

	for _, action := range err.actions {
		// Check if controller has the method
		method, exists := controllerType.MethodByName(action.Action)
		if !exists {
			continue
		}

		// Create handler
		handler := err.createActionHandler(method, action)

		// Create route
		route := Route{
			Method:      action.Method,
			Path:        action.Path,
			Handler:     handler,
			Middleware:  action.Middleware,
			Name:        action.Name,
			Action:      controllerType.Name() + "@" + action.Action,
			Parameters:  extractParameters(action.Path),
			Constraints: make(map[string]string),
			Defaults:    make(map[string]interface{}),
		}

		err.routes = append(err.routes, route)
		err.router.routes = append(err.router.routes, route)
		err.router.namedRoutes[action.Name] = route

		// Register with Gin
		handlers := append(action.Middleware, handler)
		switch action.Method {
		case "GET":
			err.router.engine.GET(action.Path, handlers...)
		case "POST":
			err.router.engine.POST(action.Path, handlers...)
		case "PUT":
			err.router.engine.PUT(action.Path, handlers...)
		case "PATCH":
			err.router.engine.PATCH(action.Path, handlers...)
		case "DELETE":
			err.router.engine.DELETE(action.Path, handlers...)
		}
	}
}

// createActionHandler creates a handler for a controller action
func (err *EnhancedResourceRegistration) createActionHandler(method reflect.Method, action ResourceAction) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Apply model binding if configured
		err.applyModelBinding(c, action)

		// Get controller value
		controllerValue := reflect.ValueOf(err.controller)

		// Prepare arguments for the method call
		args := []reflect.Value{controllerValue, reflect.ValueOf(c)}

		// Call the controller method
		results := method.Func.Call(args)

		// Handle results if any
		if len(results) > 0 {
			for _, result := range results {
				if result.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
					if !result.IsNil() {
						if err.options.Missing != nil {
							err.options.Missing(c)
						} else {
							c.JSON(500, gin.H{"error": result.Interface().(error).Error()})
						}
						return
					}
				}
			}
		}
	}
}

// applyModelBinding applies model binding for the action
func (err *EnhancedResourceRegistration) applyModelBinding(c *gin.Context, action ResourceAction) {
	// Check if this action needs model binding (Show, Edit, Update, Destroy)
	needsBinding := action.Action == "Show" || action.Action == "Edit" ||
		action.Action == "Update" || action.Action == "Destroy"

	if !needsBinding {
		return
	}

	// Get the model parameter
	singularName := getSingularName(err.name)
	paramName := singularName + "Id"

	// Apply custom parameter name if specified
	for oldParam, newParam := range err.options.Parameters {
		if oldParam == paramName {
			paramName = newParam
			break
		}
	}

	// Apply model binding from router if configured
	if binding, exists := err.router.modelBindings[paramName]; exists {
		value := c.Param(paramName)
		if value != "" {
			if model, bindErr := binding.Resolver(value); bindErr == nil {
				// Transform if transformer is provided
				if binding.Transformer != nil {
					model = binding.Transformer(model)
				}
				// Set the resolved model in the context
				c.Set(paramName, model)
				c.Set(singularName, model) // Also set with singular name
			} else {
				// Model not found
				if err.options.Missing != nil {
					err.options.Missing(c)
				} else {
					c.JSON(404, gin.H{"error": "Resource not found"})
				}
				c.Abort()
				return
			}
		}
	}
}

// Collection adds a collection route to the resource
func (err *EnhancedResourceRegistration) Collection(method, path, action string, middleware ...gin.HandlerFunc) *EnhancedResourceRegistration {
	fullPath := "/" + err.name + "/" + strings.TrimPrefix(path, "/")
	name := err.name + "." + action

	// Apply custom name prefix if specified
	if err.options.As != "" {
		name = err.options.As + "." + action
	}

	// Check if controller has the method
	controllerType := reflect.TypeOf(err.controller)
	if controllerMethod, exists := controllerType.MethodByName(action); exists {
		handler := err.createCustomActionHandler(controllerMethod, action)

		route := Route{
			Method:      method,
			Path:        fullPath,
			Handler:     handler,
			Middleware:  middleware,
			Name:        name,
			Action:      controllerType.Name() + "@" + action,
			Parameters:  extractParameters(fullPath),
			Constraints: make(map[string]string),
			Defaults:    make(map[string]interface{}),
		}

		err.routes = append(err.routes, route)
		err.router.routes = append(err.router.routes, route)
		err.router.namedRoutes[name] = route

		// Register with Gin
		handlers := append(middleware, handler)
		switch method {
		case "GET":
			err.router.engine.GET(fullPath, handlers...)
		case "POST":
			err.router.engine.POST(fullPath, handlers...)
		case "PUT":
			err.router.engine.PUT(fullPath, handlers...)
		case "PATCH":
			err.router.engine.PATCH(fullPath, handlers...)
		case "DELETE":
			err.router.engine.DELETE(fullPath, handlers...)
		}
	}

	return err
}

// Member adds a member route to the resource
func (err *EnhancedResourceRegistration) Member(method, path, action string, middleware ...gin.HandlerFunc) *EnhancedResourceRegistration {
	singularName := getSingularName(err.name)
	idParam := singularName + "Id"

	// Apply custom parameter name if specified
	for oldParam, newParam := range err.options.Parameters {
		if oldParam == idParam {
			idParam = newParam
			break
		}
	}

	fullPath := "/" + err.name + "/:" + idParam + "/" + strings.TrimPrefix(path, "/")
	name := err.name + "." + action

	// Apply custom name prefix if specified
	if err.options.As != "" {
		name = err.options.As + "." + action
	}

	// Check if controller has the method
	controllerType := reflect.TypeOf(err.controller)
	if controllerMethod, exists := controllerType.MethodByName(action); exists {
		handler := err.createCustomActionHandler(controllerMethod, action)

		route := Route{
			Method:      method,
			Path:        fullPath,
			Handler:     handler,
			Middleware:  middleware,
			Name:        name,
			Action:      controllerType.Name() + "@" + action,
			Parameters:  extractParameters(fullPath),
			Constraints: make(map[string]string),
			Defaults:    make(map[string]interface{}),
		}

		err.routes = append(err.routes, route)
		err.router.routes = append(err.router.routes, route)
		err.router.namedRoutes[name] = route

		// Register with Gin
		handlers := append(middleware, handler)
		switch method {
		case "GET":
			err.router.engine.GET(fullPath, handlers...)
		case "POST":
			err.router.engine.POST(fullPath, handlers...)
		case "PUT":
			err.router.engine.PUT(fullPath, handlers...)
		case "PATCH":
			err.router.engine.PATCH(fullPath, handlers...)
		case "DELETE":
			err.router.engine.DELETE(fullPath, handlers...)
		}
	}

	return err
}

// createCustomActionHandler creates a handler for custom actions
func (err *EnhancedResourceRegistration) createCustomActionHandler(method reflect.Method, action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get controller value
		controllerValue := reflect.ValueOf(err.controller)

		// Prepare arguments for the method call
		args := []reflect.Value{controllerValue, reflect.ValueOf(c)}

		// Call the controller method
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

// Only limits the resource to specific actions
func (err *EnhancedResourceRegistration) Only(actions ...string) *EnhancedResourceRegistration {
	err.options.Only = actions
	return err
}

// Except excludes specific actions from the resource
func (err *EnhancedResourceRegistration) Except(actions ...string) *EnhancedResourceRegistration {
	err.options.Except = actions
	return err
}

// Names sets custom names for resource routes
func (err *EnhancedResourceRegistration) Names(names map[string]string) *EnhancedResourceRegistration {
	err.options.Names = names
	return err
}

// Parameters sets custom parameter names
func (err *EnhancedResourceRegistration) Parameters(parameters map[string]string) *EnhancedResourceRegistration {
	err.options.Parameters = parameters
	return err
}

// Middleware adds middleware to all resource actions
func (err *EnhancedResourceRegistration) Middleware(middleware ...gin.HandlerFunc) *EnhancedResourceRegistration {
	err.options.Middleware = append(err.options.Middleware, middleware...)
	return err
}

// MiddlewareFor adds middleware to specific actions
func (err *EnhancedResourceRegistration) MiddlewareFor(actions []string, middleware ...gin.HandlerFunc) *EnhancedResourceRegistration {
	for _, action := range actions {
		if err.options.MiddlewareMap[action] == nil {
			err.options.MiddlewareMap[action] = []gin.HandlerFunc{}
		}
		err.options.MiddlewareMap[action] = append(err.options.MiddlewareMap[action], middleware...)
	}
	return err
}

// Missing sets a custom handler for missing models
func (err *EnhancedResourceRegistration) Missing(handler gin.HandlerFunc) *EnhancedResourceRegistration {
	err.options.Missing = handler
	return err
}

// GetRoutes returns all registered routes
func (err *EnhancedResourceRegistration) GetRoutes() []Route {
	return err.routes
}

// GetActions returns all registered actions
func (err *EnhancedResourceRegistration) GetActions() []ResourceAction {
	return err.actions
}

// NestedResource creates nested resource routes
func (r *Router) NestedResource(parent, child string, controller interface{}, options ...ResourceControllerOptions) *EnhancedResourceRegistration {
	opts := DefaultResourceControllerOptions()
	if len(options) > 0 {
		opts = options[0]
	}

	// Create nested path
	parentSingular := getSingularName(parent)
	parentParam := parentSingular + "Id"
	nestedName := parent + "." + child

	// Apply custom parameter name if specified
	if customParam, exists := opts.Parameters[parentParam]; exists {
		parentParam = customParam
	}

	// Update paths for nested resources
	opts.Path = parent + "/:" + parentParam + "/" + child

	// Update names for nested resources
	if opts.As == "" {
		opts.As = nestedName
	}

	registration := NewEnhancedResourceRegistration(r, child, controller, opts)
	return registration.register()
}

// ShallowResource creates shallow nested resource routes
func (r *Router) ShallowResource(parent, child string, controller interface{}, options ...ResourceControllerOptions) *EnhancedResourceRegistration {
	opts := DefaultResourceControllerOptions()
	if len(options) > 0 {
		opts = options[0]
	}
	opts.Shallow = true

	return r.NestedResource(parent, child, controller, opts)
}

// Helper functions

// getSingularName converts a plural resource name to singular
func getSingularName(plural string) string {
	// Simple singularization (can be enhanced with proper pluralization library)
	if strings.HasSuffix(plural, "ies") {
		return plural[:len(plural)-3] + "y"
	}
	if strings.HasSuffix(plural, "es") {
		return plural[:len(plural)-2]
	}
	if strings.HasSuffix(plural, "s") {
		return plural[:len(plural)-1]
	}
	return plural
}

// ResourceControllerBase provides a base implementation for resource controllers
type ResourceControllerBase struct{}

// Index handles GET /resource
func (rcb *ResourceControllerBase) Index(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Index action not implemented"})
}

// Create handles GET /resource/create
func (rcb *ResourceControllerBase) Create(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Create action not implemented"})
}

// Store handles POST /resource
func (rcb *ResourceControllerBase) Store(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Store action not implemented"})
}

// Show handles GET /resource/:id
func (rcb *ResourceControllerBase) Show(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Show action not implemented"})
}

// Edit handles GET /resource/:id/edit
func (rcb *ResourceControllerBase) Edit(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Edit action not implemented"})
}

// Update handles PUT/PATCH /resource/:id
func (rcb *ResourceControllerBase) Update(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Update action not implemented"})
}

// Destroy handles DELETE /resource/:id
func (rcb *ResourceControllerBase) Destroy(c *gin.Context) {
	c.JSON(200, gin.H{"message": "Destroy action not implemented"})
}

// ResourceControllerMacro allows registering custom resource macros
type ResourceControllerMacro func(*EnhancedResourceRegistration, ...interface{}) *EnhancedResourceRegistration

// RegisterResourceMacro registers a resource macro
func (r *Router) RegisterResourceMacro(name string, macro ResourceControllerMacro) {
	// Store macro for later use
	if r.macros == nil {
		r.macros = make(map[string]MacroHandler)
	}

	// Convert to MacroHandler format
	r.macros[name] = func(router *Router, macroName string, args ...interface{}) *RouteRegistration {
		// This would need to be adapted based on how macros are used
		return nil
	}
}

// Example usage:
//
// router.Resource("users", &UserController{})
// router.Resource("posts", &PostController{}).Only("index", "show")
// router.Resource("comments", &CommentController{}).Except("create", "edit")
// router.APIResource("api/users", &APIUserController{})
// router.NestedResource("users", "posts", &UserPostController{})
//
// Custom actions:
// router.Resource("users", &UserController{}).
//   Collection("GET", "search", "Search").
//   Member("POST", "follow", "Follow")
