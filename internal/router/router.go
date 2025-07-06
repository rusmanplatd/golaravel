package router

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
)

// Router manages HTTP routing and middleware
type Router struct {
	engine           *gin.Engine
	middleware       []gin.HandlerFunc
	routes           []Route
	namedRoutes      map[string]Route
	middlewareGroups map[string][]gin.HandlerFunc
	routeMiddleware  map[string]gin.HandlerFunc
	modelBindings    map[string]ModelBinding
	routeCache       map[string]CompiledRoute
	paramConstraints map[string]map[string]string
	macros           map[string]MacroHandler
	domain           string
	secure           bool
}

// Route represents a single route definition
type Route struct {
	Method      string
	Path        string
	Handler     gin.HandlerFunc
	Middleware  []gin.HandlerFunc
	Name        string
	Description string
	Action      string // Controller@method format
	Parameters  []string
	Constraints map[string]string
	Defaults    map[string]interface{}
	Domain      string
	Secure      bool
	Methods     []string
}

// RouterGroup represents a group of routes with common middleware
type RouterGroup struct {
	router     *Router
	prefix     string
	middleware []gin.HandlerFunc
	name       string
	domain     string
	secure     bool
}

// ModelBinding represents a route model binding
type ModelBinding struct {
	Model       interface{}
	Key         string
	Resolver    func(string) (interface{}, error)
	Transformer func(interface{}) interface{}
}

// CompiledRoute represents a compiled route for performance
type CompiledRoute struct {
	Route    Route
	Compiled *regexp.Regexp
	Keys     []string
}

// MacroHandler represents a route macro
type MacroHandler func(*Router, string, ...interface{}) *RouteRegistration

// NewRouter creates a new router instance
func NewRouter(debug bool) *Router {
	if !debug {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()

	// Add default middleware
	engine.Use(gin.Logger())
	engine.Use(gin.Recovery())

	return &Router{
		engine:           engine,
		middleware:       []gin.HandlerFunc{},
		routes:           []Route{},
		namedRoutes:      make(map[string]Route),
		middlewareGroups: make(map[string][]gin.HandlerFunc),
		routeMiddleware:  make(map[string]gin.HandlerFunc),
		modelBindings:    make(map[string]ModelBinding),
		routeCache:       make(map[string]CompiledRoute),
		paramConstraints: make(map[string]map[string]string),
		macros:           make(map[string]MacroHandler),
	}
}

// Bind registers a route model binding
func (r *Router) Bind(key string, model interface{}, resolver func(string) (interface{}, error)) {
	r.modelBindings[key] = ModelBinding{
		Model:    model,
		Key:      key,
		Resolver: resolver,
	}
}

// BindWithTransformer registers a route model binding with a transformer
func (r *Router) BindWithTransformer(key string, model interface{}, resolver func(string) (interface{}, error), transformer func(interface{}) interface{}) {
	r.modelBindings[key] = ModelBinding{
		Model:       model,
		Key:         key,
		Resolver:    resolver,
		Transformer: transformer,
	}
}

// Where adds parameter constraints to routes
func (r *Router) Where(constraints map[string]string) *Router {
	for param, pattern := range constraints {
		if r.paramConstraints["global"] == nil {
			r.paramConstraints["global"] = make(map[string]string)
		}
		r.paramConstraints["global"][param] = pattern
	}
	return r
}

// WhereNumber adds a numeric constraint to a parameter
func (r *Router) WhereNumber(param string) *Router {
	return r.Where(map[string]string{param: `\d+`})
}

// WhereAlpha adds an alphabetic constraint to a parameter
func (r *Router) WhereAlpha(param string) *Router {
	return r.Where(map[string]string{param: `[a-zA-Z]+`})
}

// WhereAlphaNumeric adds an alphanumeric constraint to a parameter
func (r *Router) WhereAlphaNumeric(param string) *Router {
	return r.Where(map[string]string{param: `[a-zA-Z0-9]+`})
}

// WhereUuid adds a UUID constraint to a parameter
func (r *Router) WhereUuid(param string) *Router {
	return r.Where(map[string]string{param: `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`})
}

// WhereUlid adds a ULID constraint to a parameter
func (r *Router) WhereUlid(param string) *Router {
	return r.Where(map[string]string{param: `[0-9A-HJKMNP-TV-Z]{26}`})
}

// Macro registers a route macro
func (r *Router) Macro(name string, handler MacroHandler) {
	r.macros[name] = handler
}

// CallMacro calls a registered route macro
func (r *Router) CallMacro(name string, args ...interface{}) *RouteRegistration {
	if macro, exists := r.macros[name]; exists {
		return macro(r, name, args...)
	}
	return nil
}

// Domain sets the domain constraint for subsequent routes
func (r *Router) Domain(domain string) *Router {
	// Create a new router instance with domain constraint
	newRouter := *r
	newRouter.domain = domain
	return &newRouter
}

// Secure sets the HTTPS constraint for subsequent routes
func (r *Router) Secure() *Router {
	// Create a new router instance with secure constraint
	newRouter := *r
	newRouter.secure = true
	return &newRouter
}

// Use adds middleware to the router
func (r *Router) Use(middleware ...gin.HandlerFunc) {
	r.middleware = append(r.middleware, middleware...)
	r.engine.Use(middleware...)
}

// Group creates a new router group with optional middleware
func (r *Router) Group(prefix string, middleware ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		router:     r,
		prefix:     prefix,
		middleware: middleware,
	}
}

// MiddlewareGroup registers a middleware group
func (r *Router) MiddlewareGroup(name string, middleware ...gin.HandlerFunc) {
	r.middlewareGroups[name] = middleware
}

// RegisterRouteMiddleware registers named route middleware
func (r *Router) RegisterRouteMiddleware(name string, middleware gin.HandlerFunc) {
	r.routeMiddleware[name] = middleware
}

// GetMiddlewareGroup returns middleware for a group
func (r *Router) GetMiddlewareGroup(name string) []gin.HandlerFunc {
	if middleware, exists := r.middlewareGroups[name]; exists {
		return middleware
	}
	return []gin.HandlerFunc{}
}

// GetRouteMiddleware returns named route middleware
func (r *Router) GetRouteMiddleware(name string) gin.HandlerFunc {
	if middleware, exists := r.routeMiddleware[name]; exists {
		return middleware
	}
	return nil
}

// ApplyMiddlewareGroups applies multiple middleware groups
func (r *Router) ApplyMiddlewareGroups(groups ...string) []gin.HandlerFunc {
	var allMiddleware []gin.HandlerFunc
	for _, group := range groups {
		allMiddleware = append(allMiddleware, r.GetMiddlewareGroup(group)...)
	}
	return allMiddleware
}

// ApplyRouteMiddleware applies named route middleware
func (r *Router) ApplyRouteMiddleware(names ...string) []gin.HandlerFunc {
	var middleware []gin.HandlerFunc
	for _, name := range names {
		if mw := r.GetRouteMiddleware(name); mw != nil {
			middleware = append(middleware, mw)
		}
	}
	return middleware
}

// GET adds a GET route
func (r *Router) GET(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return r.addRoute("GET", path, handler, middleware...)
}

// POST adds a POST route
func (r *Router) POST(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return r.addRoute("POST", path, handler, middleware...)
}

// PUT adds a PUT route
func (r *Router) PUT(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return r.addRoute("PUT", path, handler, middleware...)
}

// PATCH adds a PATCH route
func (r *Router) PATCH(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return r.addRoute("PATCH", path, handler, middleware...)
}

// DELETE adds a DELETE route
func (r *Router) DELETE(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return r.addRoute("DELETE", path, handler, middleware...)
}

// OPTIONS adds an OPTIONS route
func (r *Router) OPTIONS(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return r.addRoute("OPTIONS", path, handler, middleware...)
}

// HEAD adds a HEAD route
func (r *Router) HEAD(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return r.addRoute("HEAD", path, handler, middleware...)
}

// Any adds a route that matches any HTTP method
func (r *Router) Any(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) []*RouteRegistration {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	var registrations []*RouteRegistration
	for _, method := range methods {
		registrations = append(registrations, r.addRoute(method, path, handler, middleware...))
	}
	return registrations
}

// Match adds a route that matches specific HTTP methods
func (r *Router) Match(methods []string, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) []*RouteRegistration {
	var registrations []*RouteRegistration
	for _, method := range methods {
		registrations = append(registrations, r.addRoute(method, path, handler, middleware...))
	}
	return registrations
}

// RouteRegistration allows fluent route configuration
type RouteRegistration struct {
	route  *Route
	router *Router
}

// Name sets the route name
func (rr *RouteRegistration) Name(name string) *RouteRegistration {
	rr.route.Name = name
	rr.router.namedRoutes[name] = *rr.route
	return rr
}

// Middleware adds middleware to the route
func (rr *RouteRegistration) Middleware(middleware ...string) *RouteRegistration {
	for _, name := range middleware {
		if mw := rr.router.GetRouteMiddleware(name); mw != nil {
			rr.route.Middleware = append(rr.route.Middleware, mw)
		}
	}
	return rr
}

// MiddlewareGroup adds middleware groups to the route
func (rr *RouteRegistration) MiddlewareGroup(groups ...string) *RouteRegistration {
	groupMiddleware := rr.router.ApplyMiddlewareGroups(groups...)
	rr.route.Middleware = append(rr.route.Middleware, groupMiddleware...)
	return rr
}

// Action sets the controller action
func (rr *RouteRegistration) Action(action string) *RouteRegistration {
	rr.route.Action = action
	return rr
}

// Where adds parameter constraints to the route
func (rr *RouteRegistration) Where(constraints map[string]string) *RouteRegistration {
	if rr.route.Constraints == nil {
		rr.route.Constraints = make(map[string]string)
	}
	for param, pattern := range constraints {
		rr.route.Constraints[param] = pattern
	}
	return rr
}

// WhereNumber adds a numeric constraint to a parameter
func (rr *RouteRegistration) WhereNumber(param string) *RouteRegistration {
	return rr.Where(map[string]string{param: `\d+`})
}

// WhereAlpha adds an alphabetic constraint to a parameter
func (rr *RouteRegistration) WhereAlpha(param string) *RouteRegistration {
	return rr.Where(map[string]string{param: `[a-zA-Z]+`})
}

// WhereAlphaNumeric adds an alphanumeric constraint to a parameter
func (rr *RouteRegistration) WhereAlphaNumeric(param string) *RouteRegistration {
	return rr.Where(map[string]string{param: `[a-zA-Z0-9]+`})
}

// WhereUuid adds a UUID constraint to a parameter
func (rr *RouteRegistration) WhereUuid(param string) *RouteRegistration {
	return rr.Where(map[string]string{param: `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`})
}

// WhereUlid adds a ULID constraint to a parameter
func (rr *RouteRegistration) WhereUlid(param string) *RouteRegistration {
	return rr.Where(map[string]string{param: `[0-9A-HJKMNP-TV-Z]{26}`})
}

// Defaults sets default values for route parameters
func (rr *RouteRegistration) Defaults(defaults map[string]interface{}) *RouteRegistration {
	if rr.route.Defaults == nil {
		rr.route.Defaults = make(map[string]interface{})
	}
	for param, value := range defaults {
		rr.route.Defaults[param] = value
	}
	return rr
}

// Domain sets the domain constraint for the route
func (rr *RouteRegistration) Domain(domain string) *RouteRegistration {
	rr.route.Domain = domain
	return rr
}

// Secure sets the HTTPS constraint for the route
func (rr *RouteRegistration) Secure() *RouteRegistration {
	rr.route.Secure = true
	return rr
}

// addRoute adds a route to the router
func (r *Router) addRoute(method, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	// Extract parameters from path
	parameters := extractParameters(path)

	// Create route with model binding middleware
	wrappedHandler := r.createModelBindingHandler(handler, parameters)

	route := Route{
		Method:      method,
		Path:        path,
		Handler:     wrappedHandler,
		Middleware:  middleware,
		Parameters:  parameters,
		Constraints: make(map[string]string),
		Defaults:    make(map[string]interface{}),
	}

	r.routes = append(r.routes, route)

	// Register with Gin
	handlers := append(middleware, wrappedHandler)
	switch method {
	case "GET":
		r.engine.GET(path, handlers...)
	case "POST":
		r.engine.POST(path, handlers...)
	case "PUT":
		r.engine.PUT(path, handlers...)
	case "PATCH":
		r.engine.PATCH(path, handlers...)
	case "DELETE":
		r.engine.DELETE(path, handlers...)
	case "OPTIONS":
		r.engine.OPTIONS(path, handlers...)
	case "HEAD":
		r.engine.HEAD(path, handlers...)
	}

	return &RouteRegistration{
		route:  &r.routes[len(r.routes)-1],
		router: r,
	}
}

// createModelBindingHandler wraps a handler with model binding functionality
func (r *Router) createModelBindingHandler(handler gin.HandlerFunc, parameters []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Perform model binding for each parameter
		for _, param := range parameters {
			if binding, exists := r.modelBindings[param]; exists {
				value := c.Param(param)
				if value != "" {
					if model, err := binding.Resolver(value); err == nil {
						// Transform if transformer is provided
						if binding.Transformer != nil {
							model = binding.Transformer(model)
						}
						// Set the resolved model in the context
						c.Set(param, model)
					} else {
						// Model not found, return 404
						c.JSON(http.StatusNotFound, gin.H{"error": "Resource not found"})
						c.Abort()
						return
					}
				}
			}
		}

		// Call the original handler
		handler(c)
	}
}

// extractParameters extracts parameter names from a route path
func extractParameters(path string) []string {
	var parameters []string
	parts := strings.Split(path, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, ":") {
			parameters = append(parameters, strings.TrimPrefix(part, ":"))
		}
	}
	return parameters
}

// GetNamedRoute returns a named route
func (r *Router) GetNamedRoute(name string) (Route, bool) {
	route, exists := r.namedRoutes[name]
	return route, exists
}

// URL generates a URL for a named route
func (r *Router) URL(name string, params ...interface{}) string {
	if route, exists := r.namedRoutes[name]; exists {
		return r.generateURL(route, params...)
	}
	return ""
}

// generateURL generates a URL from a route and parameters
func (r *Router) generateURL(route Route, params ...interface{}) string {
	url := route.Path

	// Replace parameters with values
	paramIndex := 0
	for _, param := range route.Parameters {
		if paramIndex < len(params) {
			placeholder := ":" + param
			value := fmt.Sprintf("%v", params[paramIndex])
			url = strings.Replace(url, placeholder, value, 1)
			paramIndex++
		}
	}

	return url
}

// Resource creates RESTful resource routes
func (r *Router) Resource(name string, controller interface{}) *ResourceRegistration {
	return r.createResourceRoutes(name, controller, false)
}

// APIResource creates RESTful API resource routes (without create/edit forms)
func (r *Router) APIResource(name string, controller interface{}) *ResourceRegistration {
	return r.createResourceRoutes(name, controller, true)
}

// ResourceRegistration allows fluent resource configuration
type ResourceRegistration struct {
	routes []Route
	router *Router
}

// Only limits the resource routes to specific actions
func (rr *ResourceRegistration) Only(actions ...string) *ResourceRegistration {
	// Filter routes to only include specified actions
	var filteredRoutes []Route
	for _, route := range rr.routes {
		for _, action := range actions {
			if strings.Contains(route.Action, action) {
				filteredRoutes = append(filteredRoutes, route)
				break
			}
		}
	}
	rr.routes = filteredRoutes
	return rr
}

// Except excludes specific actions from the resource routes
func (rr *ResourceRegistration) Except(actions ...string) *ResourceRegistration {
	// Filter routes to exclude specified actions
	var filteredRoutes []Route
	for _, route := range rr.routes {
		shouldExclude := false
		for _, action := range actions {
			if strings.Contains(route.Action, action) {
				shouldExclude = true
				break
			}
		}
		if !shouldExclude {
			filteredRoutes = append(filteredRoutes, route)
		}
	}
	rr.routes = filteredRoutes
	return rr
}

// Names sets custom names for resource routes
func (rr *ResourceRegistration) Names(names map[string]string) *ResourceRegistration {
	for i, route := range rr.routes {
		for action, name := range names {
			if strings.Contains(route.Action, action) {
				rr.routes[i].Name = name
				rr.router.namedRoutes[name] = rr.routes[i]
				break
			}
		}
	}
	return rr
}

// Parameters sets custom parameter names for resource routes
func (rr *ResourceRegistration) Parameters(parameters map[string]string) *ResourceRegistration {
	for i, route := range rr.routes {
		for oldParam, newParam := range parameters {
			rr.routes[i].Path = strings.Replace(route.Path, ":"+oldParam, ":"+newParam, -1)
		}
	}
	return rr
}

// createResourceRoutes creates RESTful resource routes
func (r *Router) createResourceRoutes(name string, controller interface{}, apiOnly bool) *ResourceRegistration {
	var routes []Route

	// Get controller type and methods
	controllerType := reflect.TypeOf(controller)
	controllerName := controllerType.Name()

	// Standard resource routes
	resourceRoutes := []struct {
		method string
		path   string
		action string
		name   string
	}{
		{"GET", "/" + name, "Index", name + ".index"},
		{"GET", "/" + name + "/create", "Create", name + ".create"},
		{"POST", "/" + name, "Store", name + ".store"},
		{"GET", "/" + name + "/:" + name[:len(name)-1] + "Id", "Show", name + ".show"},
		{"GET", "/" + name + "/:" + name[:len(name)-1] + "Id/edit", "Edit", name + ".edit"},
		{"PUT", "/" + name + "/:" + name[:len(name)-1] + "Id", "Update", name + ".update"},
		{"PATCH", "/" + name + "/:" + name[:len(name)-1] + "Id", "Update", name + ".update"},
		{"DELETE", "/" + name + "/:" + name[:len(name)-1] + "Id", "Destroy", name + ".destroy"},
	}

	// Filter routes for API resources
	if apiOnly {
		var apiRoutes []struct {
			method string
			path   string
			action string
			name   string
		}
		for _, route := range resourceRoutes {
			if route.action != "Create" && route.action != "Edit" {
				apiRoutes = append(apiRoutes, route)
			}
		}
		resourceRoutes = apiRoutes
	}

	// Create routes
	for _, routeInfo := range resourceRoutes {
		// Check if controller has the method
		if method, exists := controllerType.MethodByName(routeInfo.action); exists {
			// Create handler that calls the controller method
			handler := r.createControllerHandler(controller, method)

			route := Route{
				Method:      routeInfo.method,
				Path:        routeInfo.path,
				Handler:     handler,
				Action:      controllerName + "@" + routeInfo.action,
				Name:        routeInfo.name,
				Parameters:  extractParameters(routeInfo.path),
				Constraints: make(map[string]string),
				Defaults:    make(map[string]interface{}),
			}

			routes = append(routes, route)
			r.routes = append(r.routes, route)
			r.namedRoutes[routeInfo.name] = route

			// Register with Gin
			switch routeInfo.method {
			case "GET":
				r.engine.GET(routeInfo.path, handler)
			case "POST":
				r.engine.POST(routeInfo.path, handler)
			case "PUT":
				r.engine.PUT(routeInfo.path, handler)
			case "PATCH":
				r.engine.PATCH(routeInfo.path, handler)
			case "DELETE":
				r.engine.DELETE(routeInfo.path, handler)
			}
		}
	}

	return &ResourceRegistration{
		routes: routes,
		router: r,
	}
}

// createControllerHandler creates a handler that calls a controller method
func (r *Router) createControllerHandler(controller interface{}, method reflect.Method) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get controller value
		controllerValue := reflect.ValueOf(controller)

		// Prepare arguments for the method call
		args := []reflect.Value{controllerValue, reflect.ValueOf(c)}

		// Call the controller method
		results := method.Func.Call(args)

		// Handle results if any
		if len(results) > 0 {
			for _, result := range results {
				if result.Type().Implements(reflect.TypeOf((*error)(nil)).Elem()) {
					if !result.IsNil() {
						c.JSON(http.StatusInternalServerError, gin.H{"error": result.Interface().(error).Error()})
						return
					}
				}
			}
		}
	}
}

// CacheRoutes caches routes for better performance
func (r *Router) CacheRoutes() {
	for _, route := range r.routes {
		// Compile route pattern
		pattern := route.Path

		// Replace parameters with regex patterns
		for param, constraint := range route.Constraints {
			placeholder := ":" + param
			pattern = strings.Replace(pattern, placeholder, "("+constraint+")", 1)
		}

		// Apply global constraints
		if globalConstraints, exists := r.paramConstraints["global"]; exists {
			for param, constraint := range globalConstraints {
				placeholder := ":" + param
				if !strings.Contains(pattern, "(") || strings.Contains(pattern, placeholder) {
					pattern = strings.Replace(pattern, placeholder, "("+constraint+")", 1)
				}
			}
		}

		// Default parameter pattern
		pattern = regexp.MustCompile(`:[^/]+`).ReplaceAllString(pattern, `([^/]+)`)

		// Compile regex
		if compiled, err := regexp.Compile("^" + pattern + "$"); err == nil {
			r.routeCache[route.Method+":"+route.Path] = CompiledRoute{
				Route:    route,
				Compiled: compiled,
				Keys:     route.Parameters,
			}
		}
	}
}

// ClearRouteCache clears the route cache
func (r *Router) ClearRouteCache() {
	r.routeCache = make(map[string]CompiledRoute)
}

// Static serves static files
func (r *Router) Static(relativePath, root string) {
	r.engine.Static(relativePath, root)
}

// StaticFile serves a single static file
func (r *Router) StaticFile(relativePath, filepath string) {
	r.engine.StaticFile(relativePath, filepath)
}

// StaticFS serves files from a file system
func (r *Router) StaticFS(relativePath string, fs http.FileSystem) {
	r.engine.StaticFS(relativePath, fs)
}

// LoadHTMLGlob loads HTML templates from a glob pattern
func (r *Router) LoadHTMLGlob(pattern string) {
	r.engine.LoadHTMLGlob(pattern)
}

// LoadHTMLFiles loads HTML templates from files
func (r *Router) LoadHTMLFiles(files ...string) {
	r.engine.LoadHTMLFiles(files...)
}

// SetHTMLTemplate sets a custom HTML template renderer
func (r *Router) SetHTMLTemplate(tmpl render.HTMLRender) {
	r.engine.HTMLRender = tmpl
}

// NoRoute handles 404 errors
func (r *Router) NoRoute(handlers ...gin.HandlerFunc) {
	r.engine.NoRoute(handlers...)
}

// NoMethod handles 405 errors
func (r *Router) NoMethod(handlers ...gin.HandlerFunc) {
	r.engine.NoMethod(handlers...)
}

// GetEngine returns the underlying Gin engine
func (r *Router) GetEngine() *gin.Engine {
	return r.engine
}

// GetRoutes returns all registered routes
func (r *Router) GetRoutes() []Route {
	return r.routes
}

// GetNamedRoutes returns all named routes
func (r *Router) GetNamedRoutes() map[string]Route {
	return r.namedRoutes
}

// ServeHTTP implements the http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.engine.ServeHTTP(w, req)
}

// Run starts the HTTP server
func (r *Router) Run(addr string) error {
	return r.engine.Run(addr)
}

// RouterGroup methods

// GET adds a GET route to the group
func (g *RouterGroup) GET(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("GET", path, handler, middleware...)
}

// POST adds a POST route to the group
func (g *RouterGroup) POST(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("POST", path, handler, middleware...)
}

// PUT adds a PUT route to the group
func (g *RouterGroup) PUT(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("PUT", path, handler, middleware...)
}

// PATCH adds a PATCH route to the group
func (g *RouterGroup) PATCH(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("PATCH", path, handler, middleware...)
}

// DELETE adds a DELETE route to the group
func (g *RouterGroup) DELETE(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("DELETE", path, handler, middleware...)
}

// OPTIONS adds an OPTIONS route to the group
func (g *RouterGroup) OPTIONS(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("OPTIONS", path, handler, middleware...)
}

// HEAD adds a HEAD route to the group
func (g *RouterGroup) HEAD(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("HEAD", path, handler, middleware...)
}

// Any adds a route that matches any HTTP method to the group
func (g *RouterGroup) Any(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) []*RouteRegistration {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	var registrations []*RouteRegistration
	for _, method := range methods {
		registrations = append(registrations, g.addRoute(method, path, handler, middleware...))
	}
	return registrations
}

// Group creates a nested router group
func (g *RouterGroup) Group(prefix string, middleware ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		router:     g.router,
		prefix:     g.prefix + prefix,
		middleware: append(g.middleware, middleware...),
		name:       g.name,
		domain:     g.domain,
		secure:     g.secure,
	}
}

// Use adds middleware to the group
func (g *RouterGroup) Use(middleware ...gin.HandlerFunc) {
	g.middleware = append(g.middleware, middleware...)
}

// Middleware adds named middleware to the group
func (g *RouterGroup) Middleware(names ...string) *RouterGroup {
	middleware := g.router.ApplyRouteMiddleware(names...)
	g.middleware = append(g.middleware, middleware...)
	return g
}

// MiddlewareGroup adds middleware groups to the group
func (g *RouterGroup) MiddlewareGroup(groups ...string) *RouterGroup {
	groupMiddleware := g.router.ApplyMiddlewareGroups(groups...)
	g.middleware = append(g.middleware, groupMiddleware...)
	return g
}

// Name sets the name prefix for the group
func (g *RouterGroup) Name(name string) *RouterGroup {
	g.name = name
	return g
}

// Domain sets the domain constraint for the group
func (g *RouterGroup) Domain(domain string) *RouterGroup {
	g.domain = domain
	return g
}

// Secure sets the HTTPS constraint for the group
func (g *RouterGroup) Secure() *RouterGroup {
	g.secure = true
	return g
}

// Resource creates RESTful resource routes in the group
func (g *RouterGroup) Resource(name string, controller interface{}) *ResourceRegistration {
	// Create a temporary router for the resource
	tempRouter := &Router{
		engine:           g.router.engine,
		routes:           []Route{},
		namedRoutes:      g.router.namedRoutes,
		middlewareGroups: g.router.middlewareGroups,
		routeMiddleware:  g.router.routeMiddleware,
		modelBindings:    g.router.modelBindings,
		routeCache:       g.router.routeCache,
		paramConstraints: g.router.paramConstraints,
		macros:           g.router.macros,
	}

	// Create resource routes with group prefix
	resourceReg := tempRouter.createResourceRoutes(name, controller, false)

	// Update routes with group prefix and middleware
	for i, route := range resourceReg.routes {
		resourceReg.routes[i].Path = g.prefix + route.Path
		resourceReg.routes[i].Middleware = append(g.middleware, route.Middleware...)
		if g.name != "" {
			resourceReg.routes[i].Name = g.name + "." + route.Name
		}
		if g.domain != "" {
			resourceReg.routes[i].Domain = g.domain
		}
		if g.secure {
			resourceReg.routes[i].Secure = g.secure
		}

		// Add to main router
		g.router.routes = append(g.router.routes, resourceReg.routes[i])
		g.router.namedRoutes[resourceReg.routes[i].Name] = resourceReg.routes[i]
	}

	return resourceReg
}

// addRoute adds a route to the group
func (g *RouterGroup) addRoute(method, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	fullPath := g.prefix + path
	fullMiddleware := append(g.middleware, middleware...)

	registration := g.router.addRoute(method, fullPath, handler, fullMiddleware...)

	// Update route with group properties
	route := registration.route
	if g.name != "" {
		route.Name = g.name + "." + route.Name
	}
	if g.domain != "" {
		route.Domain = g.domain
	}
	if g.secure {
		route.Secure = g.secure
	}

	return registration
}

// Static serves static files in the group
func (g *RouterGroup) Static(relativePath, root string) {
	g.router.engine.Static(g.prefix+relativePath, root)
}

// StaticFile serves a single static file in the group
func (g *RouterGroup) StaticFile(relativePath, filepath string) {
	g.router.engine.StaticFile(g.prefix+relativePath, filepath)
}

// StaticFS serves files from a file system in the group
func (g *RouterGroup) StaticFS(relativePath string, fs http.FileSystem) {
	g.router.engine.StaticFS(g.prefix+relativePath, fs)
}

// Helper functions

// GetModelFromContext retrieves a model from the context
func GetModelFromContext(c *gin.Context, key string) (interface{}, bool) {
	value, exists := c.Get(key)
	return value, exists
}

// MustGetModelFromContext retrieves a model from the context and panics if not found
func MustGetModelFromContext(c *gin.Context, key string) interface{} {
	value, exists := c.Get(key)
	if !exists {
		panic(fmt.Sprintf("Model %s not found in context", key))
	}
	return value
}

// GetIntParam gets an integer parameter from the URL
func GetIntParam(c *gin.Context, key string) (int, error) {
	param := c.Param(key)
	return strconv.Atoi(param)
}

// GetIntParamWithDefault gets an integer parameter with a default value
func GetIntParamWithDefault(c *gin.Context, key string, defaultValue int) int {
	if value, err := GetIntParam(c, key); err == nil {
		return value
	}
	return defaultValue
}
