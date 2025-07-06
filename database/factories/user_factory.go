package factories

import (
	"reflect"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// UserFactory creates User model instances
type UserFactory struct {
	*BaseFactory
}

// NewUserFactory creates a new UserFactory
func NewUserFactory() *UserFactory {
	definition := map[string]interface{}{
		"Name": func() interface{} {
			return FakeName()
		},
		"Email": func() interface{} {
			return FakeEmail()
		},
		"Password": func() interface{} {
			return FakePassword()
		},
		"IsActive":         true,
		"IsEmailVerified":  false,
		"LastLoginAt":      (*time.Time)(nil),
		"Avatar":           (*string)(nil),
		"PhoneNumber":      (*string)(nil),
		"DateOfBirth":      (*time.Time)(nil),
		"Gender":           (*string)(nil),
		"Address":          (*string)(nil),
		"City":             (*string)(nil),
		"State":            (*string)(nil),
		"Country":          (*string)(nil),
		"PostalCode":       (*string)(nil),
		"Timezone":         (*string)(nil),
		"Locale":           (*string)(nil),
		"TwoFactorEnabled": false,
		"TwoFactorSecret":  (*string)(nil),
	}

	factory := &UserFactory{
		BaseFactory: NewBaseFactory(reflect.TypeOf(models.User{}), definition),
	}

	// Define states
	factory.DefineState("inactive", map[string]interface{}{
		"IsActive": false,
	})

	factory.DefineState("verified", map[string]interface{}{
		"IsEmailVerified": true,
		"EmailVerifiedAt": func() interface{} {
			return time.Now()
		},
	})

	factory.DefineState("admin", map[string]interface{}{
		"Name":  "Admin User",
		"Email": "admin@example.com",
	})

	factory.DefineState("with_profile", map[string]interface{}{
		"PhoneNumber": func() interface{} {
			phone := FakePhoneNumber()
			return &phone
		},
		"Address": func() interface{} {
			address := FakeAddress()
			return &address
		},
		"City": func() interface{} {
			city := "San Francisco"
			return &city
		},
		"State": func() interface{} {
			state := "CA"
			return &state
		},
		"Country": func() interface{} {
			country := "USA"
			return &country
		},
		"PostalCode": func() interface{} {
			postal := "94105"
			return &postal
		},
	})

	factory.DefineState("with_2fa", map[string]interface{}{
		"TwoFactorEnabled": true,
		"TwoFactorSecret": func() interface{} {
			secret := "JBSWY3DPEHPK3PXP"
			return &secret
		},
	})

	return factory
}

// Inactive creates an inactive user
func (f *UserFactory) Inactive() Factory {
	return f.State("inactive")
}

// Verified creates a verified user
func (f *UserFactory) Verified() Factory {
	return f.State("verified")
}

// Admin creates an admin user
func (f *UserFactory) Admin() Factory {
	return f.State("admin")
}

// WithProfile creates a user with complete profile information
func (f *UserFactory) WithProfile() Factory {
	return f.State("with_profile")
}

// WithTwoFactor creates a user with 2FA enabled
func (f *UserFactory) WithTwoFactor() Factory {
	return f.State("with_2fa")
}

// Global UserFactory instance
var User = NewUserFactory()

// Helper functions for creating users

// CreateUser creates a user instance
func CreateUser(attributes ...map[string]interface{}) (*models.User, error) {
	instance, err := User.Create(attributes...)
	if err != nil {
		return nil, err
	}

	if user, ok := instance.(*models.User); ok {
		return user, nil
	}

	return nil, err
}

// MakeUser creates a user instance without saving
func MakeUser(attributes ...map[string]interface{}) (*models.User, error) {
	instance, err := User.Make(attributes...)
	if err != nil {
		return nil, err
	}

	if user, ok := instance.(*models.User); ok {
		return user, nil
	}

	return nil, err
}

// CreateUsers creates multiple user instances
func CreateUsers(count int, attributes ...map[string]interface{}) ([]*models.User, error) {
	instances, err := User.Count(count).Create(attributes...)
	if err != nil {
		return nil, err
	}

	if users, ok := instances.([]interface{}); ok {
		result := make([]*models.User, len(users))
		for i, user := range users {
			if u, ok := user.(*models.User); ok {
				result[i] = u
			}
		}
		return result, nil
	}

	return nil, err
}

// MakeUsers creates multiple user instances without saving
func MakeUsers(count int, attributes ...map[string]interface{}) ([]*models.User, error) {
	instances, err := User.Count(count).Make(attributes...)
	if err != nil {
		return nil, err
	}

	if users, ok := instances.([]interface{}); ok {
		result := make([]*models.User, len(users))
		for i, user := range users {
			if u, ok := user.(*models.User); ok {
				result[i] = u
			}
		}
		return result, nil
	}

	return nil, err
}
