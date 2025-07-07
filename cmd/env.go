package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// envCmd represents the env command
var envCmd = &cobra.Command{
	Use:   "env",
	Short: "Display the current framework environment",
	Long:  `Display the current framework environment that the application is running in.`,
	RunE:  runEnv,
}

func init() {
	rootCmd.AddCommand(envCmd)
}

func runEnv(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Checking application environment...")
	}

	// Get the current environment
	env := getCurrentEnvironment()

	// Display the environment
	fmt.Printf("Current environment: %s\n", env)

	if verbose {
		printEnvironmentDetails(env)
	}

	return nil
}

func getCurrentEnvironment() string {
	// Check for APP_ENV environment variable first
	if env := os.Getenv("APP_ENV"); env != "" {
		return env
	}

	// Check for common environment indicators
	if os.Getenv("PRODUCTION") == "true" || os.Getenv("PROD") == "true" {
		return "production"
	}

	if os.Getenv("STAGING") == "true" || os.Getenv("STAGE") == "true" {
		return "staging"
	}

	if os.Getenv("TESTING") == "true" || os.Getenv("TEST") == "true" {
		return "testing"
	}

	if os.Getenv("DEVELOPMENT") == "true" || os.Getenv("DEV") == "true" {
		return "development"
	}

	// Default to local
	return "local"
}

func printEnvironmentDetails(env string) {
	fmt.Printf("\nEnvironment Details:\n")
	fmt.Printf("  Environment: %s\n", env)

	// Show debug status
	debug := getEnvOrDefault("APP_DEBUG", "false")
	fmt.Printf("  Debug Mode: %s\n", debug)

	// Show application name
	appName := getEnvOrDefault("APP_NAME", "GoLaravel")
	fmt.Printf("  Application: %s\n", appName)

	// Show application URL
	appURL := getEnvOrDefault("APP_URL", "http://localhost:8080")
	fmt.Printf("  URL: %s\n", appURL)

	// Show timezone
	timezone := getEnvOrDefault("APP_TIMEZONE", "UTC")
	fmt.Printf("  Timezone: %s\n", timezone)

	// Show locale
	locale := getEnvOrDefault("APP_LOCALE", "en")
	fmt.Printf("  Locale: %s\n", locale)

	// Show environment-specific information
	switch env {
	case "production":
		printProductionWarnings()
	case "local", "development":
		printDevelopmentInfo()
	case "testing":
		printTestingInfo()
	case "staging":
		printStagingInfo()
	}
}

func printProductionWarnings() {
	fmt.Printf("\n\033[33mProduction Environment Warnings:\033[0m\n")

	// Check if debug is enabled in production
	if getEnvOrDefault("APP_DEBUG", "false") == "true" {
		fmt.Printf("  \033[31m⚠\033[0m  Debug mode is enabled - this should be disabled in production\n")
	}

	// Check if default app key is being used
	appKey := os.Getenv("APP_KEY")
	if appKey == "" {
		fmt.Printf("  \033[31m⚠\033[0m  Application key is not set - run 'key:generate' command\n")
	}

	// Check if maintenance mode is enabled
	if isInMaintenanceMode() {
		fmt.Printf("  \033[33m⚠\033[0m  Application is in maintenance mode\n")
	}

	// Check for HTTPS
	appURL := getEnvOrDefault("APP_URL", "")
	if appURL != "" && !containsHTTPS(appURL) {
		fmt.Printf("  \033[33m⚠\033[0m  Application URL should use HTTPS in production\n")
	}
}

func printDevelopmentInfo() {
	fmt.Printf("\n\033[32mDevelopment Environment:\033[0m\n")
	fmt.Printf("  \033[32m✓\033[0m  Debug mode is recommended for development\n")
	fmt.Printf("  \033[32m✓\033[0m  Hot reloading and detailed error pages available\n")

	// Check if .env file exists
	if _, err := os.Stat(".env"); err == nil {
		fmt.Printf("  \033[32m✓\033[0m  .env file found\n")
	} else {
		fmt.Printf("  \033[33m⚠\033[0m  .env file not found - copy .env.example to .env\n")
	}
}

func printTestingInfo() {
	fmt.Printf("\n\033[34mTesting Environment:\033[0m\n")
	fmt.Printf("  \033[34m✓\033[0m  Optimized for running tests\n")
	fmt.Printf("  \033[34m✓\033[0m  Database transactions will be rolled back\n")

	// Check test database configuration
	testDB := getEnvOrDefault("DB_DATABASE", "")
	if testDB != "" && !containsTest(testDB) {
		fmt.Printf("  \033[33m⚠\033[0m  Consider using a separate test database\n")
	}
}

func printStagingInfo() {
	fmt.Printf("\n\033[35mStaging Environment:\033[0m\n")
	fmt.Printf("  \033[35m✓\033[0m  Pre-production testing environment\n")
	fmt.Printf("  \033[35m✓\033[0m  Should mirror production configuration\n")

	// Similar checks as production but with warnings instead of errors
	if getEnvOrDefault("APP_DEBUG", "false") == "true" {
		fmt.Printf("  \033[33m⚠\033[0m  Debug mode enabled - consider disabling for staging\n")
	}
}

func containsHTTPS(url string) bool {
	return len(url) >= 5 && url[:5] == "https"
}

func containsTest(dbName string) bool {
	testKeywords := []string{"test", "testing", "_test", "spec"}
	for _, keyword := range testKeywords {
		if contains(dbName, keyword) {
			return true
		}
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) &&
		(s == substr ||
			(len(s) > len(substr) &&
				(s[:len(substr)] == substr ||
					s[len(s)-len(substr):] == substr ||
					containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
