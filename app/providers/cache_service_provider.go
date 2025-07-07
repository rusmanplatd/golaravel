package providers

import (
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/config"
	"github.com/rusman-plat-d/golaravel/internal/cache"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"gorm.io/gorm"
)

// CacheServiceProvider provides cache services
type CacheServiceProvider struct{}

// NewCacheServiceProvider creates a new cache service provider
func NewCacheServiceProvider() *CacheServiceProvider {
	return &CacheServiceProvider{}
}

// Register registers cache services in the container
func (p *CacheServiceProvider) Register(app *framework.Application) error {
	// Register cache manager as singleton
	app.Singleton("cache.manager", func() interface{} {
		cfg := app.GetConfig()
		manager := cache.NewCacheManager(cfg.Cache.Driver)

		// Register configured cache store
		cacheStore, err := p.createCacheStore(cfg, app)
		if err != nil {
			app.GetLogger().Error("Failed to create cache store", logger.ErrorField(err))
			// Return memory cache as fallback
			memoryCache := cache.NewMemoryCache(1000, cfg.Cache.Prefix, time.Duration(cfg.Cache.TTL)*time.Second)
			manager.Store(cfg.Cache.Driver, memoryCache)
			return manager
		}

		manager.Store(cfg.Cache.Driver, cacheStore)
		return manager
	})

	// Register default cache store
	app.Singleton("cache", func() interface{} {
		manager, err := app.Make("cache.manager")
		if err != nil {
			app.GetLogger().Error("Failed to get cache manager", logger.ErrorField(err))
			return cache.NewMemoryCache(1000, "", 300*time.Second)
		}

		if cacheManager, ok := manager.(*cache.CacheManager); ok {
			return cacheManager.Default()
		}

		return cache.NewMemoryCache(1000, "", 300*time.Second)
	})

	// Register permission cache
	app.Singleton("cache.permission", func() interface{} {
		cacheStore, err := app.Make("cache")
		if err != nil {
			app.GetLogger().Error("Failed to get cache store", logger.ErrorField(err))
			return nil
		}

		if cacheInterface, ok := cacheStore.(cache.Cache); ok {
			return cache.NewPermissionCache(cacheInterface, app.GetLogger(), 15*time.Minute)
		}

		return nil
	})

	return nil
}

// Boot boots the cache service provider
func (p *CacheServiceProvider) Boot(app *framework.Application) error {
	// Cache is ready to use after registration
	app.GetLogger().Info("Cache service provider booted successfully")
	return nil
}

// createCacheStore creates a cache store based on configuration
func (p *CacheServiceProvider) createCacheStore(cfg *config.Config, app *framework.Application) (cache.Cache, error) {
	ttl := time.Duration(cfg.Cache.TTL) * time.Second
	if ttl == 0 {
		ttl = 300 * time.Second // Default 5 minutes
	}

	switch cfg.Cache.Driver {
	case "memory":
		return cache.NewMemoryCache(1000, cfg.Cache.Prefix, ttl), nil

	case "redis":
		redisConfig := cache.RedisConfig{
			Host:     cfg.Cache.RedisHost,
			Port:     cfg.Cache.RedisPort,
			Password: cfg.Cache.RedisPass,
			DB:       cfg.Cache.RedisDB,
		}

		if redisConfig.Host == "" {
			redisConfig.Host = "localhost"
		}
		if redisConfig.Port == "" {
			redisConfig.Port = "6379"
		}

		return cache.NewRedisCache(redisConfig, cfg.Cache.Prefix, ttl)

	case "database":
		db, err := app.Make("database")
		if err != nil {
			return nil, fmt.Errorf("failed to get database: %w", err)
		}

		if gormDB, ok := db.(*gorm.DB); ok {
			tableName := cfg.Cache.DatabaseTable
			if tableName == "" {
				tableName = "cache"
			}

			cacheConfig := cache.Config{
				Driver: "database",
				TTL:    ttl,
				Prefix: cfg.Cache.Prefix,
				Database: cache.DatabaseConfig{
					Connection: "default",
					Table:      tableName,
				},
			}
			return cache.CreateCacheWithDB(cacheConfig, gormDB)
		}

		return nil, fmt.Errorf("database is not a GORM instance")

	default:
		app.GetLogger().Warn(fmt.Sprintf("Unknown cache driver '%s', falling back to memory cache", cfg.Cache.Driver))
		return cache.NewMemoryCache(1000, cfg.Cache.Prefix, ttl), nil
	}
}
