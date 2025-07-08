package api

import (
	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/response"
)

// AuthController handles API authentication operations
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
// @Description Register a new user account
// @Tags authentication
// @Accept json
// @Produce json
// @Param user body requests.RegisterRequest true "Registration data"
// @Success 201 {object} responses.RegisterResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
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
// @Description Authenticate user and return access token
// @Tags authentication
// @Accept json
// @Produce json
// @Param credentials body requests.LoginRequest true "Login credentials"
// @Success 200 {object} responses.LoginResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req requests.LoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Login user
	loginResponse, err := c.authService.Login(&req)
	if err != nil {
		response.Unauthorized(ctx, err.Error())
		return
	}

	response.Success(ctx, loginResponse)
}

// ForgotPassword initiates password reset process
// @Summary Forgot password
// @Description Send password reset link to user's email
// @Tags authentication
// @Accept json
// @Produce json
// @Param email body requests.ForgotPasswordRequest true "Email address"
// @Success 200 {object} responses.ForgotPasswordResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/forgot-password [post]
func (c *AuthController) ForgotPassword(ctx *gin.Context) {
	var req requests.ForgotPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Send password reset email
	forgotResponse, err := c.authService.ForgotPassword(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, forgotResponse)
}

// ResetPassword resets user password using token
// @Summary Reset password
// @Description Reset user password using reset token
// @Tags authentication
// @Accept json
// @Produce json
// @Param reset body requests.ResetPasswordRequest true "Reset password data"
// @Success 200 {object} responses.ResetPasswordResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/reset-password [post]
func (c *AuthController) ResetPassword(ctx *gin.Context) {
	var req requests.ResetPasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Reset password
	resetResponse, err := c.authService.ResetPassword(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, resetResponse)
}

// VerifyEmail verifies user email using token
// @Summary Verify email
// @Description Verify user email address using verification token
// @Tags authentication
// @Accept json
// @Produce json
// @Param verify body requests.VerifyEmailRequest true "Email verification data"
// @Success 200 {object} responses.VerifyEmailResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/verify-email [post]
func (c *AuthController) VerifyEmail(ctx *gin.Context) {
	var req requests.VerifyEmailRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Verify email
	verifyResponse, err := c.authService.VerifyEmail(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, verifyResponse)
}

// ResendVerification resends email verification
// @Summary Resend verification email
// @Description Resend email verification link
// @Tags authentication
// @Accept json
// @Produce json
// @Param email body requests.ResendVerificationRequest true "Email address"
// @Success 200 {object} responses.ResendVerificationResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/resend-verification [post]
func (c *AuthController) ResendVerification(ctx *gin.Context) {
	var req requests.ResendVerificationRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Resend verification email
	resendResponse, err := c.authService.ResendVerification(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, resendResponse)
}

// GetProfile returns authenticated user's profile
// @Summary Get user profile
// @Description Get authenticated user's profile information
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.ProfileResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Router /api/v1/auth/profile [get]
func (c *AuthController) GetProfile(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.UserID(ctx)
	if !exists {
		response.Unauthorized(ctx, "Authentication required")
		return
	}

	// Get user profile
	profile, err := c.authService.GetProfile(userID)
	if err != nil {
		response.NotFound(ctx, "Profile not found")
		return
	}

	response.Success(ctx, profile)
}

// UpdateProfile updates authenticated user's profile
// @Summary Update user profile
// @Description Update authenticated user's profile information
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param profile body requests.UpdateProfileRequest true "Profile data"
// @Success 200 {object} responses.UpdateProfileResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/profile [put]
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.UserID(ctx)
	if !exists {
		response.Unauthorized(ctx, "Authentication required")
		return
	}

	var req requests.UpdateProfileRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Update profile
	updateResponse, err := c.authService.UpdateProfile(userID, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, updateResponse)
}

// ChangePassword changes authenticated user's password
// @Summary Change password
// @Description Change authenticated user's password
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param password body requests.ChangePasswordRequest true "Password change data"
// @Success 200 {object} responses.ChangePasswordResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/change-password [post]
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.UserID(ctx)
	if !exists {
		response.Unauthorized(ctx, "Authentication required")
		return
	}

	var req requests.ChangePasswordRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Change password
	changeResponse, err := c.authService.ChangePassword(userID, &req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, changeResponse)
}

// RefreshToken refreshes access token
// @Summary Refresh access token
// @Description Refresh access token using refresh token
// @Tags authentication
// @Accept json
// @Produce json
// @Param refresh body requests.RefreshTokenRequest true "Refresh token data"
// @Success 200 {object} responses.RefreshTokenResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req requests.RefreshTokenRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Refresh token
	refreshResponse, err := c.authService.RefreshToken(&req)
	if err != nil {
		response.Unauthorized(ctx, err.Error())
		return
	}

	response.Success(ctx, refreshResponse)
}

// Logout logs out the authenticated user
// @Summary Logout user
// @Description Logout authenticated user and revoke access token
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} responses.LogoutResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.UserID(ctx)
	if !exists {
		response.Unauthorized(ctx, "Authentication required")
		return
	}

	// Get access token from header
	accessToken := ctx.GetHeader("Authorization")
	if accessToken != "" && len(accessToken) > 7 && accessToken[:7] == "Bearer " {
		accessToken = accessToken[7:]
	}

	// Create logout request
	logoutReq := &requests.LogoutRequest{}

	// Logout user
	logoutResponse, err := c.authService.Logout(userID, accessToken, logoutReq)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Success(ctx, logoutResponse)
}

// RevokeAllTokens revokes all tokens for the authenticated user
// @Summary Revoke all tokens
// @Description Revoke all access tokens for authenticated user
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/revoke-all [post]
func (c *AuthController) RevokeAllTokens(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.UserID(ctx)
	if !exists {
		response.Unauthorized(ctx, "Authentication required")
		return
	}

	// Revoke all tokens
	err := c.authService.RevokeAllTokens(userID)
	if err != nil {
		response.InternalServerError(ctx, "Failed to revoke tokens")
		return
	}

	response.Success(ctx, gin.H{
		"message": "All tokens have been revoked successfully",
	})
}

// MultiTenantRegister handles multi-tenant user registration
// @Summary Multi-tenant registration
// @Description Register a new user with tenant context
// @Tags authentication
// @Accept json
// @Produce json
// @Param user body requests.MultiTenantRegisterRequest true "Multi-tenant registration data"
// @Success 201 {object} responses.RegisterResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/register/tenant [post]
func (c *AuthController) MultiTenantRegister(ctx *gin.Context) {
	var req requests.MultiTenantRegisterRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Register user with tenant context
	registerResponse, err := c.authService.MultiTenantRegister(&req)
	if err != nil {
		response.BadRequest(ctx, err.Error())
		return
	}

	response.Created(ctx, registerResponse)
}

// MultiTenantLogin handles multi-tenant user login
// @Summary Multi-tenant login
// @Description Login user with tenant context
// @Tags authentication
// @Accept json
// @Produce json
// @Param credentials body requests.MultiTenantLoginRequest true "Multi-tenant login credentials"
// @Success 200 {object} responses.LoginResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Failure 422 {object} response.ValidationErrorResponse
// @Router /api/v1/auth/login/tenant [post]
func (c *AuthController) MultiTenantLogin(ctx *gin.Context) {
	var req requests.MultiTenantLoginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		response.JSONValidationError(ctx, err.Error())
		return
	}

	// Login user with tenant context
	loginResponse, err := c.authService.MultiTenantLogin(&req)
	if err != nil {
		response.Unauthorized(ctx, err.Error())
		return
	}

	response.Success(ctx, loginResponse)
}

// Me returns current authenticated user information
// @Summary Get current user
// @Description Get current authenticated user information
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/me [get]
func (c *AuthController) Me(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.UserID(ctx)
	if !exists {
		response.Unauthorized(ctx, "Authentication required")
		return
	}

	// Get user by ID
	user, err := c.userService.GetUserByID(userID)
	if err != nil {
		response.NotFound(ctx, "User not found")
		return
	}

	// Get user roles
	roles, err := c.userService.GetUserRoles(userID)
	if err != nil {
		roles = nil
	}

	// Get user permissions
	permissions, err := c.userService.GetUserPermissions(userID)
	if err != nil {
		permissions = nil
	}

	// Get user tenants
	tenants, err := c.userService.GetUserTenants(userID)
	if err != nil {
		tenants = nil
	}

	response.Success(ctx, gin.H{
		"user":        user,
		"roles":       roles,
		"permissions": permissions,
		"tenants":     tenants,
	})
}

// CheckAuth checks if user is authenticated
// @Summary Check authentication
// @Description Check if current user is authenticated
// @Tags authentication
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /api/v1/auth/check [get]
func (c *AuthController) CheckAuth(ctx *gin.Context) {
	// Get authenticated user ID
	userID, exists := c.UserID(ctx)
	if !exists {
		response.Unauthorized(ctx, "Not authenticated")
		return
	}

	response.Success(ctx, gin.H{
		"authenticated": true,
		"user_id":       userID,
	})
}
