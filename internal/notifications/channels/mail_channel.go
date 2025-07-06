package channels

import (
	"context"
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/mail"
)

// MailChannel handles email notifications
type MailChannel struct {
	mailer      *mail.MailManager
	logger      logger.Logger
	retryPolicy RetryPolicy
	config      MailChannelConfig
}

// MailChannelConfig represents configuration for the mail channel
type MailChannelConfig struct {
	From         string `json:"from"`
	FromName     string `json:"from_name"`
	ReplyTo      string `json:"reply_to"`
	DefaultQueue bool   `json:"default_queue"`
	Timeout      int    `json:"timeout"` // seconds
}

// NewMailChannel creates a new mail channel
func NewMailChannel(mailer *mail.MailManager, logger logger.Logger, config MailChannelConfig) *MailChannel {
	return &MailChannel{
		mailer:      mailer,
		logger:      logger,
		retryPolicy: DefaultRetryPolicy(),
		config:      config,
	}
}

// Send sends an email notification
func (c *MailChannel) Send(ctx context.Context, notification Notification, recipient Recipient) error {
	// Check if recipient has email enabled
	if !recipient.IsChannelEnabled("mail") {
		c.logger.Debug("Mail channel disabled for recipient",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Check quiet hours
	if recipient.IsInQuietHours() {
		c.logger.Debug("Recipient is in quiet hours, skipping mail notification",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()))
		return nil
	}

	// Convert notification to mail message
	mailMessage, err := notification.ToMail()
	if err != nil {
		return fmt.Errorf("failed to convert notification to mail message: %w", err)
	}

	// Set recipient if not already set
	if len(mailMessage.To) == 0 {
		email := recipient.GetRouteFor("mail")
		if email == "" {
			return fmt.Errorf("no email address found for recipient %s", recipient.GetID())
		}
		mailMessage.To = []string{email}
	}

	// Set default from if not set
	if mailMessage.Headers == nil {
		mailMessage.Headers = make(map[string]string)
	}

	if c.config.From != "" && mailMessage.Headers["From"] == "" {
		if c.config.FromName != "" {
			mailMessage.Headers["From"] = fmt.Sprintf("%s <%s>", c.config.FromName, c.config.From)
		} else {
			mailMessage.Headers["From"] = c.config.From
		}
	}

	if c.config.ReplyTo != "" && mailMessage.Headers["Reply-To"] == "" {
		mailMessage.Headers["Reply-To"] = c.config.ReplyTo
	}

	// Add notification metadata to headers
	mailMessage.Headers["X-Notification-ID"] = notification.GetID()
	mailMessage.Headers["X-Notification-Type"] = notification.GetType()
	mailMessage.Headers["X-Notification-Priority"] = fmt.Sprintf("%d", notification.GetPriority())

	// Set timeout context
	timeout := time.Duration(c.config.Timeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}

	sendCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Send the email
	message := &mail.Message{
		To:          convertToAddresses(mailMessage.To),
		CC:          convertToAddresses(mailMessage.CC),
		BCC:         convertToAddresses(mailMessage.BCC),
		Subject:     mailMessage.Subject,
		Body:        mailMessage.Body,
		HTMLBody:    mailMessage.HTMLBody,
		Template:    mailMessage.Template,
		Data:        mailMessage.Data,
		Attachments: convertAttachments(mailMessage.Attachments),
		Priority:    convertPriority(mailMessage.Priority),
		Headers:     mailMessage.Headers,
	}

	err = c.mailer.SendMessage(sendCtx, message)

	if err != nil {
		c.logger.Error("Failed to send email notification",
			logger.String("recipient_id", recipient.GetID()),
			logger.String("notification_id", notification.GetID()),
			logger.ErrorField(err))
		return fmt.Errorf("failed to send email: %w", err)
	}

	c.logger.Info("Email notification sent successfully",
		logger.String("recipient_id", recipient.GetID()),
		logger.String("notification_id", notification.GetID()),
		logger.String("subject", mailMessage.Subject))

	return nil
}

// GetName returns the channel name
func (c *MailChannel) GetName() string {
	return "mail"
}

// ShouldQueue returns whether notifications should be queued
func (c *MailChannel) ShouldQueue() bool {
	return c.config.DefaultQueue
}

// GetRetryPolicy returns the retry policy
func (c *MailChannel) GetRetryPolicy() RetryPolicy {
	return c.retryPolicy
}

// ValidateRecipient validates if the recipient can receive mail notifications
func (c *MailChannel) ValidateRecipient(recipient Recipient) error {
	email := recipient.GetRouteFor("mail")
	if email == "" {
		return fmt.Errorf("recipient %s has no email address", recipient.GetID())
	}

	// Basic email validation
	if !isValidEmail(email) {
		return fmt.Errorf("invalid email address: %s", email)
	}

	return nil
}

// SetRetryPolicy sets a custom retry policy
func (c *MailChannel) SetRetryPolicy(policy RetryPolicy) {
	c.retryPolicy = policy
}

// convertToAddresses converts string slice to Address slice
func convertToAddresses(emails []string) []mail.Address {
	if len(emails) == 0 {
		return nil
	}

	addresses := make([]mail.Address, len(emails))
	for i, email := range emails {
		addresses[i] = mail.NewAddress(email, "")
	}
	return addresses
}

// convertPriority converts string priority to mail.Priority
func convertPriority(priority string) mail.Priority {
	switch priority {
	case "lowest":
		return mail.PriorityLowest
	case "low":
		return mail.PriorityLow
	case "high":
		return mail.PriorityHigh
	case "highest":
		return mail.PriorityHighest
	default:
		return mail.PriorityNormal
	}
}

// convertAttachments converts channel attachments to mail attachments
func convertAttachments(attachments []Attachment) []mail.Attachment {
	if len(attachments) == 0 {
		return nil
	}

	mailAttachments := make([]mail.Attachment, len(attachments))
	for i, att := range attachments {
		mailAttachments[i] = mail.Attachment{
			Name:        att.Name,
			ContentType: att.ContentType,
			Content:     att.Data,
		}
	}
	return mailAttachments
}

// isValidEmail performs basic email validation
func isValidEmail(email string) bool {
	// Basic validation - in production, use a proper email validation library
	if len(email) < 3 {
		return false
	}

	atIndex := -1
	for i, char := range email {
		if char == '@' {
			if atIndex != -1 {
				return false // Multiple @ symbols
			}
			atIndex = i
		}
	}

	if atIndex == -1 || atIndex == 0 || atIndex == len(email)-1 {
		return false
	}

	// Check for dot after @
	domain := email[atIndex+1:]
	hasDot := false
	for _, char := range domain {
		if char == '.' {
			hasDot = true
			break
		}
	}

	return hasDot
}
