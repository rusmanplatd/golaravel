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
			{Name: "controller", Description: "Create a new controller class", Usage: "make:controller UserController"},
			{Name: "model", Description: "Create a new model class", Usage: "make:model User"},
			{Name: "migration", Description: "Create a new database migration", Usage: "make:migration create_users_table"},
			{Name: "middleware", Description: "Create a new middleware class", Usage: "make:middleware AuthMiddleware"},
			{Name: "service", Description: "Create a new service class", Usage: "make:service UserService"},
			{Name: "provider", Description: "Create a new service provider class", Usage: "make:provider UserServiceProvider"},
			{Name: "seeder", Description: "Create a new seeder class", Usage: "make:seeder UserSeeder"},
			{Name: "repository", Description: "Create a new repository class", Usage: "make:repository UserRepository"},
			{Name: "request", Description: "Create a new form request class", Usage: "make:request StoreUserRequest"},
			{Name: "resource", Description: "Create a new resource", Usage: "make:resource UserResource"},
			{Name: "command", Description: "Create a new console command", Usage: "make:command SendEmails"},
			{Name: "event", Description: "Create a new event class", Usage: "make:event UserRegistered"},
			{Name: "listener", Description: "Create a new event listener class", Usage: "make:listener SendWelcomeEmail"},
			{Name: "job", Description: "Create a new job class", Usage: "make:job ProcessPayment"},
			{Name: "notification", Description: "Create a new notification class", Usage: "make:notification InvoicePaid"},
			{Name: "policy", Description: "Create a new policy class", Usage: "make:policy UserPolicy"},
			{Name: "observer", Description: "Create a new model observer", Usage: "make:observer UserObserver"},
		},
		"migrate": {
			{Name: "migrate", Description: "Run the database migrations", Usage: "migrate [--step] [--force]"},
			{Name: "fresh", Description: "Drop all tables and re-run all migrations", Usage: "migrate:fresh [--seed]"},
			{Name: "install", Description: "Create the migration repository", Usage: "migrate:install"},
			{Name: "refresh", Description: "Reset and re-run all migrations", Usage: "migrate:refresh [--step] [--seed]"},
			{Name: "reset", Description: "Rollback all database migrations", Usage: "migrate:reset [--force]"},
			{Name: "rollback", Description: "Rollback the last database migration", Usage: "migrate:rollback [--step]"},
			{Name: "status", Description: "Show the status of each migration", Usage: "migrate:status"},
		},
		"db": {
			{Name: "seed", Description: "Seed the database with records", Usage: "db:seed [--class=UserSeeder]"},
			{Name: "wipe", Description: "Drop all tables, views, and types", Usage: "db:wipe [--force]"},
			{Name: "status", Description: "Show database connection status", Usage: "db:status"},
			{Name: "backup", Description: "Create a database backup", Usage: "db:backup [--output=backup.sql]"},
			{Name: "restore", Description: "Restore database from backup", Usage: "db:restore backup.sql"},
		},
		"cache": {
			{Name: "clear", Description: "Flush the application cache", Usage: "cache:clear"},
			{Name: "config", Description: "Configuration cache management", Usage: "cache:config"},
			{Name: "view", Description: "View cache management", Usage: "cache:view"},
			{Name: "route", Description: "Route cache management", Usage: "cache:route"},
			{Name: "stats", Description: "Show cache statistics", Usage: "cache:stats"},
		},
		"config": {
			{Name: "cache", Description: "Create a cache file for faster configuration loading", Usage: "config:cache"},
			{Name: "clear", Description: "Remove the configuration cache file", Usage: "config:clear"},
			{Name: "show", Description: "Display all of the values for a given configuration file", Usage: "config:show [key]"},
		},
		"route": {
			{Name: "list", Description: "List all registered routes", Usage: "route:list [--method=GET] [--name=api.*]"},
			{Name: "cache", Description: "Create a route cache file for faster route registration", Usage: "route:cache"},
			{Name: "clear", Description: "Remove the route cache file", Usage: "route:clear"},
		},
		"view": {
			{Name: "clear", Description: "Clear all compiled view files", Usage: "view:clear"},
			{Name: "compile", Description: "Compile all of the application's templates", Usage: "view:compile"},
			{Name: "list", Description: "List all available templates", Usage: "view:list"},
			{Name: "check", Description: "Check template syntax", Usage: "view:check [template]"},
		},
		"queue": {
			{Name: "work", Description: "Start processing jobs on the queue as a daemon", Usage: "queue:work [--queue=default] [--timeout=60]"},
			{Name: "restart", Description: "Restart queue worker daemons after their current job", Usage: "queue:restart"},
			{Name: "stats", Description: "Show queue statistics", Usage: "queue:stats [--queue=default]"},
			{Name: "clear", Description: "Clear all jobs from a queue", Usage: "queue:clear [--queue=default]"},
			{Name: "failed", Description: "List all of the failed queue jobs", Usage: "queue:failed"},
			{Name: "retry", Description: "Retry a failed queue job", Usage: "queue:retry [id|uuid|all]"},
		},
		"schedule": {
			{Name: "run", Description: "Run the scheduled commands", Usage: "schedule:run [--task=task-name]"},
			{Name: "work", Description: "Start the schedule worker", Usage: "schedule:work [--sleep=60]"},
			{Name: "list", Description: "List all scheduled tasks", Usage: "schedule:list [--timezone=UTC]"},
			{Name: "test", Description: "Test a scheduled task", Usage: "schedule:test task-name"},
			{Name: "clear-cache", Description: "Clear the schedule cache", Usage: "schedule:clear-cache"},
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
			{Name: "generate", Description: "Set the application key", Usage: "key:generate [--show] [--force]"},
		},
		"vendor": {
			{Name: "publish", Description: "Publish any publishable assets from vendor packages", Usage: "vendor:publish [--provider=Package\\ServiceProvider] [--tag=config]"},
		},
		"event": {
			{Name: "generate", Description: "Generate the missing events and listeners based on registration", Usage: "event:generate"},
			{Name: "list", Description: "List the application's events and listeners", Usage: "event:list [--event=UserRegistered]"},
			{Name: "cache", Description: "Discover and cache the application's events and listeners", Usage: "event:cache"},
			{Name: "clear", Description: "Clear all cached events and listeners", Usage: "event:clear"},
			{Name: "test", Description: "Test firing a specific event", Usage: "event:test EventName"},
		},
		"lang": {
			{Name: "publish", Description: "Publish language files to resources directory", Usage: "lang:publish [--locale=en] [--existing]"},
			{Name: "js", Description: "Generate JavaScript language file", Usage: "lang:js [--output=public/js/lang.js]"},
			{Name: "validate", Description: "Validate language files", Usage: "lang:validate [--locale=en]"},
			{Name: "stats", Description: "Show language file statistics", Usage: "lang:stats [--locale=en]"},
		},
		"package": {
			{Name: "discover", Description: "Rebuild the cached package manifest", Usage: "package:discover"},
			{Name: "list", Description: "List all installed packages", Usage: "package:list [--outdated]"},
			{Name: "install", Description: "Install a package", Usage: "package:install package-name"},
			{Name: "remove", Description: "Remove a package", Usage: "package:remove package-name"},
			{Name: "publish", Description: "Publish package assets", Usage: "package:publish package-name"},
			{Name: "update", Description: "Update packages", Usage: "package:update [package-name]"},
			{Name: "info", Description: "Show package information", Usage: "package:info package-name"},
			{Name: "validate", Description: "Validate package configuration", Usage: "package:validate"},
			{Name: "clear-cache", Description: "Clear package cache", Usage: "package:clear-cache"},
		},
		"test": {
			{Name: "test", Description: "Run the application tests", Usage: "test [--filter=UserTest] [--coverage]"},
		},
		"logs": {
			{Name: "clear", Description: "Clear application logs", Usage: "logs:clear [--days=7] [--level=error]"},
			{Name: "tail", Description: "Tail application logs", Usage: "logs:tail [application.log] [--follow]"},
			{Name: "stats", Description: "Show log statistics", Usage: "logs:stats [--level=error]"},
			{Name: "rotate", Description: "Rotate log files", Usage: "logs:rotate [--keep=10]"},
		},
		"model": {
			{Name: "show", Description: "Show model information", Usage: "model:show ModelName"},
			{Name: "prune", Description: "Prune model records", Usage: "model:prune ModelName [--days=30]"},
			{Name: "validate", Description: "Validate model structure", Usage: "model:validate [ModelName]"},
			{Name: "list", Description: "List all models", Usage: "model:list [--with-relations]"},
			{Name: "stats", Description: "Show model statistics", Usage: "model:stats [ModelName]"},
		},
		"auth": {
			{Name: "install", Description: "Install authentication scaffolding", Usage: "auth:install [--views] [--force]"},
			{Name: "scaffold", Description: "Scaffold authentication views and routes", Usage: "auth:scaffold [--force]"},
			{Name: "views", Description: "Scaffold only the authentication views", Usage: "auth:views [--force]"},
			{Name: "controllers", Description: "Scaffold authentication controllers", Usage: "auth:controllers [--force]"},
			{Name: "middleware", Description: "Install authentication middleware", Usage: "auth:middleware"},
			{Name: "routes", Description: "Install authentication routes", Usage: "auth:routes"},
			{Name: "clear-resets", Description: "Flush expired password reset tokens", Usage: "auth:clear-resets"},
			{Name: "user:create", Description: "Create a new user", Usage: "auth:user:create [--email=user@example.com]"},
			{Name: "user:password", Description: "Reset user password", Usage: "auth:user:password user@example.com"},
			{Name: "user:verify", Description: "Verify user email", Usage: "auth:user:verify user@example.com"},
			{Name: "sessions:clear", Description: "Clear user sessions", Usage: "auth:sessions:clear [user-id]"},
			{Name: "sessions:list", Description: "List active sessions", Usage: "auth:sessions:list [user-id]"},
			{Name: "tokens:create", Description: "Create access token", Usage: "auth:tokens:create user-id"},
			{Name: "tokens:revoke", Description: "Revoke access token", Usage: "auth:tokens:revoke token-id"},
			{Name: "tokens:list", Description: "List access tokens", Usage: "auth:tokens:list [user-id]"},
		},
		"sanctum": {
			{Name: "install", Description: "Install Laravel Sanctum", Usage: "sanctum:install [--uuids]"},
			{Name: "publish", Description: "Publish Sanctum configuration", Usage: "sanctum:publish [--force]"},
			{Name: "prune-expired", Description: "Prune tokens expired for more than specified number of hours", Usage: "sanctum:prune-expired [--hours=24]"},
			{Name: "tokens:create", Description: "Create a new personal access token", Usage: "sanctum:tokens:create user-id token-name"},
			{Name: "tokens:list", Description: "List personal access tokens", Usage: "sanctum:tokens:list [user-id]"},
			{Name: "tokens:revoke", Description: "Revoke personal access token", Usage: "sanctum:tokens:revoke token-id"},
			{Name: "tokens:prune", Description: "Prune revoked and expired tokens", Usage: "sanctum:tokens:prune"},
			{Name: "abilities:list", Description: "List all token abilities", Usage: "sanctum:abilities:list"},
			{Name: "abilities:create", Description: "Create new token ability", Usage: "sanctum:abilities:create ability-name"},
			{Name: "stats", Description: "Show Sanctum statistics", Usage: "sanctum:stats"},
			{Name: "test", Description: "Test Sanctum configuration", Usage: "sanctum:test"},
		},
		"passport": {
			{Name: "install", Description: "Install Laravel Passport", Usage: "passport:install [--uuids] [--force]"},
			{Name: "keys", Description: "Create the encryption keys for API authentication", Usage: "passport:keys [--force]"},
			{Name: "client:create", Description: "Create a new OAuth client", Usage: "passport:client:create [--personal] [--password]"},
			{Name: "client:list", Description: "List OAuth clients", Usage: "passport:client:list"},
			{Name: "client:delete", Description: "Delete an OAuth client", Usage: "passport:client:delete client-id"},
		},
		"horizon": {
			{Name: "install", Description: "Install all of the Horizon resources", Usage: "horizon:install"},
			{Name: "work", Description: "Start processing jobs for the queue as a daemon", Usage: "horizon:work"},
			{Name: "pause", Description: "Pause the master supervisor", Usage: "horizon:pause"},
			{Name: "continue", Description: "Instruct the master supervisor to continue working", Usage: "horizon:continue"},
		},
		"mail": {
			{Name: "test", Description: "Send a test email", Usage: "mail:test user@example.com [--subject='Test Email']"},
			{Name: "send", Description: "Send an email", Usage: "mail:send template recipient [--data={}]"},
			{Name: "config", Description: "Show mail configuration", Usage: "mail:config [--driver=smtp]"},
			{Name: "queue:list", Description: "List queued emails", Usage: "mail:queue:list [--status=pending]"},
			{Name: "queue:retry", Description: "Retry failed email", Usage: "mail:queue:retry email-id"},
			{Name: "queue:clear", Description: "Clear email queue", Usage: "mail:queue:clear [--failed]"},
			{Name: "templates:list", Description: "List email templates", Usage: "mail:templates:list"},
			{Name: "templates:test", Description: "Test email template", Usage: "mail:templates:test template-name"},
			{Name: "stats", Description: "Show email statistics", Usage: "mail:stats [--period=day]"},
		},
		"notification": {
			{Name: "send", Description: "Send a notification", Usage: "notification:send notification-class recipient"},
			{Name: "cleanup", Description: "Clean up old notifications", Usage: "notification:cleanup [--days=30]"},
			{Name: "stats", Description: "Show notification statistics", Usage: "notification:stats [--channel=database]"},
			{Name: "test", Description: "Test notification delivery", Usage: "notification:test notification-class"},
			{Name: "retry", Description: "Retry failed notifications", Usage: "notification:retry [notification-id]"},
			{Name: "channels", Description: "List notification channels", Usage: "notification:channels"},
			{Name: "table", Description: "Create a migration for the notifications table", Usage: "notification:table"},
		},
		"session": {
			{Name: "table", Description: "Create a migration for the session database table", Usage: "session:table"},
		},
		"storage": {
			{Name: "link", Description: "Create the symbolic links configured for the application", Usage: "storage:link [--relative] [--force]"},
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
		"package":      "Package management commands",
		"test":         "Testing commands",
		"logs":         "Log management commands",
		"model":        "Model management commands",
		"auth":         "Authentication commands",
		"sanctum":      "API authentication commands",
		"passport":     "OAuth2 authentication commands",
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
	fmt.Println("  command [options] [arguments]")
	fmt.Println()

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
