package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache implements cache using Redis
type RedisCache struct {
	client *redis.Client
	prefix string
	ttl    time.Duration
}

// NewRedisCache creates a new Redis cache instance
func NewRedisCache(config RedisConfig, prefix string, defaultTTL time.Duration) (*RedisCache, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", config.Host, config.Port),
		Password: config.Password,
		DB:       config.DB,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &RedisCache{
		client: client,
		prefix: prefix,
		ttl:    defaultTTL,
	}, nil
}

// buildKey builds a cache key with prefix
func (c *RedisCache) buildKey(key string) string {
	if c.prefix != "" {
		return fmt.Sprintf("%s:%s", c.prefix, key)
	}
	return key
}

// Get retrieves a value from the cache
func (c *RedisCache) Get(ctx context.Context, key string) (interface{}, error) {
	fullKey := c.buildKey(key)
	val, err := c.client.Get(ctx, fullKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("key not found")
		}
		return nil, err
	}

	// Try to unmarshal as JSON first
	var result interface{}
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		// If JSON unmarshal fails, return as string
		return val, nil
	}

	return result, nil
}

// Set stores a value in the cache with TTL
func (c *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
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

	if ttl > 0 {
		return c.client.Set(ctx, fullKey, data, ttl).Err()
	}

	return c.client.Set(ctx, fullKey, data, 0).Err()
}

// Delete removes a value from the cache
func (c *RedisCache) Delete(ctx context.Context, key string) error {
	fullKey := c.buildKey(key)
	return c.client.Del(ctx, fullKey).Err()
}

// Clear removes all values from the cache
func (c *RedisCache) Clear(ctx context.Context) error {
	pattern := c.buildKey("*")
	keys, err := c.client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		return c.client.Del(ctx, keys...).Err()
	}

	return nil
}

// Has checks if a key exists in the cache
func (c *RedisCache) Has(ctx context.Context, key string) bool {
	fullKey := c.buildKey(key)
	count, err := c.client.Exists(ctx, fullKey).Result()
	return err == nil && count > 0
}

// Remember gets or sets a value using a callback
func (c *RedisCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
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
func (c *RedisCache) Forever(ctx context.Context, key string, value interface{}) error {
	return c.Set(ctx, key, value, 0)
}

// Forget removes a value from the cache (alias for Delete)
func (c *RedisCache) Forget(ctx context.Context, key string) error {
	return c.Delete(ctx, key)
}

// Flush removes all values from the cache (alias for Clear)
func (c *RedisCache) Flush(ctx context.Context) error {
	return c.Clear(ctx)
}

// Increment increments a numeric value
func (c *RedisCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	fullKey := c.buildKey(key)
	return c.client.IncrBy(ctx, fullKey, value).Result()
}

// Decrement decrements a numeric value
func (c *RedisCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	fullKey := c.buildKey(key)
	return c.client.DecrBy(ctx, fullKey, value).Result()
}

// Many retrieves multiple values
func (c *RedisCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	fullKeys := make([]string, len(keys))
	for i, key := range keys {
		fullKeys[i] = c.buildKey(key)
	}

	values, err := c.client.MGet(ctx, fullKeys...).Result()
	if err != nil {
		return nil, err
	}

	result := make(map[string]interface{})
	for i, value := range values {
		if value != nil {
			// Try to unmarshal as JSON
			var unmarshaled interface{}
			if valueStr, ok := value.(string); ok {
				if err := json.Unmarshal([]byte(valueStr), &unmarshaled); err != nil {
					unmarshaled = valueStr
				}
			} else {
				unmarshaled = value
			}
			result[keys[i]] = unmarshaled
		}
	}

	return result, nil
}

// PutMany stores multiple values
func (c *RedisCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	pipe := c.client.Pipeline()

	for key, value := range items {
		fullKey := c.buildKey(key)
		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value for key %s: %w", key, err)
		}

		if ttl > 0 {
			pipe.Set(ctx, fullKey, data, ttl)
		} else {
			pipe.Set(ctx, fullKey, data, c.ttl)
		}
	}

	_, err := pipe.Exec(ctx)
	return err
}

// Tags returns a tagged cache instance
func (c *RedisCache) Tags(tags ...string) TaggedCache {
	return &TaggedRedisCache{
		cache: c,
		tags:  tags,
	}
}

// TaggedRedisCache implements tagged cache for Redis
type TaggedRedisCache struct {
	cache *RedisCache
	tags  []string
}

// buildTaggedKey builds a tagged cache key
func (t *TaggedRedisCache) buildTaggedKey(key string) string {
	tagPrefix := strings.Join(t.tags, ":")
	return fmt.Sprintf("tag:%s:%s", tagPrefix, key)
}

// Get retrieves a value from the tagged cache
func (t *TaggedRedisCache) Get(ctx context.Context, key string) (interface{}, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Get(ctx, taggedKey)
}

// Set stores a value in the tagged cache
func (t *TaggedRedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	taggedKey := t.buildTaggedKey(key)

	// Store the value
	if err := t.cache.Set(ctx, taggedKey, value, ttl); err != nil {
		return err
	}

	// Track the key in tag sets
	for _, tag := range t.tags {
		tagSetKey := fmt.Sprintf("tag_set:%s", tag)
		t.cache.client.SAdd(ctx, tagSetKey, taggedKey)
	}

	return nil
}

// Delete removes a value from the tagged cache
func (t *TaggedRedisCache) Delete(ctx context.Context, key string) error {
	taggedKey := t.buildTaggedKey(key)

	// Remove from tag sets
	for _, tag := range t.tags {
		tagSetKey := fmt.Sprintf("tag_set:%s", tag)
		t.cache.client.SRem(ctx, tagSetKey, taggedKey)
	}

	return t.cache.Delete(ctx, taggedKey)
}

// Clear removes all values from the tagged cache
func (t *TaggedRedisCache) Clear(ctx context.Context) error {
	return t.FlushTags(ctx, t.tags...)
}

// Has checks if a key exists in the tagged cache
func (t *TaggedRedisCache) Has(ctx context.Context, key string) bool {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Has(ctx, taggedKey)
}

// Remember gets or sets a value using a callback
func (t *TaggedRedisCache) Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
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
func (t *TaggedRedisCache) Forever(ctx context.Context, key string, value interface{}) error {
	return t.Set(ctx, key, value, 0)
}

// Forget removes a value from the tagged cache
func (t *TaggedRedisCache) Forget(ctx context.Context, key string) error {
	return t.Delete(ctx, key)
}

// Flush removes all values from the tagged cache
func (t *TaggedRedisCache) Flush(ctx context.Context) error {
	return t.Clear(ctx)
}

// Increment increments a numeric value
func (t *TaggedRedisCache) Increment(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Increment(ctx, taggedKey, value)
}

// Decrement decrements a numeric value
func (t *TaggedRedisCache) Decrement(ctx context.Context, key string, value int64) (int64, error) {
	taggedKey := t.buildTaggedKey(key)
	return t.cache.Decrement(ctx, taggedKey, value)
}

// Many retrieves multiple values
func (t *TaggedRedisCache) Many(ctx context.Context, keys []string) (map[string]interface{}, error) {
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
func (t *TaggedRedisCache) PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	taggedItems := make(map[string]interface{})
	for key, value := range items {
		taggedKey := t.buildTaggedKey(key)
		taggedItems[taggedKey] = value
	}

	if err := t.cache.PutMany(ctx, taggedItems, ttl); err != nil {
		return err
	}

	// Track keys in tag sets
	for _, tag := range t.tags {
		tagSetKey := fmt.Sprintf("tag_set:%s", tag)
		for taggedKey := range taggedItems {
			t.cache.client.SAdd(ctx, tagSetKey, taggedKey)
		}
	}

	return nil
}

// Tags returns a tagged cache instance with additional tags
func (t *TaggedRedisCache) Tags(tags ...string) TaggedCache {
	allTags := append(t.tags, tags...)
	return &TaggedRedisCache{
		cache: t.cache,
		tags:  allTags,
	}
}

// Add stores a value only if the key doesn't exist with tags
func (t *TaggedRedisCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	taggedKey := t.buildTaggedKey(key)

	// Check if key already exists
	if t.cache.Has(ctx, taggedKey) {
		return false, nil
	}

	// Set the value
	err := t.Set(ctx, key, value, ttl)
	return err == nil, err
}

// Pull retrieves and removes a value from the cache
func (t *TaggedRedisCache) Pull(ctx context.Context, key string) (interface{}, error) {
	value, err := t.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	// Remove the key
	t.Delete(ctx, key)
	return value, nil
}

// Put stores a value in the cache (alias for Set)
func (t *TaggedRedisCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return t.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (t *TaggedRedisCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return t.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (t *TaggedRedisCache) Missing(ctx context.Context, key string) bool {
	return !t.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (t *TaggedRedisCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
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
func (t *TaggedRedisCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("tagged_redis_cache_%d", time.Now().UnixNano())
	return NewCacheLock(t, lockKey, owner, ttl), nil
}

// FlushTags removes all values with the given tags
func (t *TaggedRedisCache) FlushTags(ctx context.Context, tags ...string) error {
	for _, tag := range tags {
		// Get all keys with this tag
		tagKey := fmt.Sprintf("tag:%s", tag)
		keys, err := t.cache.client.SMembers(ctx, tagKey).Result()
		if err != nil {
			return err
		}

		if len(keys) > 0 {
			// Delete all keys
			if err := t.cache.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}

		// Delete the tag set
		if err := t.cache.client.Del(ctx, tagKey).Err(); err != nil {
			return err
		}
	}

	return nil
}

// Close closes the Redis connection
func (c *RedisCache) Close() error {
	return c.client.Close()
}

// GetStats returns Redis cache statistics
func (c *RedisCache) GetStats() map[string]interface{} {
	ctx := context.Background()
	info, err := c.client.Info(ctx, "memory", "stats").Result()
	if err != nil {
		return map[string]interface{}{
			"error": err.Error(),
		}
	}

	stats := make(map[string]interface{})
	lines := strings.Split(info, "\n")
	for _, line := range lines {
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])

				// Try to parse as number
				if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
					stats[key] = intVal
				} else if floatVal, err := strconv.ParseFloat(value, 64); err == nil {
					stats[key] = floatVal
				} else {
					stats[key] = value
				}
			}
		}
	}

	return stats
}

// Ping tests the Redis connection
func (c *RedisCache) Ping(ctx context.Context) error {
	return c.client.Ping(ctx).Err()
}

// Add stores a value only if the key doesn't exist
func (c *RedisCache) Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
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

	// Use SETNX (set if not exists)
	result, err := c.client.SetNX(ctx, fullKey, data, ttl).Result()
	return result, err
}

// Pull retrieves and removes a value from the cache
func (c *RedisCache) Pull(ctx context.Context, key string) (interface{}, error) {
	fullKey := c.buildKey(key)

	// Use GET and DEL in a pipeline for atomicity
	pipe := c.client.Pipeline()
	getCmd := pipe.Get(ctx, fullKey)
	delCmd := pipe.Del(ctx, fullKey)

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, err
	}

	val, err := getCmd.Result()
	if err != nil {
		if err == redis.Nil {
			return nil, fmt.Errorf("key not found")
		}
		return nil, err
	}

	// Check if delete was successful
	if delCmd.Val() == 0 {
		return nil, fmt.Errorf("key not found")
	}

	// Try to unmarshal as JSON first
	var result interface{}
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		// If JSON unmarshal fails, return as string
		return val, nil
	}

	return result, nil
}

// Put stores a value in the cache (alias for Set)
func (c *RedisCache) Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return c.Set(ctx, key, value, ttl)
}

// RememberForever gets or sets a value using a callback without expiration
func (c *RedisCache) RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return c.Remember(ctx, key, 0, callback)
}

// Missing checks if a key is missing from the cache
func (c *RedisCache) Missing(ctx context.Context, key string) bool {
	return !c.Has(ctx, key)
}

// GetOrSet gets a value or sets it if missing
func (c *RedisCache) GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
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
func (c *RedisCache) Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error) {
	lockKey := "lock:" + key
	owner := fmt.Sprintf("redis_cache_%d", time.Now().UnixNano())
	return NewCacheLock(c, lockKey, owner, ttl), nil
}

// GetPrefix returns the cache prefix
func (c *RedisCache) GetPrefix() string {
	return c.prefix
}

// GetStats returns cache statistics
func (t *TaggedRedisCache) GetStats() map[string]interface{} {
	stats := t.cache.GetStats()
	stats["tags"] = t.tags
	return stats
}

// GetTags returns the current tags
func (t *TaggedRedisCache) GetTags() []string {
	return t.tags
}

// GetPrefix returns the cache prefix
func (t *TaggedRedisCache) GetPrefix() string {
	return t.cache.prefix
}
