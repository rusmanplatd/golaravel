package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/database/seeders"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/framework"
)

var migrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Run database migrations",
	Long:  `Run database migrations to set up or update the database schema.`,
	RunE:  runMigrate,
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
	Long:  `Show the status of all migrations with detailed information.`,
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

var migrateWipeCmd = &cobra.Command{
	Use:   "wipe",
	Short: "Drop all tables, views, and types",
	Long:  `Drop all tables, views, and types from the database.`,
	RunE:  runMigrateWipe,
}

// Color functions for better output
var (
	colorInfo    = color.New(color.FgCyan).SprintFunc()
	colorSuccess = color.New(color.FgGreen).SprintFunc()
	colorWarning = color.New(color.FgYellow).SprintFunc()
	colorError   = color.New(color.FgRed).SprintFunc()
	colorBold    = color.New(color.Bold).SprintFunc()
)

func init() {
	// Add subcommands
	migrateCmd.AddCommand(migrateRollbackCmd)
	migrateCmd.AddCommand(migrateStatusCmd)
	migrateCmd.AddCommand(migrateFreshCmd)
	migrateCmd.AddCommand(migrateRefreshCmd)
	migrateCmd.AddCommand(migrateResetCmd)
	migrateCmd.AddCommand(migrateInstallCmd)
	migrateCmd.AddCommand(migrateWipeCmd)

	// Add migrate command flags
	migrateCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
	migrateCmd.Flags().BoolP("force", "f", false, "Force migration in production")
	migrateCmd.Flags().IntP("step", "", 0, "Number of migrations to run (0 = all)")
	migrateCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateCmd.Flags().BoolP("pretend", "p", false, "Show SQL queries without executing")
	migrateCmd.Flags().BoolP("isolated", "", false, "Run migrations in separate transactions")
	migrateCmd.Flags().StringP("database", "", "", "Database connection to use")

	// Add rollback command flags
	migrateRollbackCmd.Flags().IntP("step", "", 1, "Number of migration batches to rollback")
	migrateRollbackCmd.Flags().BoolP("force", "f", false, "Force rollback in production")
	migrateRollbackCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateRollbackCmd.Flags().BoolP("pretend", "p", false, "Show SQL queries without executing")
	migrateRollbackCmd.Flags().StringP("database", "", "", "Database connection to use")

	// Add fresh command flags
	migrateFreshCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
	migrateFreshCmd.Flags().BoolP("force", "f", false, "Force fresh migration in production")
	migrateFreshCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateFreshCmd.Flags().BoolP("drop-views", "", false, "Drop all views as well")
	migrateFreshCmd.Flags().BoolP("drop-types", "", false, "Drop all types as well")
	migrateFreshCmd.Flags().StringP("database", "", "", "Database connection to use")

	// Add refresh command flags
	migrateRefreshCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
	migrateRefreshCmd.Flags().BoolP("force", "f", false, "Force refresh in production")
	migrateRefreshCmd.Flags().IntP("step", "", 0, "Number of migration batches to rollback")
	migrateRefreshCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateRefreshCmd.Flags().StringP("database", "", "", "Database connection to use")

	// Add reset command flags
	migrateResetCmd.Flags().BoolP("force", "f", false, "Force reset in production")
	migrateResetCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateResetCmd.Flags().BoolP("pretend", "p", false, "Show SQL queries without executing")
	migrateResetCmd.Flags().StringP("database", "", "", "Database connection to use")

	// Add status command flags
	migrateStatusCmd.Flags().StringP("path", "", "", "Path to migration files")
	migrateStatusCmd.Flags().BoolP("pending", "", false, "Show only pending migrations")
	migrateStatusCmd.Flags().BoolP("json", "", false, "Output as JSON")
	migrateStatusCmd.Flags().StringP("database", "", "", "Database connection to use")

	// Add wipe command flags
	migrateWipeCmd.Flags().BoolP("force", "f", false, "Force wipe in production")
	migrateWipeCmd.Flags().BoolP("drop-views", "", false, "Drop all views as well")
	migrateWipeCmd.Flags().BoolP("drop-types", "", false, "Drop all types as well")
	migrateWipeCmd.Flags().StringP("database", "", "", "Database connection to use")
}

func runMigrate(cmd *cobra.Command, args []string) error {
	startTime := time.Now()
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")
	force, _ := cmd.Flags().GetBool("force")
	step, _ := cmd.Flags().GetInt("step")
	path, _ := cmd.Flags().GetString("path")
	pretend, _ := cmd.Flags().GetBool("pretend")
	isolated, _ := cmd.Flags().GetBool("isolated")
	databaseConn, _ := cmd.Flags().GetString("database")

	// Handle combined commands (e.g., "migrate seed" as args)
	if len(args) > 0 && args[0] == "seed" {
		seed = true
	}

	// Print banner
	printMigrationBanner("Running Migrations")

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production environment.")
		printWarning("Use --force to run migrations in production.")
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

	// Validate migration path
	if _, err := os.Stat(migrationPath); os.IsNotExist(err) {
		printError(fmt.Sprintf("Migration path does not exist: %s", migrationPath))
		return fmt.Errorf("migration path not found: %s", migrationPath)
	}

	// Create migration manager
	var db *database.Database
	var gormDB *gorm.DB

	if databaseConn != "" {
		// Support multiple database connections
		var err error
		gormDB, err = app.GetDatabaseConnection(databaseConn)
		if err != nil {
			printError(fmt.Sprintf("Failed to get database connection '%s': %v", databaseConn, err))
			return err
		}
		printInfo(fmt.Sprintf("Using database connection: %s", databaseConn))
	} else {
		db = app.GetDatabase()
	}

	var migrationManager *database.MigrationManager
	if gormDB != nil {
		migrationManager = database.NewMigrationManagerWithConnection(gormDB, migrationPath)
	} else {
		migrationManager = database.NewMigrationManager(db, migrationPath)
	}
	if isolated {
		migrationManager.SetIsolated(true)
	}

	// Get pending migrations
	pending, err := migrationManager.GetPendingMigrations()
	if err != nil {
		printError(fmt.Sprintf("Failed to get pending migrations: %v", err))
		return err
	}

	if len(pending) == 0 {
		printInfo("Nothing to migrate.")
		if seed {
			fmt.Println()
			printInfo("Running database seeders...")
			if err := runSeeders(app, verbose); err != nil {
				printError(fmt.Sprintf("Seeding failed: %v", err))
				return err
			}
			printSuccess("Database seeded successfully")
		}
		return nil
	}

	// Apply step limit if specified
	if step > 0 && len(pending) > step {
		pending = pending[:step]
		printInfo(fmt.Sprintf("Limiting to %d migrations", step))
	}

	// Display migration information
	printInfo(fmt.Sprintf("Found %d pending migration(s)", len(pending)))

	if verbose {
		fmt.Println()
		for i, migration := range pending {
			fmt.Printf("  %d. %s\n", i+1, colorBold(migration.Name))
		}
		fmt.Println()
	}

	// Show SQL queries if pretend mode or verbose mode
	if pretend || verbose {
		if pretend {
			printInfo("Pretend mode - showing SQL queries without executing:")
		} else {
			printInfo("SQL queries to be executed:")
		}
		fmt.Println()
		for i, migration := range pending {
			fmt.Printf("%s %d. %s %s\n",
				colorInfo("==="), i+1, colorBold(migration.Name), colorInfo("==="))
			fmt.Printf("%s\n\n", migration.UpSQL)
		}
		if pretend {
			return nil
		}
		fmt.Println()
	}

	// Confirm in production
	if isProduction() && !force {
		printWarning("You are about to run migrations in production.")
		if !confirmAction("Do you want to continue?") {
			printInfo("Migration cancelled.")
			return nil
		}
	}

	// Run migrations with progress
	printInfo("Running migrations...")
	fmt.Println()

	if err := migrationManager.RunMigrationsWithProgress(pending, func(migration *database.MigrationFile, index, total int) {
		fmt.Printf("  %s Migrating: %s\n",
			colorInfo(fmt.Sprintf("[%d/%d]", index+1, total)),
			colorBold(migration.Name))

		// Show SQL in verbose mode during execution
		if verbose && !pretend {
			fmt.Printf("    %s\n", colorInfo("SQL:"))
			lines := strings.Split(migration.UpSQL, "\n")
			for _, line := range lines {
				if strings.TrimSpace(line) != "" {
					fmt.Printf("    %s\n", line)
				}
			}
			fmt.Println()
		}
	}); err != nil {
		printError(fmt.Sprintf("Migration failed: %v", err))
		printError("Migration stopped due to error. Please fix the issue and try again.")
		return err
	}

	fmt.Println()
	printSuccess(fmt.Sprintf("Migrated %d migration(s) successfully", len(pending)))

	// Run seeders if requested
	if seed {
		fmt.Println()
		printInfo("Running database seeders...")

		if err := runSeeders(app, verbose); err != nil {
			printError(fmt.Sprintf("Seeding failed: %v", err))
			return err
		}

		printSuccess("Database seeded successfully")
	}

	// Show execution time
	duration := time.Since(startTime)
	printInfo(fmt.Sprintf("Completed in %v", duration))

	return nil
}

func runMigrateRollback(cmd *cobra.Command, args []string) error {
	startTime := time.Now()
	verbose := getVerbose(cmd)
	steps, _ := cmd.Flags().GetInt("step")
	force, _ := cmd.Flags().GetBool("force")
	path, _ := cmd.Flags().GetString("path")
	pretend, _ := cmd.Flags().GetBool("pretend")
	databaseConn, _ := cmd.Flags().GetString("database")

	// Print banner
	printMigrationBanner("Rolling Back Migrations")

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production environment.")
		printWarning("Use --force to rollback migrations in production.")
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

	// Create migration manager
	db := app.GetDatabase()
	if databaseConn != "" {
		printInfo(fmt.Sprintf("Using database connection: %s", databaseConn))
	}

	migrationManager := database.NewMigrationManager(db, migrationPath)

	// Get migrations to rollback
	migrations, err := migrationManager.GetMigrationsToRollback(steps)
	if err != nil {
		printError(fmt.Sprintf("Failed to get migrations to rollback: %v", err))
		return err
	}

	if len(migrations) == 0 {
		printInfo("Nothing to rollback.")
		return nil
	}

	// Display rollback information
	printInfo(fmt.Sprintf("Found %d migration(s) to rollback", len(migrations)))

	if verbose {
		fmt.Println()
		for i, migration := range migrations {
			fmt.Printf("  %d. %s (Batch: %d)\n", i+1, colorBold(migration.Migration), migration.Batch)
		}
		fmt.Println()
	}

	// Show SQL queries if pretend mode
	if pretend {
		printInfo("Pretend mode - showing SQL queries without executing:")
		fmt.Println()
		for i, migration := range migrations {
			fmt.Printf("%s %d. %s %s\n",
				colorInfo("==="), i+1, colorBold(migration.Migration), colorInfo("==="))

			// Get migration file to show down SQL
			migrationFile, err := migrationManager.GetMigrationFileByName(migration.Migration)
			if err != nil {
				printError(fmt.Sprintf("Failed to get migration file: %v", err))
				continue
			}
			fmt.Printf("%s\n\n", migrationFile.DownSQL)
		}
		return nil
	}

	// Confirm in production
	if isProduction() && !force {
		printWarning("You are about to rollback migrations in production.")
		if !confirmAction("Do you want to continue?") {
			printInfo("Rollback cancelled.")
			return nil
		}
	}

	// Run rollback with progress
	printInfo("Rolling back migrations...")
	fmt.Println()

	if err := migrationManager.RollbackMigrationsWithProgress(migrations, func(migration *database.Migration, index, total int) {
		fmt.Printf("  %s Rolling back: %s\n",
			colorInfo(fmt.Sprintf("[%d/%d]", index+1, total)),
			colorBold(migration.Migration))
	}); err != nil {
		printError(fmt.Sprintf("Rollback failed: %v", err))
		return err
	}

	fmt.Println()
	printSuccess(fmt.Sprintf("Rolled back %d migration(s) successfully", len(migrations)))

	// Show execution time
	duration := time.Since(startTime)
	printInfo(fmt.Sprintf("Completed in %v", duration))

	return nil
}

func runMigrateStatus(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	path, _ := cmd.Flags().GetString("path")
	pendingOnly, _ := cmd.Flags().GetBool("pending")
	jsonOutput, _ := cmd.Flags().GetBool("json")
	databaseConn, _ := cmd.Flags().GetString("database")

	// Print banner
	if !jsonOutput {
		printMigrationBanner("Migration Status")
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
	if databaseConn != "" && !jsonOutput {
		printInfo(fmt.Sprintf("Using database connection: %s", databaseConn))
	}

	migrationManager := database.NewMigrationManager(db, migrationPath)

	// Get migration status
	status, err := migrationManager.GetMigrationStatus()
	if err != nil {
		printError(fmt.Sprintf("Failed to get migration status: %v", err))
		return err
	}

	if len(status) == 0 {
		if !jsonOutput {
			printInfo("No migrations found.")
		}
		return nil
	}

	// Filter pending if requested
	if pendingOnly {
		var pendingStatus []*database.MigrationStatus
		for _, s := range status {
			if s.Status == "Pending" {
				pendingStatus = append(pendingStatus, s)
			}
		}
		status = pendingStatus
	}

	// Output as JSON if requested
	if jsonOutput {
		return outputJSON(status)
	}

	// Display status table
	printMigrationStatusTable(status, verbose)

	return nil
}

func runMigrateFresh(cmd *cobra.Command, args []string) error {
	startTime := time.Now()
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")
	force, _ := cmd.Flags().GetBool("force")
	path, _ := cmd.Flags().GetString("path")
	dropViews, _ := cmd.Flags().GetBool("drop-views")
	dropTypes, _ := cmd.Flags().GetBool("drop-types")
	databaseConn, _ := cmd.Flags().GetString("database")

	// Handle combined commands (e.g., "migrate fresh seed" as args)
	if len(args) > 0 && args[0] == "seed" {
		seed = true
	}

	// Print banner
	printMigrationBanner("Fresh Migration")

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production environment.")
		printWarning("Use --force to run fresh migrations in production.")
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

	// Create migration manager
	db := app.GetDatabase()
	if databaseConn != "" {
		printInfo(fmt.Sprintf("Using database connection: %s", databaseConn))
	}

	migrationManager := database.NewMigrationManager(db, migrationPath)

	// Confirm action
	if !force {
		printWarning("This will drop all tables and re-run all migrations.")
		if !confirmAction("Are you sure you want to continue?") {
			printInfo("Fresh migration cancelled.")
			return nil
		}
	}

	// Wipe database first
	printInfo("Dropping all tables...")
	if err := migrationManager.WipeDatabase(dropViews, dropTypes); err != nil {
		printError(fmt.Sprintf("Failed to wipe database: %v", err))
		return err
	}

	// Get all migrations
	pending, err := migrationManager.GetPendingMigrations()
	if err != nil {
		printError(fmt.Sprintf("Failed to get migrations: %v", err))
		return err
	}

	if len(pending) == 0 {
		printInfo("No migrations to run.")
		return nil
	}

	// Run migrations with progress
	printInfo("Running all migrations...")
	fmt.Println()

	if err := migrationManager.RunMigrationsWithProgress(pending, func(migration *database.MigrationFile, index, total int) {
		fmt.Printf("  %s Migrating: %s\n",
			colorInfo(fmt.Sprintf("[%d/%d]", index+1, total)),
			colorBold(migration.Name))
	}); err != nil {
		printError(fmt.Sprintf("Migration failed: %v", err))
		printError("Fresh migration stopped due to error. Please fix the issue and try again.")
		return err
	}

	fmt.Println()
	printSuccess(fmt.Sprintf("Fresh migration completed - ran %d migrations", len(pending)))

	// Run seeders if requested
	if seed {
		fmt.Println()
		printInfo("Running database seeders...")

		if err := runSeeders(app, verbose); err != nil {
			printError(fmt.Sprintf("Seeding failed: %v", err))
			return err
		}

		printSuccess("Database seeded successfully")
	}

	// Show execution time
	duration := time.Since(startTime)
	printInfo(fmt.Sprintf("Completed in %v", duration))

	return nil
}

func runMigrateRefresh(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")
	force, _ := cmd.Flags().GetBool("force")
	step, _ := cmd.Flags().GetInt("step")
	path, _ := cmd.Flags().GetString("path")

	// Handle combined commands (e.g., "migrate refresh seed" as args)
	if len(args) > 0 && args[0] == "seed" {
		seed = true
	}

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

		if err := runSeeders(app, verbose); err != nil {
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
func runSeeders(app *framework.Application, verbose ...bool) error {
	printInfo("Running database seeders...")

	db := app.GetDatabase()
	if db == nil {
		printError("Database not available")
		return fmt.Errorf("database not available")
	}

	// Determine if verbose mode is enabled
	isVerbose := len(verbose) > 0 && verbose[0]

	if isVerbose {
		printInfo("Verbose seeding mode enabled")
	}

	// Create and run the main database seeder
	databaseSeeder := seeders.NewDatabaseSeeder(db)
	if err := databaseSeeder.Run(); err != nil {
		printError(fmt.Sprintf("Database seeding failed: %v", err))
		printError("Seeding stopped due to error. Please fix the issue and try again.")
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

// Helper functions
func printMigrationBanner(title string) {
	fmt.Printf("\n%s\n", colorBold(title))
	fmt.Printf("%s\n\n", strings.Repeat("=", len(title)))
}

func confirmAction(message string) bool {
	fmt.Printf("%s (y/N): ", colorWarning(message))
	var response string
	fmt.Scanln(&response)
	return strings.ToLower(response) == "y" || strings.ToLower(response) == "yes"
}

func printMigrationStatusTable(status []*database.MigrationStatus, verbose bool) {
	if len(status) == 0 {
		printInfo("No migrations found.")
		return
	}

	// Calculate column widths
	maxNameWidth := 20
	maxTimestampWidth := 15

	for _, s := range status {
		if len(s.Name) > maxNameWidth {
			maxNameWidth = len(s.Name)
		}
		if len(s.Timestamp) > maxTimestampWidth {
			maxTimestampWidth = len(s.Timestamp)
		}
	}

	// Print header
	fmt.Printf("%-*s %-*s %-10s", maxNameWidth, "Migration", maxTimestampWidth, "Timestamp", "Status")
	if verbose {
		fmt.Printf(" %-5s %-20s", "Batch", "Executed At")
	}
	fmt.Println()

	// Print separator
	fmt.Printf("%s %s %s",
		strings.Repeat("-", maxNameWidth),
		strings.Repeat("-", maxTimestampWidth),
		strings.Repeat("-", 10))
	if verbose {
		fmt.Printf(" %s %s", strings.Repeat("-", 5), strings.Repeat("-", 20))
	}
	fmt.Println()

	// Print rows
	for _, s := range status {
		statusColor := colorSuccess
		if s.Status == "Pending" {
			statusColor = colorWarning
		}

		fmt.Printf("%-*s %-*s %-10s",
			maxNameWidth, s.Name,
			maxTimestampWidth, s.Timestamp,
			statusColor(s.Status))

		if verbose {
			batchStr := ""
			executedStr := ""
			if s.Status == "Executed" {
				batchStr = fmt.Sprintf("%d", s.Batch)
				executedStr = s.ExecutedAt.Format("2006-01-02 15:04:05")
			}
			fmt.Printf(" %-5s %-20s", batchStr, executedStr)
		}
		fmt.Println()
	}

	// Print summary
	var executed, pending int
	for _, s := range status {
		if s.Status == "Executed" {
			executed++
		} else {
			pending++
		}
	}

	fmt.Printf("\n%s: %d, %s: %d\n",
		colorSuccess("Executed"), executed,
		colorWarning("Pending"), pending)
}

func outputJSON(data interface{}) error {
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal JSON: %w", err)
	}
	fmt.Println(string(jsonData))
	return nil
}

func runMigrateWipe(cmd *cobra.Command, args []string) error {
	force, _ := cmd.Flags().GetBool("force")
	dropViews, _ := cmd.Flags().GetBool("drop-views")
	dropTypes, _ := cmd.Flags().GetBool("drop-types")
	databaseConn, _ := cmd.Flags().GetString("database")

	// Print banner
	printMigrationBanner("Wiping Database")

	// Check environment and force flag
	if !force && isProduction() {
		printError("Application is in production environment.")
		printWarning("Use --force to wipe database in production.")
		return fmt.Errorf("wipe cancelled - use --force to proceed in production")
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
	if databaseConn != "" {
		printInfo(fmt.Sprintf("Using database connection: %s", databaseConn))
	}

	migrationManager := database.NewMigrationManager(db, "")

	// Confirm action
	if !force {
		printWarning("This will drop all tables, views, and types from the database.")
		if !confirmAction("Are you sure you want to continue?") {
			printInfo("Wipe cancelled.")
			return nil
		}
	}

	// Wipe database
	printInfo("Wiping database...")

	if err := migrationManager.WipeDatabase(dropViews, dropTypes); err != nil {
		printError(fmt.Sprintf("Failed to wipe database: %v", err))
		return err
	}

	printSuccess("Database wiped successfully")
	return nil
}
