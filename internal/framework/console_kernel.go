package framework

import (
	"fmt"

	"github.com/spf13/cobra"
)

// ConsoleKernel handles console command registration and management
type ConsoleKernel struct {
	app      *Application
	commands map[string]*cobra.Command
	schedule *Schedule
}

// NewConsoleKernel creates a new console kernel instance
func NewConsoleKernel(app *Application) *ConsoleKernel {
	return &ConsoleKernel{
		app:      app,
		commands: make(map[string]*cobra.Command),
		schedule: NewSchedule(),
	}
}

// RegisterCommand registers a new console command
func (k *ConsoleKernel) RegisterCommand(name string, command *cobra.Command) {
	k.commands[name] = command
}

// GetCommand returns a registered command by name
func (k *ConsoleKernel) GetCommand(name string) *cobra.Command {
	if command, exists := k.commands[name]; exists {
		return command
	}
	return nil
}

// GetAllCommands returns all registered commands
func (k *ConsoleKernel) GetAllCommands() map[string]*cobra.Command {
	return k.commands
}

// GetCommandNames returns all registered command names
func (k *ConsoleKernel) GetCommandNames() []string {
	names := make([]string, 0, len(k.commands))
	for name := range k.commands {
		names = append(names, name)
	}
	return names
}

// GetSchedule returns the command schedule
func (k *ConsoleKernel) GetSchedule() *Schedule {
	return k.schedule
}

// Schedule defines the command schedule (Laravel-like)
type Schedule struct {
	events []*ScheduledEvent
}

// NewSchedule creates a new schedule instance
func NewSchedule() *Schedule {
	return &Schedule{
		events: make([]*ScheduledEvent, 0),
	}
}

// Command schedules a command to run
func (s *Schedule) Command(command string) *ScheduledEvent {
	event := &ScheduledEvent{
		command:    command,
		expression: "",
	}
	s.events = append(s.events, event)
	return event
}

// Call schedules a function to run
func (s *Schedule) Call(fn func()) *ScheduledEvent {
	event := &ScheduledEvent{
		callback:   fn,
		expression: "",
	}
	s.events = append(s.events, event)
	return event
}

// GetEvents returns all scheduled events
func (s *Schedule) GetEvents() []*ScheduledEvent {
	return s.events
}

// ScheduledEvent represents a scheduled command or callback
type ScheduledEvent struct {
	command    string
	callback   func()
	expression string
	timezone   string
	output     string
	onSuccess  func()
	onFailure  func()
	before     func()
	after      func()
}

// Cron sets the cron expression for the event
func (e *ScheduledEvent) Cron(expression string) *ScheduledEvent {
	e.expression = expression
	return e
}

// EveryMinute schedules the event to run every minute
func (e *ScheduledEvent) EveryMinute() *ScheduledEvent {
	e.expression = "* * * * *"
	return e
}

// EveryFiveMinutes schedules the event to run every five minutes
func (e *ScheduledEvent) EveryFiveMinutes() *ScheduledEvent {
	e.expression = "*/5 * * * *"
	return e
}

// EveryTenMinutes schedules the event to run every ten minutes
func (e *ScheduledEvent) EveryTenMinutes() *ScheduledEvent {
	e.expression = "*/10 * * * *"
	return e
}

// EveryFifteenMinutes schedules the event to run every fifteen minutes
func (e *ScheduledEvent) EveryFifteenMinutes() *ScheduledEvent {
	e.expression = "*/15 * * * *"
	return e
}

// EveryThirtyMinutes schedules the event to run every thirty minutes
func (e *ScheduledEvent) EveryThirtyMinutes() *ScheduledEvent {
	e.expression = "*/30 * * * *"
	return e
}

// Hourly schedules the event to run hourly
func (e *ScheduledEvent) Hourly() *ScheduledEvent {
	e.expression = "0 * * * *"
	return e
}

// HourlyAt schedules the event to run hourly at a specific minute
func (e *ScheduledEvent) HourlyAt(minute int) *ScheduledEvent {
	e.expression = fmt.Sprintf("%d * * * *", minute)
	return e
}

// Daily schedules the event to run daily at midnight
func (e *ScheduledEvent) Daily() *ScheduledEvent {
	e.expression = "0 0 * * *"
	return e
}

// DailyAt schedules the event to run daily at a specific time
func (e *ScheduledEvent) DailyAt(time string) *ScheduledEvent {
	// Parse time format like "13:30" and convert to cron
	// This is a simplified implementation
	e.expression = "0 0 * * *" // Default to midnight for now
	return e
}

// Weekly schedules the event to run weekly
func (e *ScheduledEvent) Weekly() *ScheduledEvent {
	e.expression = "0 0 * * 0"
	return e
}

// WeeklyOn schedules the event to run weekly on a specific day
func (e *ScheduledEvent) WeeklyOn(day int, time string) *ScheduledEvent {
	e.expression = fmt.Sprintf("0 0 * * %d", day)
	return e
}

// Monthly schedules the event to run monthly
func (e *ScheduledEvent) Monthly() *ScheduledEvent {
	e.expression = "0 0 1 * *"
	return e
}

// MonthlyOn schedules the event to run monthly on a specific day
func (e *ScheduledEvent) MonthlyOn(day int, time string) *ScheduledEvent {
	e.expression = fmt.Sprintf("0 0 %d * *", day)
	return e
}

// Quarterly schedules the event to run quarterly
func (e *ScheduledEvent) Quarterly() *ScheduledEvent {
	e.expression = "0 0 1 */3 *"
	return e
}

// Yearly schedules the event to run yearly
func (e *ScheduledEvent) Yearly() *ScheduledEvent {
	e.expression = "0 0 1 1 *"
	return e
}

// Timezone sets the timezone for the event
func (e *ScheduledEvent) Timezone(tz string) *ScheduledEvent {
	e.timezone = tz
	return e
}

// SendOutputTo sets the output file for the event
func (e *ScheduledEvent) SendOutputTo(file string) *ScheduledEvent {
	e.output = file
	return e
}

// OnSuccess sets a callback to run on successful execution
func (e *ScheduledEvent) OnSuccess(callback func()) *ScheduledEvent {
	e.onSuccess = callback
	return e
}

// OnFailure sets a callback to run on failed execution
func (e *ScheduledEvent) OnFailure(callback func()) *ScheduledEvent {
	e.onFailure = callback
	return e
}

// Before sets a callback to run before execution
func (e *ScheduledEvent) Before(callback func()) *ScheduledEvent {
	e.before = callback
	return e
}

// After sets a callback to run after execution
func (e *ScheduledEvent) After(callback func()) *ScheduledEvent {
	e.after = callback
	return e
}

// GetCommand returns the command string
func (e *ScheduledEvent) GetCommand() string {
	return e.command
}

// GetCallback returns the callback function
func (e *ScheduledEvent) GetCallback() func() {
	return e.callback
}

// GetExpression returns the cron expression
func (e *ScheduledEvent) GetExpression() string {
	return e.expression
}

// GetTimezone returns the timezone
func (e *ScheduledEvent) GetTimezone() string {
	return e.timezone
}

// GetOutput returns the output file
func (e *ScheduledEvent) GetOutput() string {
	return e.output
}
