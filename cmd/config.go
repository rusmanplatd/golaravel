package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Configuration management commands",
	Long:  `Commands for managing application configuration.`,
}

var configShowCmd = &cobra.Command{
	Use:   "show [key]",
	Short: "Show configuration values",
	Long:  `Show configuration values. Optionally specify a key to show specific config.`,
	RunE:  runConfigShow,
}

var configCacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Cache configuration for better performance",
	Long:  `Cache configuration to improve application performance.`,
	RunE:  runConfigCache,
}

var configClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear configuration cache",
	Long:  `Clear the configuration cache.`,
	RunE:  runConfigClear,
}

func init() {
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configCacheCmd)
	configCmd.AddCommand(configClearCmd)
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Loading configuration...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	config := app.GetConfig()

	if len(args) == 0 {
		// Show basic configuration
		fmt.Printf("App Name: %s\n", config.App.Name)
		fmt.Printf("Environment: %s\n", config.App.Env)
		fmt.Printf("Debug: %v\n", config.App.Debug)
		fmt.Printf("URL: %s\n", config.App.URL)
		fmt.Printf("Port: %s\n", config.App.Port)
	} else {
		// Show specific configuration key
		key := args[0]
		switch key {
		case "app":
			fmt.Printf("App Config: %+v\n", config.App)
		case "database":
			fmt.Printf("Database Config: %+v\n", config.Database)
		case "cache":
			fmt.Printf("Cache Config: %+v\n", config.Cache)
		case "mail":
			fmt.Printf("Mail Config: %+v\n", config.Mail)
		case "jwt":
			fmt.Printf("JWT Config: %+v\n", config.JWT)
		case "log":
			fmt.Printf("Log Config: %+v\n", config.Log)
		default:
			printError(fmt.Sprintf("Unknown config key: %s", key))
		}
	}

	return nil
}

func runConfigCache(cmd *cobra.Command, args []string) error {
	printInfo("Configuration caching not yet implemented")
	printInfo("This would cache configuration for better performance")
	return nil
}

func runConfigClear(cmd *cobra.Command, args []string) error {
	printInfo("Configuration cache clearing not yet implemented")
	printInfo("This would clear the configuration cache")
	return nil
}
