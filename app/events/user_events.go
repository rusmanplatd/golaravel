package events

import (
	"github.com/rusman-plat-d/golaravel/app/models"
)

// UserCreated event is fired when a new user is created
type UserCreated struct {
	*BaseEvent
	User      *models.User `json:"user"`
	CreatedBy string       `json:"created_by"`
}

// NewUserCreated creates a new UserCreated event
func NewUserCreated(user *models.User, createdBy string) *UserCreated {
	return &UserCreated{
		BaseEvent: NewBaseEvent("user.created", map[string]interface{}{
			"user":       user,
			"created_by": createdBy,
		}),
		User:      user,
		CreatedBy: createdBy,
	}
}

// UserUpdated event is fired when a user is updated
type UserUpdated struct {
	*BaseEvent
	User      *models.User           `json:"user"`
	OldData   map[string]interface{} `json:"old_data"`
	NewData   map[string]interface{} `json:"new_data"`
	UpdatedBy string                 `json:"updated_by"`
}

// NewUserUpdated creates a new UserUpdated event
func NewUserUpdated(user *models.User, oldData, newData map[string]interface{}, updatedBy string) *UserUpdated {
	return &UserUpdated{
		BaseEvent: NewBaseEvent("user.updated", map[string]interface{}{
			"user":       user,
			"old_data":   oldData,
			"new_data":   newData,
			"updated_by": updatedBy,
		}),
		User:      user,
		OldData:   oldData,
		NewData:   newData,
		UpdatedBy: updatedBy,
	}
}

// UserDeleted event is fired when a user is deleted
type UserDeleted struct {
	*BaseEvent
	User       *models.User `json:"user"`
	DeletedBy  string       `json:"deleted_by"`
	SoftDelete bool         `json:"soft_delete"`
}

// NewUserDeleted creates a new UserDeleted event
func NewUserDeleted(user *models.User, deletedBy string, softDelete bool) *UserDeleted {
	return &UserDeleted{
		BaseEvent: NewBaseEvent("user.deleted", map[string]interface{}{
			"user":        user,
			"deleted_by":  deletedBy,
			"soft_delete": softDelete,
		}),
		User:       user,
		DeletedBy:  deletedBy,
		SoftDelete: softDelete,
	}
}

// UserRestored event is fired when a soft-deleted user is restored
type UserRestored struct {
	*BaseEvent
	User       *models.User `json:"user"`
	RestoredBy string       `json:"restored_by"`
}

// NewUserRestored creates a new UserRestored event
func NewUserRestored(user *models.User, restoredBy string) *UserRestored {
	return &UserRestored{
		BaseEvent: NewBaseEvent("user.restored", map[string]interface{}{
			"user":        user,
			"restored_by": restoredBy,
		}),
		User:       user,
		RestoredBy: restoredBy,
	}
}

// UserProfileUpdated event is fired when a user's profile is updated
type UserProfileUpdated struct {
	*BaseEvent
	User      *models.User           `json:"user"`
	OldData   map[string]interface{} `json:"old_data"`
	NewData   map[string]interface{} `json:"new_data"`
	UpdatedBy string                 `json:"updated_by"`
}

// NewUserProfileUpdated creates a new UserProfileUpdated event
func NewUserProfileUpdated(user *models.User, oldData, newData map[string]interface{}, updatedBy string) *UserProfileUpdated {
	return &UserProfileUpdated{
		BaseEvent: NewBaseEvent("user.profile_updated", map[string]interface{}{
			"user":       user,
			"old_data":   oldData,
			"new_data":   newData,
			"updated_by": updatedBy,
		}),
		User:      user,
		OldData:   oldData,
		NewData:   newData,
		UpdatedBy: updatedBy,
	}
}

// UserPasswordChanged event is fired when a user's password is changed
type UserPasswordChanged struct {
	*BaseEvent
	User      *models.User `json:"user"`
	ChangedBy string       `json:"changed_by"`
	IPAddress string       `json:"ip_address"`
	IsReset   bool         `json:"is_reset"`
}

// NewUserPasswordChanged creates a new UserPasswordChanged event
func NewUserPasswordChanged(user *models.User, changedBy, ipAddress string, isReset bool) *UserPasswordChanged {
	return &UserPasswordChanged{
		BaseEvent: NewBaseEvent("user.password_changed", map[string]interface{}{
			"user":       user,
			"changed_by": changedBy,
			"ip_address": ipAddress,
			"is_reset":   isReset,
		}),
		User:      user,
		ChangedBy: changedBy,
		IPAddress: ipAddress,
		IsReset:   isReset,
	}
}

// UserRoleAssigned event is fired when a role is assigned to a user
type UserRoleAssigned struct {
	*BaseEvent
	User       *models.User `json:"user"`
	Role       *models.Role `json:"role"`
	AssignedBy string       `json:"assigned_by"`
}

// NewUserRoleAssigned creates a new UserRoleAssigned event
func NewUserRoleAssigned(user *models.User, role *models.Role, assignedBy string) *UserRoleAssigned {
	return &UserRoleAssigned{
		BaseEvent: NewBaseEvent("user.role_assigned", map[string]interface{}{
			"user":        user,
			"role":        role,
			"assigned_by": assignedBy,
		}),
		User:       user,
		Role:       role,
		AssignedBy: assignedBy,
	}
}

// UserRoleRevoked event is fired when a role is revoked from a user
type UserRoleRevoked struct {
	*BaseEvent
	User      *models.User `json:"user"`
	Role      *models.Role `json:"role"`
	RevokedBy string       `json:"revoked_by"`
}

// NewUserRoleRevoked creates a new UserRoleRevoked event
func NewUserRoleRevoked(user *models.User, role *models.Role, revokedBy string) *UserRoleRevoked {
	return &UserRoleRevoked{
		BaseEvent: NewBaseEvent("user.role_revoked", map[string]interface{}{
			"user":       user,
			"role":       role,
			"revoked_by": revokedBy,
		}),
		User:      user,
		Role:      role,
		RevokedBy: revokedBy,
	}
}

// UserPermissionGranted event is fired when a permission is granted to a user
type UserPermissionGranted struct {
	*BaseEvent
	User       *models.User       `json:"user"`
	Permission *models.Permission `json:"permission"`
	GrantedBy  string             `json:"granted_by"`
}

// NewUserPermissionGranted creates a new UserPermissionGranted event
func NewUserPermissionGranted(user *models.User, permission *models.Permission, grantedBy string) *UserPermissionGranted {
	return &UserPermissionGranted{
		BaseEvent: NewBaseEvent("user.permission_granted", map[string]interface{}{
			"user":       user,
			"permission": permission,
			"granted_by": grantedBy,
		}),
		User:       user,
		Permission: permission,
		GrantedBy:  grantedBy,
	}
}

// UserPermissionRevoked event is fired when a permission is revoked from a user
type UserPermissionRevoked struct {
	*BaseEvent
	User       *models.User       `json:"user"`
	Permission *models.Permission `json:"permission"`
	RevokedBy  string             `json:"revoked_by"`
}

// NewUserPermissionRevoked creates a new UserPermissionRevoked event
func NewUserPermissionRevoked(user *models.User, permission *models.Permission, revokedBy string) *UserPermissionRevoked {
	return &UserPermissionRevoked{
		BaseEvent: NewBaseEvent("user.permission_revoked", map[string]interface{}{
			"user":       user,
			"permission": permission,
			"revoked_by": revokedBy,
		}),
		User:       user,
		Permission: permission,
		RevokedBy:  revokedBy,
	}
}

// UserActivated event is fired when a user account is activated
type UserActivated struct {
	*BaseEvent
	User        *models.User `json:"user"`
	ActivatedBy string       `json:"activated_by"`
}

// NewUserActivated creates a new UserActivated event
func NewUserActivated(user *models.User, activatedBy string) *UserActivated {
	return &UserActivated{
		BaseEvent: NewBaseEvent("user.activated", map[string]interface{}{
			"user":         user,
			"activated_by": activatedBy,
		}),
		User:        user,
		ActivatedBy: activatedBy,
	}
}

// UserDeactivated event is fired when a user account is deactivated
type UserDeactivated struct {
	*BaseEvent
	User          *models.User `json:"user"`
	DeactivatedBy string       `json:"deactivated_by"`
	Reason        string       `json:"reason"`
}

// NewUserDeactivated creates a new UserDeactivated event
func NewUserDeactivated(user *models.User, deactivatedBy, reason string) *UserDeactivated {
	return &UserDeactivated{
		BaseEvent: NewBaseEvent("user.deactivated", map[string]interface{}{
			"user":           user,
			"deactivated_by": deactivatedBy,
			"reason":         reason,
		}),
		User:          user,
		DeactivatedBy: deactivatedBy,
		Reason:        reason,
	}
}

// UserRegistered event is fired when a new user registers
type UserRegistered struct {
	*BaseEvent
	User *models.User `json:"user"`
}

// NewUserRegistered creates a new UserRegistered event
func NewUserRegistered(user *models.User) *UserRegistered {
	return &UserRegistered{
		BaseEvent: NewBaseEvent("user.registered", map[string]interface{}{
			"user": user,
		}),
		User: user,
	}
}

// UserLoggedIn event is fired when a user logs in
type UserLoggedIn struct {
	*BaseEvent
	User      *models.User `json:"user"`
	IPAddress string       `json:"ip_address"`
	UserAgent string       `json:"user_agent"`
}

// NewUserLoggedIn creates a new UserLoggedIn event
func NewUserLoggedIn(user *models.User, ipAddress, userAgent string) *UserLoggedIn {
	return &UserLoggedIn{
		BaseEvent: NewBaseEvent("user.logged_in", map[string]interface{}{
			"user":       user,
			"ip_address": ipAddress,
			"user_agent": userAgent,
		}),
		User:      user,
		IPAddress: ipAddress,
		UserAgent: userAgent,
	}
}

// UserPasswordResetRequested event is fired when a user requests a password reset
type UserPasswordResetRequested struct {
	*BaseEvent
	User  *models.User `json:"user"`
	Token string       `json:"token"`
}

// NewUserPasswordResetRequested creates a new UserPasswordResetRequested event
func NewUserPasswordResetRequested(user *models.User, token string) *UserPasswordResetRequested {
	return &UserPasswordResetRequested{
		BaseEvent: NewBaseEvent("user.password_reset_requested", map[string]interface{}{
			"user":  user,
			"token": token,
		}),
		User:  user,
		Token: token,
	}
}
