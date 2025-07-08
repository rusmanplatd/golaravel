package web

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/rusman-plat-d/golaravel/app/controllers"
	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/services"
)

// AuthController handles web authentication operations
type AuthController struct {
	*controllers.BaseController
	authService services.AuthServiceInterface
	userService services.UserServiceInterface
}

// NewAuthController creates a new authentication controller instance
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

// ShowLoginForm displays the login form
func (c *AuthController) ShowLoginForm(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	ctx.HTML(http.StatusOK, "auth/login.blade.php", gin.H{
		"title": "Login",
	})
}

// Login handles user login
func (c *AuthController) Login(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	// Get form data
	email := c.InputString(ctx, "email")
	password := c.InputString(ctx, "password")
	remember := c.InputBool(ctx, "remember")

	// Validate required fields
	if email == "" || password == "" {
		c.FlashError(ctx, "Email and password are required")
		c.RedirectBack(ctx, "/auth/login")
		return
	}

	// Create login request
	loginReq := &requests.LoginRequest{
		Email:    email,
		Password: password,
	}

	// Attempt login
	loginResponse, err := c.authService.Login(loginReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.RedirectBack(ctx, "/auth/login")
		return
	}

	// Set session data
	ctx.Set("user_id", loginResponse.Auth.User.ID)
	ctx.Set("access_token", loginResponse.Auth.AccessToken)

	// Set cookies if remember me is checked
	if remember {
		ctx.SetCookie("remember_token", loginResponse.Auth.RefreshToken, 86400*30, "/", "", false, true)
	}

	c.FlashSuccess(ctx, "Login successful!")

	// Redirect to intended page or dashboard
	redirectTo := c.InputString(ctx, "redirect_to")
	if redirectTo != "" {
		c.Redirect(ctx, redirectTo)
	} else {
		c.Redirect(ctx, "/dashboard")
	}
}

// ShowRegisterForm displays the registration form
func (c *AuthController) ShowRegisterForm(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	ctx.HTML(http.StatusOK, "auth/register.blade.php", gin.H{
		"title": "Register",
	})
}

// Register handles user registration
func (c *AuthController) Register(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	// Get form data
	name := c.InputString(ctx, "name")
	email := c.InputString(ctx, "email")
	password := c.InputString(ctx, "password")
	passwordConfirmation := c.InputString(ctx, "password_confirmation")

	// Validate required fields
	if name == "" || email == "" || password == "" {
		c.FlashError(ctx, "All fields are required")
		c.RedirectBack(ctx, "/auth/register")
		return
	}

	// Validate password confirmation
	if password != passwordConfirmation {
		c.FlashError(ctx, "Password confirmation does not match")
		c.RedirectBack(ctx, "/auth/register")
		return
	}

	// Create register request
	registerReq := &requests.RegisterRequest{
		Name:     name,
		Email:    email,
		Password: password,
	}

	// Attempt registration
	_, err := c.authService.Register(registerReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.RedirectBack(ctx, "/auth/register")
		return
	}

	c.FlashSuccess(ctx, "Registration successful! Please check your email for verification.")
	c.Redirect(ctx, "/auth/login")
}

// ShowForgotPasswordForm displays the forgot password form
func (c *AuthController) ShowForgotPasswordForm(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	ctx.HTML(http.StatusOK, "auth/forgot-password.blade.php", gin.H{
		"title": "Forgot Password",
	})
}

// ForgotPassword handles forgot password request
func (c *AuthController) ForgotPassword(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	// Get form data
	email := c.InputString(ctx, "email")

	// Validate required fields
	if email == "" {
		c.FlashError(ctx, "Email is required")
		c.RedirectBack(ctx, "/auth/forgot-password")
		return
	}

	// Create forgot password request
	forgotReq := &requests.ForgotPasswordRequest{
		Email: email,
	}

	// Send password reset email
	_, err := c.authService.ForgotPassword(forgotReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.RedirectBack(ctx, "/auth/forgot-password")
		return
	}

	c.FlashSuccess(ctx, "Password reset link has been sent to your email.")
	c.Redirect(ctx, "/auth/login")
}

// ShowResetPasswordForm displays the reset password form
func (c *AuthController) ShowResetPasswordForm(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	token := ctx.Query("token")
	email := ctx.Query("email")

	if token == "" || email == "" {
		c.FlashError(ctx, "Invalid reset link")
		c.Redirect(ctx, "/auth/forgot-password")
		return
	}

	ctx.HTML(http.StatusOK, "auth/reset-password.blade.php", gin.H{
		"title": "Reset Password",
		"token": token,
		"email": email,
	})
}

// ResetPassword handles password reset
func (c *AuthController) ResetPassword(ctx *gin.Context) {
	// Redirect if already authenticated
	if c.Auth(ctx) {
		c.Redirect(ctx, "/dashboard")
		return
	}

	// Get form data
	token := c.InputString(ctx, "token")
	email := c.InputString(ctx, "email")
	password := c.InputString(ctx, "password")
	passwordConfirmation := c.InputString(ctx, "password_confirmation")

	// Validate required fields
	if token == "" || email == "" || password == "" {
		c.FlashError(ctx, "All fields are required")
		c.RedirectBack(ctx, "/auth/reset-password?token="+token+"&email="+email)
		return
	}

	// Validate password confirmation
	if password != passwordConfirmation {
		c.FlashError(ctx, "Password confirmation does not match")
		c.RedirectBack(ctx, "/auth/reset-password?token="+token+"&email="+email)
		return
	}

	// Create reset password request
	resetReq := &requests.ResetPasswordRequest{
		Token:    token,
		Email:    email,
		Password: password,
	}

	// Reset password
	_, err := c.authService.ResetPassword(resetReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.RedirectBack(ctx, "/auth/reset-password?token="+token+"&email="+email)
		return
	}

	c.FlashSuccess(ctx, "Password has been reset successfully. Please login with your new password.")
	c.Redirect(ctx, "/auth/login")
}

// VerifyEmail handles email verification
func (c *AuthController) VerifyEmail(ctx *gin.Context) {
	token := ctx.Query("token")
	email := ctx.Query("email")

	if token == "" || email == "" {
		c.FlashError(ctx, "Invalid verification link")
		c.Redirect(ctx, "/auth/login")
		return
	}

	// Create verify email request
	verifyReq := &requests.VerifyEmailRequest{
		Token: token,
		Email: email,
	}

	// Verify email
	_, err := c.authService.VerifyEmail(verifyReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.Redirect(ctx, "/auth/login")
		return
	}

	c.FlashSuccess(ctx, "Email verified successfully! You can now login.")
	c.Redirect(ctx, "/auth/login")
}

// ResendVerification resends email verification
func (c *AuthController) ResendVerification(ctx *gin.Context) {
	// Get form data
	email := c.InputString(ctx, "email")

	// Validate required fields
	if email == "" {
		c.FlashError(ctx, "Email is required")
		c.RedirectBack(ctx, "/auth/login")
		return
	}

	// Create resend verification request
	resendReq := &requests.ResendVerificationRequest{
		Email: email,
	}

	// Resend verification email
	_, err := c.authService.ResendVerification(resendReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.RedirectBack(ctx, "/auth/login")
		return
	}

	c.FlashSuccess(ctx, "Verification email has been sent.")
	c.Redirect(ctx, "/auth/login")
}

// ShowProfile displays the user profile
func (c *AuthController) ShowProfile(ctx *gin.Context) {
	// Check if user is authenticated
	if !c.Auth(ctx) {
		c.Redirect(ctx, "/auth/login")
		return
	}

	// Get authenticated user ID
	userID, _ := c.UserID(ctx)

	// Get user profile
	profile, err := c.authService.GetProfile(userID)
	if err != nil {
		c.FlashError(ctx, "Failed to load profile")
		c.Redirect(ctx, "/dashboard")
		return
	}

	ctx.HTML(http.StatusOK, "auth/profile.blade.php", gin.H{
		"title":   "Profile",
		"profile": profile,
	})
}

// UpdateProfile handles profile updates
func (c *AuthController) UpdateProfile(ctx *gin.Context) {
	// Check if user is authenticated
	if !c.Auth(ctx) {
		c.Redirect(ctx, "/auth/login")
		return
	}

	// Get authenticated user ID
	userID, _ := c.UserID(ctx)

	// Get form data
	name := c.InputString(ctx, "name")
	email := c.InputString(ctx, "email")
	avatar := c.InputString(ctx, "avatar")

	// Validate required fields
	if name == "" || email == "" {
		c.FlashError(ctx, "Name and email are required")
		c.RedirectBack(ctx, "/auth/profile")
		return
	}

	// Create update profile request
	updateReq := &requests.UpdateProfileRequest{
		Name:   &name,
		Email:  &email,
		Avatar: &avatar,
	}

	// Update profile
	_, err := c.authService.UpdateProfile(userID, updateReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.RedirectBack(ctx, "/auth/profile")
		return
	}

	c.FlashSuccess(ctx, "Profile updated successfully!")
	c.RedirectBack(ctx, "/auth/profile")
}

// ShowChangePasswordForm displays the change password form
func (c *AuthController) ShowChangePasswordForm(ctx *gin.Context) {
	// Check if user is authenticated
	if !c.Auth(ctx) {
		c.Redirect(ctx, "/auth/login")
		return
	}

	ctx.HTML(http.StatusOK, "auth/change-password.blade.php", gin.H{
		"title": "Change Password",
	})
}

// ChangePassword handles password change
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	// Check if user is authenticated
	if !c.Auth(ctx) {
		c.Redirect(ctx, "/auth/login")
		return
	}

	// Get authenticated user ID
	userID, _ := c.UserID(ctx)

	// Get form data
	currentPassword := c.InputString(ctx, "current_password")
	newPassword := c.InputString(ctx, "new_password")
	passwordConfirmation := c.InputString(ctx, "password_confirmation")

	// Validate required fields
	if currentPassword == "" || newPassword == "" {
		c.FlashError(ctx, "Current password and new password are required")
		c.RedirectBack(ctx, "/auth/change-password")
		return
	}

	// Validate password confirmation
	if newPassword != passwordConfirmation {
		c.FlashError(ctx, "Password confirmation does not match")
		c.RedirectBack(ctx, "/auth/change-password")
		return
	}

	// Create change password request
	changeReq := &requests.ChangePasswordRequest{
		CurrentPassword: currentPassword,
		NewPassword:     newPassword,
	}

	// Change password
	_, err := c.authService.ChangePassword(userID, changeReq)
	if err != nil {
		c.FlashError(ctx, err.Error())
		c.RedirectBack(ctx, "/auth/change-password")
		return
	}

	c.FlashSuccess(ctx, "Password changed successfully!")
	c.Redirect(ctx, "/auth/profile")
}

// Logout handles user logout
func (c *AuthController) Logout(ctx *gin.Context) {
	// Check if user is authenticated
	if !c.Auth(ctx) {
		c.Redirect(ctx, "/auth/login")
		return
	}

	// Get authenticated user ID and token
	userID, _ := c.UserID(ctx)
	accessToken := ctx.GetString("access_token")

	// Create logout request
	logoutReq := &requests.LogoutRequest{}

	// Logout user
	if accessToken != "" {
		_, err := c.authService.Logout(userID, accessToken, logoutReq)
		if err != nil {
			// Log error but continue with logout
		}
	}

	// Clear session data
	ctx.Set("user_id", nil)
	ctx.Set("access_token", nil)

	// Clear cookies
	ctx.SetCookie("remember_token", "", -1, "/", "", false, true)

	c.FlashSuccess(ctx, "You have been logged out successfully.")
	c.Redirect(ctx, "/auth/login")
}

// Dashboard displays the main dashboard
func (c *AuthController) Dashboard(ctx *gin.Context) {
	// Check if user is authenticated
	if !c.Auth(ctx) {
		c.Redirect(ctx, "/auth/login")
		return
	}

	// Get authenticated user
	user, exists := c.User(ctx)
	if !exists {
		c.Redirect(ctx, "/auth/login")
		return
	}

	ctx.HTML(http.StatusOK, "dashboard.blade.php", gin.H{
		"title": "Dashboard",
		"user":  user,
	})
}
