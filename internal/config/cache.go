package config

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

// ConfigCache manages configuration caching
type ConfigCache struct {
	mu           sync.RWMutex
	cachePath    string
	cacheFile    string
	enabled      bool
	cache        map[string]interface{}
	checksums    map[string]string
	lastModified time.Time
	logger       loggerPkg.Logger
}

// CacheConfig represents cache configuration
type CacheConfig struct {
	Enabled     bool   `json:"enabled"`
	Path        string `json:"path"`
	TTL         int    `json:"ttl"`          // Time to live in seconds
	AutoRefresh bool   `json:"auto_refresh"` // Auto refresh when files change
}

// CachedConfig represents a cached configuration entry
type CachedConfig struct {
	Key          string                 `json:"key"`
	Value        interface{}            `json:"value"`
	Checksum     string                 `json:"checksum"`
	CachedAt     time.Time              `json:"cached_at"`
	ExpiresAt    time.Time              `json:"expires_at"`
	Dependencies []string               `json:"dependencies"` // Config files this depends on
	Metadata     map[string]interface{} `json:"metadata"`
}

// CacheManifest represents the cache manifest file
type CacheManifest struct {
	Version     string                   `json:"version"`
	GeneratedAt time.Time                `json:"generated_at"`
	Configs     map[string]*CachedConfig `json:"configs"`
	Files       map[string]FileInfo      `json:"files"`
	Environment string                   `json:"environment"`
	Checksum    string                   `json:"checksum"`
}

// FileInfo represents cached file information
type FileInfo struct {
	Path         string    `json:"path"`
	Size         int64     `json:"size"`
	ModTime      time.Time `json:"mod_time"`
	Checksum     string    `json:"checksum"`
	Dependencies []string  `json:"dependencies"`
}

// Helper function to create a strings field
func stringsField(key string, values []string) loggerPkg.Field {
	return loggerPkg.String(key, strings.Join(values, ", "))
}

// NewConfigCache creates a new configuration cache
func NewConfigCache(cachePath string, logger loggerPkg.Logger) *ConfigCache {
	cache := &ConfigCache{
		cachePath: cachePath,
		cacheFile: filepath.Join(cachePath, "config.cache"),
		enabled:   true,
		cache:     make(map[string]interface{}),
		checksums: make(map[string]string),
		logger:    logger,
	}

	// Ensure cache directory exists
	if err := os.MkdirAll(cachePath, 0755); err != nil {
		logger.Warn("Failed to create cache directory", loggerPkg.String("error", err.Error()))
		cache.enabled = false
	}

	return cache
}

// IsEnabled returns whether caching is enabled
func (c *ConfigCache) IsEnabled() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.enabled
}

// Enable enables configuration caching
func (c *ConfigCache) Enable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = true
}

// Disable disables configuration caching
func (c *ConfigCache) Disable() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.enabled = false
}

// Get retrieves a cached configuration value
func (c *ConfigCache) Get(key string) (interface{}, bool) {
	if !c.IsEnabled() {
		return nil, false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	value, exists := c.cache[key]
	return value, exists
}

// Set stores a configuration value in cache
func (c *ConfigCache) Set(key string, value interface{}, dependencies []string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = value

	// Calculate checksum for the value
	checksum := c.calculateValueChecksum(value)
	c.checksums[key] = checksum

	c.logger.Debug("Configuration cached",
		loggerPkg.String("key", key),
		loggerPkg.String("checksum", checksum),
		stringsField("dependencies", dependencies))
}

// Has checks if a configuration key exists in cache
func (c *ConfigCache) Has(key string) bool {
	if !c.IsEnabled() {
		return false
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	_, exists := c.cache[key]
	return exists
}

// Delete removes a configuration key from cache
func (c *ConfigCache) Delete(key string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	delete(c.cache, key)
	delete(c.checksums, key)
}

// Clear clears all cached configurations
func (c *ConfigCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache = make(map[string]interface{})
	c.checksums = make(map[string]string)
	c.lastModified = time.Time{}

	c.logger.Info("Configuration cache cleared")
}

// Load loads cached configurations from disk
func (c *ConfigCache) Load() error {
	if !c.IsEnabled() {
		return nil
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Check if cache file exists
	if _, err := os.Stat(c.cacheFile); os.IsNotExist(err) {
		c.logger.Debug("No cache file found, starting fresh")
		return nil
	}

	// Read cache file
	data, err := os.ReadFile(c.cacheFile)
	if err != nil {
		return fmt.Errorf("failed to read cache file: %w", err)
	}

	// Parse cache manifest
	var manifest CacheManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return fmt.Errorf("failed to parse cache manifest: %w", err)
	}

	// Validate cache integrity
	if !c.validateCacheIntegrity(&manifest) {
		c.logger.Warn("Cache integrity validation failed, clearing cache")
		c.Clear()
		return nil
	}

	// Load cached configurations
	for key, cachedConfig := range manifest.Configs {
		// Check if cache entry has expired
		if time.Now().After(cachedConfig.ExpiresAt) {
			c.logger.Debug("Cache entry expired", loggerPkg.String("key", key))
			continue
		}

		// Check if dependencies have changed
		if c.dependenciesChanged(cachedConfig.Dependencies) {
			c.logger.Debug("Cache dependencies changed", loggerPkg.String("key", key))
			continue
		}

		c.cache[key] = cachedConfig.Value
		c.checksums[key] = cachedConfig.Checksum
	}

	c.lastModified = manifest.GeneratedAt

	c.logger.Info("Configuration cache loaded",
		loggerPkg.Int("entries", len(c.cache)),
		loggerPkg.Time("generated_at", manifest.GeneratedAt))

	return nil
}

// Save saves cached configurations to disk
func (c *ConfigCache) Save() error {
	if !c.IsEnabled() {
		return nil
	}

	c.mu.RLock()
	defer c.mu.RUnlock()

	// Create cache manifest
	manifest := &CacheManifest{
		Version:     "1.0",
		GeneratedAt: time.Now(),
		Configs:     make(map[string]*CachedConfig),
		Files:       make(map[string]FileInfo),
		Environment: os.Getenv("APP_ENV"),
	}

	// Add cached configurations
	for key, value := range c.cache {
		cachedConfig := &CachedConfig{
			Key:       key,
			Value:     value,
			Checksum:  c.checksums[key],
			CachedAt:  time.Now(),
			ExpiresAt: time.Now().Add(24 * time.Hour), // Default TTL: 24 hours
			Metadata:  make(map[string]interface{}),
		}

		manifest.Configs[key] = cachedConfig
	}

	// Calculate manifest checksum
	manifest.Checksum = c.calculateManifestChecksum(manifest)

	// Marshal to JSON
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal cache manifest: %w", err)
	}

	// Write to cache file
	if err := os.WriteFile(c.cacheFile, data, 0644); err != nil {
		return fmt.Errorf("failed to write cache file: %w", err)
	}

	c.logger.Info("Configuration cache saved",
		loggerPkg.Int("entries", len(c.cache)),
		loggerPkg.String("file", c.cacheFile))

	return nil
}

// Invalidate invalidates cache entries based on file changes
func (c *ConfigCache) Invalidate(filePaths []string) {
	if !c.IsEnabled() {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	invalidatedKeys := []string{}

	// Check each cached entry for dependencies on changed files
	for key, value := range c.cache {
		// For now, invalidate all entries when any config file changes
		// In a more sophisticated implementation, we'd track dependencies
		_ = value
		delete(c.cache, key)
		delete(c.checksums, key)
		invalidatedKeys = append(invalidatedKeys, key)
	}

	if len(invalidatedKeys) > 0 {
		c.logger.Info("Configuration cache invalidated",
			stringsField("files", filePaths),
			stringsField("keys", invalidatedKeys))
	}
}

// GetStats returns cache statistics
func (c *ConfigCache) GetStats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := map[string]interface{}{
		"enabled":       c.enabled,
		"entries":       len(c.cache),
		"cache_file":    c.cacheFile,
		"last_modified": c.lastModified,
	}

	if c.enabled {
		// Calculate cache file size
		if info, err := os.Stat(c.cacheFile); err == nil {
			stats["file_size"] = info.Size()
			stats["file_mod_time"] = info.ModTime()
		}
	}

	return stats
}

// validateCacheIntegrity validates the integrity of cached data
func (c *ConfigCache) validateCacheIntegrity(manifest *CacheManifest) bool {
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

// dependenciesChanged checks if any dependencies have changed
func (c *ConfigCache) dependenciesChanged(dependencies []string) bool {
	for _, dep := range dependencies {
		if info, err := os.Stat(dep); err == nil {
			// For now, just check if file exists
			// In a more sophisticated implementation, we'd check modification times
			_ = info
		} else {
			// Dependency file doesn't exist anymore
			return true
		}
	}
	return false
}

// calculateValueChecksum calculates checksum for a configuration value
func (c *ConfigCache) calculateValueChecksum(value interface{}) string {
	data, err := json.Marshal(value)
	if err != nil {
		return ""
	}

	hash := md5.New()
	hash.Write(data)
	return fmt.Sprintf("%x", hash.Sum(nil))
}

// calculateManifestChecksum calculates checksum for the manifest
func (c *ConfigCache) calculateManifestChecksum(manifest *CacheManifest) string {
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

// ConfigCacheManager manages multiple config caches
type ConfigCacheManager struct {
	caches map[string]*ConfigCache
	mu     sync.RWMutex
	logger loggerPkg.Logger
}

// NewConfigCacheManager creates a new config cache manager
func NewConfigCacheManager(logger loggerPkg.Logger) *ConfigCacheManager {
	return &ConfigCacheManager{
		caches: make(map[string]*ConfigCache),
		logger: logger,
	}
}

// GetCache returns a named cache instance
func (m *ConfigCacheManager) GetCache(name string) *ConfigCache {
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

	cachePath := filepath.Join("storage", "cache", "config", name)
	cache = NewConfigCache(cachePath, m.logger)
	m.caches[name] = cache

	return cache
}

// ClearAll clears all caches
func (m *ConfigCacheManager) ClearAll() {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		cache.Clear()
		m.logger.Info("Cache cleared", loggerPkg.String("name", name))
	}
}

// SaveAll saves all caches
func (m *ConfigCacheManager) SaveAll() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		if err := cache.Save(); err != nil {
			m.logger.Error("Failed to save cache",
				loggerPkg.String("name", name),
				loggerPkg.Any("error", err))
			return err
		}
	}

	return nil
}

// LoadAll loads all caches
func (m *ConfigCacheManager) LoadAll() error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for name, cache := range m.caches {
		if err := cache.Load(); err != nil {
			m.logger.Error("Failed to load cache",
				loggerPkg.String("name", name),
				loggerPkg.Any("error", err))
			return err
		}
	}

	return nil
}

// GetAllStats returns statistics for all caches
func (m *ConfigCacheManager) GetAllStats() map[string]interface{} {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := make(map[string]interface{})

	for name, cache := range m.caches {
		stats[name] = cache.GetStats()
	}

	return stats
}

// Helper functions for file operations

// calculateFileChecksum calculates MD5 checksum of a file
func calculateFileChecksum(filePath string) (string, error) {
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

// getFileInfo gets file information for caching
func getFileInfo(filePath string) (*FileInfo, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}

	checksum, err := calculateFileChecksum(filePath)
	if err != nil {
		return nil, err
	}

	return &FileInfo{
		Path:     filePath,
		Size:     info.Size(),
		ModTime:  info.ModTime(),
		Checksum: checksum,
	}, nil
}
