package cmd

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

// Mail command group
var mailCmd = &cobra.Command{
	Use:   "mail",
	Short: "Mail management and testing commands",
	Long:  `Manage and test email functionality including sending test emails and checking mail configuration.`,
}

// mail:test command
var mailTestCmd = &cobra.Command{
	Use:   "test [recipient]",
	Short: "Send a test email",
	Long:  `Send a test email to verify mail configuration and delivery.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runMailTest,
}

// mail:send command
var mailSendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send an email",
	Long:  `Send an email with specified content and recipients.`,
	RunE:  runMailSend,
}

// mail:config command
var mailConfigCmd = &cobra.Command{
	Use:   "config",
	Short: "Show mail configuration",
	Long:  `Display current mail configuration and test connectivity.`,
	RunE:  runMailConfig,
}

// mail:queue command
var mailQueueCmd = &cobra.Command{
	Use:   "queue",
	Short: "Manage mail queue",
	Long:  `Manage queued emails including listing, retrying, and clearing.`,
}

// mail:queue:list command
var mailQueueListCmd = &cobra.Command{
	Use:   "list",
	Short: "List queued emails",
	Long:  `List all emails in the mail queue with their status.`,
	RunE:  runMailQueueList,
}

// mail:queue:retry command
var mailQueueRetryCmd = &cobra.Command{
	Use:   "retry [email_id]",
	Short: "Retry failed email",
	Long:  `Retry sending a failed email by ID, or retry all failed emails.`,
	Args:  cobra.MaximumNArgs(1),
	RunE:  runMailQueueRetry,
}

// mail:queue:clear command
var mailQueueClearCmd = &cobra.Command{
	Use:   "clear",
	Short: "Clear mail queue",
	Long:  `Clear emails from the mail queue based on status or age.`,
	RunE:  runMailQueueClear,
}

// mail:templates command
var mailTemplatesCmd = &cobra.Command{
	Use:   "templates",
	Short: "Manage mail templates",
	Long:  `Manage email templates including listing, testing, and validation.`,
}

// mail:templates:list command
var mailTemplatesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List mail templates",
	Long:  `List all available mail templates.`,
	RunE:  runMailTemplatesList,
}

// mail:templates:test command
var mailTemplatesTestCmd = &cobra.Command{
	Use:   "test [template] [recipient]",
	Short: "Test a mail template",
	Long:  `Send a test email using a specific template.`,
	Args:  cobra.ExactArgs(2),
	RunE:  runMailTemplatesTest,
}

// mail:stats command
var mailStatsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show mail statistics",
	Long:  `Display email sending statistics and metrics.`,
	RunE:  runMailStats,
}

func init() {
	rootCmd.AddCommand(mailCmd)
	mailCmd.AddCommand(mailTestCmd)
	mailCmd.AddCommand(mailSendCmd)
	mailCmd.AddCommand(mailConfigCmd)
	mailCmd.AddCommand(mailQueueCmd)
	mailCmd.AddCommand(mailTemplatesCmd)
	mailCmd.AddCommand(mailStatsCmd)

	// Queue subcommands
	mailQueueCmd.AddCommand(mailQueueListCmd)
	mailQueueCmd.AddCommand(mailQueueRetryCmd)
	mailQueueCmd.AddCommand(mailQueueClearCmd)

	// Templates subcommands
	mailTemplatesCmd.AddCommand(mailTemplatesListCmd)
	mailTemplatesCmd.AddCommand(mailTemplatesTestCmd)

	// Add flags for mail:test
	mailTestCmd.Flags().StringP("subject", "s", "Test Email", "Email subject")
	mailTestCmd.Flags().StringP("template", "t", "test", "Email template to use")
	mailTestCmd.Flags().BoolP("html", "", true, "Send as HTML email")
	mailTestCmd.Flags().BoolP("queue", "q", false, "Queue the email instead of sending immediately")

	// Add flags for mail:send
	mailSendCmd.Flags().StringP("to", "", "", "Recipient email address")
	mailSendCmd.Flags().StringP("cc", "", "", "CC recipients (comma-separated)")
	mailSendCmd.Flags().StringP("bcc", "", "", "BCC recipients (comma-separated)")
	mailSendCmd.Flags().StringP("subject", "s", "", "Email subject")
	mailSendCmd.Flags().StringP("body", "b", "", "Email body")
	mailSendCmd.Flags().StringP("template", "t", "", "Email template to use")
	mailSendCmd.Flags().StringSliceP("attachments", "a", []string{}, "File attachments")
	mailSendCmd.Flags().BoolP("html", "", true, "Send as HTML email")
	mailSendCmd.Flags().BoolP("queue", "q", false, "Queue the email")

	// Add flags for mail:config
	mailConfigCmd.Flags().BoolP("test", "t", false, "Test mail connection")
	mailConfigCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for mail:queue:list
	mailQueueListCmd.Flags().StringP("status", "s", "", "Filter by status (pending, sent, failed)")
	mailQueueListCmd.Flags().IntP("limit", "l", 20, "Limit number of results")
	mailQueueListCmd.Flags().BoolP("json", "j", false, "Output in JSON format")

	// Add flags for mail:queue:clear
	mailQueueClearCmd.Flags().StringP("status", "s", "", "Clear emails with specific status")
	mailQueueClearCmd.Flags().IntP("days", "d", 7, "Clear emails older than X days")
	mailQueueClearCmd.Flags().BoolP("force", "f", false, "Force clear without confirmation")

	// Add flags for mail:templates:test
	mailTemplatesTestCmd.Flags().StringP("data", "d", "{}", "Template data as JSON")
	mailTemplatesTestCmd.Flags().BoolP("queue", "q", false, "Queue the test email")

	// Add flags for mail:stats
	mailStatsCmd.Flags().StringP("period", "p", "24h", "Statistics period (1h, 24h, 7d, 30d)")
	mailStatsCmd.Flags().BoolP("detailed", "d", false, "Show detailed statistics")
	mailStatsCmd.Flags().BoolP("json", "j", false, "Output in JSON format")
}

func runMailTest(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	recipient := args[0]
	subject, _ := cmd.Flags().GetString("subject")
	template, _ := cmd.Flags().GetString("template")
	html, _ := cmd.Flags().GetBool("html")
	queue, _ := cmd.Flags().GetBool("queue")

	if verbose {
		printInfo(fmt.Sprintf("Sending test email to %s...", recipient))
	}

	manager := NewMailManager()
	config := MailTestConfig{
		Recipient: recipient,
		Subject:   subject,
		Template:  template,
		HTML:      html,
		Queue:     queue,
	}

	result, err := manager.SendTest(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to send test email: %v", err))
		return err
	}

	displayMailTestResult(result, verbose)
	return nil
}

func runMailSend(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	to, _ := cmd.Flags().GetString("to")
	cc, _ := cmd.Flags().GetString("cc")
	bcc, _ := cmd.Flags().GetString("bcc")
	subject, _ := cmd.Flags().GetString("subject")
	body, _ := cmd.Flags().GetString("body")
	template, _ := cmd.Flags().GetString("template")
	attachments, _ := cmd.Flags().GetStringSlice("attachments")
	html, _ := cmd.Flags().GetBool("html")
	queue, _ := cmd.Flags().GetBool("queue")

	if to == "" {
		return fmt.Errorf("recipient email is required (--to)")
	}

	if subject == "" {
		return fmt.Errorf("email subject is required (--subject)")
	}

	if body == "" && template == "" {
		return fmt.Errorf("email body or template is required (--body or --template)")
	}

	if verbose {
		printInfo(fmt.Sprintf("Sending email to %s...", to))
	}

	manager := NewMailManager()
	config := MailSendConfig{
		To:          to,
		CC:          cc,
		BCC:         bcc,
		Subject:     subject,
		Body:        body,
		Template:    template,
		Attachments: attachments,
		HTML:        html,
		Queue:       queue,
	}

	result, err := manager.Send(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to send email: %v", err))
		return err
	}

	displayMailSendResult(result, verbose)
	return nil
}

func runMailConfig(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	test, _ := cmd.Flags().GetBool("test")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Getting mail configuration...")
	}

	manager := NewMailManager()
	config, err := manager.GetConfig(test)
	if err != nil {
		printError(fmt.Sprintf("Failed to get mail configuration: %v", err))
		return err
	}

	if jsonOutput {
		return outputMailConfigAsJSON(config)
	}

	displayMailConfig(config, verbose)
	return nil
}

func runMailQueueList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	status, _ := cmd.Flags().GetString("status")
	limit, _ := cmd.Flags().GetInt("limit")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Listing queued emails...")
	}

	manager := NewMailManager()
	config := MailQueueListConfig{
		Status: status,
		Limit:  limit,
	}

	emails, err := manager.ListQueuedEmails(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to list queued emails: %v", err))
		return err
	}

	if jsonOutput {
		return outputQueuedEmailsAsJSON(emails)
	}

	displayQueuedEmails(emails, verbose)
	return nil
}

func runMailQueueRetry(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	var emailID string
	if len(args) > 0 {
		emailID = args[0]
	}

	if verbose {
		if emailID != "" {
			printInfo(fmt.Sprintf("Retrying email %s...", emailID))
		} else {
			printInfo("Retrying all failed emails...")
		}
	}

	manager := NewMailManager()
	result, err := manager.RetryEmails(emailID)
	if err != nil {
		printError(fmt.Sprintf("Failed to retry emails: %v", err))
		return err
	}

	if emailID != "" {
		printSuccess(fmt.Sprintf("Email %s retried successfully", emailID))
	} else {
		printSuccess(fmt.Sprintf("Retried %d failed emails", result.Count))
	}

	return nil
}

func runMailQueueClear(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	status, _ := cmd.Flags().GetString("status")
	days, _ := cmd.Flags().GetInt("days")
	force, _ := cmd.Flags().GetBool("force")

	if verbose {
		printInfo("Clearing mail queue...")
	}

	manager := NewMailManager()
	config := MailQueueClearConfig{
		Status: status,
		Days:   days,
		Force:  force,
	}

	result, err := manager.ClearQueue(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to clear mail queue: %v", err))
		return err
	}

	printSuccess(fmt.Sprintf("Cleared %d emails from queue", result.Count))
	return nil
}

func runMailTemplatesList(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)

	if verbose {
		printInfo("Listing mail templates...")
	}

	manager := NewMailManager()
	templates, err := manager.ListTemplates()
	if err != nil {
		printError(fmt.Sprintf("Failed to list templates: %v", err))
		return err
	}

	displayMailTemplates(templates, verbose)
	return nil
}

func runMailTemplatesTest(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	template := args[0]
	recipient := args[1]
	data, _ := cmd.Flags().GetString("data")
	queue, _ := cmd.Flags().GetBool("queue")

	if verbose {
		printInfo(fmt.Sprintf("Testing template '%s' with recipient %s...", template, recipient))
	}

	manager := NewMailManager()
	config := MailTemplateTestConfig{
		Template:  template,
		Recipient: recipient,
		Data:      data,
		Queue:     queue,
	}

	result, err := manager.TestTemplate(config)
	if err != nil {
		printError(fmt.Sprintf("Failed to test template: %v", err))
		return err
	}

	displayMailTestResult(result, verbose)
	return nil
}

func runMailStats(cmd *cobra.Command, args []string) error {
	verbose := getVerbose(cmd)
	period, _ := cmd.Flags().GetString("period")
	detailed, _ := cmd.Flags().GetBool("detailed")
	jsonOutput, _ := cmd.Flags().GetBool("json")

	if verbose {
		printInfo("Getting mail statistics...")
	}

	manager := NewMailManager()
	stats, err := manager.GetStats(period, detailed)
	if err != nil {
		printError(fmt.Sprintf("Failed to get mail statistics: %v", err))
		return err
	}

	if jsonOutput {
		return outputMailStatsAsJSON(stats)
	}

	displayMailStats(stats, verbose)
	return nil
}

// MailManager handles mail operations
type MailManager struct{}

func NewMailManager() *MailManager {
	return &MailManager{}
}

// Configuration structs
type MailTestConfig struct {
	Recipient string
	Subject   string
	Template  string
	HTML      bool
	Queue     bool
}

type MailSendConfig struct {
	To          string
	CC          string
	BCC         string
	Subject     string
	Body        string
	Template    string
	Attachments []string
	HTML        bool
	Queue       bool
}

type MailQueueListConfig struct {
	Status string
	Limit  int
}

type MailQueueClearConfig struct {
	Status string
	Days   int
	Force  bool
}

type MailTemplateTestConfig struct {
	Template  string
	Recipient string
	Data      string
	Queue     bool
}

// Result structs
type MailTestResult struct {
	Success   bool      `json:"success"`
	MessageID string    `json:"message_id"`
	Recipient string    `json:"recipient"`
	Subject   string    `json:"subject"`
	Template  string    `json:"template"`
	SentAt    time.Time `json:"sent_at"`
	Queued    bool      `json:"queued"`
	Error     string    `json:"error,omitempty"`
}

type MailSendResult struct {
	Success     bool      `json:"success"`
	MessageID   string    `json:"message_id"`
	Recipients  []string  `json:"recipients"`
	Subject     string    `json:"subject"`
	SentAt      time.Time `json:"sent_at"`
	Queued      bool      `json:"queued"`
	Attachments int       `json:"attachments"`
	Error       string    `json:"error,omitempty"`
}

type MailConfig struct {
	Driver      string            `json:"driver"`
	Host        string            `json:"host"`
	Port        int               `json:"port"`
	Username    string            `json:"username"`
	Encryption  string            `json:"encryption"`
	FromAddress string            `json:"from_address"`
	FromName    string            `json:"from_name"`
	Connected   bool              `json:"connected"`
	TestResult  *MailTestResult   `json:"test_result,omitempty"`
	Settings    map[string]string `json:"settings"`
}

type QueuedEmail struct {
	ID          string     `json:"id"`
	To          []string   `json:"to"`
	CC          []string   `json:"cc"`
	BCC         []string   `json:"bcc"`
	Subject     string     `json:"subject"`
	Template    string     `json:"template"`
	Status      string     `json:"status"`
	Attempts    int        `json:"attempts"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	ScheduledAt time.Time  `json:"scheduled_at"`
	SentAt      *time.Time `json:"sent_at,omitempty"`
	Error       string     `json:"error,omitempty"`
}

type MailTemplate struct {
	Name        string    `json:"name"`
	Subject     string    `json:"subject"`
	Path        string    `json:"path"`
	Type        string    `json:"type"`
	Variables   []string  `json:"variables"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type MailStats struct {
	Period      string          `json:"period"`
	TotalSent   int             `json:"total_sent"`
	TotalFailed int             `json:"total_failed"`
	TotalQueued int             `json:"total_queued"`
	SendRate    float64         `json:"send_rate"`
	FailureRate float64         `json:"failure_rate"`
	Templates   map[string]int  `json:"templates"`
	Domains     map[string]int  `json:"domains,omitempty"`
	Hourly      map[string]int  `json:"hourly,omitempty"`
	TopErrors   []MailErrorStat `json:"top_errors,omitempty"`
}

type MailErrorStat struct {
	Error string `json:"error"`
	Count int    `json:"count"`
}

type MailRetryResult struct {
	Count int `json:"count"`
}

type MailClearResult struct {
	Count int `json:"count"`
}

// Implementation methods
func (mm *MailManager) SendTest(config MailTestConfig) (*MailTestResult, error) {
	// Mock implementation
	result := &MailTestResult{
		Success:   true,
		MessageID: "01HN5Q7J8K9L0M1N2O3P4Q5R6S",
		Recipient: config.Recipient,
		Subject:   config.Subject,
		Template:  config.Template,
		SentAt:    time.Now(),
		Queued:    config.Queue,
	}

	return result, nil
}

func (mm *MailManager) Send(config MailSendConfig) (*MailSendResult, error) {
	// Mock implementation
	recipients := []string{config.To}
	if config.CC != "" {
		recipients = append(recipients, strings.Split(config.CC, ",")...)
	}
	if config.BCC != "" {
		recipients = append(recipients, strings.Split(config.BCC, ",")...)
	}

	result := &MailSendResult{
		Success:     true,
		MessageID:   "01HN5Q7J8K9L0M1N2O3P4Q5R6T",
		Recipients:  recipients,
		Subject:     config.Subject,
		SentAt:      time.Now(),
		Queued:      config.Queue,
		Attachments: len(config.Attachments),
	}

	return result, nil
}

func (mm *MailManager) GetConfig(test bool) (*MailConfig, error) {
	// Mock implementation
	config := &MailConfig{
		Driver:      "smtp",
		Host:        "smtp.example.com",
		Port:        587,
		Username:    "user@example.com",
		Encryption:  "tls",
		FromAddress: "noreply@example.com",
		FromName:    "GoLaravel App",
		Connected:   true,
		Settings: map[string]string{
			"timeout":    "30s",
			"keep_alive": "true",
			"pool_size":  "10",
		},
	}

	if test {
		testResult := &MailTestResult{
			Success:   true,
			MessageID: "test-" + time.Now().Format("20060102150405"),
			Recipient: "test@example.com",
			Subject:   "Connection Test",
			SentAt:    time.Now(),
		}
		config.TestResult = testResult
	}

	return config, nil
}

func (mm *MailManager) ListQueuedEmails(config MailQueueListConfig) ([]*QueuedEmail, error) {
	// Mock implementation
	emails := []*QueuedEmail{
		{
			ID:          "01HN5Q7J8K9L0M1N2O3P4Q5R6U",
			To:          []string{"user@example.com"},
			Subject:     "Welcome Email",
			Template:    "welcome",
			Status:      "pending",
			Attempts:    0,
			CreatedAt:   time.Now().Add(-time.Hour),
			UpdatedAt:   time.Now().Add(-time.Hour),
			ScheduledAt: time.Now().Add(-time.Minute * 30),
		},
		{
			ID:          "01HN5Q7J8K9L0M1N2O3P4Q5R6V",
			To:          []string{"admin@example.com"},
			Subject:     "Password Reset",
			Template:    "password-reset",
			Status:      "sent",
			Attempts:    1,
			CreatedAt:   time.Now().Add(-time.Hour * 2),
			UpdatedAt:   time.Now().Add(-time.Hour),
			ScheduledAt: time.Now().Add(-time.Hour),
			SentAt:      &[]time.Time{time.Now().Add(-time.Hour)}[0],
		},
		{
			ID:          "01HN5Q7J8K9L0M1N2O3P4Q5R6W",
			To:          []string{"failed@example.com"},
			Subject:     "Newsletter",
			Template:    "newsletter",
			Status:      "failed",
			Attempts:    3,
			CreatedAt:   time.Now().Add(-time.Hour * 3),
			UpdatedAt:   time.Now().Add(-time.Minute * 30),
			ScheduledAt: time.Now().Add(-time.Hour * 2),
			Error:       "SMTP connection failed",
		},
	}

	// Apply filters
	var filtered []*QueuedEmail
	for _, email := range emails {
		if config.Status != "" && email.Status != config.Status {
			continue
		}
		filtered = append(filtered, email)
		if len(filtered) >= config.Limit {
			break
		}
	}

	return filtered, nil
}

func (mm *MailManager) RetryEmails(emailID string) (*MailRetryResult, error) {
	// Mock implementation
	count := 1
	if emailID == "" {
		count = 3 // Retry all failed emails
	}

	return &MailRetryResult{Count: count}, nil
}

func (mm *MailManager) ClearQueue(config MailQueueClearConfig) (*MailClearResult, error) {
	// Mock implementation
	count := 5
	if config.Status != "" {
		count = 2
	}

	return &MailClearResult{Count: count}, nil
}

func (mm *MailManager) ListTemplates() ([]*MailTemplate, error) {
	// Mock implementation
	templates := []*MailTemplate{
		{
			Name:        "welcome",
			Subject:     "Welcome to {{app_name}}",
			Path:        "resources/views/emails/welcome.blade.php",
			Type:        "html",
			Variables:   []string{"user_name", "app_name", "verification_url"},
			Description: "Welcome email for new users",
			CreatedAt:   time.Now().AddDate(0, 0, -30),
			UpdatedAt:   time.Now().AddDate(0, 0, -7),
		},
		{
			Name:        "password-reset",
			Subject:     "Reset Your Password",
			Path:        "resources/views/emails/password-reset.blade.php",
			Type:        "html",
			Variables:   []string{"user_name", "reset_url", "expires_at"},
			Description: "Password reset email",
			CreatedAt:   time.Now().AddDate(0, 0, -30),
			UpdatedAt:   time.Now().AddDate(0, 0, -2),
		},
		{
			Name:        "newsletter",
			Subject:     "Weekly Newsletter",
			Path:        "resources/views/emails/newsletter.blade.php",
			Type:        "html",
			Variables:   []string{"user_name", "articles", "unsubscribe_url"},
			Description: "Weekly newsletter template",
			CreatedAt:   time.Now().AddDate(0, 0, -14),
			UpdatedAt:   time.Now().AddDate(0, 0, -1),
		},
	}

	return templates, nil
}

func (mm *MailManager) TestTemplate(config MailTemplateTestConfig) (*MailTestResult, error) {
	// Mock implementation
	result := &MailTestResult{
		Success:   true,
		MessageID: "template-test-" + time.Now().Format("20060102150405"),
		Recipient: config.Recipient,
		Subject:   "Template Test: " + config.Template,
		Template:  config.Template,
		SentAt:    time.Now(),
		Queued:    config.Queue,
	}

	return result, nil
}

func (mm *MailManager) GetStats(period string, detailed bool) (*MailStats, error) {
	// Mock implementation
	stats := &MailStats{
		Period:      period,
		TotalSent:   1250,
		TotalFailed: 45,
		TotalQueued: 23,
		SendRate:    95.5,
		FailureRate: 3.6,
		Templates: map[string]int{
			"welcome":        450,
			"password-reset": 125,
			"newsletter":     675,
		},
	}

	if detailed {
		stats.Domains = map[string]int{
			"gmail.com":   520,
			"yahoo.com":   180,
			"outlook.com": 150,
			"company.com": 400,
		}
		stats.Hourly = map[string]int{
			"00": 15, "01": 8, "02": 5, "03": 3,
			"04": 2, "05": 4, "06": 12, "07": 25,
			"08": 45, "09": 65, "10": 85, "11": 95,
		}
		stats.TopErrors = []MailErrorStat{
			{Error: "SMTP connection timeout", Count: 15},
			{Error: "Invalid recipient address", Count: 12},
			{Error: "Message too large", Count: 8},
		}
	}

	return stats, nil
}

// Display functions
func displayMailTestResult(result *MailTestResult, verbose bool) {
	if result.Success {
		printSuccess("Test email sent successfully!")
	} else {
		printError("Failed to send test email!")
	}

	fmt.Printf("\nEmail Details:\n")
	fmt.Printf("  Message ID: %s\n", result.MessageID)
	fmt.Printf("  Recipient: %s\n", result.Recipient)
	fmt.Printf("  Subject: %s\n", result.Subject)
	fmt.Printf("  Template: %s\n", result.Template)
	fmt.Printf("  Sent at: %s\n", result.SentAt.Format("2006-01-02 15:04:05"))

	if result.Queued {
		fmt.Printf("  Status: Queued\n")
	} else {
		fmt.Printf("  Status: Sent immediately\n")
	}

	if result.Error != "" {
		fmt.Printf("  Error: %s\n", result.Error)
	}
}

func displayMailSendResult(result *MailSendResult, verbose bool) {
	if result.Success {
		printSuccess("Email sent successfully!")
	} else {
		printError("Failed to send email!")
	}

	fmt.Printf("\nEmail Details:\n")
	fmt.Printf("  Message ID: %s\n", result.MessageID)
	fmt.Printf("  Recipients: %s\n", strings.Join(result.Recipients, ", "))
	fmt.Printf("  Subject: %s\n", result.Subject)
	fmt.Printf("  Sent at: %s\n", result.SentAt.Format("2006-01-02 15:04:05"))

	if result.Attachments > 0 {
		fmt.Printf("  Attachments: %d\n", result.Attachments)
	}

	if result.Queued {
		fmt.Printf("  Status: Queued\n")
	} else {
		fmt.Printf("  Status: Sent immediately\n")
	}

	if result.Error != "" {
		fmt.Printf("  Error: %s\n", result.Error)
	}
}

func displayMailConfig(config *MailConfig, verbose bool) {
	fmt.Printf("📧 Mail Configuration\n")
	fmt.Printf("===================\n\n")

	fmt.Printf("Driver: %s\n", config.Driver)
	fmt.Printf("Host: %s:%d\n", config.Host, config.Port)
	fmt.Printf("Username: %s\n", config.Username)
	fmt.Printf("Encryption: %s\n", config.Encryption)
	fmt.Printf("From: %s <%s>\n", config.FromName, config.FromAddress)

	if config.Connected {
		fmt.Printf("Status: 🟢 Connected\n")
	} else {
		fmt.Printf("Status: 🔴 Disconnected\n")
	}

	if verbose && len(config.Settings) > 0 {
		fmt.Printf("\nSettings:\n")
		for key, value := range config.Settings {
			fmt.Printf("  %s: %s\n", key, value)
		}
	}

	if config.TestResult != nil {
		fmt.Printf("\nConnection Test:\n")
		if config.TestResult.Success {
			fmt.Printf("  ✓ Test email sent successfully\n")
			fmt.Printf("  Message ID: %s\n", config.TestResult.MessageID)
		} else {
			fmt.Printf("  ✗ Test email failed\n")
			if config.TestResult.Error != "" {
				fmt.Printf("  Error: %s\n", config.TestResult.Error)
			}
		}
	}
}

func displayQueuedEmails(emails []*QueuedEmail, verbose bool) {
	if len(emails) == 0 {
		printWarning("No emails found in queue")
		return
	}

	fmt.Printf("Found %d queued email(s):\n\n", len(emails))

	for _, email := range emails {
		status := email.Status
		switch status {
		case "pending":
			status = "🟡 " + status
		case "sent":
			status = "🟢 " + status
		case "failed":
			status = "🔴 " + status
		default:
			status = "⚪ " + status
		}

		fmt.Printf("  %s %s\n", status, email.Subject)
		fmt.Printf("    ID: %s\n", email.ID)
		fmt.Printf("    To: %s\n", strings.Join(email.To, ", "))

		if email.Template != "" {
			fmt.Printf("    Template: %s\n", email.Template)
		}

		fmt.Printf("    Created: %s\n", email.CreatedAt.Format("2006-01-02 15:04:05"))

		if email.Attempts > 0 {
			fmt.Printf("    Attempts: %d\n", email.Attempts)
		}

		if email.SentAt != nil {
			fmt.Printf("    Sent: %s\n", email.SentAt.Format("2006-01-02 15:04:05"))
		}

		if email.Error != "" {
			fmt.Printf("    Error: %s\n", email.Error)
		}

		fmt.Println()
	}
}

func displayMailTemplates(templates []*MailTemplate, verbose bool) {
	if len(templates) == 0 {
		printWarning("No mail templates found")
		return
	}

	fmt.Printf("Available mail templates:\n\n")

	for _, template := range templates {
		fmt.Printf("  📧 %s\n", template.Name)
		fmt.Printf("    Subject: %s\n", template.Subject)
		fmt.Printf("    Path: %s\n", template.Path)
		fmt.Printf("    Type: %s\n", template.Type)

		if len(template.Variables) > 0 {
			fmt.Printf("    Variables: %s\n", strings.Join(template.Variables, ", "))
		}

		if template.Description != "" {
			fmt.Printf("    Description: %s\n", template.Description)
		}

		if verbose {
			fmt.Printf("    Created: %s\n", template.CreatedAt.Format("2006-01-02 15:04:05"))
			fmt.Printf("    Updated: %s\n", template.UpdatedAt.Format("2006-01-02 15:04:05"))
		}

		fmt.Println()
	}
}

func displayMailStats(stats *MailStats, verbose bool) {
	fmt.Printf("📊 Mail Statistics (%s)\n", stats.Period)
	fmt.Printf("========================\n\n")

	fmt.Printf("📤 Sent: %d\n", stats.TotalSent)
	fmt.Printf("❌ Failed: %d\n", stats.TotalFailed)
	fmt.Printf("⏳ Queued: %d\n", stats.TotalQueued)
	fmt.Printf("📈 Success Rate: %.1f%%\n", stats.SendRate)
	fmt.Printf("📉 Failure Rate: %.1f%%\n", stats.FailureRate)

	if len(stats.Templates) > 0 {
		fmt.Printf("\n📧 By Template:\n")
		for template, count := range stats.Templates {
			fmt.Printf("  %s: %d\n", template, count)
		}
	}

	if verbose && len(stats.Domains) > 0 {
		fmt.Printf("\n🌐 By Domain:\n")
		for domain, count := range stats.Domains {
			fmt.Printf("  %s: %d\n", domain, count)
		}
	}

	if verbose && len(stats.TopErrors) > 0 {
		fmt.Printf("\n🚨 Top Errors:\n")
		for _, errorStat := range stats.TopErrors {
			fmt.Printf("  %s: %d\n", errorStat.Error, errorStat.Count)
		}
	}
}

// Output functions
func outputMailConfigAsJSON(config *MailConfig) error {
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputQueuedEmailsAsJSON(emails []*QueuedEmail) error {
	data, err := json.MarshalIndent(emails, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}

func outputMailStatsAsJSON(stats *MailStats) error {
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return err
	}
	fmt.Println(string(data))
	return nil
}
