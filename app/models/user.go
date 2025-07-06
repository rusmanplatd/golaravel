package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/internal/database"
)

// User represents a user in the system
type User struct {
	BaseModel
	Name            string     `json:"name" gorm:"not null" validate:"required,min=2,max=100"`
	Email           string     `json:"email" gorm:"unique;not null" validate:"required,email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at,omitempty"`
	Password        string     `json:"-" gorm:"not null" validate:"required,min=8"`
	RememberToken   string     `json:"-" gorm:"type:varchar(100)"`
	Avatar          string     `json:"avatar,omitempty"`
	IsActive        bool       `json:"is_active" gorm:"default:true"`
	LastLoginAt     *time.Time `json:"last_login_at,omitempty"`

	// Relationships
	Roles   []Role   `json:"roles,omitempty" gorm:"many2many:user_roles;"`
	Tenants []Tenant `json:"tenants,omitempty" gorm:"many2many:user_tenants;"`
}

// TableName returns the table name for the User model
func (User) TableName() string {
	return "users"
}

// InitializeRelationships sets up the model relationships
func (u *User) InitializeRelationships() {
	if u.GetRelationshipManager() == nil {
		return
	}

	rm := u.GetRelationshipManager()

	// Define many-to-many relationships with pivot timestamps
	rm.BelongsToMany("roles", &Role{}, "user_roles", "user_id", "role_id").
		WithTimestamps()

	rm.BelongsToMany("tenants", &Tenant{}, "user_tenants", "user_id", "tenant_id").
		WithTimestamps()

	// Define has-many relationships
	rm.HasMany("access_tokens", &OAuthAccessToken{}, "user_id")
	rm.HasMany("activity_logs", &ActivityLog{}, "causer_id")

	// Define morph relationships for activity logs
	rm.MorphMany("activities", &ActivityLog{}, "subject_type", "subject_id")

	// Define has-many relationship with constraints
	rm.HasMany("active_tokens", &OAuthAccessToken{}, "user_id").
		Where(func(qb *database.QueryBuilder) *database.QueryBuilder {
			return qb.Where("is_revoked", "=", false).
				Where("expires_at", ">", "NOW()")
		})
}

// InitializeScopes sets up the model scopes
func (u *User) InitializeScopes() {
	if u.GetScopeManager() == nil {
		return
	}

	sm := u.GetScopeManager()

	// Add local scopes
	sm.AddLocalScope("active", database.ActiveScope)
	sm.AddLocalScope("inactive", database.InactiveScope)
	sm.AddLocalScope("verified", database.VerifiedScope)
	sm.AddLocalScope("unverified", database.UnverifiedScope)

	// Add custom scopes
	sm.AddLocalScope("recent", database.RecentScope(30))
	sm.AddLocalScope("byEmail", func(query *database.QueryBuilder) *database.QueryBuilder {
		return query.OrderBy("email")
	})
	sm.AddLocalScope("withRoles", func(query *database.QueryBuilder) *database.QueryBuilder {
		return query.With("roles")
	})
	sm.AddLocalScope("withTenants", func(query *database.QueryBuilder) *database.QueryBuilder {
		return query.With("tenants")
	})
}

// NewUserQuery creates a new query builder for users with common scopes
func NewUserQuery(db *gorm.DB) *database.QueryBuilder {
	user := &User{}
	user.InitializeEloquent(db)
	user.InitializeRelationships()
	user.InitializeScopes()

	return user.NewQuery()
}

// ActiveUsers scope for active users
func ActiveUsers(query *database.QueryBuilder) *database.QueryBuilder {
	return query.Where("is_active", true)
}

// VerifiedUsers scope for verified users
func VerifiedUsers(query *database.QueryBuilder) *database.QueryBuilder {
	return query.WhereNotNull("email_verified_at")
}

// RecentUsers scope for recently created users
func RecentUsers(days int) func(*database.QueryBuilder) *database.QueryBuilder {
	return func(query *database.QueryBuilder) *database.QueryBuilder {
		return query.Where("created_at", ">=", time.Now().AddDate(0, 0, -days))
	}
}

// WithRoles scope to include roles
func WithRoles(query *database.QueryBuilder) *database.QueryBuilder {
	return query.With("roles")
}

// WithTenants scope to include tenants
func WithTenants(query *database.QueryBuilder) *database.QueryBuilder {
	return query.With("tenants")
}

// SearchByName scope for searching by name
func SearchByName(term string) func(*database.QueryBuilder) *database.QueryBuilder {
	return func(query *database.QueryBuilder) *database.QueryBuilder {
		return query.WhereLike("name", "%"+term+"%")
	}
}

// SearchByEmail scope for searching by email
func SearchByEmail(term string) func(*database.QueryBuilder) *database.QueryBuilder {
	return func(query *database.QueryBuilder) *database.QueryBuilder {
		return query.WhereLike("email", "%"+term+"%")
	}
}

// BeforeCreate hook to hash password before creating user
func (u *User) BeforeCreate(tx *gorm.DB) error {
	// Call parent BeforeCreate to generate ULID
	if err := u.BaseModel.BeforeCreate(tx); err != nil {
		return err
	}

	// Hash password if it's not already hashed
	if len(u.Password) > 0 && !u.isPasswordHashed() {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}

	return nil
}

// BeforeUpdate hook to hash password before updating user
func (u *User) BeforeUpdate(tx *gorm.DB) error {
	// Hash password if it's changed and not already hashed
	if len(u.Password) > 0 && !u.isPasswordHashed() {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		u.Password = string(hashedPassword)
	}

	return nil
}

// CheckPassword verifies if the provided password matches the user's password
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// SetPassword sets a new password for the user
func (u *User) SetPassword(password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// IsEmailVerified checks if the user's email is verified
func (u *User) IsEmailVerified() bool {
	return u.EmailVerifiedAt != nil
}

// MarkEmailAsVerified marks the user's email as verified
func (u *User) MarkEmailAsVerified() {
	now := time.Now()
	u.EmailVerifiedAt = &now
}

// UpdateLastLogin updates the user's last login timestamp
func (u *User) UpdateLastLogin() {
	now := time.Now()
	u.LastLoginAt = &now
}

// HasRole checks if the user has a specific role
func (u *User) HasRole(roleName string) bool {
	for _, role := range u.Roles {
		if role.Name == roleName {
			return true
		}
	}
	return false
}

// HasPermission checks if the user has a specific permission
func (u *User) HasPermission(permissionName string) bool {
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			if permission.Name == permissionName {
				return true
			}
		}
	}
	return false
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	return u.Name
}

// GetDisplayName returns the user's display name (name or email)
func (u *User) GetDisplayName() string {
	if u.Name != "" {
		return u.Name
	}
	return u.Email
}

// isPasswordHashed checks if the password is already hashed
func (u *User) isPasswordHashed() bool {
	// bcrypt hashes always start with $2a$, $2b$, or $2y$
	return len(u.Password) == 60 && u.Password[0] == '$'
}

// HasTenant checks if the user belongs to a specific tenant
func (u *User) HasTenant(tenantID string) bool {
	for _, tenant := range u.Tenants {
		if tenant.ID == tenantID {
			return true
		}
	}
	return false
}

// GetTenantRole returns the user's role in a specific tenant
// Note: This requires the UserTenant relationship to be loaded
func (u *User) GetTenantRole(tenantID string) string {
	// This is a basic implementation that would need the UserTenant data to be loaded
	// In practice, this should be handled at the service/repository level
	// For now, return empty string as it requires database queries
	return ""
}

// IsOwnerOfTenant checks if the user is an owner of a specific tenant
func (u *User) IsOwnerOfTenant(tenantID string) bool {
	return u.GetTenantRole(tenantID) == "owner"
}

// IsAdminOfTenant checks if the user is an admin of a specific tenant
func (u *User) IsAdminOfTenant(tenantID string) bool {
	role := u.GetTenantRole(tenantID)
	return role == "owner" || role == "admin"
}

// IsMemberOfTenant checks if the user is a member of a specific tenant
func (u *User) IsMemberOfTenant(tenantID string) bool {
	role := u.GetTenantRole(tenantID)
	return role == "owner" || role == "admin" || role == "member"
}

// LoadRoles loads the user's roles
func (u *User) LoadRoles() error {
	var roles []Role
	err := u.Load("roles", &roles)
	if err == nil {
		u.Roles = roles
	}
	return err
}

// LoadTenants loads the user's tenants
func (u *User) LoadTenants() error {
	var tenants []Tenant
	err := u.Load("tenants", &tenants)
	if err == nil {
		u.Tenants = tenants
	}
	return err
}

// LoadAccessTokens loads the user's access tokens
func (u *User) LoadAccessTokens() ([]OAuthAccessToken, error) {
	var tokens []OAuthAccessToken
	err := u.Load("access_tokens", &tokens)
	return tokens, err
}

// LoadActivityLogs loads the user's activity logs
func (u *User) LoadActivityLogs() ([]ActivityLog, error) {
	var logs []ActivityLog
	err := u.Load("activity_logs", &logs)
	return logs, err
}

// UserProfile represents a user's profile information
type UserProfile struct {
	BaseModel
	UserID      string `json:"user_id" gorm:"type:char(26);uniqueIndex;not null"`
	DisplayName string `json:"display_name" gorm:"not null"`
	Bio         string `json:"bio" gorm:"type:text"`
	Avatar      string `json:"avatar"`
	Timezone    string `json:"timezone" gorm:"default:'UTC'"`
	Language    string `json:"language" gorm:"default:'en'"`
	Theme       string `json:"theme" gorm:"default:'light'"`

	// Relationships
	User User `json:"user" gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the UserProfile model
func (UserProfile) TableName() string {
	return "user_profiles"
}

// UserPreferences represents user notification and app preferences
type UserPreferences struct {
	BaseModel
	UserID             string `json:"user_id" gorm:"type:char(26);uniqueIndex;not null"`
	EmailNotifications bool   `json:"email_notifications" gorm:"default:true"`
	PushNotifications  bool   `json:"push_notifications" gorm:"default:true"`
	MarketingEmails    bool   `json:"marketing_emails" gorm:"default:false"`
	SecurityAlerts     bool   `json:"security_alerts" gorm:"default:true"`
	WeeklyDigest       bool   `json:"weekly_digest" gorm:"default:true"`
	TwoFactorEnabled   bool   `json:"two_factor_enabled" gorm:"default:false"`

	// Relationships
	User User `json:"user" gorm:"foreignKey:UserID"`
}

// TableName returns the table name for the UserPreferences model
func (UserPreferences) TableName() string {
	return "user_preferences"
}

// UserBackup represents a backup of user data
type UserBackup struct {
	BaseModel
	UserID     string                 `json:"user_id" gorm:"type:char(26);index;not null"`
	UserData   map[string]interface{} `json:"user_data" gorm:"type:jsonb"`
	BackupType string                 `json:"backup_type" gorm:"not null"`
	Reason     string                 `json:"reason"`
}

// TableName returns the table name for the UserBackup model
func (UserBackup) TableName() string {
	return "user_backups"
}
