package mail

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/smtp"
	"net/textproto"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// SMTPDriver implements SMTP mail sending
type SMTPDriver struct {
	host       string
	port       int
	username   string
	password   string
	encryption string
	timeout    time.Duration
	keepAlive  bool
	logger     logger.Logger
}

// NewSMTPDriver creates a new SMTP driver
func NewSMTPDriver(config Driver, logger logger.Logger) *SMTPDriver {
	timeout := 30 * time.Second
	if t, ok := config.Options["timeout"].(time.Duration); ok {
		timeout = t
	}

	keepAlive := false
	if ka, ok := config.Options["keep_alive"].(bool); ok {
		keepAlive = ka
	}

	return &SMTPDriver{
		host:       config.Host,
		port:       config.Port,
		username:   config.Username,
		password:   config.Password,
		encryption: config.Encryption,
		timeout:    timeout,
		keepAlive:  keepAlive,
		logger:     logger,
	}
}

// Send sends an email via SMTP
func (d *SMTPDriver) Send(ctx context.Context, message *Message) error {
	// Build the email
	email, err := d.buildEmail(message)
	if err != nil {
		return fmt.Errorf("failed to build email: %w", err)
	}

	// Create SMTP client
	client, err := d.createSMTPClient()
	if err != nil {
		return fmt.Errorf("failed to create SMTP client: %w", err)
	}
	defer client.Quit()

	// Authenticate
	if d.username != "" && d.password != "" {
		auth := smtp.PlainAuth("", d.username, d.password, d.host)
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("SMTP authentication failed: %w", err)
		}
	}

	// Set sender
	if err := client.Mail(message.From.Email); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	// Set recipients
	recipients := d.getAllRecipients(message)
	for _, recipient := range recipients {
		if err := client.Rcpt(recipient.Email); err != nil {
			return fmt.Errorf("failed to set recipient %s: %w", recipient.Email, err)
		}
	}

	// Send email data
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}

	if _, err := writer.Write(email); err != nil {
		return fmt.Errorf("failed to write email data: %w", err)
	}

	if err := writer.Close(); err != nil {
		return fmt.Errorf("failed to close data writer: %w", err)
	}

	d.logger.Info("Email sent successfully via SMTP",
		logger.String("to", d.formatAddresses(message.To)),
		logger.String("subject", message.Subject))

	return nil
}

// GetName returns the driver name
func (d *SMTPDriver) GetName() string {
	return "smtp"
}

// IsAvailable checks if the driver is available
func (d *SMTPDriver) IsAvailable() bool {
	return d.host != "" && d.port > 0
}

// createSMTPClient creates an SMTP client
func (d *SMTPDriver) createSMTPClient() (*smtp.Client, error) {
	addr := fmt.Sprintf("%s:%d", d.host, d.port)

	var client *smtp.Client
	var err error

	if d.encryption == "ssl" || d.encryption == "tls" {
		// Use TLS connection
		config := &tls.Config{ServerName: d.host}
		conn, err := tls.Dial("tcp", addr, config)
		if err != nil {
			return nil, err
		}

		client, err = smtp.NewClient(conn, d.host)
		if err != nil {
			return nil, err
		}
	} else {
		// Use plain connection
		client, err = smtp.Dial(addr)
		if err != nil {
			return nil, err
		}

		// Start TLS if supported and encryption is "starttls"
		if d.encryption == "starttls" {
			if ok, _ := client.Extension("STARTTLS"); ok {
				config := &tls.Config{ServerName: d.host}
				if err := client.StartTLS(config); err != nil {
					return nil, err
				}
			}
		}
	}

	return client, nil
}

// buildEmail builds the complete email message
func (d *SMTPDriver) buildEmail(message *Message) ([]byte, error) {
	var buf bytes.Buffer

	// Write headers
	d.writeHeaders(&buf, message)

	// Determine if we need multipart
	hasAttachments := len(message.Attachments) > 0
	hasAlternative := message.Body != "" && message.HTMLBody != ""

	if hasAttachments || hasAlternative {
		boundary := d.generateBoundary()

		if hasAttachments {
			buf.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n", boundary))
		} else {
			buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n", boundary))
		}

		buf.WriteString("\r\n")

		// Write body parts
		if hasAlternative {
			d.writeAlternativeParts(&buf, message, boundary)
		} else {
			d.writeBodyPart(&buf, message, boundary)
		}

		// Write attachments
		if hasAttachments {
			d.writeAttachments(&buf, message, boundary)
		}

		// End boundary
		buf.WriteString(fmt.Sprintf("\r\n--%s--\r\n", boundary))
	} else {
		// Simple message
		if message.HTMLBody != "" {
			buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(d.encodeQuotedPrintable(message.HTMLBody))
		} else {
			buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
			buf.WriteString("\r\n")
			buf.WriteString(d.encodeQuotedPrintable(message.Body))
		}
	}

	return buf.Bytes(), nil
}

// writeHeaders writes email headers
func (d *SMTPDriver) writeHeaders(buf *bytes.Buffer, message *Message) {
	// From
	buf.WriteString(fmt.Sprintf("From: %s\r\n", message.From.String()))

	// To
	if len(message.To) > 0 {
		buf.WriteString(fmt.Sprintf("To: %s\r\n", d.formatAddresses(message.To)))
	}

	// CC
	if len(message.CC) > 0 {
		buf.WriteString(fmt.Sprintf("Cc: %s\r\n", d.formatAddresses(message.CC)))
	}

	// Subject
	buf.WriteString(fmt.Sprintf("Subject: %s\r\n", d.encodeHeader(message.Subject)))

	// Date
	buf.WriteString(fmt.Sprintf("Date: %s\r\n", time.Now().Format(time.RFC1123Z)))

	// Message-ID
	buf.WriteString(fmt.Sprintf("Message-ID: <%d@%s>\r\n", time.Now().UnixNano(), d.host))

	// Priority
	if message.Priority != PriorityNormal {
		buf.WriteString(fmt.Sprintf("X-Priority: %d\r\n", int(message.Priority)+1))
	}

	// Reply-To
	if len(message.ReplyTo) > 0 {
		buf.WriteString(fmt.Sprintf("Reply-To: %s\r\n", d.formatAddresses(message.ReplyTo)))
	}

	// Custom headers
	for key, value := range message.Headers {
		buf.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
	}

	// MIME version
	buf.WriteString("MIME-Version: 1.0\r\n")
}

// writeAlternativeParts writes alternative text/html parts
func (d *SMTPDriver) writeAlternativeParts(buf *bytes.Buffer, message *Message, boundary string) {
	altBoundary := d.generateBoundary()

	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	buf.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n", altBoundary))
	buf.WriteString("\r\n")

	// Text part
	if message.Body != "" {
		buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
		buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
		buf.WriteString("\r\n")
		buf.WriteString(d.encodeQuotedPrintable(message.Body))
		buf.WriteString("\r\n")
	}

	// HTML part
	if message.HTMLBody != "" {
		buf.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
		buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
		buf.WriteString("\r\n")
		buf.WriteString(d.encodeQuotedPrintable(message.HTMLBody))
		buf.WriteString("\r\n")
	}

	buf.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))
}

// writeBodyPart writes a single body part
func (d *SMTPDriver) writeBodyPart(buf *bytes.Buffer, message *Message, boundary string) {
	buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))

	if message.HTMLBody != "" {
		buf.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
		buf.WriteString("\r\n")
		buf.WriteString(d.encodeQuotedPrintable(message.HTMLBody))
	} else {
		buf.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		buf.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
		buf.WriteString("\r\n")
		buf.WriteString(d.encodeQuotedPrintable(message.Body))
	}

	buf.WriteString("\r\n")
}

// writeAttachments writes email attachments
func (d *SMTPDriver) writeAttachments(buf *bytes.Buffer, message *Message, boundary string) {
	for _, attachment := range message.Attachments {
		buf.WriteString(fmt.Sprintf("--%s\r\n", boundary))

		if attachment.Inline {
			buf.WriteString(fmt.Sprintf("Content-Type: %s\r\n", attachment.ContentType))
			buf.WriteString("Content-Transfer-Encoding: base64\r\n")
			buf.WriteString("Content-Disposition: inline\r\n")
			if attachment.CID != "" {
				buf.WriteString(fmt.Sprintf("Content-ID: <%s>\r\n", attachment.CID))
			}
		} else {
			buf.WriteString(fmt.Sprintf("Content-Type: %s\r\n", attachment.ContentType))
			buf.WriteString("Content-Transfer-Encoding: base64\r\n")
			buf.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=\"%s\"\r\n", attachment.Name))
		}

		// Custom headers
		for key, value := range attachment.Headers {
			buf.WriteString(fmt.Sprintf("%s: %s\r\n", key, value))
		}

		buf.WriteString("\r\n")

		// Encode content as base64
		encoded := base64.StdEncoding.EncodeToString(attachment.Content)
		// Split into 76-character lines
		for i := 0; i < len(encoded); i += 76 {
			end := i + 76
			if end > len(encoded) {
				end = len(encoded)
			}
			buf.WriteString(encoded[i:end])
			buf.WriteString("\r\n")
		}
	}
}

// Helper methods

func (d *SMTPDriver) getAllRecipients(message *Message) []Address {
	var recipients []Address
	recipients = append(recipients, message.To...)
	recipients = append(recipients, message.CC...)
	recipients = append(recipients, message.BCC...)
	return recipients
}

func (d *SMTPDriver) formatAddresses(addresses []Address) string {
	var formatted []string
	for _, addr := range addresses {
		formatted = append(formatted, addr.String())
	}
	return strings.Join(formatted, ", ")
}

func (d *SMTPDriver) generateBoundary() string {
	return fmt.Sprintf("boundary_%d", time.Now().UnixNano())
}

func (d *SMTPDriver) encodeHeader(text string) string {
	// Simple implementation - in production, use proper RFC 2047 encoding
	return text
}

func (d *SMTPDriver) encodeQuotedPrintable(text string) string {
	// Simple implementation - in production, use proper quoted-printable encoding
	return text
}

// LogDriver logs emails instead of sending them (for testing)
type LogDriver struct {
	logger logger.Logger
}

// NewLogDriver creates a new log driver
func NewLogDriver(logger logger.Logger) *LogDriver {
	return &LogDriver{logger: logger}
}

// Send logs the email instead of sending it
func (d *LogDriver) Send(ctx context.Context, message *Message) error {
	d.logger.Info("Email logged",
		logger.String("to", d.formatAddresses(message.To)),
		logger.String("cc", d.formatAddresses(message.CC)),
		logger.String("bcc", d.formatAddresses(message.BCC)),
		logger.String("from", message.From.String()),
		logger.String("subject", message.Subject),
		logger.String("body", message.Body),
		logger.String("html_body", message.HTMLBody),
		logger.Int("attachments", len(message.Attachments)))

	return nil
}

// GetName returns the driver name
func (d *LogDriver) GetName() string {
	return "log"
}

// IsAvailable checks if the driver is available
func (d *LogDriver) IsAvailable() bool {
	return true
}

func (d *LogDriver) formatAddresses(addresses []Address) string {
	var formatted []string
	for _, addr := range addresses {
		formatted = append(formatted, addr.String())
	}
	return strings.Join(formatted, ", ")
}

// SendGridDriver implements SendGrid API mail sending
type SendGridDriver struct {
	apiKey string
	logger logger.Logger
	client *http.Client
}

// NewSendGridDriver creates a new SendGrid driver
func NewSendGridDriver(config Driver, logger logger.Logger) *SendGridDriver {
	apiKey := config.Password // API key is stored in password field

	return &SendGridDriver{
		apiKey: apiKey,
		logger: logger,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Send sends an email via SendGrid API
func (d *SendGridDriver) Send(ctx context.Context, message *Message) error {
	// Build SendGrid payload
	payload := d.buildSendGridPayload(message)

	// Make API request
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.sendgrid.com/v3/mail/send", bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+d.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("SendGrid API error: %s", string(body))
	}

	d.logger.Info("Email sent successfully via SendGrid",
		logger.String("to", d.formatAddresses(message.To)),
		logger.String("subject", message.Subject))

	return nil
}

// GetName returns the driver name
func (d *SendGridDriver) GetName() string {
	return "sendgrid"
}

// IsAvailable checks if the driver is available
func (d *SendGridDriver) IsAvailable() bool {
	return d.apiKey != ""
}

func (d *SendGridDriver) buildSendGridPayload(message *Message) []byte {
	// Simplified SendGrid payload - in production, use a proper JSON library
	payload := fmt.Sprintf(`{
		"personalizations": [{
			"to": [%s],
			"subject": "%s"
		}],
		"from": {"email": "%s", "name": "%s"},
		"content": [%s]
	}`,
		d.buildSendGridAddresses(message.To),
		message.Subject,
		message.From.Email,
		message.From.Name,
		d.buildSendGridContent(message))

	return []byte(payload)
}

func (d *SendGridDriver) buildSendGridAddresses(addresses []Address) string {
	var parts []string
	for _, addr := range addresses {
		parts = append(parts, fmt.Sprintf(`{"email": "%s", "name": "%s"}`, addr.Email, addr.Name))
	}
	return strings.Join(parts, ",")
}

func (d *SendGridDriver) buildSendGridContent(message *Message) string {
	var parts []string

	if message.Body != "" {
		parts = append(parts, fmt.Sprintf(`{"type": "text/plain", "value": "%s"}`, message.Body))
	}

	if message.HTMLBody != "" {
		parts = append(parts, fmt.Sprintf(`{"type": "text/html", "value": "%s"}`, message.HTMLBody))
	}

	return strings.Join(parts, ",")
}

func (d *SendGridDriver) formatAddresses(addresses []Address) string {
	var formatted []string
	for _, addr := range addresses {
		formatted = append(formatted, addr.String())
	}
	return strings.Join(formatted, ", ")
}

// MailgunDriver implements Mailgun API mail sending
type MailgunDriver struct {
	domain string
	apiKey string
	logger logger.Logger
	client *http.Client
}

// NewMailgunDriver creates a new Mailgun driver
func NewMailgunDriver(config Driver, logger logger.Logger) *MailgunDriver {
	domain, _ := config.Options["domain"].(string)

	return &MailgunDriver{
		domain: domain,
		apiKey: config.Password, // API key is stored in password field
		logger: logger,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// Send sends an email via Mailgun API
func (d *MailgunDriver) Send(ctx context.Context, message *Message) error {
	// Build form data
	data := d.buildMailgunData(message)

	// Make API request
	url := fmt.Sprintf("https://api.mailgun.net/v3/%s/messages", d.domain)
	req, err := http.NewRequestWithContext(ctx, "POST", url, strings.NewReader(data.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.SetBasicAuth("api", d.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := d.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("Mailgun API error: %s", string(body))
	}

	d.logger.Info("Email sent successfully via Mailgun",
		logger.String("to", d.formatAddresses(message.To)),
		logger.String("subject", message.Subject))

	return nil
}

// GetName returns the driver name
func (d *MailgunDriver) GetName() string {
	return "mailgun"
}

// IsAvailable checks if the driver is available
func (d *MailgunDriver) IsAvailable() bool {
	return d.domain != "" && d.apiKey != ""
}

func (d *MailgunDriver) buildMailgunData(message *Message) *textproto.MIMEHeader {
	data := make(textproto.MIMEHeader)

	data.Set("from", message.From.String())
	data.Set("subject", message.Subject)

	// Recipients
	for _, addr := range message.To {
		data.Add("to", addr.String())
	}
	for _, addr := range message.CC {
		data.Add("cc", addr.String())
	}
	for _, addr := range message.BCC {
		data.Add("bcc", addr.String())
	}

	// Content
	if message.Body != "" {
		data.Set("text", message.Body)
	}
	if message.HTMLBody != "" {
		data.Set("html", message.HTMLBody)
	}

	return &data
}

func (d *MailgunDriver) formatAddresses(addresses []Address) string {
	var formatted []string
	for _, addr := range addresses {
		formatted = append(formatted, addr.String())
	}
	return strings.Join(formatted, ", ")
}

// ArrayDriver sends emails to multiple drivers (for redundancy)
type ArrayDriver struct {
	drivers []MailDriver
	logger  logger.Logger
}

// NewArrayDriver creates a new array driver
func NewArrayDriver(drivers []MailDriver, logger logger.Logger) *ArrayDriver {
	return &ArrayDriver{
		drivers: drivers,
		logger:  logger,
	}
}

// Send sends an email via multiple drivers
func (d *ArrayDriver) Send(ctx context.Context, message *Message) error {
	var lastErr error

	for _, driver := range d.drivers {
		if !driver.IsAvailable() {
			continue
		}

		err := driver.Send(ctx, message)
		if err == nil {
			d.logger.Info("Email sent successfully via array driver",
				logger.String("driver", driver.GetName()),
				logger.String("to", d.formatAddresses(message.To)),
				logger.String("subject", message.Subject))
			return nil
		}

		lastErr = err
		d.logger.Warn("Failed to send via driver, trying next",
			logger.String("driver", driver.GetName()),
			logger.ErrorField(err))
	}

	return fmt.Errorf("all drivers failed, last error: %w", lastErr)
}

// GetName returns the driver name
func (d *ArrayDriver) GetName() string {
	return "array"
}

// IsAvailable checks if any driver is available
func (d *ArrayDriver) IsAvailable() bool {
	for _, driver := range d.drivers {
		if driver.IsAvailable() {
			return true
		}
	}
	return false
}

func (d *ArrayDriver) formatAddresses(addresses []Address) string {
	var formatted []string
	for _, addr := range addresses {
		formatted = append(formatted, addr.String())
	}
	return strings.Join(formatted, ", ")
}
