package factories

import (
	"fmt"
	"reflect"
	"time"

	"github.com/rusman-plat-d/golaravel/app/models"
	"gorm.io/gorm"
)

// UserFactory creates User model instances
type UserFactory struct {
	*BaseFactory
}

// NewUserFactory creates a new UserFactory
func NewUserFactory() *UserFactory {
	definition := map[string]interface{}{
		"Name": LazyValue(func() interface{} {
			return FakeName()
		}),
		"Email": Sequence(func(n int) interface{} {
			return fmt.Sprintf("user%d@example.com", n)
		}),
		"Password": LazyValue(func() interface{} {
			return FakePassword()
		}),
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
		"EmailVerifiedAt": LazyValue(func() interface{} {
			return time.Now()
		}),
	})

	factory.DefineState("admin", map[string]interface{}{
		"Name":  "Admin User",
		"Email": "admin@example.com",
	})

	factory.DefineState("with_profile", map[string]interface{}{
		"PhoneNumber": LazyValue(func() interface{} {
			phone := FakePhoneNumber()
			return &phone
		}),
		"Address": LazyValue(func() interface{} {
			address := FakeAddress()
			return &address
		}),
		"City": LazyValue(func() interface{} {
			city := "San Francisco"
			return &city
		}),
		"State": LazyValue(func() interface{} {
			state := "CA"
			return &state
		}),
		"Country": LazyValue(func() interface{} {
			country := "USA"
			return &country
		}),
		"PostalCode": LazyValue(func() interface{} {
			postal := "94105"
			return &postal
		}),
	})

	factory.DefineState("with_2fa", map[string]interface{}{
		"TwoFactorEnabled": true,
		"TwoFactorSecret": LazyValue(func() interface{} {
			secret := "JBSWY3DPEHPK3PXP"
			return &secret
		}),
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

// WithUniqueEmail creates users with unique email addresses using sequence
func (f *UserFactory) WithUniqueEmail(domain string) Factory {
	return f.Sequence(func(n int) map[string]interface{} {
		return map[string]interface{}{
			"Email": fmt.Sprintf("user%d@%s", n, domain),
		}
	})
}

// WithRandomAge creates users with random ages
func (f *UserFactory) WithRandomAge() Factory {
	return f.Sequence(func(n int) map[string]interface{} {
		age := FakeNumber(18, 65)
		birthDate := time.Now().AddDate(-age, 0, 0)
		return map[string]interface{}{
			"DateOfBirth": &birthDate,
		}
	})
}

// WithCustomCallback demonstrates after making/creating callbacks
func (f *UserFactory) WithCustomCallback() Factory {
	return f.AfterMaking(func(instance interface{}) error {
		if user, ok := instance.(*models.User); ok {
			// Custom logic after making the user
			if user.Name == "" {
				user.Name = "Default User"
			}
		}
		return nil
	}).AfterCreating(func(instance interface{}) error {
		if user, ok := instance.(*models.User); ok {
			// Custom logic after creating the user in database
			fmt.Printf("Created user: %s (%s)\n", user.Name, user.Email)
		}
		return nil
	})
}

// WithTenant creates a user for a specific tenant
func (f *UserFactory) WithTenant(tenantFactory Factory) Factory {
	return f.For("Tenant", tenantFactory)
}

// Global UserFactory instance
var User = NewUserFactory()

// SetUserFactoryDB sets the database connection for the user factory
func SetUserFactoryDB(db *gorm.DB) {
	User.BaseFactory.SetDB(db)
}

// Helper functions for creating users with enhanced features

// CreateUser creates a user instance
func CreateUser(attributes ...map[string]interface{}) (*models.User, error) {
	instance, err := User.Create(attributes...)
	if err != nil {
		return nil, err
	}

	if user, ok := instance.(*models.User); ok {
		return user, nil
	}

	return nil, fmt.Errorf("failed to create user instance")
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

	return nil, fmt.Errorf("failed to make user instance")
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
			} else {
				return nil, fmt.Errorf("invalid user instance at index %d", i)
			}
		}
		return result, nil
	}

	return nil, fmt.Errorf("failed to create user instances")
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
			} else {
				return nil, fmt.Errorf("invalid user instance at index %d", i)
			}
		}
		return result, nil
	}

	return nil, fmt.Errorf("failed to make user instances")
}

// CreateUserWithProfile creates a user with complete profile
func CreateUserWithProfile(attributes ...map[string]interface{}) (*models.User, error) {
	factory := User.WithProfile().State("verified")
	instance, err := factory.Create(attributes...)
	if err != nil {
		return nil, err
	}

	if user, ok := instance.(*models.User); ok {
		return user, nil
	}

	return nil, fmt.Errorf("failed to create user with profile")
}

// CreateAdminUser creates an admin user
func CreateAdminUser(attributes ...map[string]interface{}) (*models.User, error) {
	factory := User.Admin().State("verified").State("with_profile")
	instance, err := factory.Create(attributes...)
	if err != nil {
		return nil, err
	}

	if user, ok := instance.(*models.User); ok {
		return user, nil
	}

	return nil, fmt.Errorf("failed to create admin user")
}

// CreateUsersWithUniqueEmails creates users with unique email addresses
func CreateUsersWithUniqueEmails(count int, domain string, attributes ...map[string]interface{}) ([]*models.User, error) {
	factory := User.Count(count).Sequence(func(n int) map[string]interface{} {
		return map[string]interface{}{
			"Email": fmt.Sprintf("user%d@%s", n, domain),
		}
	})
	instances, err := factory.Create(attributes...)
	if err != nil {
		return nil, err
	}

	if users, ok := instances.([]interface{}); ok {
		result := make([]*models.User, len(users))
		for i, user := range users {
			if u, ok := user.(*models.User); ok {
				result[i] = u
			} else {
				return nil, fmt.Errorf("invalid user instance at index %d", i)
			}
		}
		return result, nil
	}

	return nil, fmt.Errorf("failed to create users with unique emails")
}

// RawUserAttributes returns raw user attributes without creating instances
func RawUserAttributes(count int, attributes ...map[string]interface{}) (interface{}, error) {
	return User.Count(count).Raw(attributes...)
}
