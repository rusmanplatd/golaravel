package providers

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/config"
	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/queue"
	"gorm.io/gorm"
)

// QueueServiceProvider provides queue management services
type QueueServiceProvider struct {
	container *container.Container
}

// NewQueueServiceProvider creates a new queue service provider
func NewQueueServiceProvider(container *container.Container) *QueueServiceProvider {
	return &QueueServiceProvider{
		container: container,
	}
}

// Register registers the queue services in the container
func (p *QueueServiceProvider) Register() error {
	// Register queue manager as singleton
	p.container.Singleton("queue.manager", func() (interface{}, error) {
		// Get configuration
		configInstance, err := p.container.Make("config")
		if err != nil {
			return nil, fmt.Errorf("failed to get config: %w", err)
		}

		cfg, ok := configInstance.(*config.Config)
		if !ok {
			return nil, fmt.Errorf("invalid config type")
		}

		// Get logger
		loggerInstance, err := p.container.Make("logger")
		if err != nil {
			return nil, fmt.Errorf("failed to get logger: %w", err)
		}

		log, ok := loggerInstance.(logger.Logger)
		if !ok {
			return nil, fmt.Errorf("invalid logger type")
		}

		// Set default values
		driver := cfg.Queue.Connection
		if driver == "" {
			driver = "sync"
		}

		defaultQueueName := "default"

		// Create queue manager
		manager := queue.NewQueueManager(defaultQueueName)

		// Register queues based on driver
		switch driver {
		case "sync":
			syncQueue := queue.NewSyncQueue()
			manager.Register("sync", syncQueue)
			manager.Register("default", syncQueue)

		case "database":
			// Get database connection
			db, err := p.container.Make("db")
			if err != nil {
				log.Error("Failed to get database for queue, falling back to sync", logger.Any("error", err))
				syncQueue := queue.NewSyncQueue()
				manager.Register("sync", syncQueue)
				manager.Register("default", syncQueue)
			} else {
				database, ok := db.(*gorm.DB)
				if !ok {
					log.Error("Invalid database type for queue, falling back to sync")
					syncQueue := queue.NewSyncQueue()
					manager.Register("sync", syncQueue)
					manager.Register("default", syncQueue)
				} else {
					tableName := "jobs"

					// Auto-migrate jobs table
					if err := p.migrateJobsTable(database, tableName); err != nil {
						log.Error("Failed to migrate jobs table, falling back to sync", logger.Any("error", err))
						syncQueue := queue.NewSyncQueue()
						manager.Register("sync", syncQueue)
						manager.Register("default", syncQueue)
					} else {
						dbQueue := queue.NewDatabaseQueue(database, tableName)
						manager.Register("database", dbQueue)
						manager.Register("default", dbQueue)
					}
				}
			}

		case "redis":
			// Create Redis client
			redisConfig := queue.RedisQueueConfig{
				Host:         cfg.Queue.RedisHost,
				Port:         cfg.Queue.RedisPort,
				Password:     cfg.Queue.RedisPass,
				DB:           cfg.Queue.RedisDB,
				KeyPrefix:    "queue",
				MaxRetries:   3,
				PoolSize:     10,
				MinIdleConns: 5,
				MaxConnAge:   30 * time.Minute,
				IdleTimeout:  5 * time.Minute,
			}

			if redisConfig.Host == "" {
				redisConfig.Host = "localhost"
			}
			if redisConfig.Port == "" {
				redisConfig.Port = "6379"
			}

			redisClient := queue.NewRedisClient(redisConfig)

			// Test Redis connection
			if err := redisClient.Ping(context.Background()).Err(); err != nil {
				log.Error("Failed to connect to Redis for queue, falling back to sync", logger.Any("error", err))
				syncQueue := queue.NewSyncQueue()
				manager.Register("sync", syncQueue)
				manager.Register("default", syncQueue)
			} else {
				redisQueue := queue.NewRedisQueue(redisClient, redisConfig.KeyPrefix)
				manager.Register("redis", redisQueue)
				manager.Register("default", redisQueue)
				log.Info("Redis queue initialized successfully")
			}

		default:
			log.Warn("Unknown queue driver, falling back to sync queue", logger.String("driver", driver))
			syncQueue := queue.NewSyncQueue()
			manager.Register("sync", syncQueue)
			manager.Register("default", syncQueue)
		}

		return manager, nil
	})

	// Register job registry as singleton
	p.container.Singleton("queue.registry", func() (interface{}, error) {
		registry := queue.NewJobRegistry()

		// Register common job types
		registry.Register("function", func() queue.Job {
			return &queue.FunctionJob{}
		})

		return registry, nil
	})

	return nil
}

// Boot boots the queue services
func (p *QueueServiceProvider) Boot() error {
	// Any additional setup can be done here
	return nil
}

// migrateJobsTable creates the jobs table if it doesn't exist
func (p *QueueServiceProvider) migrateJobsTable(db *gorm.DB, tableName string) error {
	// Check if table exists
	if db.Migrator().HasTable(tableName) {
		return nil
	}

	// Create jobs table
	return db.Exec(fmt.Sprintf(`
		CREATE TABLE %s (
			id VARCHAR(26) PRIMARY KEY,
			queue VARCHAR(255) NOT NULL,
			name VARCHAR(255) NOT NULL,
			payload TEXT NOT NULL,
			priority INTEGER DEFAULT 5,
			status VARCHAR(50) DEFAULT 'pending',
			attempts INTEGER DEFAULT 0,
			max_retries INTEGER DEFAULT 3,
			timeout BIGINT DEFAULT 30,
			tags TEXT,
			metadata TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			available_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			processed_at TIMESTAMP NULL,
			failed_at TIMESTAMP NULL,
			error TEXT
		);
	`, tableName)).Error
}

// QueueConfig represents queue configuration structure
type QueueConfig struct {
	Connection string `mapstructure:"connection"`
	Queue      string `mapstructure:"queue"`
	Retry      struct {
		Times int           `mapstructure:"times"`
		Delay time.Duration `mapstructure:"delay"`
	} `mapstructure:"retry"`
	Database struct {
		Connection string `mapstructure:"connection"`
		Table      string `mapstructure:"table"`
	} `mapstructure:"database"`
	Redis struct {
		Host     string `mapstructure:"host"`
		Port     string `mapstructure:"port"`
		Password string `mapstructure:"password"`
		DB       int    `mapstructure:"db"`
	} `mapstructure:"redis"`
}
