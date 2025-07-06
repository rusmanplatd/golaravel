package facades

import (
	"github.com/rusman-plat-d/golaravel/app/requests"
	"github.com/rusman-plat-d/golaravel/app/responses"
	"github.com/rusman-plat-d/golaravel/app/services"
	"github.com/rusman-plat-d/golaravel/internal/facades"
)

// AuthFacade provides static access to authentication services
type AuthFacade struct {
	*facades.FacadeRoot
}

// NewAuthFacade creates a new Auth facade
func NewAuthFacade() *AuthFacade {
	return &AuthFacade{
		FacadeRoot: facades.NewFacadeRoot("auth.service"),
	}
}

// GetFacadeAccessor returns the service container binding key
func (f *AuthFacade) GetFacadeAccessor() string {
	return "auth.service"
}

// Global Auth facade instance
var Auth = NewAuthFacade()

// Register creates a new user account
func Register(req *requests.RegisterRequest) (*responses.RegisterResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.Register(req)
}

// Login authenticates a user with email and password
func Login(req *requests.LoginRequest) (*responses.LoginResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.Login(req)
}

// Logout invalidates the user's access token
func Logout(userID, tokenID string, req *requests.LogoutRequest) (*responses.LogoutResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.Logout(userID, tokenID, req)
}

// RefreshToken refreshes an access token using a refresh token
func RefreshToken(req *requests.RefreshTokenRequest) (*responses.RefreshTokenResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.RefreshToken(req)
}

// ForgotPassword initiates a password reset process
func ForgotPassword(req *requests.ForgotPasswordRequest) (*responses.ForgotPasswordResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.ForgotPassword(req)
}

// ResetPassword resets a user's password using a reset token
func ResetPassword(req *requests.ResetPasswordRequest) (*responses.ResetPasswordResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.ResetPassword(req)
}

// VerifyEmail verifies a user's email address using a verification token
func VerifyEmail(req *requests.VerifyEmailRequest) (*responses.VerifyEmailResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.VerifyEmail(req)
}

// ResendVerification resends the email verification
func ResendVerification(req *requests.ResendVerificationRequest) (*responses.ResendVerificationResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.ResendVerification(req)
}

// ChangePassword changes a user's password
func ChangePassword(userID string, req *requests.ChangePasswordRequest) (*responses.ChangePasswordResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.ChangePassword(userID, req)
}

// RevokeAllTokens revokes all tokens for a user
func RevokeAllTokens(userID string) error {
	instance, err := Auth.GetInstance()
	if err != nil {
		return err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.RevokeAllTokens(userID)
}

// GetProfile retrieves a user's profile
func GetProfile(userID string) (*responses.ProfileResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.GetProfile(userID)
}

// UpdateProfile updates a user's profile
func UpdateProfile(userID string, req *requests.UpdateProfileRequest) (*responses.UpdateProfileResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.UpdateProfile(userID, req)
}

// MultiTenantRegister creates a new user account in a multi-tenant context
func MultiTenantRegister(req *requests.MultiTenantRegisterRequest) (*responses.RegisterResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.MultiTenantRegister(req)
}

// MultiTenantLogin authenticates a user in a multi-tenant context
func MultiTenantLogin(req *requests.MultiTenantLoginRequest) (*responses.LoginResponse, error) {
	instance, err := Auth.GetInstance()
	if err != nil {
		return nil, err
	}

	authService := instance.(services.AuthServiceInterface)
	return authService.MultiTenantLogin(req)
}
