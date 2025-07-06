package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/rusman-plat-d/golaravel/config"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/session"
	"github.com/spf13/cobra"
)

// sessionCmd represents the session command
var sessionCmd = &cobra.Command{
	Use:   "session",
	Short: "Session management commands",
	Long:  `Manage application sessions with various operations like clearing, pruning, and database setup.`,
}

// sessionClearCmd clears all sessions
var sessionClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear all sessions",
	Long:  `Clear all sessions from the configured session store.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := clearSessions(); err != nil {
			fmt.Printf("Error clearing sessions: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Sessions cleared successfully!")
	},
}

// sessionPruneCmd removes expired sessions
var sessionPruneCmd = &cobra.Command{
	Use:   "prune",
	Short: "Remove expired sessions",
	Long:  `Remove expired sessions from the configured session store.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := pruneSessions(); err != nil {
			fmt.Printf("Error pruning sessions: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Expired sessions pruned successfully!")
	},
}

// sessionTableCmd creates session database table
var sessionTableCmd = &cobra.Command{
	Use:   "table",
	Short: "Create session database table",
	Long:  `Create the session database table for database-based session storage.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := createSessionTable(); err != nil {
			fmt.Printf("Error creating session table: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Session table created successfully!")
	},
}

// sessionStatsCmd shows session statistics
var sessionStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show session statistics",
	Long:  `Display statistics about current sessions.`,
	Run: func(cmd *cobra.Command, args []string) {
		if err := showSessionStats(); err != nil {
			fmt.Printf("Error showing session stats: %v\n", err)
			os.Exit(1)
		}
	},
}

// sessionGcCmd runs garbage collection on sessions
var sessionGcCmd = &cobra.Command{
	Use:   "gc",
	Short: "Run session garbage collection",
	Long:  `Run garbage collection to clean up expired sessions and optimize storage.`,
	Run: func(cmd *cobra.Command, args []string) {
		maxAge, _ := cmd.Flags().GetString("max-age")

		if err := runSessionGC(maxAge); err != nil {
			fmt.Printf("Error running session garbage collection: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Session garbage collection completed successfully!")
	},
}

func init() {
	// Add session commands to root
	rootCmd.AddCommand(sessionCmd)

	// Add subcommands
	sessionCmd.AddCommand(sessionClearCmd)
	sessionCmd.AddCommand(sessionPruneCmd)
	sessionCmd.AddCommand(sessionTableCmd)
	sessionCmd.AddCommand(sessionStatsCmd)
	sessionCmd.AddCommand(sessionGcCmd)

	// Add flags
	sessionGcCmd.Flags().StringP("max-age", "a", "24h", "Maximum age of sessions to keep (e.g., 24h, 7d)")
}

// clearSessions clears all sessions
func clearSessions() error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create logger
	loggerConfig := &logger.Config{
		Level:       logger.InfoLevel,
		Environment: cfg.App.Env,
	}
	log, err := logger.NewLogger(loggerConfig)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// Create session store based on driver
	var store session.Store
	switch cfg.Session.Driver {
	case "file":
		store, err = session.NewFileStore(cfg.Session.Path, log)
		if err != nil {
			return fmt.Errorf("failed to create file store: %w", err)
		}
	case "database":
		// Create database connection
		db, err := database.NewDatabase(&cfg.Database, cfg.App.Debug)
		if err != nil {
			return fmt.Errorf("failed to create database connection: %w", err)
		}

		tableName := cfg.Session.Table
		if tableName == "" {
			tableName = "sessions"
		}

		store, err = session.NewDatabaseStore(db.Default(), tableName, log)
		if err != nil {
			return fmt.Errorf("failed to create database store: %w", err)
		}
	default:
		store = session.NewMemoryStore()
	}

	// Clear all sessions
	ctx := context.Background()
	return store.Flush(ctx)
}

// pruneSessions removes expired sessions
func pruneSessions() error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create logger
	loggerConfig := &logger.Config{
		Level:       logger.InfoLevel,
		Environment: cfg.App.Env,
	}
	log, err := logger.NewLogger(loggerConfig)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// Create session store based on driver
	var store session.Store
	switch cfg.Session.Driver {
	case "file":
		store, err = session.NewFileStore(cfg.Session.Path, log)
		if err != nil {
			return fmt.Errorf("failed to create file store: %w", err)
		}
	case "database":
		// Create database connection
		db, err := database.NewDatabase(&cfg.Database, cfg.App.Debug)
		if err != nil {
			return fmt.Errorf("failed to create database connection: %w", err)
		}

		tableName := cfg.Session.Table
		if tableName == "" {
			tableName = "sessions"
		}

		store, err = session.NewDatabaseStore(db.Default(), tableName, log)
		if err != nil {
			return fmt.Errorf("failed to create database store: %w", err)
		}
	default:
		store = session.NewMemoryStore()
	}

	// Prune expired sessions
	ctx := context.Background()
	return store.GC(ctx)
}

// createSessionTable creates the session database table
func createSessionTable() error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create database connection
	db, err := database.NewDatabase(&cfg.Database, cfg.App.Debug)
	if err != nil {
		return fmt.Errorf("failed to create database connection: %w", err)
	}

	// Get table name
	tableName := cfg.Session.Table
	if tableName == "" {
		tableName = "sessions"
	}

	// Create table using the session model
	if err := db.Default().AutoMigrate(&session.SessionModel{}); err != nil {
		return fmt.Errorf("failed to migrate session table: %w", err)
	}

	// Create indexes
	indexSQL := fmt.Sprintf(`
		CREATE INDEX IF NOT EXISTS idx_%s_user_id ON %s (user_id);
		CREATE INDEX IF NOT EXISTS idx_%s_last_activity ON %s (last_activity);
		CREATE INDEX IF NOT EXISTS idx_%s_expires_at ON %s (expires_at);
	`, tableName, tableName, tableName, tableName, tableName, tableName)

	if err := db.Default().Exec(indexSQL).Error; err != nil {
		return fmt.Errorf("failed to create session table indexes: %w", err)
	}

	return nil
}

// showSessionStats displays session statistics
func showSessionStats() error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Printf("Session Configuration:\n")
	fmt.Printf("  Driver: %s\n", cfg.Session.Driver)
	fmt.Printf("  Lifetime: %d minutes\n", cfg.Session.Lifetime)
	fmt.Printf("  Name: %s\n", cfg.Session.Name)
	fmt.Printf("  Path: %s\n", cfg.Session.Path)
	fmt.Printf("  Domain: %s\n", cfg.Session.Domain)
	fmt.Printf("  Secure: %t\n", cfg.Session.Secure)
	fmt.Printf("  HTTP Only: %t\n", cfg.Session.HTTPOnly)
	fmt.Printf("  Same Site: %s\n", cfg.Session.SameSite)

	// Show driver-specific stats
	switch cfg.Session.Driver {
	case "database":
		return showDatabaseSessionStats(cfg)
	case "file":
		return showFileSessionStats(cfg)
	default:
		fmt.Printf("\nMemory session store - statistics not available\n")
	}

	return nil
}

// showDatabaseSessionStats shows database session statistics
func showDatabaseSessionStats(cfg *config.Config) error {
	// Create database connection
	db, err := database.NewDatabase(&cfg.Database, cfg.App.Debug)
	if err != nil {
		return fmt.Errorf("failed to create database connection: %w", err)
	}

	tableName := cfg.Session.Table
	if tableName == "" {
		tableName = "sessions"
	}

	// Get total sessions
	var totalSessions int64
	if err := db.Default().Table(tableName).Count(&totalSessions).Error; err != nil {
		return fmt.Errorf("failed to count sessions: %w", err)
	}

	// Get active sessions (last 24 hours)
	var activeSessions int64
	cutoff := time.Now().Add(-24 * time.Hour)
	if err := db.Default().Table(tableName).Where("last_activity > ?", cutoff).Count(&activeSessions).Error; err != nil {
		return fmt.Errorf("failed to count active sessions: %w", err)
	}

	// Get expired sessions
	var expiredSessions int64
	if err := db.Default().Table(tableName).Where("expires_at < ?", time.Now()).Count(&expiredSessions).Error; err != nil {
		return fmt.Errorf("failed to count expired sessions: %w", err)
	}

	fmt.Printf("\nDatabase Session Statistics:\n")
	fmt.Printf("  Table: %s\n", tableName)
	fmt.Printf("  Total Sessions: %d\n", totalSessions)
	fmt.Printf("  Active Sessions (24h): %d\n", activeSessions)
	fmt.Printf("  Expired Sessions: %d\n", expiredSessions)

	return nil
}

// showFileSessionStats shows file session statistics
func showFileSessionStats(cfg *config.Config) error {
	sessionPath := cfg.Session.Path
	if sessionPath == "" {
		sessionPath = "storage/sessions"
	}

	// Check if directory exists
	if _, err := os.Stat(sessionPath); os.IsNotExist(err) {
		fmt.Printf("\nFile Session Statistics:\n")
		fmt.Printf("  Path: %s\n", sessionPath)
		fmt.Printf("  Status: Directory does not exist\n")
		return nil
	}

	// Count files in directory
	files, err := os.ReadDir(sessionPath)
	if err != nil {
		return fmt.Errorf("failed to read session directory: %w", err)
	}

	totalFiles := len(files)
	var totalSize int64

	for _, file := range files {
		if !file.IsDir() {
			info, err := file.Info()
			if err == nil {
				totalSize += info.Size()
			}
		}
	}

	fmt.Printf("\nFile Session Statistics:\n")
	fmt.Printf("  Path: %s\n", sessionPath)
	fmt.Printf("  Total Session Files: %d\n", totalFiles)
	fmt.Printf("  Total Size: %d bytes\n", totalSize)

	return nil
}

// runSessionGC runs session garbage collection
func runSessionGC(maxAgeStr string) error {
	// Parse max age
	maxAge, err := time.ParseDuration(maxAgeStr)
	if err != nil {
		return fmt.Errorf("invalid max-age format: %w", err)
	}

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Create logger
	loggerConfig := &logger.Config{
		Level:       logger.InfoLevel,
		Environment: cfg.App.Env,
	}
	log, err := logger.NewLogger(loggerConfig)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}

	// Run garbage collection based on driver
	switch cfg.Session.Driver {
	case "database":
		return runDatabaseSessionGC(cfg, maxAge)
	case "file":
		return runFileSessionGC(cfg, maxAge, log)
	default:
		fmt.Printf("Garbage collection not needed for memory sessions\n")
	}

	return nil
}

// runDatabaseSessionGC runs garbage collection on database sessions
func runDatabaseSessionGC(cfg *config.Config, maxAge time.Duration) error {
	// Create database connection
	db, err := database.NewDatabase(&cfg.Database, cfg.App.Debug)
	if err != nil {
		return fmt.Errorf("failed to create database connection: %w", err)
	}

	tableName := cfg.Session.Table
	if tableName == "" {
		tableName = "sessions"
	}

	// Calculate cutoff time
	cutoff := time.Now().Add(-maxAge)

	// Delete expired sessions
	result := db.Default().Exec(fmt.Sprintf("DELETE FROM %s WHERE last_activity < ?", tableName), cutoff)
	if result.Error != nil {
		return fmt.Errorf("failed to delete expired sessions: %w", result.Error)
	}

	fmt.Printf("Deleted %d expired sessions from database\n", result.RowsAffected)
	return nil
}

// runFileSessionGC runs garbage collection on file sessions
func runFileSessionGC(cfg *config.Config, maxAge time.Duration, log logger.Logger) error {
	sessionPath := cfg.Session.Path
	if sessionPath == "" {
		sessionPath = "storage/sessions"
	}

	// Check if directory exists
	if _, err := os.Stat(sessionPath); os.IsNotExist(err) {
		fmt.Printf("Session directory does not exist: %s\n", sessionPath)
		return nil
	}

	// Create file store to use its GC method
	store, err := session.NewFileStore(sessionPath, log)
	if err != nil {
		return fmt.Errorf("failed to create file store: %w", err)
	}

	// Run garbage collection
	ctx := context.Background()
	if err := store.GC(ctx); err != nil {
		return fmt.Errorf("failed to run garbage collection: %w", err)
	}

	fmt.Printf("File session garbage collection completed\n")
	return nil
}
