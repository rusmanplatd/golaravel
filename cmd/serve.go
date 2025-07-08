package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"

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

// killProcessOnPort kills any process using the specified port
func killProcessOnPort(port string) error {
	// Use lsof to find processes using the port
	cmd := exec.Command("lsof", "-t", "-i:"+port)
	output, err := cmd.Output()
	if err != nil {
		// If lsof fails or no processes found, that's okay
		// This could happen if lsof is not installed or no processes are using the port
		return nil
	}

	pids := strings.TrimSpace(string(output))
	if pids == "" {
		return nil
	}

	// Split PIDs by newline and kill each process
	pidList := strings.Split(pids, "\n")
	killedCount := 0

	for _, pidStr := range pidList {
		pidStr = strings.TrimSpace(pidStr)
		if pidStr == "" {
			continue
		}

		pid, err := strconv.Atoi(pidStr)
		if err != nil {
			continue
		}

		// Get process info for better logging
		processInfo := getProcessInfo(pid)

		// Find the process
		process, err := os.FindProcess(pid)
		if err != nil {
			continue
		}

		// Try graceful termination first (SIGTERM)
		if err := process.Signal(os.Interrupt); err != nil {
			// If graceful termination fails, force kill (SIGKILL)
			if err := process.Kill(); err != nil {
				// Last resort: use kill command directly
				exec.Command("kill", "-KILL", pidStr).Run()
			}
		}

		killedCount++
		if processInfo != "" {
			printInfo(fmt.Sprintf("Killed process %d (%s) using port %s", pid, processInfo, port))
		} else {
			printInfo(fmt.Sprintf("Killed process %d using port %s", pid, port))
		}
	}

	if killedCount > 0 {
		printSuccess(fmt.Sprintf("Successfully freed port %s by killing %d process(es)", port, killedCount))
	}

	return nil
}

// getProcessInfo returns basic information about a process
func getProcessInfo(pid int) string {
	// Try to get process command line
	cmd := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "comm=")
	if output, err := cmd.Output(); err == nil {
		return strings.TrimSpace(string(output))
	}
	return ""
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

	// Get the port that will be used
	serverPort := app.GetConfig().App.Port

	// Kill any existing processes using this port
	if verbose {
		printInfo(fmt.Sprintf("Checking for processes using port %s...", serverPort))
	}

	if err := killProcessOnPort(serverPort); err != nil {
		printWarning(fmt.Sprintf("Failed to kill processes on port %s: %v", serverPort, err))
	}

	// Register all service providers
	app.RegisterProvider(providers.NewAppServiceProvider())
	app.RegisterProvider(providers.NewTemplateServiceProvider()) // Add template service provider for HTML rendering
	app.RegisterProvider(providers.NewWebServiceProvider())      // Add web service provider for web routes
	app.RegisterProvider(providers.NewRouteServiceProvider())
	app.RegisterProvider(providers.NewFacadeServiceProvider())
	app.RegisterProvider(providers.NewEventServiceProvider())
	app.RegisterProvider(providers.NewObserverServiceProvider())
	app.RegisterProvider(providers.NewStorageServiceProvider())
	app.RegisterProvider(providers.NewFactoryServiceProvider())

	// Register basic debug routes for testing (these will be added to the existing routes)
	app.RegisterRoutes(func(r *router.Router) {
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
