package notifications

import (
	"context"
	"fmt"
	"strings"
	"text/template"

	"github.com/rusman-plat-d/golaravel/internal/notifications/channels"
)

// LocalizableNotification interface for notifications that support localization
type LocalizableNotification interface {
	channels.Notification
	GetLocale(recipient channels.Recipient) string
	GetLocalizedContent(locale string) (title, message string, data map[string]interface{}, err error)
}

// Localizer interface for handling localization
type Localizer interface {
	Translate(key, locale string, params map[string]interface{}) (string, error)
	HasTranslation(key, locale string) bool
	GetSupportedLocales() []string
	GetDefaultLocale() string
}

// LocalizedNotification extends BaseNotification with localization support
type LocalizedNotification struct {
	*BaseNotification
	localizer     Localizer
	titleKey      string
	messageKey    string
	templateData  map[string]interface{}
	defaultLocale string
	localeFunc    func(channels.Recipient) string
}

// NewLocalizedNotification creates a new localized notification
func NewLocalizedNotification(
	id, notType string,
	titleKey, messageKey string,
	templateData map[string]interface{},
	localizer Localizer,
) *LocalizedNotification {
	return &LocalizedNotification{
		BaseNotification: NewBaseNotification(
			id,
			notType,
			"", // Title will be localized
			"", // Message will be localized
			templateData,
			[]string{},
			0,
			false,
			0,
		),
		localizer:     localizer,
		titleKey:      titleKey,
		messageKey:    messageKey,
		templateData:  templateData,
		defaultLocale: localizer.GetDefaultLocale(),
	}
}

// SetLocaleFunction sets a custom function to determine recipient locale
func (n *LocalizedNotification) SetLocaleFunction(fn func(channels.Recipient) string) *LocalizedNotification {
	n.localeFunc = fn
	return n
}

// GetLocale returns the locale for a recipient
func (n *LocalizedNotification) GetLocale(recipient channels.Recipient) string {
	// Use custom locale function if set
	if n.localeFunc != nil {
		if locale := n.localeFunc(recipient); locale != "" {
			return locale
		}
	}

	// Check recipient preferences
	preferences := recipient.GetPreferences()
	if locale, exists := preferences["locale"]; exists {
		if localeStr, ok := locale.(string); ok && localeStr != "" {
			return localeStr
		}
	}

	// Check for language preference
	if language, exists := preferences["language"]; exists {
		if langStr, ok := language.(string); ok && langStr != "" {
			return langStr
		}
	}

	// Fall back to default locale
	return n.defaultLocale
}

// GetLocalizedContent returns localized title and message for a locale
func (n *LocalizedNotification) GetLocalizedContent(locale string) (title, message string, data map[string]interface{}, err error) {
	// Translate title
	title, err = n.localizer.Translate(n.titleKey, locale, n.templateData)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to translate title: %w", err)
	}

	// Translate message
	message, err = n.localizer.Translate(n.messageKey, locale, n.templateData)
	if err != nil {
		return "", "", nil, fmt.Errorf("failed to translate message: %w", err)
	}

	// Include locale in data
	data = make(map[string]interface{})
	for k, v := range n.templateData {
		data[k] = v
	}
	data["locale"] = locale

	return title, message, data, nil
}

// GetTitle returns the localized title for a default locale
func (n *LocalizedNotification) GetTitle() string {
	title, _, _, err := n.GetLocalizedContent(n.defaultLocale)
	if err != nil {
		return n.titleKey // Fallback to key
	}
	return title
}

// GetMessage returns the localized message for a default locale
func (n *LocalizedNotification) GetMessage() string {
	_, message, _, err := n.GetLocalizedContent(n.defaultLocale)
	if err != nil {
		return n.messageKey // Fallback to key
	}
	return message
}

// ToMail converts to localized mail message
func (n *LocalizedNotification) ToMail() (*channels.MailMessage, error) {
	// Use default locale when no recipient context is available
	locale := n.defaultLocale
	title, message, data, err := n.GetLocalizedContent(locale)
	if err != nil {
		return nil, err
	}

	return &channels.MailMessage{
		Subject: title,
		Body:    message,
		Data:    data,
		Headers: map[string]string{
			"Content-Language": locale,
		},
	}, nil
}

// ToSlack converts to localized Slack message
func (n *LocalizedNotification) ToSlack() (*channels.SlackMessage, error) {
	// Use default locale when no recipient context is available
	locale := n.defaultLocale
	title, message, _, err := n.GetLocalizedContent(locale)
	if err != nil {
		return nil, err
	}

	return &channels.SlackMessage{
		Text: fmt.Sprintf("*%s*\n%s", title, message),
	}, nil
}

// ToSMS converts to localized SMS message
func (n *LocalizedNotification) ToSMS() (*channels.SMSMessage, error) {
	// Use default locale when no recipient context is available
	locale := n.defaultLocale
	title, message, _, err := n.GetLocalizedContent(locale)
	if err != nil {
		return nil, err
	}

	return &channels.SMSMessage{
		Body: fmt.Sprintf("%s: %s", title, message),
	}, nil
}

// ToPush converts to localized push message
func (n *LocalizedNotification) ToPush() (*channels.PushMessage, error) {
	// Use default locale when no recipient context is available
	locale := n.defaultLocale
	title, message, data, err := n.GetLocalizedContent(locale)
	if err != nil {
		return nil, err
	}

	return &channels.PushMessage{
		Title: title,
		Body:  message,
		Data:  data,
	}, nil
}

// ToWebhook converts to localized webhook message
func (n *LocalizedNotification) ToWebhook() (*channels.WebhookMessage, error) {
	// Use default locale when no recipient context is available
	locale := n.defaultLocale
	title, message, data, err := n.GetLocalizedContent(locale)
	if err != nil {
		return nil, err
	}

	return &channels.WebhookMessage{
		Method: "POST",
		Body: map[string]interface{}{
			"id":      n.GetID(),
			"type":    n.GetType(),
			"title":   title,
			"message": message,
			"data":    data,
			"locale":  locale,
		},
	}, nil
}

// ToDatabase converts to localized database data
func (n *LocalizedNotification) ToDatabase() (map[string]interface{}, error) {
	// Use default locale when no recipient context is available
	locale := n.defaultLocale
	title, message, data, err := n.GetLocalizedContent(locale)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"id":      n.GetID(),
		"type":    n.GetType(),
		"title":   title,
		"message": message,
		"data":    data,
		"locale":  locale,
	}, nil
}

// SimpleLocalizer provides a basic implementation of the Localizer interface
type SimpleLocalizer struct {
	translations  map[string]map[string]string // [locale][key] = translation
	defaultLocale string
	templates     map[string]*template.Template
}

// NewSimpleLocalizer creates a new simple localizer
func NewSimpleLocalizer(defaultLocale string) *SimpleLocalizer {
	return &SimpleLocalizer{
		translations:  make(map[string]map[string]string),
		defaultLocale: defaultLocale,
		templates:     make(map[string]*template.Template),
	}
}

// AddTranslation adds a translation for a key and locale
func (l *SimpleLocalizer) AddTranslation(locale, key, translation string) {
	if l.translations[locale] == nil {
		l.translations[locale] = make(map[string]string)
	}
	l.translations[locale][key] = translation

	// Pre-compile template if it contains variables
	if strings.Contains(translation, "{{") {
		tmpl, err := template.New(fmt.Sprintf("%s_%s", locale, key)).Parse(translation)
		if err == nil {
			l.templates[fmt.Sprintf("%s_%s", locale, key)] = tmpl
		}
	}
}

// AddTranslations adds multiple translations for a locale
func (l *SimpleLocalizer) AddTranslations(locale string, translations map[string]string) {
	for key, translation := range translations {
		l.AddTranslation(locale, key, translation)
	}
}

// Translate translates a key for a locale with parameters
func (l *SimpleLocalizer) Translate(key, locale string, params map[string]interface{}) (string, error) {
	// Try the requested locale first
	if translation, exists := l.translations[locale][key]; exists {
		return l.processTemplate(locale, key, translation, params)
	}

	// Fall back to default locale
	if locale != l.defaultLocale {
		if translation, exists := l.translations[l.defaultLocale][key]; exists {
			return l.processTemplate(l.defaultLocale, key, translation, params)
		}
	}

	// Return the key if no translation found
	return key, fmt.Errorf("translation not found for key '%s' in locale '%s'", key, locale)
}

// processTemplate processes a translation template with parameters
func (l *SimpleLocalizer) processTemplate(locale, key, translation string, params map[string]interface{}) (string, error) {
	templateKey := fmt.Sprintf("%s_%s", locale, key)

	if tmpl, exists := l.templates[templateKey]; exists {
		var result strings.Builder
		err := tmpl.Execute(&result, params)
		if err != nil {
			return translation, err
		}
		return result.String(), nil
	}

	// Simple string replacement for non-template translations
	result := translation
	for paramKey, paramValue := range params {
		placeholder := fmt.Sprintf(":%s", paramKey)
		result = strings.ReplaceAll(result, placeholder, fmt.Sprintf("%v", paramValue))
	}

	return result, nil
}

// HasTranslation checks if a translation exists for a key and locale
func (l *SimpleLocalizer) HasTranslation(key, locale string) bool {
	if _, exists := l.translations[locale][key]; exists {
		return true
	}
	// Check default locale as fallback
	if locale != l.defaultLocale {
		_, exists := l.translations[l.defaultLocale][key]
		return exists
	}
	return false
}

// GetSupportedLocales returns all supported locales
func (l *SimpleLocalizer) GetSupportedLocales() []string {
	locales := make([]string, 0, len(l.translations))
	for locale := range l.translations {
		locales = append(locales, locale)
	}
	return locales
}

// GetDefaultLocale returns the default locale
func (l *SimpleLocalizer) GetDefaultLocale() string {
	return l.defaultLocale
}

// LocalizedNotificationManager extends NotificationManager with localization support
type LocalizedNotificationManager struct {
	*NotificationManager
	localizer Localizer
}

// NewLocalizedNotificationManager creates a new localized notification manager
func NewLocalizedNotificationManager(manager *NotificationManager, localizer Localizer) *LocalizedNotificationManager {
	return &LocalizedNotificationManager{
		NotificationManager: manager,
		localizer:           localizer,
	}
}

// Send sends a notification with localization support
func (m *LocalizedNotificationManager) Send(ctx context.Context, notification channels.Notification, recipient channels.Recipient) error {
	// If it's a localizable notification, ensure proper localization
	if localizable, ok := notification.(LocalizableNotification); ok {
		locale := localizable.GetLocale(recipient)

		// Add locale to context for channels that might need it
		ctx = context.WithValue(ctx, "notification_locale", locale)
	}

	return m.NotificationManager.Send(ctx, notification, recipient)
}

// CreateLocalizedNotification creates a new localized notification
func (m *LocalizedNotificationManager) CreateLocalizedNotification(
	id, notType, titleKey, messageKey string,
	templateData map[string]interface{},
) *LocalizedNotification {
	return NewLocalizedNotification(id, notType, titleKey, messageKey, templateData, m.localizer)
}

// LocalizedNotificationBuilder helps build localized notifications
type LocalizedNotificationBuilder struct {
	manager      *LocalizedNotificationManager
	id           string
	notType      string
	titleKey     string
	messageKey   string
	templateData map[string]interface{}
	localeFunc   func(channels.Recipient) string
}

// NewLocalizedNotificationBuilder creates a new localized notification builder
func (m *LocalizedNotificationManager) NewBuilder(notType string) *LocalizedNotificationBuilder {
	return &LocalizedNotificationBuilder{
		manager:      m,
		id:           generateNotificationID(),
		notType:      notType,
		templateData: make(map[string]interface{}),
	}
}

// WithTitleKey sets the title translation key
func (b *LocalizedNotificationBuilder) WithTitleKey(key string) *LocalizedNotificationBuilder {
	b.titleKey = key
	return b
}

// WithMessageKey sets the message translation key
func (b *LocalizedNotificationBuilder) WithMessageKey(key string) *LocalizedNotificationBuilder {
	b.messageKey = key
	return b
}

// WithData adds template data
func (b *LocalizedNotificationBuilder) WithData(key string, value interface{}) *LocalizedNotificationBuilder {
	b.templateData[key] = value
	return b
}

// WithAllData sets all template data
func (b *LocalizedNotificationBuilder) WithAllData(data map[string]interface{}) *LocalizedNotificationBuilder {
	b.templateData = data
	return b
}

// WithLocaleFunction sets a custom locale function
func (b *LocalizedNotificationBuilder) WithLocaleFunction(fn func(channels.Recipient) string) *LocalizedNotificationBuilder {
	b.localeFunc = fn
	return b
}

// Build creates the localized notification
func (b *LocalizedNotificationBuilder) Build() *LocalizedNotification {
	notification := b.manager.CreateLocalizedNotification(
		b.id,
		b.notType,
		b.titleKey,
		b.messageKey,
		b.templateData,
	)

	if b.localeFunc != nil {
		notification.SetLocaleFunction(b.localeFunc)
	}

	return notification
}

// SendTo sends the notification to a recipient
func (b *LocalizedNotificationBuilder) SendTo(ctx context.Context, recipient channels.Recipient) error {
	notification := b.Build()
	return b.manager.Send(ctx, notification, recipient)
}

// Example usage and helper functions

// CreateWelcomeNotification creates a localized welcome notification
func CreateWelcomeNotification(localizer Localizer, userName string) *LocalizedNotification {
	return NewLocalizedNotification(
		generateNotificationID(),
		"welcome",
		"notifications.welcome.title",
		"notifications.welcome.message",
		map[string]interface{}{
			"user_name": userName,
		},
		localizer,
	)
}

// CreatePasswordResetNotification creates a localized password reset notification
func CreatePasswordResetNotification(localizer Localizer, userName, resetURL string) *LocalizedNotification {
	return NewLocalizedNotification(
		generateNotificationID(),
		"password_reset",
		"notifications.password_reset.title",
		"notifications.password_reset.message",
		map[string]interface{}{
			"user_name": userName,
			"reset_url": resetURL,
		},
		localizer,
	)
}

// SetupDefaultTranslations sets up common notification translations
func SetupDefaultTranslations(localizer *SimpleLocalizer) {
	// English translations
	localizer.AddTranslations("en", map[string]string{
		"notifications.welcome.title":            "Welcome to GoLaravel!",
		"notifications.welcome.message":          "Hello {{.user_name}}, welcome to our platform!",
		"notifications.password_reset.title":     "Reset Your Password",
		"notifications.password_reset.message":   "Hello {{.user_name}}, click here to reset your password: {{.reset_url}}",
		"notifications.order.created.title":      "Order Created",
		"notifications.order.created.message":    "Your order #{{.order_id}} has been created successfully.",
		"notifications.payment.received.title":   "Payment Received",
		"notifications.payment.received.message": "We have received your payment of ${{.amount}}.",
	})

	// Spanish translations
	localizer.AddTranslations("es", map[string]string{
		"notifications.welcome.title":            "¡Bienvenido a GoLaravel!",
		"notifications.welcome.message":          "Hola {{.user_name}}, ¡bienvenido a nuestra plataforma!",
		"notifications.password_reset.title":     "Restablecer Contraseña",
		"notifications.password_reset.message":   "Hola {{.user_name}}, haz clic aquí para restablecer tu contraseña: {{.reset_url}}",
		"notifications.order.created.title":      "Pedido Creado",
		"notifications.order.created.message":    "Tu pedido #{{.order_id}} ha sido creado exitosamente.",
		"notifications.payment.received.title":   "Pago Recibido",
		"notifications.payment.received.message": "Hemos recibido tu pago de ${{.amount}}.",
	})

	// French translations
	localizer.AddTranslations("fr", map[string]string{
		"notifications.welcome.title":            "Bienvenue sur GoLaravel!",
		"notifications.welcome.message":          "Bonjour {{.user_name}}, bienvenue sur notre plateforme!",
		"notifications.password_reset.title":     "Réinitialiser le Mot de Passe",
		"notifications.password_reset.message":   "Bonjour {{.user_name}}, cliquez ici pour réinitialiser votre mot de passe: {{.reset_url}}",
		"notifications.order.created.title":      "Commande Créée",
		"notifications.order.created.message":    "Votre commande #{{.order_id}} a été créée avec succès.",
		"notifications.payment.received.title":   "Paiement Reçu",
		"notifications.payment.received.message": "Nous avons reçu votre paiement de ${{.amount}}.",
	})
}
