package framework

import (
	"reflect"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

// RouteRegistrar provides Laravel-style route registration
type RouteRegistrar struct {
	router     *router.Router
	httpKernel *HTTPKernel
	attributes RouteAttributes
}

// RouteAttributes holds route group attributes
type RouteAttributes struct {
	Prefix     string
	Namespace  string
	Middleware []string
	Name       string
	Domain     string
	Subdomain  string
	Scheme     string
	Where      map[string]string
	Defaults   map[string]interface{}
	As         string
	Controller string
	Only       []string
	Except     []string
}

// RouteGroup represents a fluent route group builder
type RouteGroup struct {
	registrar  *RouteRegistrar
	attributes RouteAttributes
	routes     []RouteDefinition
}

// RouteDefinition represents a single route definition
type RouteDefinition struct {
	Method     string
	URI        string
	Action     interface{}
	Name       string
	Middleware []string
	Where      map[string]string
	Defaults   map[string]interface{}
	Controller string
	ActionName string
}

// RouteBuilder provides fluent route building
type RouteBuilder struct {
	registrar *RouteRegistrar
	route     RouteDefinition
}

// NewRouteRegistrar creates a new route registrar
func NewRouteRegistrar(router *router.Router, httpKernel *HTTPKernel) *RouteRegistrar {
	return &RouteRegistrar{
		router:     router,
		httpKernel: httpKernel,
		attributes: RouteAttributes{
			Where:    make(map[string]string),
			Defaults: make(map[string]interface{}),
		},
	}
}

// Group creates a new route group with Laravel-style syntax
func (r *RouteRegistrar) Group(callback func(*RouteGroup)) *RouteRegistrar {
	group := &RouteGroup{
		registrar:  r,
		attributes: r.attributes,
		routes:     []RouteDefinition{},
	}

	// Execute the callback to define routes
	callback(group)

	// Register all routes in the group
	group.register()

	return r
}

// Prefix sets the route prefix
func (r *RouteRegistrar) Prefix(prefix string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Prefix = r.combinePrefix(prefix)
	return newRegistrar
}

// Namespace sets the controller namespace
func (r *RouteRegistrar) Namespace(namespace string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Namespace = r.combineNamespace(namespace)
	return newRegistrar
}

// Middleware sets route middleware
func (r *RouteRegistrar) Middleware(middleware ...string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Middleware = append(newRegistrar.attributes.Middleware, middleware...)
	return newRegistrar
}

// Name sets the route name prefix
func (r *RouteRegistrar) Name(name string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Name = r.combineName(name)
	return newRegistrar
}

// As is an alias for Name
func (r *RouteRegistrar) As(name string) *RouteRegistrar {
	return r.Name(name)
}

// Domain sets the domain constraint
func (r *RouteRegistrar) Domain(domain string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Domain = domain
	return newRegistrar
}

// Subdomain sets the subdomain constraint
func (r *RouteRegistrar) Subdomain(subdomain string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Subdomain = subdomain
	return newRegistrar
}

// Scheme sets the scheme constraint
func (r *RouteRegistrar) Scheme(scheme string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Scheme = scheme
	return newRegistrar
}

// Where sets parameter constraints
func (r *RouteRegistrar) Where(constraints map[string]string) *RouteRegistrar {
	newRegistrar := r.clone()
	for param, pattern := range constraints {
		newRegistrar.attributes.Where[param] = pattern
	}
	return newRegistrar
}

// WhereNumber constrains a parameter to be numeric
func (r *RouteRegistrar) WhereNumber(param string) *RouteRegistrar {
	return r.Where(map[string]string{param: `\d+`})
}

// WhereAlpha constrains a parameter to be alphabetic
func (r *RouteRegistrar) WhereAlpha(param string) *RouteRegistrar {
	return r.Where(map[string]string{param: `[a-zA-Z]+`})
}

// WhereAlphaNumeric constrains a parameter to be alphanumeric
func (r *RouteRegistrar) WhereAlphaNumeric(param string) *RouteRegistrar {
	return r.Where(map[string]string{param: `[a-zA-Z0-9]+`})
}

// WhereUuid constrains a parameter to be a UUID
func (r *RouteRegistrar) WhereUuid(param string) *RouteRegistrar {
	return r.Where(map[string]string{param: `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`})
}

// WhereUlid constrains a parameter to be a ULID
func (r *RouteRegistrar) WhereUlid(param string) *RouteRegistrar {
	return r.Where(map[string]string{param: `[0-9A-HJKMNP-TV-Z]{26}`})
}

// Defaults sets default parameter values
func (r *RouteRegistrar) Defaults(defaults map[string]interface{}) *RouteRegistrar {
	newRegistrar := r.clone()
	for param, value := range defaults {
		newRegistrar.attributes.Defaults[param] = value
	}
	return newRegistrar
}

// Controller sets the controller namespace
func (r *RouteRegistrar) Controller(controller string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Controller = controller
	return newRegistrar
}

// Only limits routes to specific actions
func (r *RouteRegistrar) Only(actions ...string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Only = actions
	return newRegistrar
}

// Except excludes specific actions
func (r *RouteRegistrar) Except(actions ...string) *RouteRegistrar {
	newRegistrar := r.clone()
	newRegistrar.attributes.Except = actions
	return newRegistrar
}

// HTTP method route definitions

// GET registers a GET route
func (r *RouteRegistrar) GET(uri string, action interface{}) *RouteBuilder {
	return r.addRoute("GET", uri, action)
}

// POST registers a POST route
func (r *RouteRegistrar) POST(uri string, action interface{}) *RouteBuilder {
	return r.addRoute("POST", uri, action)
}

// PUT registers a PUT route
func (r *RouteRegistrar) PUT(uri string, action interface{}) *RouteBuilder {
	return r.addRoute("PUT", uri, action)
}

// PATCH registers a PATCH route
func (r *RouteRegistrar) PATCH(uri string, action interface{}) *RouteBuilder {
	return r.addRoute("PATCH", uri, action)
}

// DELETE registers a DELETE route
func (r *RouteRegistrar) DELETE(uri string, action interface{}) *RouteBuilder {
	return r.addRoute("DELETE", uri, action)
}

// OPTIONS registers an OPTIONS route
func (r *RouteRegistrar) OPTIONS(uri string, action interface{}) *RouteBuilder {
	return r.addRoute("OPTIONS", uri, action)
}

// HEAD registers a HEAD route
func (r *RouteRegistrar) HEAD(uri string, action interface{}) *RouteBuilder {
	return r.addRoute("HEAD", uri, action)
}

// Any registers a route for all HTTP methods
func (r *RouteRegistrar) Any(uri string, action interface{}) []*RouteBuilder {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	builders := make([]*RouteBuilder, len(methods))
	for i, method := range methods {
		builders[i] = r.addRoute(method, uri, action)
	}
	return builders
}

// Match registers a route for specific HTTP methods
func (r *RouteRegistrar) Match(methods []string, uri string, action interface{}) []*RouteBuilder {
	builders := make([]*RouteBuilder, len(methods))
	for i, method := range methods {
		builders[i] = r.addRoute(method, uri, action)
	}
	return builders
}

// Resource creates RESTful resource routes
func (r *RouteRegistrar) Resource(name string, controller interface{}) *ResourceBuilder {
	return NewResourceBuilder(r, name, controller)
}

// ApiResource creates API resource routes (excludes create/edit forms)
func (r *RouteRegistrar) ApiResource(name string, controller interface{}) *ResourceBuilder {
	return NewResourceBuilder(r, name, controller).APIOnly()
}

// Redirect creates a redirect route
func (r *RouteRegistrar) Redirect(from, to string, status ...int) *RouteBuilder {
	statusCode := 302
	if len(status) > 0 {
		statusCode = status[0]
	}

	handler := func(c *gin.Context) {
		c.Redirect(statusCode, to)
	}

	return r.GET(from, handler)
}

// PermanentRedirect creates a permanent redirect route
func (r *RouteRegistrar) PermanentRedirect(from, to string) *RouteBuilder {
	return r.Redirect(from, to, 301)
}

// View creates a view route
func (r *RouteRegistrar) View(uri, view string, data ...gin.H) *RouteBuilder {
	viewData := gin.H{}
	if len(data) > 0 {
		viewData = data[0]
	}

	handler := func(c *gin.Context) {
		c.HTML(200, view, viewData)
	}

	return r.GET(uri, handler)
}

// Fallback creates a fallback route
func (r *RouteRegistrar) Fallback(action interface{}) *RouteBuilder {
	// In Gin, we can use NoRoute for fallback
	handler := r.convertActionToHandler(action)
	r.router.GetEngine().NoRoute(handler)

	return &RouteBuilder{
		registrar: r,
		route: RouteDefinition{
			Method: "FALLBACK",
			URI:    "*",
			Action: action,
		},
	}
}

// addRoute adds a route with the current attributes
func (r *RouteRegistrar) addRoute(method, uri string, action interface{}) *RouteBuilder {
	route := RouteDefinition{
		Method:     method,
		URI:        r.buildURI(uri),
		Action:     action,
		Middleware: r.attributes.Middleware,
		Where:      r.copyMap(r.attributes.Where),
		Defaults:   r.copyDefaults(r.attributes.Defaults),
		Controller: r.attributes.Controller,
	}

	// Parse action to get controller and action name
	if actionStr, ok := action.(string); ok {
		route.Controller, route.ActionName = r.parseAction(actionStr)
	}

	builder := &RouteBuilder{
		registrar: r,
		route:     route,
	}

	// Register the route immediately
	builder.register()

	return builder
}

// buildURI builds the full URI with prefix
func (r *RouteRegistrar) buildURI(uri string) string {
	if r.attributes.Prefix == "" {
		return uri
	}

	prefix := strings.TrimSuffix(r.attributes.Prefix, "/")
	uri = strings.TrimPrefix(uri, "/")

	if uri == "" {
		return prefix
	}

	return prefix + "/" + uri
}

// parseAction parses a Laravel-style action string
func (r *RouteRegistrar) parseAction(action string) (string, string) {
	if strings.Contains(action, "@") {
		parts := strings.Split(action, "@")
		return parts[0], parts[1]
	}
	return "", action
}

// convertActionToHandler converts various action types to gin.HandlerFunc
func (r *RouteRegistrar) convertActionToHandler(action interface{}) gin.HandlerFunc {
	switch v := action.(type) {
	case gin.HandlerFunc:
		return v
	case func(*gin.Context):
		return gin.HandlerFunc(v)
	case string:
		// Handle controller@method syntax
		return r.createControllerHandler(v)
	default:
		// Try to create handler from struct method
		return r.createMethodHandler(action)
	}
}

// createControllerHandler creates a handler from controller@method string
func (r *RouteRegistrar) createControllerHandler(action string) gin.HandlerFunc {
	controller, method := r.parseAction(action)

	return func(c *gin.Context) {
		// This would need proper controller resolution
		// For now, return a placeholder
		c.JSON(500, gin.H{"error": "Controller resolution not implemented: " + controller + "@" + method})
	}
}

// createMethodHandler creates a handler from a method
func (r *RouteRegistrar) createMethodHandler(action interface{}) gin.HandlerFunc {
	actionValue := reflect.ValueOf(action)
	actionType := actionValue.Type()

	if actionType.Kind() != reflect.Func {
		return func(c *gin.Context) {
			c.JSON(500, gin.H{"error": "Invalid action type"})
		}
	}

	return func(c *gin.Context) {
		// Call the method with gin context
		if actionType.NumIn() == 1 && actionType.In(0) == reflect.TypeOf((*gin.Context)(nil)) {
			actionValue.Call([]reflect.Value{reflect.ValueOf(c)})
		} else {
			c.JSON(500, gin.H{"error": "Invalid action signature"})
		}
	}
}

// clone creates a copy of the registrar with new attributes
func (r *RouteRegistrar) clone() *RouteRegistrar {
	return &RouteRegistrar{
		router:     r.router,
		httpKernel: r.httpKernel,
		attributes: RouteAttributes{
			Prefix:     r.attributes.Prefix,
			Namespace:  r.attributes.Namespace,
			Middleware: append([]string{}, r.attributes.Middleware...),
			Name:       r.attributes.Name,
			Domain:     r.attributes.Domain,
			Subdomain:  r.attributes.Subdomain,
			Scheme:     r.attributes.Scheme,
			Where:      r.copyMap(r.attributes.Where),
			Defaults:   r.copyDefaults(r.attributes.Defaults),
			As:         r.attributes.As,
			Controller: r.attributes.Controller,
			Only:       append([]string{}, r.attributes.Only...),
			Except:     append([]string{}, r.attributes.Except...),
		},
	}
}

// Helper methods for combining attributes

func (r *RouteRegistrar) combinePrefix(prefix string) string {
	if r.attributes.Prefix == "" {
		return prefix
	}
	if prefix == "" {
		return r.attributes.Prefix
	}
	return strings.TrimSuffix(r.attributes.Prefix, "/") + "/" + strings.TrimPrefix(prefix, "/")
}

func (r *RouteRegistrar) combineNamespace(namespace string) string {
	if r.attributes.Namespace == "" {
		return namespace
	}
	if namespace == "" {
		return r.attributes.Namespace
	}
	return r.attributes.Namespace + "\\" + namespace
}

func (r *RouteRegistrar) combineName(name string) string {
	if r.attributes.Name == "" {
		return name
	}
	if name == "" {
		return r.attributes.Name
	}
	return r.attributes.Name + "." + name
}

func (r *RouteRegistrar) copyMap(original map[string]string) map[string]string {
	copy := make(map[string]string)
	for k, v := range original {
		copy[k] = v
	}
	return copy
}

func (r *RouteRegistrar) copyDefaults(original map[string]interface{}) map[string]interface{} {
	copy := make(map[string]interface{})
	for k, v := range original {
		copy[k] = v
	}
	return copy
}

// RouteBuilder methods

// Name sets the route name
func (rb *RouteBuilder) Name(name string) *RouteBuilder {
	rb.route.Name = rb.registrar.combineName(name)
	return rb
}

// Middleware adds middleware to the route
func (rb *RouteBuilder) Middleware(middleware ...string) *RouteBuilder {
	rb.route.Middleware = append(rb.route.Middleware, middleware...)
	return rb
}

// Where adds parameter constraints
func (rb *RouteBuilder) Where(constraints map[string]string) *RouteBuilder {
	if rb.route.Where == nil {
		rb.route.Where = make(map[string]string)
	}
	for param, pattern := range constraints {
		rb.route.Where[param] = pattern
	}
	return rb
}

// WhereNumber constrains a parameter to be numeric
func (rb *RouteBuilder) WhereNumber(param string) *RouteBuilder {
	return rb.Where(map[string]string{param: `\d+`})
}

// WhereAlpha constrains a parameter to be alphabetic
func (rb *RouteBuilder) WhereAlpha(param string) *RouteBuilder {
	return rb.Where(map[string]string{param: `[a-zA-Z]+`})
}

// WhereAlphaNumeric constrains a parameter to be alphanumeric
func (rb *RouteBuilder) WhereAlphaNumeric(param string) *RouteBuilder {
	return rb.Where(map[string]string{param: `[a-zA-Z0-9]+`})
}

// WhereUuid constrains a parameter to be a UUID
func (rb *RouteBuilder) WhereUuid(param string) *RouteBuilder {
	return rb.Where(map[string]string{param: `[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}`})
}

// WhereUlid constrains a parameter to be a ULID
func (rb *RouteBuilder) WhereUlid(param string) *RouteBuilder {
	return rb.Where(map[string]string{param: `[0-9A-HJKMNP-TV-Z]{26}`})
}

// Defaults sets default parameter values
func (rb *RouteBuilder) Defaults(defaults map[string]interface{}) *RouteBuilder {
	if rb.route.Defaults == nil {
		rb.route.Defaults = make(map[string]interface{})
	}
	for param, value := range defaults {
		rb.route.Defaults[param] = value
	}
	return rb
}

// register registers the route with the router
func (rb *RouteBuilder) register() {
	handler := rb.registrar.convertActionToHandler(rb.route.Action)

	// Apply middleware
	var middlewareHandlers []gin.HandlerFunc
	for _, mw := range rb.route.Middleware {
		if handler := rb.registrar.httpKernel.GetRouteMiddleware(mw); handler != nil {
			middlewareHandlers = append(middlewareHandlers, handler)
		}
	}

	// Register with router
	switch rb.route.Method {
	case "GET":
		registration := rb.registrar.router.GET(rb.route.URI, handler, middlewareHandlers...)
		rb.applyConstraints(registration)
	case "POST":
		registration := rb.registrar.router.POST(rb.route.URI, handler, middlewareHandlers...)
		rb.applyConstraints(registration)
	case "PUT":
		registration := rb.registrar.router.PUT(rb.route.URI, handler, middlewareHandlers...)
		rb.applyConstraints(registration)
	case "PATCH":
		registration := rb.registrar.router.PATCH(rb.route.URI, handler, middlewareHandlers...)
		rb.applyConstraints(registration)
	case "DELETE":
		registration := rb.registrar.router.DELETE(rb.route.URI, handler, middlewareHandlers...)
		rb.applyConstraints(registration)
	case "OPTIONS":
		registration := rb.registrar.router.OPTIONS(rb.route.URI, handler, middlewareHandlers...)
		rb.applyConstraints(registration)
	case "HEAD":
		registration := rb.registrar.router.HEAD(rb.route.URI, handler, middlewareHandlers...)
		rb.applyConstraints(registration)
	}
}

// applyConstraints applies route constraints and defaults
func (rb *RouteBuilder) applyConstraints(registration *router.RouteRegistration) {
	if rb.route.Name != "" {
		registration.Name(rb.route.Name)
	}
	if len(rb.route.Where) > 0 {
		registration.Where(rb.route.Where)
	}
	// Note: Defaults would need to be implemented in the router
}

// RouteGroup methods

// Prefix sets the group prefix
func (rg *RouteGroup) Prefix(prefix string) *RouteGroup {
	rg.attributes.Prefix = rg.registrar.combinePrefix(prefix)
	return rg
}

// Namespace sets the group namespace
func (rg *RouteGroup) Namespace(namespace string) *RouteGroup {
	rg.attributes.Namespace = rg.registrar.combineNamespace(namespace)
	return rg
}

// Middleware sets group middleware
func (rg *RouteGroup) Middleware(middleware ...string) *RouteGroup {
	rg.attributes.Middleware = append(rg.attributes.Middleware, middleware...)
	return rg
}

// Name sets the group name prefix
func (rg *RouteGroup) Name(name string) *RouteGroup {
	rg.attributes.Name = rg.registrar.combineName(name)
	return rg
}

// As is an alias for Name
func (rg *RouteGroup) As(name string) *RouteGroup {
	return rg.Name(name)
}

// Domain sets the group domain
func (rg *RouteGroup) Domain(domain string) *RouteGroup {
	rg.attributes.Domain = domain
	return rg
}

// Where sets group parameter constraints
func (rg *RouteGroup) Where(constraints map[string]string) *RouteGroup {
	for param, pattern := range constraints {
		rg.attributes.Where[param] = pattern
	}
	return rg
}

// HTTP method route definitions for groups

func (rg *RouteGroup) GET(uri string, action interface{}) *RouteBuilder {
	return rg.addRoute("GET", uri, action)
}

func (rg *RouteGroup) POST(uri string, action interface{}) *RouteBuilder {
	return rg.addRoute("POST", uri, action)
}

func (rg *RouteGroup) PUT(uri string, action interface{}) *RouteBuilder {
	return rg.addRoute("PUT", uri, action)
}

func (rg *RouteGroup) PATCH(uri string, action interface{}) *RouteBuilder {
	return rg.addRoute("PATCH", uri, action)
}

func (rg *RouteGroup) DELETE(uri string, action interface{}) *RouteBuilder {
	return rg.addRoute("DELETE", uri, action)
}

func (rg *RouteGroup) OPTIONS(uri string, action interface{}) *RouteBuilder {
	return rg.addRoute("OPTIONS", uri, action)
}

func (rg *RouteGroup) HEAD(uri string, action interface{}) *RouteBuilder {
	return rg.addRoute("HEAD", uri, action)
}

func (rg *RouteGroup) Any(uri string, action interface{}) []*RouteBuilder {
	methods := []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "HEAD"}
	builders := make([]*RouteBuilder, len(methods))
	for i, method := range methods {
		builders[i] = rg.addRoute(method, uri, action)
	}
	return builders
}

func (rg *RouteGroup) Match(methods []string, uri string, action interface{}) []*RouteBuilder {
	builders := make([]*RouteBuilder, len(methods))
	for i, method := range methods {
		builders[i] = rg.addRoute(method, uri, action)
	}
	return builders
}

func (rg *RouteGroup) Resource(name string, controller interface{}) *ResourceBuilder {
	// Create a new registrar with group attributes
	groupRegistrar := &RouteRegistrar{
		router:     rg.registrar.router,
		httpKernel: rg.registrar.httpKernel,
		attributes: rg.attributes,
	}
	return NewResourceBuilder(groupRegistrar, name, controller)
}

func (rg *RouteGroup) ApiResource(name string, controller interface{}) *ResourceBuilder {
	return rg.Resource(name, controller).APIOnly()
}

func (rg *RouteGroup) Redirect(from, to string, status ...int) *RouteBuilder {
	statusCode := 302
	if len(status) > 0 {
		statusCode = status[0]
	}

	handler := func(c *gin.Context) {
		c.Redirect(statusCode, to)
	}

	return rg.GET(from, handler)
}

func (rg *RouteGroup) View(uri, view string, data ...gin.H) *RouteBuilder {
	viewData := gin.H{}
	if len(data) > 0 {
		viewData = data[0]
	}

	handler := func(c *gin.Context) {
		c.HTML(200, view, viewData)
	}

	return rg.GET(uri, handler)
}

// addRoute adds a route to the group
func (rg *RouteGroup) addRoute(method, uri string, action interface{}) *RouteBuilder {
	// Create route with group attributes
	route := RouteDefinition{
		Method:     method,
		URI:        rg.buildURI(uri),
		Action:     action,
		Middleware: append([]string{}, rg.attributes.Middleware...),
		Where:      rg.registrar.copyMap(rg.attributes.Where),
		Defaults:   rg.registrar.copyDefaults(rg.attributes.Defaults),
		Controller: rg.attributes.Controller,
	}

	// Parse action
	if actionStr, ok := action.(string); ok {
		route.Controller, route.ActionName = rg.registrar.parseAction(actionStr)
	}

	// Apply group name prefix
	if rg.attributes.Name != "" {
		route.Name = rg.attributes.Name + "." + route.Name
	}

	rg.routes = append(rg.routes, route)

	builder := &RouteBuilder{
		registrar: rg.registrar,
		route:     route,
	}

	return builder
}

// buildURI builds the full URI with group prefix
func (rg *RouteGroup) buildURI(uri string) string {
	if rg.attributes.Prefix == "" {
		return uri
	}

	prefix := strings.TrimSuffix(rg.attributes.Prefix, "/")
	uri = strings.TrimPrefix(uri, "/")

	if uri == "" {
		return prefix
	}

	return prefix + "/" + uri
}

// register registers all routes in the group
func (rg *RouteGroup) register() {
	for _, route := range rg.routes {
		builder := &RouteBuilder{
			registrar: rg.registrar,
			route:     route,
		}
		builder.register()
	}
}

// ResourceBuilder for fluent resource route building
type ResourceBuilder struct {
	registrar  *RouteRegistrar
	name       string
	controller interface{}
	options    ResourceOptions
}

type ResourceOptions struct {
	Only       []string
	Except     []string
	Names      map[string]string
	Parameters map[string]string
	Middleware map[string][]string
	APIOnly    bool
	Shallow    bool
	Missing    gin.HandlerFunc
}

// NewResourceBuilder creates a new resource builder
func NewResourceBuilder(registrar *RouteRegistrar, name string, controller interface{}) *ResourceBuilder {
	return &ResourceBuilder{
		registrar:  registrar,
		name:       name,
		controller: controller,
		options: ResourceOptions{
			Names:      make(map[string]string),
			Parameters: make(map[string]string),
			Middleware: make(map[string][]string),
		},
	}
}

// Only limits the resource to specific actions
func (rb *ResourceBuilder) Only(actions ...string) *ResourceBuilder {
	rb.options.Only = actions
	return rb
}

// Except excludes specific actions from the resource
func (rb *ResourceBuilder) Except(actions ...string) *ResourceBuilder {
	rb.options.Except = actions
	return rb
}

// Names sets custom route names
func (rb *ResourceBuilder) Names(names map[string]string) *ResourceBuilder {
	rb.options.Names = names
	return rb
}

// Parameters sets custom parameter names
func (rb *ResourceBuilder) Parameters(parameters map[string]string) *ResourceBuilder {
	rb.options.Parameters = parameters
	return rb
}

// Middleware sets middleware for specific actions
func (rb *ResourceBuilder) Middleware(middleware map[string][]string) *ResourceBuilder {
	rb.options.Middleware = middleware
	return rb
}

// APIOnly excludes create and edit routes
func (rb *ResourceBuilder) APIOnly() *ResourceBuilder {
	rb.options.APIOnly = true
	return rb
}

// Shallow creates shallow nested routes
func (rb *ResourceBuilder) Shallow() *ResourceBuilder {
	rb.options.Shallow = true
	return rb
}

// Missing sets a handler for missing models
func (rb *ResourceBuilder) Missing(handler gin.HandlerFunc) *ResourceBuilder {
	rb.options.Missing = handler
	return rb
}

// Register registers the resource routes
func (rb *ResourceBuilder) Register() {
	var registration *router.ResourceRegistration

	// Create resource registration based on API-only flag
	if rb.options.APIOnly {
		registration = rb.registrar.router.APIResource(rb.name, rb.controller)
	} else {
		registration = rb.registrar.router.Resource(rb.name, rb.controller)
	}

	// Apply options
	if len(rb.options.Only) > 0 {
		registration.Only(rb.options.Only...)
	}
	if len(rb.options.Except) > 0 {
		registration.Except(rb.options.Except...)
	}
	if len(rb.options.Names) > 0 {
		registration.Names(rb.options.Names)
	}
	if len(rb.options.Parameters) > 0 {
		registration.Parameters(rb.options.Parameters)
	}
	if rb.options.Missing != nil {
		registration.Missing(rb.options.Missing)
	}
}
