package router

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RouteCache manages cached routes for improved performance
type RouteCache struct {
	enabled    bool
	cache      map[string]*CachedRoute
	mutex      sync.RWMutex
	ttl        time.Duration
	maxSize    int
	hits       int64
	misses     int64
	lastClean  time.Time
	cleanEvery time.Duration
}

// CachedRoute represents a cached route entry
type CachedRoute struct {
	Method      string                 `json:"method"`
	Path        string                 `json:"path"`
	Handler     string                 `json:"handler"`
	Middleware  []string               `json:"middleware"`
	Name        string                 `json:"name"`
	Parameters  map[string]string      `json:"parameters"`
	Constraints map[string]string      `json:"constraints"`
	Metadata    map[string]interface{} `json:"metadata"`
	CreatedAt   time.Time              `json:"created_at"`
	AccessedAt  time.Time              `json:"accessed_at"`
	AccessCount int64                  `json:"access_count"`
	Hash        string                 `json:"hash"`
}

// RouteKey represents a route lookup key
type RouteKey struct {
	Method string
	Path   string
}

// CacheStats represents cache statistics
type CacheStats struct {
	Enabled     bool    `json:"enabled"`
	Size        int     `json:"size"`
	MaxSize     int     `json:"max_size"`
	Hits        int64   `json:"hits"`
	Misses      int64   `json:"misses"`
	HitRate     float64 `json:"hit_rate"`
	LastClean   string  `json:"last_clean"`
	CleanEvery  string  `json:"clean_every"`
	TTL         string  `json:"ttl"`
	OldestEntry string  `json:"oldest_entry"`
	NewestEntry string  `json:"newest_entry"`
}

// NewRouteCache creates a new route cache
func NewRouteCache(ttl time.Duration, maxSize int) *RouteCache {
	return &RouteCache{
		enabled:    true,
		cache:      make(map[string]*CachedRoute),
		ttl:        ttl,
		maxSize:    maxSize,
		lastClean:  time.Now(),
		cleanEvery: time.Minute * 5,
	}
}

// Enable enables route caching
func (rc *RouteCache) Enable() {
	rc.mutex.Lock()
	defer rc.mutex.Unlock()
	rc.enabled = true
}

// Disable disables route caching
func (rc *RouteCache) Disable() {
	rc.mutex.Lock()
	defer rc.mutex.Unlock()
	rc.enabled = false
}

// IsEnabled returns whether caching is enabled
func (rc *RouteCache) IsEnabled() bool {
	rc.mutex.RLock()
	defer rc.mutex.RUnlock()
	return rc.enabled
}

// Get retrieves a cached route
func (rc *RouteCache) Get(method, path string) (*CachedRoute, bool) {
	if !rc.IsEnabled() {
		return nil, false
	}

	rc.mutex.RLock()
	defer rc.mutex.RUnlock()

	key := rc.makeKey(method, path)
	cached, exists := rc.cache[key]

	if !exists {
		rc.misses++
		return nil, false
	}

	// Check if expired
	if time.Since(cached.CreatedAt) > rc.ttl {
		rc.misses++
		return nil, false
	}

	// Update access info
	cached.AccessedAt = time.Now()
	cached.AccessCount++
	rc.hits++

	return cached, true
}

// Set stores a route in cache
func (rc *RouteCache) Set(method, path, handler, name string, middleware []string, parameters, constraints map[string]string, metadata map[string]interface{}) {
	if !rc.IsEnabled() {
		return
	}

	rc.mutex.Lock()
	defer rc.mutex.Unlock()

	// Clean cache if needed
	if time.Since(rc.lastClean) > rc.cleanEvery {
		rc.cleanExpired()
	}

	// Check size limit
	if len(rc.cache) >= rc.maxSize {
		rc.evictOldest()
	}

	key := rc.makeKey(method, path)
	cached := &CachedRoute{
		Method:      method,
		Path:        path,
		Handler:     handler,
		Middleware:  middleware,
		Name:        name,
		Parameters:  parameters,
		Constraints: constraints,
		Metadata:    metadata,
		CreatedAt:   time.Now(),
		AccessedAt:  time.Now(),
		AccessCount: 0,
		Hash:        rc.makeHash(method, path, handler, middleware),
	}

	rc.cache[key] = cached
}

// Delete removes a route from cache
func (rc *RouteCache) Delete(method, path string) {
	if !rc.IsEnabled() {
		return
	}

	rc.mutex.Lock()
	defer rc.mutex.Unlock()

	key := rc.makeKey(method, path)
	delete(rc.cache, key)
}

// Clear clears all cached routes
func (rc *RouteCache) Clear() {
	rc.mutex.Lock()
	defer rc.mutex.Unlock()

	rc.cache = make(map[string]*CachedRoute)
	rc.hits = 0
	rc.misses = 0
	rc.lastClean = time.Now()
}

// GetStats returns cache statistics
func (rc *RouteCache) GetStats() CacheStats {
	rc.mutex.RLock()
	defer rc.mutex.RUnlock()

	stats := CacheStats{
		Enabled:    rc.enabled,
		Size:       len(rc.cache),
		MaxSize:    rc.maxSize,
		Hits:       rc.hits,
		Misses:     rc.misses,
		LastClean:  rc.lastClean.Format(time.RFC3339),
		CleanEvery: rc.cleanEvery.String(),
		TTL:        rc.ttl.String(),
	}

	if rc.hits+rc.misses > 0 {
		stats.HitRate = float64(rc.hits) / float64(rc.hits+rc.misses) * 100
	}

	// Find oldest and newest entries
	var oldest, newest time.Time
	for _, cached := range rc.cache {
		if oldest.IsZero() || cached.CreatedAt.Before(oldest) {
			oldest = cached.CreatedAt
		}
		if newest.IsZero() || cached.CreatedAt.After(newest) {
			newest = cached.CreatedAt
		}
	}

	if !oldest.IsZero() {
		stats.OldestEntry = oldest.Format(time.RFC3339)
	}
	if !newest.IsZero() {
		stats.NewestEntry = newest.Format(time.RFC3339)
	}

	return stats
}

// makeKey creates a cache key for a route
func (rc *RouteCache) makeKey(method, path string) string {
	return fmt.Sprintf("%s:%s", method, path)
}

// makeHash creates a hash for a route
func (rc *RouteCache) makeHash(method, path, handler string, middleware []string) string {
	data := fmt.Sprintf("%s:%s:%s:%s", method, path, handler, strings.Join(middleware, ","))
	return fmt.Sprintf("%x", md5.Sum([]byte(data)))
}

// cleanExpired removes expired entries from cache
func (rc *RouteCache) cleanExpired() {
	now := time.Now()
	for key, cached := range rc.cache {
		if now.Sub(cached.CreatedAt) > rc.ttl {
			delete(rc.cache, key)
		}
	}
	rc.lastClean = now
}

// evictOldest removes the oldest entry from cache
func (rc *RouteCache) evictOldest() {
	if len(rc.cache) == 0 {
		return
	}

	var oldestKey string
	var oldestTime time.Time

	for key, cached := range rc.cache {
		if oldestTime.IsZero() || cached.CreatedAt.Before(oldestTime) {
			oldestKey = key
			oldestTime = cached.CreatedAt
		}
	}

	if oldestKey != "" {
		delete(rc.cache, oldestKey)
	}
}

// RouteCacheManager manages multiple route caches
type RouteCacheManager struct {
	caches      map[string]*RouteCache
	mutex       sync.RWMutex
	defaultTTL  time.Duration
	defaultSize int
}

// NewRouteCacheManager creates a new route cache manager
func NewRouteCacheManager(defaultTTL time.Duration, defaultSize int) *RouteCacheManager {
	return &RouteCacheManager{
		caches:      make(map[string]*RouteCache),
		defaultTTL:  defaultTTL,
		defaultSize: defaultSize,
	}
}

// GetCache gets or creates a cache for a specific context
func (rcm *RouteCacheManager) GetCache(context string) *RouteCache {
	rcm.mutex.RLock()
	cache, exists := rcm.caches[context]
	rcm.mutex.RUnlock()

	if exists {
		return cache
	}

	rcm.mutex.Lock()
	defer rcm.mutex.Unlock()

	// Double-check after acquiring write lock
	if cache, exists := rcm.caches[context]; exists {
		return cache
	}

	cache = NewRouteCache(rcm.defaultTTL, rcm.defaultSize)
	rcm.caches[context] = cache
	return cache
}

// ClearAll clears all caches
func (rcm *RouteCacheManager) ClearAll() {
	rcm.mutex.Lock()
	defer rcm.mutex.Unlock()

	for _, cache := range rcm.caches {
		cache.Clear()
	}
}

// GetAllStats returns statistics for all caches
func (rcm *RouteCacheManager) GetAllStats() map[string]CacheStats {
	rcm.mutex.RLock()
	defer rcm.mutex.RUnlock()

	stats := make(map[string]CacheStats)
	for context, cache := range rcm.caches {
		stats[context] = cache.GetStats()
	}
	return stats
}

// RouteFile represents a route file for caching
type RouteFile struct {
	Path      string                 `json:"path"`
	Hash      string                 `json:"hash"`
	Routes    []*CachedRoute         `json:"routes"`
	CreatedAt time.Time              `json:"created_at"`
	Metadata  map[string]interface{} `json:"metadata"`
}

// FileCacheManager manages route caching to files
type FileCacheManager struct {
	cacheDir    string
	enabled     bool
	mutex       sync.RWMutex
	compression bool
}

// NewFileCacheManager creates a new file cache manager
func NewFileCacheManager(cacheDir string, compression bool) *FileCacheManager {
	return &FileCacheManager{
		cacheDir:    cacheDir,
		enabled:     true,
		compression: compression,
	}
}

// SaveRoutes saves routes to a cache file
func (fcm *FileCacheManager) SaveRoutes(filename string, routes []*CachedRoute, metadata map[string]interface{}) error {
	if !fcm.enabled {
		return nil
	}

	fcm.mutex.Lock()
	defer fcm.mutex.Unlock()

	routeFile := &RouteFile{
		Path:      filename,
		Hash:      fcm.calculateHash(routes),
		Routes:    routes,
		CreatedAt: time.Now(),
		Metadata:  metadata,
	}

	data, err := json.MarshalIndent(routeFile, "", "  ")
	if err != nil {
		return err
	}

	cachePath := filepath.Join(fcm.cacheDir, filename+".json")
	return fcm.writeFile(cachePath, data)
}

// LoadRoutes loads routes from a cache file
func (fcm *FileCacheManager) LoadRoutes(filename string) ([]*CachedRoute, error) {
	if !fcm.enabled {
		return nil, fmt.Errorf("file cache disabled")
	}

	fcm.mutex.RLock()
	defer fcm.mutex.RUnlock()

	cachePath := filepath.Join(fcm.cacheDir, filename+".json")
	data, err := fcm.readFile(cachePath)
	if err != nil {
		return nil, err
	}

	var routeFile RouteFile
	if err := json.Unmarshal(data, &routeFile); err != nil {
		return nil, err
	}

	return routeFile.Routes, nil
}

// calculateHash calculates hash for routes
func (fcm *FileCacheManager) calculateHash(routes []*CachedRoute) string {
	// Sort routes for consistent hashing
	sortedRoutes := make([]*CachedRoute, len(routes))
	copy(sortedRoutes, routes)
	sort.Slice(sortedRoutes, func(i, j int) bool {
		return sortedRoutes[i].Method+sortedRoutes[i].Path < sortedRoutes[j].Method+sortedRoutes[j].Path
	})

	data, _ := json.Marshal(sortedRoutes)
	return fmt.Sprintf("%x", md5.Sum(data))
}

// writeFile writes data to file (with optional compression)
func (fcm *FileCacheManager) writeFile(path string, data []byte) error {
	// File writing implementation would go here
	// For now, it's a placeholder
	return nil
}

// readFile reads data from file (with optional decompression)
func (fcm *FileCacheManager) readFile(path string) ([]byte, error) {
	// File reading implementation would go here
	// For now, it's a placeholder
	return nil, fmt.Errorf("file cache not implemented")
}

// RouteCacheMiddleware creates middleware for route caching
func RouteCacheMiddleware(cache *RouteCache) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if !cache.IsEnabled() {
			ctx.Next()
			return
		}

		method := ctx.Request.Method
		path := ctx.Request.URL.Path

		// Try to get from cache
		if cached, found := cache.Get(method, path); found {
			// Set cache headers
			ctx.Header("X-Route-Cache", "HIT")
			ctx.Header("X-Route-Cache-Hash", cached.Hash)

			// Store cached route info in context
			ctx.Set("cached_route", cached)
		} else {
			ctx.Header("X-Route-Cache", "MISS")
		}

		ctx.Next()
	}
}

// CacheInvalidationMiddleware creates middleware for cache invalidation
func CacheInvalidationMiddleware(cache *RouteCache, patterns []string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()

		// Check if response indicates cache should be invalidated
		if ctx.Writer.Status() >= 200 && ctx.Writer.Status() < 300 {
			method := ctx.Request.Method
			path := ctx.Request.URL.Path

			// Check if path matches invalidation patterns
			for _, pattern := range patterns {
				if matched, _ := filepath.Match(pattern, path); matched {
					cache.Delete(method, path)
					break
				}
			}
		}
	}
}

// WarmupCache warms up the cache with common routes
func WarmupCache(cache *RouteCache, routes []Route) {
	for _, route := range routes {
		// Convert handler to string representation
		handlerName := route.Action
		if handlerName == "" {
			handlerName = "handler"
		}

		// Convert middleware to string slice
		middlewareNames := make([]string, len(route.Middleware))
		for i := range route.Middleware {
			middlewareNames[i] = fmt.Sprintf("middleware_%d", i)
		}

		// Convert parameters to map
		paramMap := make(map[string]string)
		for _, param := range route.Parameters {
			paramMap[param] = param
		}

		// Create metadata from available fields
		metadata := map[string]interface{}{
			"description": route.Description,
			"domain":      route.Domain,
			"secure":      route.Secure,
			"methods":     route.Methods,
			"defaults":    route.Defaults,
		}

		cache.Set(
			route.Method,
			route.Path,
			handlerName,
			route.Name,
			middlewareNames,
			paramMap,
			route.Constraints,
			metadata,
		)
	}
}

// CacheDebugMiddleware creates middleware for cache debugging
func CacheDebugMiddleware(cache *RouteCache) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		if ctx.Query("debug_cache") == "1" {
			stats := cache.GetStats()
			ctx.JSON(http.StatusOK, gin.H{
				"cache_stats": stats,
				"request": gin.H{
					"method": ctx.Request.Method,
					"path":   ctx.Request.URL.Path,
				},
			})
			return
		}

		ctx.Next()
	}
}

// Global cache manager instance
var globalCacheManager = NewRouteCacheManager(time.Hour, 1000)

// GetGlobalCache returns the global cache for a context
func GetGlobalCache(context string) *RouteCache {
	return globalCacheManager.GetCache(context)
}

// ClearGlobalCache clears all global caches
func ClearGlobalCache() {
	globalCacheManager.ClearAll()
}

// GetGlobalCacheStats returns statistics for all global caches
func GetGlobalCacheStats() map[string]CacheStats {
	return globalCacheManager.GetAllStats()
}

// Example usage:
//
// // Create a route cache
// cache := NewRouteCache(time.Hour, 1000)
//
// // Use cache middleware
// router.Use(RouteCacheMiddleware(cache))
//
// // Cache invalidation middleware
// router.Use(CacheInvalidationMiddleware(cache, []string{"/api/*", "/admin/*"}))
//
// // Warm up cache
// commonRoutes := []Route{
//     {Method: "GET", Path: "/", Action: "HomeController@index"},
//     {Method: "GET", Path: "/about", Action: "PageController@about"},
// }
// WarmupCache(cache, commonRoutes)
//
// // Get cache statistics
// stats := cache.GetStats()
// fmt.Printf("Cache hit rate: %.2f%%\n", stats.HitRate)
