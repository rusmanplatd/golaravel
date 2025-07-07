package facades

import (
	"context"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/cache"
	"github.com/rusman-plat-d/golaravel/internal/container"
)

// Cache facade provides static access to cache functionality
var Cache = &CacheFacade{}

// CacheFacade provides Laravel-like cache methods
type CacheFacade struct {
	container *container.Container
}

// SetContainer sets the container instance
func (f *CacheFacade) SetContainer(c *container.Container) {
	f.container = c
}

// getCache returns the default cache instance
func (f *CacheFacade) getCache() cache.Cache {
	if f.container == nil {
		return cache.NewMemoryCache(1000, "", 300*time.Second)
	}

	cacheInstance, err := f.container.Make("cache")
	if err != nil {
		return cache.NewMemoryCache(1000, "", 300*time.Second)
	}

	if cacheInterface, ok := cacheInstance.(cache.Cache); ok {
		return cacheInterface
	}

	return cache.NewMemoryCache(1000, "", 300*time.Second)
}

// getCacheManager returns the cache manager instance
func (f *CacheFacade) getCacheManager() *cache.CacheManager {
	if f.container == nil {
		return nil
	}

	managerInstance, err := f.container.Make("cache.manager")
	if err != nil {
		return nil
	}

	if manager, ok := managerInstance.(*cache.CacheManager); ok {
		return manager
	}

	return nil
}

// CacheGet retrieves a value from the cache
func CacheGet(key string) (interface{}, error) {
	return Cache.getCache().Get(context.Background(), key)
}

// CacheGetWithContext retrieves a value from the cache with context
func CacheGetWithContext(ctx context.Context, key string) (interface{}, error) {
	return Cache.getCache().Get(ctx, key)
}

// CachePut stores a value in the cache with TTL
func CachePut(key string, value interface{}, ttl time.Duration) error {
	return Cache.getCache().Set(context.Background(), key, value, ttl)
}

// CachePutWithContext stores a value in the cache with context and TTL
func CachePutWithContext(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return Cache.getCache().Set(ctx, key, value, ttl)
}

// CacheForever stores a value in the cache without expiration
func CacheForever(key string, value interface{}) error {
	return Cache.getCache().Forever(context.Background(), key, value)
}

// CacheForeverWithContext stores a value in the cache without expiration with context
func CacheForeverWithContext(ctx context.Context, key string, value interface{}) error {
	return Cache.getCache().Forever(ctx, key, value)
}

// CacheRemember gets a value from cache or stores it using a callback
func CacheRemember(key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	return Cache.getCache().Remember(context.Background(), key, ttl, callback)
}

// CacheRememberWithContext gets a value from cache or stores it using a callback with context
func CacheRememberWithContext(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	return Cache.getCache().Remember(ctx, key, ttl, callback)
}

// CacheRememberForever gets a value from cache or stores it forever using a callback
func CacheRememberForever(key string, callback func() (interface{}, error)) (interface{}, error) {
	return Cache.getCache().Remember(context.Background(), key, 0, callback)
}

// CacheRememberForeverWithContext gets a value from cache or stores it forever using a callback with context
func CacheRememberForeverWithContext(ctx context.Context, key string, callback func() (interface{}, error)) (interface{}, error) {
	return Cache.getCache().Remember(ctx, key, 0, callback)
}

// CacheForget removes a value from the cache
func CacheForget(key string) error {
	return Cache.getCache().Forget(context.Background(), key)
}

// CacheForgetWithContext removes a value from the cache with context
func CacheForgetWithContext(ctx context.Context, key string) error {
	return Cache.getCache().Forget(ctx, key)
}

// CacheFlush removes all values from the cache
func CacheFlush() error {
	return Cache.getCache().Flush(context.Background())
}

// CacheFlushWithContext removes all values from the cache with context
func CacheFlushWithContext(ctx context.Context) error {
	return Cache.getCache().Flush(ctx)
}

// CacheHas checks if a key exists in the cache
func CacheHas(key string) bool {
	return Cache.getCache().Has(context.Background(), key)
}

// CacheHasWithContext checks if a key exists in the cache with context
func CacheHasWithContext(ctx context.Context, key string) bool {
	return Cache.getCache().Has(ctx, key)
}

// CacheIncrement increments a numeric value in the cache
func CacheIncrement(key string, value int64) (int64, error) {
	return Cache.getCache().Increment(context.Background(), key, value)
}

// CacheIncrementWithContext increments a numeric value in the cache with context
func CacheIncrementWithContext(ctx context.Context, key string, value int64) (int64, error) {
	return Cache.getCache().Increment(ctx, key, value)
}

// CacheDecrement decrements a numeric value in the cache
func CacheDecrement(key string, value int64) (int64, error) {
	return Cache.getCache().Decrement(context.Background(), key, value)
}

// CacheDecrementWithContext decrements a numeric value in the cache with context
func CacheDecrementWithContext(ctx context.Context, key string, value int64) (int64, error) {
	return Cache.getCache().Decrement(ctx, key, value)
}

// CacheMany retrieves multiple values from the cache
func CacheMany(keys []string) (map[string]interface{}, error) {
	return Cache.getCache().Many(context.Background(), keys)
}

// CacheManyWithContext retrieves multiple values from the cache with context
func CacheManyWithContext(ctx context.Context, keys []string) (map[string]interface{}, error) {
	return Cache.getCache().Many(ctx, keys)
}

// CachePutMany stores multiple values in the cache
func CachePutMany(items map[string]interface{}, ttl time.Duration) error {
	return Cache.getCache().PutMany(context.Background(), items, ttl)
}

// CachePutManyWithContext stores multiple values in the cache with context
func CachePutManyWithContext(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	return Cache.getCache().PutMany(ctx, items, ttl)
}

// CacheTags returns a tagged cache instance
func CacheTags(tags ...string) cache.TaggedCache {
	return Cache.getCache().Tags(tags...)
}

// CacheStore returns a specific cache store by name
func CacheStore(name string) cache.Cache {
	manager := Cache.getCacheManager()
	if manager == nil {
		return cache.NewMemoryCache(1000, "", 300*time.Second)
	}

	store := manager.Get(name)
	if store == nil {
		return cache.NewMemoryCache(1000, "", 300*time.Second)
	}

	return store
}

// CacheAdd stores a value only if the key doesn't exist
func CacheAdd(key string, value interface{}, ttl time.Duration) (bool, error) {
	return Cache.getCache().Add(context.Background(), key, value, ttl)
}

// CacheAddWithContext stores a value only if the key doesn't exist with context
func CacheAddWithContext(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	return Cache.getCache().Add(ctx, key, value, ttl)
}

// CachePull retrieves and removes a value from the cache
func CachePull(key string) (interface{}, error) {
	return Cache.getCache().Pull(context.Background(), key)
}

// CachePullWithContext retrieves and removes a value from the cache with context
func CachePullWithContext(ctx context.Context, key string) (interface{}, error) {
	return Cache.getCache().Pull(ctx, key)
}

// CacheLock creates a cache-based lock
func CacheLock(key string, ttl time.Duration) *CacheLockInstance {
	return &CacheLockInstance{
		key:   key,
		ttl:   ttl,
		cache: Cache.getCache(),
	}
}

// CacheLockWithContext creates a cache-based lock with context
func CacheLockWithContext(ctx context.Context, key string, ttl time.Duration) *CacheLockInstance {
	return &CacheLockInstance{
		key:     key,
		ttl:     ttl,
		cache:   Cache.getCache(),
		context: ctx,
	}
}

// CacheLockInstance represents a cache-based lock
type CacheLockInstance struct {
	key     string
	ttl     time.Duration
	cache   cache.Cache
	context context.Context
}

// Acquire attempts to acquire the lock
func (l *CacheLockInstance) Acquire() bool {
	ctx := l.context
	if ctx == nil {
		ctx = context.Background()
	}

	// Try to set the lock key
	err := l.cache.Set(ctx, l.key, "locked", l.ttl)
	return err == nil
}

// Release releases the lock
func (l *CacheLockInstance) Release() error {
	ctx := l.context
	if ctx == nil {
		ctx = context.Background()
	}

	return l.cache.Delete(ctx, l.key)
}

// IsLocked checks if the lock is currently held
func (l *CacheLockInstance) IsLocked() bool {
	ctx := l.context
	if ctx == nil {
		ctx = context.Background()
	}

	return l.cache.Has(ctx, l.key)
}

// CacheThrottle creates a throttle using cache
func CacheThrottle(key string, maxAttempts int, decayMinutes int) *CacheThrottleInstance {
	return &CacheThrottleInstance{
		key:          key,
		maxAttempts:  maxAttempts,
		decayMinutes: decayMinutes,
		cache:        Cache.getCache(),
	}
}

// CacheThrottleWithContext creates a throttle using cache with context
func CacheThrottleWithContext(ctx context.Context, key string, maxAttempts int, decayMinutes int) *CacheThrottleInstance {
	return &CacheThrottleInstance{
		key:          key,
		maxAttempts:  maxAttempts,
		decayMinutes: decayMinutes,
		cache:        Cache.getCache(),
		context:      ctx,
	}
}

// CacheThrottleInstance represents a cache-based throttle
type CacheThrottleInstance struct {
	key          string
	maxAttempts  int
	decayMinutes int
	cache        cache.Cache
	context      context.Context
}

// TooManyAttempts checks if too many attempts have been made
func (t *CacheThrottleInstance) TooManyAttempts() bool {
	ctx := t.context
	if ctx == nil {
		ctx = context.Background()
	}

	attempts, err := t.cache.Get(ctx, t.key)
	if err != nil {
		return false
	}

	if count, ok := attempts.(int64); ok {
		return count >= int64(t.maxAttempts)
	}

	return false
}

// Hit records an attempt
func (t *CacheThrottleInstance) Hit() int64 {
	ctx := t.context
	if ctx == nil {
		ctx = context.Background()
	}

	ttl := time.Duration(t.decayMinutes) * time.Minute
	count, _ := t.cache.Increment(ctx, t.key, 1)

	// Set TTL on first hit
	if count == 1 {
		t.cache.Set(ctx, t.key, count, ttl)
	}

	return count
}

// AttemptsLeft returns the number of attempts left
func (t *CacheThrottleInstance) AttemptsLeft() int {
	ctx := t.context
	if ctx == nil {
		ctx = context.Background()
	}

	attempts, err := t.cache.Get(ctx, t.key)
	if err != nil {
		return t.maxAttempts
	}

	if count, ok := attempts.(int64); ok {
		left := t.maxAttempts - int(count)
		if left < 0 {
			return 0
		}
		return left
	}

	return t.maxAttempts
}

// Clear clears the throttle
func (t *CacheThrottleInstance) Clear() error {
	ctx := t.context
	if ctx == nil {
		ctx = context.Background()
	}

	return t.cache.Delete(ctx, t.key)
}

// CacheMissing checks if a key is missing from the cache
func CacheMissing(key string) bool {
	return Cache.getCache().Missing(context.Background(), key)
}

// CacheMissingWithContext checks if a key is missing from the cache with context
func CacheMissingWithContext(ctx context.Context, key string) bool {
	return Cache.getCache().Missing(ctx, key)
}

// CacheGetOrSet gets a value or sets it if missing
func CacheGetOrSet(key string, value interface{}, ttl time.Duration) (interface{}, error) {
	return Cache.getCache().GetOrSet(context.Background(), key, value, ttl)
}

// CacheGetOrSetWithContext gets a value or sets it if missing with context
func CacheGetOrSetWithContext(ctx context.Context, key string, value interface{}, ttl time.Duration) (interface{}, error) {
	return Cache.getCache().GetOrSet(ctx, key, value, ttl)
}

// CacheLock creates a cache lock
func CacheLock(key string, ttl time.Duration) (cache.Lock, error) {
	return Cache.getCache().Lock(context.Background(), key, ttl)
}

// CacheLockWithContext creates a cache lock with context
func CacheLockWithContext(ctx context.Context, key string, ttl time.Duration) (cache.Lock, error) {
	return Cache.getCache().Lock(ctx, key, ttl)
}

// Cache Statistics and Management

// CacheGetStats returns cache statistics
func CacheGetStats() map[string]interface{} {
	return Cache.getCache().GetStats()
}

// CacheGetPrefix returns the cache prefix
func CacheGetPrefix() string {
	return Cache.getCache().GetPrefix()
}

// Remember with callback function variations

// CacheRemember gets or sets a value using a callback
func CacheRemember(key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	return Cache.getCache().Remember(context.Background(), key, ttl, callback)
}

// CacheRememberWithContext gets or sets a value using a callback with context
func CacheRememberWithContext(ctx context.Context, key string, ttl time.Duration, callback func() (interface{}, error)) (interface{}, error) {
	return Cache.getCache().Remember(ctx, key, ttl, callback)
}

// Convenience methods for common operations

// CacheGetString retrieves a string value from cache
func CacheGetString(key string, defaultValue ...string) string {
	value, err := CacheGet(key)
	if err != nil || value == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	if str, ok := value.(string); ok {
		return str
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return ""
}

// CacheGetInt retrieves an integer value from cache
func CacheGetInt(key string, defaultValue ...int) int {
	value, err := CacheGet(key)
	if err != nil || value == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0
	}

	if i, ok := value.(int); ok {
		return i
	}
	if f, ok := value.(float64); ok {
		return int(f)
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return 0
}

// CacheGetBool retrieves a boolean value from cache
func CacheGetBool(key string, defaultValue ...bool) bool {
	value, err := CacheGet(key)
	if err != nil || value == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return false
	}

	if b, ok := value.(bool); ok {
		return b
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return false
}

// CacheGetFloat retrieves a float64 value from cache
func CacheGetFloat(key string, defaultValue ...float64) float64 {
	value, err := CacheGet(key)
	if err != nil || value == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0.0
	}

	if f, ok := value.(float64); ok {
		return f
	}
	if i, ok := value.(int); ok {
		return float64(i)
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return 0.0
}

// Atomic operations

// CacheAtomicIncrement atomically increments a value
func CacheAtomicIncrement(key string, amount int64) (int64, error) {
	return Cache.getCache().Increment(context.Background(), key, amount)
}

// CacheAtomicDecrement atomically decrements a value
func CacheAtomicDecrement(key string, amount int64) (int64, error) {
	return Cache.getCache().Decrement(context.Background(), key, amount)
}

// Tagged cache operations

// CacheTagged returns a tagged cache instance
func CacheTagged(tags ...string) cache.TaggedCache {
	return Cache.getCache().Tags(tags...)
}

// CacheFlushTags removes all values with the given tags
func CacheFlushTags(tags ...string) error {
	taggedCache := Cache.getCache().Tags(tags...)
	return taggedCache.FlushTags(context.Background(), tags...)
}

// CacheFlushTagsWithContext removes all values with the given tags with context
func CacheFlushTagsWithContext(ctx context.Context, tags ...string) error {
	taggedCache := Cache.getCache().Tags(tags...)
	return taggedCache.FlushTags(ctx, tags...)
}
