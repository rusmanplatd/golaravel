package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// DatabaseCache implements cache using database storage
type DatabaseCache struct {
	db         *gorm.DB
	table      string
	prefix     string
	ttl        time.Duration
	connection string
}

// CacheEntry represents a cache entry in the database
type CacheEntry struct {
	Key       string    `gorm:"primaryKey;size:255"`
	Value     string    `gorm:"type:text"`
	ExpiresAt time.Time `gorm:"index"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

// NewDatabaseCache creates a new database cache instance
func NewDatabaseCache(db *gorm.DB, table, prefix string, defaultTTL time.Duration) (*DatabaseCache, error) {
	cache := &DatabaseCache{
		db:     db,
		table:  table,
		prefix: prefix,
		ttl:    defaultTTL,
	}

	// Create table if it doesn't exist
	if err := cache.createTable(); err != nil {
		return nil, fmt.Errorf("failed to create cache table: %w", err)
	}

	return cache, nil
}

// createTable creates the cache table if it doesn't exist
func (c *DatabaseCache) createTable() error {
	// Set table name
	if c.table == "" {
		c.table = "cache"
	}

	// Create table with custom name
	return c.db.Table(c.table).AutoMigrate(&CacheEntry{})
}

// buildKey builds a cache key with prefix
func (c *DatabaseCache) buildKey(key string) string {
	if c.prefix != "" {
		return fmt.Sprintf("%s:%s", c.prefix, key)
	}
	return key
}

// Get retrieves a value from the cache
func (c *DatabaseCache) Get(ctx context.Context, key string) (interface{}, error) {
	fullKey := c.buildKey(key)

	var entry CacheEntry
	err := c.db.WithContext(ctx).Table(c.table).Where("key = ?", fullKey).First(&entry).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("key not found")
		}
		return nil, err
	}

	// Check if expired
	if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
		// Delete expired entry
		c.db.WithContext(ctx).Table(c.table).Where("key = ?", fullKey).Delete(&CacheEntry{})
		return nil, fmt.Errorf("key not found")
	}

	// Try to unmarshal as JSON
	var result interface{}
	if err := json.Unmarshal([]byte(entry.Value), &result); err != nil {
		// If JSON unmarshal fails, return as string
		return entry.Value, nil
	}

	return result, nil
}

// Set stores a value in the cache with TTL
func (c *DatabaseCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	fullKey := c.buildKey(key)

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	// Marshal value to JSON
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	entry := CacheEntry{
		Key:       fullKey,
		Value:     string(data),
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	// Use ON CONFLICT DO UPDATE for PostgreSQL or equivalent for other databases
	return c.db.WithContext(ctx).Table(c.table).Save(&entry).Error
}

// Delete removes a value from the cache
func (c *DatabaseCache) Delete(ctx context.Context, key string) error {
	fullKey := c.buildKey(key)
	return c.db.WithContext(ctx).Table(c.table).Where("key = ?", fullKey).Delete(&CacheEntry{}).Error
}

// Clear removes all values from the cache
func (c *DatabaseCache) Clear(ctx context.Context) error {
	pattern := c.buildKey("%")
	return c.db.WithContext(ctx).Table(c.table).Where("key LIKE ?", pattern).Delete(&CacheEntry{}).Error
}

// Has checks if a key exists in the cache
func (c *DatabaseCache) Has(ctx context.Context, key string) bool {
	fullKey := c.buildKey(key)

	var count int64
	err := c.db.WithContext(ctx).Table(c.table).Where("key = ? AND (expires_at IS NULL OR expires_at > ?)", fullKey, time.Now()).Count(&count).Error
	return err == nil && count > 0
}

// Remember gets or sets a value using a callback
func (c *DatabaseCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	// Try to get existing value
	if value, err := c.Get(ctx, key); err == nil {
		return value, nil
	}

	// Call callback to get new value
	value, err := callback()
	if err != nil {
		return nil, err
	}

	// Store the new value
	if err := c.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Forever stores a value without expiration
func (c *DatabaseCache) Forever(ctx context.Context, key string, value interface{}) error {
	return c.Set(ctx, key, value, 0)
}

// Forget removes a value from the cache (alias for Delete)
func (c *DatabaseCache) Forget(ctx context.Context, key string) error {
	return c.Delete(ctx, key)
}

// Flush removes all values from the cache (alias for Clear)
func (c *DatabaseCache) Flush(ctx context.Context) error {
	return c.Clear(ctx)
}

// Increment increments a numeric value
func (c *DatabaseCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	fullKey := c.buildKey(key)

	// Use database-specific increment operation
	var newValue int64
	err := c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var entry CacheEntry
		err := tx.Table(c.table).Where("key = ?", fullKey).First(&entry).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				// Key doesn't exist, create with initial value
				newValue = value
				return c.Set(ctx, key, newValue, c.ttl)
			}
			return err
		}

		// Check if expired
		if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
			// Expired, create with initial value
			newValue = value
			return c.Set(ctx, key, newValue, c.ttl)
		}

		// Parse current value
		var currentValue int64
		if err := json.Unmarshal([]byte(entry.Value), &currentValue); err != nil {
			return fmt.Errorf("value is not numeric")
		}

		// Increment
		newValue = currentValue + value
		return c.Set(ctx, key, newValue, c.ttl)
	})

	return newValue, err
}

// Decrement decrements a numeric value
func (c *DatabaseCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return c.Increment(ctx, key, -value)
}

// Many retrieves multiple values
func (c *DatabaseCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	fullKeys := make([]string, len(keys))
	for i, key := range keys {
		fullKeys[i] = c.buildKey(key)
	}

	var entries []CacheEntry
	err := c.db.WithContext(ctx).Table(c.table).Where("key IN ? AND (expires_at IS NULL OR expires_at > ?)", fullKeys, time.Now()).Find(&entries).Error
	if err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	keyMap := make(map[string]string) // fullKey -> originalKey
	for i, key := range keys {
		keyMap[fullKeys[i]] = key
	}

	for _, entry := range entries {
		originalKey := keyMap[entry.Key]

		// Try to unmarshal as JSON
		var value interface{}
		if err := json.Unmarshal([]byte(entry.Value), &value); err != nil {
			value = entry.Value
		}

		result[originalKey] = value
	}

	return result, nil
}

// PutMany stores multiple values
func (c *DatabaseCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	if len(items) == 0 {
		return nil
	}

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	entries := make([]CacheEntry, 0, len(items))
	for key, value := range items {
		fullKey := c.buildKey(key)

		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value for key %s: %w", key, err)
		}

		entries = append(entries, CacheEntry{
			Key:       fullKey,
			Value:     string(data),
			ExpiresAt: expiresAt,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		})
	}

	// Batch insert/update
	return c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, entry := range entries {
			if err := tx.Table(c.table).Save(&entry).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// Tags returns a tagged cache instance
func (c *DatabaseCache) Tags(tags ...string) TaggedCache {
	return &TaggedDatabaseCache{
		cache: c,
		tags:  tags,
	}
}

// TaggedDatabaseCache implements tagged cache for database storage
type TaggedDatabaseCache struct {
	cache *DatabaseCache
	tags  []string
}

// CacheTag represents a cache tag entry in the database
type CacheTag struct {
	Key       string `gorm:"primaryKey;size:255"`
	Tag       string `gorm:"primaryKey;size:100;index"`
	CreatedAt time.Time
}

// ensureTagTable creates the cache tags table if it doesn't exist
func (t *TaggedDatabaseCache) ensureTagTable() error {
	return t.cache.db.Table(t.cache.table + "_tags").AutoMigrate(&CacheTag{})
}

// buildTaggedKey builds a tagged cache key
func (t *TaggedDatabaseCache) buildTaggedKey(key string) string {
	tagPrefix := strings.Join(t.tags, ":")
	return fmt.Sprintf("tag:%s:%s", tagPrefix, key)
}

// Get retrieves a value from the tagged cache
func (t *TaggedDatabaseCache) Get(ctx context.Context, key string) (interface{}, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Get(ctx, taggedKey)
}

// Set stores a value in the tagged cache
func (t *TaggedDatabaseCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	taggedKey := t.buildTaggedKey(key)

	// Store the value
	if err := t.cache.Set(ctx, taggedKey, value, ttl); err != nil {
		return err
	}

	// Ensure tag table exists
	if err := t.ensureTagTable(); err != nil {
		return err
	}

	// Store tag associations
	for _, tag := range t.tags {
		tagEntry := CacheTag{
			Key:       taggedKey,
			Tag:       tag,
			CreatedAt: time.Now(),
		}

		// Insert or ignore if exists
		t.cache.db.WithContext(ctx).Table(t.cache.table + "_tags").Save(&tagEntry)
	}

	return nil
}

// Delete removes a value from the tagged cache
func (t *TaggedDatabaseCache) Delete(ctx context.Context, key string) error {
	taggedKey := t.buildTaggedKey(key)

	// Remove tag associations
	t.cache.db.WithContext(ctx).Table(t.cache.table+"_tags").Where("key = ?", taggedKey).Delete(&CacheTag{})

	return t.cache.Delete(ctx, taggedKey)
}

// Clear removes all values from the tagged cache
func (t *TaggedDatabaseCache) Clear(ctx context.Context) error {
	return t.FlushTags(ctx, t.tags...)
}

// Has checks if a key exists in the tagged cache
func (t *TaggedDatabaseCache) Has(ctx context.Context, key string) bool {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Has(ctx, taggedKey)
}

// Remember gets or sets a value using a callback
func (t *TaggedDatabaseCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	// Try to get existing value
	if value, err := t.Get(ctx, key); err == nil {
		return value, nil
	}

	// Call callback to get new value
	value, err := callback()
	if err != nil {
		return nil, err
	}

	// Store the new value
	if err := t.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Forever stores a value without expiration
func (t *TaggedDatabaseCache) Forever(ctx context.Context, key string, value interface{}) error {
	return t.Set(ctx, key, value, 0)
}

// Forget removes a value from the tagged cache
func (t *TaggedDatabaseCache) Forget(ctx context.Context, key string) error {
	return t.Delete(ctx, key)
}

// Flush removes all values from the tagged cache
func (t *TaggedDatabaseCache) Flush(ctx context.Context) error {
	return t.Clear(ctx)
}

// Increment increments a numeric value
func (t *TaggedDatabaseCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Increment(ctx, taggedKey, value)
}

// Decrement decrements a numeric value
func (t *TaggedDatabaseCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Decrement(ctx, taggedKey, value)
}

// Many retrieves multiple values
func (t *TaggedDatabaseCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	taggedKeys := make([]string, len(keys))
	for i, key := range keys {
		taggedKeys[i] = t.buildTaggedKey(key)
	}

	values, err := t.cache.Many(ctx, taggedKeys)
	if err != nil {
		return nil, err
	}

	// Map back to original keys
	result := make(map[string]interface{})
	for i, key := range keys {
		taggedKey := taggedKeys[i]
		if value, exists := values[taggedKey]; exists {
			result[key] = value
		}
	}

	return result, nil
}

// PutMany stores multiple values
func (t *TaggedDatabaseCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	taggedItems := make(map[string]interface{})
	for key, value := range items {
		taggedKey := t.buildTaggedKey(key)
		taggedItems[taggedKey] = value
	}

	if err := t.cache.PutMany(ctx, taggedItems, ttl); err != nil {
		return err
	}

	// Ensure tag table exists
	if err := t.ensureTagTable(); err != nil {
		return err
	}

	// Store tag associations
	for _, tag := range t.tags {
		for taggedKey := range taggedItems {
			tagEntry := CacheTag{
				Key:       taggedKey,
				Tag:       tag,
				CreatedAt: time.Now(),
			}

			t.cache.db.WithContext(ctx).Table(t.cache.table + "_tags").Save(&tagEntry)
		}
	}

	return nil
}

// Tags returns a tagged cache instance with additional tags
func (t *TaggedDatabaseCache) Tags(tags ...string) TaggedCache {
	allTags := append(t.tags, tags...)
	return &TaggedDatabaseCache{
		cache: t.cache,
		tags:  allTags,
	}
}

// FlushTags removes all values with the given tags
func (t *TaggedDatabaseCache) FlushTags(ctx context.Context, tags ...string) error {
	if err := t.ensureTagTable(); err != nil {
		return err
	}

	for _, tag := range tags {
		// Get all keys with this tag
		var tagEntries []CacheTag
		err := t.cache.db.WithContext(ctx).Table(t.cache.table+"_tags").Where("tag = ?", tag).Find(&tagEntries).Error
		if err != nil {
			return err
		}

		if len(tagEntries) > 0 {
			keys := make([]string, len(tagEntries))
			for i, entry := range tagEntries {
				keys[i] = entry.Key
			}

			// Delete all keys
			if err := t.cache.db.WithContext(ctx).Table(t.cache.table).Where("key IN ?", keys).Delete(&CacheEntry{}).Error; err != nil {
				return err
			}
		}

		// Delete tag associations
		if err := t.cache.db.WithContext(ctx).Table(t.cache.table+"_tags").Where("tag = ?", tag).Delete(&CacheTag{}).Error; err != nil {
			return err
		}
	}

	return nil
}

// Add stores a value only if the key doesn't exist with tags
func (t *TaggedDatabaseCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	taggedKey := t.buildTaggedKey(key)

	// Check if key already exists
	if t.cache.Has(ctx, taggedKey) {
		return false, nil
	}

	// Set the value
	return true, t.Set(ctx, key, value, ttl)
}

// Pull retrieves and removes a value from the cache
func (t *TaggedDatabaseCache) Pull(ctx context.Context, key string) (interface{}, error) {
	value, err := t.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	// Remove the key
	t.Delete(ctx, key)
	return value, nil
}

// Put stores a value in the cache (alias for Set)
func (t *TaggedDatabaseCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return t.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (t *TaggedDatabaseCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return t.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (t *TaggedDatabaseCache) Missing(ctx context.Context, key string) bool {
	return !t.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (t *TaggedDatabaseCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
	// Try to get existing value
	if existingValue, err := t.Get(ctx, key); err == nil {
		return existingValue, nil
	}

	// Set the new value
	if err := t.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Lock creates a cache lock
func (t *TaggedDatabaseCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("tagged_database_cache_%d", time.Now().UnixNano())
	return NewCacheLock(t, lockKey, owner, ttl), nil
}

// CleanupExpired removes expired cache entries
func (c *DatabaseCache) CleanupExpired(ctx context.Context) error {
	return c.db.WithContext(ctx).Table(c.table).Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).Delete(&CacheEntry{}).Error
}

// GetStats returns database cache statistics
func (c *DatabaseCache) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})
	stats["type"] = "database"
	stats["table"] = c.table
	stats["prefix"] = c.prefix
	stats["default_ttl"] = c.ttl

	// Total entries
	var totalCount int64
	c.db.Table(c.table).Count(&totalCount)
	stats["total_entries"] = totalCount

	// Expired entries
	var expiredCount int64
	c.db.Table(c.table).Where("expires_at IS NOT NULL AND expires_at < ?", time.Now()).Count(&expiredCount)
	stats["expired_entries"] = expiredCount

	// Active entries
	stats["active_entries"] = totalCount - expiredCount

	return stats
}

// Add stores a value only if the key doesn't exist
func (c *DatabaseCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	fullKey := c.buildKey(key)

	// Check if key already exists and is not expired
	var count int64
	err := c.db.WithContext(ctx).Table(c.table).Where("key = ? AND (expires_at IS NULL OR expires_at > ?)", fullKey, time.Now()).Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to check key existence: %w", err)
	}

	if count > 0 {
		return false, nil // Key already exists
	}

	// Set the value
	err = c.Set(ctx, key, value, ttl)
	if err != nil {
		return false, err
	}

	return true, nil
}

// Pull retrieves and removes a value from the cache
func (c *DatabaseCache) Pull(ctx context.Context, key string) (interface{}, error) {
	value, err := c.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	// Remove the key
	c.Delete(ctx, key)
	return value, nil
}

// Put stores a value in the cache (alias for Set)
func (c *DatabaseCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (c *DatabaseCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return c.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (c *DatabaseCache) Missing(ctx context.Context, key string) bool {
	return !c.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (c *DatabaseCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
	// Try to get existing value
	if existingValue, err := c.Get(ctx, key); err == nil {
		return existingValue, nil
	}

	// Set the new value
	if err := c.Set(ctx, key, value, ttl); err != nil {
		return nil, err
	}

	return value, nil
}

// Lock creates a cache lock
func (c *DatabaseCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("database_cache_%d", time.Now().UnixNano())
	return NewCacheLock(c, lockKey, owner, ttl), nil
}

// GetPrefix returns the cache prefix
func (c *DatabaseCache) GetPrefix() string {
	return c.prefix
}

// GetStats returns cache statistics
func (t *TaggedDatabaseCache) GetStats() map[string]interface{} {
	stats := t.cache.GetStats()
	stats["tags"] = t.tags
	return stats
}

// GetTags returns the current tags
func (t *TaggedDatabaseCache) GetTags() []string {
	return t.tags
}

// GetPrefix returns the cache prefix
func (t *TaggedDatabaseCache) GetPrefix() string {
	return t.cache.prefix
}
