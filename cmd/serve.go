package cmd

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/app/providers"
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

	// Register all service providers
	app.RegisterProvider(providers.NewAppServiceProvider())
	app.RegisterProvider(providers.NewTemplateServiceProvider()) // Add template service provider for HTML rendering
	app.RegisterProvider(providers.NewRouteServiceProvider())
	app.RegisterProvider(providers.NewFacadeServiceProvider())
	app.RegisterProvider(providers.NewEventServiceProvider())
	app.RegisterProvider(providers.NewObserverServiceProvider())
	app.RegisterProvider(providers.NewStorageServiceProvider())
	app.RegisterProvider(providers.NewFactoryServiceProvider())

	// Register basic health check routes (these will be added to the existing routes)
	app.RegisterRoutes(func(r *router.Router) {
		// Add basic health check route
		r.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "ok"})
		})

		// Add API routes group
		api := r.Group("/api/v1")
		api.GET("/status", func(c *gin.Context) {
			c.JSON(200, gin.H{"status": "running"})
		})

		// Add debug routes for testing
		r.GET("/debug/text", func(c *gin.Context) {
			c.String(200, "Hello World - Text Response")
		})

		r.GET("/debug/html", func(c *gin.Context) {
			c.Data(200, "text/html", []byte("<h1>Hello World - HTML Response</h1>"))
		})

		r.GET("/debug/template", func(c *gin.Context) {
			c.HTML(200, "welcome", gin.H{
				"title": "Debug Template Test",
			})
		})

		// Add a welcome route
		r.GET("/", func(c *gin.Context) {
			c.HTML(200, "welcome", gin.H{
				"title": "Welcome to GoLaravel",
			})
		})
	})

	// Boot application (this will register and boot all providers)
	if err := app.Boot(); err != nil {
		printError(fmt.Sprintf("Failed to boot application: %v", err))
		return err
	}

	printSuccess("Application booted successfully")
	printInfo(fmt.Sprintf("Server starting on %s", app.GetConfig().GetAppAddr()))

	// Run application
	return app.Run()
}
