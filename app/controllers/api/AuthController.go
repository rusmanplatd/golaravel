package api

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/validation"
	"github.com/rusman-plat-d/golaravel/pkg/helpers"
)

// AuthController handles authentication requests
type AuthController struct {
	authService services.AuthServiceInterface
}

// NewAuthController creates a new authentication controller instance
func NewAuthController(authService services.AuthServiceInterface) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// Register handles user registration
// @Summary Register a new user
// @Description Register a new user account
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body requests.RegisterRequest true "Registration request"
// @Success 201 {object} responses.RegisterResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	req := requests.NewRegisterRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		// Validation error response is already handled by the FormRequest
		return
	}

	// Get validated data
	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	// Convert to legacy request format for service compatibility
	legacyReq := &requests.RegisterRequest{
		Name:                 validated["name"].(string),
		Email:                validated["email"].(string),
		Password:             validated["password"].(string),
		PasswordConfirmation: validated["password_confirmation"].(string),
	}

	response, err := c.authService.Register(legacyReq)
	if err != nil {
		if strings.Contains(err.Error(), "already exists") {
			helpers.BadRequest(ctx, err.Error())
			return
		}
		helpers.InternalServerError(ctx, "Registration failed")
		return
	}

	helpers.Created(ctx, response)
}

// Login handles user login
// @Summary Login user
// @Description Authenticate user and return access token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body requests.LoginRequest true "Login request"
// @Success 200 {object} responses.LoginResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	req := requests.NewLoginRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.LoginRequest{
		Email:    validated["email"].(string),
		Password: validated["password"].(string),
	}

	response, err := c.authService.Login(legacyReq)
	if err != nil {
		if strings.Contains(err.Error(), "invalid credentials") ||
			strings.Contains(err.Error(), "deactivated") {
			helpers.Unauthorized(ctx, err.Error())
			return
		}
		helpers.InternalServerError(ctx, "Login failed")
		return
	}

	helpers.Success(ctx, response)
}

// ForgotPassword handles forgot password request
// @Summary Forgot password
// @Description Send password reset email
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body requests.ForgotPasswordRequest true "Forgot password request"
// @Success 200 {object} responses.ForgotPasswordResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/forgot-password [post]
func (c *AuthController) ForgotPassword(ctx *gin.Context) {
	req := requests.NewForgotPasswordRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.ForgotPasswordRequest{
		Email: validated["email"].(string),
	}

	response, err := c.authService.ForgotPassword(legacyReq)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to process forgot password request")
		return
	}

	helpers.Success(ctx, response)
}

// ResetPassword handles password reset
// @Summary Reset password
// @Description Reset user password using token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body requests.ResetPasswordRequest true "Reset password request"
// @Success 200 {object} responses.ResetPasswordResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/reset-password [post]
func (c *AuthController) ResetPassword(ctx *gin.Context) {
	req := requests.NewResetPasswordRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.ResetPasswordRequest{
		Token:                validated["token"].(string),
		Email:                validated["email"].(string),
		Password:             validated["password"].(string),
		PasswordConfirmation: validated["password_confirmation"].(string),
	}

	response, err := c.authService.ResetPassword(legacyReq)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") ||
			strings.Contains(err.Error(), "expired") {
			helpers.BadRequest(ctx, err.Error())
			return
		}
		helpers.InternalServerError(ctx, "Password reset failed")
		return
	}

	helpers.Success(ctx, response)
}

// ChangePassword handles password change
// @Summary Change password
// @Description Change user password (requires authentication)
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.ChangePasswordRequest true "Change password request"
// @Success 200 {object} responses.ChangePasswordResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/change-password [post]
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	req := requests.NewChangePasswordRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	// Get authenticated user ID
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.ChangePasswordRequest{
		CurrentPassword:         validated["current_password"].(string),
		NewPassword:             validated["new_password"].(string),
		NewPasswordConfirmation: validated["new_password_confirmation"].(string),
	}

	response, err := c.authService.ChangePassword(userID, legacyReq)
	if err != nil {
		if strings.Contains(err.Error(), "incorrect") {
			helpers.BadRequest(ctx, err.Error())
			return
		}
		helpers.InternalServerError(ctx, "Password change failed")
		return
	}

	helpers.Success(ctx, response)
}

// VerifyEmail handles email verification
// @Summary Verify email
// @Description Verify user email using token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body requests.VerifyEmailRequest true "Verify email request"
// @Success 200 {object} responses.VerifyEmailResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/verify-email [post]
func (c *AuthController) VerifyEmail(ctx *gin.Context) {
	req := requests.NewVerifyEmailRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.VerifyEmailRequest{
		Token: validated["token"].(string),
		Email: validated["email"].(string),
	}

	response, err := c.authService.VerifyEmail(legacyReq)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") ||
			strings.Contains(err.Error(), "expired") {
			helpers.BadRequest(ctx, err.Error())
			return
		}
		helpers.InternalServerError(ctx, "Email verification failed")
		return
	}

	helpers.Success(ctx, response)
}

// ResendVerification handles resend email verification
// @Summary Resend email verification
// @Description Resend email verification link
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body requests.ResendVerificationRequest true "Resend verification request"
// @Success 200 {object} responses.ResendVerificationResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/resend-verification [post]
func (c *AuthController) ResendVerification(ctx *gin.Context) {
	req := requests.NewResendVerificationRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.ResendVerificationRequest{
		Email: validated["email"].(string),
	}

	response, err := c.authService.ResendVerification(legacyReq)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to resend verification email")
		return
	}

	helpers.Success(ctx, response)
}

// GetProfile handles get user profile
// @Summary Get user profile
// @Description Get authenticated user profile
// @Tags Authentication
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.ProfileResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Router /auth/profile [get]
func (c *AuthController) GetProfile(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	response, err := c.authService.GetProfile(userID)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get profile")
		return
	}

	helpers.Success(ctx, response)
}

// UpdateProfile handles update user profile
// @Summary Update user profile
// @Description Update authenticated user profile
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.UpdateProfileRequest true "Update profile request"
// @Success 200 {object} responses.UpdateProfileResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/profile [put]
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	req := requests.NewUpdateProfileRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	// Get authenticated user ID
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.UpdateProfileRequest{}

	// Handle optional fields
	if name, exists := validated["name"]; exists && name != nil {
		nameStr := name.(string)
		legacyReq.Name = &nameStr
	}
	if email, exists := validated["email"]; exists && email != nil {
		emailStr := email.(string)
		legacyReq.Email = &emailStr
	}
	if avatar, exists := validated["avatar"]; exists && avatar != nil {
		avatarStr := avatar.(string)
		legacyReq.Avatar = &avatarStr
	}

	response, err := c.authService.UpdateProfile(userID, legacyReq)
	if err != nil {
		if strings.Contains(err.Error(), "already taken") {
			helpers.BadRequest(ctx, err.Error())
			return
		}
		helpers.InternalServerError(ctx, "Profile update failed")
		return
	}

	helpers.Success(ctx, response)
}

// RefreshToken handles token refresh
// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body requests.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} responses.RefreshTokenResponse
// @Failure 400 {object} helpers.ErrorResponse
// @Failure 422 {object} helpers.ValidationErrorResponse
// @Router /auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	req := requests.NewRefreshTokenRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.RefreshTokenRequest{
		RefreshToken: validated["refresh_token"].(string),
	}

	response, err := c.authService.RefreshToken(legacyReq)
	if err != nil {
		if strings.Contains(err.Error(), "invalid") ||
			strings.Contains(err.Error(), "expired") {
			helpers.BadRequest(ctx, err.Error())
			return
		}
		helpers.InternalServerError(ctx, "Token refresh failed")
		return
	}

	helpers.Success(ctx, response)
}

// Logout handles user logout
// @Summary Logout user
// @Description Logout user and revoke tokens
// @Tags Authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body requests.LogoutRequest true "Logout request"
// @Success 200 {object} responses.LogoutResponse
// @Failure 401 {object} helpers.ErrorResponse
// @Router /auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	req := requests.NewLogoutRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		return
	}

	// Get authenticated user ID and token ID
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		helpers.Unauthorized(ctx, "Authentication required")
		return
	}

	tokenID, exists := ctx.Get("token_id")
	if !exists {
		helpers.Unauthorized(ctx, "Token ID not found")
		return
	}

	tokenIDStr, ok := tokenID.(string)
	if !ok {
		helpers.Unauthorized(ctx, "Invalid token ID")
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		helpers.InternalServerError(ctx, "Failed to get validated data")
		return
	}

	legacyReq := &requests.LogoutRequest{}
	if revokeAll, exists := validated["revoke_all_tokens"]; exists {
		legacyReq.RevokeAllTokens = revokeAll.(bool)
	}

	response, err := c.authService.Logout(userID, tokenIDStr, legacyReq)
	if err != nil {
		helpers.InternalServerError(ctx, "Logout failed")
		return
	}

	helpers.Success(ctx, response)
}
