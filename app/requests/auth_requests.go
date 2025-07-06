package requests

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/validation"
)

// RegisterRequest represents a user registration request
type RegisterRequest struct {
	*validation.BaseFormRequest
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// NewRegisterRequest creates a new RegisterRequest instance
func NewRegisterRequest() *RegisterRequest {
	return &RegisterRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *RegisterRequest) Rules() map[string]string {
	return map[string]string{
		"name":                  "required|string|min:2|max:100",
		"email":                 "required|email|unique:users,email",
		"password":              "required|string|min:8|max:255",
		"password_confirmation": "required|string|same:password",
	}
}

// Messages returns custom validation messages
func (r *RegisterRequest) Messages() map[string]string {
	return map[string]string{
		"name.required":                  "The :attribute field is required.",
		"name.min":                       "The :attribute must be at least :min characters.",
		"name.max":                       "The :attribute may not be greater than :max characters.",
		"email.required":                 "The :attribute field is required.",
		"email.email":                    "The :attribute must be a valid email address.",
		"email.unique":                   "The :attribute has already been taken.",
		"password.required":              "The :attribute field is required.",
		"password.min":                   "The :attribute must be at least :min characters.",
		"password.max":                   "The :attribute may not be greater than :max characters.",
		"password_confirmation.required": "The :attribute field is required.",
		"password_confirmation.same":     "The :attribute and password must match.",
	}
}

// Attributes returns custom attribute names
func (r *RegisterRequest) Attributes() map[string]string {
	return map[string]string{
		"name":                  "name",
		"email":                 "email address",
		"password":              "password",
		"password_confirmation": "password confirmation",
	}
}

// LoginRequest represents a user login request
type LoginRequest struct {
	*validation.BaseFormRequest
	Email    string `json:"email"`
	Password string `json:"password"`
}

// NewLoginRequest creates a new LoginRequest instance
func NewLoginRequest() *LoginRequest {
	return &LoginRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *LoginRequest) Rules() map[string]string {
	return map[string]string{
		"email":    "required|email",
		"password": "required|string",
	}
}

// Messages returns custom validation messages
func (r *LoginRequest) Messages() map[string]string {
	return map[string]string{
		"email.required":    "The :attribute field is required.",
		"email.email":       "The :attribute must be a valid email address.",
		"password.required": "The :attribute field is required.",
	}
}

// Attributes returns custom attribute names
func (r *LoginRequest) Attributes() map[string]string {
	return map[string]string{
		"email":    "email address",
		"password": "password",
	}
}

// ForgotPasswordRequest represents a forgot password request
type ForgotPasswordRequest struct {
	*validation.BaseFormRequest
	Email string `json:"email"`
}

// NewForgotPasswordRequest creates a new ForgotPasswordRequest instance
func NewForgotPasswordRequest() *ForgotPasswordRequest {
	return &ForgotPasswordRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *ForgotPasswordRequest) Rules() map[string]string {
	return map[string]string{
		"email": "required|email",
	}
}

// Messages returns custom validation messages
func (r *ForgotPasswordRequest) Messages() map[string]string {
	return map[string]string{
		"email.required": "The :attribute field is required.",
		"email.email":    "The :attribute must be a valid email address.",
	}
}

// Attributes returns custom attribute names
func (r *ForgotPasswordRequest) Attributes() map[string]string {
	return map[string]string{
		"email": "email address",
	}
}

// ResetPasswordRequest represents a password reset request
type ResetPasswordRequest struct {
	*validation.BaseFormRequest
	Token                string `json:"token"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// NewResetPasswordRequest creates a new ResetPasswordRequest instance
func NewResetPasswordRequest() *ResetPasswordRequest {
	return &ResetPasswordRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *ResetPasswordRequest) Rules() map[string]string {
	return map[string]string{
		"token":                 "required|string",
		"email":                 "required|email",
		"password":              "required|string|min:8|max:255",
		"password_confirmation": "required|string|same:password",
	}
}

// Messages returns custom validation messages
func (r *ResetPasswordRequest) Messages() map[string]string {
	return map[string]string{
		"token.required":                 "The :attribute field is required.",
		"email.required":                 "The :attribute field is required.",
		"email.email":                    "The :attribute must be a valid email address.",
		"password.required":              "The :attribute field is required.",
		"password.min":                   "The :attribute must be at least :min characters.",
		"password.max":                   "The :attribute may not be greater than :max characters.",
		"password_confirmation.required": "The :attribute field is required.",
		"password_confirmation.same":     "The :attribute and password must match.",
	}
}

// Attributes returns custom attribute names
func (r *ResetPasswordRequest) Attributes() map[string]string {
	return map[string]string{
		"token":                 "reset token",
		"email":                 "email address",
		"password":              "password",
		"password_confirmation": "password confirmation",
	}
}

// ChangePasswordRequest represents a password change request
type ChangePasswordRequest struct {
	*validation.BaseFormRequest
	CurrentPassword         string `json:"current_password"`
	NewPassword             string `json:"new_password"`
	NewPasswordConfirmation string `json:"new_password_confirmation"`
}

// NewChangePasswordRequest creates a new ChangePasswordRequest instance
func NewChangePasswordRequest() *ChangePasswordRequest {
	return &ChangePasswordRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *ChangePasswordRequest) Rules() map[string]string {
	return map[string]string{
		"current_password":          "required|string",
		"new_password":              "required|string|min:8|max:255",
		"new_password_confirmation": "required|string|same:new_password",
	}
}

// Messages returns custom validation messages
func (r *ChangePasswordRequest) Messages() map[string]string {
	return map[string]string{
		"current_password.required":          "The :attribute field is required.",
		"new_password.required":              "The :attribute field is required.",
		"new_password.min":                   "The :attribute must be at least :min characters.",
		"new_password.max":                   "The :attribute may not be greater than :max characters.",
		"new_password_confirmation.required": "The :attribute field is required.",
		"new_password_confirmation.same":     "The :attribute and new password must match.",
	}
}

// Attributes returns custom attribute names
func (r *ChangePasswordRequest) Attributes() map[string]string {
	return map[string]string{
		"current_password":          "current password",
		"new_password":              "new password",
		"new_password_confirmation": "new password confirmation",
	}
}

// VerifyEmailRequest represents an email verification request
type VerifyEmailRequest struct {
	*validation.BaseFormRequest
	Token string `json:"token"`
	Email string `json:"email"`
}

// NewVerifyEmailRequest creates a new VerifyEmailRequest instance
func NewVerifyEmailRequest() *VerifyEmailRequest {
	return &VerifyEmailRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *VerifyEmailRequest) Rules() map[string]string {
	return map[string]string{
		"token": "required|string",
		"email": "required|email",
	}
}

// Messages returns custom validation messages
func (r *VerifyEmailRequest) Messages() map[string]string {
	return map[string]string{
		"token.required": "The :attribute field is required.",
		"email.required": "The :attribute field is required.",
		"email.email":    "The :attribute must be a valid email address.",
	}
}

// Attributes returns custom attribute names
func (r *VerifyEmailRequest) Attributes() map[string]string {
	return map[string]string{
		"token": "verification token",
		"email": "email address",
	}
}

// ResendVerificationRequest represents a resend email verification request
type ResendVerificationRequest struct {
	*validation.BaseFormRequest
	Email string `json:"email"`
}

// NewResendVerificationRequest creates a new ResendVerificationRequest instance
func NewResendVerificationRequest() *ResendVerificationRequest {
	return &ResendVerificationRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *ResendVerificationRequest) Rules() map[string]string {
	return map[string]string{
		"email": "required|email",
	}
}

// Messages returns custom validation messages
func (r *ResendVerificationRequest) Messages() map[string]string {
	return map[string]string{
		"email.required": "The :attribute field is required.",
		"email.email":    "The :attribute must be a valid email address.",
	}
}

// Attributes returns custom attribute names
func (r *ResendVerificationRequest) Attributes() map[string]string {
	return map[string]string{
		"email": "email address",
	}
}

// UpdateProfileRequest represents a profile update request
type UpdateProfileRequest struct {
	*validation.BaseFormRequest
	Name   *string `json:"name,omitempty"`
	Email  *string `json:"email,omitempty"`
	Avatar *string `json:"avatar,omitempty"`
}

// NewUpdateProfileRequest creates a new UpdateProfileRequest instance
func NewUpdateProfileRequest() *UpdateProfileRequest {
	return &UpdateProfileRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Authorize determines if the user is authorized to make this request
func (r *UpdateProfileRequest) Authorize(ctx *gin.Context) bool {
	// User must be authenticated to update their profile
	if !validation.IsAuthenticated(ctx) {
		return false
	}

	// Users can only update their own profile
	userID, exists := validation.GetUserID(ctx)
	if !exists {
		return false
	}

	// Check if the user is updating their own profile
	// This assumes the user ID is available in the route parameters
	profileUserID := ctx.Param("user_id")
	if profileUserID != "" && profileUserID != userID {
		// Check if user has admin role to update other profiles
		return validation.HasRole(ctx, "admin")
	}

	return true
}

// Rules returns the validation rules
func (r *UpdateProfileRequest) Rules() map[string]string {
	return map[string]string{
		"name":   "sometimes|string|min:2|max:100",
		"email":  "sometimes|email|unique:users,email",
		"avatar": "sometimes|string|url",
	}
}

// RulesArray returns the validation rules as arrays (for complex rules)
func (r *UpdateProfileRequest) RulesArray() map[string][]string {
	return map[string][]string{
		"name":   {"sometimes", "string", "min:2", "max:100"},
		"email":  {"sometimes", "email", "unique:users,email"},
		"avatar": {"sometimes", "string", "url"},
	}
}

// Messages returns custom validation messages
func (r *UpdateProfileRequest) Messages() map[string]string {
	return map[string]string{
		"name.min":     "The :attribute must be at least :min characters.",
		"name.max":     "The :attribute may not be greater than :max characters.",
		"email.email":  "The :attribute must be a valid email address.",
		"email.unique": "The :attribute has already been taken.",
		"avatar.url":   "The :attribute must be a valid URL.",
	}
}

// Attributes returns custom attribute names
func (r *UpdateProfileRequest) Attributes() map[string]string {
	return map[string]string{
		"name":   "name",
		"email":  "email address",
		"avatar": "avatar URL",
	}
}

// PrepareForValidation allows you to prepare the data before validation
func (r *UpdateProfileRequest) PrepareForValidation(ctx *gin.Context) error {
	// Trim whitespace from name if provided
	if r.Name != nil {
		trimmed := strings.TrimSpace(*r.Name)
		r.Name = &trimmed
	}

	// Normalize email to lowercase if provided
	if r.Email != nil {
		normalized := strings.ToLower(strings.TrimSpace(*r.Email))
		r.Email = &normalized
	}

	return nil
}

// After allows you to perform additional validation after the main validation
func (r *UpdateProfileRequest) After(ctx *gin.Context, validator *validation.Validator) error {
	// Check if email is being changed and requires verification
	if r.Email != nil {
		// Add custom validation logic here
		// For example, check if email change requires verification
	}

	return nil
}

// RefreshTokenRequest represents a token refresh request
type RefreshTokenRequest struct {
	*validation.BaseFormRequest
	RefreshToken string `json:"refresh_token"`
}

// NewRefreshTokenRequest creates a new RefreshTokenRequest instance
func NewRefreshTokenRequest() *RefreshTokenRequest {
	return &RefreshTokenRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *RefreshTokenRequest) Rules() map[string]string {
	return map[string]string{
		"refresh_token": "required|string",
	}
}

// Messages returns custom validation messages
func (r *RefreshTokenRequest) Messages() map[string]string {
	return map[string]string{
		"refresh_token.required": "The :attribute field is required.",
	}
}

// Attributes returns custom attribute names
func (r *RefreshTokenRequest) Attributes() map[string]string {
	return map[string]string{
		"refresh_token": "refresh token",
	}
}

// LogoutRequest represents a logout request
type LogoutRequest struct {
	*validation.BaseFormRequest
	RevokeAllTokens bool `json:"revoke_all_tokens,omitempty"`
}

// NewLogoutRequest creates a new LogoutRequest instance
func NewLogoutRequest() *LogoutRequest {
	return &LogoutRequest{
		BaseFormRequest: validation.NewBaseFormRequest(),
	}
}

// Rules returns the validation rules
func (r *LogoutRequest) Rules() map[string]string {
	return map[string]string{
		"revoke_all_tokens": "sometimes|boolean",
	}
}

// Messages returns custom validation messages
func (r *LogoutRequest) Messages() map[string]string {
	return map[string]string{
		"revoke_all_tokens.boolean": "The :attribute field must be true or false.",
	}
}

// Attributes returns custom attribute names
func (r *LogoutRequest) Attributes() map[string]string {
	return map[string]string{
		"revoke_all_tokens": "revoke all tokens",
	}
}

// Authorize checks if the user is authorized for logout
func (r *LogoutRequest) Authorize(ctx *gin.Context) bool {
	// User must be authenticated to logout
	_, exists := ctx.Get("user_id")
	return exists
}
