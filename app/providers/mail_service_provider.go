package providers

import (
	"github.com/rusman-plat-d/golaravel/config"
	"github.com/rusman-plat-d/golaravel/internal/container"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/mail"
	"github.com/rusman-plat-d/golaravel/internal/template"
)

// MailServiceProvider registers mail services
type MailServiceProvider struct {
	container *container.Container
}

// NewMailServiceProvider creates a new mail service provider
func NewMailServiceProvider(container *container.Container) *MailServiceProvider {
	return &MailServiceProvider{
		container: container,
	}
}

// Register registers mail services in the container
func (p *MailServiceProvider) Register() error {
	// Register mail configuration
	p.container.Singleton("mail.config", func(c *container.Container) interface{} {
		configManager := c.MustMake("config").(*config.ConfigManager)

		return &mail.MailConfig{
			DefaultDriver: configManager.GetString("mail.driver", "smtp"),
			From: mail.Address{
				Email: configManager.GetString("mail.from_address", "noreply@golaravel.com"),
				Name:  configManager.GetString("mail.from_name", "GoLaravel"),
			},
			ReplyTo: mail.Address{
				Email: configManager.GetString("mail.reply_to_address", ""),
				Name:  configManager.GetString("mail.reply_to_name", ""),
			},
			Drivers: map[string]mail.Driver{
				"smtp": {
					Driver:     "smtp",
					Host:       configManager.GetString("mail.host", "smtp.gmail.com"),
					Port:       configManager.GetInt("mail.port", 587),
					Username:   configManager.GetString("mail.username", ""),
					Password:   configManager.GetString("mail.password", ""),
					Encryption: configManager.GetString("mail.encryption", "tls"),
					Options: map[string]interface{}{
						"timeout":    configManager.GetDuration("mail.timeout", 30),
						"keep_alive": configManager.GetBool("mail.keep_alive", false),
					},
				},
				"sendgrid": {
					Driver:   "sendgrid",
					Password: configManager.GetString("mail.sendgrid_api_key", ""),
				},
				"mailgun": {
					Driver:   "mailgun",
					Password: configManager.GetString("mail.mailgun_api_key", ""),
					Options: map[string]interface{}{
						"domain": configManager.GetString("mail.mailgun_domain", ""),
					},
				},
				"log": {
					Driver: "log",
				},
			},
			Templates: mail.TemplateConfig{
				Path:   configManager.GetString("mail.templates.path", "resources/views/mail"),
				Engine: configManager.GetString("mail.templates.engine", "blade"),
			},
			Queue: mail.QueueConfig{
				Connection: configManager.GetString("mail.queue.connection", "default"),
				Queue:      configManager.GetString("mail.queue.queue", "mail"),
			},
		}
	})

	// Register mail manager
	p.container.Singleton("mail.manager", func(c *container.Container) interface{} {
		config := c.MustMake("mail.config").(*mail.MailConfig)
		templateEngine := c.MustMake("template.engine").(template.TemplateEngine)
		logger := c.MustMake("logger").(logger.Logger)

		return mail.NewMailManager(config, templateEngine, logger)
	})

	// Register mail drivers
	p.container.Singleton("mail.driver.smtp", func(c *container.Container) interface{} {
		config := c.MustMake("mail.config").(*mail.MailConfig)
		logger := c.MustMake("logger").(logger.Logger)

		return mail.NewSMTPDriver(config.Drivers["smtp"], logger)
	})

	p.container.Singleton("mail.driver.sendgrid", func(c *container.Container) interface{} {
		config := c.MustMake("mail.config").(*mail.MailConfig)
		logger := c.MustMake("logger").(logger.Logger)

		return mail.NewSendGridDriver(config.Drivers["sendgrid"], logger)
	})

	p.container.Singleton("mail.driver.mailgun", func(c *container.Container) interface{} {
		config := c.MustMake("mail.config").(*mail.MailConfig)
		logger := c.MustMake("logger").(logger.Logger)

		return mail.NewMailgunDriver(config.Drivers["mailgun"], logger)
	})

	p.container.Singleton("mail.driver.log", func(c *container.Container) interface{} {
		logger := c.MustMake("logger").(logger.Logger)

		return mail.NewLogDriver(logger)
	})

	// Register mail facade
	p.container.Singleton("mail", func(c *container.Container) interface{} {
		return c.MustMake("mail.manager").(*mail.MailManager)
	})

	return nil
}

// Boot boots the mail service provider
func (p *MailServiceProvider) Boot() error {
	// Register all drivers with the mail manager
	manager := p.container.MustMake("mail.manager").(*mail.MailManager)

	// Register SMTP driver
	if smtpDriver, err := p.container.Make("mail.driver.smtp"); err == nil {
		manager.RegisterDriver("smtp", smtpDriver.(mail.MailDriver))
	}

	// Register SendGrid driver
	if sendgridDriver, err := p.container.Make("mail.driver.sendgrid"); err == nil {
		manager.RegisterDriver("sendgrid", sendgridDriver.(mail.MailDriver))
	}

	// Register Mailgun driver
	if mailgunDriver, err := p.container.Make("mail.driver.mailgun"); err == nil {
		manager.RegisterDriver("mailgun", mailgunDriver.(mail.MailDriver))
	}

	// Register Log driver
	if logDriver, err := p.container.Make("mail.driver.log"); err == nil {
		manager.RegisterDriver("log", logDriver.(mail.MailDriver))
	}

	return nil
}

// Provides returns the services provided by this provider
func (p *MailServiceProvider) Provides() []string {
	return []string{
		"mail.config",
		"mail.manager",
		"mail.driver.smtp",
		"mail.driver.sendgrid",
		"mail.driver.mailgun",
		"mail.driver.log",
		"mail",
	}
}
