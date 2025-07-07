package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/bradfitz/gomemcache/memcache"
)

// MemcachedCache implements cache using Memcached
type MemcachedCache struct {
	client *memcache.Client
	prefix string
	ttl    time.Duration
}

// MemcachedConfig represents Memcached cache configuration
type MemcachedConfig struct {
	Servers []string `json:"servers"`
	Timeout int      `json:"timeout"` // in seconds
}

// NewMemcachedCache creates a new Memcached cache instance
func NewMemcachedCache(config MemcachedConfig, prefix string, defaultTTL time.Duration) (*MemcachedCache, error) {
	if len(config.Servers) == 0 {
		config.Servers = []string{"localhost:11211"}
	}

	client := memcache.New(config.Servers...)

	if config.Timeout > 0 {
		client.Timeout = time.Duration(config.Timeout) * time.Second
	}

	// Test connection
	if err := client.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to Memcached: %w", err)
	}

	return &MemcachedCache{
		client: client,
		prefix: prefix,
		ttl:    defaultTTL,
	}, nil
}

// buildKey builds a cache key with prefix
func (c *MemcachedCache) buildKey(key string) string {
	if c.prefix != "" {
		return fmt.Sprintf("%s:%s", c.prefix, key)
	}
	return key
}

// Get retrieves a value from the cache
func (c *MemcachedCache) Get(ctx context.Context, key string) (interface{}, error) {
	fullKey := c.buildKey(key)

	item, err := c.client.Get(fullKey)
	if err != nil {
		if err == memcache.ErrCacheMiss {
			return nil, fmt.Errorf("key not found")
		}
		return nil, err
	}

	// Try to unmarshal as JSON
	var result interface{}
	if err := json.Unmarshal(item.Value, &result); err != nil {
		// If JSON unmarshal fails, return as string
		return string(item.Value), nil
	}

	return result, nil
}

// Set stores a value in the cache with TTL
func (c *MemcachedCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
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

	item := &memcache.Item{
		Key:   fullKey,
		Value: data,
	}

	if ttl > 0 {
		item.Expiration = int32(ttl.Seconds())
	}

	return c.client.Set(item)
}

// Delete removes a value from the cache
func (c *MemcachedCache) Delete(ctx context.Context, key string) error {
	fullKey := c.buildKey(key)
	return c.client.Delete(fullKey)
}

// Clear removes all values from the cache
func (c *MemcachedCache) Clear(ctx context.Context) error {
	// Memcached doesn't support prefix-based deletion
	// We need to use FlushAll which clears everything
	return c.client.FlushAll()
}

// Has checks if a key exists in the cache
func (c *MemcachedCache) Has(ctx context.Context, key string) bool {
	_, err := c.Get(ctx, key)
	return err == nil
}

// Remember gets or sets a value using a callback
func (c *MemcachedCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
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
func (c *MemcachedCache) Forever(ctx context.Context, key string, value interface{}) error {
	return c.Set(ctx, key, value, 0)
}

// Forget removes a value from the cache (alias for Delete)
func (c *MemcachedCache) Forget(ctx context.Context, key string) error {
	return c.Delete(ctx, key)
}

// Flush removes all values from the cache (alias for Clear)
func (c *MemcachedCache) Flush(ctx context.Context) error {
	return c.Clear(ctx)
}

// Increment increments a numeric value
func (c *MemcachedCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	fullKey := c.buildKey(key)

	newValue, err := c.client.Increment(fullKey, uint64(value))
	if err != nil {
		// If key doesn't exist, create it with the increment value
		if err == memcache.ErrCacheMiss {
			if err := c.Set(ctx, key, value, c.ttl); err != nil {
				return 0, err
			}
			return value, nil
		}
		return 0, err
	}

	return int64(newValue), nil
}

// Decrement decrements a numeric value
func (c *MemcachedCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	fullKey := c.buildKey(key)

	newValue, err := c.client.Decrement(fullKey, uint64(value))
	if err != nil {
		// If key doesn't exist, create it with the negative value
		if err == memcache.ErrCacheMiss {
			negativeValue := -value
			if err := c.Set(ctx, key, negativeValue, c.ttl); err != nil {
				return 0, err
			}
			return negativeValue, nil
		}
		return 0, err
	}

	return int64(newValue), nil
}

// Many retrieves multiple values
func (c *MemcachedCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	fullKeys := make([]string, len(keys))
	keyMap := make(map[string]string) // fullKey -> originalKey

	for i, key := range keys {
		fullKey := c.buildKey(key)
		fullKeys[i] = fullKey
		keyMap[fullKey] = key
	}

	items, err := c.client.GetMulti(fullKeys)
	if err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for fullKey, item := range items {
		originalKey := keyMap[fullKey]

		// Try to unmarshal as JSON
		var value interface{}
		if err := json.Unmarshal(item.Value, &value); err != nil {
			value = string(item.Value)
		}

		result[originalKey] = value
	}

	return result, nil
}

// PutMany stores multiple values
func (c *MemcachedCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	if len(items) == 0 {
		return nil
	}

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	// Memcached doesn't have a batch set operation
	// We need to set items one by one
	for key, value := range items {
		if err := c.Set(ctx, key, value, ttl); err != nil {
			return err
		}
	}

	return nil
}

// Add stores a value only if the key doesn't exist
func (c *MemcachedCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	fullKey := c.buildKey(key)

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	// Marshal value to JSON
	data, err := json.Marshal(value)
	if err != nil {
		return false, fmt.Errorf("failed to marshal value: %w", err)
	}

	item := &memcache.Item{
		Key:   fullKey,
		Value: data,
	}

	if ttl > 0 {
		item.Expiration = int32(ttl.Seconds())
	}

	// Use Add method which only sets if key doesn't exist
	err = c.client.Add(item)
	if err != nil {
		if err == memcache.ErrNotStored {
			return false, nil // Key already exists
		}
		return false, err
	}

	return true, nil
}

// Pull retrieves and removes a value from the cache
func (c *MemcachedCache) Pull(ctx context.Context, key string) (interface{}, error) {
	// First get the value
	value, err := c.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	// Then delete it
	if err := c.Delete(ctx, key); err != nil {
		return nil, err
	}

	return value, nil
}

// Put stores a value in the cache (alias for Set)
func (c *MemcachedCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (c *MemcachedCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return c.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (c *MemcachedCache) Missing(ctx context.Context, key string) bool {
	return !c.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (c *MemcachedCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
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
func (c *MemcachedCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("memcached_cache_%d", time.Now().UnixNano())
	return NewCacheLock(c, lockKey, owner, ttl), nil
}

// GetStats returns cache statistics
func (c *MemcachedCache) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})
	stats["type"] = "memcached"
	stats["prefix"] = c.prefix
	stats["default_ttl"] = c.ttl

	return stats
}

// GetPrefix returns the cache prefix
func (c *MemcachedCache) GetPrefix() string {
	return c.prefix
}

// Tags returns a tagged cache instance
func (c *MemcachedCache) Tags(tags ...string) TaggedCache {
	return &TaggedMemcachedCache{
		cache: c,
		tags:  tags,
	}
}

// TaggedMemcachedCache implements tagged cache for Memcached
type TaggedMemcachedCache struct {
	cache *MemcachedCache
	tags  []string
}

// buildTaggedKey builds a tagged cache key
func (t *TaggedMemcachedCache) buildTaggedKey(key string) string {
	tagPrefix := strings.Join(t.tags, ":")
	return fmt.Sprintf("tag:%s:%s", tagPrefix, key)
}

// Get retrieves a value from the tagged cache
func (t *TaggedMemcachedCache) Get(ctx context.Context, key string) (interface{}, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Get(ctx, taggedKey)
}

// Set stores a value in the tagged cache
func (t *TaggedMemcachedCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	taggedKey := t.buildTaggedKey(key)

	// Store the value
	if err := t.cache.Set(ctx, taggedKey, value, ttl); err != nil {
		return err
	}

	// Store tag associations (simplified approach for Memcached)
	for _, tag := range t.tags {
		tagSetKey := fmt.Sprintf("tag_set:%s", tag)

		// Get existing tag set
		var tagSet []string
		if existingValue, err := t.cache.Get(ctx, tagSetKey); err == nil {
			if tagSetData, ok := existingValue.([]interface{}); ok {
				tagSet = make([]string, len(tagSetData))
				for i, v := range tagSetData {
					if s, ok := v.(string); ok {
						tagSet[i] = s
					}
				}
			}
		}

		// Add key to tag set if not already present
		found := false
		for _, existingKey := range tagSet {
			if existingKey == taggedKey {
				found = true
				break
			}
		}

		if !found {
			tagSet = append(tagSet, taggedKey)

			// Store updated tag set
			t.cache.Set(ctx, tagSetKey, tagSet, ttl)
		}
	}

	return nil
}

// Delete removes a value from the tagged cache
func (t *TaggedMemcachedCache) Delete(ctx context.Context, key string) error {
	taggedKey := t.buildTaggedKey(key)

	// Remove from tag sets
	for _, tag := range t.tags {
		tagSetKey := fmt.Sprintf("tag_set:%s", tag)

		// Get existing tag set
		var tagSet []string
		if existingValue, err := t.cache.Get(ctx, tagSetKey); err == nil {
			if tagSetData, ok := existingValue.([]interface{}); ok {
				for _, v := range tagSetData {
					if s, ok := v.(string); ok && s != taggedKey {
						tagSet = append(tagSet, s)
					}
				}

				// Store updated tag set
				t.cache.Set(ctx, tagSetKey, tagSet, t.cache.ttl)
			}
		}
	}

	return t.cache.Delete(ctx, taggedKey)
}

// Clear removes all values from the tagged cache
func (t *TaggedMemcachedCache) Clear(ctx context.Context) error {
	return t.FlushTags(ctx, t.tags...)
}

// Has checks if a key exists in the tagged cache
func (t *TaggedMemcachedCache) Has(ctx context.Context, key string) bool {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Has(ctx, taggedKey)
}

// Remember gets or sets a value using a callback
func (t *TaggedMemcachedCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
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
func (t *TaggedMemcachedCache) Forever(ctx context.Context, key string, value interface{}) error {
	return t.Set(ctx, key, value, 0)
}

// Forget removes a value from the tagged cache
func (t *TaggedMemcachedCache) Forget(ctx context.Context, key string) error {
	return t.Delete(ctx, key)
}

// Flush removes all values from the tagged cache
func (t *TaggedMemcachedCache) Flush(ctx context.Context) error {
	return t.Clear(ctx)
}

// Increment increments a numeric value
func (t *TaggedMemcachedCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Increment(ctx, taggedKey, value)
}

// Decrement decrements a numeric value
func (t *TaggedMemcachedCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Decrement(ctx, taggedKey, value)
}

// Many retrieves multiple values
func (t *TaggedMemcachedCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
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
func (t *TaggedMemcachedCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	for key, value := range items {
		if err := t.Set(ctx, key, value, ttl); err != nil {
			return err
		}
	}

	return nil
}

// Tags returns a tagged cache instance with additional tags
func (t *TaggedMemcachedCache) Tags(tags ...string) TaggedCache {
	allTags := append(t.tags, tags...)
	return &TaggedMemcachedCache{
		cache: t.cache,
		tags:  allTags,
	}
}

// FlushTags removes all values with the given tags
func (t *TaggedMemcachedCache) FlushTags(ctx context.Context, tags ...string) error {
	for _, tag := range tags {
		tagSetKey := fmt.Sprintf("tag_set:%s", tag)

		// Get all keys with this tag
		var tagSet []string
		if existingValue, err := t.cache.Get(ctx, tagSetKey); err == nil {
			if tagSetData, ok := existingValue.([]interface{}); ok {
				for _, v := range tagSetData {
					if s, ok := v.(string); ok {
						tagSet = append(tagSet, s)
					}
				}
			}
		}

		// Delete all keys
		for _, key := range tagSet {
			t.cache.client.Delete(key)
		}

		// Delete the tag set
		t.cache.client.Delete(tagSetKey)
	}

	return nil
}

// Add stores a value only if the key doesn't exist
func (t *TaggedMemcachedCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Add(ctx, taggedKey, value, ttl)
}

// Pull retrieves and removes a value from the cache
func (t *TaggedMemcachedCache) Pull(ctx context.Context, key string) (interface{}, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Pull(ctx, taggedKey)
}

// Put stores a value in the cache (alias for Set)
func (t *TaggedMemcachedCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return t.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (t *TaggedMemcachedCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return t.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (t *TaggedMemcachedCache) Missing(ctx context.Context, key string) bool {
	return !t.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (t *TaggedMemcachedCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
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
func (t *TaggedMemcachedCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("tagged_memcached_cache_%d", time.Now().UnixNano())
	return NewCacheLock(t, lockKey, owner, ttl), nil
}

// GetStats returns cache statistics
func (t *TaggedMemcachedCache) GetStats() map[string]interface{} {
	stats := t.cache.GetStats()
	stats["tags"] = t.tags
	return stats
}

// GetPrefix returns the cache prefix
func (t *TaggedMemcachedCache) GetPrefix() string {
	return t.cache.prefix
}

// GetTags returns the current tags
func (t *TaggedMemcachedCache) GetTags() []string {
	return t.tags
}

// Ping tests the Memcached connection
func (c *MemcachedCache) Ping() error {
	return c.client.Ping()
}
