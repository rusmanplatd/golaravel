package router

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	loggerPkg "github.com/rusman-plat-d/golaravel/internal/logger"
)

// RouteCache manages route caching for improved performance
type RouteCache struct {
	mu           sync.RWMutex
	cachePath    string
	cacheFile    string
	enabled      bool
	routes       map[string]*CachedRoute
	patterns     map[string]*CachedPattern
	middleware   map[string]*CachedMiddleware
	groups       map[string]*CachedGroup
	lastModified time.Time
	logger       loggerPkg.Logger
	checksums    map[string]string
	stats        *RouteCacheStats
}

// CachedRoute represents a cached route
type CachedRoute struct {
	Method      string                 `json:"method"`
	Path        string                 `json:"path"`
	Pattern     string                 `json:"pattern"`
	Handler     string                 `json:"handler"`
	Middleware  []string               `json:"middleware"`
	Name        string                 `json:"name"`
	Domain      string                 `json:"domain"`
	Prefix      string                 `json:"prefix"`
	Parameters  []string               `json:"parameters"`
	Constraints map[string]string      `json:"constraints"`
	Defaults    map[string]string      `json:"defaults"`
	Metadata    map[string]interface{} `json:"metadata"`
	CachedAt    time.Time              `json:"cached_at"`
	Checksum    string                 `json:"checksum"`
}

// CachedPattern represents a cached route pattern
type CachedPattern struct {
	Pattern     string            `json:"pattern"`
	Regex       string            `json:"regex"`
	Parameters  []string          `json:"parameters"`
	Constraints map[string]string `json:"constraints"`
	Compiled    bool              `json:"compiled"`
	CachedAt    time.Time         `json:"cached_at"`
}

// CachedMiddleware represents cached middleware information
type CachedMiddleware struct {
	Name       string                 `json:"name"`
	Handler    string                 `json:"handler"`
	Priority   int                    `json:"priority"`
	Global     bool                   `json:"global"`
	Groups     []string               `json:"groups"`
	Routes     []string               `json:"routes"`
	Parameters map[string]interface{} `json:"parameters"`
	CachedAt   time.Time              `json:"cached_at"`
}

// CachedGroup represents a cached route group
type CachedGroup struct {
	Name        string            `json:"name"`
	Prefix      string            `json:"prefix"`
	Domain      string            `json:"domain"`
	Middleware  []string          `json:"middleware"`
	Namespace   string            `json:"namespace"`
	Constraints map[string]string `json:"constraints"`
	Routes      []string          `json:"routes"`
	CachedAt    time.Time         `json:"cached_at"`
}

// RouteCacheConfig represents route cache configuration
type RouteCacheConfig struct {
	Enabled         bool          `json:"enabled"`
	Path            string        `json:"path"`
	TTL             time.Duration `json:"ttl"`
	AutoReload      bool          `json:"auto_reload"`
	CheckChanges    bool          `json:"check_changes"`
	CompressRoutes  bool          `json:"compress_routes"`
	CachePatterns   bool          `json:"cache_patterns"`
	CacheMiddleware bool          `json:"cache_middleware"`
	DebugMode       bool          `json:"debug_mode"`
}

// RouteCacheStats represents route cache statistics
type RouteCacheStats struct {
	Enabled        bool          `json:"enabled"`
	Routes         int           `json:"routes"`
	Patterns       int           `json:"patterns"`
	Middleware     int           `json:"middleware"`
	Groups         int           `json:"groups"`
	Size           int64         `json:"size"`
	LastGenerated  time.Time     `json:"last_generated"`
	LastAccessed   time.Time     `json:"last_accessed"`
	CacheHits      int64         `json:"cache_hits"`
	CacheMisses    int64         `json:"cache_misses"`
	GenerationTime time.Duration `json:"generation_time"`
	AccessCount    int64         `json:"access_count"`
}

// RouteManifest represents the route cache manifest
type RouteManifest struct {
	Version      string                       `json:"version"`
	GeneratedAt  time.Time                    `json:"generated_at"`
	Environment  string                       `json:"environment"`
	Routes       map[string]*CachedRoute      `json:"routes"`
	Patterns     map[string]*CachedPattern    `json:"patterns"`
	Middleware   map[string]*CachedMiddleware `json:"middleware"`
	Groups       map[string]*CachedGroup      `json:"groups"`
	Stats        *RouteCacheStats             `json:"stats"`
	Checksum     string                       `json:"checksum"`
	Dependencies []string                     `json:"dependencies"`
}

// NewRouteCache creates a new route cache
func NewRouteCache(config RouteCacheConfig, logger loggerPkg.Logger) *RouteCache {
	cache := &RouteCache{
		cachePath:  config.Path,
		cacheFile:  filepath.Join(config.Path, "routes.cache"),
		enabled:    config.Enabled,
		routes:     make(map[string]*CachedRoute),
		patterns:   make(map[string]*CachedPattern),
		middleware: make(map[string]*CachedMiddleware),
		groups:     make(map[string]*CachedGroup),
		logger:     logger,
		checksums:  make(map[string]string),
		stats:      &RouteCacheStats{},
	}

	// Set default configuration
	if cache.cachePath == "" {
		cache.cachePath = "storage/cache/routes"
	}
	cache.cacheFile = filepath.Join(cache.cachePath, "routes.cache")

	// Ensure cache directory exists
	if err := os.MkdirAll(cache.cachePath, 0755); err != nil {
		logger.Warn("Failed to create route cache directory", loggerPkg.String("error", err.Error()))
		cache.enabled = false
	}

	cache.stats.Enabled = cache.enabled

	return cache
}

// IsEnabled returns whether route caching is enabled
func (c *RouteCache) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

// Enable enables route caching
func (c *RouteCache) Enable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = true
	c.stats.Enabled = true
}

// Disable disables route caching
func (c *RouteCache) Disable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = false
	c.stats.Enabled = false
}

// CacheRoute stores a route in cache
func (c *RouteCache) CacheRoute(method, path, handler string, middleware []string, metadata map[string]interface{}) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	routeKey := fmt.Sprintf("%s:%s", method, path)

	// Create cached route
	cachedRoute := &CachedRoute{
		Method:      method,
		Path:        path,
		Pattern:     c.generatePattern(path),
		Handler:     handler,
		Middleware:  middleware,
		Parameters:  c.extractParameters(path),
		Constraints: make(map[string]string),
		Defaults:    make(map[string]string),
		Metadata:    metadata,
		CachedAt:    time.Now(),
	}

	// Calculate checksum
	cachedRoute.Checksum = c.calculateRouteChecksum(cachedRoute)

	c.routes[routeKey] = cachedRoute
	c.checksums[routeKey] = cachedRoute.Checksum
	c.stats.Routes = len(c.routes)

	c.logger.Debug("Route cached",
		loggerPkg.String("method", method),
		loggerPkg.String("path", path),
		loggerPkg.String("handler", handler),
		loggerPkg.String("checksum", cachedRoute.Checksum))
}

// CachePattern stores a route pattern in cache
func (c *RouteCache) CachePattern(pattern, regex string, parameters []string, constraints map[string]string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	cachedPattern := &CachedPattern{
		Pattern:     pattern,
		Regex:       regex,
		Parameters:  parameters,
		Constraints: constraints,
		Compiled:    true,
		CachedAt:    time.Now(),
	}

	c.patterns[pattern] = cachedPattern
	c.stats.Patterns = len(c.patterns)

	c.logger.Debug("Pattern cached",
		loggerPkg.String("pattern", pattern),
		loggerPkg.String("regex", regex))
}

// CacheMiddleware stores middleware information in cache
func (c *RouteCache) CacheMiddleware(name, handler string, priority int, global bool, groups []string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	cachedMiddleware := &CachedMiddleware{
		Name:       name,
		Handler:    handler,
		Priority:   priority,
		Global:     global,
		Groups:     groups,
		Routes:     []string{},
		Parameters: make(map[string]interface{}),
		CachedAt:   time.Now(),
	}

	c.middleware[name] = cachedMiddleware
	c.stats.Middleware = len(c.middleware)

	c.logger.Debug("Middleware cached",
		loggerPkg.String("name", name),
		loggerPkg.String("handler", handler),
		loggerPkg.Int("priority", priority))
}

// CacheGroup stores route group information in cache
func (c *RouteCache) CacheGroup(name, prefix, domain string, middleware []string, namespace string, constraints map[string]string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	cachedGroup := &CachedGroup{
		Name:        name,
		Prefix:      prefix,
		Domain:      domain,
		Middleware:  middleware,
		Namespace:   namespace,
		Constraints: constraints,
		Routes:      []string{},
		CachedAt:    time.Now(),
	}

	c.groups[name] = cachedGroup
	c.stats.Groups = len(c.groups)

	c.logger.Debug("Group cached",
		loggerPkg.String("name", name),
		loggerPkg.String("prefix", prefix),
		loggerPkg.String("domain", domain))
}

// GetRoute retrieves a cached route
func (c *RouteCache) GetRoute(method, path string) (*CachedRoute, bool) {
	if !c.IsEnabled() {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	routeKey := fmt.Sprintf("%s:%s", method, path)
	route, exists := c.routes[routeKey]

	if exists {
		c.stats.CacheHits++
		c.stats.AccessCount++
		c.stats.LastAccessed = time.Now()
	} else {
		c.stats.CacheMisses++
	}

	return route, exists
}

// GetPattern retrieves a cached pattern
func (c *RouteCache) GetPattern(pattern string) (*CachedPattern, bool) {
	if !c.IsEnabled() {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	cachedPattern, exists := c.patterns[pattern]
	return cachedPattern, exists
}

// GetMiddleware retrieves cached middleware
func (c *RouteCache) GetMiddleware(name string) (*CachedMiddleware, bool) {
	if !c.IsEnabled() {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	middleware, exists := c.middleware[name]
	return middleware, exists
}

// GetGroup retrieves a cached group
func (c *RouteCache) GetGroup(name string) (*CachedGroup, bool) {
	if !c.IsEnabled() {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	group, exists := c.groups[name]
	return group, exists
}

// GetAllRoutes returns all cached routes
func (c *RouteCache) GetAllRoutes() map[string]*CachedRoute {
	if !c.IsEnabled() {
		return make(map[string]*CachedRoute)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create a copy to avoid race conditions
	routes := make(map[string]*CachedRoute)
	for k, v := range c.routes {
		routes[k] = v
	}

	return routes
}

// Clear clears all cached routes
func (c *RouteCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.routes = make(map[string]*CachedRoute)
	c.patterns = make(map[string]*CachedPattern)
	c.middleware = make(map[string]*CachedMiddleware)
	c.groups = make(map[string]*CachedGroup)
	c.checksums = make(map[string]string)
	c.lastModified = time.Time{}

	// Reset stats
	c.stats.Routes = 0
	c.stats.Patterns = 0
	c.stats.Middleware = 0
	c.stats.Groups = 0
	c.stats.Size = 0
	c.stats.CacheHits = 0
	c.stats.CacheMisses = 0
	c.stats.AccessCount = 0

	c.logger.Info("Route cache cleared")
}

// Save saves the route cache to disk
func (c *RouteCache) Save() error {
	if !c.IsEnabled() {
		return nil
	}

	startTime := time.Now()

	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create route manifest
	manifest := &RouteManifest{
		Version:      "1.0",
		GeneratedAt:  time.Now(),
		Environment:  os.Getenv("APP_ENV"),
		Routes:       c.routes,
		Patterns:     c.patterns,
		Middleware:   c.middleware,
		Groups:       c.groups,
		Stats:        c.stats,
		Dependencies: c.getDependencies(),
	}

	// Calculate manifest checksum
	manifest.Checksum = c.calculateManifestChecksum(manifest)

	// Marshal to JSON
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal route cache: %w", err)
	}

	// Write to file
	if err := os.WriteFile(c.cacheFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write route cache file: %w", err)
	}

	// Update stats
	c.stats.Size = int64(len(data))
	c.stats.LastGenerated = time.Now()
	c.stats.GenerationTime = time.Since(startTime)

	c.logger.Info("Route cache saved",
		loggerPkg.String("file", c.cacheFile),
		loggerPkg.Int("routes", len(c.routes)),
		loggerPkg.Int("patterns", len(c.patterns)),
		loggerPkg.Int("middleware", len(c.middleware)),
		loggerPkg.Int("groups", len(c.groups)),
		loggerPkg.Int64("size", c.stats.Size),
		loggerPkg.Duration("generation_time", c.stats.GenerationTime))

	return nil
}

// Load loads the route cache from disk
func (c *RouteCache) Load() error {
	if !c.IsEnabled() {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if cache file exists
	if _, err := os.Stat(c.cacheFile); os.IsNotExist(err) {
		c.logger.Debug("No route cache file found, starting fresh")
		return nil
	}

	// Read cache file
	data, err := os.ReadFile(c.cacheFile)
	if err != nil {
		return fmt.Errorf("failed to read route cache file: %w", err)
	}

	// Parse route manifest
	var manifest RouteManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("failed to parse route cache manifest: %w", err)
	}

	// Validate cache integrity
	if !c.validateCacheIntegrity(&manifest) {
		c.logger.Warn("Route cache integrity validation failed, clearing cache")
		c.Clear()
		return nil
	}

	// Load cached data
	c.routes = manifest.Routes
	c.patterns = manifest.Patterns
	c.middleware = manifest.Middleware
	c.groups = manifest.Groups
	c.stats = manifest.Stats
	c.lastModified = manifest.GeneratedAt

	// Rebuild checksums
	c.checksums = make(map[string]string)
	for key, route := range c.routes {
		c.checksums[key] = route.Checksum
	}

	c.logger.Info("Route cache loaded",
		loggerPkg.String("file", c.cacheFile),
		loggerPkg.Int("routes", len(c.routes)),
		loggerPkg.Int("patterns", len(c.patterns)),
		loggerPkg.Int("middleware", len(c.middleware)),
		loggerPkg.Int("groups", len(c.groups)),
		loggerPkg.Time("generated_at", manifest.GeneratedAt))

	return nil
}

// GetStats returns cache statistics
func (c *RouteCache) GetStats() *RouteCacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create a copy to avoid race conditions
	stats := *c.stats
	return &stats
}

// BuildFromGinEngine builds route cache from a Gin engine
func (c *RouteCache) BuildFromGinEngine(engine *gin.Engine) error {
	if !c.IsEnabled() {
		return nil
	}

	c.logger.Info("Building route cache from Gin engine")

	// Clear existing cache
	c.Clear()

	// Get routes from Gin engine
	routes := engine.Routes()

	for _, route := range routes {
		// Cache the route
		c.CacheRoute(
			route.Method,
			route.Path,
			route.Handler,
			[]string{}, // Gin doesn't expose middleware names directly
			map[string]interface{}{
				"gin_route": true,
			},
		)
	}

	c.logger.Info("Route cache built from Gin engine",
		loggerPkg.Int("routes", len(routes)))

	return nil
}

// Helper methods

func (c *RouteCache) generatePattern(path string) string {
	// Convert path parameters to regex pattern
	pattern := path

	// Replace :param with regex pattern
	pattern = strings.ReplaceAll(pattern, ":", "([^/]+)")

	// Replace *param with regex pattern
	pattern = strings.ReplaceAll(pattern, "*", "(.*)")

	return "^" + pattern + "$"
}

func (c *RouteCache) extractParameters(path string) []string {
	var parameters []string

	parts := strings.Split(path, "/")
	for _, part := range parts {
		if strings.HasPrefix(part, ":") {
			parameters = append(parameters, strings.TrimPrefix(part, ":"))
		} else if strings.HasPrefix(part, "*") {
			parameters = append(parameters, strings.TrimPrefix(part, "*"))
		}
	}

	return parameters
}

func (c *RouteCache) calculateRouteChecksum(route *CachedRoute) string {
	data, err := json.Marshal(route)
	if err != nil {
		return ""
	}

	hash := md5.New()
	hash.Write(data)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func (c *RouteCache) calculateManifestChecksum(manifest *RouteManifest) string {
	// Create a copy without the checksum field for calculation
	temp := *manifest
	temp.Checksum = ""

	data, err := json.Marshal(temp)
	if err != nil {
		return ""
	}

	hash := md5.New()
	hash.Write(data)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

func (c *RouteCache) validateCacheIntegrity(manifest *RouteManifest) bool {
	// Check manifest version
	if manifest.Version != "1.0" {
		return false
	}

	// Check environment
	currentEnv := os.Getenv("APP_ENV")
	if manifest.Environment != currentEnv {
		c.logger.Debug("Environment changed",
			loggerPkg.String("cached", manifest.Environment),
			loggerPkg.String("current", currentEnv))
		return false
	}

	// Validate manifest checksum
	expectedChecksum := c.calculateManifestChecksum(manifest)
	if manifest.Checksum != expectedChecksum {
		c.logger.Debug("Manifest checksum mismatch",
			loggerPkg.String("expected", expectedChecksum),
			loggerPkg.String("actual", manifest.Checksum))
		return false
	}

	return true
}

func (c *RouteCache) getDependencies() []string {
	// Return list of files that routes depend on
	return []string{
		"routes/web.go",
		"routes/api.go",
		"routes/auth.go",
		"routes/tenant.go",
		"routes/example.go",
	}
}

// RouteCacheManager manages multiple route caches
type RouteCacheManager struct {
	caches map[string]*RouteCache
	mu     sync.RWMutex
	logger loggerPkg.Logger
}

// NewRouteCacheManager creates a new route cache manager
func NewRouteCacheManager(logger loggerPkg.Logger) *RouteCacheManager {
	return &RouteCacheManager{
		caches: make(map[string]*RouteCache),
		logger: logger,
	}
}

// GetCache returns a named cache instance
func (m *RouteCacheManager) GetCache(name string, config RouteCacheConfig) *RouteCache {
	m.mu.RLock()
	cache, exists := m.caches[name]
	m.mu.RUnlock()

	if exists {
		return cache
	}

	// Create new cache
	m.mu.Lock()
	defer m.mu.Unlock()

	// Double-check after acquiring write lock
	if cache, exists := m.caches[name]; exists {
		return cache
	}

	cache = NewRouteCache(config, m.logger)
	m.caches[name] = cache

	return cache
}

// ClearAll clears all caches
func (m *RouteCacheManager) ClearAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		cache.Clear()
		m.logger.Info("Route cache cleared", loggerPkg.String("name", name))
	}
}

// SaveAll saves all caches
func (m *RouteCacheManager) SaveAll() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		if err := cache.Save(); err != nil {
			m.logger.Error("Failed to save route cache",
				loggerPkg.String("name", name),
				loggerPkg.Any("error", err))
			return err
		}
	}

	return nil
}

// LoadAll loads all caches
func (m *RouteCacheManager) LoadAll() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		if err := cache.Load(); err != nil {
			m.logger.Error("Failed to load route cache",
				loggerPkg.String("name", name),
				loggerPkg.Any("error", err))
			return err
		}
	}

	return nil
}

// GetAllStats returns statistics for all caches
func (m *RouteCacheManager) GetAllStats() map[string]*RouteCacheStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[string]*RouteCacheStats)

	for name, cache := range m.caches {
		stats[name] = cache.GetStats()
	}

	return stats
}
