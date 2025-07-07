package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
)

// downCmd represents the down command
var downCmd = &cobra.Command{
	Use:   "down",
	Short: "Put the application into maintenance mode",
	Long:  `Put the application into maintenance mode to prevent users from accessing it during updates or maintenance.`,
	RunE:  runDown,
}

// upCmd represents the up command
var upCmd = &cobra.Command{
	Use:   "up",
	Short: "Bring the application out of maintenance mode",
	Long:  `Bring the application out of maintenance mode to allow users to access it again.`,
	RunE:  runUp,
}

func init() {
	rootCmd.AddCommand(downCmd)
	rootCmd.AddCommand(upCmd)

	// Add flags for down command
	downCmd.Flags().StringP("message", "m", "", "Custom maintenance message")
	downCmd.Flags().StringP("redirect", "r", "", "Redirect all requests to this URL")
	downCmd.Flags().StringP("render", "", "", "Custom view to render during maintenance")
	downCmd.Flags().StringP("secret", "s", "", "Secret phrase to bypass maintenance mode")
	downCmd.Flags().IntP("status", "", 503, "HTTP status code to return")
	downCmd.Flags().StringP("refresh", "", "", "Refresh interval in seconds")
	downCmd.Flags().BoolP("force", "f", false, "Force maintenance mode even if already enabled")
}

func runDown(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	message, _ := cmd.Flags().GetString("message")
	redirect, _ := cmd.Flags().GetString("redirect")
	render, _ := cmd.Flags().GetString("render")
	secret, _ := cmd.Flags().GetString("secret")
	status, _ := cmd.Flags().GetInt("status")
	refresh, _ := cmd.Flags().GetString("refresh")

	if verbose {
		printInfo("Putting application into maintenance mode...")
	}

	// Check if maintenance file already exists
	maintenanceFile := getMaintenanceFilePath()
	if _, err := os.Stat(maintenanceFile); err == nil && !force {
		printWarning("Application is already in maintenance mode")
		printInfo("Use --force to override existing maintenance mode")
		return nil
	}

	// Create maintenance configuration
	maintenanceConfig := map[string]interface{}{
		"time":    time.Now().Unix(),
		"message": message,
		"status":  status,
	}

	if redirect != "" {
		maintenanceConfig["redirect"] = redirect
	}

	if render != "" {
		maintenanceConfig["render"] = render
	}

	if secret != "" {
		maintenanceConfig["secret"] = secret
	}

	if refresh != "" {
		maintenanceConfig["refresh"] = refresh
	}

	// Write maintenance file
	if err := writeMaintenanceFile(maintenanceFile, maintenanceConfig); err != nil {
		printError(fmt.Sprintf("Failed to create maintenance file: %v", err))
		return err
	}

	printSuccess("Application is now in maintenance mode")

	if secret != "" {
		printInfo(fmt.Sprintf("Secret bypass phrase: %s", secret))
		printInfo("Add ?secret=" + secret + " to any URL to bypass maintenance mode")
	}

	if verbose {
		printInfo(fmt.Sprintf("Maintenance file created: %s", maintenanceFile))
		if message != "" {
			printInfo(fmt.Sprintf("Custom message: %s", message))
		}
		if redirect != "" {
			printInfo(fmt.Sprintf("Redirect URL: %s", redirect))
		}
		if render != "" {
			printInfo(fmt.Sprintf("Custom view: %s", render))
		}
		printInfo(fmt.Sprintf("Status code: %d", status))
	}

	return nil
}

func runUp(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Bringing application out of maintenance mode...")
	}

	// Check if maintenance file exists
	maintenanceFile := getMaintenanceFilePath()
	if _, err := os.Stat(maintenanceFile); os.IsNotExist(err) {
		printWarning("Application is not in maintenance mode")
		return nil
	}

	// Remove maintenance file
	if err := os.Remove(maintenanceFile); err != nil {
		printError(fmt.Sprintf("Failed to remove maintenance file: %v", err))
		return err
	}

	printSuccess("Application is now live")

	if verbose {
		printInfo(fmt.Sprintf("Maintenance file removed: %s", maintenanceFile))
	}

	return nil
}

func getMaintenanceFilePath() string {
	// Get the storage path for maintenance file
	// In Laravel, this is typically storage/framework/maintenance.php
	return filepath.Join("storage", "framework", "maintenance.json")
}

func writeMaintenanceFile(filePath string, config map[string]interface{}) error {
	// Ensure directory exists
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Create JSON content
	content := fmt.Sprintf(`{
	"time": %d,
	"message": "%s",
	"status": %d`,
		config["time"],
		config["message"],
		config["status"])

	if redirect, ok := config["redirect"].(string); ok && redirect != "" {
		content += fmt.Sprintf(`,
	"redirect": "%s"`, redirect)
	}

	if render, ok := config["render"].(string); ok && render != "" {
		content += fmt.Sprintf(`,
	"render": "%s"`, render)
	}

	if secret, ok := config["secret"].(string); ok && secret != "" {
		content += fmt.Sprintf(`,
	"secret": "%s"`, secret)
	}

	if refresh, ok := config["refresh"].(string); ok && refresh != "" {
		content += fmt.Sprintf(`,
	"refresh": "%s"`, refresh)
	}

	content += "\n}"

	// Write to file
	return os.WriteFile(filePath, []byte(content), 0644)
}

// Helper function to check if application is in maintenance mode
func isInMaintenanceMode() bool {
	maintenanceFile := getMaintenanceFilePath()
	_, err := os.Stat(maintenanceFile)
	return err == nil
}

// Helper function to get maintenance configuration
func getMaintenanceConfig() (map[string]interface{}, error) {
	maintenanceFile := getMaintenanceFilePath()
	_, err := os.ReadFile(maintenanceFile)
	if err != nil {
		return nil, err
	}

	// Parse JSON content
	config := make(map[string]interface{})
	// Simple JSON parsing - in a real implementation, you'd use json.Unmarshal
	return config, nil
}
