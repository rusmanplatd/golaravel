package template

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	loggerPkg "github.com/rusman-plat-d/golaravel/internal/logger"
)

// ViewCache manages view template caching
type ViewCache struct {
	mu            sync.RWMutex
	cachePath     string
	enabled       bool
	cache         map[string]*CachedView
	checksums     map[string]string
	dependencies  map[string][]string // Template dependencies
	lastCleanup   time.Time
	cleanupTicker *time.Ticker
	logger        loggerPkg.Logger
}

// CachedView represents a cached view template
type CachedView struct {
	Name         string                 `json:"name"`
	Path         string                 `json:"path"`
	CompiledCode string                 `json:"compiled_code"`
	Checksum     string                 `json:"checksum"`
	Dependencies []string               `json:"dependencies"`
	CachedAt     time.Time              `json:"cached_at"`
	ExpiresAt    time.Time              `json:"expires_at"`
	AccessedAt   time.Time              `json:"accessed_at"`
	AccessCount  int64                  `json:"access_count"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// ViewCacheConfig represents view cache configuration
type ViewCacheConfig struct {
	Enabled         bool          `json:"enabled"`
	Path            string        `json:"path"`
	TTL             time.Duration `json:"ttl"`
	MaxSize         int64         `json:"max_size"`         // Maximum cache size in bytes
	MaxEntries      int           `json:"max_entries"`      // Maximum number of cached entries
	CleanupInterval time.Duration `json:"cleanup_interval"` // How often to clean up expired entries
	CheckChanges    bool          `json:"check_changes"`    // Whether to check for file changes
	CompressViews   bool          `json:"compress_views"`   // Whether to compress cached views
	DebugMode       bool          `json:"debug_mode"`       // Whether to enable debug mode
}

// ViewCacheStats represents cache statistics
type ViewCacheStats struct {
	Enabled     bool      `json:"enabled"`
	Entries     int       `json:"entries"`
	Size        int64     `json:"size"`
	HitRate     float64   `json:"hit_rate"`
	Hits        int64     `json:"hits"`
	Misses      int64     `json:"misses"`
	LastCleanup time.Time `json:"last_cleanup"`
	CacheDir    string    `json:"cache_dir"`
	TotalAccess int64     `json:"total_access"`
	AverageSize int64     `json:"average_size"`
	OldestEntry time.Time `json:"oldest_entry"`
	NewestEntry time.Time `json:"newest_entry"`
}

// NewViewCache creates a new view cache
func NewViewCache(config ViewCacheConfig, logger loggerPkg.Logger) *ViewCache {
	cache := &ViewCache{
		cachePath:    config.Path,
		enabled:      config.Enabled,
		cache:        make(map[string]*CachedView),
		checksums:    make(map[string]string),
		dependencies: make(map[string][]string),
		logger:       logger,
	}

	// Set default configuration
	if cache.cachePath == "" {
		cache.cachePath = "storage/cache/views"
	}

	// Ensure cache directory exists
	if err := os.MkdirAll(cache.cachePath, 0755); err != nil {
		logger.Warn("Failed to create view cache directory", loggerPkg.String("error", err.Error()))
		cache.enabled = false
	}

	// Start cleanup ticker if enabled
	if config.CleanupInterval > 0 && cache.enabled {
		cache.cleanupTicker = time.NewTicker(config.CleanupInterval)
		go cache.cleanupRoutine()
	}

	return cache
}

// IsEnabled returns whether view caching is enabled
func (c *ViewCache) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

// Enable enables view caching
func (c *ViewCache) Enable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = true
}

// Disable disables view caching
func (c *ViewCache) Disable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = false
}

// Get retrieves a cached view
func (c *ViewCache) Get(name string) (*CachedView, bool) {
	if !c.IsEnabled() {
		return nil, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	view, exists := c.cache[name]
	if !exists {
		return nil, false
	}

	// Check if view has expired
	if time.Now().After(view.ExpiresAt) {
		delete(c.cache, name)
		delete(c.checksums, name)
		c.logger.Debug("View cache entry expired", loggerPkg.String("name", name))
		return nil, false
	}

	// Update access statistics
	view.AccessedAt = time.Now()
	view.AccessCount++

	return view, true
}

// Set stores a view in cache
func (c *ViewCache) Set(name string, path string, compiledCode string, dependencies []string, ttl time.Duration) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Calculate checksum
	checksum := c.calculateChecksum(compiledCode)

	// Create cached view
	cachedView := &CachedView{
		Name:         name,
		Path:         path,
		CompiledCode: compiledCode,
		Checksum:     checksum,
		Dependencies: dependencies,
		CachedAt:     time.Now(),
		ExpiresAt:    time.Now().Add(ttl),
		AccessedAt:   time.Now(),
		AccessCount:  1,
		Metadata:     make(map[string]interface{}),
	}

	c.cache[name] = cachedView
	c.checksums[name] = checksum
	c.dependencies[name] = dependencies

	c.logger.Debug("View cached",
		loggerPkg.String("name", name),
		loggerPkg.String("path", path),
		loggerPkg.String("checksum", checksum),
		loggerPkg.Int("dependencies", len(dependencies)))
}

// Has checks if a view exists in cache
func (c *ViewCache) Has(name string) bool {
	if !c.IsEnabled() {
		return false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	view, exists := c.cache[name]
	if !exists {
		return false
	}

	// Check if expired
	return time.Now().Before(view.ExpiresAt)
}

// Delete removes a view from cache
func (c *ViewCache) Delete(name string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.cache, name)
	delete(c.checksums, name)
	delete(c.dependencies, name)

	c.logger.Debug("View cache entry deleted", loggerPkg.String("name", name))
}

// Clear clears all cached views
func (c *ViewCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache = make(map[string]*CachedView)
	c.checksums = make(map[string]string)
	c.dependencies = make(map[string][]string)

	c.logger.Info("View cache cleared")
}

// InvalidateByPath invalidates views that depend on a specific file path
func (c *ViewCache) InvalidateByPath(path string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	invalidated := []string{}

	for name, deps := range c.dependencies {
		// Check if this view depends on the changed file
		for _, dep := range deps {
			if dep == path {
				delete(c.cache, name)
				delete(c.checksums, name)
				delete(c.dependencies, name)
				invalidated = append(invalidated, name)
				break
			}
		}
	}

	if len(invalidated) > 0 {
		c.logger.Info("Views invalidated by path change",
			loggerPkg.String("path", path),
			loggerPkg.String("invalidated", strings.Join(invalidated, ", ")))
	}
}

// InvalidateByPattern invalidates views matching a pattern
func (c *ViewCache) InvalidateByPattern(pattern string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	invalidated := []string{}

	for name := range c.cache {
		matched, err := filepath.Match(pattern, name)
		if err != nil {
			c.logger.Warn("Invalid pattern for view invalidation",
				loggerPkg.String("pattern", pattern),
				loggerPkg.Any("error", err))
			continue
		}

		if matched {
			delete(c.cache, name)
			delete(c.checksums, name)
			delete(c.dependencies, name)
			invalidated = append(invalidated, name)
		}
	}

	if len(invalidated) > 0 {
		c.logger.Info("Views invalidated by pattern",
			loggerPkg.String("pattern", pattern),
			loggerPkg.String("invalidated", strings.Join(invalidated, ", ")))
	}
}

// GetStats returns cache statistics
func (c *ViewCache) GetStats() ViewCacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := ViewCacheStats{
		Enabled:     c.enabled,
		Entries:     len(c.cache),
		CacheDir:    c.cachePath,
		LastCleanup: c.lastCleanup,
	}

	if len(c.cache) == 0 {
		return stats
	}

	var totalSize int64
	var totalAccess int64
	var oldest, newest time.Time

	for _, view := range c.cache {
		size := int64(len(view.CompiledCode))
		totalSize += size
		totalAccess += view.AccessCount

		if oldest.IsZero() || view.CachedAt.Before(oldest) {
			oldest = view.CachedAt
		}
		if newest.IsZero() || view.CachedAt.After(newest) {
			newest = view.CachedAt
		}
	}

	stats.Size = totalSize
	stats.TotalAccess = totalAccess
	stats.AverageSize = totalSize / int64(len(c.cache))
	stats.OldestEntry = oldest
	stats.NewestEntry = newest

	return stats
}

// Cleanup removes expired entries
func (c *ViewCache) Cleanup() {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	removed := []string{}

	for name, view := range c.cache {
		if now.After(view.ExpiresAt) {
			delete(c.cache, name)
			delete(c.checksums, name)
			delete(c.dependencies, name)
			removed = append(removed, name)
		}
	}

	c.lastCleanup = now

	if len(removed) > 0 {
		c.logger.Info("View cache cleanup completed",
			loggerPkg.Int("removed", len(removed)),
			loggerPkg.String("views", strings.Join(removed, ", ")))
	}
}

// cleanupRoutine runs periodic cleanup
func (c *ViewCache) cleanupRoutine() {
	for range c.cleanupTicker.C {
		c.Cleanup()
	}
}

// Stop stops the cleanup routine
func (c *ViewCache) Stop() {
	if c.cleanupTicker != nil {
		c.cleanupTicker.Stop()
	}
}

// SaveToDisk saves cache to disk
func (c *ViewCache) SaveToDisk() error {
	if !c.IsEnabled() {
		return nil
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	cacheFile := filepath.Join(c.cachePath, "views.cache")

	// Create cache manifest
	manifest := map[string]interface{}{
		"version":      "1.0",
		"generated_at": time.Now(),
		"entries":      len(c.cache),
		"views":        c.cache,
	}

	// Marshal to JSON
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal view cache: %w", err)
	}

	// Write to file
	if err := os.WriteFile(cacheFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write view cache file: %w", err)
	}

	c.logger.Info("View cache saved to disk",
		loggerPkg.String("file", cacheFile),
		loggerPkg.Int("entries", len(c.cache)))

	return nil
}

// LoadFromDisk loads cache from disk
func (c *ViewCache) LoadFromDisk() error {
	if !c.IsEnabled() {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	cacheFile := filepath.Join(c.cachePath, "views.cache")

	// Check if cache file exists
	if _, err := os.Stat(cacheFile); os.IsNotExist(err) {
		c.logger.Debug("No view cache file found, starting fresh")
		return nil
	}

	// Read cache file
	data, err := os.ReadFile(cacheFile)
	if err != nil {
		return fmt.Errorf("failed to read view cache file: %w", err)
	}

	// Parse cache manifest
	var manifest map[string]interface{}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("failed to parse view cache manifest: %w", err)
	}

	// Extract views
	if viewsData, ok := manifest["views"]; ok {
		viewsJSON, err := json.Marshal(viewsData)
		if err != nil {
			return fmt.Errorf("failed to marshal views data: %w", err)
		}

		var views map[string]*CachedView
		if err := json.Unmarshal(viewsJSON, &views); err != nil {
			return fmt.Errorf("failed to unmarshal views: %w", err)
		}

		// Load non-expired views
		now := time.Now()
		loadedCount := 0

		for name, view := range views {
			if now.Before(view.ExpiresAt) {
				c.cache[name] = view
				c.checksums[name] = view.Checksum
				c.dependencies[name] = view.Dependencies
				loadedCount++
			}
		}

		c.logger.Info("View cache loaded from disk",
			loggerPkg.String("file", cacheFile),
			loggerPkg.Int("total", len(views)),
			loggerPkg.Int("loaded", loadedCount))
	}

	return nil
}

// calculateChecksum calculates MD5 checksum for content
func (c *ViewCache) calculateChecksum(content string) string {
	hash := md5.New()
	hash.Write([]byte(content))
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// calculateFileChecksum calculates MD5 checksum for a file
func (c *ViewCache) calculateFileChecksum(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := md5.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return fmt.Sprintf("%x", hash.Sum(nil)), nil
}

// ViewCacheManager manages multiple view caches
type ViewCacheManager struct {
	caches map[string]*ViewCache
	mu     sync.RWMutex
	logger loggerPkg.Logger
}

// NewViewCacheManager creates a new view cache manager
func NewViewCacheManager(logger loggerPkg.Logger) *ViewCacheManager {
	return &ViewCacheManager{
		caches: make(map[string]*ViewCache),
		logger: logger,
	}
}

// GetCache returns a named cache instance
func (m *ViewCacheManager) GetCache(name string, config ViewCacheConfig) *ViewCache {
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

	cache = NewViewCache(config, m.logger)
	m.caches[name] = cache

	return cache
}

// ClearAll clears all caches
func (m *ViewCacheManager) ClearAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		cache.Clear()
		m.logger.Info("View cache cleared", loggerPkg.String("name", name))
	}
}

// StopAll stops all cache cleanup routines
func (m *ViewCacheManager) StopAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		cache.Stop()
		m.logger.Info("View cache stopped", loggerPkg.String("name", name))
	}
}

// GetAllStats returns statistics for all caches
func (m *ViewCacheManager) GetAllStats() map[string]ViewCacheStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[string]ViewCacheStats)

	for name, cache := range m.caches {
		stats[name] = cache.GetStats()
	}

	return stats
}

// SaveAll saves all caches to disk
func (m *ViewCacheManager) SaveAll() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		if err := cache.SaveToDisk(); err != nil {
			m.logger.Error("Failed to save view cache",
				loggerPkg.String("name", name),
				loggerPkg.Any("error", err))
			return err
		}
	}

	return nil
}

// LoadAll loads all caches from disk
func (m *ViewCacheManager) LoadAll() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		if err := cache.LoadFromDisk(); err != nil {
			m.logger.Error("Failed to load view cache",
				loggerPkg.String("name", name),
				loggerPkg.Any("error", err))
			return err
		}
	}

	return nil
}
