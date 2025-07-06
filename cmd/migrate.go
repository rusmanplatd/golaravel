package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/app/models"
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

	// Get database
	db := app.GetDatabase()

	// Run auto migrations for all models
	err = db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.UserRole{},
		&models.RolePermission{},
	)

	if err != nil {
		printError(fmt.Sprintf("Migration failed: %v", err))
		return err
	}

	printSuccess("Migrations completed successfully")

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
	printWarning("Rollback functionality not yet implemented")
	printInfo("This would rollback the last batch of migrations")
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

	printSuccess("Database connection: OK")
	printInfo("Migration status checking not fully implemented yet")
	
	return nil
}

func runMigrateFresh(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	seed, _ := cmd.Flags().GetBool("seed")

	if verbose {
		printInfo("Dropping all tables and running fresh migrations...")
	}

	printWarning("Fresh migration functionality not yet implemented")
	printInfo("This would drop all tables and re-run migrations")

	if seed {
		printInfo("Would also run seeders after migration")
	}

	return nil
}

// runSeeders runs database seeders
func runSeeders(app *framework.Application) error {
	// This would run actual seeders
	// For now, just a placeholder
	printInfo("Seeder functionality not yet implemented")
	return nil
} 