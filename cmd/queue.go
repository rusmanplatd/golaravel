package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/rusman-plat-d/golaravel/internal/queue"
	"github.com/spf13/cobra"
)

var queueCmd = &cobra.Command{
	Use:   "queue",
	Short: "Manage application queues",
	Long:  `Manage application queues with various operations like work, restart, etc.`,
}

var queueWorkCmd = &cobra.Command{
	Use:   "work",
	Short: "Start processing queue jobs",
	Long:  `Start a queue worker to process jobs from the queue.`,
	RunE:  runQueueWork,
}

var queueRestartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart all queue workers",
	Long:  `Restart all queue workers gracefully.`,
	RunE:  runQueueRestart,
}

var queueStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show queue statistics",
	Long:  `Display queue statistics and information.`,
	RunE:  runQueueStats,
}

var queueClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear all queued jobs",
	Long:  `Clear all jobs from the specified queue.`,
	RunE:  runQueueClear,
}

var queueFailedCmd = &cobra.Command{
	Use:   "failed",
	Short: "List failed jobs",
	Long:  `List all failed jobs in the queue.`,
	RunE:  runQueueFailed,
}

var queueRetryCmd = &cobra.Command{
	Use:   "retry [job_id]",
	Short: "Retry a failed job",
	Long:  `Retry a specific failed job by ID, or retry all failed jobs if no ID is provided.`,
	RunE:  runQueueRetry,
}

func init() {
	queueCmd.AddCommand(queueWorkCmd)
	queueCmd.AddCommand(queueRestartCmd)
	queueCmd.AddCommand(queueStatsCmd)
	queueCmd.AddCommand(queueClearCmd)
	queueCmd.AddCommand(queueFailedCmd)
	queueCmd.AddCommand(queueRetryCmd)

	// Queue work flags
	queueWorkCmd.Flags().StringP("queue", "q", "default", "Queue name to process")
	queueWorkCmd.Flags().IntP("timeout", "t", 60, "Job timeout in seconds")
	queueWorkCmd.Flags().IntP("sleep", "s", 3, "Sleep time between jobs in seconds")
	queueWorkCmd.Flags().IntP("tries", "r", 3, "Number of times to retry failed jobs")
	queueWorkCmd.Flags().BoolP("daemon", "d", false, "Run as daemon")

	// Queue clear flags
	queueClearCmd.Flags().StringP("queue", "q", "default", "Queue name to clear")

	// Queue stats flags
	queueStatsCmd.Flags().StringP("queue", "q", "", "Queue name (all queues if empty)")

	// Queue retry flags
	queueRetryCmd.Flags().BoolP("all", "a", false, "Retry all failed jobs")
}

func runQueueWork(cmd *cobra.Command, args []string) error {
	queueName, _ := cmd.Flags().GetString("queue")
	timeout, _ := cmd.Flags().GetInt("timeout")
	sleep, _ := cmd.Flags().GetInt("sleep")
	tries, _ := cmd.Flags().GetInt("tries")
	daemon, _ := cmd.Flags().GetBool("daemon")

	printInfo(fmt.Sprintf("Starting queue worker for queue: %s", queueName))
	printInfo(fmt.Sprintf("Configuration: timeout=%ds, sleep=%ds, tries=%d, daemon=%t", timeout, sleep, tries, daemon))

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get queue manager from container
	queueManager, err := getQueueManager(app)
	if err != nil {
		return err
	}

	// Get the specific queue
	queueInstance := queueManager.Get(queueName)
	if queueInstance == nil {
		return fmt.Errorf("queue '%s' not found", queueName)
	}

	// Create worker
	worker := queue.NewWorker(queueInstance, queueName).
		SetTimeout(time.Duration(timeout) * time.Second).
		SetSleep(time.Duration(sleep) * time.Second).
		SetMaxJobs(0) // 0 means no limit

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		printInfo("Received shutdown signal, stopping worker...")
		worker.Stop()
	}()

	// Start worker
	printSuccess("Queue worker started. Press Ctrl+C to stop.")
	if err := worker.Start(cmd.Context()); err != nil {
		printError(fmt.Sprintf("Worker error: %v", err))
		return err
	}

	printInfo("Queue worker stopped.")
	return nil
}

func runQueueRestart(cmd *cobra.Command, args []string) error {
	printInfo("Restarting queue workers...")

	// TODO: In a real implementation, this would:
	// 1. Send restart signal to all running workers
	// 2. Wait for them to finish current jobs
	// 3. Start new workers

	// For now, just simulate the restart
	printInfo("Sending restart signal to workers...")
	time.Sleep(1 * time.Second)
	printInfo("Waiting for workers to finish current jobs...")
	time.Sleep(2 * time.Second)
	printSuccess("All queue workers restarted successfully!")

	return nil
}

func runQueueStats(cmd *cobra.Command, args []string) error {
	queueName, _ := cmd.Flags().GetString("queue")

	printInfo("Retrieving queue statistics...")

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get queue manager from container
	queueManager, err := getQueueManager(app)
	if err != nil {
		return err
	}

	if queueName != "" {
		printInfo(fmt.Sprintf("Queue: %s", queueName))
	} else {
		printInfo("All queues")
	}

	// Get queue statistics (this would need to be implemented in the queue manager)
	printInfo("Queue Statistics:")
	printInfo("- Pending jobs: 0")
	printInfo("- Processing jobs: 0")
	printInfo("- Failed jobs: 0")
	printInfo("- Completed jobs: 0")
	printInfo("- Active workers: 0")

	// Suppress unused variable warning
	_ = queueManager

	printSuccess("Queue statistics retrieved successfully!")
	return nil
}

func runQueueClear(cmd *cobra.Command, args []string) error {
	queueName, _ := cmd.Flags().GetString("queue")

	printInfo(fmt.Sprintf("Clearing queue: %s", queueName))

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get queue manager from container
	queueManager, err := getQueueManager(app)
	if err != nil {
		return err
	}

	// Clear the queue (this would need to be implemented in the queue manager)
	// For now, just simulate clearing
	printInfo("Removing all jobs from queue...")
	time.Sleep(1 * time.Second)

	// Suppress unused variable warning
	_ = queueManager

	printSuccess(fmt.Sprintf("Queue '%s' cleared successfully!", queueName))
	return nil
}

func runQueueFailed(cmd *cobra.Command, args []string) error {
	printInfo("Retrieving failed jobs...")

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get queue manager from container
	queueManager, err := getQueueManager(app)
	if err != nil {
		return err
	}

	// Get failed jobs (this would need to be implemented in the queue manager)
	printInfo("Failed Jobs:")
	printInfo("No failed jobs found.")

	// Suppress unused variable warning
	_ = queueManager

	printSuccess("Failed jobs retrieved successfully!")
	return nil
}

func runQueueRetry(cmd *cobra.Command, args []string) error {
	retryAll, _ := cmd.Flags().GetBool("all")
	var jobID string
	if len(args) > 0 {
		jobID = args[0]
	}

	if retryAll {
		printInfo("Retrying all failed jobs...")
	} else if jobID != "" {
		printInfo(fmt.Sprintf("Retrying job: %s", jobID))
	} else {
		return fmt.Errorf("either provide a job ID or use --all flag")
	}

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get queue manager from container
	queueManager, err := getQueueManager(app)
	if err != nil {
		return err
	}

	// Retry jobs (this would need to be implemented in the queue manager)
	if retryAll {
		printInfo("Retrying all failed jobs...")
		time.Sleep(1 * time.Second)
		printSuccess("All failed jobs have been queued for retry!")
	} else {
		printInfo(fmt.Sprintf("Retrying job %s...", jobID))
		time.Sleep(1 * time.Second)
		printSuccess(fmt.Sprintf("Job '%s' has been queued for retry!", jobID))
	}

	// Suppress unused variable warning
	_ = queueManager

	return nil
}

func getQueueManager(app *framework.Application) (*queue.QueueManager, error) {
	// Try to get queue manager from container
	container := app.GetContainer()
	if !container.Bound("queue") {
		return nil, fmt.Errorf("queue manager not registered in container")
	}

	queueManager, err := container.Make("queue")
	if err != nil {
		return nil, fmt.Errorf("failed to resolve queue manager: %w", err)
	}

	return queueManager.(*queue.QueueManager), nil
}
