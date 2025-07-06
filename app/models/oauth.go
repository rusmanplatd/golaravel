package models

import (
	"time"
)

// OAuthClient represents an OAuth2 client
type OAuthClient struct {
	BaseModel
	Name        string `json:"name" gorm:"not null"`
	Secret      string `json:"secret" gorm:"not null"`
	RedirectURI string `json:"redirect_uri"`
	Scopes      string `json:"scopes"`
	IsRevoked   bool   `json:"is_revoked" gorm:"default:false"`
	IsPersonal  bool   `json:"is_personal" gorm:"default:false"`
	IsPassword  bool   `json:"is_password" gorm:"default:false"`
	UserID      string `json:"user_id" gorm:"type:char(26);index"`

	// Relationships
	User         User               `json:"user,omitempty" gorm:"foreignKey:UserID"`
	AccessTokens []OAuthAccessToken `json:"access_tokens,omitempty" gorm:"foreignKey:ClientID"`
}

// TableName returns the table name for the OAuthClient model
func (OAuthClient) TableName() string {
	return "oauth_clients"
}

// OAuthAccessToken represents an OAuth2 access token
type OAuthAccessToken struct {
	BaseModel
	UserID    string    `json:"user_id" gorm:"type:char(26);index"`
	ClientID  string    `json:"client_id" gorm:"type:char(26);index"`
	Name      string    `json:"name"`
	Scopes    string    `json:"scopes"`
	IsRevoked bool      `json:"is_revoked" gorm:"default:false"`
	ExpiresAt time.Time `json:"expires_at" gorm:"index"`

	// Relationships
	User          User                `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Client        OAuthClient         `json:"client,omitempty" gorm:"foreignKey:ClientID"`
	RefreshTokens []OAuthRefreshToken `json:"refresh_tokens,omitempty" gorm:"foreignKey:AccessTokenID"`
}

// TableName returns the table name for the OAuthAccessToken model
func (OAuthAccessToken) TableName() string {
	return "oauth_access_tokens"
}

// IsExpired checks if the access token is expired
func (t *OAuthAccessToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

// IsValid checks if the access token is valid (not revoked and not expired)
func (t *OAuthAccessToken) IsValid() bool {
	return !t.IsRevoked && !t.IsExpired()
}

// OAuthRefreshToken represents an OAuth2 refresh token
type OAuthRefreshToken struct {
	BaseModel
	AccessTokenID string    `json:"access_token_id" gorm:"type:char(26);index"`
	IsRevoked     bool      `json:"is_revoked" gorm:"default:false"`
	ExpiresAt     time.Time `json:"expires_at" gorm:"index"`

	// Relationships
	AccessToken OAuthAccessToken `json:"access_token,omitempty" gorm:"foreignKey:AccessTokenID"`
}

// TableName returns the table name for the OAuthRefreshToken model
func (OAuthRefreshToken) TableName() string {
	return "oauth_refresh_tokens"
}

// IsExpired checks if the refresh token is expired
func (t *OAuthRefreshToken) IsExpired() bool {
	return time.Now().After(t.ExpiresAt)
}

// IsValid checks if the refresh token is valid (not revoked and not expired)
func (t *OAuthRefreshToken) IsValid() bool {
	return !t.IsRevoked && !t.IsExpired()
}

// OAuthAuthorizationCode represents an OAuth2 authorization code
type OAuthAuthorizationCode struct {
	BaseModel
	UserID          string    `json:"user_id" gorm:"type:char(26);index"`
	ClientID        string    `json:"client_id" gorm:"type:char(26);index"`
	Scopes          string    `json:"scopes"`
	IsRevoked       bool      `json:"is_revoked" gorm:"default:false"`
	ExpiresAt       time.Time `json:"expires_at" gorm:"index"`
	Challenge       string    `json:"challenge"`
	ChallengeMethod string    `json:"challenge_method"`

	// Relationships
	User   User        `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Client OAuthClient `json:"client,omitempty" gorm:"foreignKey:ClientID"`
}

// TableName returns the table name for the OAuthAuthorizationCode model
func (OAuthAuthorizationCode) TableName() string {
	return "oauth_authorization_codes"
}

// IsExpired checks if the authorization code is expired
func (c *OAuthAuthorizationCode) IsExpired() bool {
	return time.Now().After(c.ExpiresAt)
}

// IsValid checks if the authorization code is valid (not revoked and not expired)
func (c *OAuthAuthorizationCode) IsValid() bool {
	return !c.IsRevoked && !c.IsExpired()
}

// OAuthPersonalAccessClient represents a personal access client
type OAuthPersonalAccessClient struct {
	BaseModel
	ClientID string `json:"client_id" gorm:"type:char(26);unique;not null"`

	// Relationships
	Client OAuthClient `json:"client,omitempty" gorm:"foreignKey:ClientID"`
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
