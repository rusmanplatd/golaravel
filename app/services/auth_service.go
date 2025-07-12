package services

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/url"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/responses"
	"github.com/rusman-plat-d/golaravel/internal/auth"
	"github.com/rusman-plat-d/golaravel/internal/database"
	"github.com/rusman-plat-d/golaravel/internal/email"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"github.com/rusman-plat-d/golaravel/internal/oauth"
	"github.com/rusman-plat-d/golaravel/internal/storage"
)

// AuthServiceInterface defines authentication service methods
type AuthServiceInterface interface {
	Register(req *requests.RegisterRequest) (*responses.RegisterResponse, error)
	Login(req *requests.LoginRequest) (*responses.LoginResponse, error)
	ForgotPassword(req *requests.ForgotPasswordRequest) (*responses.ForgotPasswordResponse, error)
	ResetPassword(req *requests.ResetPasswordRequest) (*responses.ResetPasswordResponse, error)
	ChangePassword(userID string, req *requests.ChangePasswordRequest) (*responses.ChangePasswordResponse, error)
	VerifyEmail(req *requests.VerifyEmailRequest) (*responses.VerifyEmailResponse, error)
	ResendVerification(req *requests.ResendVerificationRequest) (*responses.ResendVerificationResponse, error)
	GetProfile(userID string) (*responses.ProfileResponse, error)
	UpdateProfile(userID string, req *requests.UpdateProfileRequest) (*responses.UpdateProfileResponse, error)
	RefreshToken(req *requests.RefreshTokenRequest) (*responses.RefreshTokenResponse, error)
	Logout(userID, tokenID string, req *requests.LogoutRequest) (*responses.LogoutResponse, error)
	RevokeAllTokens(userID string) error

	// Multi-tenant methods
	MultiTenantRegister(req *requests.MultiTenantRegisterRequest) (*responses.RegisterResponse, error)
	MultiTenantLogin(req *requests.MultiTenantLoginRequest) (*responses.LoginResponse, error)

	// Session management
	GetUserSessions(userID string) ([]map[string]interface{}, error)
	RevokeUserSession(userID, sessionID string) error

	// Avatar management
	UpdateUserAvatar(userID string, file *multipart.FileHeader) (string, error)
	RemoveUserAvatar(userID string) error

	// User preferences
	GetUserPreferences(userID string) (map[string]interface{}, error)
	UpdateUserPreferences(userID string, preferences map[string]interface{}) error
}

// AuthService implements authentication business logic
type AuthService struct {
	*BaseService
	userRepo        repositories.UserRepositoryInterface
	tenantRepo      repositories.TenantRepositoryInterface
	oauthService    oauth.OAuthServiceInterface
	emailService    email.EmailServiceInterface
	tenantService   TenantServiceInterface
	passwordService auth.PasswordServiceInterface
	validator       *validator.Validate
	appURL          string
	frontendURL     string
}

// NewAuthService creates a new authentication service instance
func NewAuthService(
	db *database.Database,
	logger logger.Logger,
	userRepo repositories.UserRepositoryInterface,
	oauthService oauth.OAuthServiceInterface,
	emailService email.EmailServiceInterface,
	appURL, frontendURL string,
) AuthServiceInterface {
	return &AuthService{
		BaseService:     NewBaseService(db, logger),
		userRepo:        userRepo,
		oauthService:    oauthService,
		emailService:    emailService,
		passwordService: auth.NewPasswordService(),
		validator:       validator.New(),
		appURL:          appURL,
		frontendURL:     frontendURL,
	}
}

// Register registers a new user
func (s *AuthService) Register(req *requests.RegisterRequest) (*responses.RegisterResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for registration")
	}

	// Check if user already exists
	existingUser, err := s.userRepo.FindByEmail(req.Email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, s.HandleError(err, "failed to check existing user")
	}
	if existingUser != nil {
		return nil, s.HandleError(errors.New("user already exists"), "user already exists")
	}

	// Hash password
	hashedPassword, err := s.passwordService.HashPassword(req.Password)
	if err != nil {
		return nil, s.HandleError(err, "failed to hash password")
	}

	// Create user
	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		IsActive: true,
	}

	if err := s.userRepo.CreateUser(user); err != nil {
		return nil, s.HandleError(err, "failed to create user")
	}

	// Send email verification
	if s.emailService != nil {
		if err := s.sendEmailVerification(user); err != nil {
			s.LogWarning("Failed to send email verification", logger.String("user_id", user.ID), logger.ErrorField(err))
		}
	}

	s.LogInfo("User registered successfully", logger.String("user_id", user.ID))

	return &responses.RegisterResponse{
		Message: "User registered successfully. Please check your email for verification.",
		User:    responses.ToUserData(user),
	}, nil
}

// Login authenticates a user
func (s *AuthService) Login(req *requests.LoginRequest) (*responses.LoginResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for user login")
	}

	// Find user by email
	user, err := s.userRepo.FindByEmailWithRoles(strings.ToLower(req.Email))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("invalid credentials")
		}
		return nil, s.HandleError(err, "failed to find user")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("user account is deactivated")
	}

	// Verify password
	if !user.CheckPassword(req.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Create access token
	accessToken, jwtToken, err := s.createAccessToken(user.ID, "login")
	if err != nil {
		return nil, s.HandleError(err, "failed to create access token")
	}

	// Create refresh token
	expiresAt := time.Now().Add(24 * time.Hour * 30) // 30 days
	refreshToken, err := s.oauthService.CreateRefreshToken(accessToken.ID, &expiresAt)
	if err != nil {
		return nil, s.HandleError(err, "failed to create refresh token")
	}

	// Update last login
	if err := s.userRepo.UpdateLastLogin(user.ID); err != nil {
		s.LogWarning("Failed to update last login for user", logger.String("user_id", user.ID), logger.ErrorField(err))
	}

	s.LogInfo("User logged in successfully", logger.String("email", user.Email))

	var expiresIn int
	if accessToken.ExpiresAt != nil {
		expiresIn = int(time.Until(*accessToken.ExpiresAt).Seconds())
	}

	var scope string
	if accessToken.Scopes != nil {
		scope = *accessToken.Scopes
	}

	return &responses.LoginResponse{
		Message: "Login successful",
		Auth: responses.AuthResponse{
			AccessToken:  jwtToken,
			TokenType:    "Bearer",
			ExpiresIn:    expiresIn,
			RefreshToken: refreshToken.ID,
			Scope:        scope,
			User:         responses.ToUserData(user),
		},
	}, nil
}

// Session management methods

// GetUserSessions returns user's active sessions
func (s *AuthService) GetUserSessions(userID string) ([]map[string]interface{}, error) {
	// Get user's active access tokens
	tokens, err := s.oauthService.GetUserTokens(userID)
	if err != nil {
		return nil, s.HandleError(err, "failed to get user sessions")
	}

	var sessions []map[string]interface{}
	for _, token := range tokens {
		if token.IsValid() {
			session := map[string]interface{}{
				"id":         token.ID,
				"name":       token.Name,
				"created_at": token.CreatedAt,
				"expires_at": token.ExpiresAt,
				"scopes":     token.GetScopes(),
			}
			sessions = append(sessions, session)
		}
	}

	return sessions, nil
}

// RevokeUserSession revokes a specific user session
func (s *AuthService) RevokeUserSession(userID, sessionID string) error {
	// Revoke the specific access token
	err := s.oauthService.RevokeAccessToken(sessionID)
	if err != nil {
		return s.HandleError(err, "failed to revoke user session")
	}

	s.LogInfo("User session revoked", logger.String("user_id", userID), logger.String("session_id", sessionID))
	return nil
}

// Avatar management methods

// UpdateUserAvatar updates user's avatar
func (s *AuthService) UpdateUserAvatar(userID string, file *multipart.FileHeader) (string, error) {
	// Get user
	var user models.User
	err := s.userRepo.FindByID(userID, &user)
	if err != nil {
		return "", s.HandleError(err, "failed to find user")
	}

	// Create uploaded file from multipart file
	uploadedFile := storage.NewUploadedFile(file)

	// Set options for avatar upload
	options := &storage.FileUploadOptions{
		MaxSize:          2 * 1024 * 1024, // 2MB max size for avatars
		RequireImage:     true,            // Avatar must be an image
		AllowedExts:      []string{".jpg", ".jpeg", ".png", ".gif"},
		SanitizeFilename: true,
		UniqueFilename:   true,
		GenerateHash:     true,
	}

	// Validate the file
	if err := uploadedFile.Validate(options); err != nil {
		return "", s.HandleError(err, "avatar validation failed")
	}

	// Generate a unique filename
	filename := fmt.Sprintf("%s_%s%s", userID, time.Now().Format("20060102150405"), filepath.Ext(file.Filename))

	// Store the file in the avatars directory
	avatarPath, err := uploadedFile.StorePubliclyAs("avatars", filename, "public")
	if err != nil {
		return "", s.HandleError(err, "failed to store avatar")
	}

	// Get the public URL for the avatar
	storageProvider := storage.Disk("public")
	avatarURL, err := storageProvider.URL(avatarPath)
	if err != nil {
		// If getting URL fails, try to remove the uploaded file
		_ = storageProvider.Delete(avatarPath)
		return "", s.HandleError(err, "failed to get avatar URL")
	}

	// Update user's avatar URL
	user.Avatar = avatarURL
	if err := s.userRepo.UpdateUser(&user); err != nil {
		// If update fails, try to remove the uploaded file
		_ = storageProvider.Delete(avatarPath)
		return "", s.HandleError(err, "failed to update user avatar")
	}

	s.LogInfo("User avatar updated",
		logger.String("user_id", userID),
		logger.String("avatar_url", avatarURL),
		logger.String("file_path", avatarPath),
		logger.Int64("file_size", file.Size))

	return avatarURL, nil
}

// RemoveUserAvatar removes user's avatar
func (s *AuthService) RemoveUserAvatar(userID string) error {
	// Get user
	var user models.User
	err := s.userRepo.FindByID(userID, &user)
	if err != nil {
		return s.HandleError(err, "failed to find user")
	}

	// Check if user has an avatar
	if user.Avatar == "" {
		return nil // No avatar to remove
	}

	// Get the storage provider
	storageProvider := storage.Disk("public")

	// Extract the path from the URL
	// This assumes the avatar URL is in the format: /storage/avatars/filename.ext
	// or https://domain.com/storage/avatars/filename.ext
	avatarPath := user.Avatar

	// If it's a full URL, extract just the path
	if strings.Contains(avatarPath, "://") {
		parsedURL, err := url.Parse(avatarPath)
		if err == nil {
			avatarPath = parsedURL.Path
		}
	}

	// Remove the leading "/storage/" if present
	avatarPath = strings.TrimPrefix(avatarPath, "/storage/")

	// Try to delete the file
	if err := storageProvider.Delete(avatarPath); err != nil {
		s.LogWarning("Failed to delete avatar file",
			logger.String("user_id", userID),
			logger.String("avatar_path", avatarPath),
			logger.ErrorField(err))
		// Continue anyway, as we still want to remove the reference from the user
	}

	// Remove avatar URL
	user.Avatar = ""
	if err := s.userRepo.UpdateUser(&user); err != nil {
		return s.HandleError(err, "failed to remove user avatar")
	}

	s.LogInfo("User avatar removed", logger.String("user_id", userID))
	return nil
}

// User preferences methods

// GetUserPreferences returns user's preferences
func (s *AuthService) GetUserPreferences(userID string) (map[string]interface{}, error) {
	// Get user preferences from database by user_id
	db := s.db.Default()
	var userPrefs models.UserPreferences
	err := db.Where("user_id = ?", userID).First(&userPrefs).Error
	if err != nil {
		// If no preferences found, return default preferences
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return map[string]interface{}{
				"email_notifications": true,
				"push_notifications":  true,
				"marketing_emails":    false,
				"security_alerts":     true,
				"weekly_digest":       true,
				"two_factor_enabled":  false,
			}, nil
		}
		return nil, s.HandleError(err, "failed to get user preferences")
	}

	// Convert to map
	preferences := map[string]interface{}{
		"email_notifications": userPrefs.EmailNotifications,
		"push_notifications":  userPrefs.PushNotifications,
		"marketing_emails":    userPrefs.MarketingEmails,
		"security_alerts":     userPrefs.SecurityAlerts,
		"weekly_digest":       userPrefs.WeeklyDigest,
		"two_factor_enabled":  userPrefs.TwoFactorEnabled,
	}

	return preferences, nil
}

// UpdateUserPreferences updates user's preferences
func (s *AuthService) UpdateUserPreferences(userID string, preferences map[string]interface{}) error {
	// Get existing preferences or create new
	db := s.db.Default()
	var userPrefs models.UserPreferences
	err := db.Where("user_id = ?", userID).First(&userPrefs).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return s.HandleError(err, "failed to get user preferences")
	}

	// Set user ID if creating new preferences
	if userPrefs.UserID == "" {
		userPrefs.UserID = userID
	}

	// Update preferences from map
	if val, ok := preferences["email_notifications"].(bool); ok {
		userPrefs.EmailNotifications = val
	}
	if val, ok := preferences["push_notifications"].(bool); ok {
		userPrefs.PushNotifications = val
	}
	if val, ok := preferences["marketing_emails"].(bool); ok {
		userPrefs.MarketingEmails = val
	}
	if val, ok := preferences["security_alerts"].(bool); ok {
		userPrefs.SecurityAlerts = val
	}
	if val, ok := preferences["weekly_digest"].(bool); ok {
		userPrefs.WeeklyDigest = val
	}
	if val, ok := preferences["two_factor_enabled"].(bool); ok {
		userPrefs.TwoFactorEnabled = val
	}

	// Save preferences
	if userPrefs.ID == "" {
		// Create new preferences
		if err := db.Create(&userPrefs).Error; err != nil {
			return s.HandleError(err, "failed to create user preferences")
		}
	} else {
		// Update existing preferences
		if err := db.Save(&userPrefs).Error; err != nil {
			return s.HandleError(err, "failed to update user preferences")
		}
	}

	s.LogInfo("User preferences updated", logger.String("user_id", userID))
	return nil
}

// ForgotPassword initiates password reset process
func (s *AuthService) ForgotPassword(req *requests.ForgotPasswordRequest) (*responses.ForgotPasswordResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for forgot password")
	}

	// Find user by email
	user, err := s.userRepo.FindByEmail(strings.ToLower(req.Email))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// Don't reveal if email exists or not for security
			return &responses.ForgotPasswordResponse{
				Message: "If the email exists, a password reset link has been sent.",
			}, nil
		}
		return nil, s.HandleError(err, "failed to find user")
	}

	// Check if user is active
	if !user.IsActive {
		return &responses.ForgotPasswordResponse{
			Message: "If the email exists, a password reset link has been sent.",
		}, nil
	}

	// Invalidate existing password reset tokens for this user
	if err := s.db.Default().Model(&models.PasswordResetToken{}).
		Where("user_id = ? AND is_used = false", user.ID).
		Update("is_used", true).Error; err != nil {
		s.LogWarning("Failed to invalidate existing password reset tokens", logger.String("user_id", user.ID), logger.ErrorField(err))
	}

	// Create password reset token
	resetToken := &models.PasswordResetToken{
		Email:  user.Email,
		UserID: user.ID,
	}

	if err := s.db.Default().Create(resetToken).Error; err != nil {
		return nil, s.HandleError(err, "failed to create password reset token")
	}

	// Send password reset email
	resetURL := fmt.Sprintf("%s/auth/reset-password", s.frontendURL)
	if err := s.emailService.SendPasswordResetEmail(user.Email, resetToken.Token, resetURL); err != nil {
		s.LogError("Failed to send password reset email", logger.String("user_id", user.ID), logger.ErrorField(err))
		return nil, fmt.Errorf("failed to send password reset email")
	}

	s.LogInfo("Password reset email sent", logger.String("email", user.Email))

	return &responses.ForgotPasswordResponse{
		Message: "Password reset link has been sent to your email.",
	}, nil
}

// ResetPassword resets user password using token
func (s *AuthService) ResetPassword(req *requests.ResetPasswordRequest) (*responses.ResetPasswordResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for password reset")
	}

	// Find password reset token
	var resetToken models.PasswordResetToken
	if err := s.db.Default().Where("token = ? AND email = ?", req.Token, strings.ToLower(req.Email)).First(&resetToken).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("invalid or expired reset token")
		}
		return nil, s.HandleError(err, "failed to find reset token")
	}

	// Check if token is valid
	if !resetToken.IsValid() {
		return nil, fmt.Errorf("invalid or expired reset token")
	}

	// Find user
	var user models.User
	if err := s.userRepo.FindByID(resetToken.UserID, &user); err != nil {
		return nil, s.HandleError(err, "failed to find user")
	}

	// Update user password
	if err := (&user).SetPassword(req.Password); err != nil {
		return nil, s.HandleError(err, "failed to hash password")
	}

	// Save user with new password
	if err := s.db.Default().Save(&user).Error; err != nil {
		return nil, s.HandleError(err, "failed to update user password")
	}

	// Mark token as used
	resetToken.MarkAsUsed()
	if err := s.db.Default().Save(&resetToken).Error; err != nil {
		s.LogWarning("Failed to mark reset token as used", logger.String("token_id", resetToken.ID), logger.ErrorField(err))
	}

	// Revoke all existing tokens for security
	if err := s.RevokeAllTokens(user.ID); err != nil {
		s.LogWarning("Failed to revoke all tokens after password reset", logger.String("user_id", user.ID), logger.ErrorField(err))
	}

	// Send password changed notification
	if err := s.emailService.SendPasswordChangedEmail(user.Email, user.Name); err != nil {
		s.LogWarning("Failed to send password changed email", logger.String("user_id", user.ID), logger.ErrorField(err))
	}

	s.LogInfo("Password reset successfully", logger.String("user_id", user.ID))

	return &responses.ResetPasswordResponse{
		Message: "Password has been reset successfully.",
	}, nil
}

// ChangePassword changes user password
func (s *AuthService) ChangePassword(userID string, req *requests.ChangePasswordRequest) (*responses.ChangePasswordResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for password change")
	}

	// Find user
	var user models.User
	if err := s.userRepo.FindByID(userID, &user); err != nil {
		return nil, s.HandleError(err, "failed to find user")
	}

	// Verify current password
	if !(&user).CheckPassword(req.CurrentPassword) {
		return nil, fmt.Errorf("current password is incorrect")
	}

	// Update password
	if err := (&user).SetPassword(req.NewPassword); err != nil {
		return nil, s.HandleError(err, "failed to hash new password")
	}

	// Save user
	if err := s.db.Default().Save(&user).Error; err != nil {
		return nil, s.HandleError(err, "failed to update user password")
	}

	// Send password changed notification
	if err := s.emailService.SendPasswordChangedEmail(user.Email, user.Name); err != nil {
		s.LogWarning("Failed to send password changed email", logger.String("user_id", user.ID), logger.ErrorField(err))
	}

	s.LogInfo("Password changed successfully", logger.String("user_id", user.ID))

	return &responses.ChangePasswordResponse{
		Message: "Password has been changed successfully.",
	}, nil
}

// VerifyEmail verifies user email using token
func (s *AuthService) VerifyEmail(req *requests.VerifyEmailRequest) (*responses.VerifyEmailResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for email verification")
	}

	// Find verification token
	var verificationToken models.EmailVerificationToken
	if err := s.db.Default().Where("token = ? AND email = ?", req.Token, strings.ToLower(req.Email)).First(&verificationToken).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("invalid or expired verification token")
		}
		return nil, s.HandleError(err, "failed to find verification token")
	}

	// Check if token is valid
	if !verificationToken.IsValid() {
		return nil, fmt.Errorf("invalid or expired verification token")
	}

	// Find user
	var user models.User
	if err := s.userRepo.FindByID(verificationToken.UserID, &user); err != nil {
		return nil, s.HandleError(err, "failed to find user")
	}

	// Mark email as verified
	if !(&user).IsEmailVerified() {
		(&user).MarkEmailAsVerified()
		if err := s.db.Default().Save(&user).Error; err != nil {
			return nil, s.HandleError(err, "failed to update user email verification")
		}
	}

	// Mark token as used
	verificationToken.MarkAsUsed()
	if err := s.db.Default().Save(&verificationToken).Error; err != nil {
		s.LogWarning("Failed to mark verification token as used", logger.String("token_id", verificationToken.ID), logger.ErrorField(err))
	}

	s.LogInfo("Email verified successfully", logger.String("user_id", user.ID))

	return &responses.VerifyEmailResponse{
		Message: "Email has been verified successfully.",
	}, nil
}

// ResendVerification resends email verification
func (s *AuthService) ResendVerification(req *requests.ResendVerificationRequest) (*responses.ResendVerificationResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for resend verification")
	}

	// Find user
	user, err := s.userRepo.FindByEmail(strings.ToLower(req.Email))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &responses.ResendVerificationResponse{
				Message: "If the email exists and is unverified, a verification link has been sent.",
			}, nil
		}
		return nil, s.HandleError(err, "failed to find user")
	}

	// Check if email is already verified
	if user.IsEmailVerified() {
		return &responses.ResendVerificationResponse{
			Message: "Email is already verified.",
		}, nil
	}

	// Invalidate existing verification tokens for this user
	if err := s.db.Default().Model(&models.EmailVerificationToken{}).
		Where("user_id = ? AND is_used = false", user.ID).
		Update("is_used", true).Error; err != nil {
		s.LogWarning("Failed to invalidate existing verification tokens", logger.String("user_id", user.ID), logger.ErrorField(err))
	}

	// Create new verification token
	verificationToken := &models.EmailVerificationToken{
		Email:  user.Email,
		UserID: user.ID,
	}

	if err := s.db.Default().Create(verificationToken).Error; err != nil {
		return nil, s.HandleError(err, "failed to create verification token")
	}

	// Send verification email
	verificationURL := fmt.Sprintf("%s/auth/verify-email", s.frontendURL)
	if err := s.emailService.SendEmailVerificationEmail(user.Email, verificationToken.Token, verificationURL); err != nil {
		s.LogError("Failed to send verification email", logger.String("user_id", user.ID), logger.ErrorField(err))
		return nil, fmt.Errorf("failed to send verification email")
	}

	s.LogInfo("Verification email resent", logger.String("user_id", user.ID))

	return &responses.ResendVerificationResponse{
		Message: "Verification email has been sent.",
	}, nil
}

// GetProfile retrieves user profile
func (s *AuthService) GetProfile(userID string) (*responses.ProfileResponse, error) {
	user, err := s.userRepo.FindByIDWithRoles(userID)
	if err != nil {
		return nil, s.HandleError(err, "failed to find user")
	}

	return &responses.ProfileResponse{
		User: responses.ToUserData(user),
	}, nil
}

// UpdateProfile updates user profile
func (s *AuthService) UpdateProfile(userID string, req *requests.UpdateProfileRequest) (*responses.UpdateProfileResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for profile update")
	}

	// Find user
	var user models.User
	if err := s.userRepo.FindByID(userID, &user); err != nil {
		return nil, s.HandleError(err, "failed to find user")
	}

	// Update fields if provided
	if req.Name != nil {
		user.Name = *req.Name
	}
	if req.Email != nil {
		// Check if email is already taken by another user
		existingUser, err := s.userRepo.FindByEmail(*req.Email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, s.HandleError(err, "failed to check existing email")
		}
		if existingUser != nil && existingUser.ID != userID {
			return nil, fmt.Errorf("email already taken by another user")
		}
		user.Email = strings.ToLower(*req.Email)
		// Reset email verification if email changed
		user.EmailVerifiedAt = nil
	}
	if req.Avatar != nil {
		user.Avatar = *req.Avatar
	}

	// Save user
	if err := s.db.Default().Save(&user).Error; err != nil {
		return nil, s.HandleError(err, "failed to update user")
	}

	s.LogInfo("Profile updated successfully", logger.String("user_id", user.ID))

	return &responses.UpdateProfileResponse{
		Message: "Profile updated successfully.",
		User:    responses.ToUserData(&user),
	}, nil
}

// RefreshToken refreshes access token
func (s *AuthService) RefreshToken(req *requests.RefreshTokenRequest) (*responses.RefreshTokenResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for token refresh")
	}

	// Refresh token
	newAccessToken, newRefreshToken, err := s.oauthService.RefreshAccessToken(req.RefreshToken)
	if err != nil {
		return nil, s.HandleError(err, "failed to refresh token")
	}

	// Generate JWT
	jwtToken, err := s.oauthService.GenerateJWT(newAccessToken)
	if err != nil {
		return nil, s.HandleError(err, "failed to generate JWT")
	}

	// Load user data
	var userID string
	if newAccessToken.UserID != nil {
		userID = *newAccessToken.UserID
	}
	user, err := s.userRepo.FindByIDWithRoles(userID)
	if err != nil {
		return nil, s.HandleError(err, "failed to find user")
	}

	var expiresIn int
	if newAccessToken.ExpiresAt != nil {
		expiresIn = int(time.Until(*newAccessToken.ExpiresAt).Seconds())
	}

	var scope string
	if newAccessToken.Scopes != nil {
		scope = *newAccessToken.Scopes
	}

	return &responses.RefreshTokenResponse{
		Message: "Token refreshed successfully",
		Auth: responses.AuthResponse{
			AccessToken:  jwtToken,
			TokenType:    "Bearer",
			ExpiresIn:    expiresIn,
			RefreshToken: newRefreshToken.ID,
			Scope:        scope,
			User:         responses.ToUserData(user),
		},
	}, nil
}

// Logout logs out user
func (s *AuthService) Logout(userID, tokenID string, req *requests.LogoutRequest) (*responses.LogoutResponse, error) {
	if req.RevokeAllTokens {
		// Revoke all tokens for the user
		if err := s.RevokeAllTokens(userID); err != nil {
			return nil, s.HandleError(err, "failed to revoke all tokens")
		}
	} else {
		// Revoke current token only
		if err := s.oauthService.RevokeAccessToken(tokenID); err != nil {
			return nil, s.HandleError(err, "failed to revoke access token")
		}
	}

	s.LogInfo("User logged out successfully", logger.String("user_id", userID))

	return &responses.LogoutResponse{
		Message: "Logged out successfully.",
	}, nil
}

// RevokeAllTokens revokes all tokens for a user
func (s *AuthService) RevokeAllTokens(userID string) error {
	// Get all user tokens
	var tokens []models.OAuthAccessToken
	if err := s.db.Default().Where("user_id = ? AND revoked = ?", userID, false).Find(&tokens).Error; err != nil {
		return s.HandleError(err, "failed to get user tokens")
	}

	// Revoke all tokens
	for _, token := range tokens {
		if err := s.oauthService.RevokeAccessToken(token.ID); err != nil {
			s.LogWarning("Failed to revoke token", logger.String("token_id", token.ID), logger.ErrorField(err))
		}
	}

	s.LogInfo("All tokens revoked for user", logger.String("user_id", userID))
	return nil
}

// sendEmailVerification sends an email verification to the user
func (s *AuthService) sendEmailVerification(user *models.User) error {
	if s.emailService == nil {
		s.LogWarning("Email service not configured, skipping verification email")
		return nil
	}

	// Create email verification token
	verificationToken := &models.EmailVerificationToken{
		Email:  user.Email,
		UserID: user.ID,
	}

	// Save token to database
	if err := s.db.Default().Create(verificationToken).Error; err != nil {
		return s.HandleError(err, "failed to create verification token")
	}

	// Generate verification URL
	verificationURL := fmt.Sprintf("%s/verify-email", s.frontendURL)

	// Send verification email
	if err := s.emailService.SendEmailVerificationEmail(user.Email, verificationToken.Token, verificationURL); err != nil {
		return s.HandleError(err, "failed to send verification email")
	}

	s.LogInfo("Verification email sent", logger.String("email", user.Email))
	return nil
}

// createAccessToken creates a new access token for user
func (s *AuthService) createAccessToken(userID, tokenName string) (*models.OAuthAccessToken, string, error) {
	// Get personal access client
	client, err := s.oauthService.GetPersonalAccessClient()
	if err != nil {
		return nil, "", fmt.Errorf("failed to get personal access client: %w", err)
	}

	// Create access token
	expiresAt := time.Now().Add(24 * time.Hour) // 24 hours
	accessToken, err := s.oauthService.CreateAccessToken(
		&userID,
		client.ID,
		tokenName,
		[]string{"*"}, // All scopes
		&expiresAt,
	)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create access token: %w", err)
	}

	// Generate JWT
	jwtToken, err := s.oauthService.GenerateJWT(accessToken)
	if err != nil {
		return nil, "", fmt.Errorf("failed to generate JWT: %w", err)
	}

	return accessToken, jwtToken, nil
}

// MultiTenantRegister handles user registration with tenant context
func (s *AuthService) MultiTenantRegister(req *requests.MultiTenantRegisterRequest) (*responses.RegisterResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for multi-tenant registration")
	}

	// Convert to regular register request for user creation
	userReq := &requests.RegisterRequest{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	// Register the user first
	registerResponse, err := s.Register(userReq)
	if err != nil {
		return nil, err
	}

	// Handle tenant creation or association
	if req.TenantName != "" {
		// Create new tenant using the proper request type
		tenantReq := &CreateTenantRequest{
			Name:        req.TenantName,
			Slug:        req.TenantSlug,
			Domain:      req.TenantDomain,
			Description: req.TenantDescription,
			Logo:        req.TenantLogo,
			ExpiresAt:   req.TenantExpiresAt,
		}

		// Extract user ID from register response
		userID := registerResponse.User.ID

		if s.tenantService != nil {
			if _, err := s.tenantService.CreateTenant(tenantReq, userID); err != nil {
				s.LogWarning("Failed to create tenant during registration", logger.String("user_id", userID), logger.ErrorField(err))
			}
		}
	} else if req.TenantID != "" {
		// Join existing tenant
		userID := registerResponse.User.ID
		if s.tenantService != nil {
			if err := s.tenantService.AddUserToTenant(userID, req.TenantID, "member", userID); err != nil {
				s.LogWarning("Failed to add user to tenant during registration", logger.String("user_id", userID), logger.String("tenant_id", req.TenantID), logger.ErrorField(err))
			}
		}
	}

	return registerResponse, nil
}

// MultiTenantLogin handles user login with tenant context
func (s *AuthService) MultiTenantLogin(req *requests.MultiTenantLoginRequest) (*responses.LoginResponse, error) {
	// Validate request
	if err := s.validator.Struct(req); err != nil {
		return nil, s.HandleError(err, "validation failed for multi-tenant login")
	}

	// Convert to regular login request
	loginReq := &requests.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	}

	// Perform regular login
	loginResponse, err := s.Login(loginReq)
	if err != nil {
		return nil, err
	}

	// If tenant context is provided, validate user has access
	if req.TenantID != "" {
		userID := loginResponse.Auth.User.ID
		if s.tenantService != nil {
			if err := s.tenantService.ValidateTenantAccess(userID, req.TenantID); err != nil {
				return nil, fmt.Errorf("access denied to specified tenant")
			}
		}
	} else if req.TenantSlug != "" {
		// Find tenant by slug and validate access
		tenant, err := s.tenantService.GetTenantBySlug(req.TenantSlug)
		if err != nil {
			return nil, fmt.Errorf("tenant not found")
		}

		userID := loginResponse.Auth.User.ID
		if s.tenantService != nil {
			if err := s.tenantService.ValidateTenantAccess(userID, tenant.ID); err != nil {
				return nil, fmt.Errorf("access denied to specified tenant")
			}
		}
	}

	return loginResponse, nil
}
