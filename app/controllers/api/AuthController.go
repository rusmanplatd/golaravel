package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// AuthController handles API authentication operations
// @Tags Authentication
// @Description Authentication and authorization endpoints for user management
// @BasePath /api/v1
// @Security BearerAuth
type AuthController struct {
	*controllers.BaseController
	authService services.AuthServiceInterface
	userService services.UserServiceInterface
}

// NewAuthController creates a new API authentication controller instance
func NewAuthController(
	authService services.AuthServiceInterface,
	userService services.UserServiceInterface,
) *AuthController {
	return &AuthController{
		BaseController: controllers.NewBaseController(),
		authService:    authService,
		userService:    userService,
	}
}

// Register handles user registration
// @Summary Register a new user
// @Description Create a new user account with email verification
// @Tags Authentication
// @Accept json
// @Produce json
// @Param user body requests.RegisterRequest true "User registration data"
// @Success 201 {object} responses.RegisterResponse "User successfully registered"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "John Doe", "email": "john@example.com", "password": "SecurePass123!", "password_confirmation": "SecurePass123!"}
// @Example response {"user": {"id": "01H8XYZ123456789ABCDEF0123", "name": "John Doe", "email": "john@example.com"}, "token": "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9...", "expires_at": "2024-01-01T00:00:00Z"}
// @Router /api/v1/auth/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req requests.RegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Register user
	registerResponse, err := c.authService.Register(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Created(ctx, registerResponse)
}

// Login handles user authentication
// @Summary Login user
// @Description Authenticate user credentials and return access token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param credentials body requests.LoginRequest true "User login credentials"
// @Success 200 {object} responses.LoginResponse "User successfully authenticated"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid credentials"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid credentials"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 429 {object} response.ErrorResponse "Too many login attempts"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"email": "john@example.com", "password": "SecurePass123!", "remember": true}
// @Example response {"user": {"id": "01H8XYZ123456789ABCDEF0123", "name": "John Doe", "email": "john@example.com"}, "token": "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9...", "expires_at": "2024-01-01T00:00:00Z"}
// @Router /api/v1/auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req requests.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Authenticate user
	loginResponse, err := c.authService.Login(&req)
	if err != nil {
		response.Unauthorized(ctx, err.Error())
		return
	}

	response.Success(ctx, loginResponse)
}

// Logout handles user logout
// @Summary Logout user
// @Description Revoke current user's access token
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse "User successfully logged out"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Get token ID from context (set by auth middleware)
	tokenID, tokenExists := ctx.Get("token_id")
	if !tokenExists {
		response.Unauthorized(ctx, "Token not found")
		return
	}

	// Create logout request
	req := &requests.LogoutRequest{
		RevokeAllTokens: false, // Only revoke current token
	}

	// Logout user
	_, err := c.authService.Logout(userID.(string), tokenID.(string), req)
	if err != nil {
		response.InternalServerError(ctx, "Failed to logout: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Successfully logged out"})
}

// RefreshToken handles token refresh
// @Summary Refresh access token
// @Description Generate a new access token using refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param refresh body requests.RefreshTokenRequest true "Refresh token data"
// @Success 200 {object} responses.TokenResponse "New access token generated"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid refresh token"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - expired or invalid refresh token"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"refresh_token": "eyJ0eXAiOiJKV1QiLCJhbGciOiJIUzI1NiJ9..."}
// @Router /api/v1/auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req requests.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Refresh token
	tokenResponse, err := c.authService.RefreshToken(&req)
	if err != nil {
		response.Unauthorized(ctx, err.Error())
		return
	}

	response.Success(ctx, tokenResponse)
}

// ForgotPassword handles password reset request
// @Summary Request password reset
// @Description Send password reset email to user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param email body requests.ForgotPasswordRequest true "User email for password reset"
// @Success 200 {object} response.SuccessResponse "Password reset email sent"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid email"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 429 {object} response.ErrorResponse "Too many reset attempts"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"email": "john@example.com"}
// @Router /api/v1/auth/forgot-password [post]
func (c *AuthController) ForgotPassword(ctx *gin.Context) {
	var req requests.ForgotPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Send password reset email
	_, err := c.authService.ForgotPassword(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Password reset email sent"})
}

// ResetPassword handles password reset
// @Summary Reset user password
// @Description Reset user password using reset token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param reset body requests.ResetPasswordRequest true "Password reset data"
// @Success 200 {object} response.SuccessResponse "Password successfully reset"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid or expired token"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"token": "abc123def456", "email": "john@example.com", "password": "NewSecurePass123!", "password_confirmation": "NewSecurePass123!"}
// @Router /api/v1/auth/reset-password [post]
func (c *AuthController) ResetPassword(ctx *gin.Context) {
	var req requests.ResetPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Reset password
	_, err := c.authService.ResetPassword(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Password successfully reset"})
}

// VerifyEmail handles email verification
// @Summary Verify user email
// @Description Verify user email address using verification token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param verification body requests.VerifyEmailRequest true "Email verification data"
// @Success 200 {object} response.SuccessResponse "Email successfully verified"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid or expired token"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"token": "abc123def456", "email": "john@example.com"}
// @Router /api/v1/auth/verify-email [post]
func (c *AuthController) VerifyEmail(ctx *gin.Context) {
	var req requests.VerifyEmailRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Verify email
	_, err := c.authService.VerifyEmail(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Email successfully verified"})
}

// ResendVerification handles verification email resend
// @Summary Resend verification email
// @Description Resend email verification to user
// @Tags Authentication
// @Accept json
// @Produce json
// @Param email body requests.ResendVerificationRequest true "User email for verification resend"
// @Success 200 {object} response.SuccessResponse "Verification email sent"
// @Failure 400 {object} response.ErrorResponse "Bad request - email already verified"
// @Failure 404 {object} response.ErrorResponse "User not found"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 429 {object} response.ErrorResponse "Too many resend attempts"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"email": "john@example.com"}
// @Router /api/v1/auth/resend-verification [post]
func (c *AuthController) ResendVerification(ctx *gin.Context) {
	var req requests.ResendVerificationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Resend verification email
	_, err := c.authService.ResendVerification(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Verification email sent"})
}

// GetProfile returns authenticated user profile
// @Summary Get user profile
// @Description Get authenticated user's profile information
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.User "User profile information"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/profile [get]
func (c *AuthController) GetProfile(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Get user profile
	user, err := c.userService.GetUserByID(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to get profile: "+err.Error())
		return
	}

	response.Success(ctx, user)
}

// UpdateProfile updates authenticated user profile
// @Summary Update user profile
// @Description Update authenticated user's profile information
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param profile body requests.UpdateProfileRequest true "Profile update data"
// @Success 200 {object} models.User "Updated user profile"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"name": "John Updated", "phone": "+1234567890", "bio": "Updated bio"}
// @Router /api/v1/auth/profile [put]
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	var req requests.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Update user profile
	user, err := c.authService.UpdateProfile(userID.(string), &req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, user)
}

// ChangePassword handles password change for authenticated user
// @Summary Change user password
// @Description Change authenticated user's password
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param password body requests.ChangePasswordRequest true "Password change data"
// @Success 200 {object} response.SuccessResponse "Password successfully changed"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid current password"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"current_password": "OldPass123!", "password": "NewSecurePass123!", "password_confirmation": "NewSecurePass123!"}
// @Router /api/v1/auth/change-password [post]
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	var req requests.ChangePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Change password
	_, err := c.authService.ChangePassword(userID.(string), &req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Password successfully changed"})
}

// Me returns current authenticated user
// @Summary Get current user
// @Description Get current authenticated user information
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.User "Current user information"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/me [get]
func (c *AuthController) Me(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Get current user
	user, err := c.userService.GetUserByID(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to get user: "+err.Error())
		return
	}

	response.Success(ctx, user)
}

// CheckAuth checks if user is authenticated
// @Summary Check authentication status
// @Description Check if current token is valid and user is authenticated
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse "User is authenticated"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Router /api/v1/auth/check [get]
func (c *AuthController) CheckAuth(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	response.Success(ctx, gin.H{
		"authenticated": true,
		"user_id":       userID,
	})
}

// RevokeAllTokens revokes all user tokens
// @Summary Revoke all tokens
// @Description Revoke all access tokens for authenticated user
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse "All tokens revoked successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/revoke-all [post]
func (c *AuthController) RevokeAllTokens(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Revoke all tokens
	err := c.authService.RevokeAllTokens(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to revoke tokens: "+err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "All tokens revoked successfully"})
}

// GetSessions returns user sessions
// @Summary Get user sessions
// @Description Get all active sessions for authenticated user
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.Session "User sessions"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/sessions [get]
func (c *AuthController) GetSessions(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Get user sessions
	sessions, err := c.authService.GetUserSessions(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to get sessions: "+err.Error())
		return
	}

	response.Success(ctx, sessions)
}

// RevokeSession revokes specific session
// @Summary Revoke specific session
// @Description Revoke a specific session for authenticated user
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path string true "Session ID"
// @Success 200 {object} response.SuccessResponse "Session revoked successfully"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 404 {object} response.ErrorResponse "Session not found"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/sessions/{id} [delete]
func (c *AuthController) RevokeSession(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	sessionID := ctx.Param("id")
	if sessionID == "" {
		response.BadRequest(ctx, "Session ID is required")
		return
	}

	// Revoke session
	err := c.authService.RevokeUserSession(userID.(string), sessionID)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, gin.H{"message": "Session revoked successfully"})
}

// UpdateAvatar updates user avatar
// @Summary Update user avatar
// @Description Update authenticated user's avatar image
// @Tags Authentication
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param avatar formData file true "Avatar image file"
// @Success 200 {object} models.User "Updated user with new avatar"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid file"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 413 {object} response.ErrorResponse "File too large"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/avatar [post]
func (c *AuthController) UpdateAvatar(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Get uploaded file
	file, err := ctx.FormFile("avatar")
	if err != nil {
		response.BadRequest(ctx, "Avatar file is required")
		return
	}

	// Update avatar
	avatarURL, err := c.authService.UpdateUserAvatar(userID.(string), file)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	// Get updated user
	user, err := c.userService.GetUserByID(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to get updated user: "+err.Error())
		return
	}

	// Update avatar URL in response
	user.Avatar = avatarURL

	response.Success(ctx, user)
}

// RemoveAvatar removes user avatar
// @Summary Remove user avatar
// @Description Remove authenticated user's avatar image
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} models.User "Updated user without avatar"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/avatar [delete]
func (c *AuthController) RemoveAvatar(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Remove avatar
	err := c.authService.RemoveUserAvatar(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to remove avatar: "+err.Error())
		return
	}

	// Get updated user
	user, err := c.userService.GetUserByID(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to get updated user: "+err.Error())
		return
	}

	response.Success(ctx, user)
}

// GetPreferences returns user preferences
// @Summary Get user preferences
// @Description Get authenticated user's preferences and settings
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]interface{} "User preferences"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Router /api/v1/auth/preferences [get]
func (c *AuthController) GetPreferences(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	// Get user preferences
	preferences, err := c.authService.GetUserPreferences(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to get preferences: "+err.Error())
		return
	}

	response.Success(ctx, preferences)
}

// UpdatePreferences updates user preferences
// @Summary Update user preferences
// @Description Update authenticated user's preferences and settings
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param preferences body map[string]interface{} true "User preferences data"
// @Success 200 {object} map[string]interface{} "Updated user preferences"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid or missing token"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"theme": "dark", "language": "en", "notifications": {"email": true, "push": false}}
// @Router /api/v1/auth/preferences [put]
func (c *AuthController) UpdatePreferences(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := ctx.Get("user_id")
	if !exists {
		response.Unauthorized(ctx, "User not authenticated")
		return
	}

	var preferences map[string]interface{}
	if err := ctx.ShouldBindJSON(&preferences); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Update user preferences
	err := c.authService.UpdateUserPreferences(userID.(string), preferences)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	// Get updated preferences
	updatedPreferences, err := c.authService.GetUserPreferences(userID.(string))
	if err != nil {
		response.InternalServerError(ctx, "Failed to get updated preferences: "+err.Error())
		return
	}

	response.Success(ctx, updatedPreferences)
}

// MultiTenantRegister handles multi-tenant user registration
// @Summary Multi-tenant user registration
// @Description Register a new user in a specific tenant context
// @Tags Authentication
// @Accept json
// @Produce json
// @Param registration body requests.MultiTenantRegisterRequest true "Multi-tenant registration data"
// @Success 201 {object} responses.RegisterResponse "User successfully registered in tenant"
// @Failure 400 {object} response.ErrorResponse "Bad request - validation failed"
// @Failure 404 {object} response.ErrorResponse "Tenant not found"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"tenant_id": "01H8XYZ123456789ABCDEF0123", "name": "John Doe", "email": "john@example.com", "password": "SecurePass123!", "password_confirmation": "SecurePass123!"}
// @Router /api/v1/auth/multi-tenant/register [post]
func (c *AuthController) MultiTenantRegister(ctx *gin.Context) {
	var req requests.MultiTenantRegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Register user in tenant
	registerResponse, err := c.authService.MultiTenantRegister(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Created(ctx, registerResponse)
}

// MultiTenantLogin handles multi-tenant user login
// @Summary Multi-tenant user login
// @Description Authenticate user in a specific tenant context
// @Tags Authentication
// @Accept json
// @Produce json
// @Param login body requests.MultiTenantLoginRequest true "Multi-tenant login data"
// @Success 200 {object} responses.LoginResponse "User successfully authenticated in tenant"
// @Failure 400 {object} response.ErrorResponse "Bad request - invalid credentials"
// @Failure 401 {object} response.ErrorResponse "Unauthorized - invalid credentials"
// @Failure 404 {object} response.ErrorResponse "Tenant not found"
// @Failure 422 {object} response.ValidationErrorResponse "Validation errors"
// @Failure 429 {object} response.ErrorResponse "Too many login attempts"
// @Failure 500 {object} response.ErrorResponse "Internal server error"
// @Example request {"tenant_id": "01H8XYZ123456789ABCDEF0123", "email": "john@example.com", "password": "SecurePass123!", "remember": true}
// @Router /api/v1/auth/multi-tenant/login [post]
func (c *AuthController) MultiTenantLogin(ctx *gin.Context) {
	var req requests.MultiTenantLoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Authenticate user in tenant
	loginResponse, err := c.authService.MultiTenantLogin(&req)
	if err != nil {
		response.Unauthorized(ctx, err.Error())
		return
	}

	response.Success(ctx, loginResponse)
}
