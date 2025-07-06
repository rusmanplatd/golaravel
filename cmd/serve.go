package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/router"
)

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Start the HTTP server",
	Long:  `Start the HTTP server to serve the application.`,
	RunE:  runServe,
}

func init() {
	serveCmd.Flags().StringP("host", "H", "", "Host to bind the server to")
	serveCmd.Flags().StringP("port", "p", "", "Port to bind the server to")
}

func runServe(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	
	if verbose {
		printInfo("Starting GoLaravel application...")
	}

	// Create application
	app, err := framework.NewApplication()
	if err != nil {
		printError(fmt.Sprintf("Failed to create application: %v", err))
		return err
	}

	// Override host and port if provided
	host, _ := cmd.Flags().GetString("host")
	port, _ := cmd.Flags().GetString("port")
	
	if host != "" || port != "" {
		// Update config with provided values
		config := app.GetConfig()
		if host != "" {
			// Host is part of the address binding
			if verbose {
				printInfo(fmt.Sprintf("Using custom host: %s", host))
			}
		}
		if port != "" {
			config.App.Port = port
			if verbose {
				printInfo(fmt.Sprintf("Using custom port: %s", port))
			}
		}
	}

	// Register routes
	app.RegisterRoutes(registerRoutes)

	// Boot application
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	printSuccess("Application booted successfully")
	printInfo(fmt.Sprintf("Server starting on %s", app.GetConfig().GetAppAddr()))
	
	// Run application
	return app.Run()
}

// registerRoutes registers the application routes
func registerRoutes(router interface{}) {
	// This would be where you register your application routes
	// For now, we'll add some basic routes
	
	// Type assertion to get the actual router
	if r, ok := router.(*router.Router); ok {
		// Add basic health check route
		r.GET("/health", func(c interface{}) {
			// This would be a proper Gin handler
			// For now, just a placeholder
		})
		
		// Add API routes group
		api := r.Group("/api/v1")
		api.GET("/status", func(c interface{}) {
			// Status endpoint
		})
	}
} 