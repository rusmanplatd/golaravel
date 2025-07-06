package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/render"
)

// Router manages HTTP routing and middleware
type Router struct {
	engine     *gin.Engine
	middleware []gin.HandlerFunc
	routes     []Route
}

// Route represents a single route definition
type Route struct {
	Method      string
	Path        string
	Handler     gin.HandlerFunc
	Middleware  []gin.HandlerFunc
	Name        string
	Description string
}

// RouterGroup represents a group of routes with common middleware
type RouterGroup struct {
	router     *Router
	prefix     string
	middleware []gin.HandlerFunc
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
		engine:     engine,
		middleware: []gin.HandlerFunc{},
		routes:     []Route{},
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

// GET adds a GET route
func (r *Router) GET(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	r.addRoute("GET", path, handler, middleware...)
}

// POST adds a POST route
func (r *Router) POST(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	r.addRoute("POST", path, handler, middleware...)
}

// PUT adds a PUT route
func (r *Router) PUT(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	r.addRoute("PUT", path, handler, middleware...)
}

// PATCH adds a PATCH route
func (r *Router) PATCH(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	r.addRoute("PATCH", path, handler, middleware...)
}

// DELETE adds a DELETE route
func (r *Router) DELETE(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	r.addRoute("DELETE", path, handler, middleware...)
}

// OPTIONS adds an OPTIONS route
func (r *Router) OPTIONS(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	r.addRoute("OPTIONS", path, handler, middleware...)
}

// HEAD adds a HEAD route
func (r *Router) HEAD(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	r.addRoute("HEAD", path, handler, middleware...)
}

// Any adds a route that matches any HTTP method
func (r *Router) Any(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	for _, method := range methods {
		r.addRoute(method, path, handler, middleware...)
	}
}

// addRoute adds a route to the router
func (r *Router) addRoute(method, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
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
func (g *RouterGroup) GET(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.addRoute("GET", path, handler, middleware...)
}

// POST adds a POST route to the group
func (g *RouterGroup) POST(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.addRoute("POST", path, handler, middleware...)
}

// PUT adds a PUT route to the group
func (g *RouterGroup) PUT(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.addRoute("PUT", path, handler, middleware...)
}

// PATCH adds a PATCH route to the group
func (g *RouterGroup) PATCH(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.addRoute("PATCH", path, handler, middleware...)
}

// DELETE adds a DELETE route to the group
func (g *RouterGroup) DELETE(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.addRoute("DELETE", path, handler, middleware...)
}

// OPTIONS adds an OPTIONS route to the group
func (g *RouterGroup) OPTIONS(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.addRoute("OPTIONS", path, handler, middleware...)
}

// HEAD adds a HEAD route to the group
func (g *RouterGroup) HEAD(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	g.addRoute("HEAD", path, handler, middleware...)
}

// Any adds a route that matches any HTTP method to the group
func (g *RouterGroup) Any(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	for _, method := range methods {
		g.addRoute(method, path, handler, middleware...)
	}
}

// Group creates a nested group
func (g *RouterGroup) Group(prefix string, middleware ...gin.HandlerFunc) *RouterGroup {
	return &RouterGroup{
		router:     g.router,
		prefix:     g.prefix + prefix,
		middleware: append(g.middleware, middleware...),
	}
}

// Use adds middleware to the group
func (g *RouterGroup) Use(middleware ...gin.HandlerFunc) {
	g.middleware = append(g.middleware, middleware...)
}

// addRoute adds a route to the group
func (g *RouterGroup) addRoute(method, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) {
	fullPath := g.prefix + path
	allMiddleware := append(g.middleware, middleware...)
	g.router.addRoute(method, fullPath, handler, allMiddleware...)
}

// Static serves static files from a directory in the group
func (g *RouterGroup) Static(relativePath, root string) {
	g.router.engine.Static(g.prefix+relativePath, root)
}

// StaticFile serves a single static file in the group
func (g *RouterGroup) StaticFile(relativePath, filepath string) {
	g.router.engine.StaticFile(g.prefix+relativePath, filepath)
}

// StaticFS serves files from a http.FileSystem in the group
func (g *RouterGroup) StaticFS(relativePath string, fs http.FileSystem) {
	g.router.engine.StaticFS(g.prefix+relativePath, fs)
}
