package mail

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/template"
)

// Mailable defines the interface for mail messages
type Mailable interface {
	Build() *Message
	GetSubject() string
	GetTo() []Address
	GetCC() []Address
	GetBCC() []Address
	GetFrom() Address
	GetReplyTo() []Address
	GetTemplate() string
	GetData() map[string]interface{}
	GetAttachments() []Attachment
	GetPriority() Priority
	ShouldQueue() bool
	GetDelay() time.Duration
	GetQueue() string
}

// Message represents an email message
type Message struct {
	To          []Address              `json:"to"`
	CC          []Address              `json:"cc"`
	BCC         []Address              `json:"bcc"`
	From        Address                `json:"from"`
	ReplyTo     []Address              `json:"reply_to"`
	Subject     string                 `json:"subject"`
	Body        string                 `json:"body"`
	HTMLBody    string                 `json:"html_body"`
	Template    string                 `json:"template"`
	Data        map[string]interface{} `json:"data"`
	Headers     map[string]string      `json:"headers"`
	Attachments []Attachment           `json:"attachments"`
	Priority    Priority               `json:"priority"`
	Charset     string                 `json:"charset"`
	Encoding    string                 `json:"encoding"`
	Queued      bool                   `json:"queued"`
	Delay       time.Duration          `json:"delay"`
	Queue       string                 `json:"queue"`
}

// Address represents an email address
type Address struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

// String returns the formatted address
func (a Address) String() string {
	if a.Name != "" {
		return fmt.Sprintf("%s <%s>", a.Name, a.Email)
	}
	return a.Email
}

// Attachment represents an email attachment
type Attachment struct {
	Name        string            `json:"name"`
	Content     []byte            `json:"content"`
	ContentType string            `json:"content_type"`
	Headers     map[string]string `json:"headers"`
	Inline      bool              `json:"inline"`
	CID         string            `json:"cid"` // Content-ID for inline attachments
}

// Priority represents email priority
type Priority int

const (
	PriorityLowest Priority = iota
	PriorityLow
	PriorityNormal
	PriorityHigh
	PriorityHighest
)

// String returns the priority as string
func (p Priority) String() string {
	switch p {
	case PriorityLowest:
		return "lowest"
	case PriorityLow:
		return "low"
	case PriorityNormal:
		return "normal"
	case PriorityHigh:
		return "high"
	case PriorityHighest:
		return "highest"
	default:
		return "normal"
	}
}

// MailDriver defines the interface for mail drivers
type MailDriver interface {
	Send(ctx context.Context, message *Message) error
	GetName() string
	IsAvailable() bool
}

// MailManager manages mail drivers and sending
type MailManager struct {
	mu             sync.RWMutex
	drivers        map[string]MailDriver
	defaultDriver  string
	templateEngine template.TemplateEngine
	logger         logger.Logger
	config         *MailConfig
}

// MailConfig represents mail configuration
type MailConfig struct {
	DefaultDriver string            `mapstructure:"default_driver"`
	From          Address           `mapstructure:"from"`
	ReplyTo       Address           `mapstructure:"reply_to"`
	Drivers       map[string]Driver `mapstructure:"drivers"`
	Templates     TemplateConfig    `mapstructure:"templates"`
	Queue         QueueConfig       `mapstructure:"queue"`
}

// Driver represents driver configuration
type Driver struct {
	Driver     string                 `mapstructure:"driver"`
	Host       string                 `mapstructure:"host"`
	Port       int                    `mapstructure:"port"`
	Username   string                 `mapstructure:"username"`
	Password   string                 `mapstructure:"password"`
	Encryption string                 `mapstructure:"encryption"`
	Options    map[string]interface{} `mapstructure:"options"`
}

// TemplateConfig represents template configuration
type TemplateConfig struct {
	Path   string `mapstructure:"path"`
	Engine string `mapstructure:"engine"`
}

// QueueConfig represents queue configuration
type QueueConfig struct {
	Connection string `mapstructure:"connection"`
	Queue      string `mapstructure:"queue"`
}

// NewMailManager creates a new mail manager
func NewMailManager(config *MailConfig, templateEngine template.TemplateEngine, logger logger.Logger) *MailManager {
	return &MailManager{
		drivers:        make(map[string]MailDriver),
		defaultDriver:  config.DefaultDriver,
		templateEngine: templateEngine,
		logger:         logger,
		config:         config,
	}
}

// RegisterDriver registers a mail driver
func (m *MailManager) RegisterDriver(name string, driver MailDriver) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.drivers[name] = driver
}

// Driver returns a specific mail driver
func (m *MailManager) Driver(name string) MailDriver {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if name == "" {
		name = m.defaultDriver
	}

	return m.drivers[name]
}

// Send sends a mail message using the default driver
func (m *MailManager) Send(ctx context.Context, mailable Mailable) error {
	return m.SendVia(ctx, m.defaultDriver, mailable)
}

// SendVia sends a mail message using a specific driver
func (m *MailManager) SendVia(ctx context.Context, driverName string, mailable Mailable) error {
	driver := m.Driver(driverName)
	if driver == nil {
		return fmt.Errorf("mail driver '%s' not found", driverName)
	}

	message := mailable.Build()

	// Apply global defaults
	m.applyDefaults(message)

	// Render template if specified
	if err := m.renderTemplate(message); err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	// Send the message
	return driver.Send(ctx, message)
}

// SendMessage sends a raw message using the default driver
func (m *MailManager) SendMessage(ctx context.Context, message *Message) error {
	return m.SendMessageVia(ctx, m.defaultDriver, message)
}

// SendMessageVia sends a raw message using a specific driver
func (m *MailManager) SendMessageVia(ctx context.Context, driverName string, message *Message) error {
	driver := m.Driver(driverName)
	if driver == nil {
		return fmt.Errorf("mail driver '%s' not found", driverName)
	}

	// Apply global defaults
	m.applyDefaults(message)

	// Render template if specified
	if err := m.renderTemplate(message); err != nil {
		return fmt.Errorf("failed to render template: %w", err)
	}

	return driver.Send(ctx, message)
}

// applyDefaults applies global defaults to a message
func (m *MailManager) applyDefaults(message *Message) {
	if message.From.Email == "" && m.config.From.Email != "" {
		message.From = m.config.From
	}

	if len(message.ReplyTo) == 0 && m.config.ReplyTo.Email != "" {
		message.ReplyTo = []Address{m.config.ReplyTo}
	}

	if message.Charset == "" {
		message.Charset = "UTF-8"
	}

	if message.Encoding == "" {
		message.Encoding = "quoted-printable"
	}

	if message.Headers == nil {
		message.Headers = make(map[string]string)
	}
}

// renderTemplate renders the message template
func (m *MailManager) renderTemplate(message *Message) error {
	if message.Template == "" {
		return nil
	}

	if m.templateEngine == nil {
		return fmt.Errorf("template engine not configured")
	}

	// Render HTML template
	htmlTemplate := message.Template + ".html"
	if m.templateEngine.HasTemplate(htmlTemplate) {
		htmlBody, err := m.templateEngine.Render(htmlTemplate, message.Data)
		if err != nil {
			return fmt.Errorf("failed to render HTML template: %w", err)
		}
		message.HTMLBody = htmlBody
	}

	// Render text template
	textTemplate := message.Template + ".txt"
	if m.templateEngine.HasTemplate(textTemplate) {
		textBody, err := m.templateEngine.Render(textTemplate, message.Data)
		if err != nil {
			return fmt.Errorf("failed to render text template: %w", err)
		}
		message.Body = textBody
	}

	return nil
}

// GetAvailableDrivers returns all available drivers
func (m *MailManager) GetAvailableDrivers() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	drivers := make([]string, 0, len(m.drivers))
	for name, driver := range m.drivers {
		if driver.IsAvailable() {
			drivers = append(drivers, name)
		}
	}

	return drivers
}

// BaseMailable provides a base implementation for mailables
type BaseMailable struct {
	to          []Address
	cc          []Address
	bcc         []Address
	from        Address
	replyTo     []Address
	subject     string
	template    string
	data        map[string]interface{}
	attachments []Attachment
	priority    Priority
	queued      bool
	delay       time.Duration
	queue       string
}

// NewBaseMailable creates a new base mailable
func NewBaseMailable() *BaseMailable {
	return &BaseMailable{
		data:     make(map[string]interface{}),
		priority: PriorityNormal,
		queue:    "mail",
	}
}

// To sets the recipients
func (m *BaseMailable) To(addresses ...Address) *BaseMailable {
	m.to = append(m.to, addresses...)
	return m
}

// ToEmail sets recipients by email
func (m *BaseMailable) ToEmail(emails ...string) *BaseMailable {
	for _, email := range emails {
		m.to = append(m.to, Address{Email: email})
	}
	return m
}

// CC sets the CC recipients
func (m *BaseMailable) CC(addresses ...Address) *BaseMailable {
	m.cc = append(m.cc, addresses...)
	return m
}

// BCC sets the BCC recipients
func (m *BaseMailable) BCC(addresses ...Address) *BaseMailable {
	m.bcc = append(m.bcc, addresses...)
	return m
}

// From sets the sender
func (m *BaseMailable) From(address Address) *BaseMailable {
	m.from = address
	return m
}

// FromEmail sets the sender by email
func (m *BaseMailable) FromEmail(email, name string) *BaseMailable {
	m.from = Address{Email: email, Name: name}
	return m
}

// ReplyTo sets the reply-to addresses
func (m *BaseMailable) ReplyTo(addresses ...Address) *BaseMailable {
	m.replyTo = append(m.replyTo, addresses...)
	return m
}

// Subject sets the subject
func (m *BaseMailable) Subject(subject string) *BaseMailable {
	m.subject = subject
	return m
}

// Template sets the template
func (m *BaseMailable) Template(template string) *BaseMailable {
	m.template = template
	return m
}

// WithData sets template data
func (m *BaseMailable) WithData(key string, value interface{}) *BaseMailable {
	m.data[key] = value
	return m
}

// WithAllData sets all template data
func (m *BaseMailable) WithAllData(data map[string]interface{}) *BaseMailable {
	m.data = data
	return m
}

// Attach adds an attachment
func (m *BaseMailable) Attach(attachment Attachment) *BaseMailable {
	m.attachments = append(m.attachments, attachment)
	return m
}

// AttachFile attaches a file
func (m *BaseMailable) AttachFile(name string, content []byte, contentType string) *BaseMailable {
	attachment := Attachment{
		Name:        name,
		Content:     content,
		ContentType: contentType,
	}
	m.attachments = append(m.attachments, attachment)
	return m
}

// Priority sets the priority
func (m *BaseMailable) Priority(priority Priority) *BaseMailable {
	m.priority = priority
	return m
}

// Queue sets the mailable to be queued
func (m *BaseMailable) Queue() *BaseMailable {
	m.queued = true
	return m
}

// Delay sets a delay before sending
func (m *BaseMailable) Delay(delay time.Duration) *BaseMailable {
	m.delay = delay
	return m
}

// OnQueue sets the queue name
func (m *BaseMailable) OnQueue(queue string) *BaseMailable {
	m.queue = queue
	return m
}

// Build builds the message
func (m *BaseMailable) Build() *Message {
	return &Message{
		To:          m.to,
		CC:          m.cc,
		BCC:         m.bcc,
		From:        m.from,
		ReplyTo:     m.replyTo,
		Subject:     m.subject,
		Template:    m.template,
		Data:        m.data,
		Attachments: m.attachments,
		Priority:    m.priority,
		Queued:      m.queued,
		Delay:       m.delay,
		Queue:       m.queue,
		Headers:     make(map[string]string),
		Charset:     "UTF-8",
		Encoding:    "quoted-printable",
	}
}

// GetSubject implements Mailable interface
func (m *BaseMailable) GetSubject() string {
	return m.subject
}

// GetTo implements Mailable interface
func (m *BaseMailable) GetTo() []Address {
	return m.to
}

// GetCC implements Mailable interface
func (m *BaseMailable) GetCC() []Address {
	return m.cc
}

// GetBCC implements Mailable interface
func (m *BaseMailable) GetBCC() []Address {
	return m.bcc
}

// GetFrom implements Mailable interface
func (m *BaseMailable) GetFrom() Address {
	return m.from
}

// GetReplyTo implements Mailable interface
func (m *BaseMailable) GetReplyTo() []Address {
	return m.replyTo
}

// GetTemplate implements Mailable interface
func (m *BaseMailable) GetTemplate() string {
	return m.template
}

// GetData implements Mailable interface
func (m *BaseMailable) GetData() map[string]interface{} {
	return m.data
}

// GetAttachments implements Mailable interface
func (m *BaseMailable) GetAttachments() []Attachment {
	return m.attachments
}

// GetPriority implements Mailable interface
func (m *BaseMailable) GetPriority() Priority {
	return m.priority
}

// ShouldQueue implements Mailable interface
func (m *BaseMailable) ShouldQueue() bool {
	return m.queued
}

// GetDelay implements Mailable interface
func (m *BaseMailable) GetDelay() time.Duration {
	return m.delay
}

// GetQueue implements Mailable interface
func (m *BaseMailable) GetQueue() string {
	return m.queue
}

// MessageBuilder provides a fluent interface for building messages
type MessageBuilder struct {
	message *Message
}

// NewMessage creates a new message builder
func NewMessage() *MessageBuilder {
	return &MessageBuilder{
		message: &Message{
			Headers:  make(map[string]string),
			Data:     make(map[string]interface{}),
			Priority: PriorityNormal,
			Charset:  "UTF-8",
			Encoding: "quoted-printable",
		},
	}
}

// To sets the recipients
func (b *MessageBuilder) To(addresses ...Address) *MessageBuilder {
	b.message.To = append(b.message.To, addresses...)
	return b
}

// ToEmail sets recipients by email
func (b *MessageBuilder) ToEmail(emails ...string) *MessageBuilder {
	for _, email := range emails {
		b.message.To = append(b.message.To, Address{Email: email})
	}
	return b
}

// CC sets the CC recipients
func (b *MessageBuilder) CC(addresses ...Address) *MessageBuilder {
	b.message.CC = append(b.message.CC, addresses...)
	return b
}

// BCC sets the BCC recipients
func (b *MessageBuilder) BCC(addresses ...Address) *MessageBuilder {
	b.message.BCC = append(b.message.BCC, addresses...)
	return b
}

// From sets the sender
func (b *MessageBuilder) From(address Address) *MessageBuilder {
	b.message.From = address
	return b
}

// FromEmail sets the sender by email
func (b *MessageBuilder) FromEmail(email, name string) *MessageBuilder {
	b.message.From = Address{Email: email, Name: name}
	return b
}

// Subject sets the subject
func (b *MessageBuilder) Subject(subject string) *MessageBuilder {
	b.message.Subject = subject
	return b
}

// Body sets the text body
func (b *MessageBuilder) Body(body string) *MessageBuilder {
	b.message.Body = body
	return b
}

// HTMLBody sets the HTML body
func (b *MessageBuilder) HTMLBody(body string) *MessageBuilder {
	b.message.HTMLBody = body
	return b
}

// Template sets the template
func (b *MessageBuilder) Template(template string) *MessageBuilder {
	b.message.Template = template
	return b
}

// WithData sets template data
func (b *MessageBuilder) WithData(key string, value interface{}) *MessageBuilder {
	b.message.Data[key] = value
	return b
}

// WithAllData sets all template data
func (b *MessageBuilder) WithAllData(data map[string]interface{}) *MessageBuilder {
	b.message.Data = data
	return b
}

// Header sets a header
func (b *MessageBuilder) Header(key, value string) *MessageBuilder {
	b.message.Headers[key] = value
	return b
}

// Priority sets the priority
func (b *MessageBuilder) Priority(priority Priority) *MessageBuilder {
	b.message.Priority = priority
	return b
}

// Attach adds an attachment
func (b *MessageBuilder) Attach(attachment Attachment) *MessageBuilder {
	b.message.Attachments = append(b.message.Attachments, attachment)
	return b
}

// AttachFile attaches a file
func (b *MessageBuilder) AttachFile(name string, content []byte, contentType string) *MessageBuilder {
	attachment := Attachment{
		Name:        name,
		Content:     content,
		ContentType: contentType,
	}
	b.message.Attachments = append(b.message.Attachments, attachment)
	return b
}

// Build builds the message
func (b *MessageBuilder) Build() *Message {
	return b.message
}

// Helper functions

// NewAddress creates a new address
func NewAddress(email, name string) Address {
	return Address{Email: email, Name: name}
}

// ParseAddress parses an address string
func ParseAddress(addr string) (Address, error) {
	// Simple parsing - in production, use a proper email parser
	if strings.Contains(addr, "<") && strings.Contains(addr, ">") {
		parts := strings.Split(addr, "<")
		if len(parts) == 2 {
			name := strings.TrimSpace(parts[0])
			email := strings.TrimSpace(strings.TrimSuffix(parts[1], ">"))
			return Address{Email: email, Name: name}, nil
		}
	}

	return Address{Email: strings.TrimSpace(addr)}, nil
}

// ParseAddresses parses multiple addresses
func ParseAddresses(addrs string) ([]Address, error) {
	var addresses []Address

	parts := strings.Split(addrs, ",")
	for _, part := range parts {
		addr, err := ParseAddress(strings.TrimSpace(part))
		if err != nil {
			return nil, err
		}
		addresses = append(addresses, addr)
	}

	return addresses, nil
}
