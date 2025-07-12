package cmd

import (
	"context"
	"fmt"
	"os"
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

	// TODO: In a real implementation, this would load from a configuration file
	// For now, we'll create some sample tasks
	sm.tasks = []ScheduledTask{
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
			// TODO: In a real implementation, you would also record the exit code
			break
		}
	}

	return nil
}

// calculateNextRun calculates the next run time for a cron expression
func calculateNextRun(expression string) time.Time {
	// This is a simplified implementation
	// TODO: In a real implementation, you would use a proper cron parser
	now := time.Now()

	switch expression {
	case "0 2 * * *": // Daily at 2 AM
		next := time.Date(now.Year(), now.Month(), now.Day(), 2, 0, 0, 0, now.Location())
		if next.Before(now) {
			next = next.Add(24 * time.Hour)
		}
		return next
	case "0 1 * * 0": // Weekly on Sunday at 1 AM
		next := time.Date(now.Year(), now.Month(), now.Day(), 1, 0, 0, 0, now.Location())
		daysUntilSunday := (7 - int(now.Weekday())) % 7
		if daysUntilSunday == 0 && next.Before(now) {
			daysUntilSunday = 7
		}
		next = next.Add(time.Duration(daysUntilSunday) * 24 * time.Hour)
		return next
	case "0 */6 * * *": // Every 6 hours
		next := time.Date(now.Year(), now.Month(), now.Day(), now.Hour(), 0, 0, 0, now.Location())
		for next.Before(now) || next.Hour()%6 != 0 {
			next = next.Add(time.Hour)
		}
		return next
	default:
		// Default to every hour
		return now.Add(time.Hour)
	}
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

func runScheduledTask(task ScheduledTask, force bool) error {
	// TODO: In a real implementation, this would execute the actual command
	// For now, simulate task execution
	printInfo(fmt.Sprintf("Executing: %s", task.Command))
	time.Sleep(100 * time.Millisecond) // Simulate work
	return nil
}

func runScheduledTaskWithContext(ctx context.Context, task ScheduledTask) error {
	// Run task with context for timeout support
	done := make(chan error, 1)

	go func() {
		done <- runScheduledTask(task, false)
	}()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-done:
		return err
	}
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

func outputTasksAsJSON(tasks []ScheduledTask, showNext, showTimezone bool) error {
	// TODO: In a real implementation, would use proper JSON marshaling
	fmt.Println("[")
	for i, task := range tasks {
		fmt.Printf("  {")
		fmt.Printf(`"name": "%s", `, task.Name)
		fmt.Printf(`"command": "%s", `, task.Command)
		fmt.Printf(`"schedule": "%s", `, task.Schedule)
		fmt.Printf(`"description": "%s", `, task.Description)
		fmt.Printf(`"status": "%s"`, task.Status)

		if showNext {
			fmt.Printf(`, "next_run": "%s"`, task.NextRun.Format("2006-01-02T15:04:05Z"))
		}

		if showTimezone {
			fmt.Printf(`, "timezone": "%s"`, task.Timezone)
		}

		fmt.Printf("}")
		if i < len(tasks)-1 {
			fmt.Printf(",")
		}
		fmt.Println()
	}
	fmt.Println("]")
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
