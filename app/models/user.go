package models

import (
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models/traits"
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
	Roles       []Role       `json:"roles,omitempty" gorm:"many2many:user_roles;"`
	Permissions []Permission `json:"permissions,omitempty" gorm:"many2many:user_permissions;"`
	Tenants     []Tenant     `json:"tenants,omitempty" gorm:"many2many:user_tenants;"`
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

	rm.BelongsToMany("permissions", &Permission{}, "user_permissions", "user_id", "permission_id").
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

// HasPermission checks if the user has a specific permission (via roles or direct assignment)
func (u *User) HasPermission(permissionName string) bool {
	// Check direct permissions first
	for _, permission := range u.Permissions {
		if permission.Name == permissionName || traits.MatchesWildcard(permission.Name, permissionName) {
			return true
		}
	}

	// Check permissions via roles
	for _, role := range u.Roles {
		if role.HasPermission(permissionName) || role.HasWildcardPermission(permissionName) {
			return true
		}
	}
	return false
}

// HasAnyPermission checks if the user has any of the given permissions
func (u *User) HasAnyPermission(permissions ...string) bool {
	for _, permission := range permissions {
		if u.HasPermission(permission) {
			return true
		}
	}
	return false
}

// HasAllPermissions checks if the user has all of the given permissions
func (u *User) HasAllPermissions(permissions ...string) bool {
	for _, permission := range permissions {
		if !u.HasPermission(permission) {
			return false
		}
	}
	return true
}

// HasAnyRole checks if the user has any of the given roles
func (u *User) HasAnyRole(roles ...string) bool {
	for _, roleName := range roles {
		if u.HasRole(roleName) {
			return true
		}
	}
	return false
}

// HasAllRoles checks if the user has all of the given roles
func (u *User) HasAllRoles(roles ...string) bool {
	for _, roleName := range roles {
		if !u.HasRole(roleName) {
			return false
		}
	}
	return true
}

// HasExactRoles checks if the user has exactly the given roles (no more, no less)
func (u *User) HasExactRoles(roles ...string) bool {
	if len(u.Roles) != len(roles) {
		return false
	}

	roleMap := make(map[string]bool)
	for _, role := range u.Roles {
		roleMap[role.Name] = true
	}

	for _, roleName := range roles {
		if !roleMap[roleName] {
			return false
		}
	}
	return true
}

// GetRoleNames returns all role names for the user
func (u *User) GetRoleNames() []string {
	names := make([]string, len(u.Roles))
	for i, role := range u.Roles {
		names[i] = role.Name
	}
	return names
}

// GetPermissionNames returns all permission names for the user (direct + via roles)
func (u *User) GetPermissionNames() []string {
	permissionMap := make(map[string]bool)

	// Add direct permissions
	for _, permission := range u.Permissions {
		permissionMap[permission.Name] = true
	}

	// Add permissions via roles
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			permissionMap[permission.Name] = true
		}
	}

	names := make([]string, 0, len(permissionMap))
	for name := range permissionMap {
		names = append(names, name)
	}
	return names
}

// GetDirectPermissions returns only directly assigned permissions
func (u *User) GetDirectPermissions() []Permission {
	return u.Permissions
}

// GetPermissionsViaRoles returns permissions acquired through roles
func (u *User) GetPermissionsViaRoles() []Permission {
	permissionMap := make(map[string]Permission)

	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			permissionMap[permission.Name] = permission
		}
	}

	permissions := make([]Permission, 0, len(permissionMap))
	for _, permission := range permissionMap {
		permissions = append(permissions, permission)
	}
	return permissions
}

// GetAllPermissions returns all permissions (direct + via roles)
func (u *User) GetAllPermissions() []Permission {
	permissionMap := make(map[string]Permission)

	// Add direct permissions
	for _, permission := range u.Permissions {
		permissionMap[permission.Name] = permission
	}

	// Add permissions via roles
	for _, role := range u.Roles {
		for _, permission := range role.Permissions {
			permissionMap[permission.Name] = permission
		}
	}

	permissions := make([]Permission, 0, len(permissionMap))
	for _, permission := range permissionMap {
		permissions = append(permissions, permission)
	}
	return permissions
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

// HasTenantRole checks if the user has a specific role in a tenant
func (u *User) HasTenantRole(tenantID, role string) bool {
	userRole := u.GetTenantRole(tenantID)
	if userRole == "" {
		return false
	}

	// Check exact role match
	if userRole == role {
		return true
	}

	// Check role hierarchy: owner > admin > member > viewer
	switch role {
	case "viewer":
		return userRole == "member" || userRole == "admin" || userRole == "owner"
	case "member":
		return userRole == "admin" || userRole == "owner"
	case "admin":
		return userRole == "owner"
	case "owner":
		return userRole == "owner"
	}

	return false
}

// GetTenantRoles returns all roles for a specific tenant
func (u *User) GetTenantRoles(tenantID string) []string {
	role := u.GetTenantRole(tenantID)
	if role == "" {
		return []string{}
	}
	return []string{role}
}

// GetRoles returns the user's role names (for authorization interface)
func (u *User) GetRoles() []string {
	return u.GetRoleNames()
}

// GetPermissions returns the user's permission names (for authorization interface)
func (u *User) GetPermissions() []string {
	return u.GetPermissionNames()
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
