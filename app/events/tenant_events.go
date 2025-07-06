package events

import (
	"github.com/rusman-plat-d/golaravel/app/models"
)

// TenantCreated event is fired when a new tenant is created
type TenantCreated struct {
	*BaseEvent
	Tenant    *models.Tenant `json:"tenant"`
	CreatedBy string         `json:"created_by"`
}

// NewTenantCreated creates a new TenantCreated event
func NewTenantCreated(tenant *models.Tenant, createdBy string) *TenantCreated {
	return &TenantCreated{
		BaseEvent: NewBaseEvent("tenant.created", map[string]interface{}{
			"tenant":     tenant,
			"created_by": createdBy,
		}),
		Tenant:    tenant,
		CreatedBy: createdBy,
	}
}

// BroadcastWith returns the data to broadcast for tenant creation
func (e *TenantCreated) BroadcastWith() map[string]interface{} {
	return map[string]interface{}{
		"event": e.GetName(),
		"tenant": map[string]interface{}{
			"id":   e.Tenant.ID,
			"name": e.Tenant.Name,
			"slug": e.Tenant.Slug,
		},
		"created_by": e.CreatedBy,
		"timestamp":  e.GetTimestamp(),
	}
}

// TenantUpdated event is fired when a tenant is updated
type TenantUpdated struct {
	*BaseEvent
	Tenant    *models.Tenant         `json:"tenant"`
	Changes   map[string]interface{} `json:"changes"`
	UpdatedBy string                 `json:"updated_by"`
}

// NewTenantUpdated creates a new TenantUpdated event
func NewTenantUpdated(tenant *models.Tenant, changes map[string]interface{}, updatedBy string) *TenantUpdated {
	return &TenantUpdated{
		BaseEvent: NewBaseEvent("tenant.updated", map[string]interface{}{
			"tenant":     tenant,
			"changes":    changes,
			"updated_by": updatedBy,
		}),
		Tenant:    tenant,
		Changes:   changes,
		UpdatedBy: updatedBy,
	}
}

// TenantDeleted event is fired when a tenant is deleted
type TenantDeleted struct {
	*BaseEvent
	Tenant    *models.Tenant `json:"tenant"`
	DeletedBy string         `json:"deleted_by"`
	Reason    string         `json:"reason,omitempty"`
}

// NewTenantDeleted creates a new TenantDeleted event
func NewTenantDeleted(tenant *models.Tenant, deletedBy, reason string) *TenantDeleted {
	return &TenantDeleted{
		BaseEvent: NewBaseEvent("tenant.deleted", map[string]interface{}{
			"tenant":     tenant,
			"deleted_by": deletedBy,
			"reason":     reason,
		}),
		Tenant:    tenant,
		DeletedBy: deletedBy,
		Reason:    reason,
	}
}

// TenantUserAdded event is fired when a user is added to a tenant
type TenantUserAdded struct {
	*BaseEvent
	Tenant  *models.Tenant `json:"tenant"`
	User    *models.User   `json:"user"`
	Role    string         `json:"role"`
	AddedBy string         `json:"added_by"`
}

// NewTenantUserAdded creates a new TenantUserAdded event
func NewTenantUserAdded(tenant *models.Tenant, user *models.User, role, addedBy string) *TenantUserAdded {
	return &TenantUserAdded{
		BaseEvent: NewBaseEvent("tenant.user_added", map[string]interface{}{
			"tenant":   tenant,
			"user":     user,
			"role":     role,
			"added_by": addedBy,
		}),
		Tenant:  tenant,
		User:    user,
		Role:    role,
		AddedBy: addedBy,
	}
}

// TenantUserRemoved event is fired when a user is removed from a tenant
type TenantUserRemoved struct {
	*BaseEvent
	Tenant    *models.Tenant `json:"tenant"`
	User      *models.User   `json:"user"`
	RemovedBy string         `json:"removed_by"`
	Reason    string         `json:"reason,omitempty"`
}

// NewTenantUserRemoved creates a new TenantUserRemoved event
func NewTenantUserRemoved(tenant *models.Tenant, user *models.User, removedBy, reason string) *TenantUserRemoved {
	return &TenantUserRemoved{
		BaseEvent: NewBaseEvent("tenant.user_removed", map[string]interface{}{
			"tenant":     tenant,
			"user":       user,
			"removed_by": removedBy,
			"reason":     reason,
		}),
		Tenant:    tenant,
		User:      user,
		RemovedBy: removedBy,
		Reason:    reason,
	}
}

// TenantUserRoleChanged event is fired when a user's role in a tenant is changed
type TenantUserRoleChanged struct {
	*BaseEvent
	Tenant    *models.Tenant `json:"tenant"`
	User      *models.User   `json:"user"`
	OldRole   string         `json:"old_role"`
	NewRole   string         `json:"new_role"`
	ChangedBy string         `json:"changed_by"`
}

// NewTenantUserRoleChanged creates a new TenantUserRoleChanged event
func NewTenantUserRoleChanged(tenant *models.Tenant, user *models.User, oldRole, newRole, changedBy string) *TenantUserRoleChanged {
	return &TenantUserRoleChanged{
		BaseEvent: NewBaseEvent("tenant.user_role_changed", map[string]interface{}{
			"tenant":     tenant,
			"user":       user,
			"old_role":   oldRole,
			"new_role":   newRole,
			"changed_by": changedBy,
		}),
		Tenant:    tenant,
		User:      user,
		OldRole:   oldRole,
		NewRole:   newRole,
		ChangedBy: changedBy,
	}
}

// TenantActivated event is fired when a tenant is activated
type TenantActivated struct {
	*BaseEvent
	Tenant      *models.Tenant `json:"tenant"`
	ActivatedBy string         `json:"activated_by"`
}

// NewTenantActivated creates a new TenantActivated event
func NewTenantActivated(tenant *models.Tenant, activatedBy string) *TenantActivated {
	return &TenantActivated{
		BaseEvent: NewBaseEvent("tenant.activated", map[string]interface{}{
			"tenant":       tenant,
			"activated_by": activatedBy,
		}),
		Tenant:      tenant,
		ActivatedBy: activatedBy,
	}
}

// TenantDeactivated event is fired when a tenant is deactivated
type TenantDeactivated struct {
	*BaseEvent
	Tenant        *models.Tenant `json:"tenant"`
	DeactivatedBy string         `json:"deactivated_by"`
	Reason        string         `json:"reason,omitempty"`
}

// NewTenantDeactivated creates a new TenantDeactivated event
func NewTenantDeactivated(tenant *models.Tenant, deactivatedBy, reason string) *TenantDeactivated {
	return &TenantDeactivated{
		BaseEvent: NewBaseEvent("tenant.deactivated", map[string]interface{}{
			"tenant":         tenant,
			"deactivated_by": deactivatedBy,
			"reason":         reason,
		}),
		Tenant:        tenant,
		DeactivatedBy: deactivatedBy,
		Reason:        reason,
	}
}
