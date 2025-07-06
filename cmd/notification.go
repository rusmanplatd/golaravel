package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/app/facades"
	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/framework"
	"github.com/spf13/cobra"
	"gorm.io/gorm"
)

var notificationCmd = &cobra.Command{
	Use:   "notification",
	Short: "Manage application notifications",
	Long:  `Manage application notifications with various operations like send, cleanup, stats, etc.`,
}

var notificationSendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send a notification",
	Long:  `Send a notification to a specific recipient or multiple recipients.`,
	RunE:  runNotificationSend,
}

var notificationCleanupCmd = &cobra.Command{
	Use:   "cleanup",
	Short: "Clean up old notifications",
	Long:  `Clean up old notifications from the database based on age or status.`,
	RunE:  runNotificationCleanup,
}

var notificationStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show notification statistics",
	Long:  `Display notification statistics and information.`,
	RunE:  runNotificationStats,
}

var notificationTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Test notification channels",
	Long:  `Test notification channels to ensure they are working correctly.`,
	RunE:  runNotificationTest,
}

var notificationRetryCmd = &cobra.Command{
	Use:   "retry",
	Short: "Retry failed notifications",
	Long:  `Retry failed notifications by ID or retry all failed notifications.`,
	RunE:  runNotificationRetry,
}

var notificationChannelsCmd = &cobra.Command{
	Use:   "channels",
	Short: "List available notification channels",
	Long:  `List all available notification channels and their status.`,
	RunE:  runNotificationChannels,
}

func init() {
	notificationCmd.AddCommand(notificationSendCmd)
	notificationCmd.AddCommand(notificationCleanupCmd)
	notificationCmd.AddCommand(notificationStatsCmd)
	notificationCmd.AddCommand(notificationTestCmd)
	notificationCmd.AddCommand(notificationRetryCmd)
	notificationCmd.AddCommand(notificationChannelsCmd)

	// Send command flags
	notificationSendCmd.Flags().StringP("type", "t", "info", "Notification type (info, success, warning, error)")
	notificationSendCmd.Flags().StringP("title", "", "", "Notification title")
	notificationSendCmd.Flags().StringP("message", "m", "", "Notification message (required)")
	notificationSendCmd.Flags().StringP("recipient", "r", "", "Recipient ID (required)")
	notificationSendCmd.Flags().StringP("email", "e", "", "Recipient email address")
	notificationSendCmd.Flags().StringP("channels", "c", "", "Comma-separated list of channels (mail,database,slack)")
	notificationSendCmd.Flags().StringP("template", "", "", "Template name to use")
	notificationSendCmd.Flags().StringP("data", "d", "", "JSON data for template variables")
	notificationSendCmd.Flags().BoolP("now", "n", false, "Send immediately (bypass queue)")
	notificationSendCmd.MarkFlagRequired("message")
	notificationSendCmd.MarkFlagRequired("recipient")

	// Cleanup command flags
	notificationCleanupCmd.Flags().IntP("days", "d", 30, "Delete notifications older than N days")
	notificationCleanupCmd.Flags().StringP("status", "s", "", "Delete notifications with specific status (sent, failed, pending)")
	notificationCleanupCmd.Flags().StringP("type", "t", "", "Delete notifications of specific type")
	notificationCleanupCmd.Flags().BoolP("dry-run", "", false, "Show what would be deleted without actually deleting")
	notificationCleanupCmd.Flags().BoolP("force", "f", false, "Force deletion without confirmation")

	// Stats command flags
	notificationStatsCmd.Flags().StringP("period", "p", "24h", "Time period for stats (1h, 24h, 7d, 30d)")
	notificationStatsCmd.Flags().StringP("channel", "c", "", "Show stats for specific channel")
	notificationStatsCmd.Flags().StringP("type", "t", "", "Show stats for specific notification type")

	// Test command flags
	notificationTestCmd.Flags().StringP("channel", "c", "all", "Channel to test (all, mail, database, slack)")
	notificationTestCmd.Flags().StringP("recipient", "r", "", "Test recipient ID")
	notificationTestCmd.Flags().StringP("email", "e", "", "Test email address")

	// Retry command flags
	notificationRetryCmd.Flags().StringP("id", "", "", "Specific notification ID to retry")
	notificationRetryCmd.Flags().BoolP("all", "a", false, "Retry all failed notifications")
	notificationRetryCmd.Flags().StringP("channel", "c", "", "Retry failed notifications for specific channel")
	notificationRetryCmd.Flags().IntP("limit", "l", 100, "Maximum number of notifications to retry")
}

func runNotificationSend(cmd *cobra.Command, args []string) error {
	notificationType, _ := cmd.Flags().GetString("type")
	title, _ := cmd.Flags().GetString("title")
	message, _ := cmd.Flags().GetString("message")
	recipientID, _ := cmd.Flags().GetString("recipient")
	email, _ := cmd.Flags().GetString("email")
	channelsStr, _ := cmd.Flags().GetString("channels")
	template, _ := cmd.Flags().GetString("template")
	dataStr, _ := cmd.Flags().GetString("data")
	sendNow, _ := cmd.Flags().GetBool("now")

	printInfo(fmt.Sprintf("Sending %s notification to recipient: %s", notificationType, recipientID))

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Initialize notification system
	if err := initializeNotificationSystem(app); err != nil {
		return fmt.Errorf("failed to initialize notification system: %w", err)
	}

	ctx := context.Background()

	// Build recipient
	recipient := facades.Notification().NewRecipient(recipientID)
	if email != "" {
		recipient = recipient.WithEmail(email)
	}

	// Parse channels
	var channels []string
	if channelsStr != "" {
		channels = strings.Split(channelsStr, ",")
		for i, ch := range channels {
			channels[i] = strings.TrimSpace(ch)
		}
	}

	// Build notification
	notification := facades.Notification().NewNotification(notificationType).
		WithTitle(title).
		WithMessage(message)

	if len(channels) > 0 {
		notification = notification.Via(channels...)
	}

	// Parse data if provided
	if dataStr != "" {
		// Simple key=value parsing for now
		pairs := strings.Split(dataStr, ",")
		for _, pair := range pairs {
			if kv := strings.SplitN(pair, "=", 2); len(kv) == 2 {
				notification = notification.WithData(strings.TrimSpace(kv[0]), strings.TrimSpace(kv[1]))
			}
		}
	}

	// Send notification
	var sendErr error
	if template != "" {
		// Send from template
		data := make(map[string]interface{})
		if dataStr != "" {
			pairs := strings.Split(dataStr, ",")
			for _, pair := range pairs {
				if kv := strings.SplitN(pair, "=", 2); len(kv) == 2 {
					data[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
				}
			}
		}
		sendErr = facades.Notification().SendFromTemplate(ctx, template, recipient.Build(), data)
	} else if sendNow {
		if len(channels) > 0 {
			sendErr = facades.Notification().SendNowVia(ctx, notification.Build(), recipient.Build(), channels)
		} else {
			sendErr = facades.Notification().SendNow(ctx, notification.Build(), recipient.Build())
		}
	} else {
		if len(channels) > 0 {
			sendErr = facades.Notification().SendVia(ctx, notification.Build(), recipient.Build(), channels)
		} else {
			sendErr = facades.Notification().Send(ctx, notification.Build(), recipient.Build())
		}
	}

	if sendErr != nil {
		printError(fmt.Sprintf("Failed to send notification: %v", sendErr))
		return sendErr
	}

	printSuccess("Notification sent successfully!")
	return nil
}

func runNotificationCleanup(cmd *cobra.Command, args []string) error {
	days, _ := cmd.Flags().GetInt("days")
	status, _ := cmd.Flags().GetString("status")
	notificationType, _ := cmd.Flags().GetString("type")
	dryRun, _ := cmd.Flags().GetBool("dry-run")
	force, _ := cmd.Flags().GetBool("force")

	printInfo(fmt.Sprintf("Cleaning up notifications older than %d days", days))

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get database connection
	db, err := getDatabase(app)
	if err != nil {
		return err
	}

	// Build query
	query := db.Model(&models.Notification{}).Where("created_at < ?", time.Now().AddDate(0, 0, -days))

	if status != "" {
		query = query.Where("status = ?", status)
	}

	if notificationType != "" {
		query = query.Where("type = ?", notificationType)
	}

	// Get count
	var count int64
	if err := query.Count(&count).Error; err != nil {
		return fmt.Errorf("failed to count notifications: %w", err)
	}

	if count == 0 {
		printInfo("No notifications found matching criteria")
		return nil
	}

	printInfo(fmt.Sprintf("Found %d notifications to delete", count))

	if dryRun {
		printWarning("Dry run mode - no notifications will be deleted")
		return nil
	}

	if !force {
		printWarning(fmt.Sprintf("This will permanently delete %d notifications", count))
		printWarning("Use --force flag to proceed")
		return nil
	}

	// Delete notifications
	if err := query.Delete(&models.Notification{}).Error; err != nil {
		printError(fmt.Sprintf("Failed to delete notifications: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Successfully deleted %d notifications", count))
	return nil
}

func runNotificationStats(cmd *cobra.Command, args []string) error {
	period, _ := cmd.Flags().GetString("period")
	channel, _ := cmd.Flags().GetString("channel")
	notificationType, _ := cmd.Flags().GetString("type")

	printInfo(fmt.Sprintf("Retrieving notification statistics for period: %s", period))

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get database connection
	db, err := getDatabase(app)
	if err != nil {
		return err
	}

	// Parse period
	var since time.Time
	switch period {
	case "1h":
		since = time.Now().Add(-1 * time.Hour)
	case "24h":
		since = time.Now().Add(-24 * time.Hour)
	case "7d":
		since = time.Now().Add(-7 * 24 * time.Hour)
	case "30d":
		since = time.Now().Add(-30 * 24 * time.Hour)
	default:
		return fmt.Errorf("invalid period: %s (use 1h, 24h, 7d, or 30d)", period)
	}

	// Build base query
	query := db.Model(&models.Notification{}).Where("created_at >= ?", since)

	if channel != "" {
		query = query.Where("channel = ?", channel)
	}

	if notificationType != "" {
		query = query.Where("type = ?", notificationType)
	}

	// Get total count
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return fmt.Errorf("failed to count total notifications: %w", err)
	}

	// Get counts by status
	var sent, failed, pending int64
	query.Where("status = ?", "sent").Count(&sent)
	query.Where("status = ?", "failed").Count(&failed)
	query.Where("status = ?", "pending").Count(&pending)

	// Display statistics
	printInfo("Notification Statistics:")
	printInfo(fmt.Sprintf("- Period: %s", period))
	if channel != "" {
		printInfo(fmt.Sprintf("- Channel: %s", channel))
	}
	if notificationType != "" {
		printInfo(fmt.Sprintf("- Type: %s", notificationType))
	}
	printInfo(fmt.Sprintf("- Total: %d", total))
	printInfo(fmt.Sprintf("- Sent: %d", sent))
	printInfo(fmt.Sprintf("- Failed: %d", failed))
	printInfo(fmt.Sprintf("- Pending: %d", pending))

	// Calculate success rate
	if total > 0 {
		successRate := float64(sent) / float64(total) * 100
		printInfo(fmt.Sprintf("- Success Rate: %.2f%%", successRate))
	}

	printSuccess("Statistics retrieved successfully!")
	return nil
}

func runNotificationTest(cmd *cobra.Command, args []string) error {
	channel, _ := cmd.Flags().GetString("channel")
	recipientID, _ := cmd.Flags().GetString("recipient")
	email, _ := cmd.Flags().GetString("email")

	printInfo(fmt.Sprintf("Testing notification channel: %s", channel))

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Initialize notification system
	if err := initializeNotificationSystem(app); err != nil {
		return fmt.Errorf("failed to initialize notification system: %w", err)
	}

	ctx := context.Background()

	// Default test recipient
	if recipientID == "" {
		recipientID = "test-recipient"
	}
	if email == "" {
		email = "test@example.com"
	}

	// Build test recipient
	recipient := facades.Notification().NewRecipient(recipientID).
		WithEmail(email).
		WithSlack("#general").
		Build()

	// Test notification
	notification := facades.Notification().NewNotification("info").
		WithTitle("Test Notification").
		WithMessage("This is a test notification to verify channel functionality").
		WithData("test_time", time.Now().Format(time.RFC3339)).
		Build()

	// Test specific channel or all channels
	if channel == "all" {
		channels := facades.Notification().GetChannelNames()
		printInfo(fmt.Sprintf("Testing all channels: %v", channels))

		for _, ch := range channels {
			printInfo(fmt.Sprintf("Testing channel: %s", ch))
			if err := facades.Notification().SendNowVia(ctx, notification, recipient, []string{ch}); err != nil {
				printError(fmt.Sprintf("Channel %s failed: %v", ch, err))
			} else {
				printSuccess(fmt.Sprintf("Channel %s passed", ch))
			}
		}
	} else {
		if err := facades.Notification().SendNowVia(ctx, notification, recipient, []string{channel}); err != nil {
			printError(fmt.Sprintf("Channel test failed: %v", err))
			return err
		}
		printSuccess(fmt.Sprintf("Channel %s test passed", channel))
	}

	return nil
}

func runNotificationRetry(cmd *cobra.Command, args []string) error {
	id, _ := cmd.Flags().GetString("id")
	all, _ := cmd.Flags().GetBool("all")
	channel, _ := cmd.Flags().GetString("channel")
	limit, _ := cmd.Flags().GetInt("limit")

	if !all && id == "" {
		return fmt.Errorf("either --id or --all flag is required")
	}

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Get database connection
	db, err := getDatabase(app)
	if err != nil {
		return err
	}

	// Initialize notification system
	if err := initializeNotificationSystem(app); err != nil {
		return fmt.Errorf("failed to initialize notification system: %w", err)
	}

	ctx := context.Background()

	if id != "" {
		// Retry specific notification
		printInfo(fmt.Sprintf("Retrying notification: %s", id))

		var notification models.Notification
		if err := db.Where("id = ? AND status = ?", id, "failed").First(&notification).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				printError("Notification not found or not in failed status")
				return nil
			}
			return fmt.Errorf("failed to find notification: %w", err)
		}

		// Update status to pending for retry
		if err := db.Model(&notification).Update("status", "pending").Error; err != nil {
			return fmt.Errorf("failed to update notification status: %w", err)
		}

		printSuccess("Notification marked for retry")
	} else {
		// Retry all failed notifications
		printInfo("Retrying all failed notifications")

		query := db.Model(&models.Notification{}).Where("status = ?", "failed")
		if channel != "" {
			query = query.Where("channel = ?", channel)
		}

		// Get count
		var count int64
		if err := query.Count(&count).Error; err != nil {
			return fmt.Errorf("failed to count failed notifications: %w", err)
		}

		if count == 0 {
			printInfo("No failed notifications found")
			return nil
		}

		if count > int64(limit) {
			count = int64(limit)
			query = query.Limit(limit)
		}

		// Update status to pending for retry
		if err := query.Update("status", "pending").Error; err != nil {
			return fmt.Errorf("failed to update notification status: %w", err)
		}

		printSuccess(fmt.Sprintf("Marked %d notifications for retry", count))
	}

	return nil
}

func runNotificationChannels(cmd *cobra.Command, args []string) error {
	printInfo("Retrieving notification channels...")

	app, err := framework.NewApplication()
	if err != nil {
		return fmt.Errorf("failed to initialize application: %w", err)
	}

	// Initialize notification system
	if err := initializeNotificationSystem(app); err != nil {
		return fmt.Errorf("failed to initialize notification system: %w", err)
	}

	channels := facades.Notification().GetChannels()
	channelNames := facades.Notification().GetChannelNames()

	printInfo("Available Notification Channels:")
	for _, name := range channelNames {
		if channel, exists := channels[name]; exists {
			printInfo(fmt.Sprintf("- %s: %T", name, channel))
		} else {
			printInfo(fmt.Sprintf("- %s: (not loaded)", name))
		}
	}

	printSuccess(fmt.Sprintf("Found %d notification channels", len(channelNames)))
	return nil
}

// Helper functions
func initializeNotificationSystem(app *framework.Application) error {
	// This would typically be done in a service provider
	// For now, we'll just ensure the facade is initialized
	_ = facades.Notification()
	return nil
}

func getDatabase(app *framework.Application) (*gorm.DB, error) {
	// Get database connection from container
	// This is a simplified version - in practice, you'd get it from the container
	db, err := app.Container.Get("database")
	if err != nil {
		return nil, fmt.Errorf("failed to get database from container: %w", err)
	}

	gormDB, ok := db.(*gorm.DB)
	if !ok {
		return nil, fmt.Errorf("database is not a *gorm.DB instance")
	}

	return gormDB, nil
}
