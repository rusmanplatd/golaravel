package factories

import (
	"reflect"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/rusman-plat-d/golaravel/app/models"
)

// TenantFactory creates Tenant model instances
type TenantFactory struct {
	*BaseFactory
}

// NewTenantFactory creates a new TenantFactory
func NewTenantFactory() *TenantFactory {
	definition := map[string]interface{}{
		"Name": func() interface{} {
			return FakeCompany()
		},
		"Slug": func() interface{} {
			return "tenant-" + ulid.Make().String()[:8]
		},
		"Domain": func() interface{} {
			return "tenant-" + ulid.Make().String()[:8] + ".example.com"
		},
		"IsActive":    true,
		"Description": "",
		"Logo":        "",
		"Settings":    `{"theme": "default", "timezone": "UTC", "locale": "en"}`,
		"ExpiresAt":   (*time.Time)(nil),
	}

	factory := &TenantFactory{
		BaseFactory: NewBaseFactory(reflect.TypeOf(models.Tenant{}), definition),
	}

	// Define states
	factory.DefineState("inactive", map[string]interface{}{
		"IsActive": false,
	})

	factory.DefineState("premium", map[string]interface{}{
		"Settings": `{"theme": "premium", "timezone": "UTC", "locale": "en", "plan": "premium"}`,
	})

	factory.DefineState("enterprise", map[string]interface{}{
		"Settings": `{"theme": "enterprise", "timezone": "UTC", "locale": "en", "plan": "enterprise"}`,
	})

	factory.DefineState("with_logo", map[string]interface{}{
		"Logo": "https://example.com/logo.png",
	})

	factory.DefineState("with_description", map[string]interface{}{
		"Description": func() interface{} {
			return "A professional company providing excellent services"
		},
	})

	return factory
}

// Inactive creates an inactive tenant
func (f *TenantFactory) Inactive() Factory {
	return f.State("inactive")
}

// Premium creates a premium tenant
func (f *TenantFactory) Premium() Factory {
	return f.State("premium")
}

// Enterprise creates an enterprise tenant
func (f *TenantFactory) Enterprise() Factory {
	return f.State("enterprise")
}

// WithLogo creates a tenant with logo
func (f *TenantFactory) WithLogo() Factory {
	return f.State("with_logo")
}

// WithDescription creates a tenant with description
func (f *TenantFactory) WithDescription() Factory {
	return f.State("with_description")
}

// Global TenantFactory instance
var Tenant = NewTenantFactory()

// Helper functions for creating tenants

// CreateTenant creates a tenant instance
func CreateTenant(attributes ...map[string]interface{}) (*models.Tenant, error) {
	instance, err := Tenant.Create(attributes...)
	if err != nil {
		return nil, err
	}

	if tenant, ok := instance.(*models.Tenant); ok {
		return tenant, nil
	}

	return nil, err
}

// MakeTenant creates a tenant instance without saving
func MakeTenant(attributes ...map[string]interface{}) (*models.Tenant, error) {
	instance, err := Tenant.Make(attributes...)
	if err != nil {
		return nil, err
	}

	if tenant, ok := instance.(*models.Tenant); ok {
		return tenant, nil
	}

	return nil, err
}

// CreateTenants creates multiple tenant instances
func CreateTenants(count int, attributes ...map[string]interface{}) ([]*models.Tenant, error) {
	instances, err := Tenant.Count(count).Create(attributes...)
	if err != nil {
		return nil, err
	}

	if tenants, ok := instances.([]interface{}); ok {
		result := make([]*models.Tenant, len(tenants))
		for i, tenant := range tenants {
			if t, ok := tenant.(*models.Tenant); ok {
				result[i] = t
			}
		}
		return result, nil
	}

	return nil, err
}

// MakeTenants creates multiple tenant instances without saving
func MakeTenants(count int, attributes ...map[string]interface{}) ([]*models.Tenant, error) {
	instances, err := Tenant.Count(count).Make(attributes...)
	if err != nil {
		return nil, err
	}

	if tenants, ok := instances.([]interface{}); ok {
		result := make([]*models.Tenant, len(tenants))
		for i, tenant := range tenants {
			if t, ok := tenant.(*models.Tenant); ok {
				result[i] = t
			}
		}
		return result, nil
	}

	return nil, err
}
