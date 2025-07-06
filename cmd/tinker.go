package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

var tinkerCmd = &cobra.Command{
	Use:   "tinker",
	Short: "Interact with your application",
	Long:  `Start an interactive shell to interact with your application.`,
	RunE:  runTinker,
}

func runTinker(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Starting GoLaravel tinker...")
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

	printSuccess("GoLaravel tinker started")
	printInfo("Type 'help' for available commands or 'exit' to quit")

	// Start interactive shell
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print(">>> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if err := processTinkerCommand(app, input); err != nil {
			if err.Error() == "exit" {
				break
			}
			printError(fmt.Sprintf("Error: %v", err))
		}
	}

	printInfo("Goodbye!")
	return nil
}

func processTinkerCommand(app *framework.Application, input string) error {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil
	}

	command := parts[0]
	args := parts[1:]

	switch command {
	case "help":
		printTinkerHelp()
	case "exit", "quit":
		return fmt.Errorf("exit")
	case "config":
		return handleConfigCommand(app, args)
	case "db":
		return handleDbCommand(app, args)
	case "stats":
		return handleStatsCommand(app, args)
	case "health":
		return handleHealthCommand(app, args)
	case "container":
		return handleContainerCommand(app, args)
	default:
		return fmt.Errorf("unknown command: %s. Type 'help' for available commands", command)
	}

	return nil
}

func printTinkerHelp() {
	fmt.Println("Available commands:")
	fmt.Println("  help              - Show this help message")
	fmt.Println("  exit, quit        - Exit tinker")
	fmt.Println("  config [key]      - Show configuration (optionally for specific key)")
	fmt.Println("  db ping           - Test database connection")
	fmt.Println("  db stats          - Show database statistics")
	fmt.Println("  stats             - Show application statistics")
	fmt.Println("  health            - Show application health")
	fmt.Println("  container list    - List container bindings")
	fmt.Println("  container get <key> - Get service from container")
}

func handleConfigCommand(app *framework.Application, args []string) error {
	config := app.GetConfig()
	
	if len(args) == 0 {
		// Show basic config info
		fmt.Printf("App Name: %s\n", config.App.Name)
		fmt.Printf("Environment: %s\n", config.App.Env)
		fmt.Printf("Debug: %v\n", config.App.Debug)
		fmt.Printf("URL: %s\n", config.App.URL)
		fmt.Printf("Port: %s\n", config.App.Port)
		return nil
	}

	// Show specific config key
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
		return fmt.Errorf("unknown config key: %s", key)
	}

	return nil
}

func handleDbCommand(app *framework.Application, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("db command requires subcommand (ping, stats)")
	}

	db := app.GetDatabase()
	subcommand := args[0]

	switch subcommand {
	case "ping":
		if err := db.Ping(); err != nil {
			return fmt.Errorf("database ping failed: %w", err)
		}
		printSuccess("Database connection: OK")
	case "stats":
		stats := db.GetStats()
		fmt.Printf("Database Stats: %+v\n", stats)
	default:
		return fmt.Errorf("unknown db subcommand: %s", subcommand)
	}

	return nil
}

func handleStatsCommand(app *framework.Application, args []string) error {
	stats := app.GetStats()
	fmt.Printf("Application Stats:\n")
	for key, value := range stats {
		fmt.Printf("  %s: %+v\n", key, value)
	}
	return nil
}

func handleHealthCommand(app *framework.Application, args []string) error {
	health := app.Health()
	fmt.Printf("Application Health:\n")
	for key, value := range health {
		fmt.Printf("  %s: %+v\n", key, value)
	}
	return nil
}

func handleContainerCommand(app *framework.Application, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("container command requires subcommand (list, get)")
	}

	container := app.GetContainer()
	subcommand := args[0]

	switch subcommand {
	case "list":
		bindings := container.GetBindings()
		singletons := container.GetSingletons()
		
		fmt.Printf("Container Bindings (%d):\n", len(bindings))
		for key := range bindings {
			fmt.Printf("  - %s\n", key)
		}
		
		fmt.Printf("Container Singletons (%d):\n", len(singletons))
		for key := range singletons {
			fmt.Printf("  - %s\n", key)
		}
	case "get":
		if len(args) < 2 {
			return fmt.Errorf("container get requires a key")
		}
		key := args[1]
		
		service, err := container.Make(key)
		if err != nil {
			return fmt.Errorf("failed to resolve service '%s': %w", key, err)
		}
		
		fmt.Printf("Service '%s': %+v\n", key, service)
	default:
		return fmt.Errorf("unknown container subcommand: %s", subcommand)
	}

	return nil
} 