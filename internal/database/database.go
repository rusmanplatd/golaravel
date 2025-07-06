package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/rusman-plat-d/golaravel/config"
)

// Database manages database connections and operations
type Database struct {
	connections map[string]*gorm.DB
	config      *config.DatabaseConfig
	logger      logger.Interface
}

// NewDatabase creates a new database manager
func NewDatabase(cfg *config.DatabaseConfig, debug bool) (*Database, error) {
	db := &Database{
		connections: make(map[string]*gorm.DB),
		config:      cfg,
	}

	// Configure logger
	logLevel := logger.Silent
	if debug {
		logLevel = logger.Info
	}

	db.logger = logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  logLevel,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	// Initialize default connection
	if err := db.initConnection("default"); err != nil {
		return nil, fmt.Errorf("failed to initialize default database connection: %w", err)
	}

	return db, nil
}

// initConnection initializes a database connection
func (db *Database) initConnection(name string) error {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		db.config.Host,
		db.config.Port,
		db.config.Username,
		db.config.Password,
		db.config.Database,
		db.config.SSLMode,
	)

	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: db.logger,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Configure connection pool
	sqlDB, err := conn.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	sqlDB.SetMaxIdleConns(db.config.MaxIdle)
	sqlDB.SetMaxOpenConns(db.config.MaxOpen)
	sqlDB.SetConnMaxLifetime(time.Duration(db.config.MaxLife) * time.Second)

	db.connections[name] = conn
	return nil
}

// Connection returns a database connection by name
func (db *Database) Connection(name string) *gorm.DB {
	if name == "" {
		name = "default"
	}

	if conn, exists := db.connections[name]; exists {
		return conn
	}

	// Try to initialize the connection if it doesn't exist
	if err := db.initConnection(name); err != nil {
		log.Printf("Failed to initialize database connection %s: %v", name, err)
		return nil
	}

	return db.connections[name]
}

// Default returns the default database connection
func (db *Database) Default() *gorm.DB {
	return db.Connection("default")
}

// Close closes all database connections
func (db *Database) Close() error {
	var lastErr error
	for name, conn := range db.connections {
		if sqlDB, err := conn.DB(); err == nil {
			if err := sqlDB.Close(); err != nil {
				log.Printf("Failed to close database connection %s: %v", name, err)
				lastErr = err
			}
		}
	}
	return lastErr
}

// Ping checks if the database connection is alive
func (db *Database) Ping() error {
	conn := db.Default()
	if conn == nil {
		return fmt.Errorf("no default database connection")
	}

	sqlDB, err := conn.DB()
	if err != nil {
		return fmt.Errorf("failed to get underlying sql.DB: %w", err)
	}

	return sqlDB.Ping()
}

// AutoMigrate runs auto migration for the given models
func (db *Database) AutoMigrate(models ...interface{}) error {
	conn := db.Default()
	if conn == nil {
		return fmt.Errorf("no default database connection")
	}

	return conn.AutoMigrate(models...)
}

// Transaction executes a function within a database transaction
func (db *Database) Transaction(fn func(*gorm.DB) error) error {
	conn := db.Default()
	if conn == nil {
		return fmt.Errorf("no default database connection")
	}

	return conn.Transaction(fn)
}

// WithContext returns a new database instance with the given context
func (db *Database) WithContext(ctx interface{}) *gorm.DB {
	conn := db.Default()
	if conn == nil {
		return nil
	}

	// Type assertion for context.Context
	if ctx, ok := ctx.(interface{ Deadline() (time.Time, bool) }); ok {
		return conn.WithContext(ctx)
	}

	return conn
}

// GetStats returns database connection statistics
func (db *Database) GetStats() map[string]interface{} {
	stats := make(map[string]interface{})
	
	for name, conn := range db.connections {
		if sqlDB, err := conn.DB(); err == nil {
			dbStats := sqlDB.Stats()
			stats[name] = map[string]interface{}{
				"open_connections":     dbStats.OpenConnections,
				"in_use":              dbStats.InUse,
				"idle":                dbStats.Idle,
				"wait_count":          dbStats.WaitCount,
				"wait_duration":       dbStats.WaitDuration,
				"max_idle_closed":     dbStats.MaxIdleClosed,
				"max_idle_time_closed": dbStats.MaxIdleTimeClosed,
				"max_lifetime_closed": dbStats.MaxLifetimeClosed,
			}
		}
	}
	
	return stats
}

// Raw executes a raw SQL query
func (db *Database) Raw(sql string, values ...interface{}) *gorm.DB {
	conn := db.Default()
	if conn == nil {
		return nil
	}

	return conn.Raw(sql, values...)
}

// Exec executes a raw SQL statement
func (db *Database) Exec(sql string, values ...interface{}) *gorm.DB {
	conn := db.Default()
	if conn == nil {
		return nil
	}

	return conn.Exec(sql, values...)
}

// CreateDatabase creates a new database (useful for testing)
func (db *Database) CreateDatabase(dbName string) error {
	// Connect to postgres database to create the new database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		db.config.Host,
		db.config.Port,
		db.config.Username,
		db.config.Password,
		db.config.SSLMode,
	)

	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: db.logger,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to postgres database: %w", err)
	}

	// Create the database
	result := conn.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName))
	if result.Error != nil {
		return fmt.Errorf("failed to create database %s: %w", dbName, result.Error)
	}

	return nil
}

// DropDatabase drops a database (useful for testing)
func (db *Database) DropDatabase(dbName string) error {
	// Connect to postgres database to drop the database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		db.config.Host,
		db.config.Port,
		db.config.Username,
		db.config.Password,
		db.config.SSLMode,
	)

	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: db.logger,
	})
	if err != nil {
		return fmt.Errorf("failed to connect to postgres database: %w", err)
	}

	// Drop the database
	result := conn.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", dbName))
	if result.Error != nil {
		return fmt.Errorf("failed to drop database %s: %w", dbName, result.Error)
	}

	return nil
}

// DatabaseExists checks if a database exists
func (db *Database) DatabaseExists(dbName string) (bool, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=postgres sslmode=%s",
		db.config.Host,
		db.config.Port,
		db.config.Username,
		db.config.Password,
		db.config.SSLMode,
	)

	conn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: db.logger,
	})
	if err != nil {
		return false, fmt.Errorf("failed to connect to postgres database: %w", err)
	}

	var count int64
	result := conn.Raw("SELECT COUNT(*) FROM pg_database WHERE datname = ?", dbName).Scan(&count)
	if result.Error != nil {
		return false, fmt.Errorf("failed to check if database exists: %w", result.Error)
	}

	return count > 0, nil
} 