package requests

import "time"

// MultiTenantRegisterRequest represents a user registration request with tenant context
type MultiTenantRegisterRequest struct {
	// User fields
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`

	// Tenant fields (optional - if provided, creates a new tenant)
	TenantName        string     `json:"tenant_name,omitempty" validate:"omitempty,min=2,max=255"`
	TenantSlug        string     `json:"tenant_slug,omitempty" validate:"omitempty,min=2,max=255,alphanum"`
	TenantDomain      string     `json:"tenant_domain,omitempty" validate:"omitempty,fqdn"`
	TenantDescription string     `json:"tenant_description,omitempty" validate:"omitempty,max=1000"`
	TenantLogo        string     `json:"tenant_logo,omitempty" validate:"omitempty,url"`
	TenantExpiresAt   *time.Time `json:"tenant_expires_at,omitempty"`

	// Existing tenant ID (if joining an existing tenant)
	TenantID string `json:"tenant_id,omitempty" validate:"omitempty"`

	// Invitation token (if registering via invitation)
	InvitationToken string `json:"invitation_token,omitempty"`
}

// MultiTenantLoginRequest represents a login request with optional tenant context
type MultiTenantLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`

	// Optional tenant context
	TenantID   string `json:"tenant_id,omitempty"`
	TenantSlug string `json:"tenant_slug,omitempty"`

	// Remember me option
	RememberMe bool `json:"remember_me,omitempty"`
}

// TenantInvitationRequest represents a request to invite a user to a tenant
type TenantInvitationRequest struct {
	Email     string     `json:"email" validate:"required,email"`
	Role      string     `json:"role" validate:"required,oneof=owner admin member viewer"`
	Message   string     `json:"message,omitempty" validate:"omitempty,max=500"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

// AcceptInvitationRequest represents a request to accept a tenant invitation
type AcceptInvitationRequest struct {
	Token    string `json:"token" validate:"required"`
	Name     string `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Password string `json:"password,omitempty" validate:"omitempty,min=8"`
}
