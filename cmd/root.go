package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "golaravel",
	Short: "GoLaravel - A Laravel-inspired Go web framework",
	Long: `GoLaravel is a Go web framework inspired by Laravel's elegant architecture.
It provides familiar patterns for developers coming from PHP/Laravel while 
leveraging Go's performance and type safety.

Complete documentation is available at https://github.com/rusman-plat-d/golaravel`,
	Version: "1.0.0",
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Add global flags
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringP("env", "e", "", "environment file to load")

	// Add commands
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(migrateCmd)
	rootCmd.AddCommand(migrateRollbackCmd)
	rootCmd.AddCommand(migrateStatusCmd)
	rootCmd.AddCommand(migrateFreshCmd)
	rootCmd.AddCommand(migrateRefreshCmd)
	rootCmd.AddCommand(migrateResetCmd)
	rootCmd.AddCommand(migrateInstallCmd)
	rootCmd.AddCommand(makeCmd)
	rootCmd.AddCommand(tinkerCmd)
	rootCmd.AddCommand(routeCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(keyCmd)
	rootCmd.AddCommand(cacheCmd)
	rootCmd.AddCommand(queueCmd)
	rootCmd.AddCommand(dbCmd)
	rootCmd.AddCommand(viewCmd)
	rootCmd.AddCommand(notificationCmd)
	rootCmd.AddCommand(downCmd)
	rootCmd.AddCommand(upCmd)
	rootCmd.AddCommand(optimizeCmd)
	rootCmd.AddCommand(optimizeClearCmd)
	rootCmd.AddCommand(aboutCmd)
	rootCmd.AddCommand(envCmd)
	rootCmd.AddCommand(scheduleCmd)
	rootCmd.AddCommand(vendorCmd)
	rootCmd.AddCommand(eventCmd)
	rootCmd.AddCommand(langCmd)
	rootCmd.AddCommand(packageCmd)
	rootCmd.AddCommand(logsCmd)
	rootCmd.AddCommand(inspireCmd)
	rootCmd.AddCommand(clearCompiledCmd)
	rootCmd.AddCommand(listCmd)
	rootCmd.AddCommand(helpCmd)
}

// getVerbose returns whether verbose mode is enabled
func getVerbose(cmd *cobra.Command) bool {
	verbose, _ := cmd.Flags().GetBool("verbose")
	return verbose
}

// getEnvFile returns the environment file to load
func getEnvFile(cmd *cobra.Command) string {
	envFile, _ := cmd.Flags().GetString("env")
	return envFile
}

// printSuccess prints a success message in green
func printSuccess(message string) {
	fmt.Printf("\033[32m✓\033[0m %s\n", message)
}

// printError prints an error message in red
func printError(message string) {
	fmt.Printf("\033[31m✗\033[0m %s\n", message)
}

// printInfo prints an info message in blue
func printInfo(message string) {
	fmt.Printf("\033[34mℹ\033[0m %s\n", message)
}

// printWarning prints a warning message in yellow
func printWarning(message string) {
	fmt.Printf("\033[33m⚠\033[0m %s\n", message)
}

// checkFileExists checks if a file exists
func checkFileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}
