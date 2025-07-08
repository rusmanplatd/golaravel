package models

import (
	"strings"
	"time"
)

// OAuthClient represents an OAuth2 client
type OAuthClient struct {
	BaseModel
	UserID               *string `json:"user_id,omitempty" gorm:"type:char(26);index"`
	Name                 string  `json:"name" gorm:"not null"`
	Secret               *string `json:"secret,omitempty" gorm:"size:100"`
	Provider             *string `json:"provider,omitempty"`
	RedirectURI          *string `json:"redirect_uri,omitempty" gorm:"type:text"`
	PersonalAccessClient bool    `json:"personal_access_client" gorm:"default:false"`
	PasswordClient       bool    `json:"password_client" gorm:"default:false"`
	Revoked              bool    `json:"revoked" gorm:"default:false"`

	// Relationships
	User         *User              `json:"user,omitempty" gorm:"foreignKey:UserID"`
	AccessTokens []OAuthAccessToken `json:"access_tokens,omitempty" gorm:"foreignKey:ClientID"`
}

// TableName returns the table name for the OAuthClient model
func (OAuthClient) TableName() string {
	return "oauth_clients"
}

// IsRevoked checks if the client is revoked
func (c *OAuthClient) IsRevoked() bool {
	return c.Revoked
}

// IsPersonalAccessClient checks if this is a personal access client
func (c *OAuthClient) IsPersonalAccessClient() bool {
	return c.PersonalAccessClient
}

// IsPasswordClient checks if this is a password client
func (c *OAuthClient) IsPasswordClient() bool {
	return c.PasswordClient
}

// OAuthAccessToken represents an OAuth2 access token
type OAuthAccessToken struct {
	BaseModel
	UserID    *string    `json:"user_id,omitempty" gorm:"type:char(26);index"`
	ClientID  string     `json:"client_id" gorm:"type:char(26);index;not null"`
	Name      *string    `json:"name,omitempty"`
	Scopes    *string    `json:"scopes,omitempty" gorm:"type:text"`
	Revoked   bool       `json:"revoked" gorm:"default:false"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" gorm:"index"`

	// Relationships
	User          *User               `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Client        *OAuthClient        `json:"client,omitempty" gorm:"foreignKey:ClientID"`
	RefreshTokens []OAuthRefreshToken `json:"refresh_tokens,omitempty" gorm:"foreignKey:AccessTokenID"`
}

// TableName returns the table name for the OAuthAccessToken model
func (OAuthAccessToken) TableName() string {
	return "oauth_access_tokens"
}

// IsExpired checks if the access token is expired
func (t *OAuthAccessToken) IsExpired() bool {
	if t.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*t.ExpiresAt)
}

// IsValid checks if the access token is valid (not revoked and not expired)
func (t *OAuthAccessToken) IsValid() bool {
	return !t.Revoked && !t.IsExpired()
}

// GetScopes returns the scopes as a slice
func (t *OAuthAccessToken) GetScopes() []string {
	if t.Scopes == nil || *t.Scopes == "" {
		return []string{}
	}
	return splitScopes(*t.Scopes)
}

// HasScope checks if the token has a specific scope
func (t *OAuthAccessToken) HasScope(scope string) bool {
	scopes := t.GetScopes()
	for _, s := range scopes {
		if s == scope || s == "*" {
			return true
		}
	}
	return false
}

// OAuthRefreshToken represents an OAuth2 refresh token
type OAuthRefreshToken struct {
	BaseModel
	AccessTokenID string     `json:"access_token_id" gorm:"type:char(26);index;not null"`
	Revoked       bool       `json:"revoked" gorm:"default:false"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty" gorm:"index"`

	// Relationships
	AccessToken *OAuthAccessToken `json:"access_token,omitempty" gorm:"foreignKey:AccessTokenID"`
}

// TableName returns the table name for the OAuthRefreshToken model
func (OAuthRefreshToken) TableName() string {
	return "oauth_refresh_tokens"
}

// IsExpired checks if the refresh token is expired
func (t *OAuthRefreshToken) IsExpired() bool {
	if t.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*t.ExpiresAt)
}

// IsValid checks if the refresh token is valid (not revoked and not expired)
func (t *OAuthRefreshToken) IsValid() bool {
	return !t.Revoked && !t.IsExpired()
}

// OAuthAuthCode represents an OAuth2 authorization code
type OAuthAuthCode struct {
	BaseModel
	UserID    string     `json:"user_id" gorm:"type:char(26);index;not null"`
	ClientID  string     `json:"client_id" gorm:"type:char(26);index;not null"`
	Scopes    *string    `json:"scopes,omitempty" gorm:"type:text"`
	Revoked   bool       `json:"revoked" gorm:"default:false"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" gorm:"index"`

	// PKCE support
	CodeChallenge       *string `json:"code_challenge,omitempty" gorm:"size:128"`
	CodeChallengeMethod *string `json:"code_challenge_method,omitempty" gorm:"size:10"`

	// Relationships
	User   *User        `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Client *OAuthClient `json:"client,omitempty" gorm:"foreignKey:ClientID"`
}

// TableName returns the table name for the OAuthAuthCode model
func (OAuthAuthCode) TableName() string {
	return "oauth_auth_codes"
}

// IsExpired checks if the authorization code is expired
func (c *OAuthAuthCode) IsExpired() bool {
	if c.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*c.ExpiresAt)
}

// IsValid checks if the authorization code is valid (not revoked and not expired)
func (c *OAuthAuthCode) IsValid() bool {
	return !c.Revoked && !c.IsExpired()
}

// GetScopes returns the scopes as a slice
func (c *OAuthAuthCode) GetScopes() []string {
	if c.Scopes == nil || *c.Scopes == "" {
		return []string{}
	}
	return splitScopes(*c.Scopes)
}

// HasPKCE checks if the authorization code uses PKCE
func (c *OAuthAuthCode) HasPKCE() bool {
	return c.CodeChallenge != nil && *c.CodeChallenge != ""
}

// GetCodeChallenge returns the code challenge
func (c *OAuthAuthCode) GetCodeChallenge() string {
	if c.CodeChallenge == nil {
		return ""
	}
	return *c.CodeChallenge
}

// GetCodeChallengeMethod returns the code challenge method (defaults to "plain")
func (c *OAuthAuthCode) GetCodeChallengeMethod() string {
	if c.CodeChallengeMethod == nil {
		return "plain"
	}
	return *c.CodeChallengeMethod
}

// OAuthPersonalAccessClient represents a personal access client
type OAuthPersonalAccessClient struct {
	BaseModel
	ClientID string `json:"client_id" gorm:"type:char(26);unique;not null"`

	// Relationships
	Client *OAuthClient `json:"client,omitempty" gorm:"foreignKey:ClientID"`
}

// TableName returns the table name for the OAuthPersonalAccessClient model
func (OAuthPersonalAccessClient) TableName() string {
	return "oauth_personal_access_clients"
}

// OAuthScope represents an OAuth2 scope
type OAuthScope struct {
	BaseModel
	Name        string `json:"name" gorm:"unique;not null"`
	Description string `json:"description"`
	IsDefault   bool   `json:"is_default" gorm:"default:false"`
}

// TableName returns the table name for the OAuthScope model
func (OAuthScope) TableName() string {
	return "oauth_scopes"
}

// Helper functions

// splitScopes splits a space-separated string of scopes into a slice
func splitScopes(scopes string) []string {
	if scopes == "" {
		return []string{}
	}

	var result []string
	for _, scope := range strings.Fields(scopes) {
		scope = strings.TrimSpace(scope)
		if scope != "" {
			result = append(result, scope)
		}
	}
	return result
}

// joinScopes joins a slice of scopes into a space-separated string
func joinScopes(scopes []string) string {
	if len(scopes) == 0 {
		return ""
	}
	return strings.Join(scopes, " ")
}

// Default OAuth scopes
var DefaultOAuthScopes = []string{
	"read",
	"write",
	"admin",
}

// Passport-like constants
const (
	// Token types
	TokenTypeAccessToken  = "access_token"
	TokenTypeRefreshToken = "refresh_token"
	TokenTypeAuthCode     = "authorization_code"

	// Grant types
	GrantTypeAuthorizationCode = "authorization_code"
	GrantTypeRefreshToken      = "refresh_token"
	GrantTypeClientCredentials = "client_credentials"
	GrantTypePassword          = "password"
	GrantTypePersonalAccess    = "personal_access"

	// Default expiration times
	DefaultAccessTokenExpiration  = 24 * time.Hour      // 24 hours
	DefaultRefreshTokenExpiration = 30 * 24 * time.Hour // 30 days
	DefaultAuthCodeExpiration     = 10 * time.Minute    // 10 minutes

	// Scopes
	ScopeAll   = "*"
	ScopeRead  = "read"
	ScopeWrite = "write"
	ScopeAdmin = "admin"
)
