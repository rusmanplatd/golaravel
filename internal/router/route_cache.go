package router

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RouteCacheManager manages route caching functionality
type RouteCacheManager struct {
	router    *Router
	cacheFile string
	enabled   bool
	mutex     sync.RWMutex
}

// CachedRouteData represents cached route information
type CachedRouteData struct {
	Routes      []CachedRouteInfo `json:"routes"`
	NamedRoutes map[string]int    `json:"named_routes"`
	Compiled    []CompiledRoute   `json:"compiled"`
	GeneratedAt time.Time         `json:"generated_at"`
	Hash        string            `json:"hash"`
	Version     string            `json:"version"`
}

// CachedRouteInfo represents cached route information
type CachedRouteInfo struct {
	Method      string                 `json:"method"`
	Path        string                 `json:"path"`
	Name        string                 `json:"name"`
	Action      string                 `json:"action"`
	Middleware  []string               `json:"middleware"`
	Parameters  []string               `json:"parameters"`
	Constraints map[string]string      `json:"constraints"`
	Defaults    map[string]interface{} `json:"defaults"`
	Domain      string                 `json:"domain"`
	Secure      bool                   `json:"secure"`
}

// CompiledRoute represents a compiled route pattern
type CompiledRoute struct {
	Pattern    string   `json:"pattern"`
	Keys       []string `json:"keys"`
	Methods    []string `json:"methods"`
	RouteIndex int      `json:"route_index"`
}

// NewRouteCacheManager creates a new route cache manager
func NewRouteCacheManager(router *Router, cacheFile string) *RouteCacheManager {
	return &RouteCacheManager{
		router:    router,
		cacheFile: cacheFile,
		enabled:   true,
	}
}

// Enable enables route caching
func (rcm *RouteCacheManager) Enable() {
	rcm.mutex.Lock()
	defer rcm.mutex.Unlock()
	rcm.enabled = true
}

// Disable disables route caching
func (rcm *RouteCacheManager) Disable() {
	rcm.mutex.Lock()
	defer rcm.mutex.Unlock()
	rcm.enabled = false
}

// IsEnabled returns whether route caching is enabled
func (rcm *RouteCacheManager) IsEnabled() bool {
	rcm.mutex.RLock()
	defer rcm.mutex.RUnlock()
	return rcm.enabled
}

// Cache caches all routes to a file
func (rcm *RouteCacheManager) Cache() error {
	if !rcm.IsEnabled() {
		return fmt.Errorf("route caching is disabled")
	}

	rcm.mutex.Lock()
	defer rcm.mutex.Unlock()

	// Prepare cached data
	cachedData := &CachedRouteData{
		Routes:      make([]CachedRouteInfo, 0, len(rcm.router.routes)),
		NamedRoutes: make(map[string]int),
		Compiled:    make([]CompiledRoute, 0, len(rcm.router.routes)),
		GeneratedAt: time.Now(),
		Version:     "1.0.0",
	}

	// Convert routes to cacheable format
	for i, route := range rcm.router.routes {
		cachedRoute := CachedRouteInfo{
			Method:      route.Method,
			Path:        route.Path,
			Name:        route.Name,
			Action:      route.Action,
			Middleware:  rcm.getMiddlewareNames(route.Middleware),
			Parameters:  route.Parameters,
			Constraints: route.Constraints,
			Defaults:    route.Defaults,
			Domain:      route.Domain,
			Secure:      route.Secure,
		}

		cachedData.Routes = append(cachedData.Routes, cachedRoute)

		// Store named route index
		if route.Name != "" {
			cachedData.NamedRoutes[route.Name] = i
		}

		// Compile route pattern
		compiled := rcm.compileRoute(route)
		compiled.RouteIndex = i
		cachedData.Compiled = append(cachedData.Compiled, compiled)
	}

	// Generate hash for cache validation
	cachedData.Hash = rcm.generateHash(cachedData)

	// Create cache directory if it doesn't exist
	cacheDir := filepath.Dir(rcm.cacheFile)
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		return fmt.Errorf("failed to create cache directory: %w", err)
	}

	// Write cache file
	file, err := os.Create(rcm.cacheFile)
	if err != nil {
		return fmt.Errorf("failed to create cache file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(cachedData); err != nil {
		return fmt.Errorf("failed to encode cache data: %w", err)
	}

	return nil
}

// Load loads cached routes from file
func (rcm *RouteCacheManager) Load() error {
	if !rcm.IsEnabled() {
		return fmt.Errorf("route caching is disabled")
	}

	rcm.mutex.Lock()
	defer rcm.mutex.Unlock()

	// Check if cache file exists
	if _, err := os.Stat(rcm.cacheFile); os.IsNotExist(err) {
		return fmt.Errorf("cache file does not exist: %s", rcm.cacheFile)
	}

	// Read cache file
	file, err := os.Open(rcm.cacheFile)
	if err != nil {
		return fmt.Errorf("failed to open cache file: %w", err)
	}
	defer file.Close()

	var cachedData CachedRouteData
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cachedData); err != nil {
		return fmt.Errorf("failed to decode cache data: %w", err)
	}

	// Validate cache
	if !rcm.validateCache(&cachedData) {
		return fmt.Errorf("cache validation failed")
	}

	// Load routes from cache
	rcm.router.routes = make([]Route, 0, len(cachedData.Routes))
	rcm.router.namedRoutes = make(map[string]Route)

	for _, cachedRoute := range cachedData.Routes {
		route := Route{
			Method:      cachedRoute.Method,
			Path:        cachedRoute.Path,
			Name:        cachedRoute.Name,
			Action:      cachedRoute.Action,
			Middleware:  rcm.getMiddlewareFromNames(cachedRoute.Middleware),
			Parameters:  cachedRoute.Parameters,
			Constraints: cachedRoute.Constraints,
			Defaults:    cachedRoute.Defaults,
			Domain:      cachedRoute.Domain,
			Secure:      cachedRoute.Secure,
		}

		// Create a placeholder handler (will be resolved later)
		route.Handler = rcm.createPlaceholderHandler(route)

		rcm.router.routes = append(rcm.router.routes, route)

		// Store named routes
		if route.Name != "" {
			rcm.router.namedRoutes[route.Name] = route
		}

		// Register with Gin engine
		rcm.registerRouteWithGin(route)
	}

	// Load compiled routes
	for _, compiled := range cachedData.Compiled {
		if compiled.RouteIndex < len(rcm.router.routes) {
			route := rcm.router.routes[compiled.RouteIndex]
			cacheKey := route.Method + ":" + route.Path

			// Compile regex pattern
			if regex, err := regexp.Compile("^" + compiled.Pattern + "$"); err == nil {
				rcm.router.routeCache[cacheKey] = CachedRoute{
					Route:    route,
					Compiled: regex,
					Keys:     compiled.Keys,
				}
			}
		}
	}

	return nil
}

// Clear clears the route cache
func (rcm *RouteCacheManager) Clear() error {
	rcm.mutex.Lock()
	defer rcm.mutex.Unlock()

	// Remove cache file
	if err := os.Remove(rcm.cacheFile); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to remove cache file: %w", err)
	}

	// Clear runtime cache
	rcm.router.routeCache = make(map[string]CachedRoute)

	return nil
}

// IsCached checks if routes are cached
func (rcm *RouteCacheManager) IsCached() bool {
	rcm.mutex.RLock()
	defer rcm.mutex.RUnlock()

	_, err := os.Stat(rcm.cacheFile)
	return err == nil
}

// GetCacheInfo returns information about the cache
func (rcm *RouteCacheManager) GetCacheInfo() (*CachedRouteData, error) {
	rcm.mutex.RLock()
	defer rcm.mutex.RUnlock()

	if !rcm.IsCached() {
		return nil, fmt.Errorf("routes are not cached")
	}

	file, err := os.Open(rcm.cacheFile)
	if err != nil {
		return nil, fmt.Errorf("failed to open cache file: %w", err)
	}
	defer file.Close()

	var cachedData CachedRouteData
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&cachedData); err != nil {
		return nil, fmt.Errorf("failed to decode cache data: %w", err)
	}

	return &cachedData, nil
}

// compileRoute compiles a route pattern for caching
func (rcm *RouteCacheManager) compileRoute(route Route) CompiledRoute {
	pattern := route.Path
	keys := route.Parameters

	// Apply constraints
	for param, constraint := range route.Constraints {
		placeholder := ":" + param
		pattern = strings.Replace(pattern, placeholder, "("+constraint+")", 1)
	}

	// Apply global constraints
	if globalConstraints, exists := rcm.router.paramConstraints["global"]; exists {
		for param, constraint := range globalConstraints {
			placeholder := ":" + param
			if !strings.Contains(pattern, "(") || strings.Contains(pattern, placeholder) {
				pattern = strings.Replace(pattern, placeholder, "("+constraint+")", 1)
			}
		}
	}

	// Default parameter pattern
	pattern = regexp.MustCompile(`:[^/]+`).ReplaceAllString(pattern, `([^/]+)`)

	return CompiledRoute{
		Pattern:    pattern,
		Keys:       keys,
		Methods:    []string{route.Method},
		RouteIndex: 0, // Will be set by caller
	}
}

// generateHash generates a hash for cache validation
func (rcm *RouteCacheManager) generateHash(data *CachedRouteData) string {
	// Create a deterministic representation of the routes
	var hashData []string

	// Sort routes by method and path for consistent hashing
	sortedRoutes := make([]CachedRouteInfo, len(data.Routes))
	copy(sortedRoutes, data.Routes)
	sort.Slice(sortedRoutes, func(i, j int) bool {
		if sortedRoutes[i].Method != sortedRoutes[j].Method {
			return sortedRoutes[i].Method < sortedRoutes[j].Method
		}
		return sortedRoutes[i].Path < sortedRoutes[j].Path
	})

	for _, route := range sortedRoutes {
		hashData = append(hashData, fmt.Sprintf("%s:%s:%s:%s",
			route.Method, route.Path, route.Name, route.Action))
	}

	// Generate MD5 hash
	hash := md5.Sum([]byte(strings.Join(hashData, "|")))
	return fmt.Sprintf("%x", hash)
}

// validateCache validates the cached data
func (rcm *RouteCacheManager) validateCache(data *CachedRouteData) bool {
	// Check version compatibility
	if data.Version != "1.0.0" {
		return false
	}

	// Check if cache is too old (optional)
	if time.Since(data.GeneratedAt) > 24*time.Hour {
		return false
	}

	// Validate hash (simplified validation)
	expectedHash := rcm.generateHash(data)
	return data.Hash == expectedHash
}

// getMiddlewareNames extracts middleware names from handlers
func (rcm *RouteCacheManager) getMiddlewareNames(middleware []gin.HandlerFunc) []string {
	// This is a simplified implementation
	// In a real implementation, you'd need to map handlers to names
	var names []string
	for range middleware {
		names = append(names, "middleware") // Placeholder
	}
	return names
}

// getMiddlewareFromNames resolves middleware handlers from names
func (rcm *RouteCacheManager) getMiddlewareFromNames(names []string) []gin.HandlerFunc {
	// This is a simplified implementation
	// In a real implementation, you'd resolve names to actual handlers
	var handlers []gin.HandlerFunc
	for _, name := range names {
		if handler := rcm.router.GetRouteMiddleware(name); handler != nil {
			handlers = append(handlers, handler)
		}
	}
	return handlers
}

// createPlaceholderHandler creates a placeholder handler for cached routes
func (rcm *RouteCacheManager) createPlaceholderHandler(route Route) gin.HandlerFunc {
	return func(c *gin.Context) {
		// This would be resolved to the actual controller method
		// For now, return a placeholder response
		c.JSON(200, gin.H{
			"message": "Route loaded from cache",
			"route":   route.Name,
			"action":  route.Action,
		})
	}
}

// registerRouteWithGin registers a route with the Gin engine
func (rcm *RouteCacheManager) registerRouteWithGin(route Route) {
	handlers := append(route.Middleware, route.Handler)

	switch route.Method {
	case "GET":
		rcm.router.engine.GET(route.Path, handlers...)
	case "POST":
		rcm.router.engine.POST(route.Path, handlers...)
	case "PUT":
		rcm.router.engine.PUT(route.Path, handlers...)
	case "PATCH":
		rcm.router.engine.PATCH(route.Path, handlers...)
	case "DELETE":
		rcm.router.engine.DELETE(route.Path, handlers...)
	case "OPTIONS":
		rcm.router.engine.OPTIONS(route.Path, handlers...)
	case "HEAD":
		rcm.router.engine.HEAD(route.Path, handlers...)
	}
}

// RouteListCommand provides route listing functionality
type RouteListCommand struct {
	router *Router
}

// NewRouteListCommand creates a new route list command
func NewRouteListCommand(router *Router) *RouteListCommand {
	return &RouteListCommand{router: router}
}

// ListRoutes returns a formatted list of all routes
func (rlc *RouteListCommand) ListRoutes(options RouteListOptions) []RouteListItem {
	var items []RouteListItem

	for _, route := range rlc.router.routes {
		// Apply filters
		if options.Method != "" && route.Method != strings.ToUpper(options.Method) {
			continue
		}
		if options.Path != "" && !strings.Contains(route.Path, options.Path) {
			continue
		}
		if options.Name != "" && !strings.Contains(route.Name, options.Name) {
			continue
		}

		item := RouteListItem{
			Method:      route.Method,
			Path:        route.Path,
			Name:        route.Name,
			Action:      route.Action,
			Middleware:  rlc.getMiddlewareList(route.Middleware),
			Parameters:  route.Parameters,
			Constraints: route.Constraints,
			Domain:      route.Domain,
			Secure:      route.Secure,
		}

		items = append(items, item)
	}

	// Sort routes
	sort.Slice(items, func(i, j int) bool {
		if items[i].Method != items[j].Method {
			return items[i].Method < items[j].Method
		}
		return items[i].Path < items[j].Path
	})

	return items
}

// RouteListOptions provides options for route listing
type RouteListOptions struct {
	Method string
	Path   string
	Name   string
	Domain string
	Secure bool
}

// RouteListItem represents a route in the list
type RouteListItem struct {
	Method      string            `json:"method"`
	Path        string            `json:"path"`
	Name        string            `json:"name"`
	Action      string            `json:"action"`
	Middleware  []string          `json:"middleware"`
	Parameters  []string          `json:"parameters"`
	Constraints map[string]string `json:"constraints"`
	Domain      string            `json:"domain"`
	Secure      bool              `json:"secure"`
}

// getMiddlewareList gets a list of middleware names
func (rlc *RouteListCommand) getMiddlewareList(middleware []gin.HandlerFunc) []string {
	// This is a simplified implementation
	// In a real implementation, you'd need to map handlers to names
	var names []string
	for range middleware {
		names = append(names, "middleware") // Placeholder
	}
	return names
}

// RouteMatchingEngine provides advanced route matching
type RouteMatchingEngine struct {
	router *Router
	cache  map[string]*MatchedRoute
	mutex  sync.RWMutex
}

// MatchedRoute represents a matched route
type MatchedRoute struct {
	Route      Route
	Parameters map[string]string
	Score      int
}

// NewRouteMatchingEngine creates a new route matching engine
func NewRouteMatchingEngine(router *Router) *RouteMatchingEngine {
	return &RouteMatchingEngine{
		router: router,
		cache:  make(map[string]*MatchedRoute),
	}
}

// Match finds the best matching route for a request
func (rme *RouteMatchingEngine) Match(method, path string) (*MatchedRoute, error) {
	cacheKey := method + ":" + path

	// Check cache first
	rme.mutex.RLock()
	if cached, exists := rme.cache[cacheKey]; exists {
		rme.mutex.RUnlock()
		return cached, nil
	}
	rme.mutex.RUnlock()

	// Find matching routes
	var candidates []*MatchedRoute

	for _, route := range rme.router.routes {
		if route.Method != method {
			continue
		}

		if matched := rme.matchRoute(route, path); matched != nil {
			candidates = append(candidates, matched)
		}
	}

	if len(candidates) == 0 {
		return nil, fmt.Errorf("no matching route found")
	}

	// Sort by score (higher is better)
	sort.Slice(candidates, func(i, j int) bool {
		return candidates[i].Score > candidates[j].Score
	})

	best := candidates[0]

	// Cache the result
	rme.mutex.Lock()
	rme.cache[cacheKey] = best
	rme.mutex.Unlock()

	return best, nil
}

// matchRoute matches a single route against a path
func (rme *RouteMatchingEngine) matchRoute(route Route, path string) *MatchedRoute {
	// Use cached compiled route if available
	cacheKey := route.Method + ":" + route.Path
	if cached, exists := rme.router.routeCache[cacheKey]; exists {
		matches := cached.Compiled.FindStringSubmatch(path)
		if matches != nil {
			parameters := make(map[string]string)
			for i, key := range cached.Keys {
				if i+1 < len(matches) {
					parameters[key] = matches[i+1]
				}
			}

			return &MatchedRoute{
				Route:      route,
				Parameters: parameters,
				Score:      rme.calculateScore(route, path),
			}
		}
		return nil
	}

	// Fallback to simple matching
	if route.Path == path {
		return &MatchedRoute{
			Route:      route,
			Parameters: make(map[string]string),
			Score:      100, // Exact match gets highest score
		}
	}

	return nil
}

// calculateScore calculates a matching score for a route
func (rme *RouteMatchingEngine) calculateScore(route Route, path string) int {
	score := 0

	// Exact match gets highest score
	if route.Path == path {
		score += 100
	}

	// Fewer parameters get higher score
	score += (10 - len(route.Parameters))

	// Constraints increase score
	score += len(route.Constraints)

	return score
}

// ClearCache clears the matching cache
func (rme *RouteMatchingEngine) ClearCache() {
	rme.mutex.Lock()
	defer rme.mutex.Unlock()
	rme.cache = make(map[string]*MatchedRoute)
}
