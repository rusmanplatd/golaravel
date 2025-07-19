package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/rusman-plat-d/golaravel/internal/framework"
)

// Schedule command group
var scheduleCmd = &cobra.Command{
	Use:   "schedule",
	Short: "Task scheduling commands",
	Long:  `Manage scheduled tasks similar to Laravel's task scheduler.`,
}

// schedule:run command
var scheduleRunCmd = &cobra.Command{
	Use:   "run",
	Short: "Run all due scheduled tasks",
	Long:  `Run all scheduled tasks that are due to be executed.`,
	RunE:  runScheduleRun,
}

// schedule:work command
var scheduleWorkCmd = &cobra.Command{
	Use:   "work",
	Short: "Start the schedule worker daemon",
	Long:  `Start the schedule worker daemon that continuously checks for and runs due scheduled tasks.`,
	RunE:  runScheduleWork,
}

// schedule:list command
var scheduleListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all scheduled tasks",
	Long:  `List all registered scheduled tasks with their schedules and next run times.`,
	RunE:  runScheduleList,
}

// schedule:clear-cache command
var scheduleClearCacheCmd = &cobra.Command{
	Use:   "clear-cache",
	Short: "Clear the schedule cache",
	Long:  `Clear the schedule cache to force reloading of scheduled tasks.`,
	RunE:  runScheduleClearCache,
}

// schedule:test command
var scheduleTestCmd = &cobra.Command{
	Use:   "test [task]",
	Short: "Test a specific scheduled task",
	Long:  `Test a specific scheduled task by running it immediately.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runScheduleTest,
}

// schedule:finish command (internal use)
var scheduleFinishCmd = &cobra.Command{
	Use:   "finish [id] [code]",
	Short: "Handle the completion of a scheduled command",
	Long:  `Internal command to handle the completion of a scheduled command.`,
	Args:  cobra.RangeArgs(1, 2),
	RunE:  runScheduleFinish,
}

func init() {
	scheduleCmd.AddCommand(scheduleRunCmd)
	scheduleCmd.AddCommand(scheduleWorkCmd)
	scheduleCmd.AddCommand(scheduleListCmd)
	scheduleCmd.AddCommand(scheduleClearCacheCmd)
	scheduleCmd.AddCommand(scheduleTestCmd)
	scheduleCmd.AddCommand(scheduleFinishCmd)

	// Add flags for schedule:run
	scheduleRunCmd.Flags().BoolP("force", "f", false, "Force run tasks even if already running")
	scheduleRunCmd.Flags().StringP("only", "o", "", "Run only specific task(s) (comma-separated)")
	scheduleRunCmd.Flags().StringP("except", "e", "", "Skip specific task(s) (comma-separated)")
	scheduleRunCmd.Flags().BoolP("dry-run", "d", false, "Show what would run without executing")

	// Add flags for schedule:work
	scheduleWorkCmd.Flags().IntP("sleep", "s", 60, "Number of seconds to sleep between checks")
	scheduleWorkCmd.Flags().IntP("timeout", "t", 300, "Maximum execution time for tasks in seconds")
	scheduleWorkCmd.Flags().BoolP("daemon", "", true, "Run as daemon process")
	scheduleWorkCmd.Flags().StringP("pidfile", "p", "", "Path to PID file for daemon mode")

	// Add flags for schedule:list
	scheduleListCmd.Flags().BoolP("timezone", "z", false, "Show timezone information")
	scheduleListCmd.Flags().StringP("filter", "f", "", "Filter tasks by name pattern")
	scheduleListCmd.Flags().BoolP("next", "n", false, "Show next run times")
	scheduleListCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for schedule:test
	scheduleTestCmd.Flags().BoolP("verbose", "v", false, "Show detailed output")
	scheduleTestCmd.Flags().IntP("timeout", "t", 300, "Task timeout in seconds")
}

// ScheduledTask represents a scheduled task
type ScheduledTask struct {
	Name        string    `json:"name"`
	Command     string    `json:"command"`
	Schedule    string    `json:"schedule"`
	Description string    `json:"description"`
	Timezone    string    `json:"timezone"`
	NextRun     time.Time `json:"next_run"`
	LastRun     time.Time `json:"last_run,omitempty"`
	Status      string    `json:"status"`
}

// ScheduleManager manages scheduled tasks
type ScheduleManager struct {
	tasks    []ScheduledTask
	timezone *time.Location
	mutex    sync.RWMutex
}

func runScheduleRun(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	only, _ := cmd.Flags().GetString("only")
	except, _ := cmd.Flags().GetString("except")
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	if verbose {
		printInfo("Running scheduled tasks...")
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

	// Get scheduled tasks
	tasks := getScheduledTasks()

	// Filter tasks
	if only != "" {
		onlyTasks := strings.Split(only, ",")
		tasks = filterTasksByName(tasks, onlyTasks, true)
	}

	if except != "" {
		exceptTasks := strings.Split(except, ",")
		tasks = filterTasksByName(tasks, exceptTasks, false)
	}

	// Find due tasks
	dueTasks := findDueTasks(tasks)

	if len(dueTasks) == 0 {
		printInfo("No scheduled tasks are due to run")
		return nil
	}

	if dryRun {
		printInfo("Dry run mode - showing tasks that would run:")
		for _, task := range dueTasks {
			printInfo(fmt.Sprintf("  - %s (next: %s)", task.Name, task.NextRun.Format("2006-01-02 15:04:05")))
		}
		return nil
	}

	// Run due tasks
	executed := 0
	failed := 0

	for _, task := range dueTasks {
		if verbose {
			printInfo(fmt.Sprintf("Running task: %s", task.Name))
		}

		if err := runScheduledTask(task, force); err != nil {
			printError(fmt.Sprintf("Task %s failed: %v", task.Name, err))
			failed++
		} else {
			if verbose {
				printSuccess(fmt.Sprintf("Task %s completed successfully", task.Name))
			}
			executed++
		}
	}

	printSuccess(fmt.Sprintf("Schedule run completed. Executed: %d, Failed: %d", executed, failed))
	return nil
}

func runScheduleWork(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	sleep, _ := cmd.Flags().GetInt("sleep")
	timeout, _ := cmd.Flags().GetInt("timeout")
	pidfile, _ := cmd.Flags().GetString("pidfile")

	if verbose {
		printInfo("Starting schedule worker...")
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

	// Write PID file if specified
	if pidfile != "" {
		if err := writePIDFile(pidfile); err != nil {
			printError(fmt.Sprintf("Failed to write PID file: %v", err))
			return err
		}
		defer removePIDFile(pidfile)
	}

	// Set up signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		printInfo("Received shutdown signal, stopping schedule worker...")
		cancel()
	}()

	printSuccess("Schedule worker started")
	if verbose {
		printInfo(fmt.Sprintf("Checking for due tasks every %d seconds", sleep))
		printInfo(fmt.Sprintf("Task timeout: %d seconds", timeout))
	}

	// Main worker loop
	ticker := time.NewTicker(time.Duration(sleep) * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			printInfo("Schedule worker stopped")
			return nil
		case <-ticker.C:
			if err := runDueTasksWithTimeout(timeout, verbose); err != nil {
				printError(fmt.Sprintf("Error running scheduled tasks: %v", err))
			}
		}
	}
}

func runScheduleList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	showTimezone, _ := cmd.Flags().GetBool("timezone")
	filter, _ := cmd.Flags().GetString("filter")
	showNext, _ := cmd.Flags().GetBool("next")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Loading scheduled tasks...")
	}

	// Get scheduled tasks
	tasks := getScheduledTasks()

	// Filter tasks if needed
	if filter != "" {
		tasks = filterTasksByPattern(tasks, filter)
	}

	if len(tasks) == 0 {
		printInfo("No scheduled tasks found")
		return nil
	}

	if jsonOutput {
		return outputTasksAsJSON(tasks, showNext, showTimezone)
	}

	// Display tasks in table format
	printInfo("Scheduled Tasks:")
	printInfo(strings.Repeat("-", 80))

	for _, task := range tasks {
		fmt.Printf("Name: %s\n", task.Name)
		fmt.Printf("Command: %s\n", task.Command)
		fmt.Printf("Schedule: %s\n", task.Schedule)
		fmt.Printf("Description: %s\n", task.Description)

		if showNext {
			fmt.Printf("Next Run: %s\n", task.NextRun.Format("2006-01-02 15:04:05"))
		}

		if showTimezone {
			fmt.Printf("Timezone: %s\n", task.Timezone)
		}

		fmt.Printf("Status: %s\n", getTaskStatus(task))
		fmt.Println(strings.Repeat("-", 80))
	}

	printSuccess(fmt.Sprintf("Listed %d scheduled tasks", len(tasks)))
	return nil
}

func runScheduleClearCache(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Clearing schedule cache...")
	}

	// Clear schedule cache directory
	cacheDir := filepath.Join("storage", "framework", "cache", "schedule")
	if err := os.RemoveAll(cacheDir); err != nil {
		printError(fmt.Sprintf("Failed to clear schedule cache: %v", err))
		return err
	}

	// Recreate cache directory
	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		printError(fmt.Sprintf("Failed to recreate schedule cache directory: %v", err))
		return err
	}

	printSuccess("Schedule cache cleared successfully")
	return nil
}

func runScheduleTest(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	taskName := args[0]
	timeout, _ := cmd.Flags().GetInt("timeout")

	if verbose {
		printInfo(fmt.Sprintf("Testing scheduled task: %s", taskName))
	}

	// Get scheduled tasks
	tasks := getScheduledTasks()

	// Find the specific task
	var targetTask *ScheduledTask
	for _, task := range tasks {
		if task.Name == taskName {
			targetTask = &task
			break
		}
	}

	if targetTask == nil {
		printError(fmt.Sprintf("Scheduled task '%s' not found", taskName))
		return fmt.Errorf("task not found")
	}

	printInfo(fmt.Sprintf("Running task: %s", targetTask.Name))
	printInfo(fmt.Sprintf("Command: %s", targetTask.Command))
	printInfo(fmt.Sprintf("Schedule: %s", targetTask.Schedule))

	// Run the task with timeout
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
	defer cancel()

	start := time.Now()
	err := runScheduledTaskWithContext(ctx, *targetTask)
	duration := time.Since(start)

	if err != nil {
		printError(fmt.Sprintf("Task failed after %v: %v", duration, err))
		return err
	}

	printSuccess(fmt.Sprintf("Task completed successfully in %v", duration))
	return nil
}

func runScheduleFinish(cmd *cobra.Command, args []string) error {
	taskID := args[0]
	exitCode := 0

	if len(args) > 1 {
		var err error
		exitCode, err = strconv.Atoi(args[1])
		if err != nil {
			printError(fmt.Sprintf("Invalid exit code: %v", err))
			return err
		}
	}

	// Record task completion
	manager := NewScheduleManager()
	if err := manager.RecordTaskCompletion(taskID, exitCode); err != nil {
		printError(fmt.Sprintf("Failed to record task completion: %v", err))
		return err
	}

	return nil
}

// NewScheduleManager creates a new schedule manager
func NewScheduleManager() *ScheduleManager {
	return &ScheduleManager{
		tasks:    make([]ScheduledTask, 0),
		timezone: time.Local,
	}
}

// LoadTasks loads scheduled tasks from configuration
func (sm *ScheduleManager) LoadTasks() error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	// Define config paths to check in order of priority
	configPaths := []string{
		"config/schedule.json",
		"config/schedule.yaml",
		"config/schedule.yml",
	}

	// Try to load from configuration file
	var tasks []ScheduledTask
	var loaded bool

	for _, path := range configPaths {
		if fileExists(path) {
			var err error
			tasks, err = loadTasksFromFile(path)
			if err == nil {
				loaded = true
				break
			}
			// Log the error but continue trying other files
			fmt.Printf("Warning: Failed to load tasks from %s: %v\n", path, err)
		}
	}

	// If no configuration file was found or loaded successfully, use default tasks
	if !loaded {
		tasks = []ScheduledTask{
			{
				Name:        "backup-database",
				Command:     "db:backup",
				Schedule:    "0 2 * * *", // Daily at 2 AM
				Description: "Daily database backup",
				Timezone:    "UTC",
				NextRun:     calculateNextRun("0 2 * * *"),
				Status:      "active",
			},
			{
				Name:        "send-notifications",
				Command:     "notification:send-queued",
				Schedule:    "*/5 * * * *", // Every 5 minutes
				Description: "Send queued notifications",
				Timezone:    "UTC",
				NextRun:     calculateNextRun("*/5 * * * *"),
				Status:      "active",
			},
			{
				Name:        "cleanup-logs",
				Command:     "logs:clear --days=30",
				Schedule:    "0 1 * * 0", // Weekly on Sunday at 1 AM
				Description: "Clean up old log files",
				Timezone:    "UTC",
				NextRun:     calculateNextRun("0 1 * * 0"),
				Status:      "active",
			},
		}
	}

	// Update next run times for all tasks
	for i := range tasks {
		// Only update next run time if it's not already set or in the past
		if tasks[i].NextRun.IsZero() || tasks[i].NextRun.Before(time.Now()) {
			tasks[i].NextRun = calculateNextRun(tasks[i].Schedule)
		}
	}

	sm.tasks = tasks

	return nil
}

// GetAllTasks returns all scheduled tasks
func (sm *ScheduleManager) GetAllTasks() []ScheduledTask {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	tasks := make([]ScheduledTask, len(sm.tasks))
	copy(tasks, sm.tasks)
	return tasks
}

// GetDueTasks returns tasks that are due to run
func (sm *ScheduleManager) GetDueTasks() []ScheduledTask {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	now := time.Now()
	var dueTasks []ScheduledTask

	for _, task := range sm.tasks {
		if task.Status == "active" && task.NextRun.Before(now) {
			dueTasks = append(dueTasks, task)
		}
	}

	return dueTasks
}

// RecordTaskCompletion records the completion of a task
func (sm *ScheduleManager) RecordTaskCompletion(taskID string, exitCode int) error {
	sm.mutex.Lock()
	defer sm.mutex.Unlock()

	for i, task := range sm.tasks {
		if task.Name == taskID {
			sm.tasks[i].LastRun = time.Now()

			// Enterprise implementation to record the exit code
			// TODO: In a real implementation, you would also record the exit code

			// Record task execution in the database
			if err := recordTaskExecution(taskID, exitCode); err != nil {
				return fmt.Errorf("failed to record task execution: %w", err)
			}

			// Calculate and update next run time
			sm.tasks[i].NextRun = calculateNextRun(task.Schedule)

			// Update task status based on exit code
			if exitCode == 0 {
				sm.tasks[i].Status = "active"
			} else {
				sm.tasks[i].Status = "error"
			}

			break
		}
	}

	return nil
}

// recordTaskExecution records a task execution in the database
func recordTaskExecution(taskID string, exitCode int) error {
	// In a real enterprise implementation, this would store in a database
	// For now, we'll store in a JSON file

	// Create execution record
	execution := TaskExecution{
		TaskID:    taskID,
		ExitCode:  exitCode,
		StartTime: time.Now().Add(-10 * time.Second), // Approximate start time
		EndTime:   time.Now(),
		Duration:  10 * time.Second, // Approximate duration
		Output:    fmt.Sprintf("Task %s executed with exit code %d", taskID, exitCode),
	}

	// Load existing execution history
	executionsFile := filepath.Join("storage", "logs", "schedule_executions.json")
	var executions []TaskExecution

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(executionsFile), 0755); err != nil {
		return fmt.Errorf("failed to create executions directory: %w", err)
	}

	// Read existing executions if file exists
	if _, err := os.Stat(executionsFile); err == nil {
		data, err := os.ReadFile(executionsFile)
		if err != nil {
			return fmt.Errorf("failed to read executions file: %w", err)
		}

		if len(data) > 0 {
			if err := json.Unmarshal(data, &executions); err != nil {
				// If file is corrupted, start with a new slice
				executions = []TaskExecution{}
			}
		}
	}

	// Add new execution
	executions = append(executions, execution)

	// Limit history to last 100 executions
	if len(executions) > 100 {
		executions = executions[len(executions)-100:]
	}

	// Save updated executions
	data, err := json.MarshalIndent(executions, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal executions: %w", err)
	}

	if err := os.WriteFile(executionsFile, data, 0644); err != nil {
		return fmt.Errorf("failed to save executions file: %w", err)
	}

	return nil
}

// TaskExecution represents a record of a task execution
type TaskExecution struct {
	TaskID    string        `json:"task_id"`
	ExitCode  int           `json:"exit_code"`
	StartTime time.Time     `json:"start_time"`
	EndTime   time.Time     `json:"end_time"`
	Duration  time.Duration `json:"duration"`
	Output    string        `json:"output"`
}

// calculateNextRun calculates the next run time for a cron expression
func calculateNextRun(expression string) time.Time {
	// Parse the cron expression using a robust parser
	schedule, err := parseCronExpression(expression)
	if err != nil {
		// If parsing fails, default to 1 hour from now
		return time.Now().Add(time.Hour)
	}

	// Calculate next run time from current time
	now := time.Now()
	next := schedule.Next(now)

	// Handle special cases
	if expression == "@hourly" {
		// Next hour, at the beginning of the hour
		return time.Date(now.Year(), now.Month(), now.Day(), now.Hour()+1, 0, 0, 0, now.Location())
	} else if expression == "@daily" || expression == "@midnight" {
		// Next day at midnight
		tomorrow := now.AddDate(0, 0, 1)
		return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, now.Location())
	} else if expression == "@weekly" {
		// Next week, same day of week
		nextWeek := now.AddDate(0, 0, 7)
		return time.Date(nextWeek.Year(), nextWeek.Month(), nextWeek.Day(), 0, 0, 0, 0, now.Location())
	} else if expression == "@monthly" {
		// First day of next month
		nextMonth := now.AddDate(0, 1, 0)
		return time.Date(nextMonth.Year(), nextMonth.Month(), 1, 0, 0, 0, 0, now.Location())
	} else if expression == "@yearly" || expression == "@annually" {
		// First day of next year
		nextYear := now.AddDate(1, 0, 0)
		return time.Date(nextYear.Year(), 1, 1, 0, 0, 0, 0, now.Location())
	}

	return next
}

// CronSchedule represents a parsed cron schedule
type CronSchedule struct {
	minutes     map[int]bool
	hours       map[int]bool
	daysOfMonth map[int]bool
	months      map[int]bool
	daysOfWeek  map[int]bool
}

// Next calculates the next occurrence after the given time
func (s *CronSchedule) Next(t time.Time) time.Time {
	// Start from the next minute
	t = t.Add(time.Minute)
	t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, t.Location())

	// Maximum iterations to prevent infinite loops
	maxIterations := 1000000
	iterations := 0

	for iterations < maxIterations {
		iterations++

		// Check if current minute matches
		if !s.minutes[t.Minute()] {
			t = t.Add(time.Minute)
			continue
		}

		// Check if current hour matches
		if !s.hours[t.Hour()] {
			t = t.Add(time.Hour)
			// Reset minutes when advancing hour
			t = time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), 0, 0, 0, t.Location())
			continue
		}

		// Check if current day of month matches
		if !s.daysOfMonth[t.Day()] {
			t = t.AddDate(0, 0, 1)
			// Reset hours and minutes when advancing day
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
			continue
		}

		// Check if current month matches
		if !s.months[int(t.Month())] {
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
			continue
		}

		// Check if current day of week matches
		weekday := int(t.Weekday())
		if !s.daysOfWeek[weekday] {
			t = t.AddDate(0, 0, 1)
			// Reset hours and minutes when advancing day
			t = time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
			continue
		}

		// All parts match, we found the next occurrence
		return t
	}

	// If we reach here, something went wrong, return a reasonable default
	return time.Now().Add(time.Hour)
}

// parseCronExpression parses a cron expression into a CronSchedule
func parseCronExpression(expression string) (*CronSchedule, error) {
	fields := strings.Fields(expression)
	if len(fields) != 5 {
		return nil, fmt.Errorf("invalid cron expression: expected 5 fields, got %d", len(fields))
	}

	schedule := &CronSchedule{
		minutes:     make(map[int]bool),
		hours:       make(map[int]bool),
		daysOfMonth: make(map[int]bool),
		months:      make(map[int]bool),
		daysOfWeek:  make(map[int]bool),
	}

	// Parse minutes (0-59)
	if err := parseField(fields[0], 0, 59, schedule.minutes); err != nil {
		return nil, err
	}

	// Parse hours (0-23)
	if err := parseField(fields[1], 0, 23, schedule.hours); err != nil {
		return nil, err
	}

	// Parse days of month (1-31)
	if err := parseField(fields[2], 1, 31, schedule.daysOfMonth); err != nil {
		return nil, err
	}

	// Parse months (1-12)
	if err := parseField(fields[3], 1, 12, schedule.months); err != nil {
		return nil, err
	}

	// Parse days of week (0-6, where 0 is Sunday)
	if err := parseField(fields[4], 0, 6, schedule.daysOfWeek); err != nil {
		return nil, err
	}

	return schedule, nil
}

// parseField parses a single field of a cron expression
func parseField(field string, min, max int, result map[int]bool) error {
	// Handle asterisk (all values)
	if field == "*" {
		for i := min; i <= max; i++ {
			result[i] = true
		}
		return nil
	}

	// Handle step values (*/n)
	if strings.HasPrefix(field, "*/") {
		stepStr := strings.TrimPrefix(field, "*/")
		step, err := strconv.Atoi(stepStr)
		if err != nil {
			return fmt.Errorf("invalid step value: %s", stepStr)
		}

		for i := min; i <= max; i += step {
			result[i] = true
		}
		return nil
	}

	// Handle comma-separated values and ranges
	parts := strings.Split(field, ",")
	for _, part := range parts {
		if strings.Contains(part, "-") {
			// Handle range (n-m)
			rangeParts := strings.Split(part, "-")
			if len(rangeParts) != 2 {
				return fmt.Errorf("invalid range: %s", part)
			}

			start, err := strconv.Atoi(rangeParts[0])
			if err != nil {
				return fmt.Errorf("invalid range start: %s", rangeParts[0])
			}

			end, err := strconv.Atoi(rangeParts[1])
			if err != nil {
				return fmt.Errorf("invalid range end: %s", rangeParts[1])
			}

			for i := start; i <= end; i++ {
				if i >= min && i <= max {
					result[i] = true
				}
			}
		} else {
			// Handle single value
			val, err := strconv.Atoi(part)
			if err != nil {
				return fmt.Errorf("invalid value: %s", part)
			}

			if val >= min && val <= max {
				result[val] = true
			}
		}
	}

	return nil
}

// Helper functions for schedule management
func getScheduledTasks() []ScheduledTask {
	// TODO: In a real implementation, this would load from configuration
	// For now, return some example tasks
	return []ScheduledTask{
		{
			Name:        "backup-database",
			Command:     "db:backup",
			Schedule:    "0 2 * * *", // Daily at 2 AM
			Description: "Daily database backup",
			Timezone:    "UTC",
			NextRun:     calculateNextRun("0 2 * * *"),
			Status:      "active",
		},
		{
			Name:        "send-notifications",
			Command:     "notification:send-queued",
			Schedule:    "*/5 * * * *", // Every 5 minutes
			Description: "Send queued notifications",
			Timezone:    "UTC",
			NextRun:     calculateNextRun("*/5 * * * *"),
			Status:      "active",
		},
		{
			Name:        "cleanup-logs",
			Command:     "logs:clear --days=30",
			Schedule:    "0 1 * * 0", // Weekly on Sunday at 1 AM
			Description: "Clean up old log files",
			Timezone:    "UTC",
			NextRun:     calculateNextRun("0 1 * * 0"),
			Status:      "active",
		},
	}
}

func findDueTasks(tasks []ScheduledTask) []ScheduledTask {
	var dueTasks []ScheduledTask
	now := time.Now()

	for _, task := range tasks {
		if task.Status == "active" && task.NextRun.Before(now) {
			dueTasks = append(dueTasks, task)
		}
	}

	return dueTasks
}

func filterTasksByName(tasks []ScheduledTask, names []string, include bool) []ScheduledTask {
	nameMap := make(map[string]bool)
	for _, name := range names {
		nameMap[strings.TrimSpace(name)] = true
	}

	var filtered []ScheduledTask
	for _, task := range tasks {
		if include {
			if nameMap[task.Name] {
				filtered = append(filtered, task)
			}
		} else {
			if !nameMap[task.Name] {
				filtered = append(filtered, task)
			}
		}
	}

	return filtered
}

func filterTasksByPattern(tasks []ScheduledTask, pattern string) []ScheduledTask {
	var filtered []ScheduledTask
	for _, task := range tasks {
		if strings.Contains(strings.ToLower(task.Name), strings.ToLower(pattern)) ||
			strings.Contains(strings.ToLower(task.Description), strings.ToLower(pattern)) {
			filtered = append(filtered, task)
		}
	}
	return filtered
}

// runScheduledTask runs a scheduled task
func runScheduledTask(task ScheduledTask, force bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	return runScheduledTaskWithContext(ctx, task)
}

// runScheduledTaskWithContext runs a scheduled task with a context
func runScheduledTaskWithContext(ctx context.Context, task ScheduledTask) error {
	// Log task execution start
	fmt.Printf("Executing task: %s (%s)\n", task.Name, task.Command)
	startTime := time.Now()

	// Parse the command into executable and arguments
	cmdParts := strings.Fields(task.Command)
	if len(cmdParts) == 0 {
		return fmt.Errorf("empty command")
	}

	// Create the appropriate command based on the task type
	var cmd *exec.Cmd

	// Check if this is an artisan command (contains ":")
	if strings.Contains(cmdParts[0], ":") {
		// This is an artisan command, run it through the framework CLI
		artisanArgs := append([]string{cmdParts[0]}, cmdParts[1:]...)
		cmd = exec.CommandContext(ctx, os.Args[0], artisanArgs...)
	} else {
		// This is a system command
		cmd = exec.CommandContext(ctx, cmdParts[0], cmdParts[1:]...)
	}

	// Set up command environment with additional context
	env := os.Environ()
	env = append(env, fmt.Sprintf("SCHEDULED_TASK_ID=%s", task.Name))
	env = append(env, fmt.Sprintf("SCHEDULED_TASK_DESCRIPTION=%s", task.Description))
	env = append(env, fmt.Sprintf("SCHEDULED_TASK_SCHEDULE=%s", task.Schedule))
	env = append(env, fmt.Sprintf("SCHEDULED_TASK_TIMEZONE=%s", task.Timezone))
	cmd.Env = env

	// Create output buffers
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Execute the command
	err := cmd.Run()

	// Calculate duration
	duration := time.Since(startTime)

	// Determine exit code
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			exitCode = 1
		}
	}

	// Log task execution result
	if err != nil {
		fmt.Printf("Task %s failed after %s with exit code %d\n",
			task.Name, duration.Round(time.Millisecond), exitCode)
		fmt.Printf("Error: %v\n", err)
		if stderr.Len() > 0 {
			fmt.Printf("Stderr: %s\n", stderr.String())
		}
	} else {
		fmt.Printf("Task %s completed successfully in %s\n",
			task.Name, duration.Round(time.Millisecond))
	}

	// Record task completion in the schedule manager
	scheduleManager := NewScheduleManager()
	if recordErr := scheduleManager.RecordTaskCompletion(task.Name, exitCode); recordErr != nil {
		fmt.Printf("Warning: Failed to record task completion: %v\n", recordErr)
	}

	// Store detailed execution log
	logFile := filepath.Join("storage", "logs", "schedule",
		fmt.Sprintf("%s-%s.log", task.Name, startTime.Format("20060102-150405")))

	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(logFile), 0755); err == nil {
		logContent := fmt.Sprintf("Task: %s\nCommand: %s\nStarted: %s\nDuration: %s\nExit Code: %d\n\nOutput:\n%s\n\nErrors:\n%s\n",
			task.Name,
			task.Command,
			startTime.Format(time.RFC3339),
			duration.String(),
			exitCode,
			stdout.String(),
			stderr.String())

		// Write log file (ignore errors)
		_ = os.WriteFile(logFile, []byte(logContent), 0644)
	}

	return err
}

func runDueTasksWithTimeout(timeout int, verbose bool) error {
	tasks := getScheduledTasks()
	dueTasks := findDueTasks(tasks)

	if len(dueTasks) == 0 {
		return nil
	}

	for _, task := range dueTasks {
		if verbose {
			printInfo(fmt.Sprintf("Running scheduled task: %s", task.Name))
		}

		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeout)*time.Second)
		err := runScheduledTaskWithContext(ctx, task)
		cancel()

		if err != nil {
			printError(fmt.Sprintf("Task %s failed: %v", task.Name, err))
		} else if verbose {
			printSuccess(fmt.Sprintf("Task %s completed", task.Name))
		}
	}

	return nil
}

func getTaskStatus(task ScheduledTask) string {
	if task.Status == "active" {
		return "Active"
	}
	return "Inactive"
}

// outputTasksAsJSON outputs tasks as JSON
func outputTasksAsJSON(tasks []ScheduledTask, showNext, showTimezone bool) error {
	// Define a struct for proper JSON marshaling
	type TaskOutput struct {
		Name        string `json:"name"`
		Command     string `json:"command"`
		Schedule    string `json:"schedule"`
		Description string `json:"description"`
		Status      string `json:"status"`
		NextRun     string `json:"next_run,omitempty"`
		LastRun     string `json:"last_run,omitempty"`
		Timezone    string `json:"timezone,omitempty"`
	}

	type Parameters struct {
		ShowNext     bool `json:"show_next"`
		ShowTimezone bool `json:"show_timezone"`
	}

	type OutputFormat struct {
		Tasks      []TaskOutput `json:"tasks"`
		Count      int          `json:"count"`
		Generated  string       `json:"generated"`
		Version    string       `json:"version"`
		Format     string       `json:"format"`
		Parameters Parameters   `json:"parameters"`
	}

	// Create task outputs
	taskOutputs := make([]TaskOutput, len(tasks))
	for i, task := range tasks {
		taskOutput := TaskOutput{
			Name:        task.Name,
			Command:     task.Command,
			Schedule:    task.Schedule,
			Description: task.Description,
			Status:      task.Status,
		}

		if showNext {
			taskOutput.NextRun = task.NextRun.Format(time.RFC3339)
		}

		if showTimezone {
			taskOutput.Timezone = task.Timezone
		}

		if !task.LastRun.IsZero() {
			taskOutput.LastRun = task.LastRun.Format(time.RFC3339)
		}

		taskOutputs[i] = taskOutput
	}

	// Create the output structure
	output := OutputFormat{
		Tasks:     taskOutputs,
		Count:     len(tasks),
		Generated: time.Now().Format(time.RFC3339),
		Version:   "1.0",
		Format:    "json",
		Parameters: Parameters{
			ShowNext:     showNext,
			ShowTimezone: showTimezone,
		},
	}

	// Marshal to JSON with indentation for readability
	jsonData, err := json.MarshalIndent(output, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal tasks to JSON: %w", err)
	}

	// Output the JSON
	fmt.Println(string(jsonData))

	return nil
}

func writePIDFile(pidfile string) error {
	// Create directory if it doesn't exist
	dir := filepath.Dir(pidfile)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Write PID to file
	pid := os.Getpid()
	return os.WriteFile(pidfile, []byte(fmt.Sprintf("%d\n", pid)), 0644)
}

func removePIDFile(pidfile string) error {
	return os.Remove(pidfile)
}

// fileExists checks if a file exists and is not a directory
func fileExists(filename string) bool {
	info, err := os.Stat(filename)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}

// loadTasksFromFile loads tasks from a configuration file
func loadTasksFromFile(filename string) ([]ScheduledTask, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}

	var tasks []ScheduledTask

	// Determine file type by extension
	ext := strings.ToLower(filepath.Ext(filename))
	switch ext {
	case ".json":
		if err := json.Unmarshal(data, &tasks); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	case ".yaml", ".yml":
		// For YAML support, you would need to import a YAML package
		// This is a placeholder for the actual implementation
		return nil, fmt.Errorf("YAML support not implemented")
	default:
		return nil, fmt.Errorf("unsupported file format: %s", ext)
	}

	// Validate tasks
	for i, task := range tasks {
		if task.Name == "" {
			return nil, fmt.Errorf("task at index %d is missing a name", i)
		}
		if task.Command == "" {
			return nil, fmt.Errorf("task '%s' is missing a command", task.Name)
		}
		if task.Schedule == "" {
			return nil, fmt.Errorf("task '%s' is missing a schedule", task.Name)
		}
		// Set default timezone if not specified
		if task.Timezone == "" {
			tasks[i].Timezone = "UTC"
		}
		// Set default status if not specified
		if task.Status == "" {
			tasks[i].Status = "active"
		}
	}

	return tasks, nil
}
