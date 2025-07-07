package providers

import (
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/config"
	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/session"
	"gorm.io/gorm"
)

// SessionServiceProvider provides session management services
type SessionServiceProvider struct {
	container *container.Container
}

// NewSessionServiceProvider creates a new session service provider
func NewSessionServiceProvider(container *container.Container) *SessionServiceProvider {
	return &SessionServiceProvider{
		container: container,
	}
}

// Register registers the session services in the container
func (p *SessionServiceProvider) Register() error {
	// Register session manager as singleton
	p.container.Singleton("session.manager", func() (interface{}, error) {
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
		driver := cfg.Session.Driver
		if driver == "" {
			driver = "memory"
		}

		lifetime := time.Duration(cfg.Session.Lifetime) * time.Second
		if lifetime == 0 {
			lifetime = 2 * time.Hour
		}

		cookieName := cfg.Session.Name
		if cookieName == "" {
			cookieName = "golaravel_session"
		}

		cookiePath := cfg.Session.Path
		if cookiePath == "" {
			cookiePath = "/"
		}

		sessionPath := "storage/sessions"
		if cfg.Session.Path != "" {
			sessionPath = cfg.Session.Path
		}

		tableName := cfg.Session.Table
		if tableName == "" {
			tableName = "sessions"
		}

		// Create session store based on driver
		var store session.Store
		switch driver {
		case "memory":
			store = session.NewMemoryStore()
		case "file":
			store, err = session.NewFileStore(sessionPath, log)
			if err != nil {
				log.Error("Failed to create file store, falling back to memory", logger.Any("error", err))
				store = session.NewMemoryStore()
			}
		case "database":
			// Get database connection
			db, err := p.container.Make("db")
			if err != nil {
				log.Error("Failed to get database, falling back to memory", logger.Any("error", err))
				store = session.NewMemoryStore()
			} else {
				database, ok := db.(*gorm.DB)
				if !ok {
					log.Error("Invalid database type, falling back to memory")
					store = session.NewMemoryStore()
				} else {
					sessionConfig := session.Config{
						Driver: "database",
						Database: session.DBConfig{
							Connection: "default",
							Table:      tableName,
						},
					}
					store, err = session.CreateStoreWithDB(sessionConfig, database, log)
					if err != nil {
						log.Error("Failed to create database store, falling back to memory", logger.Any("error", err))
						store = session.NewMemoryStore()
					}
				}
			}
		default:
			// Default to memory store
			store = session.NewMemoryStore()
		}

		// Create session configuration
		sessionConfig := session.Config{
			Driver:     driver,
			Lifetime:   lifetime,
			Encrypt:    false, // TODO: Add encryption support
			CookieName: cookieName,
			CookiePath: cookiePath,
			Domain:     cfg.Session.Domain,
			Secure:     cfg.Session.Secure,
			HttpOnly:   cfg.Session.HTTPOnly,
			SameSite:   cfg.Session.SameSite,
			Files: session.FileConfig{
				Path: sessionPath,
			},
			Database: session.DBConfig{
				Connection: "default",
				Table:      tableName,
			},
		}

		// Create session manager
		manager := session.NewManager(store, sessionConfig, log)

		return manager, nil
	})

	return nil
}

// Boot boots the session services
func (p *SessionServiceProvider) Boot() error {
	// Any additional setup can be done here
	return nil
}
