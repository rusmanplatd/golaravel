package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/database/seeders"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run database migrations",
	Long:  `Run database migrations to set up or update the database schema.`,
	RunE:  runMigrate, // Make base migrate command work directly
}

var migrateRollbackCmd = &cobra.Command{
	Use:   "rollback",
	Short: "Rollback migrations",
	Long:  `Rollback the last batch of migrations.`,
	RunE:  runMigrateRollback,
}

var migrateStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show migration status",
	Long:  `Show the status of all migrations.`,
	RunE:  runMigrateStatus,
}

var migrateFreshCmd = &cobra.Command{
	Use:   "fresh",
	Short: "Drop all tables and re-run migrations",
	Long:  `Drop all tables and re-run all migrations from the beginning.`,
	RunE:  runMigrateFresh,
}

var migrateRefreshCmd = &cobra.Command{
	Use:   "refresh",
	Short: "Rollback and re-run migrations",
	Long:  `Rollback all migrations and re-run them.`,
	RunE:  runMigrateRefresh,
}

var migrateResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Rollback all migrations",
	Long:  `Rollback all migrations.`,
	RunE:  runMigrateReset,
}

var migrateInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Create the migration repository",
	Long:  `Create the migration repository (migrations table).`,
	RunE:  runMigrateInstall,
}

func init() {
	// Add subcommands
	migrateCmd.AddCommand(migrateRollbackCmd)
	migrateCmd.AddCommand(migrateStatusCmd)
	migrateCmd.AddCommand(migrateFreshCmd)
	migrateCmd.AddCommand(migrateRefreshCmd)
	migrateCmd.AddCommand(migrateResetCmd)
	migrateCmd.AddCommand(migrateInstallCmd)

	// Add migrate command flags
	migrateCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
	migrateCmd.Flags().BoolP("force", "f", false, "Force migration in production")
	migrateCmd.Flags().IntP("step", "", 0, "Number of migrations to run")
	migrateCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateCmd.Flags().BoolP("pretend", "p", false, "Show SQL queries without executing")

	// Add rollback command flags
	migrateRollbackCmd.Flags().IntP("step", "", 1, "Number of migration batches to rollback")
	migrateRollbackCmd.Flags().BoolP("force", "f", false, "Force rollback in production")
	migrateRollbackCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateRollbackCmd.Flags().BoolP("pretend", "p", false, "Show SQL queries without executing")

	// Add fresh command flags
	migrateFreshCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
	migrateFreshCmd.Flags().BoolP("force", "f", false, "Force fresh migration in production")
	migrateFreshCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateFreshCmd.Flags().BoolP("drop-views", "", false, "Drop all views as well")

	// Add refresh command flags
	migrateRefreshCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
	migrateRefreshCmd.Flags().BoolP("force", "f", false, "Force refresh in production")
	migrateRefreshCmd.Flags().IntP("step", "", 0, "Number of migration batches to rollback")
	migrateRefreshCmd.Flags().StringP("path", "", "", "Path to migration files")

	// Add reset command flags
	migrateResetCmd.Flags().BoolP("force", "f", false, "Force reset in production")
	migrateResetCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateResetCmd.Flags().BoolP("pretend", "p", false, "Show SQL queries without executing")

	// Add status command flags
	migrateStatusCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateStatusCmd.Flags().BoolP("pending", "", false, "Show only pending migrations")
}

func runMigrate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")
	force, _ := cmd.Flags().GetBool("force")
	step, _ := cmd.Flags().GetInt("step")
	path, _ := cmd.Flags().GetString("path")
	pretend, _ := cmd.Flags().GetBool("pretend")

	if verbose {
		printInfo("Running database migrations...")
	}

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production. Use --force to run migrations in production.")
		return fmt.Errorf("migration cancelled - use --force to proceed in production")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Set migration path
	migrationPath := "database/migrations"
	if path != "" {
		migrationPath = path
	}

	// Create migration manager and run migrations
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, migrationPath)

	// Get pending migrations
	pending, err := migrationManager.GetPendingMigrations()
	if err != nil {
		printError(fmt.Sprintf("Failed to get pending migrations: %v", err))
		return err
	}

	if len(pending) == 0 {
		printInfo("Nothing to migrate")
		return nil
	}

	// Apply step limit if specified
	if step > 0 && len(pending) > step {
		pending = pending[:step]
	}

	if verbose {
		printInfo(fmt.Sprintf("Found %d pending migrations", len(pending)))
		for _, migration := range pending {
			printInfo(fmt.Sprintf("  - %s", migration.Name))
		}
	}

	// Show SQL queries if pretend mode
	if pretend {
		printInfo("Pretend mode - showing SQL queries without executing:")
		for _, migration := range pending {
			fmt.Printf("\n=== %s ===\n", migration.Name)
			fmt.Printf("%s\n", migration.UpSQL)
		}
		return nil
	}

	if err := migrationManager.RunMigrations(); err != nil {
		printError(fmt.Sprintf("Migration failed: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Migrated: %d migrations", len(pending)))

	// Run seeders if requested
	if seed {
		if verbose {
			printInfo("Running database seeders...")
		}

		if err := runSeeders(app); err != nil {
			printError(fmt.Sprintf("Seeding failed: %v", err))
			return err
		}

		printSuccess("Database seeded successfully")
	}

	return nil
}

func runMigrateRollback(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	step, _ := cmd.Flags().GetInt("step")
	force, _ := cmd.Flags().GetBool("force")
	path, _ := cmd.Flags().GetString("path")
	pretend, _ := cmd.Flags().GetBool("pretend")

	if verbose {
		printInfo("Rolling back database migrations...")
	}

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production. Use --force to rollback migrations in production.")
		return fmt.Errorf("rollback cancelled - use --force to proceed in production")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Set migration path
	migrationPath := "database/migrations"
	if path != "" {
		migrationPath = path
	}

	// Create migration manager and rollback migrations
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, migrationPath)

	// Show SQL queries if pretend mode
	if pretend {
		printInfo("Pretend mode - showing rollback SQL queries without executing:")
		// This would need to be implemented in the migration manager
		printWarning("Pretend mode for rollback not yet implemented")
		return nil
	}

	if err := migrationManager.RollbackMigrations(step); err != nil {
		printError(fmt.Sprintf("Rollback failed: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Rolled back: %d migration batch(es)", step))
	return nil
}

func runMigrateStatus(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	path, _ := cmd.Flags().GetString("path")
	pendingOnly, _ := cmd.Flags().GetBool("pending")

	if verbose {
		printInfo("Checking migration status...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Check database connection
	if err := app.GetDatabase().Ping(); err != nil {
		printError(fmt.Sprintf("Database connection failed: %v", err))
		return err
	}

	// Set migration path
	migrationPath := "database/migrations"
	if path != "" {
		migrationPath = path
	}

	// Create migration manager and get status
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, migrationPath)

	status, err := migrationManager.GetMigrationStatus()
	if err != nil {
		printError(fmt.Sprintf("Failed to get migration status: %v", err))
		return err
	}

	if len(status) == 0 {
		printInfo("No migration files found")
		return nil
	}

	// Filter pending only if requested
	if pendingOnly {
		var pendingStatus []*database.MigrationStatus
		for _, s := range status {
			if s.Status == "Pending" {
				pendingStatus = append(pendingStatus, s)
			}
		}
		status = pendingStatus
	}

	// Display migration status
	fmt.Printf("Migration Status:\n")
	fmt.Printf("%-50s %-15s %-8s %s\n", "Migration", "Status", "Batch", "Executed At")
	fmt.Printf("%s\n", strings.Repeat("-", 90))

	for _, s := range status {
		executedAt := ""
		batch := ""
		if s.Status == "Executed" {
			executedAt = s.ExecutedAt.Format("2006-01-02 15:04:05")
			batch = fmt.Sprintf("%d", s.Batch)
		}
		fmt.Printf("%-50s %-15s %-8s %s\n", s.Name, s.Status, batch, executedAt)
	}

	// Summary
	executed := 0
	pending := 0
	for _, s := range status {
		if s.Status == "Executed" {
			executed++
		} else {
			pending++
		}
	}

	fmt.Printf("\nSummary: %d executed, %d pending\n", executed, pending)
	return nil
}

func runMigrateFresh(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")
	force, _ := cmd.Flags().GetBool("force")
	path, _ := cmd.Flags().GetString("path")
	dropViews, _ := cmd.Flags().GetBool("drop-views")

	if verbose {
		printInfo("Dropping all tables and running fresh migrations...")
	}

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production. Use --force to run fresh migrations in production.")
		return fmt.Errorf("fresh migration cancelled - use --force to proceed in production")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Set migration path
	migrationPath := "database/migrations"
	if path != "" {
		migrationPath = path
	}

	// Create migration manager and run fresh migrations
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, migrationPath)

	if verbose {
		printInfo("Dropping all tables...")
	}

	// Drop views if requested
	if dropViews {
		if verbose {
			printInfo("Dropping all views...")
		}
		// This would need to be implemented in the migration manager
		printWarning("Drop views functionality not yet implemented")
	}

	if err := migrationManager.FreshMigrations(); err != nil {
		printError(fmt.Sprintf("Fresh migration failed: %v", err))
		return err
	}

	printSuccess("Fresh migrations completed successfully")

	// Run seeders if requested
	if seed {
		if verbose {
			printInfo("Running database seeders...")
		}

		if err := runSeeders(app); err != nil {
			printError(fmt.Sprintf("Seeding failed: %v", err))
			return err
		}

		printSuccess("Database seeded successfully")
	}

	return nil
}

func runMigrateRefresh(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")
	force, _ := cmd.Flags().GetBool("force")
	step, _ := cmd.Flags().GetInt("step")
	path, _ := cmd.Flags().GetString("path")

	if verbose {
		printInfo("Refreshing database migrations...")
	}

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production. Use --force to refresh migrations in production.")
		return fmt.Errorf("refresh cancelled - use --force to proceed in production")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Set migration path
	migrationPath := "database/migrations"
	if path != "" {
		migrationPath = path
	}

	// Create migration manager
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, migrationPath)

	// Rollback migrations
	if verbose {
		printInfo("Rolling back migrations...")
	}

	rollbackSteps := step
	if rollbackSteps == 0 {
		rollbackSteps = 999999 // Rollback all
	}

	if err := migrationManager.RollbackMigrations(rollbackSteps); err != nil {
		printError(fmt.Sprintf("Rollback failed: %v", err))
		return err
	}

	// Run migrations again
	if verbose {
		printInfo("Running migrations...")
	}

	if err := migrationManager.RunMigrations(); err != nil {
		printError(fmt.Sprintf("Migration failed: %v", err))
		return err
	}

	printSuccess("Database refreshed successfully")

	// Run seeders if requested
	if seed {
		if verbose {
			printInfo("Running database seeders...")
		}

		if err := runSeeders(app); err != nil {
			printError(fmt.Sprintf("Seeding failed: %v", err))
			return err
		}

		printSuccess("Database seeded successfully")
	}

	return nil
}

func runMigrateReset(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	path, _ := cmd.Flags().GetString("path")
	pretend, _ := cmd.Flags().GetBool("pretend")

	if verbose {
		printInfo("Resetting all migrations...")
	}

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production. Use --force to reset migrations in production.")
		return fmt.Errorf("reset cancelled - use --force to proceed in production")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Set migration path
	migrationPath := "database/migrations"
	if path != "" {
		migrationPath = path
	}

	// Create migration manager
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, migrationPath)

	// Show SQL queries if pretend mode
	if pretend {
		printInfo("Pretend mode - showing reset SQL queries without executing:")
		printWarning("Pretend mode for reset not yet implemented")
		return nil
	}

	// Rollback all migrations
	if err := migrationManager.RollbackMigrations(999999); err != nil {
		printError(fmt.Sprintf("Reset failed: %v", err))
		return err
	}

	printSuccess("All migrations reset successfully")
	return nil
}

func runMigrateInstall(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Creating migration repository...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	// Create migration manager
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, "database/migrations")

	// Create migrations table
	if err := migrationManager.CreateMigrationsTable(); err != nil {
		printError(fmt.Sprintf("Failed to create migrations table: %v", err))
		return err
	}

	printSuccess("Migration repository created successfully")
	return nil
}

// runSeeders runs database seeders
func runSeeders(app *framework.Application) error {
	printInfo("Running database seeders...")

	db := app.GetDatabase()
	if db == nil {
		return fmt.Errorf("database not available")
	}

	// Create and run the main database seeder
	databaseSeeder := seeders.NewDatabaseSeeder(db)
	if err := databaseSeeder.Run(); err != nil {
		return fmt.Errorf("failed to run database seeder: %w", err)
	}

	return nil
}

// isProduction checks if the application is running in production
func isProduction() bool {
	env := getAppEnv()
	return env == "production" || env == "prod"
}

// getAppEnv gets the application environment
func getAppEnv() string {
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}
	return env
}
