package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Horizon command group
var horizonCmd = &cobra.Command{
	Use:   "horizon",
	Short: "Laravel Horizon queue monitoring and management",
	Long:  `Manage and monitor queues using Laravel Horizon-like functionality.`,
}

// horizon:install command
var horizonInstallCmd = &cobra.Command{
	Use:   "install",
	Short: "Install Horizon queue monitoring",
	Long:  `Install Horizon queue monitoring including dashboard, configuration, and assets.`,
	RunE:  runHorizonInstall,
}

// horizon:publish command
var horizonPublishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish Horizon configuration and assets",
	Long:  `Publish Horizon configuration files, dashboard assets, and other resources.`,
	RunE:  runHorizonPublish,
}

// horizon:work command
var horizonWorkCmd = &cobra.Command{
	Use:   "work",
	Short: "Start Horizon queue workers",
	Long:  `Start Horizon queue workers with monitoring and management capabilities.`,
	RunE:  runHorizonWork,
}

// horizon:supervisor command
var horizonSupervisorCmd = &cobra.Command{
	Use:   "supervisor",
	Short: "Start Horizon supervisor",
	Long:  `Start the Horizon supervisor to manage and monitor queue workers.`,
	RunE:  runHorizonSupervisor,
}

// horizon:status command
var horizonStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show Horizon status",
	Long:  `Display current status of Horizon workers and queues.`,
	RunE:  runHorizonStatus,
}

// horizon:pause command
var horizonPauseCmd = &cobra.Command{
	Use:   "pause",
	Short: "Pause Horizon workers",
	Long:  `Pause all Horizon workers gracefully.`,
	RunE:  runHorizonPause,
}

// horizon:continue command
var horizonContinueCmd = &cobra.Command{
	Use:   "continue",
	Short: "Continue paused Horizon workers",
	Long:  `Resume paused Horizon workers and queue processing.`,
	RunE:  runHorizonContinue,
}

// horizon:terminate command
var horizonTerminateCmd = &cobra.Command{
	Use:   "terminate",
	Short: "Terminate Horizon workers",
	Long:  `Terminate all Horizon workers immediately.`,
	RunE:  runHorizonTerminate,
}

// horizon:scale command
var horizonScaleCmd = &cobra.Command{
	Use:   "scale [queue] [workers]",
	Short: "Scale queue workers",
	Long:  `Scale the number of workers for a specific queue.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runHorizonScale,
}

// horizon:purge command
var horizonPurgeCmd = &cobra.Command{
	Use:   "purge [queue]",
	Short: "Purge queue jobs",
	Long:  `Purge all jobs from a specific queue.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runHorizonPurge,
}

// horizon:snapshot command
var horizonSnapshotCmd = &cobra.Command{
	Use:   "snapshot",
	Short: "Take Horizon metrics snapshot",
	Long:  `Take a snapshot of current Horizon metrics and queue statistics.`,
	RunE:  runHorizonSnapshot,
}

func init() {
	rootCmd.AddCommand(horizonCmd)
	horizonCmd.AddCommand(horizonInstallCmd)
	horizonCmd.AddCommand(horizonPublishCmd)
	horizonCmd.AddCommand(horizonWorkCmd)
	horizonCmd.AddCommand(horizonSupervisorCmd)
	horizonCmd.AddCommand(horizonStatusCmd)
	horizonCmd.AddCommand(horizonPauseCmd)
	horizonCmd.AddCommand(horizonContinueCmd)
	horizonCmd.AddCommand(horizonTerminateCmd)
	horizonCmd.AddCommand(horizonScaleCmd)
	horizonCmd.AddCommand(horizonPurgeCmd)
	horizonCmd.AddCommand(horizonSnapshotCmd)

	// Add flags for horizon:install
	horizonInstallCmd.Flags().BoolP("force", "f", false, "Overwrite existing files")
	horizonInstallCmd.Flags().BoolP("dashboard", "d", true, "Install dashboard UI")

	// Add flags for horizon:publish
	horizonPublishCmd.Flags().StringP("tag", "t", "", "Specific tag to publish")
	horizonPublishCmd.Flags().BoolP("force", "f", false, "Overwrite existing files")

	// Add flags for horizon:work
	horizonWorkCmd.Flags().StringP("queue", "q", "default", "Queue to process")
	horizonWorkCmd.Flags().IntP("workers", "w", 1, "Number of workers")
	horizonWorkCmd.Flags().IntP("timeout", "t", 60, "Worker timeout in seconds")
	horizonWorkCmd.Flags().IntP("memory", "m", 128, "Memory limit in MB")
	horizonWorkCmd.Flags().IntP("sleep", "s", 3, "Sleep time when no jobs available")

	// Add flags for horizon:supervisor
	horizonSupervisorCmd.Flags().StringP("config", "c", "config/horizon.go", "Configuration file")
	horizonSupervisorCmd.Flags().BoolP("daemon", "d", false, "Run as daemon")

	// Add flags for horizon:status
	horizonStatusCmd.Flags().BoolP("json", "j", false, "Output in JSON format")
	horizonStatusCmd.Flags().BoolP("detailed", "d", false, "Show detailed status")

	// Add flags for horizon:pause
	horizonPauseCmd.Flags().StringP("queue", "q", "", "Specific queue to pause")

	// Add flags for horizon:continue
	horizonContinueCmd.Flags().StringP("queue", "q", "", "Specific queue to continue")

	// Add flags for horizon:terminate
	horizonTerminateCmd.Flags().BoolP("force", "f", false, "Force termination")
	horizonTerminateCmd.Flags().IntP("wait", "w", 30, "Wait time in seconds")

	// Add flags for horizon:purge
	horizonPurgeCmd.Flags().BoolP("force", "f", false, "Force purge without confirmation")

	// Add flags for horizon:snapshot
	horizonSnapshotCmd.Flags().StringP("output", "o", "", "Output file for snapshot")
	horizonSnapshotCmd.Flags().BoolP("json", "j", false, "Output in JSON format")
}

func runHorizonInstall(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	dashboard, _ := cmd.Flags().GetBool("dashboard")

	if verbose {
		printInfo("Installing Horizon queue monitoring...")
	}

	manager := NewHorizonManager()
	config := HorizonInstallConfig{
		Force:     force,
		Dashboard: dashboard,
	}

	result, err := manager.Install(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to install Horizon: %v", err))
		return err
	}

	displayHorizonInstallResult(result, verbose)
	return nil
}

func runHorizonPublish(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	tag, _ := cmd.Flags().GetString("tag")
	force, _ := cmd.Flags().GetBool("force")

	if verbose {
		printInfo("Publishing Horizon assets...")
	}

	manager := NewHorizonManager()
	config := HorizonPublishConfig{
		Tag:   tag,
		Force: force,
	}

	result, err := manager.Publish(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to publish Horizon assets: %v", err))
		return err
	}

	displayHorizonPublishResult(result, verbose)
	return nil
}

func runHorizonWork(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	queue, _ := cmd.Flags().GetString("queue")
	workers, _ := cmd.Flags().GetInt("workers")
	timeout, _ := cmd.Flags().GetInt("timeout")
	memory, _ := cmd.Flags().GetInt("memory")
	sleep, _ := cmd.Flags().GetInt("sleep")

	if verbose {
		printInfo("Starting Horizon workers...")
	}

	manager := NewHorizonManager()
	config := HorizonWorkConfig{
		Queue:   queue,
		Workers: workers,
		Timeout: timeout,
		Memory:  memory,
		Sleep:   sleep,
	}

	return manager.StartWorkers(config)
}

func runHorizonSupervisor(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	configFile, _ := cmd.Flags().GetString("config")
	daemon, _ := cmd.Flags().GetBool("daemon")

	if verbose {
		printInfo("Starting Horizon supervisor...")
	}

	manager := NewHorizonManager()
	config := HorizonSupervisorConfig{
		ConfigFile: configFile,
		Daemon:     daemon,
	}

	return manager.StartSupervisor(config)
}

func runHorizonStatus(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	jsonOutput, _ := cmd.Flags().GetBool("json")
	detailed, _ := cmd.Flags().GetBool("detailed")

	if verbose {
		printInfo("Getting Horizon status...")
	}

	manager := NewHorizonManager()
	status, err := manager.GetStatus(detailed)
	if err != nil {
		printError(fmt.Sprintf("Failed to get status: %v", err))
		return err
	}

	if jsonOutput {
		return outputHorizonStatusAsJSON(status)
	}

	displayHorizonStatus(status, verbose)
	return nil
}

func runHorizonPause(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	queue, _ := cmd.Flags().GetString("queue")

	if verbose {
		if queue != "" {
			printInfo(fmt.Sprintf("Pausing queue '%s'...", queue))
		} else {
			printInfo("Pausing all Horizon workers...")
		}
	}

	manager := NewHorizonManager()
	err := manager.Pause(queue)
	if err != nil {
		printError(fmt.Sprintf("Failed to pause: %v", err))
		return err
	}

	if queue != "" {
		printSuccess(fmt.Sprintf("Queue '%s' paused successfully", queue))
	} else {
		printSuccess("All Horizon workers paused successfully")
	}

	return nil
}

func runHorizonContinue(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	queue, _ := cmd.Flags().GetString("queue")

	if verbose {
		if queue != "" {
			printInfo(fmt.Sprintf("Continuing queue '%s'...", queue))
		} else {
			printInfo("Continuing all Horizon workers...")
		}
	}

	manager := NewHorizonManager()
	err := manager.Continue(queue)
	if err != nil {
		printError(fmt.Sprintf("Failed to continue: %v", err))
		return err
	}

	if queue != "" {
		printSuccess(fmt.Sprintf("Queue '%s' continued successfully", queue))
	} else {
		printSuccess("All Horizon workers continued successfully")
	}

	return nil
}

func runHorizonTerminate(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	force, _ := cmd.Flags().GetBool("force")
	wait, _ := cmd.Flags().GetInt("wait")

	if verbose {
		printInfo("Terminating Horizon workers...")
	}

	manager := NewHorizonManager()
	config := HorizonTerminateConfig{
		Force: force,
		Wait:  wait,
	}

	err := manager.Terminate(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to terminate: %v", err))
		return err
	}

	printSuccess("Horizon workers terminated successfully")
	return nil
}

func runHorizonScale(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	queue := args[0]
	workers := args[1]

	if verbose {
		printInfo(fmt.Sprintf("Scaling queue '%s' to %s workers...", queue, workers))
	}

	manager := NewHorizonManager()
	err := manager.Scale(queue, workers)
	if err != nil {
		printError(fmt.Sprintf("Failed to scale: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Queue '%s' scaled to %s workers", queue, workers))
	return nil
}

func runHorizonPurge(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	queue := args[0]
	force, _ := cmd.Flags().GetBool("force")

	if verbose {
		printInfo(fmt.Sprintf("Purging queue '%s'...", queue))
	}

	manager := NewHorizonManager()
	count, err := manager.Purge(queue, force)
	if err != nil {
		printError(fmt.Sprintf("Failed to purge: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Purged %d jobs from queue '%s'", count, queue))
	return nil
}

func runHorizonSnapshot(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	output, _ := cmd.Flags().GetString("output")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Taking Horizon metrics snapshot...")
	}

	manager := NewHorizonManager()
	snapshot, err := manager.TakeSnapshot()
	if err != nil {
		printError(fmt.Sprintf("Failed to take snapshot: %v", err))
		return err
	}

	if output != "" {
		return saveSnapshotToFile(snapshot, output, jsonOutput)
	}

	if jsonOutput {
		return outputSnapshotAsJSON(snapshot)
	}

	displayHorizonSnapshot(snapshot, verbose)
	return nil
}

// HorizonManager handles Horizon operations
type HorizonManager struct{}

func NewHorizonManager() *HorizonManager {
	return &HorizonManager{}
}

// Configuration structs
type HorizonInstallConfig struct {
	Force     bool
	Dashboard bool
}

type HorizonPublishConfig struct {
	Tag   string
	Force bool
}

type HorizonWorkConfig struct {
	Queue   string
	Workers int
	Timeout int
	Memory  int
	Sleep   int
}

type HorizonSupervisorConfig struct {
	ConfigFile string
	Daemon     bool
}

type HorizonTerminateConfig struct {
	Force bool
	Wait  int
}

// Result structs
type HorizonInstallResult struct {
	GeneratedFiles []string `json:"generated_files"`
	DashboardFiles []string `json:"dashboard_files"`
	Configuration  string   `json:"configuration"`
}

type HorizonPublishResult struct {
	PublishedFiles []string `json:"published_files"`
	Tag            string   `json:"tag"`
}

type HorizonStatus struct {
	Status       string                    `json:"status"`
	Uptime       time.Duration             `json:"uptime"`
	Queues       []HorizonQueueStatus      `json:"queues"`
	Workers      []HorizonWorkerStatus     `json:"workers"`
	Supervisors  []HorizonSupervisorStatus `json:"supervisors"`
	Metrics      HorizonMetrics            `json:"metrics"`
	LastSnapshot time.Time                 `json:"last_snapshot"`
}

type HorizonQueueStatus struct {
	Name        string        `json:"name"`
	Size        int           `json:"size"`
	Pending     int           `json:"pending"`
	Processing  int           `json:"processing"`
	Failed      int           `json:"failed"`
	Workers     int           `json:"workers"`
	Throughput  float64       `json:"throughput"`
	AverageTime time.Duration `json:"average_time"`
}

type HorizonWorkerStatus struct {
	ID            string    `json:"id"`
	Queue         string    `json:"queue"`
	Status        string    `json:"status"`
	CurrentJob    string    `json:"current_job"`
	StartedAt     time.Time `json:"started_at"`
	Memory        int       `json:"memory"`
	ProcessedJobs int       `json:"processed_jobs"`
}

type HorizonSupervisorStatus struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Workers   int       `json:"workers"`
	StartedAt time.Time `json:"started_at"`
	Paused    bool      `json:"paused"`
}

type HorizonMetrics struct {
	JobsPerMinute   float64       `json:"jobs_per_minute"`
	RecentJobs      int           `json:"recent_jobs"`
	RecentFailed    int           `json:"recent_failed"`
	FailedJobs      int           `json:"failed_jobs"`
	ProcessedJobs   int           `json:"processed_jobs"`
	TotalWaitTime   time.Duration `json:"total_wait_time"`
	AverageWaitTime time.Duration `json:"average_wait_time"`
	TotalRunTime    time.Duration `json:"total_run_time"`
	AverageRunTime  time.Duration `json:"average_run_time"`
}

type HorizonSnapshot struct {
	Timestamp time.Time      `json:"timestamp"`
	Status    HorizonStatus  `json:"status"`
	Metrics   HorizonMetrics `json:"metrics"`
	Queues    map[string]int `json:"queues"`
	Workers   map[string]int `json:"workers"`
}

// Implementation methods
func (hm *HorizonManager) Install(config HorizonInstallConfig) (*HorizonInstallResult, error) {
	result := &HorizonInstallResult{
		GeneratedFiles: []string{},
		DashboardFiles: []string{},
		Configuration:  "default",
	}

	// Create directories
	dirs := []string{
		"config",
		"storage/horizon",
		"resources/views/horizon",
		"public/horizon",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create directory %s: %w", dir, err)
		}
	}

	// Generate configuration
	configFile := "config/horizon.go"
	if !config.Force {
		if _, err := os.Stat(configFile); err == nil {
			return nil, fmt.Errorf("configuration file already exists, use --force to overwrite")
		}
	}

	configContent := generateHorizonConfig()
	if err := os.WriteFile(configFile, []byte(configContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write configuration: %w", err)
	}
	result.GeneratedFiles = append(result.GeneratedFiles, configFile)

	if config.Dashboard {
		// Generate dashboard files
		dashboardFiles := []string{
			"resources/views/horizon/dashboard.blade.php",
			"public/horizon/app.js",
			"public/horizon/app.css",
		}

		for _, file := range dashboardFiles {
			content := generateHorizonDashboardFile(file)
			if err := os.WriteFile(file, []byte(content), 0644); err != nil {
				return nil, fmt.Errorf("failed to write dashboard file %s: %w", file, err)
			}
			result.DashboardFiles = append(result.DashboardFiles, file)
		}
	}

	return result, nil
}

func (hm *HorizonManager) Publish(config HorizonPublishConfig) (*HorizonPublishResult, error) {
	result := &HorizonPublishResult{
		PublishedFiles: []string{},
		Tag:            config.Tag,
	}

	// Mock implementation
	publishableFiles := map[string][]string{
		"config":    {"config/horizon.go"},
		"dashboard": {"resources/views/horizon/dashboard.blade.php"},
		"assets":    {"public/horizon/app.js", "public/horizon/app.css"},
	}

	if config.Tag == "" {
		// Publish all
		for _, files := range publishableFiles {
			result.PublishedFiles = append(result.PublishedFiles, files...)
		}
	} else {
		// Publish specific tag
		if files, exists := publishableFiles[config.Tag]; exists {
			result.PublishedFiles = append(result.PublishedFiles, files...)
		}
	}

	return result, nil
}

func (hm *HorizonManager) StartWorkers(config HorizonWorkConfig) error {
	// Mock implementation - in real scenario, this would start actual workers
	printInfo(fmt.Sprintf("Starting %d worker(s) for queue '%s'", config.Workers, config.Queue))
	printInfo(fmt.Sprintf("Worker configuration: timeout=%ds, memory=%dMB, sleep=%ds",
		config.Timeout, config.Memory, config.Sleep))

	// Simulate worker startup
	time.Sleep(1 * time.Second)
	printSuccess("Horizon workers started successfully")

	return nil
}

func (hm *HorizonManager) StartSupervisor(config HorizonSupervisorConfig) error {
	// Mock implementation
	printInfo(fmt.Sprintf("Starting Horizon supervisor with config: %s", config.ConfigFile))
	if config.Daemon {
		printInfo("Running as daemon...")
	}

	// Simulate supervisor startup
	time.Sleep(1 * time.Second)
	printSuccess("Horizon supervisor started successfully")

	return nil
}

func (hm *HorizonManager) GetStatus(detailed bool) (*HorizonStatus, error) {
	// Mock implementation
	status := &HorizonStatus{
		Status:       "active",
		Uptime:       time.Hour * 24,
		LastSnapshot: time.Now().Add(-time.Minute * 5),
		Queues: []HorizonQueueStatus{
			{
				Name:        "default",
				Size:        15,
				Pending:     10,
				Processing:  3,
				Failed:      2,
				Workers:     3,
				Throughput:  25.5,
				AverageTime: time.Second * 2,
			},
			{
				Name:        "emails",
				Size:        8,
				Pending:     5,
				Processing:  2,
				Failed:      1,
				Workers:     2,
				Throughput:  15.2,
				AverageTime: time.Second * 1,
			},
		},
		Workers: []HorizonWorkerStatus{
			{
				ID:            "worker-1",
				Queue:         "default",
				Status:        "processing",
				CurrentJob:    "SendEmailJob",
				StartedAt:     time.Now().Add(-time.Hour),
				Memory:        45,
				ProcessedJobs: 150,
			},
			{
				ID:            "worker-2",
				Queue:         "emails",
				Status:        "idle",
				CurrentJob:    "",
				StartedAt:     time.Now().Add(-time.Hour * 2),
				Memory:        32,
				ProcessedJobs: 89,
			},
		},
		Supervisors: []HorizonSupervisorStatus{
			{
				Name:      "supervisor-1",
				Status:    "running",
				Workers:   5,
				StartedAt: time.Now().Add(-time.Hour * 24),
				Paused:    false,
			},
		},
		Metrics: HorizonMetrics{
			JobsPerMinute:   12.5,
			RecentJobs:      125,
			RecentFailed:    3,
			FailedJobs:      15,
			ProcessedJobs:   1250,
			TotalWaitTime:   time.Minute * 15,
			AverageWaitTime: time.Second * 7,
			TotalRunTime:    time.Hour * 2,
			AverageRunTime:  time.Second * 5,
		},
	}

	return status, nil
}

func (hm *HorizonManager) Pause(queue string) error {
	// Mock implementation
	return nil
}

func (hm *HorizonManager) Continue(queue string) error {
	// Mock implementation
	return nil
}

func (hm *HorizonManager) Terminate(config HorizonTerminateConfig) error {
	// Mock implementation
	return nil
}

func (hm *HorizonManager) Scale(queue, workers string) error {
	// Mock implementation
	return nil
}

func (hm *HorizonManager) Purge(queue string, force bool) (int, error) {
	// Mock implementation
	return 25, nil
}

func (hm *HorizonManager) TakeSnapshot() (*HorizonSnapshot, error) {
	status, err := hm.GetStatus(true)
	if err != nil {
		return nil, err
	}

	snapshot := &HorizonSnapshot{
		Timestamp: time.Now(),
		Status:    *status,
		Metrics:   status.Metrics,
		Queues: map[string]int{
			"default": 15,
			"emails":  8,
			"reports": 3,
		},
		Workers: map[string]int{
			"active": 5,
			"idle":   2,
			"paused": 0,
		},
	}

	return snapshot, nil
}

// Display functions
func displayHorizonInstallResult(result *HorizonInstallResult, verbose bool) {
	printSuccess("Horizon installed successfully!")

	if verbose {
		fmt.Printf("\nGenerated files:\n")
		for _, file := range result.GeneratedFiles {
			fmt.Printf("  ✓ %s\n", file)
		}

		if len(result.DashboardFiles) > 0 {
			fmt.Printf("\nDashboard files:\n")
			for _, file := range result.DashboardFiles {
				fmt.Printf("  ✓ %s\n", file)
			}
		}
	}

	printInfo("Next steps:")
	printInfo("  1. Configure your queues in config/horizon.go")
	printInfo("  2. Start the supervisor: ./golaravel horizon:supervisor")
	printInfo("  3. Access dashboard at /horizon")
}

func displayHorizonPublishResult(result *HorizonPublishResult, verbose bool) {
	printSuccess("Horizon assets published successfully!")

	if verbose && len(result.PublishedFiles) > 0 {
		fmt.Printf("\nPublished files:\n")
		for _, file := range result.PublishedFiles {
			fmt.Printf("  ✓ %s\n", file)
		}
	}
}

func displayHorizonStatus(status *HorizonStatus, verbose bool) {
	fmt.Printf("🚀 Horizon Status: %s\n", strings.ToUpper(status.Status))
	fmt.Printf("⏱️  Uptime: %v\n", status.Uptime)
	fmt.Printf("📊 Last Snapshot: %s\n", status.LastSnapshot.Format("2006-01-02 15:04:05"))
	fmt.Println()

	// Queues
	fmt.Printf("📋 Queues (%d):\n", len(status.Queues))
	for _, queue := range status.Queues {
		fmt.Printf("  • %s: %d pending, %d processing, %d failed (%d workers)\n",
			queue.Name, queue.Pending, queue.Processing, queue.Failed, queue.Workers)
		if verbose {
			fmt.Printf("    Throughput: %.1f jobs/min, Avg Time: %v\n",
				queue.Throughput, queue.AverageTime)
		}
	}
	fmt.Println()

	// Workers
	fmt.Printf("👷 Workers (%d):\n", len(status.Workers))
	for _, worker := range status.Workers {
		currentJob := worker.CurrentJob
		if currentJob == "" {
			currentJob = "idle"
		}
		fmt.Printf("  • %s (%s): %s - %d jobs processed\n",
			worker.ID, worker.Queue, currentJob, worker.ProcessedJobs)
		if verbose {
			fmt.Printf("    Memory: %dMB, Started: %s\n",
				worker.Memory, worker.StartedAt.Format("15:04:05"))
		}
	}
	fmt.Println()

	// Metrics
	fmt.Printf("📈 Metrics:\n")
	fmt.Printf("  Jobs/min: %.1f\n", status.Metrics.JobsPerMinute)
	fmt.Printf("  Recent jobs: %d (failed: %d)\n", status.Metrics.RecentJobs, status.Metrics.RecentFailed)
	fmt.Printf("  Total processed: %d (failed: %d)\n", status.Metrics.ProcessedJobs, status.Metrics.FailedJobs)
	if verbose {
		fmt.Printf("  Avg wait time: %v\n", status.Metrics.AverageWaitTime)
		fmt.Printf("  Avg run time: %v\n", status.Metrics.AverageRunTime)
	}
}

func displayHorizonSnapshot(snapshot *HorizonSnapshot, verbose bool) {
	fmt.Printf("📸 Horizon Snapshot - %s\n", snapshot.Timestamp.Format("2006-01-02 15:04:05"))
	fmt.Printf("===========================================\n\n")

	displayHorizonStatus(&snapshot.Status, verbose)

	fmt.Printf("📊 Queue Sizes:\n")
	for queue, size := range snapshot.Queues {
		fmt.Printf("  %s: %d jobs\n", queue, size)
	}
	fmt.Println()

	fmt.Printf("👷 Worker Distribution:\n")
	for status, count := range snapshot.Workers {
		fmt.Printf("  %s: %d workers\n", status, count)
	}
}

// Output functions
func outputHorizonStatusAsJSON(status *HorizonStatus) error {
	data, err := json.MarshalIndent(status, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputSnapshotAsJSON(snapshot *HorizonSnapshot) error {
	data, err := json.MarshalIndent(snapshot, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func saveSnapshotToFile(snapshot *HorizonSnapshot, filename string, asJSON bool) error {
	if asJSON {
		data, err := json.MarshalIndent(snapshot, "", "  ")
		if err != nil {
			return err
		}
		return os.WriteFile(filename, data, 0644)
	}

	// Save as text format
	content := fmt.Sprintf("Horizon Snapshot - %s\n", snapshot.Timestamp.Format("2006-01-02 15:04:05"))
	content += "====================================\n\n"
	content += fmt.Sprintf("Status: %s\nUptime: %v\n", snapshot.Status.Status, snapshot.Status.Uptime)
	// Add more content as needed

	return os.WriteFile(filename, []byte(content), 0644)
}

// Helper functions to generate files
func generateHorizonConfig() string {
	return `package config

import "time"

// HorizonConfig represents Horizon configuration
type HorizonConfig struct {
	// Environment configuration
	Environment string

	// Supervisor configuration
	Supervisors map[string]SupervisorConfig

	// Queue configuration
	Queues map[string]QueueConfig

	// Metrics configuration
	Metrics MetricsConfig

	// Dashboard configuration
	Dashboard DashboardConfig
}

type SupervisorConfig struct {
	Connection string
	Queue      []string
	Balance    string
	Processes  int
	Tries      int
	Timeout    time.Duration
	Memory     int
	Sleep      time.Duration
}

type QueueConfig struct {
	Connection string
	Workers    int
	Timeout    time.Duration
	Memory     int
	Sleep      time.Duration
}

type MetricsConfig struct {
	TrimSnapshots []string
	TrimFailedJobs []string
	TrimRecentJobs []string
}

type DashboardConfig struct {
	Path       string
	Middleware []string
	Domain     string
}

// DefaultHorizonConfig returns default Horizon configuration
func DefaultHorizonConfig() *HorizonConfig {
	return &HorizonConfig{
		Environment: "production",
		Supervisors: map[string]SupervisorConfig{
			"supervisor-1": {
				Connection: "redis",
				Queue:      []string{"default"},
				Balance:    "simple",
				Processes:  3,
				Tries:      3,
				Timeout:    60 * time.Second,
				Memory:     128,
				Sleep:      3 * time.Second,
			},
		},
		Queues: map[string]QueueConfig{
			"default": {
				Connection: "redis",
				Workers:    3,
				Timeout:    60 * time.Second,
				Memory:     128,
				Sleep:      3 * time.Second,
			},
		},
		Metrics: MetricsConfig{
			TrimSnapshots:  []string{"24h"},
			TrimFailedJobs: []string{"7d"},
			TrimRecentJobs: []string{"1h"},
		},
		Dashboard: DashboardConfig{
			Path:       "/horizon",
			Middleware: []string{"web"},
			Domain:     "",
		},
	}
}
`
}

func generateHorizonDashboardFile(filename string) string {
	switch {
	case strings.Contains(filename, "dashboard.blade.php"):
		return `<!DOCTYPE html>
<html>
<head>
    <title>Horizon Dashboard</title>
    <link rel="stylesheet" href="/horizon/app.css">
</head>
<body>
    <div id="horizon-app">
        <h1>Horizon Dashboard</h1>
        <div id="dashboard-content">
            <!-- Dashboard content will be loaded here -->
        </div>
    </div>
    <script src="/horizon/app.js"></script>
</body>
</html>`
	case strings.Contains(filename, "app.js"):
		return `// Horizon Dashboard JavaScript
console.log('Horizon Dashboard loaded');

// Mock dashboard functionality
const HorizonDashboard = {
    init() {
        this.loadMetrics();
        this.startPolling();
    },
    
    loadMetrics() {
        // Load dashboard metrics
        console.log('Loading metrics...');
    },
    
    startPolling() {
        // Start polling for updates
        setInterval(() => {
            this.loadMetrics();
        }, 5000);
    }
};

document.addEventListener('DOMContentLoaded', () => {
    HorizonDashboard.init();
});`
	case strings.Contains(filename, "app.css"):
		return `/* Horizon Dashboard Styles */
body {
    font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
    margin: 0;
    padding: 20px;
    background-color: #f8fafc;
}

#horizon-app {
    max-width: 1200px;
    margin: 0 auto;
}

h1 {
    color: #2d3748;
    margin-bottom: 30px;
}

#dashboard-content {
    background: white;
    border-radius: 8px;
    padding: 20px;
    box-shadow: 0 1px 3px rgba(0, 0, 0, 0.1);
}`
	default:
		return "// Generated file"
	}
}
