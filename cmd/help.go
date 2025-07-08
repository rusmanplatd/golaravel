package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// help command
var helpCmd = &cobra.Command{
	Use:   "help [command]",
	Short: "Help about any command",
	Long: `Help provides help for any command in the application.
Simply type golaravel help [path to command] for full details.`,
	Args: cobra.MaximumNArgs(1),
	RunE: runHelp,
}

func init() {
	rootCmd.AddCommand(helpCmd)

	// Add flags
	helpCmd.Flags().BoolP("all", "a", false, "Show help for all commands")
	helpCmd.Flags().StringP("format", "f", "text", "Output format (text, markdown)")
}

func runHelp(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	all, _ := cmd.Flags().GetBool("all")
	format, _ := cmd.Flags().GetString("format")

	if all {
		return displayAllHelp(format, verbose)
	}

	if len(args) == 0 {
		return displayGeneralHelp(format, verbose)
	}

	commandName := args[0]
	return displayCommandHelp(commandName, format, verbose)
}

func displayGeneralHelp(format string, verbose bool) error {
	if format == "markdown" {
		return displayGeneralHelpMarkdown(verbose)
	}
	return displayGeneralHelpText(verbose)
}

func displayGeneralHelpText(verbose bool) error {
	fmt.Printf("🚀 \033[36mGoLaravel\033[0m - A Laravel-inspired Go web framework\n")
	fmt.Printf("\033[90mVersion %s\033[0m\n\n", rootCmd.Version)

	fmt.Println("\033[33mDESCRIPTION:\033[0m")
	fmt.Println("  GoLaravel is a Go web framework inspired by Laravel's elegant architecture.")
	fmt.Println("  It provides familiar patterns for developers coming from PHP/Laravel while")
	fmt.Println("  leveraging Go's performance and type safety.")
	fmt.Println()

	fmt.Println("\033[33mUSAGE:\033[0m")
	fmt.Println("  golaravel [command] [options] [arguments]")
	fmt.Println()

	fmt.Println("\033[33mGLOBAL OPTIONS:\033[0m")
	fmt.Println("  -v, --verbose     Enable verbose output")
	fmt.Println("  -e, --env string  Environment file to load")
	fmt.Println("  -h, --help        Show help information")
	fmt.Println("      --version     Show version information")
	fmt.Println()

	fmt.Println("\033[33mCOMMON COMMANDS:\033[0m")
	commonCommands := []struct {
		name        string
		description string
	}{
		{"serve", "Start the application server"},
		{"make:controller", "Create a new controller class"},
		{"make:model", "Create a new model class"},
		{"migrate", "Run database migrations"},
		{"migrate:rollback", "Rollback database migrations"},
		{"tinker", "Interact with your application"},
		{"test", "Run application tests"},
		{"cache:clear", "Clear application cache"},
		{"config:cache", "Cache configuration files"},
		{"route:list", "List all registered routes"},
	}

	for _, cmd := range commonCommands {
		fmt.Printf("  \033[32m%-20s\033[0m %s\n", cmd.name, cmd.description)
	}

	fmt.Println()
	fmt.Println("\033[33mGETTING HELP:\033[0m")
	fmt.Println("  golaravel help [command]    Get help for a specific command")
	fmt.Println("  golaravel list              List all available commands")
	fmt.Println("  golaravel list [namespace]  List commands in a namespace")
	fmt.Println()

	if verbose {
		fmt.Println("\033[33mENVIRONMENT:\033[0m")
		fmt.Println("  GoLaravel reads configuration from environment variables and .env files.")
		fmt.Println("  Common environment variables:")
		fmt.Println("    APP_ENV       Application environment (development, production)")
		fmt.Println("    APP_DEBUG     Enable debug mode (true, false)")
		fmt.Println("    DB_CONNECTION Database connection type")
		fmt.Println("    DB_HOST       Database host")
		fmt.Println("    DB_PORT       Database port")
		fmt.Println("    DB_DATABASE   Database name")
		fmt.Println()

		fmt.Println("\033[33mEXAMPLES:\033[0m")
		fmt.Println("  # Start development server")
		fmt.Println("  golaravel serve --port=8080")
		fmt.Println()
		fmt.Println("  # Create a new controller")
		fmt.Println("  golaravel make:controller UserController --resource")
		fmt.Println()
		fmt.Println("  # Run migrations")
		fmt.Println("  golaravel migrate --step")
		fmt.Println()
		fmt.Println("  # Clear all caches")
		fmt.Println("  golaravel optimize:clear")
		fmt.Println()
	}

	fmt.Println("\033[33mDOCUMENTATION:\033[0m")
	fmt.Println("  https://github.com/rusman-plat-d/golaravel")
	fmt.Println()

	return nil
}

func displayGeneralHelpMarkdown(verbose bool) error {
	fmt.Printf("# GoLaravel - A Laravel-inspired Go web framework\n\n")
	fmt.Printf("Version %s\n\n", rootCmd.Version)

	fmt.Println("## Description")
	fmt.Println()
	fmt.Println("GoLaravel is a Go web framework inspired by Laravel's elegant architecture.")
	fmt.Println("It provides familiar patterns for developers coming from PHP/Laravel while")
	fmt.Println("leveraging Go's performance and type safety.")
	fmt.Println()

	fmt.Println("## Usage")
	fmt.Println()
	fmt.Println("```")
	fmt.Println("golaravel [command] [options] [arguments]")
	fmt.Println("```")
	fmt.Println()

	fmt.Println("## Global Options")
	fmt.Println()
	fmt.Println("| Option | Description |")
	fmt.Println("|--------|-------------|")
	fmt.Println("| `-v, --verbose` | Enable verbose output |")
	fmt.Println("| `-e, --env string` | Environment file to load |")
	fmt.Println("| `-h, --help` | Show help information |")
	fmt.Println("| `--version` | Show version information |")
	fmt.Println()

	fmt.Println("## Common Commands")
	fmt.Println()
	fmt.Println("| Command | Description |")
	fmt.Println("|---------|-------------|")

	commonCommands := []struct {
		name        string
		description string
	}{
		{"serve", "Start the application server"},
		{"make:controller", "Create a new controller class"},
		{"make:model", "Create a new model class"},
		{"migrate", "Run database migrations"},
		{"migrate:rollback", "Rollback database migrations"},
		{"tinker", "Interact with your application"},
		{"test", "Run application tests"},
		{"cache:clear", "Clear application cache"},
		{"config:cache", "Cache configuration files"},
		{"route:list", "List all registered routes"},
	}

	for _, cmd := range commonCommands {
		fmt.Printf("| `%s` | %s |\n", cmd.name, cmd.description)
	}

	fmt.Println()
	fmt.Println("## Getting Help")
	fmt.Println()
	fmt.Println("- `golaravel help [command]` - Get help for a specific command")
	fmt.Println("- `golaravel list` - List all available commands")
	fmt.Println("- `golaravel list [namespace]` - List commands in a namespace")
	fmt.Println()

	if verbose {
		fmt.Println("## Environment Variables")
		fmt.Println()
		fmt.Println("| Variable | Description |")
		fmt.Println("|----------|-------------|")
		fmt.Println("| `APP_ENV` | Application environment (development, production) |")
		fmt.Println("| `APP_DEBUG` | Enable debug mode (true, false) |")
		fmt.Println("| `DB_CONNECTION` | Database connection type |")
		fmt.Println("| `DB_HOST` | Database host |")
		fmt.Println("| `DB_PORT` | Database port |")
		fmt.Println("| `DB_DATABASE` | Database name |")
		fmt.Println()

		fmt.Println("## Examples")
		fmt.Println()
		fmt.Println("### Start development server")
		fmt.Println("```bash")
		fmt.Println("golaravel serve --port=8080")
		fmt.Println("```")
		fmt.Println()
		fmt.Println("### Create a new controller")
		fmt.Println("```bash")
		fmt.Println("golaravel make:controller UserController --resource")
		fmt.Println("```")
		fmt.Println()
		fmt.Println("### Run migrations")
		fmt.Println("```bash")
		fmt.Println("golaravel migrate --step")
		fmt.Println("```")
		fmt.Println()
		fmt.Println("### Clear all caches")
		fmt.Println("```bash")
		fmt.Println("golaravel optimize:clear")
		fmt.Println("```")
		fmt.Println()
	}

	fmt.Println("## Documentation")
	fmt.Println()
	fmt.Println("https://github.com/rusman-plat-d/golaravel")
	fmt.Println()

	return nil
}

func displayCommandHelp(commandName, format string, verbose bool) error {
	// Define detailed help for specific commands
	commandHelp := map[string]CommandHelp{
		"serve": {
			Name:        "serve",
			Synopsis:    "Start the application server",
			Description: "Start the GoLaravel development server with hot reloading and debugging features.",
			Usage:       "golaravel serve [options]",
			Options: []Option{
				{Name: "--port, -p", Description: "Port to run the server on", Default: "8080"},
				{Name: "--host", Description: "Host to bind the server to", Default: "localhost"},
				{Name: "--env, -e", Description: "Environment file to load", Default: ".env"},
				{Name: "--verbose, -v", Description: "Enable verbose output"},
			},
			Examples: []Example{
				{Command: "golaravel serve", Description: "Start server on default port 8080"},
				{Command: "golaravel serve --port=3000", Description: "Start server on port 3000"},
				{Command: "golaravel serve --host=0.0.0.0 --port=8080", Description: "Start server accessible from all interfaces"},
			},
		},
		"make:controller": {
			Name:        "make:controller",
			Synopsis:    "Create a new controller class",
			Description: "Generate a new HTTP controller class with optional resource methods and API functionality.",
			Usage:       "golaravel make:controller [name] [options]",
			Options: []Option{
				{Name: "--api", Description: "Generate an API controller (without create/edit methods)"},
				{Name: "--resource, -r", Description: "Generate a resource controller with CRUD methods"},
				{Name: "--model, -m", Description: "Generate a model for the controller"},
				{Name: "--requests", Description: "Generate form request classes"},
				{Name: "--force", Description: "Overwrite existing controller"},
			},
			Examples: []Example{
				{Command: "golaravel make:controller UserController", Description: "Create a basic controller"},
				{Command: "golaravel make:controller UserController --resource", Description: "Create a resource controller"},
				{Command: "golaravel make:controller Api/UserController --api", Description: "Create an API controller"},
			},
		},
		"migrate": {
			Name:        "migrate",
			Synopsis:    "Run database migrations",
			Description: "Execute pending database migrations to update the database schema.",
			Usage:       "golaravel migrate [options]",
			Options: []Option{
				{Name: "--step", Description: "Run a specific number of migrations"},
				{Name: "--force", Description: "Force migrations to run in production"},
				{Name: "--pretend", Description: "Show SQL that would be executed"},
				{Name: "--seed", Description: "Run seeders after migrations"},
			},
			Examples: []Example{
				{Command: "golaravel migrate", Description: "Run all pending migrations"},
				{Command: "golaravel migrate --step=3", Description: "Run next 3 migrations"},
				{Command: "golaravel migrate --pretend", Description: "Show SQL without executing"},
			},
		},
		"tinker": {
			Name:        "tinker",
			Synopsis:    "Interact with your application",
			Description: "Start an interactive shell to interact with your GoLaravel application.",
			Usage:       "golaravel tinker",
			Options: []Option{
				{Name: "--execute", Description: "Execute code and exit"},
			},
			Examples: []Example{
				{Command: "golaravel tinker", Description: "Start interactive shell"},
				{Command: "golaravel tinker --execute='fmt.Println(\"Hello\")'", Description: "Execute code and exit"},
			},
		},
	}

	help, exists := commandHelp[commandName]
	if !exists {
		return fmt.Errorf("no detailed help available for command '%s'", commandName)
	}

	if format == "markdown" {
		return displayCommandHelpMarkdown(help, verbose)
	}
	return displayCommandHelpText(help, verbose)
}

func displayCommandHelpText(help CommandHelp, verbose bool) error {
	fmt.Printf("\033[36m%s\033[0m - %s\n\n", help.Name, help.Synopsis)

	fmt.Println("\033[33mDESCRIPTION:\033[0m")
	fmt.Printf("  %s\n\n", help.Description)

	fmt.Println("\033[33mUSAGE:\033[0m")
	fmt.Printf("  %s\n\n", help.Usage)

	if len(help.Options) > 0 {
		fmt.Println("\033[33mOPTIONS:\033[0m")
		for _, option := range help.Options {
			if option.Default != "" {
				fmt.Printf("  \033[32m%-20s\033[0m %s (default: %s)\n", option.Name, option.Description, option.Default)
			} else {
				fmt.Printf("  \033[32m%-20s\033[0m %s\n", option.Name, option.Description)
			}
		}
		fmt.Println()
	}

	if len(help.Examples) > 0 {
		fmt.Println("\033[33mEXAMPLES:\033[0m")
		for _, example := range help.Examples {
			fmt.Printf("  # %s\n", example.Description)
			fmt.Printf("  %s\n\n", example.Command)
		}
	}

	if verbose && help.Notes != "" {
		fmt.Println("\033[33mNOTES:\033[0m")
		fmt.Printf("  %s\n\n", help.Notes)
	}

	return nil
}

func displayCommandHelpMarkdown(help CommandHelp, verbose bool) error {
	fmt.Printf("# %s\n\n", help.Name)
	fmt.Printf("%s\n\n", help.Synopsis)

	fmt.Println("## Description")
	fmt.Printf("%s\n\n", help.Description)

	fmt.Println("## Usage")
	fmt.Printf("```\n%s\n```\n\n", help.Usage)

	if len(help.Options) > 0 {
		fmt.Println("## Options")
		fmt.Println()
		fmt.Println("| Option | Description | Default |")
		fmt.Println("|--------|-------------|---------|")
		for _, option := range help.Options {
			fmt.Printf("| `%s` | %s | %s |\n", option.Name, option.Description, option.Default)
		}
		fmt.Println()
	}

	if len(help.Examples) > 0 {
		fmt.Println("## Examples")
		fmt.Println()
		for _, example := range help.Examples {
			fmt.Printf("### %s\n", example.Description)
			fmt.Printf("```bash\n%s\n```\n\n", example.Command)
		}
	}

	if verbose && help.Notes != "" {
		fmt.Println("## Notes")
		fmt.Printf("%s\n\n", help.Notes)
	}

	return nil
}

func displayAllHelp(format string, verbose bool) error {
	// This would display help for all commands - simplified version
	fmt.Println("Displaying help for all commands is not implemented yet.")
	fmt.Println("Use 'golaravel list' to see all commands, then 'golaravel help [command]' for specific help.")
	return nil
}

// Helper structs for command help
type CommandHelp struct {
	Name        string
	Synopsis    string
	Description string
	Usage       string
	Options     []Option
	Examples    []Example
	Notes       string
}

type Option struct {
	Name        string
	Description string
	Default     string
}

type Example struct {
	Command     string
	Description string
}
