package cmd

import (
	"fmt"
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
}

var migrateRunCmd = &cobra.Command{
	Use:   "run",
	Short: "Run pending migrations",
	Long:  `Run all pending database migrations.`,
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
	Long:  `Show the status of all migrations.`,
	RunE:  runMigrateStatus,
}

var migrateFreshCmd = &cobra.Command{
	Use:   "fresh",
	Short: "Drop all tables and re-run migrations",
	Long:  `Drop all tables and re-run all migrations from the beginning.`,
	RunE:  runMigrateFresh,
}

func init() {
	migrateCmd.AddCommand(migrateRunCmd)
	migrateCmd.AddCommand(migrateRollbackCmd)
	migrateCmd.AddCommand(migrateStatusCmd)
	migrateCmd.AddCommand(migrateFreshCmd)

	migrateRunCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
	migrateFreshCmd.Flags().BoolP("seed", "s", false, "Run database seeders after migration")
}

func runMigrate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")

	if verbose {
		printInfo("Running database migrations...")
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

	// Create migration manager and run migrations
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, "database/migrations")

	// Get pending migrations
	pending, err := migrationManager.GetPendingMigrations()
	if err != nil {
		printError(fmt.Sprintf("Failed to get pending migrations: %v", err))
		return err
	}

	if len(pending) == 0 {
		printInfo("No pending migrations to run")
		return nil
	}

	if verbose {
		printInfo(fmt.Sprintf("Found %d pending migrations", len(pending)))
		for _, migration := range pending {
			printInfo(fmt.Sprintf("  - %s", migration.Name))
		}
	}

	if err := migrationManager.RunMigrations(); err != nil {
		printError(fmt.Sprintf("Migration failed: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Successfully ran %d migrations", len(pending)))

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

	if verbose {
		printInfo("Rolling back database migrations...")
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

	// Create migration manager and rollback migrations
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, "database/migrations")

	if err := migrationManager.RollbackMigrations(1); err != nil {
		printError(fmt.Sprintf("Rollback failed: %v", err))
		return err
	}

	printSuccess("Successfully rolled back the last batch of migrations")
	return nil
}

func runMigrateStatus(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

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

	// Create migration manager and get status
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, "database/migrations")

	status, err := migrationManager.GetMigrationStatus()
	if err != nil {
		printError(fmt.Sprintf("Failed to get migration status: %v", err))
		return err
	}

	if len(status) == 0 {
		printInfo("No migration files found")
		return nil
	}

	// Display migration status
	fmt.Printf("Migration Status:\n")
	fmt.Printf("%-40s %-15s %-8s %s\n", "Migration", "Status", "Batch", "Executed At")
	fmt.Printf("%s\n", strings.Repeat("-", 80))

	for _, s := range status {
		executedAt := ""
		batch := ""
		if s.Status == "Executed" {
			executedAt = s.ExecutedAt.Format("2006-01-02 15:04:05")
			batch = fmt.Sprintf("%d", s.Batch)
		}
		fmt.Printf("%-40s %-15s %-8s %s\n", s.Name, s.Status, batch, executedAt)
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

	if verbose {
		printInfo("Dropping all tables and running fresh migrations...")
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

	// Create migration manager and run fresh migrations
	db := app.GetDatabase()
	migrationManager := database.NewMigrationManager(db, "database/migrations")

	if err := migrationManager.FreshMigrations(); err != nil {
		printError(fmt.Sprintf("Fresh migration failed: %v", err))
		return err
	}

	printSuccess("Successfully ran fresh migrations")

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
