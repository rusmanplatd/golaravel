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

		// Get encryption key from config
		encryptionEnabled := cfg.Session.Encrypt
		var encrypter session.Encrypter

		// Implement Laravel-style session encryption
		if encryptionEnabled {
			// Get encryption key from app config
			appKey := cfg.App.Key
			if appKey == "" {
				log.Warn("Session encryption enabled but app key is empty, encryption will be disabled")
			} else {
				// Create encrypter with app key
				encrypterInstance, err := p.container.Make("encrypter")
				if err != nil {
					log.Error("Failed to get encrypter, encryption will be disabled", logger.Any("error", err))
				} else {
					if enc, ok := encrypterInstance.(session.Encrypter); ok {
						encrypter = enc
						log.Info("Session encryption enabled")
					} else {
						log.Error("Invalid encrypter type, encryption will be disabled")
					}
				}
			}
		}

		// Create session configuration
		sessionConfig := session.Config{
			Driver:     driver,
			Lifetime:   lifetime,
			Encrypt:    encryptionEnabled && encrypter != nil, // Enable encryption if configured and encrypter is available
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

		// Set encrypter if available
		if encrypter != nil {
			manager.SetEncrypter(encrypter)
		}

		return manager, nil
	})

	// Register session encrypter as singleton
	p.container.Singleton("session.encrypter", func() (interface{}, error) {
		// Get configuration
		configInstance, err := p.container.Make("config")
		if err != nil {
			return nil, fmt.Errorf("failed to get config: %w", err)
		}

		cfg, ok := configInstance.(*config.Config)
		if !ok {
			return nil, fmt.Errorf("invalid config type")
		}

		// Get app key from config
		appKey := cfg.App.Key
		if appKey == "" {
			return nil, fmt.Errorf("app key is required for session encryption")
		}

		// Create encrypter with app key
		encrypter := session.NewAESEncrypter(appKey)
		return encrypter, nil
	})

	return nil
}

// Boot boots the session services
func (p *SessionServiceProvider) Boot() error {
	// Any additional setup can be done here
	return nil
}
