package framework

import (
	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
)

// HTTPKernel handles HTTP middleware registration and management
type HTTPKernel struct {
	app              *Application
	middlewareGroups map[string][]gin.HandlerFunc
	routeMiddleware  map[string]gin.HandlerFunc
}

// NewHTTPKernel creates a new HTTP kernel instance
func NewHTTPKernel(app *Application) *HTTPKernel {
	kernel := &HTTPKernel{
		app:              app,
		middlewareGroups: make(map[string][]gin.HandlerFunc),
		routeMiddleware:  make(map[string]gin.HandlerFunc),
	}

	// Register default middleware groups
	kernel.registerDefaultMiddlewareGroups()

	// Register default route middleware
	kernel.registerDefaultRouteMiddleware()

	return kernel
}

// registerDefaultMiddlewareGroups registers Laravel-like middleware groups
func (k *HTTPKernel) registerDefaultMiddlewareGroups() {
	// Web middleware group
	k.middlewareGroups["web"] = []gin.HandlerFunc{
		// Security headers
		middleware.SecureHeaders(),
		// Trust proxies for proper IP detection
		middleware.TrustProxies(),
		// Trim whitespace from request data
		middleware.TrimStrings(),
		// Add CORS middleware
		middleware.CORS(),
		// Add session middleware (when implemented)
		// middleware.StartSession(),
		// Add CSRF middleware (when implemented)
		// middleware.VerifyCsrfToken(),
	}

	// API middleware group
	k.middlewareGroups["api"] = []gin.HandlerFunc{
		// Security headers (basic for API)
		middleware.BasicSecureHeaders(),
		// Trust proxies for proper IP detection
		middleware.TrustProxies(),
		// Trim whitespace from request data
		middleware.TrimStrings(),
		// API versioning
		middleware.APIVersion(),
		// Add CORS middleware
		middleware.CORS(),
		// Add rate limiting
		middleware.RateLimitMiddleware(100, 60), // 100 requests per minute
		// Add JSON response middleware
		gin.Logger(),
		gin.Recovery(),
	}

	// Auth middleware group
	k.middlewareGroups["auth"] = []gin.HandlerFunc{
		// This will be added dynamically when OAuth service is available
	}
}

// registerDefaultRouteMiddleware registers individual route middleware
func (k *HTTPKernel) registerDefaultRouteMiddleware() {
	// Basic middleware
	k.routeMiddleware["cors"] = middleware.CORS()
	k.routeMiddleware["secure"] = middleware.SecureHeaders()
	k.routeMiddleware["secure.strict"] = middleware.StrictSecureHeaders()
	k.routeMiddleware["trust.proxies"] = middleware.TrustProxies()
	k.routeMiddleware["trim"] = middleware.TrimStrings()
	k.routeMiddleware["convert.empty"] = middleware.ConvertEmptyStringsToNull()

	// API middleware
	k.routeMiddleware["api.version"] = middleware.APIVersion()

	// Rate limiting middleware
	k.routeMiddleware["throttle"] = middleware.RateLimitMiddleware(60, 60)
	k.routeMiddleware["throttle.api"] = middleware.RateLimitMiddleware(100, 60)
	k.routeMiddleware["throttle.auth"] = middleware.RateLimitMiddleware(20, 60)

	// These will be registered when services are available
	// k.routeMiddleware["auth"] = middleware.AuthMiddleware(oauthService)
	// k.routeMiddleware["auth.optional"] = middleware.OptionalAuthMiddleware(oauthService)
	// k.routeMiddleware["verified"] = middleware.RequireEmailVerification()
	// k.routeMiddleware["active"] = middleware.RequireActiveUser()
}

// RegisterMiddlewareGroup registers a new middleware group
func (k *HTTPKernel) RegisterMiddlewareGroup(name string, middleware []gin.HandlerFunc) {
	k.middlewareGroups[name] = middleware
}

// RegisterRouteMiddleware registers a new route middleware
func (k *HTTPKernel) RegisterRouteMiddleware(name string, middleware gin.HandlerFunc) {
	k.routeMiddleware[name] = middleware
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
	if middleware, exists := k.routeMiddleware[name]; exists {
		return middleware
	}
	return nil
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
	for _, name := range middlewareNames {
		if middleware := k.GetRouteMiddleware(name); middleware != nil {
			routeGroup.Use(middleware)
		}
	}
}

// BootMiddleware boots middleware with dependencies from the container
func (k *HTTPKernel) BootMiddleware() error {
	// Register auth middleware when OAuth service is available
	if oauthService, err := k.app.Make("oauth.service"); err == nil {
		if oauth, ok := oauthService.(oauth.OAuthServiceInterface); ok {
			k.routeMiddleware["auth"] = middleware.AuthMiddleware(oauth)
			k.routeMiddleware["auth.optional"] = middleware.OptionalAuthMiddleware(oauth)
			k.routeMiddleware["verified"] = middleware.RequireEmailVerification()
			k.routeMiddleware["active"] = middleware.RequireActiveUser()

			// Add auth middleware to auth group
			k.middlewareGroups["auth"] = append(k.middlewareGroups["auth"],
				middleware.AuthMiddleware(oauth))
		}
	}

	// Register tenant middleware when tenant service is available
	if tenantService, err := k.app.Make("tenant.service"); err == nil {
		if logger, err := k.app.Make("internal.logger"); err == nil {
			// TODO: Implement tenant middleware registration when proper type assertions are available
			// This requires importing the correct types and implementing the middleware registration
			_ = tenantService // Suppress unused variable warning
			_ = logger        // Suppress unused variable warning

			// tenantMiddleware := middleware.NewTenantMiddleware(tenantService, logger)
			// k.routeMiddleware["tenant.subdomain"] = tenantMiddleware.ResolveTenantBySubdomain()
			// k.routeMiddleware["tenant.domain"] = tenantMiddleware.ResolveTenantByDomain()
			// k.routeMiddleware["tenant.header"] = tenantMiddleware.ResolveTenantByHeader()
		}
	}

	return nil
}

// GetGlobalMiddleware returns global middleware that should be applied to all routes
func (k *HTTPKernel) GetGlobalMiddleware() []gin.HandlerFunc {
	return []gin.HandlerFunc{
		gin.Logger(),
		gin.Recovery(),
		middleware.CORS(),
	}
}

// GetMiddlewareGroupNames returns all registered middleware group names
func (k *HTTPKernel) GetMiddlewareGroupNames() []string {
	names := make([]string, 0, len(k.middlewareGroups))
	for name := range k.middlewareGroups {
		names = append(names, name)
	}
	return names
}

// GetRouteMiddlewareNames returns all registered route middleware names
func (k *HTTPKernel) GetRouteMiddlewareNames() []string {
	names := make([]string, 0, len(k.routeMiddleware))
	for name := range k.routeMiddleware {
		names = append(names, name)
	}
	return names
}
