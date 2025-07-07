package cache

import (
	"bytes"
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// Cache represents the cache interface
type Cache interface {
	// Get retrieves a value from the cache
	Get(ctx context.Context, key string) (interface{}, error)

	// Set stores a value in the cache with TTL
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// Delete removes a value from the cache
	Delete(ctx context.Context, key string) error

	// Clear removes all values from the cache
	Clear(ctx context.Context) error

	// Has checks if a key exists in the cache
	Has(ctx context.Context, key string) bool

	// Remember gets or sets a value using a callback
	Remember(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error)

	// Forever stores a value without expiration
	Forever(ctx context.Context, key string, value interface{}) error

	// Forget removes a value from the cache (alias for Delete)
	Forget(ctx context.Context, key string) error

	// Flush removes all values from the cache (alias for Clear)
	Flush(ctx context.Context) error

	// Increment increments a numeric value
	Increment(ctx context.Context, key string, value int64) (int64, error)

	// Decrement decrements a numeric value
	Decrement(ctx context.Context, key string, value int64) (int64, error)

	// Many retrieves multiple values
	Many(ctx context.Context, keys []string) (map[string]interface{}, error)

	// PutMany stores multiple values
	PutMany(ctx context.Context, items map[string]interface{}, ttl time.Duration) error

	// Tags returns a tagged cache instance
	Tags(tags ...string) TaggedCache

	// Laravel-like methods
	// Add stores a value only if the key doesn't exist
	Add(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error)

	// Pull retrieves and removes a value from the cache
	Pull(ctx context.Context, key string) (interface{}, error)

	// Put stores a value in the cache (alias for Set)
	Put(ctx context.Context, key string, value interface{}, ttl time.Duration) error

	// RememberForever gets or sets a value using a callback without expiration
	RememberForever(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error)

	// Missing checks if a key is missing from the cache
	Missing(ctx context.Context, key string) bool

	// GetOrSet gets a value or sets it if missing
	GetOrSet(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error)

	// Lock creates a cache lock
	Lock(ctx context.Context, key string, ttl time.Duration) (Lock, error)

	// GetStats returns cache statistics
	GetStats() map[string]interface{}

	// GetPrefix returns the cache prefix
	GetPrefix() string
}

// TaggedCache represents a cache with tags
type TaggedCache interface {
	Cache

	// FlushTags removes all values with the given tags
	FlushTags(ctx context.Context, tags ...string) error

	// GetTags returns the current tags
	GetTags() []string
}

// Lock represents a cache lock
type Lock interface {
	// Acquire attempts to acquire the lock
	Acquire(ctx context.Context) (bool, error)

	// Release releases the lock
	Release(ctx context.Context) error

	// ForceRelease forces the release of the lock
	ForceRelease(ctx context.Context) error

	// Get returns the current lock value
	Get(ctx context.Context) (string, error)

	// GetOwner returns the lock owner
	GetOwner() string

	// IsOwnedBy checks if the lock is owned by the given owner
	IsOwnedBy(owner string) bool
}

// CacheManager manages multiple cache stores
type CacheManager struct {
	stores       map[string]Cache
	defaultStore string
}

// NewCacheManager creates a new cache manager
func NewCacheManager(defaultStore string) *CacheManager {
	return &CacheManager{
		stores:       make(map[string]Cache),
		defaultStore: defaultStore,
	}
}

// Store registers a cache store
func (m *CacheManager) Store(name string, cache Cache) {
	m.stores[name] = cache
}

// Get returns a cache store by name
func (m *CacheManager) Get(name string) Cache {
	if cache, exists := m.stores[name]; exists {
		return cache
	}
	return nil
}

// Default returns the default cache store
func (m *CacheManager) Default() Cache {
	return m.Get(m.defaultStore)
}

// Extend registers a new cache store
func (m *CacheManager) Extend(name string, cache Cache) {
	m.Store(name, cache)
}

// GetStores returns all registered stores
func (m *CacheManager) GetStores() map[string]Cache {
	return m.stores
}

// CacheEvent represents a cache event
type CacheEvent struct {
	Type  string
	Key   string
	Value interface{}
	TTL   time.Duration
	Tags  []string
}

// CacheEventListener represents a cache event listener
type CacheEventListener interface {
	Handle(event CacheEvent)
}

// EventDispatcher dispatches cache events
type EventDispatcher struct {
	listeners map[string][]CacheEventListener
}

// NewEventDispatcher creates a new event dispatcher
func NewEventDispatcher() *EventDispatcher {
	return &EventDispatcher{
		listeners: make(map[string][]CacheEventListener),
	}
}

// Listen registers an event listener
func (d *EventDispatcher) Listen(eventType string, listener CacheEventListener) {
	if d.listeners[eventType] == nil {
		d.listeners[eventType] = make([]CacheEventListener, 0)
	}
	d.listeners[eventType] = append(d.listeners[eventType], listener)
}

// Dispatch dispatches an event
func (d *EventDispatcher) Dispatch(event CacheEvent) {
	if listeners, exists := d.listeners[event.Type]; exists {
		for _, listener := range listeners {
			go listener.Handle(event)
		}
	}
}

// CacheSerializer interface for serializing cache values
type CacheSerializer interface {
	Serialize(value interface{}) ([]byte, error)
	Deserialize(data []byte) (interface{}, error)
}

// JSONSerializer implements JSON serialization
type JSONSerializer struct{}

// Serialize serializes a value to JSON
func (s *JSONSerializer) Serialize(value interface{}) ([]byte, error) {
	return json.Marshal(value)
}

// Deserialize deserializes JSON data
func (s *JSONSerializer) Deserialize(data []byte) (interface{}, error) {
	var value interface{}
	err := json.Unmarshal(data, &value)
	return value, err
}

// GobSerializer implements Gob serialization
type GobSerializer struct{}

// Serialize serializes a value using Gob
func (s *GobSerializer) Serialize(value interface{}) ([]byte, error) {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	err := enc.Encode(value)
	return buf.Bytes(), err
}

// Deserialize deserializes Gob data
func (s *GobSerializer) Deserialize(data []byte) (interface{}, error) {
	var value interface{}
	buf := bytes.NewBuffer(data)
	dec := gob.NewDecoder(buf)
	err := dec.Decode(&value)
	return value, err
}

// CacheLock implements a distributed cache lock
type CacheLock struct {
	cache Cache
	key   string
	owner string
	ttl   time.Duration
}

// NewCacheLock creates a new cache lock
func NewCacheLock(cache Cache, key string, owner string, ttl time.Duration) *CacheLock {
	return &CacheLock{
		cache: cache,
		key:   key,
		owner: owner,
		ttl:   ttl,
	}
}

// Acquire attempts to acquire the lock
func (l *CacheLock) Acquire(ctx context.Context) (bool, error) {
	// Try to add the lock (only if it doesn't exist)
	acquired, err := l.cache.Add(ctx, l.key, l.owner, l.ttl)
	return acquired, err
}

// Release releases the lock
func (l *CacheLock) Release(ctx context.Context) error {
	// Only release if we own the lock
	currentOwner, err := l.cache.Get(ctx, l.key)
	if err != nil {
		return err
	}

	if currentOwner != l.owner {
		return fmt.Errorf("lock not owned by current owner")
	}

	return l.cache.Delete(ctx, l.key)
}

// ForceRelease forces the release of the lock
func (l *CacheLock) ForceRelease(ctx context.Context) error {
	return l.cache.Delete(ctx, l.key)
}

// Get returns the current lock value
func (l *CacheLock) Get(ctx context.Context) (string, error) {
	value, err := l.cache.Get(ctx, l.key)
	if err != nil {
		return "", err
	}

	if owner, ok := value.(string); ok {
		return owner, nil
	}

	return "", fmt.Errorf("invalid lock value")
}

// GetOwner returns the lock owner
func (l *CacheLock) GetOwner() string {
	return l.owner
}

// IsOwnedBy checks if the lock is owned by the given owner
func (l *CacheLock) IsOwnedBy(owner string) bool {
	return l.owner == owner
}

// CreateCache creates a cache instance based on configuration
func CreateCache(config Config) (Cache, error) {
	switch config.Driver {
	case "memory":
		return NewMemoryCache(config.Memory.MaxSize, config.Prefix, config.TTL), nil
	case "redis":
		return NewRedisCache(config.Redis, config.Prefix, config.TTL)
	case "database":
		// This would need a database connection to be passed in
		return nil, fmt.Errorf("database cache requires a database connection, use CreateCacheWithDB instead")
	case "dynamodb":
		return NewDynamoDBCache(config.DynamoDB, config.Prefix, config.TTL)
	case "memcached":
		return NewMemcachedCache(config.Memcached, config.Prefix, config.TTL)
	default:
		return nil, fmt.Errorf("unsupported cache driver: %s", config.Driver)
	}
}

// CreateCacheWithDB creates a cache instance with database connection
func CreateCacheWithDB(config Config, db *gorm.DB) (Cache, error) {
	switch config.Driver {
	case "memory":
		return NewMemoryCache(config.Memory.MaxSize, config.Prefix, config.TTL), nil
	case "redis":
		return NewRedisCache(config.Redis, config.Prefix, config.TTL)
	case "database":
		if db == nil {
			return nil, fmt.Errorf("database connection is required for database cache driver")
		}
		return NewDatabaseCache(db, config.Database.Table, config.Prefix, config.TTL)
	case "dynamodb":
		return NewDynamoDBCache(config.DynamoDB, config.Prefix, config.TTL)
	case "memcached":
		return NewMemcachedCache(config.Memcached, config.Prefix, config.TTL)
	default:
		return nil, fmt.Errorf("unsupported cache driver: %s", config.Driver)
	}
}

// Config represents cache configuration
type Config struct {
	Driver    string          `mapstructure:"driver"`
	TTL       time.Duration   `mapstructure:"ttl"`
	Prefix    string          `mapstructure:"prefix"`
	Redis     RedisConfig     `mapstructure:"redis"`
	File      FileConfig      `mapstructure:"file"`
	Memory    MemoryConfig    `mapstructure:"memory"`
	Database  DatabaseConfig  `mapstructure:"database"`
	DynamoDB  DynamoDBConfig  `mapstructure:"dynamodb"`
	Memcached MemcachedConfig `mapstructure:"memcached"`
}

// RedisConfig represents Redis cache configuration
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// FileConfig represents file cache configuration
type FileConfig struct {
	Path string `mapstructure:"path"`
}

// MemoryConfig represents in-memory cache configuration
type MemoryConfig struct {
	MaxSize int `mapstructure:"max_size"`
}

// DatabaseConfig represents database cache configuration
type DatabaseConfig struct {
	Connection string `mapstructure:"connection"`
	Table      string `mapstructure:"table"`
}

// CacheItem represents a cache item
type CacheItem struct {
	Key       string
	Value     interface{}
	ExpiresAt time.Time
	Tags      []string
}

// IsExpired checks if the cache item is expired
func (c *CacheItem) IsExpired() bool {
	return !c.ExpiresAt.IsZero() && time.Now().After(c.ExpiresAt)
}

// SerializableValue represents a value that can be serialized
type SerializableValue interface {
	Serialize() ([]byte, error)
	Deserialize([]byte) error
}
