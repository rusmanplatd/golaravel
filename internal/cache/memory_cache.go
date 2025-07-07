package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// MemoryCache implements an in-memory cache with TTL support
type MemoryCache struct {
	mu       sync.RWMutex
	items    map[string]*CacheItem
	maxSize  int
	prefix   string
	ttl      time.Duration
	cleanup  *time.Ticker
	stopChan chan struct{}
}

// NewMemoryCache creates a new in-memory cache
func NewMemoryCache(maxSize int, prefix string, defaultTTL time.Duration) *MemoryCache {
	cache := &MemoryCache{
		items:    make(map[string]*CacheItem),
		maxSize:  maxSize,
		prefix:   prefix,
		ttl:      defaultTTL,
		stopChan: make(chan struct{}),
	}

	// Start cleanup goroutine
	cache.startCleanup()

	return cache
}

// startCleanup starts the cleanup goroutine
func (c *MemoryCache) startCleanup() {
	c.cleanup = time.NewTicker(time.Minute)
	go func() {
		for {
			select {
			case <-c.cleanup.C:
				c.cleanupExpired()
			case <-c.stopChan:
				return
			}
		}
	}()
}

// cleanupExpired removes expired items
func (c *MemoryCache) cleanupExpired() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for key, item := range c.items {
		if item.IsExpired() {
			delete(c.items, key)
		}
	}
}

// Stop stops the cache cleanup goroutine
func (c *MemoryCache) Stop() {
	if c.cleanup != nil {
		c.cleanup.Stop()
	}
	close(c.stopChan)
}

// buildKey builds a cache key with prefix
func (c *MemoryCache) buildKey(key string) string {
	if c.prefix != "" {
		return fmt.Sprintf("%s:%s", c.prefix, key)
	}
	return key
}

// Get retrieves a value from the cache
func (c *MemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	fullKey := c.buildKey(key)
	item, exists := c.items[fullKey]
	if !exists {
		return nil, errors.New("key not found")
	}

	if item.IsExpired() {
		// Remove expired item
		delete(c.items, fullKey)
		return nil, errors.New("key not found")
	}

	return item.Value, nil
}

// Set stores a value in the cache with TTL
func (c *MemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	fullKey := c.buildKey(key)

	// Check if we need to evict items
	if len(c.items) >= c.maxSize && c.maxSize > 0 {
		if _, exists := c.items[fullKey]; !exists {
			// Evict oldest item (simple FIFO for now)
			for k := range c.items {
				delete(c.items, k)
				break
			}
		}
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	c.items[fullKey] = &CacheItem{
		Key:       fullKey,
		Value:     value,
		ExpiresAt: expiresAt,
	}

	return nil
}

// Delete removes a value from the cache
func (c *MemoryCache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	fullKey := c.buildKey(key)
	delete(c.items, fullKey)
	return nil
}

// Clear removes all values from the cache
func (c *MemoryCache) Clear(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items = make(map[string]*CacheItem)
	return nil
}

// Has checks if a key exists in the cache
func (c *MemoryCache) Has(ctx context.Context, key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	fullKey := c.buildKey(key)
	item, exists := c.items[fullKey]
	if !exists {
		return false
	}

	if item.IsExpired() {
		// Remove expired item
		delete(c.items, fullKey)
		return false
	}

	return true
}

// Remember gets or sets a value using a callback
func (c *MemoryCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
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
func (c *MemoryCache) Forever(ctx context.Context, key string, value interface{}) error {
	return c.Set(ctx, key, value, 0)
}

// Forget removes a value from the cache (alias for Delete)
func (c *MemoryCache) Forget(ctx context.Context, key string) error {
	return c.Delete(ctx, key)
}

// Flush removes all values from the cache (alias for Clear)
func (c *MemoryCache) Flush(ctx context.Context) error {
	return c.Clear(ctx)
}

// Increment increments a numeric value
func (c *MemoryCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	fullKey := c.buildKey(key)
	item, exists := c.items[fullKey]

	var currentValue int64
	if exists && !item.IsExpired() {
		switch v := item.Value.(type) {
		case int64:
			currentValue = v
		case int:
			currentValue = int64(v)
		case float64:
			currentValue = int64(v)
		default:
			return 0, errors.New("value is not numeric")
		}
	}

	newValue := currentValue + value

	// Update or create the item
	var expiresAt time.Time
	if exists && !item.IsExpired() {
		expiresAt = item.ExpiresAt
	} else if c.ttl > 0 {
		expiresAt = time.Now().Add(c.ttl)
	}

	c.items[fullKey] = &CacheItem{
		Key:       fullKey,
		Value:     newValue,
		ExpiresAt: expiresAt,
	}

	return newValue, nil
}

// Decrement decrements a numeric value
func (c *MemoryCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return c.Increment(ctx, key, -value)
}

// Many retrieves multiple values
func (c *MemoryCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	for _, key := range keys {
		if value, err := c.Get(ctx, key); err == nil {
			result[key] = value
		}
	}

	return result, nil
}

// PutMany stores multiple values
func (c *MemoryCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	for key, value := range items {
		if err := c.Set(ctx, key, value, ttl); err != nil {
			return err
		}
	}
	return nil
}

// Tags returns a tagged cache instance
func (c *MemoryCache) Tags(tags ...string) TaggedCache {
	return &TaggedMemoryCache{
		cache: c,
		tags:  tags,
	}
}

// TaggedMemoryCache implements tagged cache for memory cache
type TaggedMemoryCache struct {
	cache *MemoryCache
	tags  []string
}

// Get retrieves a value from the tagged cache
func (t *TaggedMemoryCache) Get(ctx context.Context, key string) (interface{}, error) {
	return t.cache.Get(ctx, key)
}

// Set stores a value in the tagged cache with TTL
func (t *TaggedMemoryCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	t.cache.mu.Lock()
	defer t.cache.mu.Unlock()

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = t.cache.ttl
	}

	fullKey := t.cache.buildKey(key)

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	t.cache.items[fullKey] = &CacheItem{
		Key:       fullKey,
		Value:     value,
		ExpiresAt: expiresAt,
		Tags:      t.tags,
	}

	return nil
}

// Delete removes a value from the tagged cache
func (t *TaggedMemoryCache) Delete(ctx context.Context, key string) error {
	return t.cache.Delete(ctx, key)
}

// Clear removes all values from the tagged cache
func (t *TaggedMemoryCache) Clear(ctx context.Context) error {
	return t.cache.Clear(ctx)
}

// Has checks if a key exists in the tagged cache
func (t *TaggedMemoryCache) Has(ctx context.Context, key string) bool {
	return t.cache.Has(ctx, key)
}

// Remember gets or sets a value using a callback in the tagged cache
func (t *TaggedMemoryCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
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

// Forever stores a value without expiration in the tagged cache
func (t *TaggedMemoryCache) Forever(ctx context.Context, key string, value interface{}) error {
	return t.Set(ctx, key, value, 0)
}

// Forget removes a value from the tagged cache
func (t *TaggedMemoryCache) Forget(ctx context.Context, key string) error {
	return t.Delete(ctx, key)
}

// Flush removes all values from the tagged cache
func (t *TaggedMemoryCache) Flush(ctx context.Context) error {
	return t.Clear(ctx)
}

// Increment increments a numeric value in the tagged cache
func (t *TaggedMemoryCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	return t.cache.Increment(ctx, key, value)
}

// Decrement decrements a numeric value in the tagged cache
func (t *TaggedMemoryCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	return t.cache.Decrement(ctx, key, value)
}

// Many retrieves multiple values from the tagged cache
func (t *TaggedMemoryCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	return t.cache.Many(ctx, keys)
}

// PutMany stores multiple values in the tagged cache
func (t *TaggedMemoryCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	for key, value := range items {
		if err := t.Set(ctx, key, value, ttl); err != nil {
			return err
		}
	}
	return nil
}

// Tags returns a tagged cache instance
func (t *TaggedMemoryCache) Tags(tags ...string) TaggedCache {
	allTags := append(t.tags, tags...)
	return &TaggedMemoryCache{
		cache: t.cache,
		tags:  allTags,
	}
}

// FlushTags removes all values with the given tags
func (t *TaggedMemoryCache) FlushTags(ctx context.Context, tags ...string) error {
	t.cache.mu.Lock()
	defer t.cache.mu.Unlock()

	tagSet := make(map[string]bool)
	for _, tag := range tags {
		tagSet[tag] = true
	}

	for key, item := range t.cache.items {
		if item.Tags != nil {
			for _, itemTag := range item.Tags {
				if tagSet[itemTag] {
					delete(t.cache.items, key)
					break
				}
			}
		}
	}

	return nil
}

// GetStats returns cache statistics
func (c *MemoryCache) GetStats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()

	stats := make(map[string]interface{})
	stats["type"] = "memory"
	stats["items"] = len(c.items)
	stats["max_size"] = c.maxSize
	stats["prefix"] = c.prefix
	stats["default_ttl"] = c.ttl

	// Count expired items
	expiredCount := 0
	for _, item := range c.items {
		if item.IsExpired() {
			expiredCount++
		}
	}
	stats["expired_items"] = expiredCount

	return stats
}

// Serialize serializes cache data to JSON
func (c *MemoryCache) Serialize() ([]byte, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return json.Marshal(c.items)
}

// Deserialize deserializes cache data from JSON
func (c *MemoryCache) Deserialize(data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	return json.Unmarshal(data, &c.items)
}

// Add stores a value only if the key doesn't exist
func (c *MemoryCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	fullKey := c.buildKey(key)

	// Check if key already exists and is not expired
	if item, exists := c.items[fullKey]; exists && !item.IsExpired() {
		return false, nil // Key already exists
	}

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = c.ttl
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	c.items[fullKey] = &CacheItem{
		Key:       fullKey,
		Value:     value,
		ExpiresAt: expiresAt,
	}

	return true, nil
}

// Pull retrieves and removes a value from the cache
func (c *MemoryCache) Pull(ctx context.Context, key string) (interface{}, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	fullKey := c.buildKey(key)
	item, exists := c.items[fullKey]
	if !exists {
		return nil, errors.New("key not found")
	}

	if item.IsExpired() {
		delete(c.items, fullKey)
		return nil, errors.New("key not found")
	}

	value := item.Value
	delete(c.items, fullKey)
	return value, nil
}

// Put stores a value in the cache (alias for Set)
func (c *MemoryCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (c *MemoryCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return c.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (c *MemoryCache) Missing(ctx context.Context, key string) bool {
	return !c.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (c *MemoryCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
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
func (c *MemoryCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("memory_cache_%d", time.Now().UnixNano())
	return NewCacheLock(c, lockKey, owner, ttl), nil
}

// GetPrefix returns the cache prefix
func (c *MemoryCache) GetPrefix() string {
	return c.prefix
}

// Add stores a value only if the key doesn't exist with tags
func (t *TaggedMemoryCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	t.cache.mu.Lock()
	defer t.cache.mu.Unlock()

	fullKey := t.cache.buildKey(key)

	// Check if key already exists and is not expired
	if item, exists := t.cache.items[fullKey]; exists && !item.IsExpired() {
		return false, nil // Key already exists
	}

	// Use default TTL if not specified
	if ttl == 0 {
		ttl = t.cache.ttl
	}

	var expiresAt time.Time
	if ttl > 0 {
		expiresAt = time.Now().Add(ttl)
	}

	t.cache.items[fullKey] = &CacheItem{
		Key:       fullKey,
		Value:     value,
		ExpiresAt: expiresAt,
		Tags:      t.tags,
	}

	return true, nil
}

// Pull retrieves and removes a value from the cache
func (t *TaggedMemoryCache) Pull(ctx context.Context, key string) (interface{}, error) {
	t.cache.mu.Lock()
	defer t.cache.mu.Unlock()

	fullKey := t.cache.buildKey(key)
	item, exists := t.cache.items[fullKey]
	if !exists {
		return nil, errors.New("key not found")
	}

	if item.IsExpired() {
		delete(t.cache.items, fullKey)
		return nil, errors.New("key not found")
	}

	value := item.Value
	delete(t.cache.items, fullKey)
	return value, nil
}

// Put stores a value in the cache (alias for Set)
func (t *TaggedMemoryCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return t.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (t *TaggedMemoryCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return t.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (t *TaggedMemoryCache) Missing(ctx context.Context, key string) bool {
	return !t.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (t *TaggedMemoryCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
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
func (t *TaggedMemoryCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("tagged_memory_cache_%d", time.Now().UnixNano())
	return NewCacheLock(t, lockKey, owner, ttl), nil
}

// GetPrefix returns the cache prefix
func (t *TaggedMemoryCache) GetPrefix() string {
	return t.cache.prefix
}

// GetTags returns the current tags
func (t *TaggedMemoryCache) GetTags() []string {
	return t.tags
}

// GetStats returns cache statistics
func (t *TaggedMemoryCache) GetStats() map[string]interface{} {
	stats := t.cache.GetStats()
	stats["tags"] = t.tags
	return stats
}
