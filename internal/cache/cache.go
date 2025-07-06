package cache

import (
	"context"
	"fmt"
	"time"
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
}

// TaggedCache represents a cache with tags
type TaggedCache interface {
	Cache

	// FlushTags removes all values with the given tags
	FlushTags(ctx context.Context, tags ...string) error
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
	if name == "" {
		name = m.defaultStore
	}

	if store, exists := m.stores[name]; exists {
		return store
	}

	return nil
}

// Default returns the default cache store
func (m *CacheManager) Default() Cache {
	return m.Get(m.defaultStore)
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
		return nil, fmt.Errorf("database cache requires a database connection")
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
