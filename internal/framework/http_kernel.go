package framework

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// HTTPKernel handles HTTP middleware registration and management
type HTTPKernel struct {
	app                 *Application
	middlewareGroups    map[string][]gin.HandlerFunc
	routeMiddleware     map[string]gin.HandlerFunc
	globalMiddleware    []gin.HandlerFunc
	middlewarePriority  map[string]int
	middlewareAliases   map[string]string
	conditionalGroups   map[string]ConditionalGroup
	middlewareProviders []MiddlewareProvider
}

// ConditionalGroup represents a middleware group that is applied conditionally
type ConditionalGroup struct {
	Condition  func(*gin.Context) bool
	Middleware []gin.HandlerFunc
}

// MiddlewareProvider interface for registering middleware from external packages
type MiddlewareProvider interface {
	RegisterMiddleware(kernel *HTTPKernel) error
	GetMiddlewareGroups() map[string][]gin.HandlerFunc
	GetRouteMiddleware() map[string]gin.HandlerFunc
}

// MiddlewareDefinition represents a middleware definition
type MiddlewareDefinition struct {
	Name        string
	Handler     gin.HandlerFunc
	Priority    int
	Groups      []string
	Description string
	Parameters  map[string]interface{}
}

// NewHTTPKernel creates a new HTTP kernel instance
func NewHTTPKernel(app *Application) *HTTPKernel {
	kernel := &HTTPKernel{
		app:                 app,
		middlewareGroups:    make(map[string][]gin.HandlerFunc),
		routeMiddleware:     make(map[string]gin.HandlerFunc),
		globalMiddleware:    []gin.HandlerFunc{},
		middlewarePriority:  make(map[string]int),
		middlewareAliases:   make(map[string]string),
		conditionalGroups:   make(map[string]ConditionalGroup),
		middlewareProviders: []MiddlewareProvider{},
	}

	// Set default middleware priorities
	kernel.setDefaultPriorities()

	// Register default middleware groups
	kernel.registerDefaultMiddlewareGroups()

	// Register default route middleware
	kernel.registerDefaultRouteMiddleware()

	// Register default global middleware
	kernel.registerDefaultGlobalMiddleware()

	return kernel
}

// setDefaultPriorities sets default priorities for middleware ordering
func (k *HTTPKernel) setDefaultPriorities() {
	k.middlewarePriority = map[string]int{
		"cors":             100,
		"secure":           90,
		"trust.proxies":    80,
		"trim":             70,
		"convert.empty":    60,
		"api.version":      50,
		"throttle":         40,
		"auth":             30,
		"session":          25,
		"verified":         20,
		"flash":            18,
		"csrf":             15,
		"active":           10,
		"tenant.subdomain": 35,
		"tenant.domain":    35,
		"tenant.header":    35,
		"can":              5,
		"role":             5,
		"permission":       5,
	}
}

// registerDefaultGlobalMiddleware registers global middleware that applies to all routes
func (k *HTTPKernel) registerDefaultGlobalMiddleware() {
	k.globalMiddleware = []gin.HandlerFunc{
		gin.Logger(),
		gin.Recovery(),
		middleware.TrustProxies(),
		middleware.CORS(),
	}
}

// registerDefaultMiddlewareGroups registers Laravel-like middleware groups
func (k *HTTPKernel) registerDefaultMiddlewareGroups() {
	// Web middleware group - for traditional web applications
	k.middlewareGroups["web"] = []gin.HandlerFunc{
		middleware.SecureHeaders(),
		middleware.TrimStrings(),
		middleware.ConvertEmptyStringsToNull(),
		// Session middleware will be added when available
		// CSRF middleware will be added when available
	}

	// API middleware group - for API endpoints
	k.middlewareGroups["api"] = []gin.HandlerFunc{
		middleware.BasicSecureHeaders(),
		middleware.TrimStrings(),
		middleware.ConvertEmptyStringsToNull(),
		middleware.APIVersion(),
		middleware.RateLimitMiddleware(100, 60), // 100 requests per minute
	}

	// Auth middleware group - for authenticated routes
	k.middlewareGroups["auth"] = []gin.HandlerFunc{
		// Auth middleware will be added dynamically
	}

	// Guest middleware group - for unauthenticated routes
	k.middlewareGroups["guest"] = []gin.HandlerFunc{
		middleware.RedirectIfAuthenticated(),
	}

	// Admin middleware group - for admin routes
	k.middlewareGroups["admin"] = []gin.HandlerFunc{
		// Will include auth + admin role checks
	}

	// Tenant middleware group - for multi-tenant routes
	k.middlewareGroups["tenant"] = []gin.HandlerFunc{
		// Tenant resolution middleware will be added
	}

	// Verified middleware group - for email verified users
	k.middlewareGroups["verified"] = []gin.HandlerFunc{
		// Email verification middleware will be added
	}
}

// registerDefaultRouteMiddleware registers individual route middleware
func (k *HTTPKernel) registerDefaultRouteMiddleware() {
	// Security middleware
	k.routeMiddleware["cors"] = middleware.CORS()
	k.routeMiddleware["secure"] = middleware.SecureHeaders()
	k.routeMiddleware["secure.strict"] = middleware.StrictSecureHeaders()
	k.routeMiddleware["trust.proxies"] = middleware.TrustProxies()
	k.routeMiddleware["trim"] = middleware.TrimStrings()
	k.routeMiddleware["convert.empty"] = middleware.ConvertEmptyStringsToNull()

	// API middleware
	k.routeMiddleware["api.version"] = middleware.APIVersion()
	k.routeMiddleware["json.response"] = middleware.JSONResponseMiddleware()

	// Rate limiting middleware with different configurations
	k.routeMiddleware["throttle"] = middleware.RateLimitMiddleware(60, 60)        // 60 per minute
	k.routeMiddleware["throttle.api"] = middleware.RateLimitMiddleware(100, 60)   // 100 per minute for API
	k.routeMiddleware["throttle.auth"] = middleware.RateLimitMiddleware(20, 60)   // 20 per minute for auth
	k.routeMiddleware["throttle.strict"] = middleware.RateLimitMiddleware(10, 60) // 10 per minute strict

	// Cache middleware
	k.routeMiddleware["cache"] = middleware.CacheMiddleware(300)       // 5 minutes
	k.routeMiddleware["cache.long"] = middleware.CacheMiddleware(3600) // 1 hour
	k.routeMiddleware["no.cache"] = middleware.NoCacheMiddleware()

	// Request/Response transformation
	k.routeMiddleware["minify"] = middleware.MinifyResponseMiddleware()
	k.routeMiddleware["compress"] = middleware.CompressionMiddleware()

	// Logging middleware
	k.routeMiddleware["log.request"] = middleware.RequestLoggingMiddleware()
	k.routeMiddleware["log.response"] = middleware.ResponseLoggingMiddleware()

	// Validation middleware
	k.routeMiddleware["validate.json"] = middleware.ValidateJSONMiddleware()
	k.routeMiddleware["validate.content.type"] = middleware.ValidateContentTypeMiddleware()

	// Flash message middleware
	k.routeMiddleware["flash"] = middleware.FlashMiddleware()
	k.routeMiddleware["flash.web"] = middleware.FlashForWebRoutes()

	// Set up aliases
	k.middlewareAliases["auth"] = "auth"
	k.middlewareAliases["guest"] = "guest"
	k.middlewareAliases["verified"] = "verified"
	k.middlewareAliases["admin"] = "admin"
}

// RegisterMiddlewareGroup registers a new middleware group
func (k *HTTPKernel) RegisterMiddlewareGroup(name string, middleware []gin.HandlerFunc) {
	k.middlewareGroups[name] = middleware
}

// RegisterRouteMiddleware registers a new route middleware
func (k *HTTPKernel) RegisterRouteMiddleware(name string, middleware gin.HandlerFunc) {
	k.routeMiddleware[name] = middleware
}

// RegisterGlobalMiddleware registers global middleware
func (k *HTTPKernel) RegisterGlobalMiddleware(middleware gin.HandlerFunc) {
	k.globalMiddleware = append(k.globalMiddleware, middleware)
}

// RegisterMiddlewareProvider registers a middleware provider
func (k *HTTPKernel) RegisterMiddlewareProvider(provider MiddlewareProvider) error {
	k.middlewareProviders = append(k.middlewareProviders, provider)
	return provider.RegisterMiddleware(k)
}

// RegisterConditionalGroup registers a conditional middleware group
func (k *HTTPKernel) RegisterConditionalGroup(name string, condition func(*gin.Context) bool, middleware []gin.HandlerFunc) {
	k.conditionalGroups[name] = ConditionalGroup{
		Condition:  condition,
		Middleware: middleware,
	}
}

// SetMiddlewarePriority sets the priority for a middleware
func (k *HTTPKernel) SetMiddlewarePriority(name string, priority int) {
	k.middlewarePriority[name] = priority
}

// SetMiddlewareAlias sets an alias for a middleware
func (k *HTTPKernel) SetMiddlewareAlias(alias, target string) {
	k.middlewareAliases[alias] = target
}

// GetMiddlewareGroup returns middleware for a specific group
func (k *HTTPKernel) GetMiddlewareGroup(name string) []gin.HandlerFunc {
	if middleware, exists := k.middlewareGroups[name]; exists {
		return middleware
	}
	return []gin.HandlerFunc{}
}

// GetRouteMiddleware returns a specific route middleware
func (k *HTTPKernel) GetRouteMiddleware(name string) gin.HandlerFunc {
	// Check for alias first
	if alias, exists := k.middlewareAliases[name]; exists {
		name = alias
	}

	if middleware, exists := k.routeMiddleware[name]; exists {
		return middleware
	}
	return nil
}

// GetSortedMiddleware returns middleware sorted by priority
func (k *HTTPKernel) GetSortedMiddleware(middlewareNames []string) []gin.HandlerFunc {
	type middlewareWithPriority struct {
		handler  gin.HandlerFunc
		priority int
		name     string
	}

	var middlewareList []middlewareWithPriority

	for _, name := range middlewareNames {
		if handler := k.GetRouteMiddleware(name); handler != nil {
			priority := k.middlewarePriority[name]
			middlewareList = append(middlewareList, middlewareWithPriority{
				handler:  handler,
				priority: priority,
				name:     name,
			})
		}
	}

	// Sort by priority (higher priority first)
	sort.Slice(middlewareList, func(i, j int) bool {
		return middlewareList[i].priority > middlewareList[j].priority
	})

	// Extract handlers
	var handlers []gin.HandlerFunc
	for _, mw := range middlewareList {
		handlers = append(handlers, mw.handler)
	}

	return handlers
}

// ApplyMiddlewareGroup applies a middleware group to a route group
func (k *HTTPKernel) ApplyMiddlewareGroup(routeGroup *gin.RouterGroup, groupName string) {
	middlewares := k.GetMiddlewareGroup(groupName)
	for _, middleware := range middlewares {
		routeGroup.Use(middleware)
	}
}

// ApplyRouteMiddleware applies specific route middleware to a route group
func (k *HTTPKernel) ApplyRouteMiddleware(routeGroup *gin.RouterGroup, middlewareNames ...string) {
	sortedMiddleware := k.GetSortedMiddleware(middlewareNames)
	for _, middleware := range sortedMiddleware {
		routeGroup.Use(middleware)
	}
}

// ApplyConditionalGroups applies conditional middleware groups
func (k *HTTPKernel) ApplyConditionalGroups(c *gin.Context) {
	for _, group := range k.conditionalGroups {
		if group.Condition(c) {
			for _, middleware := range group.Middleware {
				middleware(c)
			}
		}
	}
}

// CreateMiddlewareChain creates a middleware chain from names
func (k *HTTPKernel) CreateMiddlewareChain(middlewareNames ...string) []gin.HandlerFunc {
	return k.GetSortedMiddleware(middlewareNames)
}

// BootMiddleware boots middleware with dependencies from the container
func (k *HTTPKernel) BootMiddleware() error {
	// Register auth middleware when OAuth service is available
	if oauthService, err := k.app.Make("oauth.service"); err == nil {
		if oauth, ok := oauthService.(oauth.OAuthServiceInterface); ok {
			k.routeMiddleware["auth"] = middleware.AuthMiddleware(oauth)
			k.routeMiddleware["auth.optional"] = middleware.OptionalAuthMiddleware(oauth)
			k.routeMiddleware["guest"] = middleware.RedirectIfAuthenticated()

			// Add auth middleware to auth group
			k.middlewareGroups["auth"] = append(k.middlewareGroups["auth"],
				middleware.AuthMiddleware(oauth))

			// Email verification middleware (using OAuth auth middleware)
			k.routeMiddleware["verified"] = middleware.OAuthAuthMiddleware(oauth, true, false)
			k.middlewareGroups["verified"] = append(k.middlewareGroups["verified"],
				middleware.OAuthAuthMiddleware(oauth, true, false))

			// Active user middleware (using OAuth auth middleware)
			k.routeMiddleware["active"] = middleware.OAuthAuthMiddleware(oauth, false, true)

			// Permission-based middleware
			k.routeMiddleware["can"] = middleware.PermissionMiddleware("")
			k.routeMiddleware["role"] = middleware.RoleMiddleware("")
			k.routeMiddleware["permission"] = middleware.PermissionMiddleware("")

			// Admin middleware group
			k.middlewareGroups["admin"] = append(k.middlewareGroups["admin"],
				middleware.OAuthAuthMiddleware(oauth, true, true),
				middleware.RoleMiddleware("admin"))
		}
	}

	// Register tenant middleware when tenant service is available
	if tenantService, err := k.app.Make("tenant.service"); err == nil {
		if loggerService, err := k.app.Make("internal.logger"); err == nil {
			tenantServiceImpl, ok := tenantService.(services.TenantServiceInterface)
			if !ok {
				return fmt.Errorf("tenant service does not implement TenantServiceInterface")
			}

			loggerImpl, ok := loggerService.(logger.Logger)
			if !ok {
				return fmt.Errorf("logger does not implement Logger interface")
			}

			// Create tenant middleware
			tenantMiddleware := middleware.NewTenantMiddleware(tenantServiceImpl, loggerImpl)

			// Register tenant middleware
			k.routeMiddleware["tenant.subdomain"] = tenantMiddleware.ResolveTenantBySubdomain()
			k.routeMiddleware["tenant.domain"] = tenantMiddleware.ResolveTenantByDomain()
			k.routeMiddleware["tenant.header"] = tenantMiddleware.ResolveTenantByHeader()
			k.routeMiddleware["tenant.access"] = tenantMiddleware.RequireTenantAccess()
			k.routeMiddleware["tenant.owner"] = tenantMiddleware.RequireTenantOwner()
			k.routeMiddleware["tenant.admin"] = tenantMiddleware.RequireTenantAdmin()
			k.routeMiddleware["tenant.member"] = tenantMiddleware.RequireTenantMember()

			// Add to tenant group
			k.middlewareGroups["tenant"] = append(k.middlewareGroups["tenant"],
				tenantMiddleware.ResolveTenantBySubdomain())

			// Add tenant middleware to global middleware for tenant-aware applications
			// Uncomment one of the following lines to enable tenant resolution for all routes
			// k.globalMiddleware = append(k.globalMiddleware, tenantMiddleware.ResolveTenantByHeader())
			// k.globalMiddleware = append(k.globalMiddleware, tenantMiddleware.ResolveTenantBySubdomain())
			// k.globalMiddleware = append(k.globalMiddleware, tenantMiddleware.ResolveTenantByDomain())

			// For multi-tenant applications, you may also want to add tenant access middleware to protected routes
			// Example: k.middlewareGroups["auth"] = append(k.middlewareGroups["auth"], tenantMiddleware.RequireTenantAccess())
		}
	}

	// Boot middleware providers
	for _, provider := range k.middlewareProviders {
		if err := provider.RegisterMiddleware(k); err != nil {
			return fmt.Errorf("failed to register middleware provider: %w", err)
		}

		// Merge provider middleware groups
		for name, middleware := range provider.GetMiddlewareGroups() {
			k.middlewareGroups[name] = append(k.middlewareGroups[name], middleware...)
		}

		// Merge provider route middleware
		for name, middleware := range provider.GetRouteMiddleware() {
			k.routeMiddleware[name] = middleware
		}
	}

	return nil
}

// GetGlobalMiddleware returns global middleware that should be applied to all routes
func (k *HTTPKernel) GetGlobalMiddleware() []gin.HandlerFunc {
	return k.globalMiddleware
}

// GetMiddlewareGroupNames returns all registered middleware group names
func (k *HTTPKernel) GetMiddlewareGroupNames() []string {
	names := make([]string, 0, len(k.middlewareGroups))
	for name := range k.middlewareGroups {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// GetRouteMiddlewareNames returns all registered route middleware names
func (k *HTTPKernel) GetRouteMiddlewareNames() []string {
	names := make([]string, 0, len(k.routeMiddleware))
	for name := range k.routeMiddleware {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// GetMiddlewareInfo returns detailed information about middleware
func (k *HTTPKernel) GetMiddlewareInfo() map[string]MiddlewareInfo {
	info := make(map[string]MiddlewareInfo)

	// Route middleware info
	for name, handler := range k.routeMiddleware {
		info[name] = MiddlewareInfo{
			Name:        name,
			Type:        "route",
			Priority:    k.middlewarePriority[name],
			HandlerType: reflect.TypeOf(handler).String(),
			Groups:      k.getMiddlewareGroups(name),
		}
	}

	// Group middleware info
	for groupName, handlers := range k.middlewareGroups {
		info[groupName] = MiddlewareInfo{
			Name:         groupName,
			Type:         "group",
			HandlerCount: len(handlers),
			HandlerType:  "group",
		}
	}

	return info
}

// MiddlewareInfo represents information about middleware
type MiddlewareInfo struct {
	Name         string   `json:"name"`
	Type         string   `json:"type"` // "route" or "group"
	Priority     int      `json:"priority"`
	HandlerType  string   `json:"handler_type"`
	HandlerCount int      `json:"handler_count"`
	Groups       []string `json:"groups"`
}

// getMiddlewareGroups returns the groups that contain a specific middleware
func (k *HTTPKernel) getMiddlewareGroups(middlewareName string) []string {
	var groups []string
	targetHandler := k.routeMiddleware[middlewareName]
	if targetHandler == nil {
		return groups
	}

	for groupName, handlers := range k.middlewareGroups {
		for _, handler := range handlers {
			// This is a simplified comparison - in practice, you might need more sophisticated matching
			if reflect.ValueOf(handler).Pointer() == reflect.ValueOf(targetHandler).Pointer() {
				groups = append(groups, groupName)
				break
			}
		}
	}

	return groups
}

// HasMiddleware checks if a middleware is registered
func (k *HTTPKernel) HasMiddleware(name string) bool {
	_, exists := k.routeMiddleware[name]
	return exists
}

// HasMiddlewareGroup checks if a middleware group is registered
func (k *HTTPKernel) HasMiddlewareGroup(name string) bool {
	_, exists := k.middlewareGroups[name]
	return exists
}

// RemoveMiddleware removes a middleware
func (k *HTTPKernel) RemoveMiddleware(name string) {
	delete(k.routeMiddleware, name)
	delete(k.middlewarePriority, name)
}

// RemoveMiddlewareGroup removes a middleware group
func (k *HTTPKernel) RemoveMiddlewareGroup(name string) {
	delete(k.middlewareGroups, name)
}

// ExtendMiddlewareGroup adds middleware to an existing group
func (k *HTTPKernel) ExtendMiddlewareGroup(groupName string, middleware ...gin.HandlerFunc) {
	if _, exists := k.middlewareGroups[groupName]; !exists {
		k.middlewareGroups[groupName] = []gin.HandlerFunc{}
	}
	k.middlewareGroups[groupName] = append(k.middlewareGroups[groupName], middleware...)
}

// PrependToMiddlewareGroup prepends middleware to an existing group
func (k *HTTPKernel) PrependToMiddlewareGroup(groupName string, middleware ...gin.HandlerFunc) {
	if _, exists := k.middlewareGroups[groupName]; !exists {
		k.middlewareGroups[groupName] = []gin.HandlerFunc{}
	}
	k.middlewareGroups[groupName] = append(middleware, k.middlewareGroups[groupName]...)
}

// ReplaceMiddleware replaces an existing middleware
func (k *HTTPKernel) ReplaceMiddleware(name string, middleware gin.HandlerFunc) {
	k.routeMiddleware[name] = middleware
}

// CloneMiddlewareGroup creates a copy of a middleware group
func (k *HTTPKernel) CloneMiddlewareGroup(sourceName, targetName string) error {
	source, exists := k.middlewareGroups[sourceName]
	if !exists {
		return fmt.Errorf("middleware group %s does not exist", sourceName)
	}

	// Create a copy of the middleware slice
	clone := make([]gin.HandlerFunc, len(source))
	copy(clone, source)
	k.middlewareGroups[targetName] = clone

	return nil
}

// GetMiddlewareChain returns the complete middleware chain for given names
func (k *HTTPKernel) GetMiddlewareChain(middlewareNames ...string) []gin.HandlerFunc {
	var chain []gin.HandlerFunc

	// Add global middleware first
	chain = append(chain, k.globalMiddleware...)

	// Add sorted middleware
	sortedMiddleware := k.GetSortedMiddleware(middlewareNames)
	chain = append(chain, sortedMiddleware...)

	return chain
}

// CreateParameterizedMiddleware creates middleware with parameters
func (k *HTTPKernel) CreateParameterizedMiddleware(name string, parameters ...interface{}) gin.HandlerFunc {
	switch name {
	case "throttle":
		if len(parameters) >= 2 {
			if requests, ok := parameters[0].(int); ok {
				if minutes, ok := parameters[1].(int); ok {
					return middleware.RateLimitMiddleware(float64(requests), minutes)
				}
			}
		}
		return middleware.RateLimitMiddleware(60.0, 60) // Default

	case "cache":
		if len(parameters) >= 1 {
			if ttl, ok := parameters[0].(int); ok {
				return middleware.CacheMiddleware(ttl)
			}
		}
		return middleware.CacheMiddleware(300) // Default 5 minutes

	case "role":
		if len(parameters) >= 1 {
			if role, ok := parameters[0].(string); ok {
				return middleware.RoleMiddleware(role)
			}
		}
		return middleware.RoleMiddleware("user") // Default

	case "permission":
		if len(parameters) >= 1 {
			if permission, ok := parameters[0].(string); ok {
				return middleware.PermissionMiddleware(permission)
			}
		}
		return middleware.PermissionMiddleware("") // Default

	default:
		return k.GetRouteMiddleware(name)
	}
}

// ParseMiddlewareString parses middleware string with parameters
func (k *HTTPKernel) ParseMiddlewareString(middlewareStr string) gin.HandlerFunc {
	parts := strings.Split(middlewareStr, ":")
	name := parts[0]

	if len(parts) == 1 {
		return k.GetRouteMiddleware(name)
	}

	// Parse parameters
	var parameters []interface{}
	paramStr := strings.Join(parts[1:], ":")
	paramParts := strings.Split(paramStr, ",")

	for _, param := range paramParts {
		param = strings.TrimSpace(param)
		// Try to parse as int first, then as string
		if intVal := parseInt(param); intVal != nil {
			parameters = append(parameters, *intVal)
		} else {
			parameters = append(parameters, param)
		}
	}

	return k.CreateParameterizedMiddleware(name, parameters...)
}

// parseInt attempts to parse a string as an integer
func parseInt(s string) *int {
	var val int
	if n, err := fmt.Sscanf(s, "%d", &val); n == 1 && err == nil {
		return &val
	}
	return nil
}
