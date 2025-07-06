package email

import (
	"fmt"
	"net/smtp"
	"strings"

	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// EmailServiceInterface defines email service methods
type EmailServiceInterface interface {
	SendPasswordResetEmail(to, token, resetURL string) error
	SendEmailVerificationEmail(to, token, verificationURL string) error
	SendWelcomeEmail(to, name string) error
	SendPasswordChangedEmail(to, name string) error
	SendHTML(to, subject, body string) error
}

// EmailService implements email functionality
type EmailService struct {
	smtpHost     string
	smtpPort     string
	smtpUsername string
	smtpPassword string
	fromEmail    string
	fromName     string
	logger       logger.Logger
}

// NewEmailService creates a new email service instance
func NewEmailService(smtpHost, smtpPort, smtpUsername, smtpPassword, fromEmail, fromName string, logger logger.Logger) EmailServiceInterface {
	return &EmailService{
		smtpHost:     smtpHost,
		smtpPort:     smtpPort,
		smtpUsername: smtpUsername,
		smtpPassword: smtpPassword,
		fromEmail:    fromEmail,
		fromName:     fromName,
		logger:       logger,
	}
}

// SendPasswordResetEmail sends a password reset email
func (s *EmailService) SendPasswordResetEmail(to, token, resetURL string) error {
	subject := "Reset Your Password"

	// Create the reset URL with token
	fullResetURL := fmt.Sprintf("%s?token=%s&email=%s", resetURL, token, to)

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Reset Your Password</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #007bff; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f8f9fa; }
        .button { display: inline-block; padding: 12px 24px; background: #007bff; color: white; text-decoration: none; border-radius: 4px; margin: 20px 0; }
        .footer { padding: 20px; text-align: center; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Reset Your Password</h1>
        </div>
        <div class="content">
            <p>Hello,</p>
            <p>You are receiving this email because we received a password reset request for your account.</p>
            <p>Click the button below to reset your password:</p>
            <a href="%s" class="button">Reset Password</a>
            <p>If you did not request a password reset, no further action is required.</p>
            <p>This password reset link will expire in 60 minutes.</p>
        </div>
        <div class="footer">
            <p>If you're having trouble clicking the "Reset Password" button, copy and paste the URL below into your web browser:</p>
            <p>%s</p>
        </div>
    </div>
</body>
</html>
`, fullResetURL, fullResetURL)

	return s.sendEmail(to, subject, body)
}

// SendEmailVerificationEmail sends an email verification email
func (s *EmailService) SendEmailVerificationEmail(to, token, verificationURL string) error {
	subject := "Verify Your Email Address"

	// Create the verification URL with token
	fullVerificationURL := fmt.Sprintf("%s?token=%s&email=%s", verificationURL, token, to)

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Verify Your Email Address</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #28a745; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f8f9fa; }
        .button { display: inline-block; padding: 12px 24px; background: #28a745; color: white; text-decoration: none; border-radius: 4px; margin: 20px 0; }
        .footer { padding: 20px; text-align: center; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Verify Your Email Address</h1>
        </div>
        <div class="content">
            <p>Hello,</p>
            <p>Thank you for registering with us! Please verify your email address by clicking the button below:</p>
            <a href="%s" class="button">Verify Email</a>
            <p>If you did not create an account, no further action is required.</p>
            <p>This verification link will expire in 24 hours.</p>
        </div>
        <div class="footer">
            <p>If you're having trouble clicking the "Verify Email" button, copy and paste the URL below into your web browser:</p>
            <p>%s</p>
        </div>
    </div>
</body>
</html>
`, fullVerificationURL, fullVerificationURL)

	return s.sendEmail(to, subject, body)
}

// SendWelcomeEmail sends a welcome email to new users
func (s *EmailService) SendWelcomeEmail(to, name string) error {
	subject := "Welcome to Our Platform!"

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Welcome!</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #6f42c1; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f8f9fa; }
        .footer { padding: 20px; text-align: center; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Welcome, %s!</h1>
        </div>
        <div class="content">
            <p>Hello %s,</p>
            <p>Welcome to our platform! We're excited to have you on board.</p>
            <p>Your account has been successfully created and you can now access all our features.</p>
            <p>If you have any questions or need assistance, please don't hesitate to contact our support team.</p>
            <p>Thank you for choosing us!</p>
        </div>
        <div class="footer">
            <p>Best regards,<br>The Team</p>
        </div>
    </div>
</body>
</html>
`, name, name)

	return s.sendEmail(to, subject, body)
}

// SendPasswordChangedEmail sends a notification email when password is changed
func (s *EmailService) SendPasswordChangedEmail(to, name string) error {
	subject := "Password Changed Successfully"

	body := fmt.Sprintf(`
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Password Changed</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background: #ffc107; color: #333; padding: 20px; text-align: center; }
        .content { padding: 20px; background: #f8f9fa; }
        .footer { padding: 20px; text-align: center; color: #666; font-size: 12px; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>Password Changed</h1>
        </div>
        <div class="content">
            <p>Hello %s,</p>
            <p>This is to confirm that your password has been successfully changed.</p>
            <p>If you did not make this change, please contact our support team immediately.</p>
            <p>For security reasons, you may need to log in again on all your devices.</p>
        </div>
        <div class="footer">
            <p>Best regards,<br>The Team</p>
        </div>
    </div>
</body>
</html>
`, name)

	return s.sendEmail(to, subject, body)
}

// SendHTML sends a custom HTML email
func (s *EmailService) SendHTML(to, subject, body string) error {
	return s.sendEmail(to, subject, body)
}

// sendEmail sends an email using SMTP
func (s *EmailService) sendEmail(to, subject, body string) error {
	// Create authentication
	auth := smtp.PlainAuth("", s.smtpUsername, s.smtpPassword, s.smtpHost)

	// Create message
	msg := s.buildMessage(to, subject, body)

	// Send email
	addr := fmt.Sprintf("%s:%s", s.smtpHost, s.smtpPort)
	err := smtp.SendMail(addr, auth, s.fromEmail, []string{to}, []byte(msg))

	if err != nil {
		s.logger.Error("Failed to send email",
			logger.String("to", to),
			logger.String("subject", subject),
			logger.ErrorField(err))
		return fmt.Errorf("failed to send email: %w", err)
	}

	s.logger.Info("Email sent successfully",
		logger.String("to", to),
		logger.String("subject", subject))

	return nil
}

// buildMessage builds the email message
func (s *EmailService) buildMessage(to, subject, body string) string {
	var msg strings.Builder

	msg.WriteString(fmt.Sprintf("From: %s <%s>\r\n", s.fromName, s.fromEmail))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", to))
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	msg.WriteString("MIME-Version: 1.0\r\n")
	msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
	msg.WriteString("\r\n")
	msg.WriteString(body)

	return msg.String()
}
