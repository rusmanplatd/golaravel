package facades

import (
	"context"

	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/mail"
)

// MailFacade provides a static interface to the mail system
type MailFacade struct {
	container *container.Container
}

// NewMailFacade creates a new mail facade
func NewMailFacade(container *container.Container) *MailFacade {
	return &MailFacade{container: container}
}

// getMailManager returns the mail manager from the container
func (f *MailFacade) getMailManager() *mail.MailManager {
	return f.container.MustMake("mail").(*mail.MailManager)
}

// Send sends a mailable using the default driver
func (f *MailFacade) Send(ctx context.Context, mailable mail.Mailable) error {
	return f.getMailManager().Send(ctx, mailable)
}

// SendVia sends a mailable using a specific driver
func (f *MailFacade) SendVia(ctx context.Context, driver string, mailable mail.Mailable) error {
	return f.getMailManager().SendVia(ctx, driver, mailable)
}

// SendMessage sends a raw message using the default driver
func (f *MailFacade) SendMessage(ctx context.Context, message *mail.Message) error {
	return f.getMailManager().SendMessage(ctx, message)
}

// SendMessageVia sends a raw message using a specific driver
func (f *MailFacade) SendMessageVia(ctx context.Context, driver string, message *mail.Message) error {
	return f.getMailManager().SendMessageVia(ctx, driver, message)
}

// Driver returns a specific mail driver
func (f *MailFacade) Driver(name string) mail.MailDriver {
	return f.getMailManager().Driver(name)
}

// GetAvailableDrivers returns all available drivers
func (f *MailFacade) GetAvailableDrivers() []string {
	return f.getMailManager().GetAvailableDrivers()
}

// To creates a new message builder with recipients
func (f *MailFacade) To(addresses ...mail.Address) *mail.MessageBuilder {
	return mail.NewMessage().To(addresses...)
}

// ToEmail creates a new message builder with email recipients
func (f *MailFacade) ToEmail(emails ...string) *mail.MessageBuilder {
	return mail.NewMessage().ToEmail(emails...)
}

// Static mail facade instance
var mailFacade *MailFacade

// SetMailFacade sets the global mail facade instance
func SetMailFacade(facade *MailFacade) {
	mailFacade = facade
}

// Mail returns the global mail facade instance
func Mail() *MailFacade {
	if mailFacade == nil {
		panic("Mail facade not initialized. Call SetMailFacade() first.")
	}
	return mailFacade
}

// Static helper functions for convenience

// SendMail sends a mailable using the default driver
func SendMail(ctx context.Context, mailable mail.Mailable) error {
	return Mail().Send(ctx, mailable)
}

// SendMailVia sends a mailable using a specific driver
func SendMailVia(ctx context.Context, driver string, mailable mail.Mailable) error {
	return Mail().SendVia(ctx, driver, mailable)
}

// SendRawMessage sends a raw message using the default driver
func SendRawMessage(ctx context.Context, message *mail.Message) error {
	return Mail().SendMessage(ctx, message)
}

// SendRawMessageVia sends a raw message using a specific driver
func SendRawMessageVia(ctx context.Context, driver string, message *mail.Message) error {
	return Mail().SendMessageVia(ctx, driver, message)
}

// MailTo creates a new message builder with recipients
func MailTo(addresses ...mail.Address) *mail.MessageBuilder {
	return Mail().To(addresses...)
}

// MailToEmail creates a new message builder with email recipients
func MailToEmail(emails ...string) *mail.MessageBuilder {
	return Mail().ToEmail(emails...)
}

// GetMailDriver returns a specific mail driver
func GetMailDriver(name string) mail.MailDriver {
	return Mail().Driver(name)
}

// GetAvailableMailDrivers returns all available drivers
func GetAvailableMailDrivers() []string {
	return Mail().GetAvailableDrivers()
}
