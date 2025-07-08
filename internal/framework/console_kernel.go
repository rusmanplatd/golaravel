package framework

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// ConsoleKernel handles console commands and scheduling
type ConsoleKernel struct {
	app      *Application
	commands map[string]Command
	cobra    *cobra.Command
	schedule *Schedule
}

// Command interface for Laravel-style commands
type Command interface {
	// GetSignature returns the command signature (Laravel-style)
	GetSignature() string

	// GetDescription returns the command description
	GetDescription() string

	// Handle executes the command
	Handle() error

	// SetApplication sets the application instance
	SetApplication(app *Application)

	// GetApplication returns the application instance
	GetApplication() *Application
}

// BaseCommand provides common functionality for commands
type BaseCommand struct {
	app         *Application
	signature   string
	description string
	arguments   map[string]interface{}
	options     map[string]interface{}
}

// NewBaseCommand creates a new base command
func NewBaseCommand(signature, description string) *BaseCommand {
	return &BaseCommand{
		signature:   signature,
		description: description,
		arguments:   make(map[string]interface{}),
		options:     make(map[string]interface{}),
	}
}

// GetSignature returns the command signature
func (c *BaseCommand) GetSignature() string {
	return c.signature
}

// GetDescription returns the command description
func (c *BaseCommand) GetDescription() string {
	return c.description
}

// SetApplication sets the application instance
func (c *BaseCommand) SetApplication(app *Application) {
	c.app = app
}

// GetApplication returns the application instance
func (c *BaseCommand) GetApplication() *Application {
	return c.app
}

// Handle default implementation - should be overridden
func (c *BaseCommand) Handle() error {
	return fmt.Errorf("command handle method not implemented")
}

// Helper methods for commands

// Argument gets a command argument
func (c *BaseCommand) Argument(name string) interface{} {
	return c.arguments[name]
}

// Option gets a command option
func (c *BaseCommand) Option(name string) interface{} {
	return c.options[name]
}

// Ask prompts the user for input
func (c *BaseCommand) Ask(question string) (string, error) {
	fmt.Print(question + " ")
	var answer string
	_, err := fmt.Scanln(&answer)
	return answer, err
}

// Confirm prompts the user for confirmation
func (c *BaseCommand) Confirm(question string) bool {
	answer, err := c.Ask(question + " (y/N)")
	if err != nil {
		return false
	}
	return strings.ToLower(answer) == "y" || strings.ToLower(answer) == "yes"
}

// Info displays an info message
func (c *BaseCommand) Info(message string) {
	fmt.Printf("ℹ️  %s\n", message)
}

// Error displays an error message
func (c *BaseCommand) Error(message string) {
	fmt.Printf("❌ %s\n", message)
}

// Warn displays a warning message
func (c *BaseCommand) Warn(message string) {
	fmt.Printf("⚠️  %s\n", message)
}

// Success displays a success message
func (c *BaseCommand) Success(message string) {
	fmt.Printf("✅ %s\n", message)
}

// Line displays a plain message
func (c *BaseCommand) Line(message string) {
	fmt.Println(message)
}

// Table displays data in a table format
func (c *BaseCommand) Table(headers []string, rows [][]string) {
	// Simple table implementation
	// Calculate column widths
	colWidths := make([]int, len(headers))
	for i, header := range headers {
		colWidths[i] = len(header)
	}

	for _, row := range rows {
		for i, cell := range row {
			if i < len(colWidths) && len(cell) > colWidths[i] {
				colWidths[i] = len(cell)
			}
		}
	}

	// Print header
	for i, header := range headers {
		fmt.Printf("%-*s", colWidths[i]+2, header)
	}
	fmt.Println()

	// Print separator
	for i := range headers {
		fmt.Printf("%s", strings.Repeat("-", colWidths[i]+2))
	}
	fmt.Println()

	// Print rows
	for _, row := range rows {
		for i, cell := range row {
			if i < len(colWidths) {
				fmt.Printf("%-*s", colWidths[i]+2, cell)
			}
		}
		fmt.Println()
	}
}

// ProgressBar creates a simple progress bar
func (c *BaseCommand) ProgressBar(total int) *ProgressBar {
	return &ProgressBar{
		total:   total,
		current: 0,
		width:   50,
	}
}

// ProgressBar represents a console progress bar
type ProgressBar struct {
	total   int
	current int
	width   int
}

// Advance advances the progress bar
func (p *ProgressBar) Advance(step int) {
	p.current += step
	if p.current > p.total {
		p.current = p.total
	}
	p.display()
}

// Finish completes the progress bar
func (p *ProgressBar) Finish() {
	p.current = p.total
	p.display()
	fmt.Println()
}

// display renders the progress bar
func (p *ProgressBar) display() {
	percent := float64(p.current) / float64(p.total)
	filled := int(percent * float64(p.width))

	bar := strings.Repeat("█", filled) + strings.Repeat("░", p.width-filled)
	fmt.Printf("\r[%s] %d/%d (%.1f%%)", bar, p.current, p.total, percent*100)
}

// NewConsoleKernel creates a new console kernel
func NewConsoleKernel(app *Application) *ConsoleKernel {
	return &ConsoleKernel{
		app:      app,
		commands: make(map[string]Command),
		schedule: NewSchedule(),
	}
}

// RegisterCommand registers a command with the kernel
func (k *ConsoleKernel) RegisterCommand(command Command) error {
	command.SetApplication(k.app)

	// Parse the Laravel-style signature
	signature := command.GetSignature()
	cobraCmd, err := k.parseSignature(signature, command)
	if err != nil {
		return fmt.Errorf("failed to parse command signature '%s': %w", signature, err)
	}

	// Store the command
	k.commands[cobraCmd.Use] = command

	// Add to cobra if we have a root command
	if k.cobra != nil {
		k.cobra.AddCommand(cobraCmd)
	}

	return nil
}

// parseSignature parses a Laravel-style command signature into a cobra command
func (k *ConsoleKernel) parseSignature(signature string, command Command) (*cobra.Command, error) {
	// Parse signature like: "make:controller {name} {--resource} {--api}"
	parts := strings.Fields(signature)
	if len(parts) == 0 {
		return nil, fmt.Errorf("empty signature")
	}

	commandName := parts[0]

	cobraCmd := &cobra.Command{
		Use:   commandName,
		Short: command.GetDescription(),
		RunE: func(cmd *cobra.Command, args []string) error {
			// Set arguments and options in the command
			if baseCmd, ok := command.(*BaseCommand); ok {
				// Parse arguments
				for i, arg := range args {
					baseCmd.arguments[fmt.Sprintf("arg%d", i)] = arg
				}

				// Parse flags
				cmd.Flags().VisitAll(func(flag *pflag.Flag) {
					if flag.Changed {
						baseCmd.options[flag.Name] = flag.Value.String()
					}
				})
			}

			return command.Handle()
		},
	}

	// Parse arguments and options from signature
	for i := 1; i < len(parts); i++ {
		part := parts[i]
		if strings.HasPrefix(part, "{") && strings.HasSuffix(part, "}") {
			// Remove braces
			param := strings.Trim(part, "{}")

			if strings.HasPrefix(param, "--") {
				// Option/flag
				optionName := strings.TrimPrefix(param, "--")
				if strings.Contains(optionName, "=") {
					// Option with value
					nameValue := strings.SplitN(optionName, "=", 2)
					cobraCmd.Flags().String(nameValue[0], nameValue[1], "")
				} else {
					// Boolean flag
					cobraCmd.Flags().Bool(optionName, false, "")
				}
			} else {
				// Argument - cobra handles these automatically
				// We'll just document them in the usage
			}
		}
	}

	return cobraCmd, nil
}

// SetRootCommand sets the root cobra command for adding subcommands
func (k *ConsoleKernel) SetRootCommand(cmd *cobra.Command) {
	k.cobra = cmd
}

// GetCommands returns all registered commands
func (k *ConsoleKernel) GetCommands() map[string]Command {
	return k.commands
}

// Schedule returns the command scheduler
func (k *ConsoleKernel) Schedule() *Schedule {
	return k.schedule
}

// Schedule represents a command scheduler
type Schedule struct {
	events []ScheduledEvent
}

// ScheduledEvent represents a scheduled command
type ScheduledEvent struct {
	command    string
	expression string
	callback   func() error
	timezone   *time.Location
}

// NewSchedule creates a new schedule
func NewSchedule() *Schedule {
	return &Schedule{
		events: make([]ScheduledEvent, 0),
	}
}

// Command schedules a command to run
func (s *Schedule) Command(command string) *ScheduledEvent {
	event := ScheduledEvent{
		command:  command,
		timezone: time.Local,
	}
	s.events = append(s.events, event)
	return &s.events[len(s.events)-1]
}

// Call schedules a callback to run
func (s *Schedule) Call(callback func() error) *ScheduledEvent {
	event := ScheduledEvent{
		callback: callback,
		timezone: time.Local,
	}
	s.events = append(s.events, event)
	return &s.events[len(s.events)-1]
}

// Cron sets the cron expression for the event
func (e *ScheduledEvent) Cron(expression string) *ScheduledEvent {
	e.expression = expression
	return e
}

// Daily schedules the event to run daily
func (e *ScheduledEvent) Daily() *ScheduledEvent {
	e.expression = "0 0 * * *"
	return e
}

// Hourly schedules the event to run hourly
func (e *ScheduledEvent) Hourly() *ScheduledEvent {
	e.expression = "0 * * * *"
	return e
}

// EveryMinute schedules the event to run every minute
func (e *ScheduledEvent) EveryMinute() *ScheduledEvent {
	e.expression = "* * * * *"
	return e
}

// At schedules the event to run at a specific time
func (e *ScheduledEvent) At(time string) *ScheduledEvent {
	// Parse time like "14:30" and convert to cron
	parts := strings.Split(time, ":")
	if len(parts) == 2 {
		e.expression = fmt.Sprintf("0 %s %s * * *", parts[1], parts[0])
	}
	return e
}

// Timezone sets the timezone for the event
func (e *ScheduledEvent) Timezone(tz string) *ScheduledEvent {
	if loc, err := time.LoadLocation(tz); err == nil {
		e.timezone = loc
	}
	return e
}

// GetEvents returns all scheduled events
func (s *Schedule) GetEvents() []ScheduledEvent {
	return s.events
}

// RunDue runs all events that are due
func (s *Schedule) RunDue() error {
	now := time.Now()

	for _, event := range s.events {
		if s.isDue(event, now) {
			if event.callback != nil {
				if err := event.callback(); err != nil {
					return fmt.Errorf("scheduled callback failed: %w", err)
				}
			} else if event.command != "" {
				// Execute command - this would need to be implemented
				// based on how commands are executed in the application
				fmt.Printf("Running scheduled command: %s\n", event.command)
			}
		}
	}

	return nil
}

// isDue checks if an event is due to run
func (s *Schedule) isDue(event ScheduledEvent, now time.Time) bool {
	// Simple cron expression parsing - in a real implementation,
	// you'd use a proper cron library like github.com/robfig/cron

	if event.expression == "" {
		return false
	}

	// Convert time to event timezone
	eventTime := now.In(event.timezone)

	// Basic cron parsing for common patterns
	switch event.expression {
	case "* * * * *": // Every minute
		return true
	case "0 * * * *": // Every hour
		return eventTime.Minute() == 0
	case "0 0 * * *": // Daily at midnight
		return eventTime.Hour() == 0 && eventTime.Minute() == 0
	default:
		// For more complex expressions, you'd parse the full cron syntax
		return false
	}
}
