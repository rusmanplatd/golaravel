package services

import (
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"github.com/rusman-plat-d/golaravel/app/repositories"
)

// User-related response types
type UserResponse struct {
	ID              string               `json:"id"`
	Name            string               `json:"name"`
	Email           string               `json:"email"`
	EmailVerifiedAt *time.Time           `json:"email_verified_at"`
	Avatar          string               `json:"avatar,omitempty"`
	IsActive        bool                 `json:"is_active"`
	LastLoginAt     *time.Time           `json:"last_login_at"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
	Roles           []RoleResponse       `json:"roles,omitempty"`
	Permissions     []PermissionResponse `json:"permissions,omitempty"`
}

type PaginatedUserResponse struct {
	Data       []UserResponse                 `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// Role-related response types
type RoleResponse struct {
	ID          string               `json:"id"`
	Name        string               `json:"name"`
	GuardName   string               `json:"guard_name"`
	Description string               `json:"description,omitempty"`
	Permissions []PermissionResponse `json:"permissions,omitempty"`
	CreatedAt   time.Time            `json:"created_at"`
	UpdatedAt   time.Time            `json:"updated_at"`
}

type PaginatedRoleResponse struct {
	Data       []RoleResponse                 `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// Permission-related response types
type PermissionResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	GuardName   string    `json:"guard_name"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type PaginatedPermissionResponse struct {
	Data       []PermissionResponse           `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// Tenant-related response types
type TenantResponse struct {
	ID          string                 `json:"id"`
	Name        string                 `json:"name"`
	Slug        string                 `json:"slug"`
	Domain      string                 `json:"domain,omitempty"`
	Description string                 `json:"description,omitempty"`
	IsActive    bool                   `json:"is_active"`
	Settings    map[string]interface{} `json:"settings,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

type PaginatedTenantResponse struct {
	Data       []TenantResponse               `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// Auth-related response types
type RegisterResponse struct {
	Message string         `json:"message"`
	User    UserResponse   `json:"user"`
	Token   *TokenResponse `json:"token,omitempty"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

// Notification-related response types
type NotificationResponse struct {
	ID        string                 `json:"id"`
	Title     string                 `json:"title"`
	Message   string                 `json:"message"`
	Type      string                 `json:"type"`
	Data      map[string]interface{} `json:"data,omitempty"`
	ReadAt    *time.Time             `json:"read_at"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type PaginatedNotificationResponse struct {
	Data       []NotificationResponse         `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// Activity Log response types
type ActivityLogResponse struct {
	ID          string                 `json:"id"`
	LogName     string                 `json:"log_name"`
	Description string                 `json:"description"`
	SubjectType string                 `json:"subject_type"`
	SubjectID   string                 `json:"subject_id"`
	CauserType  string                 `json:"causer_type"`
	CauserID    string                 `json:"causer_id"`
	Properties  map[string]interface{} `json:"properties,omitempty"`
	Event       string                 `json:"event"`
	BatchID     *string                `json:"batch_id,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
}

type PaginatedActivityLogResponse struct {
	Data       []ActivityLogResponse          `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// File/Storage response types
type FileResponse struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Path      string                 `json:"path"`
	Size      int64                  `json:"size"`
	MimeType  string                 `json:"mime_type"`
	Extension string                 `json:"extension"`
	IsPublic  bool                   `json:"is_public"`
	URL       string                 `json:"url,omitempty"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

type PaginatedFileResponse struct {
	Data       []FileResponse                 `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// OAuth response types
type OAuthTokenResponse struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token,omitempty"`
	Scope        string `json:"scope,omitempty"`
}

type OAuthClientResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Secret      string    `json:"secret,omitempty"`
	RedirectURI string    `json:"redirect_uri,omitempty"`
	Scopes      string    `json:"scopes,omitempty"`
	IsPersonal  bool      `json:"is_personal"`
	IsPassword  bool      `json:"is_password"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Settings response types
type SettingResponse struct {
	ID          string      `json:"id"`
	Key         string      `json:"key"`
	Value       interface{} `json:"value"`
	Type        string      `json:"type"`
	Category    string      `json:"category"`
	Description string      `json:"description,omitempty"`
	IsPublic    bool        `json:"is_public"`
	CreatedAt   time.Time   `json:"created_at"`
	UpdatedAt   time.Time   `json:"updated_at"`
}

type PaginatedSettingResponse struct {
	Data       []SettingResponse              `json:"data"`
	Pagination *repositories.PaginationResult `json:"pagination"`
}

// Dashboard response types
type DashboardResponse struct {
	Stats       map[string]interface{} `json:"stats"`
	Charts      map[string]interface{} `json:"charts"`
	RecentItems map[string]interface{} `json:"recent_items"`
	Alerts      []interface{}          `json:"alerts"`
}

// Generic response types
type MessageResponse struct {
	Message string `json:"message"`
}

type StatusResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

type ErrorResponse struct {
	Error   bool   `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
	Details string `json:"details,omitempty"`
}

type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
	Message string      `json:"message,omitempty"`
}

// Conversion helper functions
func ToUserResponse(user *models.User) UserResponse {
	response := UserResponse{
		ID:              user.ID,
		Name:            user.Name,
		Email:           user.Email,
		EmailVerifiedAt: user.EmailVerifiedAt,
		Avatar:          user.Avatar,
		IsActive:        user.IsActive,
		LastLoginAt:     user.LastLoginAt,
		CreatedAt:       user.CreatedAt,
		UpdatedAt:       user.UpdatedAt,
	}

	// Convert roles if present
	if len(user.Roles) > 0 {
		response.Roles = make([]RoleResponse, len(user.Roles))
		for i, role := range user.Roles {
			response.Roles[i] = ToRoleResponse(&role)
		}
	}

	return response
}

func ToRoleResponse(role *models.Role) RoleResponse {
	response := RoleResponse{
		ID:        role.ID,
		Name:      role.Name,
		GuardName: role.GuardName,
		CreatedAt: role.CreatedAt,
		UpdatedAt: role.UpdatedAt,
	}

	// Convert permissions if present
	if len(role.Permissions) > 0 {
		response.Permissions = make([]PermissionResponse, len(role.Permissions))
		for i, perm := range role.Permissions {
			response.Permissions[i] = ToPermissionResponse(&perm)
		}
	}

	return response
}

func ToPermissionResponse(permission *models.Permission) PermissionResponse {
	return PermissionResponse{
		ID:        permission.ID,
		Name:      permission.Name,
		GuardName: permission.GuardName,
		CreatedAt: permission.CreatedAt,
		UpdatedAt: permission.UpdatedAt,
	}
}

func ToTenantResponse(tenant *models.Tenant) TenantResponse {
	return TenantResponse{
		ID:          tenant.ID,
		Name:        tenant.Name,
		Slug:        tenant.Slug,
		Domain:      tenant.Domain,
		Description: tenant.Description,
		IsActive:    tenant.IsActive,
		CreatedAt:   tenant.CreatedAt,
		UpdatedAt:   tenant.UpdatedAt,
	}
}
