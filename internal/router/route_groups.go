package router

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
)

// RouteGroup represents a group of routes with common attributes
type RouteGroup struct {
	router         *Router
	prefix         string
	namespace      string
	middleware     []gin.HandlerFunc
	namedPrefix    string
	domain         string
	scheme         string
	subdomain      string
	subdomainRegex *regexp.Regexp
	constraints    map[string]string
	defaults       map[string]interface{}
	secure         bool
	fallback       bool
	parent         *RouteGroup
	children       []*RouteGroup
	routes         []Route
	attributes     map[string]interface{}
}

// RouteGroupOptions represents options for creating a route group
type RouteGroupOptions struct {
	Prefix      string                 `json:"prefix"`
	Namespace   string                 `json:"namespace"`
	Middleware  []string               `json:"middleware"`
	Name        string                 `json:"name"`
	Domain      string                 `json:"domain"`
	Scheme      string                 `json:"scheme"`
	Subdomain   string                 `json:"subdomain"`
	Constraints map[string]string      `json:"constraints"`
	Defaults    map[string]interface{} `json:"defaults"`
	Secure      bool                   `json:"secure"`
	Fallback    bool                   `json:"fallback"`
	Attributes  map[string]interface{} `json:"attributes"`
}

// SubdomainGroup represents a subdomain routing group
type SubdomainGroup struct {
	*RouteGroup
	pattern     string
	parameters  []string
	regex       *regexp.Regexp
	placeholder string
}

// DomainGroup represents a domain routing group
type DomainGroup struct {
	*RouteGroup
	pattern     string
	parameters  []string
	regex       *regexp.Regexp
	placeholder string
}

// NamespaceGroup represents a namespace routing group
type NamespaceGroup struct {
	*RouteGroup
	namespace   string
	controllers map[string]interface{}
}

// PrefixGroup represents a prefix routing group
type PrefixGroup struct {
	*RouteGroup
	prefix string
}

// MiddlewareGroup represents a middleware routing group
type MiddlewareGroup struct {
	*RouteGroup
	middlewareStack []gin.HandlerFunc
	priority        int
}

// NewRouteGroup creates a new route group
func NewRouteGroup(router *Router, options RouteGroupOptions) *RouteGroup {
	group := &RouteGroup{
		router:      router,
		prefix:      options.Prefix,
		namespace:   options.Namespace,
		namedPrefix: options.Name,
		domain:      options.Domain,
		scheme:      options.Scheme,
		subdomain:   options.Subdomain,
		secure:      options.Secure,
		fallback:    options.Fallback,
		constraints: make(map[string]string),
		defaults:    make(map[string]interface{}),
		attributes:  make(map[string]interface{}),
		children:    []*RouteGroup{},
		routes:      []Route{},
	}

	// Set constraints
	if options.Constraints != nil {
		group.constraints = options.Constraints
	}

	// Set defaults
	if options.Defaults != nil {
		group.defaults = options.Defaults
	}

	// Set attributes
	if options.Attributes != nil {
		group.attributes = options.Attributes
	}

	// Apply middleware
	if len(options.Middleware) > 0 {
		group.middleware = router.ApplyRouteMiddleware(options.Middleware...)
	}

	// Compile subdomain regex if needed
	if options.Subdomain != "" {
		group.compileSubdomainRegex()
	}

	return group
}

// compileSubdomainRegex compiles the subdomain pattern to regex
func (g *RouteGroup) compileSubdomainRegex() {
	if g.subdomain == "" {
		return
	}

	// Convert Laravel-style subdomain pattern to regex
	pattern := g.subdomain

	// Replace {parameter} with named regex groups
	re := regexp.MustCompile(`\{([^}]+)\}`)
	pattern = re.ReplaceAllStringFunc(pattern, func(match string) string {
		param := strings.Trim(match, "{}")
		return fmt.Sprintf(`(?P<%s>[^.]+)`, param)
	})

	// Compile the regex
	if regex, err := regexp.Compile("^" + pattern + "$"); err == nil {
		g.subdomainRegex = regex
	}
}

// Group creates a nested route group
func (g *RouteGroup) Group(options interface{}) *RouteGroup {
	var groupOptions RouteGroupOptions

	// Handle both string (for prefix) and RouteGroupOptions
	switch v := options.(type) {
	case string:
		groupOptions = RouteGroupOptions{Prefix: v}
	case RouteGroupOptions:
		groupOptions = v
	default:
		// Default to empty options
		groupOptions = RouteGroupOptions{}
	}

	// Merge options with parent group
	mergedOptions := g.mergeOptions(groupOptions)

	// Create child group
	child := NewRouteGroup(g.router, mergedOptions)
	child.parent = g

	// Add to children
	g.children = append(g.children, child)

	return child
}

// mergeOptions merges child options with parent group options
func (g *RouteGroup) mergeOptions(options RouteGroupOptions) RouteGroupOptions {
	merged := RouteGroupOptions{
		Prefix:      g.combinePrefix(options.Prefix),
		Namespace:   g.combineNamespace(options.Namespace),
		Middleware:  g.combineMiddleware(options.Middleware),
		Name:        g.combineName(options.Name),
		Domain:      g.combineDomain(options.Domain),
		Scheme:      g.combineScheme(options.Scheme),
		Subdomain:   g.combineSubdomain(options.Subdomain),
		Constraints: g.combineConstraints(options.Constraints),
		Defaults:    g.combineDefaults(options.Defaults),
		Secure:      g.secure || options.Secure,
		Fallback:    g.fallback || options.Fallback,
		Attributes:  g.combineAttributes(options.Attributes),
	}

	return merged
}

// combinePrefix combines parent and child prefixes
func (g *RouteGroup) combinePrefix(childPrefix string) string {
	if g.prefix == "" {
		return childPrefix
	}
	if childPrefix == "" {
		return g.prefix
	}
	return strings.TrimSuffix(g.prefix, "/") + "/" + strings.TrimPrefix(childPrefix, "/")
}

// combineNamespace combines parent and child namespaces
func (g *RouteGroup) combineNamespace(childNamespace string) string {
	if g.namespace == "" {
		return childNamespace
	}
	if childNamespace == "" {
		return g.namespace
	}
	return g.namespace + "\\" + childNamespace
}

// combineMiddleware combines parent and child middleware
func (g *RouteGroup) combineMiddleware(childMiddleware []string) []string {
	var combined []string

	// Add parent middleware names (convert from handlers to names if needed)
	for range g.middleware {
		// This would need middleware name mapping in practice
		combined = append(combined, "parent_middleware")
	}

	// Add child middleware
	combined = append(combined, childMiddleware...)

	return combined
}

// combineName combines parent and child names
func (g *RouteGroup) combineName(childName string) string {
	if g.namedPrefix == "" {
		return childName
	}
	if childName == "" {
		return g.namedPrefix
	}
	return g.namedPrefix + "." + childName
}

// combineDomain combines parent and child domains
func (g *RouteGroup) combineDomain(childDomain string) string {
	if childDomain != "" {
		return childDomain
	}
	return g.domain
}

// combineScheme combines parent and child schemes
func (g *RouteGroup) combineScheme(childScheme string) string {
	if childScheme != "" {
		return childScheme
	}
	return g.scheme
}

// combineSubdomain combines parent and child subdomains
func (g *RouteGroup) combineSubdomain(childSubdomain string) string {
	if childSubdomain != "" {
		return childSubdomain
	}
	return g.subdomain
}

// combineConstraints combines parent and child constraints
func (g *RouteGroup) combineConstraints(childConstraints map[string]string) map[string]string {
	combined := make(map[string]string)

	// Add parent constraints
	for k, v := range g.constraints {
		combined[k] = v
	}

	// Add child constraints (override parent)
	for k, v := range childConstraints {
		combined[k] = v
	}

	return combined
}

// combineDefaults combines parent and child defaults
func (g *RouteGroup) combineDefaults(childDefaults map[string]interface{}) map[string]interface{} {
	combined := make(map[string]interface{})

	// Add parent defaults
	for k, v := range g.defaults {
		combined[k] = v
	}

	// Add child defaults (override parent)
	for k, v := range childDefaults {
		combined[k] = v
	}

	return combined
}

// combineAttributes combines parent and child attributes
func (g *RouteGroup) combineAttributes(childAttributes map[string]interface{}) map[string]interface{} {
	combined := make(map[string]interface{})

	// Add parent attributes
	for k, v := range g.attributes {
		combined[k] = v
	}

	// Add child attributes (override parent)
	for k, v := range childAttributes {
		combined[k] = v
	}

	return combined
}

// Prefix creates a new group with a prefix
func (g *RouteGroup) Prefix(prefix string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Prefix: prefix,
	})
}

// Namespace creates a new group with a namespace
func (g *RouteGroup) Namespace(namespace string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Namespace: namespace,
	})
}

// Middleware creates a new group with middleware
func (g *RouteGroup) Middleware(middleware ...string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Middleware: middleware,
	})
}

// Name creates a new group with a name prefix
func (g *RouteGroup) Name(name string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Name: name,
	})
}

// Domain creates a new group with a domain constraint
func (g *RouteGroup) Domain(domain string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Domain: domain,
	})
}

// Subdomain creates a new group with a subdomain constraint
func (g *RouteGroup) Subdomain(subdomain string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Subdomain: subdomain,
	})
}

// Scheme creates a new group with a scheme constraint
func (g *RouteGroup) Scheme(scheme string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Scheme: scheme,
	})
}

// Secure creates a new group with HTTPS constraint
func (g *RouteGroup) Secure() *RouteGroup {
	return g.Group(RouteGroupOptions{
		Secure: true,
	})
}

// Where adds parameter constraints to the group
func (g *RouteGroup) Where(constraints map[string]string) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Constraints: constraints,
	})
}

// Defaults sets default values for route parameters
func (g *RouteGroup) Defaults(defaults map[string]interface{}) *RouteGroup {
	return g.Group(RouteGroupOptions{
		Defaults: defaults,
	})
}

// Fallback marks the group as fallback
func (g *RouteGroup) Fallback() *RouteGroup {
	return g.Group(RouteGroupOptions{
		Fallback: true,
	})
}

// HTTP method handlers

// GET adds a GET route to the group
func (g *RouteGroup) GET(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("GET", path, handler, middleware...)
}

// POST adds a POST route to the group
func (g *RouteGroup) POST(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("POST", path, handler, middleware...)
}

// PUT adds a PUT route to the group
func (g *RouteGroup) PUT(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("PUT", path, handler, middleware...)
}

// PATCH adds a PATCH route to the group
func (g *RouteGroup) PATCH(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("PATCH", path, handler, middleware...)
}

// DELETE adds a DELETE route to the group
func (g *RouteGroup) DELETE(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("DELETE", path, handler, middleware...)
}

// OPTIONS adds an OPTIONS route to the group
func (g *RouteGroup) OPTIONS(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("OPTIONS", path, handler, middleware...)
}

// HEAD adds a HEAD route to the group
func (g *RouteGroup) HEAD(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	return g.addRoute("HEAD", path, handler, middleware...)
}

// Any adds a route that matches any HTTP method
func (g *RouteGroup) Any(path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) []*RouteRegistration {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	var registrations []*RouteRegistration
	for _, method := range methods {
		registrations = append(registrations, g.addRoute(method, path, handler, middleware...))
	}
	return registrations
}

// Match adds a route that matches specific HTTP methods
func (g *RouteGroup) Match(methods []string, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) []*RouteRegistration {
	var registrations []*RouteRegistration
	for _, method := range methods {
		registrations = append(registrations, g.addRoute(method, path, handler, middleware...))
	}
	return registrations
}

// Resource creates RESTful resource routes
func (g *RouteGroup) Resource(name string, controller interface{}) *EnhancedResourceRegistration {
	// Create resource with group prefix
	resourceName := name
	if g.prefix != "" {
		resourceName = strings.TrimPrefix(g.prefix, "/") + "/" + name
	}

	return g.router.Resource(resourceName, controller)
}

// addRoute adds a route to the group
func (g *RouteGroup) addRoute(method, path string, handler gin.HandlerFunc, middleware ...gin.HandlerFunc) *RouteRegistration {
	// Build full path
	fullPath := g.buildFullPath(path)

	// Build full middleware stack
	fullMiddleware := g.buildFullMiddleware(middleware)

	// Create route
	route := Route{
		Method:      method,
		Path:        fullPath,
		Handler:     g.createGroupHandler(handler),
		Middleware:  fullMiddleware,
		Parameters:  extractParameters(fullPath),
		Constraints: g.constraints,
		Defaults:    g.defaults,
		Domain:      g.domain,
		Secure:      g.secure,
	}

	// Add to group routes
	g.routes = append(g.routes, route)

	// Add to router
	g.router.routes = append(g.router.routes, route)

	// Register with Gin engine
	g.registerWithGin(route)

	return &RouteRegistration{
		route:  &g.router.routes[len(g.router.routes)-1],
		router: g.router,
	}
}

// buildFullPath builds the full path including prefix
func (g *RouteGroup) buildFullPath(path string) string {
	if g.prefix == "" {
		return path
	}

	prefix := strings.TrimSuffix(g.prefix, "/")
	path = strings.TrimPrefix(path, "/")

	if path == "" {
		return prefix
	}

	return prefix + "/" + path
}

// buildFullMiddleware builds the full middleware stack
func (g *RouteGroup) buildFullMiddleware(middleware []gin.HandlerFunc) []gin.HandlerFunc {
	var full []gin.HandlerFunc

	// Add group middleware
	full = append(full, g.middleware...)

	// Add route-specific middleware
	full = append(full, middleware...)

	return full
}

// createGroupHandler creates a handler that includes group-specific logic
func (g *RouteGroup) createGroupHandler(handler gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Add group attributes to context
		for key, value := range g.attributes {
			c.Set(key, value)
		}

		// Add namespace to context
		if g.namespace != "" {
			c.Set("namespace", g.namespace)
		}

		// Add domain info to context
		if g.domain != "" {
			c.Set("domain", g.domain)
		}

		// Check subdomain constraints
		if g.subdomainRegex != nil {
			if !g.matchesSubdomain(c.Request) {
				c.AbortWithStatus(http.StatusNotFound)
				return
			}
		}

		// Check scheme constraints
		if g.scheme != "" {
			if !g.matchesScheme(c.Request) {
				c.AbortWithStatus(http.StatusNotFound)
				return
			}
		}

		// Check secure constraint
		if g.secure && c.Request.TLS == nil {
			c.AbortWithStatus(http.StatusNotFound)
			return
		}

		// Call the actual handler
		handler(c)
	}
}

// matchesSubdomain checks if the request matches the subdomain pattern
func (g *RouteGroup) matchesSubdomain(req *http.Request) bool {
	if g.subdomainRegex == nil {
		return true
	}

	host := req.Host
	if colonIndex := strings.Index(host, ":"); colonIndex != -1 {
		host = host[:colonIndex]
	}

	return g.subdomainRegex.MatchString(host)
}

// matchesScheme checks if the request matches the scheme constraint
func (g *RouteGroup) matchesScheme(req *http.Request) bool {
	if g.scheme == "" {
		return true
	}

	scheme := "http"
	if req.TLS != nil {
		scheme = "https"
	}

	return scheme == g.scheme
}

// registerWithGin registers the route with the Gin engine
func (g *RouteGroup) registerWithGin(route Route) {
	handlers := append(route.Middleware, route.Handler)

	switch route.Method {
	case "GET":
		g.router.engine.GET(route.Path, handlers...)
	case "POST":
		g.router.engine.POST(route.Path, handlers...)
	case "PUT":
		g.router.engine.PUT(route.Path, handlers...)
	case "PATCH":
		g.router.engine.PATCH(route.Path, handlers...)
	case "DELETE":
		g.router.engine.DELETE(route.Path, handlers...)
	case "OPTIONS":
		g.router.engine.OPTIONS(route.Path, handlers...)
	case "HEAD":
		g.router.engine.HEAD(route.Path, handlers...)
	}
}

// Static serves static files in the group
func (g *RouteGroup) Static(relativePath, root string) {
	fullPath := g.buildFullPath(relativePath)
	g.router.engine.Static(fullPath, root)
}

// StaticFile serves a single static file in the group
func (g *RouteGroup) StaticFile(relativePath, filepath string) {
	fullPath := g.buildFullPath(relativePath)
	g.router.engine.StaticFile(fullPath, filepath)
}

// StaticFS serves files from a file system in the group
func (g *RouteGroup) StaticFS(relativePath string, fs http.FileSystem) {
	fullPath := g.buildFullPath(relativePath)
	g.router.engine.StaticFS(fullPath, fs)
}

// GetRoutes returns all routes in the group
func (g *RouteGroup) GetRoutes() []Route {
	return g.routes
}

// GetChildren returns all child groups
func (g *RouteGroup) GetChildren() []*RouteGroup {
	return g.children
}

// GetParent returns the parent group
func (g *RouteGroup) GetParent() *RouteGroup {
	return g.parent
}

// GetAttributes returns group attributes
func (g *RouteGroup) GetAttributes() map[string]interface{} {
	return g.attributes
}

// SetAttribute sets a group attribute
func (g *RouteGroup) SetAttribute(key string, value interface{}) {
	g.attributes[key] = value
}

// GetAttribute gets a group attribute
func (g *RouteGroup) GetAttribute(key string) interface{} {
	return g.attributes[key]
}

// HasAttribute checks if a group has an attribute
func (g *RouteGroup) HasAttribute(key string) bool {
	_, exists := g.attributes[key]
	return exists
}

// Use adds middleware to the group (backward compatibility)
func (g *RouteGroup) Use(middleware ...gin.HandlerFunc) *RouteGroup {
	g.middleware = append(g.middleware, middleware...)
	return g
}

// Extension methods for Router to support route groups

// Group creates a new route group with options
func (r *Router) Group(options interface{}) *RouteGroup {
	var groupOptions RouteGroupOptions

	// Handle both string (for prefix) and RouteGroupOptions
	switch v := options.(type) {
	case string:
		groupOptions = RouteGroupOptions{Prefix: v}
	case RouteGroupOptions:
		groupOptions = v
	default:
		// Default to empty options
		groupOptions = RouteGroupOptions{}
	}

	return NewRouteGroup(r, groupOptions)
}

// GroupPrefix creates a new route group with a prefix (backward compatibility)
func (r *Router) GroupPrefix(prefix string) *RouteGroup {
	return r.Group(RouteGroupOptions{
		Prefix: prefix,
	})
}

// PrefixGroup creates a new route group with a prefix
func (r *Router) PrefixGroup(prefix string) *RouteGroup {
	return r.Group(RouteGroupOptions{
		Prefix: prefix,
	})
}

// NamespaceGroup creates a new route group with a namespace
func (r *Router) NamespaceGroup(namespace string) *RouteGroup {
	return r.Group(RouteGroupOptions{
		Namespace: namespace,
	})
}

// MiddlewareGroup creates a new route group with middleware
func (r *Router) MiddlewareGroup(middleware ...string) *RouteGroup {
	return r.Group(RouteGroupOptions{
		Middleware: middleware,
	})
}

// DomainGroup creates a new route group with a domain constraint
func (r *Router) DomainGroup(domain string) *RouteGroup {
	return r.Group(RouteGroupOptions{
		Domain: domain,
	})
}

// SubdomainGroup creates a new route group with a subdomain constraint
func (r *Router) SubdomainGroup(subdomain string) *RouteGroup {
	return r.Group(RouteGroupOptions{
		Subdomain: subdomain,
	})
}

// SecureGroup creates a new route group with HTTPS constraint
func (r *Router) SecureGroup() *RouteGroup {
	return r.Group(RouteGroupOptions{
		Secure: true,
	})
}

// Example usage:
//
// // Basic group
// api := router.Group(RouteGroupOptions{
//     Prefix: "/api",
//     Middleware: []string{"auth", "throttle"},
// })
//
// // Subdomain group
// admin := router.SubdomainGroup("admin")
// admin.GET("/dashboard", dashboardHandler)
//
// // Nested groups
// v1 := api.Group(RouteGroupOptions{
//     Prefix: "/v1",
//     Name: "v1",
// })
//
// // Domain group
// blog := router.DomainGroup("blog.example.com")
// blog.GET("/posts", postsHandler)
//
// // Secure group
// secure := router.SecureGroup()
// secure.POST("/payment", paymentHandler)
