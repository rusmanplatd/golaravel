package middleware

import (
	"fmt"
	"sort"
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// MiddlewarePriority represents middleware priority levels
type MiddlewarePriority int

const (
	// Core middleware priorities (highest to lowest)
	PriorityTrustProxies  MiddlewarePriority = 1000
	PrioritySecureHeaders MiddlewarePriority = 900
	PriorityTrimStrings   MiddlewarePriority = 800
	PriorityCORS          MiddlewarePriority = 700
	PrioritySession       MiddlewarePriority = 600
	PriorityCSRF          MiddlewarePriority = 500
	PriorityAuth          MiddlewarePriority = 400
	PriorityRateLimit     MiddlewarePriority = 300
	PriorityLocalization  MiddlewarePriority = 200
	PriorityTenant        MiddlewarePriority = 100
	PriorityCustom        MiddlewarePriority = 0
)

// MiddlewareDefinition represents a middleware with its configuration
type MiddlewareDefinition struct {
	Name      string
	Handler   gin.HandlerFunc
	Priority  MiddlewarePriority
	Condition MiddlewareCondition
	Groups    []string
	Routes    []string
	Except    []string
	Metadata  map[string]interface{}
	Enabled   bool
}

// MiddlewareCondition represents a condition for applying middleware
type MiddlewareCondition interface {
	ShouldApply(c *gin.Context) bool
}

// ConditionFunc is a function that implements MiddlewareCondition
type ConditionFunc func(c *gin.Context) bool

func (f ConditionFunc) ShouldApply(c *gin.Context) bool {
	return f(c)
}

// MiddlewareManager manages middleware with priorities and conditions
type MiddlewareManager struct {
	middleware   []*MiddlewareDefinition
	groups       map[string][]*MiddlewareDefinition
	mu           sync.RWMutex
	logger       logger.Logger
	globalConfig MiddlewareConfig
}

// MiddlewareConfig represents global middleware configuration
type MiddlewareConfig struct {
	EnablePriority     bool               `json:"enable_priority"`
	EnableConditional  bool               `json:"enable_conditional"`
	EnableGrouping     bool               `json:"enable_grouping"`
	EnableMetrics      bool               `json:"enable_metrics"`
	DefaultPriority    MiddlewarePriority `json:"default_priority"`
	MaxMiddlewareCount int                `json:"max_middleware_count"`
}

// MiddlewareBuilder helps build middleware definitions fluently
type MiddlewareBuilder struct {
	definition *MiddlewareDefinition
	manager    *MiddlewareManager
}

// NewMiddlewareManager creates a new middleware manager
func NewMiddlewareManager(logger logger.Logger, config MiddlewareConfig) *MiddlewareManager {
	return &MiddlewareManager{
		middleware:   make([]*MiddlewareDefinition, 0),
		groups:       make(map[string][]*MiddlewareDefinition),
		logger:       logger,
		globalConfig: config,
	}
}

// Register registers a middleware with the manager
func (mm *MiddlewareManager) Register(definition *MiddlewareDefinition) error {
	mm.mu.Lock()
	defer mm.mu.Unlock()

	if mm.globalConfig.MaxMiddlewareCount > 0 && len(mm.middleware) >= mm.globalConfig.MaxMiddlewareCount {
		return fmt.Errorf("maximum middleware count exceeded: %d", mm.globalConfig.MaxMiddlewareCount)
	}

	// Check for duplicate names
	for _, existing := range mm.middleware {
		if existing.Name == definition.Name {
			return fmt.Errorf("middleware with name '%s' already exists", definition.Name)
		}
	}

	// Set default priority if not specified
	if definition.Priority == 0 {
		definition.Priority = mm.globalConfig.DefaultPriority
	}

	// Add to global middleware list
	mm.middleware = append(mm.middleware, definition)

	// Add to groups
	if mm.globalConfig.EnableGrouping {
		for _, group := range definition.Groups {
			if mm.groups[group] == nil {
				mm.groups[group] = make([]*MiddlewareDefinition, 0)
			}
			mm.groups[group] = append(mm.groups[group], definition)
		}
	}

	mm.logger.Debug("Middleware registered",
		logger.String("name", definition.Name),
		logger.Int("priority", int(definition.Priority)),
		logger.Any("groups", definition.Groups))

	return nil
}

// GetMiddleware returns all middleware sorted by priority
func (mm *MiddlewareManager) GetMiddleware() []*MiddlewareDefinition {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	// Create a copy to avoid race conditions
	middleware := make([]*MiddlewareDefinition, len(mm.middleware))
	copy(middleware, mm.middleware)

	// Sort by priority (highest first)
	if mm.globalConfig.EnablePriority {
		sort.Slice(middleware, func(i, j int) bool {
			return middleware[i].Priority > middleware[j].Priority
		})
	}

	return middleware
}

// GetMiddlewareForGroup returns middleware for a specific group
func (mm *MiddlewareManager) GetMiddlewareForGroup(group string) []*MiddlewareDefinition {
	mm.mu.RLock()
	defer mm.mu.RUnlock()

	if !mm.globalConfig.EnableGrouping {
		return nil
	}

	groupMiddleware := mm.groups[group]
	if groupMiddleware == nil {
		return nil
	}

	// Create a copy and sort by priority
	middleware := make([]*MiddlewareDefinition, len(groupMiddleware))
	copy(middleware, groupMiddleware)

	if mm.globalConfig.EnablePriority {
		sort.Slice(middleware, func(i, j int) bool {
			return middleware[i].Priority > middleware[j].Priority
		})
	}

	return middleware
}

// ApplyMiddleware applies middleware to a gin engine
func (mm *MiddlewareManager) ApplyMiddleware(engine *gin.Engine) {
	middleware := mm.GetMiddleware()

	for _, mw := range middleware {
		if !mw.Enabled {
			continue
		}

		if mm.globalConfig.EnableConditional && mw.Condition != nil {
			// Apply conditional middleware
			engine.Use(mm.createConditionalMiddleware(mw))
		} else {
			// Apply regular middleware
			engine.Use(mw.Handler)
		}

		mm.logger.Debug("Applied middleware",
			logger.String("name", mw.Name),
			logger.Int("priority", int(mw.Priority)))
	}
}

// ApplyGroupMiddleware applies middleware for a specific group
func (mm *MiddlewareManager) ApplyGroupMiddleware(group *gin.RouterGroup, groupName string) {
	middleware := mm.GetMiddlewareForGroup(groupName)

	for _, mw := range middleware {
		if !mw.Enabled {
			continue
		}

		if mm.globalConfig.EnableConditional && mw.Condition != nil {
			// Apply conditional middleware
			group.Use(mm.createConditionalMiddleware(mw))
		} else {
			// Apply regular middleware
			group.Use(mw.Handler)
		}

		mm.logger.Debug("Applied group middleware",
			logger.String("name", mw.Name),
			logger.String("group", groupName),
			logger.Int("priority", int(mw.Priority)))
	}
}

// createConditionalMiddleware creates a conditional middleware wrapper
func (mm *MiddlewareManager) createConditionalMiddleware(mw *MiddlewareDefinition) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Check if middleware should be applied
		if mw.Condition.ShouldApply(c) {
			// Check route exclusions
			if mm.isRouteExcluded(c, mw.Except) {
				c.Next()
				return
			}

			// Check route inclusions
			if len(mw.Routes) > 0 && !mm.isRouteIncluded(c, mw.Routes) {
				c.Next()
				return
			}

			// Apply the middleware
			mw.Handler(c)
		} else {
			// Skip the middleware
			c.Next()
		}
	}
}

// isRouteExcluded checks if the current route is excluded
func (mm *MiddlewareManager) isRouteExcluded(c *gin.Context, except []string) bool {
	currentRoute := c.Request.URL.Path

	for _, pattern := range except {
		if mm.matchRoute(currentRoute, pattern) {
			return true
		}
	}

	return false
}

// isRouteIncluded checks if the current route is included
func (mm *MiddlewareManager) isRouteIncluded(c *gin.Context, routes []string) bool {
	currentRoute := c.Request.URL.Path

	for _, pattern := range routes {
		if mm.matchRoute(currentRoute, pattern) {
			return true
		}
	}

	return false
}

// matchRoute matches a route against a pattern (simple wildcard matching)
func (mm *MiddlewareManager) matchRoute(route, pattern string) bool {
	// Simple wildcard matching
	if pattern == "*" {
		return true
	}

	// Exact match
	if route == pattern {
		return true
	}

	// Prefix match with wildcard
	if len(pattern) > 0 && pattern[len(pattern)-1] == '*' {
		prefix := pattern[:len(pattern)-1]
		return len(route) >= len(prefix) && route[:len(prefix)] == prefix
	}

	return false
}

// NewMiddlewareBuilder creates a new middleware builder
func (mm *MiddlewareManager) NewMiddlewareBuilder(name string, handler gin.HandlerFunc) *MiddlewareBuilder {
	return &MiddlewareBuilder{
		definition: &MiddlewareDefinition{
			Name:     name,
			Handler:  handler,
			Priority: mm.globalConfig.DefaultPriority,
			Groups:   make([]string, 0),
			Routes:   make([]string, 0),
			Except:   make([]string, 0),
			Metadata: make(map[string]interface{}),
			Enabled:  true,
		},
		manager: mm,
	}
}

// MiddlewareBuilder methods for fluent interface

// WithPriority sets the middleware priority
func (mb *MiddlewareBuilder) WithPriority(priority MiddlewarePriority) *MiddlewareBuilder {
	mb.definition.Priority = priority
	return mb
}

// WithCondition sets the middleware condition
func (mb *MiddlewareBuilder) WithCondition(condition MiddlewareCondition) *MiddlewareBuilder {
	mb.definition.Condition = condition
	return mb
}

// WithConditionFunc sets the middleware condition using a function
func (mb *MiddlewareBuilder) WithConditionFunc(fn func(c *gin.Context) bool) *MiddlewareBuilder {
	mb.definition.Condition = ConditionFunc(fn)
	return mb
}

// InGroups adds the middleware to groups
func (mb *MiddlewareBuilder) InGroups(groups ...string) *MiddlewareBuilder {
	mb.definition.Groups = append(mb.definition.Groups, groups...)
	return mb
}

// OnRoutes specifies routes where middleware should apply
func (mb *MiddlewareBuilder) OnRoutes(routes ...string) *MiddlewareBuilder {
	mb.definition.Routes = append(mb.definition.Routes, routes...)
	return mb
}

// ExceptRoutes specifies routes where middleware should not apply
func (mb *MiddlewareBuilder) ExceptRoutes(routes ...string) *MiddlewareBuilder {
	mb.definition.Except = append(mb.definition.Except, routes...)
	return mb
}

// WithMetadata adds metadata to the middleware
func (mb *MiddlewareBuilder) WithMetadata(key string, value interface{}) *MiddlewareBuilder {
	mb.definition.Metadata[key] = value
	return mb
}

// Enabled sets whether the middleware is enabled
func (mb *MiddlewareBuilder) Enabled(enabled bool) *MiddlewareBuilder {
	mb.definition.Enabled = enabled
	return mb
}

// Register registers the middleware
func (mb *MiddlewareBuilder) Register() error {
	return mb.manager.Register(mb.definition)
}

// Common condition implementations

// AuthRequiredCondition checks if authentication is required
func AuthRequiredCondition(c *gin.Context) bool {
	// Check if route requires authentication
	if value, exists := c.Get("auth_required"); exists {
		if required, ok := value.(bool); ok {
			return required
		}
	}

	// Default to requiring auth for non-public routes
	return !isPublicRoute(c.Request.URL.Path)
}

// AdminOnlyCondition checks if user is admin
func AdminOnlyCondition(c *gin.Context) bool {
	if user, exists := c.Get("user"); exists {
		// Check if user has admin role
		if userMap, ok := user.(map[string]interface{}); ok {
			if role, exists := userMap["role"]; exists {
				return role == "admin"
			}
		}
	}
	return false
}

// APIRouteCondition checks if the route is an API route
func APIRouteCondition(c *gin.Context) bool {
	return len(c.Request.URL.Path) >= 4 && c.Request.URL.Path[:4] == "/api"
}

// WebRouteCondition checks if the route is a web route
func WebRouteCondition(c *gin.Context) bool {
	return !APIRouteCondition(c)
}

// HTTPSOnlyCondition checks if HTTPS is required
func HTTPSOnlyCondition(c *gin.Context) bool {
	return c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https"
}

// ProductionOnlyCondition checks if running in production
func ProductionOnlyCondition(c *gin.Context) bool {
	// This would typically check environment variables
	return gin.Mode() == gin.ReleaseMode
}

// Helper functions

func isPublicRoute(path string) bool {
	publicRoutes := []string{
		"/",
		"/login",
		"/register",
		"/health",
		"/metrics",
		"/api/health",
		"/api/public/*",
	}

	for _, route := range publicRoutes {
		if path == route || (len(route) > 0 && route[len(route)-1] == '*' &&
			len(path) >= len(route)-1 && path[:len(route)-1] == route[:len(route)-1]) {
			return true
		}
	}

	return false
}

// PriorityMiddleware creates a middleware with priority
func PriorityMiddleware(priority MiddlewarePriority, handler gin.HandlerFunc) gin.HandlerFunc {
	// Note: Priority is handled by the MiddlewareManager
	// This is just a convenience function for creating middleware with priority metadata
	return func(c *gin.Context) {
		c.Set("middleware_priority", priority)
		handler(c)
	}
}

// ChainMiddleware chains multiple middleware with priorities
func ChainMiddleware(middleware ...gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Apply middleware in order
		for _, mw := range middleware {
			mw(c)
			if c.IsAborted() {
				return
			}
		}
	}
}

// MiddlewareGroup creates a group of middleware
func MiddlewareGroup(name string, middleware ...gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("middleware_group", name)
		for _, mw := range middleware {
			mw(c)
			if c.IsAborted() {
				return
			}
		}
	}
}
