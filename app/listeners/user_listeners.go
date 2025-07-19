package listeners

import (
	"fmt"
	"time"

	"github.com/rusman-plat-d/golaravel/app/events"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/internal/email"
	"github.com/rusman-plat-d/golaravel/internal/logger"
)

// SendWelcomeEmailListener sends a welcome email when a user registers
type SendWelcomeEmailListener struct {
	emailService email.EmailServiceInterface
	logger       logger.Logger
}

// NewSendWelcomeEmailListener creates a new welcome email listener
func NewSendWelcomeEmailListener(emailService email.EmailServiceInterface, logger logger.Logger) *SendWelcomeEmailListener {
	return &SendWelcomeEmailListener{
		emailService: emailService,
		logger:       logger,
	}
}

// Handle processes the user registered event
func (l *SendWelcomeEmailListener) Handle(event events.Event) error {
	userRegistered, ok := event.(*events.UserRegistered)
	if !ok {
		return fmt.Errorf("invalid event type for SendWelcomeEmailListener")
	}

	user := userRegistered.User

	// Send welcome email
	subject := "Welcome to GoLaravel!"
	body := fmt.Sprintf(`
		<h1>Welcome to GoLaravel, %s!</h1>
		<p>Thank you for registering with us. We're excited to have you on board!</p>
		<p>If you have any questions, feel free to reach out to our support team.</p>
		<p>Best regards,<br>The GoLaravel Team</p>
	`, user.Name)

	err := l.emailService.SendHTML(user.Email, subject, body)
	if err != nil {
		if l.logger != nil {
			l.logger.Error("Failed to send welcome email",
				logger.String("user_id", user.ID),
				logger.String("email", user.Email),
				logger.ErrorField(err),
			)
		}
		return err
	}

	if l.logger != nil {
		l.logger.Info("Welcome email sent successfully",
			logger.String("user_id", user.ID),
			logger.String("email", user.Email),
		)
	}

	return nil
}

// ShouldQueue returns whether this listener should be queued
func (l *SendWelcomeEmailListener) ShouldQueue() bool {
	return true // Email sending should be queued
}

// GetQueue returns the queue name for this listener
func (l *SendWelcomeEmailListener) GetQueue() string {
	return "emails"
}

// LogUserLoginListener logs user login events
type LogUserLoginListener struct {
	logger logger.Logger
}

// NewLogUserLoginListener creates a new login logger listener
func NewLogUserLoginListener(logger logger.Logger) *LogUserLoginListener {
	return &LogUserLoginListener{
		logger: logger,
	}
}

// Handle processes the user logged in event
func (l *LogUserLoginListener) Handle(event events.Event) error {
	userLoggedIn, ok := event.(*events.UserLoggedIn)
	if !ok {
		return fmt.Errorf("invalid event type for LogUserLoginListener")
	}

	if l.logger != nil {
		l.logger.Info("User logged in",
			logger.String("user_id", userLoggedIn.User.ID),
			logger.String("email", userLoggedIn.User.Email),
			logger.String("ip_address", userLoggedIn.IPAddress),
			logger.String("user_agent", userLoggedIn.UserAgent),
		)
	}

	return nil
}

// ShouldQueue returns whether this listener should be queued
func (l *LogUserLoginListener) ShouldQueue() bool {
	return false // Logging should be immediate
}

// GetQueue returns the queue name for this listener
func (l *LogUserLoginListener) GetQueue() string {
	return ""
}

// SendPasswordResetEmailListener sends password reset emails
type SendPasswordResetEmailListener struct {
	emailService email.EmailServiceInterface
	logger       logger.Logger
	frontendURL  string
}

// NewSendPasswordResetEmailListener creates a new password reset email listener
func NewSendPasswordResetEmailListener(emailService email.EmailServiceInterface, logger logger.Logger, frontendURL string) *SendPasswordResetEmailListener {
	return &SendPasswordResetEmailListener{
		emailService: emailService,
		logger:       logger,
		frontendURL:  frontendURL,
	}
}

// Handle processes the password reset requested event
func (l *SendPasswordResetEmailListener) Handle(event events.Event) error {
	passwordResetRequested, ok := event.(*events.UserPasswordResetRequested)
	if !ok {
		return fmt.Errorf("invalid event type for SendPasswordResetEmailListener")
	}

	user := passwordResetRequested.User
	token := passwordResetRequested.Token

	// Create password reset URL
	resetURL := fmt.Sprintf("%s/reset-password?token=%s&email=%s", l.frontendURL, token, user.Email)

	// Send password reset email
	subject := "Password Reset Request"
	body := fmt.Sprintf(`
		<h1>Password Reset Request</h1>
		<p>Hello %s,</p>
		<p>We received a request to reset your password. Click the link below to reset your password:</p>
		<p><a href="%s">Reset Password</a></p>
		<p>If you didn't request a password reset, you can safely ignore this email.</p>
		<p>This link will expire in 1 hour for security reasons.</p>
		<p>Best regards,<br>The GoLaravel Team</p>
	`, user.Name, resetURL)

	err := l.emailService.SendHTML(user.Email, subject, body)
	if err != nil {
		if l.logger != nil {
			l.logger.Error("Failed to send password reset email",
				logger.String("user_id", user.ID),
				logger.String("email", user.Email),
				logger.ErrorField(err),
			)
		}
		return err
	}

	if l.logger != nil {
		l.logger.Info("Password reset email sent successfully",
			logger.String("user_id", user.ID),
			logger.String("email", user.Email),
		)
	}

	return nil
}

// ShouldQueue returns whether this listener should be queued
func (l *SendPasswordResetEmailListener) ShouldQueue() bool {
	return true // Email sending should be queued
}

// GetQueue returns the queue name for this listener
func (l *SendPasswordResetEmailListener) GetQueue() string {
	return "emails"
}

// SendEmailVerificationListener sends email verification emails
type SendEmailVerificationListener struct {
	emailService email.EmailServiceInterface
	logger       logger.Logger
	frontendURL  string
}

// NewSendEmailVerificationListener creates a new email verification listener
func NewSendEmailVerificationListener(emailService email.EmailServiceInterface, logger logger.Logger, frontendURL string) *SendEmailVerificationListener {
	return &SendEmailVerificationListener{
		emailService: emailService,
		logger:       logger,
		frontendURL:  frontendURL,
	}
}

// Handle processes the user registered event to send verification email
func (l *SendEmailVerificationListener) Handle(event events.Event) error {
	userRegistered, ok := event.(*events.UserRegistered)
	if !ok {
		return fmt.Errorf("invalid event type for SendEmailVerificationListener")
	}

	user := userRegistered.User

	// Generate a secure verification token
	// In a real implementation, we would use a secure random token generator
	verificationToken := fmt.Sprintf("verify_%d_%s", time.Now().Unix(), user.ID[:8])

	// Save token to database
	expiresAt := time.Now().Add(24 * time.Hour)

	// In a real implementation, we would save this token to the database
	// Example:
	// emailVerificationRepo := repositories.NewEmailVerificationRepository()
	// err := emailVerificationRepo.Create(&models.EmailVerificationToken{
	//     UserID:    user.ID,
	//     Email:     user.Email,
	//     Token:     verificationToken,
	//     ExpiresAt: expiresAt,
	// })
	// if err != nil {
	//     if l.logger != nil {
	//         l.logger.Error("Failed to save verification token",
	//             logger.String("user_id", user.ID),
	//             logger.String("email", user.Email),
	//             logger.ErrorField(err),
	//         )
	//     }
	//     return err
	// }

	// For now, just log it
	if l.logger != nil {
		l.logger.Debug("Generated verification token",
			logger.String("user_id", user.ID),
			logger.String("token", verificationToken),
			logger.String("expires_at", expiresAt.Format(time.RFC3339)),
		)
	}

	// Create verification URL
	verificationURL := fmt.Sprintf("%s/verify-email?token=%s&email=%s", l.frontendURL, verificationToken, user.Email)

	// Send email verification email
	subject := "Please Verify Your Email Address"
	body := fmt.Sprintf(`
		<h1>Email Verification Required</h1>
		<p>Hello %s,</p>
		<p>Thank you for registering with GoLaravel! Please verify your email address by clicking the link below:</p>
		<p><a href="%s">Verify Email Address</a></p>
		<p>If you didn't create an account with us, you can safely ignore this email.</p>
		<p>This link will expire in 24 hours for security reasons.</p>
		<p>Best regards,<br>The GoLaravel Team</p>
	`, user.Name, verificationURL)

	err := l.emailService.SendHTML(user.Email, subject, body)
	if err != nil {
		if l.logger != nil {
			l.logger.Error("Failed to send email verification email",
				logger.String("user_id", user.ID),
				logger.String("email", user.Email),
				logger.ErrorField(err),
			)
		}
		return err
	}

	if l.logger != nil {
		l.logger.Info("Email verification email sent successfully",
			logger.String("user_id", user.ID),
			logger.String("email", user.Email),
		)
	}

	return nil
}

// ShouldQueue returns whether this listener should be queued
func (l *SendEmailVerificationListener) ShouldQueue() bool {
	return true // Email sending should be queued
}

// GetQueue returns the queue name for this listener
func (l *SendEmailVerificationListener) GetQueue() string {
	return "emails"
}

// NotifyAdminOfNewUserListener notifies administrators of new user registrations
type NotifyAdminOfNewUserListener struct {
	emailService email.EmailServiceInterface
	logger       logger.Logger
	adminEmails  []string
}

// NewNotifyAdminOfNewUserListener creates a new admin notification listener
func NewNotifyAdminOfNewUserListener(emailService email.EmailServiceInterface, logger logger.Logger, adminEmails []string) *NotifyAdminOfNewUserListener {
	return &NotifyAdminOfNewUserListener{
		emailService: emailService,
		logger:       logger,
		adminEmails:  adminEmails,
	}
}

// Handle processes the user registered event to notify admins
func (l *NotifyAdminOfNewUserListener) Handle(event events.Event) error {
	userRegistered, ok := event.(*events.UserRegistered)
	if !ok {
		return fmt.Errorf("invalid event type for NotifyAdminOfNewUserListener")
	}

	user := userRegistered.User

	// Send notification to all admin emails
	subject := "New User Registration"
	body := fmt.Sprintf(`
		<h1>New User Registration</h1>
		<p>A new user has registered on GoLaravel:</p>
		<ul>
			<li><strong>Name:</strong> %s</li>
			<li><strong>Email:</strong> %s</li>
			<li><strong>User ID:</strong> %s</li>
			<li><strong>Registration Time:</strong> %s</li>
		</ul>
		<p>Please review the user account if necessary.</p>
		<p>Best regards,<br>GoLaravel System</p>
	`, user.Name, user.Email, user.ID, user.CreatedAt.Format("2006-01-02 15:04:05"))

	for _, adminEmail := range l.adminEmails {
		err := l.emailService.SendHTML(adminEmail, subject, body)
		if err != nil {
			if l.logger != nil {
				l.logger.Error("Failed to send admin notification email",
					logger.String("user_id", user.ID),
					logger.String("admin_email", adminEmail),
					logger.ErrorField(err),
				)
			}
			// Continue with other admin emails even if one fails
		} else {
			if l.logger != nil {
				l.logger.Info("Admin notification email sent successfully",
					logger.String("user_id", user.ID),
					logger.String("admin_email", adminEmail),
				)
			}
		}
	}

	return nil
}

// ShouldQueue returns whether this listener should be queued
func (l *NotifyAdminOfNewUserListener) ShouldQueue() bool {
	return true // Email sending should be queued
}

// GetQueue returns the queue name for this listener
func (l *NotifyAdminOfNewUserListener) GetQueue() string {
	return "notifications"
}

// UpdateUserLastLoginListener updates the user's last login timestamp
type UpdateUserLastLoginListener struct {
	userRepo repositories.UserRepositoryInterface
	logger   logger.Logger
}

// NewUpdateUserLastLoginListener creates a new last login updater listener
func NewUpdateUserLastLoginListener(userRepo repositories.UserRepositoryInterface, logger logger.Logger) *UpdateUserLastLoginListener {
	return &UpdateUserLastLoginListener{
		userRepo: userRepo,
		logger:   logger,
	}
}

// Handle processes the user logged in event to update last login
func (l *UpdateUserLastLoginListener) Handle(event events.Event) error {
	userLoggedIn, ok := event.(*events.UserLoggedIn)
	if !ok {
		return fmt.Errorf("invalid event type for UpdateUserLastLoginListener")
	}

	err := l.userRepo.UpdateLastLogin(userLoggedIn.User.ID)
	if err != nil {
		if l.logger != nil {
			l.logger.Error("Failed to update user last login",
				logger.String("user_id", userLoggedIn.User.ID),
				logger.ErrorField(err),
			)
		}
		return err
	}

	if l.logger != nil {
		l.logger.Debug("User last login updated successfully",
			logger.String("user_id", userLoggedIn.User.ID),
		)
	}

	return nil
}

// ShouldQueue returns whether this listener should be queued
func (l *UpdateUserLastLoginListener) ShouldQueue() bool {
	return false // Database updates should be immediate
}

// GetQueue returns the queue name for this listener
func (l *UpdateUserLastLoginListener) GetQueue() string {
	return ""
}
