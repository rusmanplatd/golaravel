package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// eventCmd represents the event command group
var eventCmd = &cobra.Command{
	Use:   "event",
	Short: "Event management commands",
	Long:  `Manage application events including generating event classes and listeners.`,
}

// eventGenerateCmd generates event and listener classes
var eventGenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate event and listener classes",
	Long:  `Generate event and listener classes based on registered events.`,
	RunE:  runEventGenerate,
}

// eventListCmd lists all registered events
var eventListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all registered events",
	Long:  `List all registered events and their listeners.`,
	RunE:  runEventList,
}

// eventClearCmd clears event cache
var eventClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear the event cache",
	Long:  `Clear the event cache to force reloading of events and listeners.`,
	RunE:  runEventClear,
}

// eventCacheCmd caches events for better performance
var eventCacheCmd = &cobra.Command{
	Use:   "cache",
	Short: "Cache events for better performance",
	Long:  `Cache events and listeners for improved application performance.`,
	RunE:  runEventCache,
}

// eventTestCmd tests event firing
var eventTestCmd = &cobra.Command{
	Use:   "test [event]",
	Short: "Test firing a specific event",
	Long:  `Test firing a specific event to verify listeners are working correctly.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runEventTest,
}

func init() {
	// Add event commands
	eventCmd.AddCommand(eventGenerateCmd)
	eventCmd.AddCommand(eventListCmd)
	eventCmd.AddCommand(eventClearCmd)
	eventCmd.AddCommand(eventCacheCmd)
	eventCmd.AddCommand(eventTestCmd)

	// Add flags for event:generate
	eventGenerateCmd.Flags().BoolP("force", "f", false, "Overwrite existing files")
	eventGenerateCmd.Flags().StringP("path", "p", "app/events", "Path to generate events")
	eventGenerateCmd.Flags().StringP("listener-path", "l", "app/listeners", "Path to generate listeners")
	eventGenerateCmd.Flags().BoolP("sync", "s", false, "Generate synchronous listeners only")

	// Add flags for event:list
	eventListCmd.Flags().BoolP("listeners", "l", false, "Show detailed listener information")
	eventListCmd.Flags().StringP("filter", "f", "", "Filter events by name pattern")
	eventListCmd.Flags().BoolP("json", "j", false, "Output in JSON format")
	eventListCmd.Flags().BoolP("count", "c", false, "Show listener count only")

	// Add flags for event:cache
	eventCacheCmd.Flags().BoolP("force", "f", false, "Force cache regeneration")

	// Add flags for event:test
	eventTestCmd.Flags().StringSliceP("data", "d", []string{}, "Event data (key=value pairs)")
	eventTestCmd.Flags().BoolP("async", "a", false, "Fire event asynchronously")
	eventTestCmd.Flags().IntP("timeout", "t", 30, "Timeout for async events in seconds")
}

func runEventGenerate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	eventPath, _ := cmd.Flags().GetString("path")
	listenerPath, _ := cmd.Flags().GetString("listener-path")
	syncOnly, _ := cmd.Flags().GetBool("sync")

	if verbose {
		printInfo("Generating event and listener classes...")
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

	// Get registered events
	events := getRegisteredEvents()

	if len(events) == 0 {
		printInfo("No events found to generate")
		return nil
	}

	// Create directories
	if err := os.MkdirAll(eventPath, 0755); err != nil {
		printError(fmt.Sprintf("Failed to create events directory: %v", err))
		return err
	}

	if err := os.MkdirAll(listenerPath, 0755); err != nil {
		printError(fmt.Sprintf("Failed to create listeners directory: %v", err))
		return err
	}

	generatedEvents := 0
	generatedListeners := 0

	for _, event := range events {
		// Generate event class
		eventFile := filepath.Join(eventPath, event.Name+".go")
		if !force && fileExists(eventFile) {
			if verbose {
				printInfo(fmt.Sprintf("Skipping event %s (already exists)", event.Name))
			}
		} else {
			if err := generateEventClass(event, eventFile); err != nil {
				printError(fmt.Sprintf("Failed to generate event %s: %v", event.Name, err))
			} else {
				if verbose {
					printSuccess(fmt.Sprintf("Generated event: %s", eventFile))
				}
				generatedEvents++
			}
		}

		// Generate listeners
		for _, listener := range event.Listeners {
			if syncOnly && listener.Async {
				continue
			}

			listenerFile := filepath.Join(listenerPath, listener.Name+".go")
			if !force && fileExists(listenerFile) {
				if verbose {
					printInfo(fmt.Sprintf("Skipping listener %s (already exists)", listener.Name))
				}
			} else {
				if err := generateListenerClass(listener, listenerFile, event.Name); err != nil {
					printError(fmt.Sprintf("Failed to generate listener %s: %v", listener.Name, err))
				} else {
					if verbose {
						printSuccess(fmt.Sprintf("Generated listener: %s", listenerFile))
					}
					generatedListeners++
				}
			}
		}
	}

	printSuccess(fmt.Sprintf("Generation completed. Events: %d, Listeners: %d", generatedEvents, generatedListeners))
	return nil
}

func runEventList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	showListeners, _ := cmd.Flags().GetBool("listeners")
	filter, _ := cmd.Flags().GetString("filter")
	jsonOutput, _ := cmd.Flags().GetBool("json")
	countOnly, _ := cmd.Flags().GetBool("count")

	if verbose {
		printInfo("Loading registered events...")
	}

	// Get registered events
	events := getRegisteredEvents()

	// Filter events if needed
	if filter != "" {
		events = filterEventsByPattern(events, filter)
	}

	if len(events) == 0 {
		printInfo("No events found")
		return nil
	}

	if countOnly {
		totalListeners := 0
		for _, event := range events {
			totalListeners += len(event.Listeners)
		}
		fmt.Printf("Events: %d, Listeners: %d\n", len(events), totalListeners)
		return nil
	}

	if jsonOutput {
		return outputEventsAsJSON(events, showListeners)
	}

	// Display events in table format
	printInfo("Registered Events:")
	printInfo(strings.Repeat("-", 80))

	for _, event := range events {
		fmt.Printf("Event: %s\n", event.Name)
		fmt.Printf("Description: %s\n", event.Description)
		fmt.Printf("Package: %s\n", event.Package)
		fmt.Printf("Listeners: %d\n", len(event.Listeners))

		if showListeners && len(event.Listeners) > 0 {
			fmt.Println("  Listeners:")
			for _, listener := range event.Listeners {
				asyncInfo := ""
				if listener.Async {
					asyncInfo = " (async)"
				}
				fmt.Printf("    - %s%s\n", listener.Name, asyncInfo)
				if listener.Description != "" {
					fmt.Printf("      %s\n", listener.Description)
				}
			}
		}

		fmt.Println(strings.Repeat("-", 80))
	}

	printSuccess(fmt.Sprintf("Listed %d events", len(events)))
	return nil
}

func runEventClear(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Clearing event cache...")
	}

	// Clear event cache directory
	cacheDir := filepath.Join("storage", "framework", "cache", "events")
	if err := os.RemoveAll(cacheDir); err != nil {
		printError(fmt.Sprintf("Failed to clear event cache: %v", err))
		return err
	}

	// Recreate cache directory
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		printError(fmt.Sprintf("Failed to recreate event cache directory: %v", err))
		return err
	}

	printSuccess("Event cache cleared successfully")
	return nil
}

func runEventCache(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")

	if verbose {
		printInfo("Caching events...")
	}

	// Create cache directory
	cacheDir := filepath.Join("storage", "framework", "cache", "events")
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		printError(fmt.Sprintf("Failed to create cache directory: %v", err))
		return err
	}

	// Get registered events
	events := getRegisteredEvents()

	// Cache events
	cacheFile := filepath.Join(cacheDir, "events.cache")
	if !force && fileExists(cacheFile) {
		printInfo("Event cache already exists (use --force to regenerate)")
		return nil
	}

	// Create cache content
	cacheContent := generateEventCache(events)
	if err := os.WriteFile(cacheFile, []byte(cacheContent), 0644); err != nil {
		printError(fmt.Sprintf("Failed to write event cache: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Cached %d events successfully", len(events)))
	return nil
}

func runEventTest(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	eventName := args[0]
	eventData, _ := cmd.Flags().GetStringSlice("data")
	async, _ := cmd.Flags().GetBool("async")
	timeout, _ := cmd.Flags().GetInt("timeout")

	if verbose {
		printInfo(fmt.Sprintf("Testing event: %s", eventName))
	}

	// Parse event data
	data := make(map[string]string)
	for _, pair := range eventData {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) == 2 {
			data[parts[0]] = parts[1]
		}
	}

	// Get registered events
	events := getRegisteredEvents()

	// Find the event
	var targetEvent *RegisteredEvent
	for _, event := range events {
		if event.Name == eventName {
			targetEvent = &event
			break
		}
	}

	if targetEvent == nil {
		printError(fmt.Sprintf("Event '%s' not found", eventName))
		return fmt.Errorf("event not found")
	}

	printInfo(fmt.Sprintf("Firing event: %s", targetEvent.Name))
	if len(data) > 0 {
		printInfo("Event data:")
		for key, value := range data {
			fmt.Printf("  %s: %s\n", key, value)
		}
	}

	// Fire the event
	start := time.Now()
	err := fireTestEvent(*targetEvent, data, async, timeout)
	duration := time.Since(start)

	if err != nil {
		printError(fmt.Sprintf("Event failed after %v: %v", duration, err))
		return err
	}

	printSuccess(fmt.Sprintf("Event fired successfully in %v", duration))
	printInfo(fmt.Sprintf("Triggered %d listeners", len(targetEvent.Listeners)))

	return nil
}

// RegisteredEvent represents a registered event
type RegisteredEvent struct {
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Package     string               `json:"package"`
	Listeners   []RegisteredListener `json:"listeners"`
}

// RegisteredListener represents a registered event listener
type RegisteredListener struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Package     string `json:"package"`
	Async       bool   `json:"async"`
	Priority    int    `json:"priority"`
}

// Helper functions
func getRegisteredEvents() []RegisteredEvent {
	// TODO: In a real implementation, this would scan for registered events
	// For now, return some example events
	return []RegisteredEvent{
		{
			Name:        "UserRegistered",
			Description: "Fired when a new user registers",
			Package:     "app/events",
			Listeners: []RegisteredListener{
				{
					Name:        "SendWelcomeEmail",
					Description: "Send welcome email to new user",
					Package:     "app/listeners",
					Async:       true,
					Priority:    0,
				},
				{
					Name:        "CreateUserProfile",
					Description: "Create user profile record",
					Package:     "app/listeners",
					Async:       false,
					Priority:    1,
				},
			},
		},
		{
			Name:        "OrderPlaced",
			Description: "Fired when an order is placed",
			Package:     "app/events",
			Listeners: []RegisteredListener{
				{
					Name:        "SendOrderConfirmation",
					Description: "Send order confirmation email",
					Package:     "app/listeners",
					Async:       true,
					Priority:    0,
				},
				{
					Name:        "UpdateInventory",
					Description: "Update product inventory",
					Package:     "app/listeners",
					Async:       false,
					Priority:    1,
				},
				{
					Name:        "ProcessPayment",
					Description: "Process order payment",
					Package:     "app/listeners",
					Async:       false,
					Priority:    2,
				},
			},
		},
		{
			Name:        "UserLoggedIn",
			Description: "Fired when a user logs in",
			Package:     "app/events",
			Listeners: []RegisteredListener{
				{
					Name:        "UpdateLastLogin",
					Description: "Update user last login timestamp",
					Package:     "app/listeners",
					Async:       false,
					Priority:    0,
				},
				{
					Name:        "LogLoginActivity",
					Description: "Log user login activity",
					Package:     "app/listeners",
					Async:       true,
					Priority:    1,
				},
			},
		},
	}
}

func filterEventsByPattern(events []RegisteredEvent, pattern string) []RegisteredEvent {
	var filtered []RegisteredEvent
	for _, event := range events {
		if strings.Contains(strings.ToLower(event.Name), strings.ToLower(pattern)) ||
			strings.Contains(strings.ToLower(event.Description), strings.ToLower(pattern)) {
			filtered = append(filtered, event)
		}
	}
	return filtered
}

func outputEventsAsJSON(events []RegisteredEvent, showListeners bool) error {
	// TODO: In a real implementation, would use proper JSON marshaling
	fmt.Println("[")
	for i, event := range events {
		fmt.Printf("  {")
		fmt.Printf(`"name": "%s", `, event.Name)
		fmt.Printf(`"description": "%s", `, event.Description)
		fmt.Printf(`"package": "%s", `, event.Package)
		fmt.Printf(`"listener_count": %d`, len(event.Listeners))

		if showListeners {
			fmt.Printf(`, "listeners": [`)
			for j, listener := range event.Listeners {
				fmt.Printf("{")
				fmt.Printf(`"name": "%s", `, listener.Name)
				fmt.Printf(`"description": "%s", `, listener.Description)
				fmt.Printf(`"package": "%s", `, listener.Package)
				fmt.Printf(`"async": %t, `, listener.Async)
				fmt.Printf(`"priority": %d`, listener.Priority)
				fmt.Printf("}")
				if j < len(event.Listeners)-1 {
					fmt.Printf(",")
				}
			}
			fmt.Printf("]")
		}

		fmt.Printf("}")
		if i < len(events)-1 {
			fmt.Printf(",")
		}
		fmt.Println()
	}
	fmt.Println("]")
	return nil
}

func generateEventClass(event RegisteredEvent, filename string) error {
	content := fmt.Sprintf(`package events

import (
	"time"
)

// %s represents the %s event
type %s struct {
	// Add event properties here
	Timestamp time.Time
	UserID    string
	Data      map[string]interface{}
}

// NewUserRegistered creates a new %s event
func New%s(userID string, data map[string]interface{}) *%s {
	return &%s{
		Timestamp: time.Now(),
		UserID:    userID,
		Data:      data,
	}
}

// GetName returns the event name
func (e *%s) GetName() string {
	return "%s"
}

// GetData returns the event data
func (e *%s) GetData() map[string]interface{} {
	return e.Data
}

// GetTimestamp returns when the event occurred
func (e *%s) GetTimestamp() time.Time {
	return e.Timestamp
}
`, event.Name, event.Description, event.Name, event.Name, event.Name, event.Name, event.Name, event.Name, event.Name, event.Name, event.Name)

	return os.WriteFile(filename, []byte(content), 0644)
}

func generateListenerClass(listener RegisteredListener, filename, eventName string) error {
	asyncSuffix := ""
	if listener.Async {
		asyncSuffix = "Async"
	}

	content := fmt.Sprintf(`package listeners

import (
	"fmt"
	"log"

	"yourproject/app/events"
)

// %s handles the %s event
type %s struct {
	// Add listener dependencies here
}

// New%s creates a new %s listener
func New%s() *%s {
	return &%s{}
}

// Handle%s handles the %s event
func (l *%s) Handle%s(event *events.%s) error {
	// Add your listener logic here
	log.Printf("Handling %s event for user: %%s", event.UserID)
	
	// Example implementation
	fmt.Printf("Listener %s executed for event %s\\n", "%s", event.GetName())
	
	return nil
}

// ShouldQueue returns whether this listener should be queued
func (l *%s) ShouldQueue() bool {
	return %t
}

// GetPriority returns the listener priority
func (l *%s) GetPriority() int {
	return %d
}
`, listener.Name, listener.Description, listener.Name, listener.Name, listener.Name, listener.Name, listener.Name, listener.Name, asyncSuffix, eventName, listener.Name, asyncSuffix, eventName, eventName, listener.Name, eventName, listener.Name, listener.Name, listener.Async, listener.Name, listener.Priority)

	return os.WriteFile(filename, []byte(content), 0644)
}

func generateEventCache(events []RegisteredEvent) string {
	content := "// Auto-generated event cache\n"
	content += "// Do not edit this file manually\n\n"
	content += fmt.Sprintf("// Generated at: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	content += "package cache\n\n"
	content += "var RegisteredEvents = map[string][]string{\n"

	for _, event := range events {
		content += fmt.Sprintf("\t\"%s\": {\n", event.Name)
		for _, listener := range event.Listeners {
			content += fmt.Sprintf("\t\t\"%s\",\n", listener.Name)
		}
		content += "\t},\n"
	}

	content += "}\n"
	return content
}

func fireTestEvent(event RegisteredEvent, data map[string]string, async bool, timeout int) error {
	// TODO: In a real implementation, this would fire the actual event
	// For now, simulate event firing
	fmt.Printf("Firing event: %s\n", event.Name)

	for _, listener := range event.Listeners {
		if async && listener.Async {
			fmt.Printf("  -> Queuing async listener: %s\n", listener.Name)
		} else {
			fmt.Printf("  -> Executing sync listener: %s\n", listener.Name)
		}

		// Simulate listener execution
		time.Sleep(50 * time.Millisecond)
	}

	return nil
}

func fileExists(filename string) bool {
	_, err := os.Stat(filename)
	return !os.IsNotExist(err)
}
