package router

import (
	"net/http"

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
}

// RouterGroup represents a group of routes with common middleware
type RouterGroup struct {
	router     *Router
	prefix     string
	middleware []gin.HandlerFunc
	name       string
}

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
	}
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

// addRoute adds a route to the router
func (r *Router) addRoute(method, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	route := Route{
		Method:     method,
		Path:       path,
		Handler:    handler,
		Middleware: middleware,
	}

	r.routes = append(r.routes, route)

	// Register with Gin
	handlers := append(middleware, handler)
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

// GetNamedRoute returns a named route
func (r *Router) GetNamedRoute(name string) (Route, bool) {
	route, exists := r.namedRoutes[name]
	return route, exists
}

// URL generates a URL for a named route
func (r *Router) URL(name string, params ...interface{}) string {
	if route, exists := r.namedRoutes[name]; exists {
		// Simple implementation - in a real Laravel-like system,
		// this would handle parameter substitution
		return route.Path
	}
	return ""
}

// Resource creates RESTful resource routes
func (r *Router) Resource(name string, controller interface{}) {
	// This would create standard RESTful routes:
	// GET /resource - index
	// GET /resource/create - create form
	// POST /resource - store
	// GET /resource/{id} - show
	// GET /resource/{id}/edit - edit form
	// PUT/PATCH /resource/{id} - update
	// DELETE /resource/{id} - destroy

	basePath := "/" + name

	// Index
	r.GET(basePath, func(c *gin.Context) {
		// Call controller's Index method
		c.JSON(200, gin.H{"action": "index", "resource": name})
	}).Name(name + ".index")

	// Create form
	r.GET(basePath+"/create", func(c *gin.Context) {
		// Call controller's Create method
		c.JSON(200, gin.H{"action": "create", "resource": name})
	}).Name(name + ".create")

	// Store
	r.POST(basePath, func(c *gin.Context) {
		// Call controller's Store method
		c.JSON(201, gin.H{"action": "store", "resource": name})
	}).Name(name + ".store")

	// Show
	r.GET(basePath+"/:id", func(c *gin.Context) {
		// Call controller's Show method
		c.JSON(200, gin.H{"action": "show", "resource": name, "id": c.Param("id")})
	}).Name(name + ".show")

	// Edit form
	r.GET(basePath+"/:id/edit", func(c *gin.Context) {
		// Call controller's Edit method
		c.JSON(200, gin.H{"action": "edit", "resource": name, "id": c.Param("id")})
	}).Name(name + ".edit")

	// Update
	r.PUT(basePath+"/:id", func(c *gin.Context) {
		// Call controller's Update method
		c.JSON(200, gin.H{"action": "update", "resource": name, "id": c.Param("id")})
	}).Name(name + ".update")

	// Alternative update route (PATCH)
	r.PATCH(basePath+"/:id", func(c *gin.Context) {
		// Call controller's Update method
		c.JSON(200, gin.H{"action": "update", "resource": name, "id": c.Param("id")})
	})

	// Destroy
	r.DELETE(basePath+"/:id", func(c *gin.Context) {
		// Call controller's Destroy method
		c.JSON(204, gin.H{"action": "destroy", "resource": name, "id": c.Param("id")})
	}).Name(name + ".destroy")
}

// Static serves static files from a directory
func (r *Router) Static(relativePath, root string) {
	r.engine.Static(relativePath, root)
}

// StaticFile serves a single static file
func (r *Router) StaticFile(relativePath, filepath string) {
	r.engine.StaticFile(relativePath, filepath)
}

// StaticFS serves files from a http.FileSystem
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

// NoRoute sets the handler for routes that don't match any defined routes
func (r *Router) NoRoute(handlers ...gin.HandlerFunc) {
	r.engine.NoRoute(handlers...)
}

// NoMethod sets the handler for requests that match a route but not the method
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

// RouterGroup methods with enhanced functionality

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
	}
}

// Use adds middleware to the group
func (g *RouterGroup) Use(middleware ...gin.HandlerFunc) {
	g.middleware = append(g.middleware, middleware...)
}

// Middleware applies named middleware to the group
func (g *RouterGroup) Middleware(names ...string) *RouterGroup {
	middleware := g.router.ApplyRouteMiddleware(names...)
	g.middleware = append(g.middleware, middleware...)
	return g
}

// MiddlewareGroup applies middleware groups to the group
func (g *RouterGroup) MiddlewareGroup(groups ...string) *RouterGroup {
	middleware := g.router.ApplyMiddlewareGroups(groups...)
	g.middleware = append(g.middleware, middleware...)
	return g
}

// Name sets the name prefix for routes in this group
func (g *RouterGroup) Name(name string) *RouterGroup {
	g.name = name
	return g
}

// Resource creates RESTful resource routes within the group
func (g *RouterGroup) Resource(name string, controller interface{}) {
	// Create resource routes with group prefix
	basePath := g.prefix + "/" + name

	// Use the router's resource method but with group path
	tempGroup := g.router.Group(basePath, g.middleware...)
	tempGroup.Resource(name, controller)
}

// addRoute adds a route to the group
func (g *RouterGroup) addRoute(method, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	fullPath := g.prefix + path
	allMiddleware := append(g.middleware, middleware...)

	registration := g.router.addRoute(method, fullPath, handler, allMiddleware...)

	// Set name prefix if group has one
	if g.name != "" {
		if registration.route.Name == "" {
			registration.route.Name = g.name + "." + method + path
		} else {
			registration.route.Name = g.name + "." + registration.route.Name
		}
	}

	return registration
}

// Static serves static files from the group
func (g *RouterGroup) Static(relativePath, root string) {
	g.router.engine.Static(g.prefix+relativePath, root)
}

// StaticFile serves a single static file from the group
func (g *RouterGroup) StaticFile(relativePath, filepath string) {
	g.router.engine.StaticFile(g.prefix+relativePath, filepath)
}

// StaticFS serves files from a http.FileSystem in the group
func (g *RouterGroup) StaticFS(relativePath string, fs http.FileSystem) {
	g.router.engine.StaticFS(g.prefix+relativePath, fs)
}
