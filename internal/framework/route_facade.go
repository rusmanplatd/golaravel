package framework

import (
	"github.com/gin-gonic/gin"
)

// RouteFacade provides Laravel-style static access to routing functionality
type RouteFacade struct {
	registrar *RouteRegistrar
}

var (
	// Route is the global route facade instance
	Route *RouteFacade
)

// InitializeRouteFacade initializes the global Route facade
func InitializeRouteFacade(registrar *RouteRegistrar) {
	Route = &RouteFacade{
		registrar: registrar,
	}
}

// Group creates a new route group with Laravel-style syntax
func (rf *RouteFacade) Group(callback func(*RouteGroup)) *RouteRegistrar {
	return rf.registrar.Group(callback)
}

// Prefix sets the route prefix
func (rf *RouteFacade) Prefix(prefix string) *RouteRegistrar {
	return rf.registrar.Prefix(prefix)
}

// Namespace sets the controller namespace
func (rf *RouteFacade) Namespace(namespace string) *RouteRegistrar {
	return rf.registrar.Namespace(namespace)
}

// Middleware sets route middleware
func (rf *RouteFacade) Middleware(middleware ...string) *RouteRegistrar {
	return rf.registrar.Middleware(middleware...)
}

// Name sets the route name prefix
func (rf *RouteFacade) Name(name string) *RouteRegistrar {
	return rf.registrar.Name(name)
}

// As is an alias for Name
func (rf *RouteFacade) As(name string) *RouteRegistrar {
	return rf.registrar.As(name)
}

// Domain sets the domain constraint
func (rf *RouteFacade) Domain(domain string) *RouteRegistrar {
	return rf.registrar.Domain(domain)
}

// Subdomain sets the subdomain constraint
func (rf *RouteFacade) Subdomain(subdomain string) *RouteRegistrar {
	return rf.registrar.Subdomain(subdomain)
}

// Scheme sets the scheme constraint
func (rf *RouteFacade) Scheme(scheme string) *RouteRegistrar {
	return rf.registrar.Scheme(scheme)
}

// Where sets parameter constraints
func (rf *RouteFacade) Where(constraints map[string]string) *RouteRegistrar {
	return rf.registrar.Where(constraints)
}

// WhereNumber constrains a parameter to be numeric
func (rf *RouteFacade) WhereNumber(param string) *RouteRegistrar {
	return rf.registrar.WhereNumber(param)
}

// WhereAlpha constrains a parameter to be alphabetic
func (rf *RouteFacade) WhereAlpha(param string) *RouteRegistrar {
	return rf.registrar.WhereAlpha(param)
}

// WhereAlphaNumeric constrains a parameter to be alphanumeric
func (rf *RouteFacade) WhereAlphaNumeric(param string) *RouteRegistrar {
	return rf.registrar.WhereAlphaNumeric(param)
}

// WhereUuid constrains a parameter to be a UUID
func (rf *RouteFacade) WhereUuid(param string) *RouteRegistrar {
	return rf.registrar.WhereUuid(param)
}

// WhereUlid constrains a parameter to be a ULID
func (rf *RouteFacade) WhereUlid(param string) *RouteRegistrar {
	return rf.registrar.WhereUlid(param)
}

// Defaults sets default parameter values
func (rf *RouteFacade) Defaults(defaults map[string]interface{}) *RouteRegistrar {
	return rf.registrar.Defaults(defaults)
}

// Controller sets the controller namespace
func (rf *RouteFacade) Controller(controller string) *RouteRegistrar {
	return rf.registrar.Controller(controller)
}

// Only limits routes to specific actions
func (rf *RouteFacade) Only(actions ...string) *RouteRegistrar {
	return rf.registrar.Only(actions...)
}

// Except excludes specific actions
func (rf *RouteFacade) Except(actions ...string) *RouteRegistrar {
	return rf.registrar.Except(actions...)
}

// HTTP method route definitions

// GET registers a GET route
func (rf *RouteFacade) GET(uri string, action interface{}) *RouteBuilder {
	return rf.registrar.GET(uri, action)
}

// POST registers a POST route
func (rf *RouteFacade) POST(uri string, action interface{}) *RouteBuilder {
	return rf.registrar.POST(uri, action)
}

// PUT registers a PUT route
func (rf *RouteFacade) PUT(uri string, action interface{}) *RouteBuilder {
	return rf.registrar.PUT(uri, action)
}

// PATCH registers a PATCH route
func (rf *RouteFacade) PATCH(uri string, action interface{}) *RouteBuilder {
	return rf.registrar.PATCH(uri, action)
}

// DELETE registers a DELETE route
func (rf *RouteFacade) DELETE(uri string, action interface{}) *RouteBuilder {
	return rf.registrar.DELETE(uri, action)
}

// OPTIONS registers an OPTIONS route
func (rf *RouteFacade) OPTIONS(uri string, action interface{}) *RouteBuilder {
	return rf.registrar.OPTIONS(uri, action)
}

// HEAD registers a HEAD route
func (rf *RouteFacade) HEAD(uri string, action interface{}) *RouteBuilder {
	return rf.registrar.HEAD(uri, action)
}

// Any registers a route for all HTTP methods
func (rf *RouteFacade) Any(uri string, action interface{}) []*RouteBuilder {
	return rf.registrar.Any(uri, action)
}

// Match registers a route for specific HTTP methods
func (rf *RouteFacade) Match(methods []string, uri string, action interface{}) []*RouteBuilder {
	return rf.registrar.Match(methods, uri, action)
}

// Resource creates RESTful resource routes
func (rf *RouteFacade) Resource(name string, controller interface{}) *ResourceBuilder {
	return rf.registrar.Resource(name, controller)
}

// ApiResource creates API resource routes (excludes create/edit forms)
func (rf *RouteFacade) ApiResource(name string, controller interface{}) *ResourceBuilder {
	return rf.registrar.ApiResource(name, controller)
}

// Redirect creates a redirect route
func (rf *RouteFacade) Redirect(from, to string, status ...int) *RouteBuilder {
	return rf.registrar.Redirect(from, to, status...)
}

// PermanentRedirect creates a permanent redirect route
func (rf *RouteFacade) PermanentRedirect(from, to string) *RouteBuilder {
	return rf.registrar.PermanentRedirect(from, to)
}

// View creates a view route
func (rf *RouteFacade) View(uri, view string, data ...gin.H) *RouteBuilder {
	return rf.registrar.View(uri, view, data...)
}

// Fallback creates a fallback route
func (rf *RouteFacade) Fallback(action interface{}) *RouteBuilder {
	return rf.registrar.Fallback(action)
}

// Global helper functions for Laravel-style route registration

// RouteGroupFunc creates a new route group with Laravel-style syntax
func RouteGroupFunc(callback func(*RouteGroup)) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Group(callback)
}

// RoutePrefix sets the route prefix
func RoutePrefix(prefix string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Prefix(prefix)
}

// RouteNamespace sets the controller namespace
func RouteNamespace(namespace string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Namespace(namespace)
}

// RouteMiddleware sets route middleware
func RouteMiddleware(middleware ...string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Middleware(middleware...)
}

// RouteName sets the route name prefix
func RouteName(name string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Name(name)
}

// RouteAs is an alias for RouteName
func RouteAs(name string) *RouteRegistrar {
	return RouteName(name)
}

// RouteDomain sets the domain constraint
func RouteDomain(domain string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Domain(domain)
}

// RouteSubdomain sets the subdomain constraint
func RouteSubdomain(subdomain string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Subdomain(subdomain)
}

// RouteScheme sets the scheme constraint
func RouteScheme(scheme string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Scheme(scheme)
}

// RouteWhere sets parameter constraints
func RouteWhere(constraints map[string]string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Where(constraints)
}

// RouteWhereNumber constrains a parameter to be numeric
func RouteWhereNumber(param string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.WhereNumber(param)
}

// RouteWhereAlpha constrains a parameter to be alphabetic
func RouteWhereAlpha(param string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.WhereAlpha(param)
}

// RouteWhereAlphaNumeric constrains a parameter to be alphanumeric
func RouteWhereAlphaNumeric(param string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.WhereAlphaNumeric(param)
}

// RouteWhereUuid constrains a parameter to be a UUID
func RouteWhereUuid(param string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.WhereUuid(param)
}

// RouteWhereUlid constrains a parameter to be a ULID
func RouteWhereUlid(param string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.WhereUlid(param)
}

// RouteDefaults sets default parameter values
func RouteDefaults(defaults map[string]interface{}) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Defaults(defaults)
}

// RouteController sets the controller namespace
func RouteController(controller string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Controller(controller)
}

// RouteOnly limits routes to specific actions
func RouteOnly(actions ...string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Only(actions...)
}

// RouteExcept excludes specific actions
func RouteExcept(actions ...string) *RouteRegistrar {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Except(actions...)
}

// HTTP method route definitions

// RouteGET registers a GET route
func RouteGET(uri string, action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.GET(uri, action)
}

// RoutePOST registers a POST route
func RoutePOST(uri string, action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.POST(uri, action)
}

// RoutePUT registers a PUT route
func RoutePUT(uri string, action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.PUT(uri, action)
}

// RoutePATCH registers a PATCH route
func RoutePATCH(uri string, action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.PATCH(uri, action)
}

// RouteDELETE registers a DELETE route
func RouteDELETE(uri string, action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.DELETE(uri, action)
}

// RouteOPTIONS registers an OPTIONS route
func RouteOPTIONS(uri string, action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.OPTIONS(uri, action)
}

// RouteHEAD registers a HEAD route
func RouteHEAD(uri string, action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.HEAD(uri, action)
}

// RouteAny registers a route for all HTTP methods
func RouteAny(uri string, action interface{}) []*RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Any(uri, action)
}

// RouteMatch registers a route for specific HTTP methods
func RouteMatch(methods []string, uri string, action interface{}) []*RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Match(methods, uri, action)
}

// RouteResource creates RESTful resource routes
func RouteResource(name string, controller interface{}) *ResourceBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Resource(name, controller)
}

// RouteApiResource creates API resource routes (excludes create/edit forms)
func RouteApiResource(name string, controller interface{}) *ResourceBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.ApiResource(name, controller)
}

// RouteRedirect creates a redirect route
func RouteRedirect(from, to string, status ...int) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Redirect(from, to, status...)
}

// RoutePermanentRedirect creates a permanent redirect route
func RoutePermanentRedirect(from, to string) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.PermanentRedirect(from, to)
}

// RouteView creates a view route
func RouteView(uri, view string, data ...gin.H) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.View(uri, view, data...)
}

// RouteFallback creates a fallback route
func RouteFallback(action interface{}) *RouteBuilder {
	if Route == nil {
		panic("Route facade not initialized. Call InitializeRouteFacade first.")
	}
	return Route.Fallback(action)
}
