package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
)

// list command
var listCmd = &cobra.Command{
	Use:   "list [namespace]",
	Short: "List all available commands",
	Long:  `List all available commands organized by namespace with their descriptions.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runList,
}

func init() {
	rootCmd.AddCommand(listCmd)

	// Add flags
	listCmd.Flags().BoolP("raw", "r", false, "Output raw command list")
	listCmd.Flags().BoolP("short", "s", false, "Show short descriptions only")
	listCmd.Flags().StringP("format", "f", "table", "Output format (table, json, plain)")
}

func runList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	raw, _ := cmd.Flags().GetBool("raw")
	short, _ := cmd.Flags().GetBool("short")
	format, _ := cmd.Flags().GetString("format")

	var namespace string
	if len(args) > 0 {
		namespace = args[0]
	}

	if verbose {
		printInfo("Listing available commands...")
	}

	manager := NewListManager()
	config := ListConfig{
		Namespace: namespace,
		Raw:       raw,
		Short:     short,
		Format:    format,
	}

	commands, err := manager.GetCommands(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to get commands: %v", err))
		return err
	}

	displayCommands(commands, config, verbose)
	return nil
}

// ListManager handles command listing
type ListManager struct{}

func NewListManager() *ListManager {
	return &ListManager{}
}

// Configuration struct
type ListConfig struct {
	Namespace string
	Raw       bool
	Short     bool
	Format    string
}

// Command info struct
type CommandInfo struct {
	Name        string   `json:"name"`
	Namespace   string   `json:"namespace"`
	Description string   `json:"description"`
	Usage       string   `json:"usage"`
	Aliases     []string `json:"aliases,omitempty"`
	Hidden      bool     `json:"hidden,omitempty"`
}

// Command namespace struct
type CommandNamespace struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Commands    []CommandInfo `json:"commands"`
}

// Implementation methods
func (lm *ListManager) GetCommands(config ListConfig) ([]CommandNamespace, error) {
	// Define all commands organized by namespace
	allCommands := map[string][]CommandInfo{
		"": {
			{Name: "serve", Description: "Start the application server", Usage: "serve [--port=8080] [--host=localhost]"},
			{Name: "tinker", Description: "Interact with your application", Usage: "tinker"},
			{Name: "inspire", Description: "Display an inspiring quote", Usage: "inspire [--category=programming]"},
			{Name: "about", Description: "Display basic information about your application", Usage: "about [--only=environment]"},
			{Name: "env", Description: "Display the current framework environment", Usage: "env"},
			{Name: "list", Description: "List all available commands", Usage: "list [namespace]"},
			{Name: "help", Description: "Help about any command", Usage: "help [command]"},
		},
		"make": {
			{Name: "make:controller", Description: "Create a new controller class", Usage: "make:controller UserController"},
			{Name: "make:model", Description: "Create a new Eloquent model class", Usage: "make:model User"},
			{Name: "make:migration", Description: "Create a new database migration", Usage: "make:migration create_users_table"},
			{Name: "make:middleware", Description: "Create a new middleware class", Usage: "make:middleware AuthMiddleware"},
			{Name: "make:service", Description: "Create a new service class", Usage: "make:service UserService"},
			{Name: "make:provider", Description: "Create a new service provider class", Usage: "make:provider UserServiceProvider"},
			{Name: "make:seeder", Description: "Create a new seeder class", Usage: "make:seeder UserSeeder"},
			{Name: "make:factory", Description: "Create a new model factory", Usage: "make:factory UserFactory"},
			{Name: "make:request", Description: "Create a new form request class", Usage: "make:request StoreUserRequest"},
			{Name: "make:resource", Description: "Create a new resource", Usage: "make:resource UserResource"},
			{Name: "make:test", Description: "Create a new test class", Usage: "make:test UserTest"},
			{Name: "make:command", Description: "Create a new Artisan command", Usage: "make:command SendEmails"},
			{Name: "make:event", Description: "Create a new event class", Usage: "make:event UserRegistered"},
			{Name: "make:listener", Description: "Create a new event listener class", Usage: "make:listener SendWelcomeEmail"},
			{Name: "make:job", Description: "Create a new job class", Usage: "make:job ProcessPayment"},
			{Name: "make:mail", Description: "Create a new email class", Usage: "make:mail WelcomeEmail"},
			{Name: "make:notification", Description: "Create a new notification class", Usage: "make:notification InvoicePaid"},
			{Name: "make:policy", Description: "Create a new policy class", Usage: "make:policy UserPolicy"},
			{Name: "make:rule", Description: "Create a new validation rule", Usage: "make:rule Uppercase"},
		},
		"migrate": {
			{Name: "migrate", Description: "Run the database migrations", Usage: "migrate [--step] [--force]"},
			{Name: "migrate:fresh", Description: "Drop all tables and re-run all migrations", Usage: "migrate:fresh [--seed]"},
			{Name: "migrate:install", Description: "Create the migration repository", Usage: "migrate:install"},
			{Name: "migrate:refresh", Description: "Reset and re-run all migrations", Usage: "migrate:refresh [--step] [--seed]"},
			{Name: "migrate:reset", Description: "Rollback all database migrations", Usage: "migrate:reset [--force]"},
			{Name: "migrate:rollback", Description: "Rollback the last database migration", Usage: "migrate:rollback [--step]"},
			{Name: "migrate:status", Description: "Show the status of each migration", Usage: "migrate:status"},
		},
		"db": {
			{Name: "db:seed", Description: "Seed the database with records", Usage: "db:seed [--class=UserSeeder]"},
			{Name: "db:wipe", Description: "Drop all tables, views, and types", Usage: "db:wipe [--force]"},
			{Name: "db:show", Description: "Display information about the given database", Usage: "db:show [--counts] [--views]"},
			{Name: "db:table", Description: "Display information about the given table", Usage: "db:table users [--show-create]"},
			{Name: "db:monitor", Description: "Monitor database queries", Usage: "db:monitor [--without-globals]"},
		},
		"cache": {
			{Name: "cache:clear", Description: "Flush the application cache", Usage: "cache:clear [--tags=tag1,tag2]"},
			{Name: "cache:forget", Description: "Remove an item from the cache", Usage: "cache:forget key"},
			{Name: "cache:table", Description: "Create a migration for the cache database table", Usage: "cache:table"},
		},
		"config": {
			{Name: "config:cache", Description: "Create a cache file for faster configuration loading", Usage: "config:cache"},
			{Name: "config:clear", Description: "Remove the configuration cache file", Usage: "config:clear"},
			{Name: "config:show", Description: "Display all of the values for a given configuration file", Usage: "config:show [key]"},
		},
		"route": {
			{Name: "route:list", Description: "List all registered routes", Usage: "route:list [--method=GET] [--name=api.*]"},
			{Name: "route:cache", Description: "Create a route cache file for faster route registration", Usage: "route:cache"},
			{Name: "route:clear", Description: "Remove the route cache file", Usage: "route:clear"},
		},
		"view": {
			{Name: "view:cache", Description: "Compile all of the application's Blade templates", Usage: "view:cache"},
			{Name: "view:clear", Description: "Clear all compiled view files", Usage: "view:clear"},
		},
		"queue": {
			{Name: "queue:work", Description: "Start processing jobs on the queue as a daemon", Usage: "queue:work [--queue=default] [--timeout=60]"},
			{Name: "queue:listen", Description: "Listen to a given queue", Usage: "queue:listen [--queue=default]"},
			{Name: "queue:restart", Description: "Restart queue worker daemons after their current job", Usage: "queue:restart"},
			{Name: "queue:retry", Description: "Retry a failed queue job", Usage: "queue:retry [id|uuid|all]"},
			{Name: "queue:failed", Description: "List all of the failed queue jobs", Usage: "queue:failed"},
			{Name: "queue:flush", Description: "Flush all of the failed queue jobs", Usage: "queue:flush"},
			{Name: "queue:forget", Description: "Delete a failed queue job", Usage: "queue:forget id"},
			{Name: "queue:table", Description: "Create a migration for the queue jobs database table", Usage: "queue:table"},
			{Name: "queue:failed-table", Description: "Create a migration for the failed queue jobs database table", Usage: "queue:failed-table"},
		},
		"schedule": {
			{Name: "schedule:run", Description: "Run the scheduled commands", Usage: "schedule:run [--task=task-name]"},
			{Name: "schedule:work", Description: "Start the schedule worker", Usage: "schedule:work [--sleep=60]"},
			{Name: "schedule:list", Description: "List all scheduled tasks", Usage: "schedule:list [--timezone=UTC]"},
			{Name: "schedule:test", Description: "Test a scheduled task", Usage: "schedule:test task-name"},
			{Name: "schedule:clear-cache", Description: "Clear the schedule cache", Usage: "schedule:clear-cache"},
		},
		"optimize": {
			{Name: "optimize", Description: "Cache the framework bootstrap files", Usage: "optimize"},
			{Name: "optimize:clear", Description: "Remove the cached bootstrap files", Usage: "optimize:clear"},
		},
		"maintenance": {
			{Name: "down", Description: "Put the application into maintenance / demo mode", Usage: "down [--message='Upgrading Database'] [--retry=60]"},
			{Name: "up", Description: "Bring the application out of maintenance mode", Usage: "up"},
		},
		"key": {
			{Name: "key:generate", Description: "Set the application key", Usage: "key:generate [--show] [--force]"},
		},
		"vendor": {
			{Name: "vendor:publish", Description: "Publish any publishable assets from vendor packages", Usage: "vendor:publish [--provider=Package\\ServiceProvider] [--tag=config]"},
		},
		"event": {
			{Name: "event:generate", Description: "Generate the missing events and listeners based on registration", Usage: "event:generate"},
			{Name: "event:list", Description: "List the application's events and listeners", Usage: "event:list [--event=UserRegistered]"},
			{Name: "event:cache", Description: "Discover and cache the application's events and listeners", Usage: "event:cache"},
			{Name: "event:clear", Description: "Clear all cached events and listeners", Usage: "event:clear"},
		},
		"lang": {
			{Name: "lang:publish", Description: "Publish language files to resources directory", Usage: "lang:publish [--locale=en] [--existing]"},
			{Name: "lang:js", Description: "Generate JavaScript language file", Usage: "lang:js [--output=public/js/lang.js]"},
		},
		"test": {
			{Name: "test", Description: "Run the application tests", Usage: "test [--filter=UserTest] [--coverage]"},
		},
		"logs": {
			{Name: "logs:clear", Description: "Clear application logs", Usage: "logs:clear [--days=7] [--level=error]"},
			{Name: "logs:tail", Description: "Tail application logs", Usage: "logs:tail [application.log] [--follow]"},
			{Name: "logs:show", Description: "Show log contents", Usage: "logs:show [application.log] [--lines=100]"},
		},
		"auth": {
			{Name: "auth:install", Description: "Install authentication scaffolding", Usage: "auth:install [--views] [--force]"},
			{Name: "auth:clear-resets", Description: "Flush expired password reset tokens", Usage: "auth:clear-resets"},
		},
		"sanctum": {
			{Name: "sanctum:install", Description: "Install Laravel Sanctum", Usage: "sanctum:install [--uuids]"},
			{Name: "sanctum:prune-expired", Description: "Prune tokens expired for more than specified number of hours", Usage: "sanctum:prune-expired [--hours=24]"},
		},
		"horizon": {
			{Name: "horizon:install", Description: "Install all of the Horizon resources", Usage: "horizon:install"},
			{Name: "horizon:work", Description: "Start processing jobs for the queue as a daemon", Usage: "horizon:work"},
			{Name: "horizon:pause", Description: "Pause the master supervisor", Usage: "horizon:pause"},
			{Name: "horizon:continue", Description: "Instruct the master supervisor to continue working", Usage: "horizon:continue"},
		},
		"mail": {
			{Name: "mail:test", Description: "Send a test email", Usage: "mail:test user@example.com [--subject='Test Email']"},
		},
		"notification": {
			{Name: "notification:table", Description: "Create a migration for the notifications table", Usage: "notification:table"},
		},
		"session": {
			{Name: "session:table", Description: "Create a migration for the session database table", Usage: "session:table"},
		},
		"storage": {
			{Name: "storage:link", Description: "Create the symbolic links configured for the application", Usage: "storage:link [--relative] [--force]"},
		},
	}

	var namespaces []CommandNamespace

	// Filter by namespace if specified
	if config.Namespace != "" {
		if commands, exists := allCommands[config.Namespace]; exists {
			namespace := CommandNamespace{
				Name:        config.Namespace,
				Description: lm.getNamespaceDescription(config.Namespace),
				Commands:    commands,
			}
			namespaces = append(namespaces, namespace)
		} else {
			return nil, fmt.Errorf("namespace '%s' not found", config.Namespace)
		}
	} else {
		// Include all namespaces
		for ns, commands := range allCommands {
			namespace := CommandNamespace{
				Name:        ns,
				Description: lm.getNamespaceDescription(ns),
				Commands:    commands,
			}
			namespaces = append(namespaces, namespace)
		}
	}

	// Sort namespaces
	sort.Slice(namespaces, func(i, j int) bool {
		// Empty namespace (root commands) comes first
		if namespaces[i].Name == "" {
			return true
		}
		if namespaces[j].Name == "" {
			return false
		}
		return namespaces[i].Name < namespaces[j].Name
	})

	return namespaces, nil
}

func (lm *ListManager) getNamespaceDescription(namespace string) string {
	descriptions := map[string]string{
		"":             "General commands",
		"make":         "Generate new classes and files",
		"migrate":      "Database migration commands",
		"db":           "Database management commands",
		"cache":        "Cache management commands",
		"config":       "Configuration management commands",
		"route":        "Route management commands",
		"view":         "View management commands",
		"queue":        "Queue management commands",
		"schedule":     "Task scheduling commands",
		"optimize":     "Application optimization commands",
		"maintenance":  "Maintenance mode commands",
		"key":          "Application key commands",
		"vendor":       "Vendor package commands",
		"event":        "Event management commands",
		"lang":         "Language and localization commands",
		"test":         "Testing commands",
		"logs":         "Log management commands",
		"auth":         "Authentication commands",
		"sanctum":      "API authentication commands",
		"horizon":      "Queue monitoring commands",
		"mail":         "Email management commands",
		"notification": "Notification commands",
		"session":      "Session management commands",
		"storage":      "Storage management commands",
	}

	if desc, exists := descriptions[namespace]; exists {
		return desc
	}
	return "Commands"
}

// Display functions
func displayCommands(namespaces []CommandNamespace, config ListConfig, verbose bool) {
	switch config.Format {
	case "json":
		displayCommandsJSON(namespaces)
	case "plain":
		displayCommandsPlain(namespaces, config)
	default:
		displayCommandsTable(namespaces, config, verbose)
	}
}

func displayCommandsTable(namespaces []CommandNamespace, config ListConfig, verbose bool) {
	if config.Raw {
		for _, namespace := range namespaces {
			for _, command := range namespace.Commands {
				if namespace.Name == "" {
					fmt.Println(command.Name)
				} else {
					fmt.Printf("%s:%s\n", namespace.Name, command.Name)
				}
			}
		}
		return
	}

	fmt.Printf("🚀 \033[36mGoLaravel\033[0m \033[90m%s\033[0m\n\n", rootCmd.Version)
	fmt.Println("\033[33mUSAGE:\033[0m")
	fmt.Println("  command [options] [arguments]\n")

	fmt.Println("\033[33mAVAILABLE COMMANDS:\033[0m")

	for _, namespace := range namespaces {
		if namespace.Name == "" {
			// Root commands
			for _, command := range namespace.Commands {
				if config.Short {
					fmt.Printf("  \033[32m%-20s\033[0m %s\n", command.Name, command.Description)
				} else {
					fmt.Printf("  \033[32m%-20s\033[0m %s\n", command.Name, command.Description)
					if verbose && command.Usage != "" {
						fmt.Printf("    \033[90mUsage: %s\033[0m\n", command.Usage)
					}
				}
			}
			fmt.Println()
		} else {
			// Namespaced commands
			fmt.Printf(" \033[33m%s\033[0m\n", namespace.Name)
			if verbose {
				fmt.Printf("  \033[90m%s\033[0m\n", namespace.Description)
			}

			for _, command := range namespace.Commands {
				commandName := fmt.Sprintf("%s:%s", namespace.Name, command.Name)
				if config.Short {
					fmt.Printf("  \033[32m%-20s\033[0m %s\n", commandName, command.Description)
				} else {
					fmt.Printf("  \033[32m%-20s\033[0m %s\n", commandName, command.Description)
					if verbose && command.Usage != "" {
						fmt.Printf("    \033[90mUsage: %s\033[0m\n", command.Usage)
					}
				}
			}
			fmt.Println()
		}
	}
}

func displayCommandsPlain(namespaces []CommandNamespace, config ListConfig) {
	for _, namespace := range namespaces {
		if namespace.Name != "" {
			fmt.Printf("%s:\n", namespace.Name)
		}

		for _, command := range namespace.Commands {
			if namespace.Name == "" {
				fmt.Printf("%s - %s\n", command.Name, command.Description)
			} else {
				fmt.Printf("  %s:%s - %s\n", namespace.Name, command.Name, command.Description)
			}
		}

		if namespace.Name != "" {
			fmt.Println()
		}
	}
}

func displayCommandsJSON(namespaces []CommandNamespace) {
	// Simple JSON output without external dependencies
	fmt.Println("{")
	fmt.Println("  \"namespaces\": [")

	for i, namespace := range namespaces {
		fmt.Printf("    {\n")
		fmt.Printf("      \"name\": \"%s\",\n", namespace.Name)
		fmt.Printf("      \"description\": \"%s\",\n", namespace.Description)
		fmt.Printf("      \"commands\": [\n")

		for j, command := range namespace.Commands {
			fmt.Printf("        {\n")
			fmt.Printf("          \"name\": \"%s\",\n", command.Name)
			fmt.Printf("          \"description\": \"%s\",\n", command.Description)
			fmt.Printf("          \"usage\": \"%s\"\n", command.Usage)

			if j < len(namespace.Commands)-1 {
				fmt.Printf("        },\n")
			} else {
				fmt.Printf("        }\n")
			}
		}

		fmt.Printf("      ]\n")

		if i < len(namespaces)-1 {
			fmt.Printf("    },\n")
		} else {
			fmt.Printf("    }\n")
		}
	}

	fmt.Println("  ]")
	fmt.Println("}")
}
