package mail

import (
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/internal/mail"
)

// WelcomeMail sends a welcome email to new users
type WelcomeMail struct {
	*mail.BaseMailable
	User     *models.User
	LoginURL string
}

// NewWelcomeMail creates a new welcome mail
func NewWelcomeMail(user *models.User, loginURL string) *WelcomeMail {
	mailable := &WelcomeMail{
		BaseMailable: mail.NewBaseMailable(),
		User:         user,
		LoginURL:     loginURL,
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject("Welcome to GoLaravel!").
		Template("mail.welcome").
		WithData("user", user).
		WithData("login_url", loginURL).
		Priority(mail.PriorityHigh).
		Queue()

	return mailable
}

// PasswordResetMail sends password reset instructions
type PasswordResetMail struct {
	*mail.BaseMailable
	User     *models.User
	Token    string
	ResetURL string
}

// NewPasswordResetMail creates a new password reset mail
func NewPasswordResetMail(user *models.User, token, resetURL string) *PasswordResetMail {
	mailable := &PasswordResetMail{
		BaseMailable: mail.NewBaseMailable(),
		User:         user,
		Token:        token,
		ResetURL:     resetURL,
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject("Password Reset Request").
		Template("mail.password_reset").
		WithData("user", user).
		WithData("reset_url", resetURL).
		WithData("token", token).
		Priority(mail.PriorityHigh).
		Queue()

	return mailable
}

// EmailVerificationMail sends email verification instructions
type EmailVerificationMail struct {
	*mail.BaseMailable
	User            *models.User
	Token           string
	VerificationURL string
}

// NewEmailVerificationMail creates a new email verification mail
func NewEmailVerificationMail(user *models.User, token, verificationURL string) *EmailVerificationMail {
	mailable := &EmailVerificationMail{
		BaseMailable:    mail.NewBaseMailable(),
		User:            user,
		Token:           token,
		VerificationURL: verificationURL,
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject("Please Verify Your Email Address").
		Template("mail.email_verification").
		WithData("user", user).
		WithData("verification_url", verificationURL).
		WithData("token", token).
		Priority(mail.PriorityHigh).
		Queue()

	return mailable
}

// PasswordChangedMail notifies users when their password is changed
type PasswordChangedMail struct {
	*mail.BaseMailable
	User      *models.User
	IPAddress string
	Timestamp time.Time
}

// NewPasswordChangedMail creates a new password changed mail
func NewPasswordChangedMail(user *models.User, ipAddress string) *PasswordChangedMail {
	mailable := &PasswordChangedMail{
		BaseMailable: mail.NewBaseMailable(),
		User:         user,
		IPAddress:    ipAddress,
		Timestamp:    time.Now(),
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject("Your Password Has Been Changed").
		Template("mail.password_changed").
		WithData("user", user).
		WithData("ip_address", ipAddress).
		WithData("timestamp", mailable.Timestamp).
		Priority(mail.PriorityHigh).
		Queue()

	return mailable
}

// InvoiceMail sends invoice emails
type InvoiceMail struct {
	*mail.BaseMailable
	User       *models.User
	InvoiceID  string
	Amount     float64
	DueDate    time.Time
	InvoicePDF []byte
	PaymentURL string
}

// NewInvoiceMail creates a new invoice mail
func NewInvoiceMail(user *models.User, invoiceID string, amount float64, dueDate time.Time, invoicePDF []byte, paymentURL string) *InvoiceMail {
	mailable := &InvoiceMail{
		BaseMailable: mail.NewBaseMailable(),
		User:         user,
		InvoiceID:    invoiceID,
		Amount:       amount,
		DueDate:      dueDate,
		InvoicePDF:   invoicePDF,
		PaymentURL:   paymentURL,
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject("Your Invoice #"+invoiceID).
		Template("mail.invoice").
		WithData("user", user).
		WithData("invoice_id", invoiceID).
		WithData("amount", amount).
		WithData("due_date", dueDate).
		WithData("payment_url", paymentURL).
		AttachFile("invoice-"+invoiceID+".pdf", invoicePDF, "application/pdf").
		Priority(mail.PriorityNormal).
		Queue()

	return mailable
}

// SystemAlertMail sends system alert emails to administrators
type SystemAlertMail struct {
	*mail.BaseMailable
	AlertLevel   string
	AlertMessage string
	Details      map[string]interface{}
	Timestamp    time.Time
	ServerInfo   map[string]string
}

// NewSystemAlertMail creates a new system alert mail
func NewSystemAlertMail(adminEmails []string, level, message string, details map[string]interface{}) *SystemAlertMail {
	mailable := &SystemAlertMail{
		BaseMailable: mail.NewBaseMailable(),
		AlertLevel:   level,
		AlertMessage: message,
		Details:      details,
		Timestamp:    time.Now(),
		ServerInfo: map[string]string{
			"hostname": "localhost", // In production, get actual hostname
			"version":  "1.0.0",
		},
	}

	// Configure the mailable
	mailable.ToEmail(adminEmails...).
		Subject("System Alert: "+level+" - "+message).
		Template("mail.system_alert").
		WithData("alert_level", level).
		WithData("alert_message", message).
		WithData("details", details).
		WithData("timestamp", mailable.Timestamp).
		WithData("server_info", mailable.ServerInfo).
		Priority(mail.PriorityHighest)

	// Don't queue critical alerts
	if level == "critical" || level == "error" {
		// Send immediately
	} else {
		mailable.Queue()
	}

	return mailable
}

// NewsletterMail sends newsletter emails
type NewsletterMail struct {
	*mail.BaseMailable
	User           *models.User
	Subject        string
	Articles       []NewsletterArticle
	UnsubscribeURL string
}

// NewsletterArticle represents a newsletter article
type NewsletterArticle struct {
	Title   string `json:"title"`
	Summary string `json:"summary"`
	URL     string `json:"url"`
	Image   string `json:"image"`
}

// NewNewsletterMail creates a new newsletter mail
func NewNewsletterMail(user *models.User, subject string, articles []NewsletterArticle, unsubscribeURL string) *NewsletterMail {
	mailable := &NewsletterMail{
		BaseMailable:   mail.NewBaseMailable(),
		User:           user,
		Subject:        subject,
		Articles:       articles,
		UnsubscribeURL: unsubscribeURL,
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject(subject).
		Template("mail.newsletter").
		WithData("user", user).
		WithData("articles", articles).
		WithData("unsubscribe_url", unsubscribeURL).
		Priority(mail.PriorityLow).
		Queue().
		OnQueue("newsletters")

	return mailable
}

// OrderConfirmationMail sends order confirmation emails
type OrderConfirmationMail struct {
	*mail.BaseMailable
	User        *models.User
	OrderID     string
	OrderItems  []OrderItem
	Total       float64
	TrackingURL string
}

// OrderItem represents an order item
type OrderItem struct {
	Name     string  `json:"name"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
	Total    float64 `json:"total"`
}

// NewOrderConfirmationMail creates a new order confirmation mail
func NewOrderConfirmationMail(user *models.User, orderID string, items []OrderItem, total float64, trackingURL string) *OrderConfirmationMail {
	mailable := &OrderConfirmationMail{
		BaseMailable: mail.NewBaseMailable(),
		User:         user,
		OrderID:      orderID,
		OrderItems:   items,
		Total:        total,
		TrackingURL:  trackingURL,
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject("Order Confirmation #"+orderID).
		Template("mail.order_confirmation").
		WithData("user", user).
		WithData("order_id", orderID).
		WithData("order_items", items).
		WithData("total", total).
		WithData("tracking_url", trackingURL).
		Priority(mail.PriorityNormal).
		Queue()

	return mailable
}

// ContactFormMail sends contact form submissions
type ContactFormMail struct {
	*mail.BaseMailable
	Name      string
	Email     string
	Subject   string
	Message   string
	IPAddress string
	Timestamp time.Time
}

// NewContactFormMail creates a new contact form mail
func NewContactFormMail(adminEmails []string, name, email, subject, message, ipAddress string) *ContactFormMail {
	mailable := &ContactFormMail{
		BaseMailable: mail.NewBaseMailable(),
		Name:         name,
		Email:        email,
		Subject:      subject,
		Message:      message,
		IPAddress:    ipAddress,
		Timestamp:    time.Now(),
	}

	// Configure the mailable
	mailable.ToEmail(adminEmails...).
		Subject("Contact Form: "+subject).
		Template("mail.contact_form").
		WithData("name", name).
		WithData("email", email).
		WithData("subject", subject).
		WithData("message", message).
		WithData("ip_address", ipAddress).
		WithData("timestamp", mailable.Timestamp).
		Priority(mail.PriorityNormal).
		Queue()

	return mailable
}

// ReminderMail sends reminder emails
type ReminderMail struct {
	*mail.BaseMailable
	User         *models.User
	ReminderType string
	Title        string
	Message      string
	ActionURL    string
	ActionText   string
	DueDate      *time.Time
}

// NewReminderMail creates a new reminder mail
func NewReminderMail(user *models.User, reminderType, title, message, actionURL, actionText string, dueDate *time.Time) *ReminderMail {
	mailable := &ReminderMail{
		BaseMailable: mail.NewBaseMailable(),
		User:         user,
		ReminderType: reminderType,
		Title:        title,
		Message:      message,
		ActionURL:    actionURL,
		ActionText:   actionText,
		DueDate:      dueDate,
	}

	// Configure the mailable
	mailable.ToEmail(user.Email).
		Subject("Reminder: "+title).
		Template("mail.reminder").
		WithData("user", user).
		WithData("reminder_type", reminderType).
		WithData("title", title).
		WithData("message", message).
		WithData("action_url", actionURL).
		WithData("action_text", actionText).
		WithData("due_date", dueDate).
		Priority(mail.PriorityNormal).
		Queue()

	return mailable
}

// TeamInvitationMail sends team invitation emails
type TeamInvitationMail struct {
	*mail.BaseMailable
	InvitedEmail string
	InviterName  string
	TeamName     string
	Role         string
	InviteURL    string
	ExpiresAt    time.Time
}

// NewTeamInvitationMail creates a new team invitation mail
func NewTeamInvitationMail(invitedEmail, inviterName, teamName, role, inviteURL string, expiresAt time.Time) *TeamInvitationMail {
	mailable := &TeamInvitationMail{
		BaseMailable: mail.NewBaseMailable(),
		InvitedEmail: invitedEmail,
		InviterName:  inviterName,
		TeamName:     teamName,
		Role:         role,
		InviteURL:    inviteURL,
		ExpiresAt:    expiresAt,
	}

	// Configure the mailable
	mailable.ToEmail(invitedEmail).
		Subject("You've been invited to join "+teamName).
		Template("mail.team_invitation").
		WithData("invited_email", invitedEmail).
		WithData("inviter_name", inviterName).
		WithData("team_name", teamName).
		WithData("role", role).
		WithData("invite_url", inviteURL).
		WithData("expires_at", expiresAt).
		Priority(mail.PriorityHigh).
		Queue()

	return mailable
}
