package models

import (
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

// Tenant represents a tenant in the multi-tenant system
type Tenant struct {
	BaseModel
	Name        string     `json:"name" gorm:"not null;index"`
	Slug        string     `json:"slug" gorm:"unique;not null;index"`
	Domain      string     `json:"domain,omitempty" gorm:"unique;index"`
	Description string     `json:"description,omitempty"`
	Logo        string     `json:"logo,omitempty"`
	IsActive    bool       `json:"is_active" gorm:"default:true;index"`
	Settings    string     `json:"settings,omitempty" gorm:"type:jsonb"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty" gorm:"index"`

	// Relationships
	Users []User `json:"users,omitempty" gorm:"many2many:user_tenants;"`
}

// UserTenant represents the many-to-many relationship between users and tenants
type UserTenant struct {
	UserID   string    `json:"user_id" gorm:"primaryKey;type:char(26);index"`
	TenantID string    `json:"tenant_id" gorm:"primaryKey;type:char(26);index"`
	Role     string    `json:"role" gorm:"not null;default:'member';index"` // owner, admin, member, viewer
	IsActive bool      `json:"is_active" gorm:"default:true;index"`
	JoinedAt time.Time `json:"joined_at" gorm:"autoCreateTime"`

	// Audit fields
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" gorm:"type:char(26)"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" gorm:"type:char(26)"`

	// Relationships
	User   User   `json:"user" gorm:"foreignKey:UserID"`
	Tenant Tenant `json:"tenant" gorm:"foreignKey:TenantID"`
}

// BeforeCreate hook for Tenant
func (t *Tenant) BeforeCreate(tx *gorm.DB) error {
	if t.ID == "" {
		t.ID = ulid.Make().String()
	}
	return nil
}

// TableName specifies the table name for UserTenant
func (UserTenant) TableName() string {
	return "user_tenants"
}

// IsOwner checks if the user is an owner of the tenant
func (ut *UserTenant) IsOwner() bool {
	return ut.Role == "owner"
}

// IsAdmin checks if the user is an admin of the tenant
func (ut *UserTenant) IsAdmin() bool {
	return ut.Role == "admin" || ut.Role == "owner"
}

// IsMember checks if the user is a member of the tenant
func (ut *UserTenant) IsMember() bool {
	return ut.Role == "member" || ut.IsAdmin()
}

// CanManageUsers checks if the user can manage other users in the tenant
func (ut *UserTenant) CanManageUsers() bool {
	return ut.Role == "owner" || ut.Role == "admin"
}

// CanManageTenant checks if the user can manage tenant settings
func (ut *UserTenant) CanManageTenant() bool {
	return ut.Role == "owner"
}

// IsExpired checks if the tenant has expired
func (t *Tenant) IsExpired() bool {
	return t.ExpiresAt != nil && t.ExpiresAt.Before(time.Now())
}

// IsValidForUser checks if the tenant is valid for a user (active and not expired)
func (t *Tenant) IsValidForUser() bool {
	return t.IsActive && !t.IsExpired()
}
