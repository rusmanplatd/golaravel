package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/middleware"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// AuthController handles web authentication requests
type AuthController struct {
	authService services.AuthServiceInterface
}

// NewAuthController creates a new web authentication controller instance
func NewAuthController(authService services.AuthServiceInterface) *AuthController {
	return &AuthController{
		authService: authService,
	}
}

// ShowLoginForm displays the login form
func (c *AuthController) ShowLoginForm(ctx *gin.Context) {
	// Redirect if already authenticated
	if userID, exists := middleware.GetAuthenticatedUser(ctx); exists && userID != "" {
		ctx.Redirect(http.StatusFound, "/dashboard")
		return
	}

	templateData := gin.H{
		"title":           "Login",
		"IsAuthenticated": false,
		"CSRFToken":       ctx.GetString("csrf_token"),
	}

	ctx.HTML(http.StatusOK, "auth.login", templateData)
}

// Login handles the login form submission
func (c *AuthController) Login(ctx *gin.Context) {
	req := requests.NewLoginRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		// Redirect back with errors
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	// Convert to legacy request format for service compatibility
	legacyReq := &requests.LoginRequest{
		Email:    validated["email"].(string),
		Password: validated["password"].(string),
	}

	response, err := c.authService.Login(legacyReq)
	if err != nil {
		// Flash error and redirect back
		ctx.SetCookie("flash_error", err.Error(), 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	// Set authentication cookie/session
	ctx.SetCookie("access_token", response.Auth.AccessToken, int(response.Auth.ExpiresIn), "/", "", false, true)
	ctx.SetCookie("flash_success", "Login successful", 60, "/", "", false, true)

	// Redirect to dashboard
	ctx.Redirect(http.StatusFound, "/dashboard")
}

// ShowRegisterForm displays the registration form
func (c *AuthController) ShowRegisterForm(ctx *gin.Context) {
	// Redirect if already authenticated
	if userID, exists := middleware.GetAuthenticatedUser(ctx); exists && userID != "" {
		ctx.Redirect(http.StatusFound, "/dashboard")
		return
	}

	templateData := gin.H{
		"title":           "Register",
		"IsAuthenticated": false,
		"CSRFToken":       ctx.GetString("csrf_token"),
	}

	ctx.HTML(http.StatusOK, "auth.register", templateData)
}

// Register handles the registration form submission
func (c *AuthController) Register(ctx *gin.Context) {
	req := requests.NewRegisterRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		// Redirect back with errors
		ctx.Redirect(http.StatusFound, "/register")
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		ctx.Redirect(http.StatusFound, "/register")
		return
	}

	// Convert to legacy request format for service compatibility
	legacyReq := &requests.RegisterRequest{
		Name:                 validated["name"].(string),
		Email:                validated["email"].(string),
		Password:             validated["password"].(string),
		PasswordConfirmation: validated["password_confirmation"].(string),
	}

	_, err = c.authService.Register(legacyReq)
	if err != nil {
		// Flash error and redirect back
		ctx.SetCookie("flash_error", err.Error(), 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/register")
		return
	}

	// Flash success message
	ctx.SetCookie("flash_success", "Registration successful! Please check your email for verification.", 60, "/", "", false, true)

	// Redirect to login
	ctx.Redirect(http.StatusFound, "/login")
}

// ShowForgotPasswordForm displays the forgot password form
func (c *AuthController) ShowForgotPasswordForm(ctx *gin.Context) {
	templateData := gin.H{
		"title":           "Forgot Password",
		"IsAuthenticated": false,
		"CSRFToken":       ctx.GetString("csrf_token"),
	}

	ctx.HTML(http.StatusOK, "auth.forgot-password", templateData)
}

// ForgotPassword handles the forgot password form submission
func (c *AuthController) ForgotPassword(ctx *gin.Context) {
	req := requests.NewForgotPasswordRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		ctx.Redirect(http.StatusFound, "/forgot-password")
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		ctx.Redirect(http.StatusFound, "/forgot-password")
		return
	}

	legacyReq := &requests.ForgotPasswordRequest{
		Email: validated["email"].(string),
	}

	_, err = c.authService.ForgotPassword(legacyReq)
	if err != nil {
		ctx.SetCookie("flash_error", err.Error(), 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/forgot-password")
		return
	}

	ctx.SetCookie("flash_success", "Password reset instructions sent to your email.", 60, "/", "", false, true)
	ctx.Redirect(http.StatusFound, "/login")
}

// ShowResetPasswordForm displays the reset password form
func (c *AuthController) ShowResetPasswordForm(ctx *gin.Context) {
	token := ctx.Query("token")
	if token == "" {
		ctx.Redirect(http.StatusFound, "/forgot-password")
		return
	}

	templateData := gin.H{
		"title":           "Reset Password",
		"IsAuthenticated": false,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"token":           token,
	}

	ctx.HTML(http.StatusOK, "auth.reset-password", templateData)
}

// ResetPassword handles the reset password form submission
func (c *AuthController) ResetPassword(ctx *gin.Context) {
	req := requests.NewResetPasswordRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		token := ctx.PostForm("token")
		ctx.Redirect(http.StatusFound, "/reset-password?token="+token)
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		token := ctx.PostForm("token")
		ctx.Redirect(http.StatusFound, "/reset-password?token="+token)
		return
	}

	legacyReq := &requests.ResetPasswordRequest{
		Token:                validated["token"].(string),
		Email:                validated["email"].(string),
		Password:             validated["password"].(string),
		PasswordConfirmation: validated["password_confirmation"].(string),
	}

	_, err = c.authService.ResetPassword(legacyReq)
	if err != nil {
		ctx.SetCookie("flash_error", err.Error(), 60, "/", "", false, true)
		token := ctx.PostForm("token")
		ctx.Redirect(http.StatusFound, "/reset-password?token="+token)
		return
	}

	ctx.SetCookie("flash_success", "Password reset successful! You can now login with your new password.", 60, "/", "", false, true)
	ctx.Redirect(http.StatusFound, "/login")
}

// VerifyEmail handles email verification
func (c *AuthController) VerifyEmail(ctx *gin.Context) {
	token := ctx.Query("token")
	if token == "" {
		ctx.SetCookie("flash_error", "Invalid verification token", 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	legacyReq := &requests.VerifyEmailRequest{
		Token: token,
	}

	_, err := c.authService.VerifyEmail(legacyReq)
	if err != nil {
		ctx.SetCookie("flash_error", err.Error(), 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	ctx.SetCookie("flash_success", "Email verified successfully! You can now login.", 60, "/", "", false, true)
	ctx.Redirect(http.StatusFound, "/login")
}

// ShowDashboard displays the user dashboard
func (c *AuthController) ShowDashboard(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	// Get user profile
	profile, err := c.authService.GetProfile(userID)
	if err != nil {
		ctx.SetCookie("flash_error", "Failed to load profile", 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	templateData := gin.H{
		"title":           "Dashboard",
		"IsAuthenticated": true,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"user":            profile.User,
	}

	ctx.HTML(http.StatusOK, "dashboard", templateData)
}

// ShowProfile displays the user profile page
func (c *AuthController) ShowProfile(ctx *gin.Context) {
	// Get authenticated user
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	// Get user profile
	profile, err := c.authService.GetProfile(userID)
	if err != nil {
		ctx.SetCookie("flash_error", "Failed to load profile", 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/dashboard")
		return
	}

	templateData := gin.H{
		"title":           "Profile",
		"IsAuthenticated": true,
		"CSRFToken":       ctx.GetString("csrf_token"),
		"user":            profile.User,
	}

	ctx.HTML(http.StatusOK, "auth.profile", templateData)
}

// UpdateProfile handles profile update form submission
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	req := requests.NewUpdateProfileRequest()
	if err := validation.ValidateRequest(ctx, req); err != nil {
		ctx.Redirect(http.StatusFound, "/profile")
		return
	}

	validated, err := req.Validated(ctx)
	if err != nil {
		ctx.Redirect(http.StatusFound, "/profile")
		return
	}

	name := validated["name"].(string)
	email := validated["email"].(string)
	legacyReq := &requests.UpdateProfileRequest{
		Name:  &name,
		Email: &email,
	}

	_, err = c.authService.UpdateProfile(userID, legacyReq)
	if err != nil {
		ctx.SetCookie("flash_error", err.Error(), 60, "/", "", false, true)
		ctx.Redirect(http.StatusFound, "/profile")
		return
	}

	ctx.SetCookie("flash_success", "Profile updated successfully!", 60, "/", "", false, true)
	ctx.Redirect(http.StatusFound, "/profile")
}

// Logout handles user logout
func (c *AuthController) Logout(ctx *gin.Context) {
	// Get authenticated user and token
	userID, exists := middleware.GetAuthenticatedUser(ctx)
	if !exists {
		ctx.Redirect(http.StatusFound, "/login")
		return
	}

	// Get token ID from context
	tokenID := ctx.GetString("token_id")

	// Logout from service
	legacyReq := &requests.LogoutRequest{}
	_, err := c.authService.Logout(userID, tokenID, legacyReq)
	if err != nil {
		// Even if logout fails, clear cookies
	}

	// Clear authentication cookies
	ctx.SetCookie("access_token", "", -1, "/", "", false, true)
	ctx.SetCookie("flash_success", "Logged out successfully!", 60, "/", "", false, true)

	ctx.Redirect(http.StatusFound, "/login")
}
