package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/database/seeders"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// seedCmd represents the seed command
var seedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Seed the database with data",
	Long: `Seed the database with data using seeders.

Examples:
  # Seed all seeders
  golaravel seed

  # Seed specific seeder
  golaravel seed --class=UserSeeder

  # Seed with environment-specific data
  golaravel seed --env=production

  # Rollback seeders
  golaravel seed --rollback

  # List available seeders
  golaravel seed --list

  # Force seed (skip confirmation in production)
  golaravel seed --force

  # Verbose output
  golaravel seed --verbose`,
	RunE: runSeed,
}

var (
	seederClass    string
	seederEnv      string
	seederRollback bool
	seederList     bool
	seederForce    bool
	seederVerbose  bool
)

func init() {
	rootCmd.AddCommand(seedCmd)

	// Add flags
	seedCmd.Flags().StringVar(&seederClass, "class", "", "Specific seeder class to run")
	seedCmd.Flags().StringVar(&seederEnv, "env", "", "Environment to seed for (overrides APP_ENV)")
	seedCmd.Flags().BoolVar(&seederRollback, "rollback", false, "Rollback seeders instead of running them")
	seedCmd.Flags().BoolVar(&seederList, "list", false, "List available seeders")
	seedCmd.Flags().BoolVar(&seederForce, "force", false, "Force seed without confirmation")
	seedCmd.Flags().BoolVar(&seederVerbose, "verbose", false, "Verbose output")

	// Add aliases
	seedCmd.Flags().StringVarP(&seederClass, "c", "c", "", "Specific seeder class to run")
	seedCmd.Flags().StringVarP(&seederEnv, "e", "e", "", "Environment to seed for")
	seedCmd.Flags().BoolVarP(&seederRollback, "r", "r", false, "Rollback seeders")
	seedCmd.Flags().BoolVarP(&seederList, "l", "l", false, "List available seeders")
	seedCmd.Flags().BoolVarP(&seederForce, "f", "f", false, "Force seed")
	seedCmd.Flags().BoolVarP(&seederVerbose, "v", "v", false, "Verbose output")
}

func runSeed(cmd *cobra.Command, args []string) error {
	// Create logger
	logLevel := logger.InfoLevel
	if seederVerbose {
		logLevel = logger.DebugLevel
	}

	appLogger, err := logger.NewLogger(&logger.Config{
		Level:       logLevel,
		Environment: "development",
		Channels:    make(map[string]logger.ChannelConfig),
	})
	if err != nil {
		fmt.Printf("Error creating logger: %v\n", err)
		os.Exit(1)
	}

	// Create application (same as migrate command)
	app, err := framework.NewApplication()
	if err != nil {
		fmt.Printf("Error creating application: %v\n", err)
		os.Exit(1)
	}

	// Boot application (same as migrate command)
	if err := app.Boot(); err != nil {
		fmt.Printf("Error booting application: %v\n", err)
		os.Exit(1)
	}

	// Get database from application (same as migrate command)
	db := app.GetDatabase()
	if db == nil {
		fmt.Printf("Error getting database connection from application\n")
		os.Exit(1)
	}

	gormDB := db.Default()
	if gormDB == nil {
		fmt.Printf("Error getting GORM database connection\n")
		os.Exit(1)
	}

	// Handle list command
	if seederList {
		listSeeders(appLogger)
		return nil
	}

	// Set environment if provided
	if seederEnv != "" {
		os.Setenv("APP_ENV", seederEnv)
	}

	// Get current environment
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	// Confirm in production
	if env == "production" && !seederForce {
		fmt.Printf("⚠️  You are about to seed the PRODUCTION database.\n")
		fmt.Printf("This will add data to your production environment.\n")
		fmt.Printf("Are you sure you want to continue? (yes/no): ")

		var confirm string
		fmt.Scanln(&confirm)

		if strings.ToLower(confirm) != "yes" {
			fmt.Println("Seeding cancelled.")
			return nil
		}
	}

	// Handle rollback
	if seederRollback {
		if err := runSeederRollback(gormDB, appLogger); err != nil {
			fmt.Printf("Error rolling back seeders: %v\n", err)
			return err
		}
		return nil
	}

	// Run seeders
	if err := runDatabaseSeeders(gormDB, appLogger); err != nil {
		fmt.Printf("Error running seeders: %v\n", err)
		return err
	}

	fmt.Println("✅ Database seeding completed successfully!")
	return nil
}

func runDatabaseSeeders(gormDB *gorm.DB, appLogger logger.Logger) error {
	// If specific class is provided, run only that seeder
	if seederClass != "" {
		return runSpecificSeeder(gormDB, seederClass, appLogger)
	}

	// Run environment-specific seeders
	envSeeder := seeders.NewEnvironmentSeeder(appLogger)
	return envSeeder.Run(gormDB)
}

func runSpecificSeeder(gormDB *gorm.DB, className string, appLogger logger.Logger) error {
	fmt.Printf("Running seeder: %s\n", className)

	switch className {
	case "UserSeeder":
		seeder := seeders.NewUserSeeder(appLogger)
		return seeder.Run(gormDB)
	case "TenantSeeder":
		seeder := seeders.NewTenantSeeder(appLogger)
		return seeder.Run(gormDB)
	case "RolePermissionSeeder":
		seeder := seeders.NewRolePermissionSeeder(appLogger)
		return seeder.Run(gormDB)
	case "OAuthSeeder":
		seeder := seeders.NewOAuthSeeder(appLogger)
		return seeder.Run(gormDB)
	case "NotificationSeeder":
		seeder := seeders.NewNotificationSeeder(appLogger)
		return seeder.Run(gormDB)
	case "ActivityLogSeeder":
		seeder := seeders.NewActivityLogSeeder(appLogger)
		return seeder.Run(gormDB)
	case "DatabaseSeeder":
		seeder := seeders.NewDatabaseSeeder(nil) // Pass nil for now, will be fixed
		return seeder.Run()
	case "EnvironmentSeeder":
		seeder := seeders.NewEnvironmentSeeder(appLogger)
		return seeder.Run(gormDB)
	case "StagingDataSeeder":
		seeder := seeders.NewStagingDataSeeder(appLogger)
		return seeder.Run(gormDB)
	case "TestDataSeeder":
		seeder := seeders.NewTestDataSeeder(appLogger)
		return seeder.Run(gormDB)
	case "DevelopmentDataSeeder":
		seeder := seeders.NewDevelopmentDataSeeder(appLogger)
		return seeder.Run(gormDB)
	default:
		return fmt.Errorf("unknown seeder class: %s", className)
	}
}

func runSeederRollback(gormDB *gorm.DB, appLogger logger.Logger) error {
	fmt.Println("Rolling back seeders...")

	// If specific class is provided, rollback only that seeder
	if seederClass != "" {
		return rollbackSpecificSeeder(gormDB, seederClass, appLogger)
	}

	// Rollback environment-specific seeders
	envSeeder := seeders.NewEnvironmentSeeder(appLogger)
	return envSeeder.Rollback(gormDB)
}

func rollbackSpecificSeeder(gormDB *gorm.DB, className string, appLogger logger.Logger) error {
	fmt.Printf("Rolling back seeder: %s\n", className)

	switch className {
	case "UserSeeder":
		fmt.Println("Note: UserSeeder rollback not implemented - use database migration rollback instead")
		return nil
	case "TenantSeeder":
		fmt.Println("Note: TenantSeeder rollback not implemented - use database migration rollback instead")
		return nil
	case "RolePermissionSeeder":
		fmt.Println("Note: RolePermissionSeeder rollback not implemented - use database migration rollback instead")
		return nil
	case "EnvironmentSeeder":
		seeder := seeders.NewEnvironmentSeeder(appLogger)
		return seeder.Rollback(gormDB)
	case "StagingDataSeeder":
		seeder := seeders.NewStagingDataSeeder(appLogger)
		return seeder.Rollback(gormDB)
	case "TestDataSeeder":
		seeder := seeders.NewTestDataSeeder(appLogger)
		return seeder.Rollback(gormDB)
	case "DevelopmentDataSeeder":
		seeder := seeders.NewDevelopmentDataSeeder(appLogger)
		return seeder.Rollback(gormDB)
	default:
		return fmt.Errorf("unknown seeder class: %s", className)
	}
}

func listSeeders(appLogger logger.Logger) {
	fmt.Println("Available Seeders:")
	fmt.Println("==================")

	seeders := []struct {
		name        string
		description string
		environment string
	}{
		{"EnvironmentSeeder", "Environment-specific seeder", "all"},
		{"RolePermissionSeeder", "Seeds roles and permissions", "all"},
		{"TenantSeeder", "Seeds tenant data", "development, staging"},
		{"UserSeeder", "Seeds user data", "development, staging"},
		{"DevelopmentDataSeeder", "Seeds development-specific data", "development"},
		{"StagingDataSeeder", "Seeds staging-specific data", "staging"},
		{"TestDataSeeder", "Seeds test data", "testing"},
	}

	for _, seeder := range seeders {
		fmt.Printf("  %-25s %s (env: %s)\n", seeder.name, seeder.description, seeder.environment)
	}

	fmt.Println("\nUsage Examples:")
	fmt.Println("===============")
	fmt.Println("  go run main.go seed                                    # Run all seeders")
	fmt.Println("  go run main.go seed --class=UserSeeder                 # Run specific seeder")
	fmt.Println("  go run main.go seed --env=production                   # Run for specific environment")
	fmt.Println("  go run main.go seed --rollback                         # Rollback all seeders")
	fmt.Println("  go run main.go seed --rollback --class=UserSeeder      # Rollback specific seeder")
	fmt.Println("  go run main.go seed --force                            # Force seed without confirmation")
	fmt.Println("  go run main.go seed --verbose                          # Verbose output")
}
