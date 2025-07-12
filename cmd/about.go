package cmd

import (
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

// aboutCmd represents the about command
var aboutCmd = &cobra.Command{
	Use:   "about",
	Short: "Display basic information about your application",
	Long:  `Display basic information about your application including environment, version, and configuration.`,
	RunE:  runAbout,
}

func init() {
	rootCmd.AddCommand(aboutCmd)

	// Add flags for about command
	aboutCmd.Flags().StringP("only", "o", "", "Only show information for a specific section")
	aboutCmd.Flags().BoolP("json", "j", false, "Output information as JSON")
}

func runAbout(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	only, _ := cmd.Flags().GetString("only")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Gathering application information...")
	}

	// Gather application information
	appInfo := gatherApplicationInfo()

	if jsonOutput {
		return displayAsJSON(appInfo, only)
	}

	return displayAsTable(appInfo, only)
}

func gatherApplicationInfo() map[string]map[string]interface{} {
	info := make(map[string]map[string]interface{})

	// Environment information
	info["Environment"] = map[string]interface{}{
		"Application Name": getEnvOrDefault("APP_NAME", "GoLaravel"),
		"Environment":      getEnvOrDefault("APP_ENV", "local"),
		"Debug":            getEnvOrDefault("APP_DEBUG", "true"),
		"URL":              getEnvOrDefault("APP_URL", "http://localhost:8080"),
		"Timezone":         getEnvOrDefault("APP_TIMEZONE", "UTC"),
		"Locale":           getEnvOrDefault("APP_LOCALE", "en"),
	}

	// Cache information
	info["Cache"] = map[string]interface{}{
		"Default": getEnvOrDefault("CACHE_DRIVER", "file"),
		"Stores":  []string{"file", "redis", "memcached", "database"},
		"Prefix":  getEnvOrDefault("CACHE_PREFIX", "golaravel_cache"),
		"Config":  checkCacheConfig(),
		"Route":   checkRouteCache(),
		"View":    checkViewCache(),
		"Event":   checkEventCache(),
	}

	// Database information
	info["Database"] = map[string]interface{}{
		"Default":    getEnvOrDefault("DB_CONNECTION", "postgres"),
		"Host":       getEnvOrDefault("DB_HOST", "localhost"),
		"Port":       getEnvOrDefault("DB_PORT", "5432"),
		"Database":   getEnvOrDefault("DB_DATABASE", "golaravel"),
		"Username":   getEnvOrDefault("DB_USERNAME", "postgres"),
		"Connected":  checkDatabaseConnection(),
		"Migrations": checkMigrationStatus(),
	}

	// Queue information
	info["Queue"] = map[string]interface{}{
		"Default":     getEnvOrDefault("QUEUE_CONNECTION", "sync"),
		"Connections": []string{"sync", "redis", "database"},
		"Failed Jobs": checkFailedJobs(),
		"Workers":     checkQueueWorkers(),
	}

	// Mail information
	info["Mail"] = map[string]interface{}{
		"Default":      getEnvOrDefault("MAIL_MAILER", "smtp"),
		"Host":         getEnvOrDefault("MAIL_HOST", "localhost"),
		"Port":         getEnvOrDefault("MAIL_PORT", "587"),
		"Username":     getEnvOrDefault("MAIL_USERNAME", ""),
		"From Name":    getEnvOrDefault("MAIL_FROM_NAME", "GoLaravel"),
		"From Address": getEnvOrDefault("MAIL_FROM_ADDRESS", "hello@example.com"),
	}

	// Broadcasting information
	info["Broadcasting"] = map[string]interface{}{
		"Default":     getEnvOrDefault("BROADCAST_DRIVER", "log"),
		"Connections": []string{"log", "redis", "pusher"},
		"WebSocket":   checkWebSocketStatus(),
	}

	// Session information
	info["Session"] = map[string]interface{}{
		"Driver":   getEnvOrDefault("SESSION_DRIVER", "file"),
		"Lifetime": getEnvOrDefault("SESSION_LIFETIME", "120"),
		"Path":     getEnvOrDefault("SESSION_PATH", "/"),
		"Domain":   getEnvOrDefault("SESSION_DOMAIN", ""),
		"Secure":   getEnvOrDefault("SESSION_SECURE_COOKIE", "false"),
	}

	// System information
	info["System"] = map[string]interface{}{
		"Go Version":   runtime.Version(),
		"OS":           runtime.GOOS,
		"Architecture": runtime.GOARCH,
		"CPUs":         runtime.NumCPU(),
		"GoLaravel":    "1.0.0", // Framework version
		"Maintenance":  checkMaintenanceMode(),
	}

	return info
}

func displayAsJSON(info map[string]map[string]interface{}, only string) error {
	// TODO: In a real implementation, this would use json.Marshal
	fmt.Println("{")

	sections := getSectionsToDisplay(info, only)
	for i, section := range sections {
		fmt.Printf("  \"%s\": {", section)

		sectionData := info[section]
		keys := make([]string, 0, len(sectionData))
		for k := range sectionData {
			keys = append(keys, k)
		}

		for j, key := range keys {
			fmt.Printf("\n    \"%s\": \"%v\"", key, sectionData[key])
			if j < len(keys)-1 {
				fmt.Print(",")
			}
		}

		fmt.Print("\n  }")
		if i < len(sections)-1 {
			fmt.Print(",")
		}
		fmt.Println()
	}

	fmt.Println("}")
	return nil
}

func displayAsTable(info map[string]map[string]interface{}, only string) error {
	sections := getSectionsToDisplay(info, only)

	for _, section := range sections {
		printSectionHeader(section)

		sectionData := info[section]
		maxKeyLength := getMaxKeyLength(sectionData)

		for key, value := range sectionData {
			padding := strings.Repeat(" ", maxKeyLength-len(key)+2)

			// Format value based on type
			var formattedValue string
			switch v := value.(type) {
			case []string:
				formattedValue = strings.Join(v, ", ")
			case bool:
				if v {
					formattedValue = "\033[32m✓\033[0m" // Green checkmark
				} else {
					formattedValue = "\033[31m✗\033[0m" // Red X
				}
			default:
				formattedValue = fmt.Sprintf("%v", v)
			}

			fmt.Printf("  %s%s%s\n", key, padding, formattedValue)
		}

		fmt.Println()
	}

	return nil
}

func getSectionsToDisplay(info map[string]map[string]interface{}, only string) []string {
	if only != "" {
		// Check if the specified section exists
		for section := range info {
			if strings.EqualFold(section, only) {
				return []string{section}
			}
		}
		printWarning(fmt.Sprintf("Section '%s' not found", only))
		return []string{}
	}

	// Return all sections in a specific order
	return []string{"Environment", "System", "Cache", "Database", "Queue", "Mail", "Broadcasting", "Session"}
}

func printSectionHeader(section string) {
	fmt.Printf("\033[33m%s\033[0m\n", section) // Yellow header
	fmt.Println(strings.Repeat("-", len(section)))
}

func getMaxKeyLength(data map[string]interface{}) int {
	maxLength := 0
	for key := range data {
		if len(key) > maxLength {
			maxLength = len(key)
		}
	}
	return maxLength
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Helper functions to check various statuses
func checkCacheConfig() bool {
	_, err := os.Stat("storage/framework/cache/config.php")
	return err == nil
}

func checkRouteCache() bool {
	_, err := os.Stat("storage/framework/cache/routes.php")
	return err == nil
}

func checkViewCache() bool {
	_, err := os.Stat("storage/framework/views")
	return err == nil
}

func checkEventCache() bool {
	_, err := os.Stat("storage/framework/cache/events.php")
	return err == nil
}

func checkDatabaseConnection() bool {
	// TODO: In a real implementation, this would test the database connection
	return true
}

func checkMigrationStatus() string {
	// TODO: In a real implementation, this would check migration status
	return "Up to date"
}

func checkFailedJobs() int {
	// TODO: In a real implementation, this would count failed jobs
	return 0
}

func checkQueueWorkers() int {
	// TODO: In a real implementation, this would count active workers
	return 0
}

func checkWebSocketStatus() bool {
	// TODO: In a real implementation, this would check WebSocket server status
	return false
}

func checkMaintenanceMode() bool {
	return isInMaintenanceMode()
}
