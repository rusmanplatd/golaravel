package factories

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/oklog/ulid/v2"
	"golang.org/x/crypto/bcrypt"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// UserFactory provides factory methods for creating User models
type UserFactory struct {
	count      int
	states     []string
	attributes map[string]interface{}
	sequences  map[string]func(int) interface{}
}

// NewUserFactory creates a new UserFactory instance
func NewUserFactory() *UserFactory {
	return &UserFactory{
		count:      1,
		states:     []string{},
		attributes: make(map[string]interface{}),
		sequences:  make(map[string]func(int) interface{}),
	}
}

// Count sets the number of models to create
func (f *UserFactory) Count(count int) *UserFactory {
	f.count = count
	return f
}

// State applies a predefined state to the factory
func (f *UserFactory) State(state string) *UserFactory {
	f.states = append(f.states, state)
	return f
}

// With sets custom attributes for the factory
func (f *UserFactory) With(attributes map[string]interface{}) *UserFactory {
	for key, value := range attributes {
		f.attributes[key] = value
	}
	return f
}

// Sequence defines a sequence function for an attribute
func (f *UserFactory) Sequence(attribute string, fn func(int) interface{}) *UserFactory {
	f.sequences[attribute] = fn
	return f
}

// Make creates models without persisting them
func (f *UserFactory) Make() []*models.User {
	users := make([]*models.User, f.count)
	for i := 0; i < f.count; i++ {
		users[i] = f.makeOne(i + 1)
	}
	return users
}

// MakeOne creates a single model without persisting it
func (f *UserFactory) MakeOne(index int) *models.User {
	return f.makeOne(index)
}

// Create creates and persists models to the database
func (f *UserFactory) Create() []*models.User {
	users := f.Make()
	// Here you would typically save to database
	return users
}

// CreateOne creates and persists a single model to the database
func (f *UserFactory) CreateOne() *models.User {
	user := f.makeOne(1)
	// Here you would typically save to database
	return user
}

// makeOne creates a single user model
func (f *UserFactory) makeOne(index int) *models.User {
	now := time.Now()
	user := &models.User{
		BaseModel: models.BaseModel{
			ID:        ulid.Make().String(),
			CreatedAt: now,
			CreatedBy: f.getCreatedBy(),
			UpdatedAt: now,
			UpdatedBy: f.getCreatedBy(),
		},
		Name:            f.getName(index),
		Email:           f.getEmail(index),
		EmailVerifiedAt: f.getEmailVerifiedAt(),
		Password:        f.getPassword(),
		RememberToken:   f.getRememberToken(),
		Avatar:          f.getAvatar(),
		IsActive:        f.getIsActive(),
		LastLoginAt:     f.getLastLoginAt(),
	}

	// Apply custom attributes
	f.applyCustomAttributes(user, index)

	// Apply states
	f.applyStates(user)

	return user
}

// Default attribute generators
func (f *UserFactory) getName(index int) string {
	if fn, exists := f.sequences["name"]; exists {
		return fn(index).(string)
	}
	if val, exists := f.attributes["name"]; exists {
		return val.(string)
	}
	firstNames := []string{"John", "Jane", "Mike", "Sarah", "David", "Emma", "Chris", "Lisa", "Tom", "Anna"}
	lastNames := []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez"}
	return fmt.Sprintf("%s %s", randomString(firstNames), randomString(lastNames))
}

func (f *UserFactory) getEmail(index int) string {
	if fn, exists := f.sequences["email"]; exists {
		return fn(index).(string)
	}
	if val, exists := f.attributes["email"]; exists {
		return val.(string)
	}
	domains := []string{"example.com", "test.com", "demo.com", "sample.com"}
	return fmt.Sprintf("user%d@%s", index, randomString(domains))
}

func (f *UserFactory) getEmailVerifiedAt() *time.Time {
	if val, exists := f.attributes["email_verified_at"]; exists {
		if val == nil {
			return nil
		}
		verifiedAt := val.(time.Time)
		return &verifiedAt
	}
	// 80% chance of being verified
	if rand.Float64() < 0.8 {
		verifiedAt := time.Now().Add(-time.Duration(rand.Intn(720)) * time.Hour) // Within last 30 days
		return &verifiedAt
	}
	return nil
}

func (f *UserFactory) getPassword() string {
	if val, exists := f.attributes["password"]; exists {
		return val.(string)
	}
	// Hash "password" as default
	hash, _ := bcrypt.GenerateFromPassword([]byte("password"), bcrypt.DefaultCost)
	return string(hash)
}

func (f *UserFactory) getRememberToken() string {
	if val, exists := f.attributes["remember_token"]; exists {
		return val.(string)
	}
	// 30% chance of having remember token
	if rand.Float64() < 0.3 {
		return ulid.Make().String()
	}
	return ""
}

func (f *UserFactory) getFirstName() string {
	if val, exists := f.attributes["first_name"]; exists {
		return val.(string)
	}
	firstNames := []string{"John", "Jane", "Mike", "Sarah", "David", "Emma", "Chris", "Lisa", "Tom", "Anna"}
	return randomString(firstNames)
}

func (f *UserFactory) getLastName() string {
	if val, exists := f.attributes["last_name"]; exists {
		return val.(string)
	}
	lastNames := []string{"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis", "Rodriguez", "Martinez"}
	return randomString(lastNames)
}

func (f *UserFactory) getUsername(index int) string {
	if fn, exists := f.sequences["username"]; exists {
		return fn(index).(string)
	}
	if val, exists := f.attributes["username"]; exists {
		return val.(string)
	}
	prefixes := []string{"user", "test", "demo", "sample"}
	return fmt.Sprintf("%s%d", randomString(prefixes), index)
}

func (f *UserFactory) getPhone() string {
	if val, exists := f.attributes["phone"]; exists {
		return val.(string)
	}
	// 70% chance of having phone
	if rand.Float64() < 0.7 {
		return fmt.Sprintf("+1%03d%03d%04d", rand.Intn(900)+100, rand.Intn(900)+100, rand.Intn(9000)+1000)
	}
	return ""
}

func (f *UserFactory) getDateOfBirth() *time.Time {
	if val, exists := f.attributes["date_of_birth"]; exists {
		if val == nil {
			return nil
		}
		dob := val.(time.Time)
		return &dob
	}
	// 60% chance of having date of birth
	if rand.Float64() < 0.6 {
		// Random age between 18 and 80
		age := rand.Intn(62) + 18
		dob := time.Now().AddDate(-age, -rand.Intn(12), -rand.Intn(365))
		return &dob
	}
	return nil
}

func (f *UserFactory) getGender() string {
	if val, exists := f.attributes["gender"]; exists {
		return val.(string)
	}
	// 50% chance of specifying gender
	if rand.Float64() < 0.5 {
		genders := []string{"male", "female", "other"}
		return randomString(genders)
	}
	return ""
}

func (f *UserFactory) getAvatar() string {
	if val, exists := f.attributes["avatar"]; exists {
		return val.(string)
	}
	// 40% chance of having avatar
	if rand.Float64() < 0.4 {
		return fmt.Sprintf("/avatars/user_%d.png", rand.Intn(100)+1)
	}
	return ""
}

func (f *UserFactory) getBio() string {
	if val, exists := f.attributes["bio"]; exists {
		return val.(string)
	}
	// 30% chance of having bio
	if rand.Float64() < 0.3 {
		bios := []string{
			"Software developer passionate about technology",
			"Designer creating beautiful user experiences",
			"Entrepreneur building the future",
			"Student learning new things every day",
			"Professional with years of experience",
			"Creative thinker and problem solver",
			"Tech enthusiast and lifelong learner",
			"Innovator working on exciting projects",
		}
		return randomString(bios)
	}
	return ""
}

func (f *UserFactory) getWebsite() string {
	if val, exists := f.attributes["website"]; exists {
		return val.(string)
	}
	// 20% chance of having website
	if rand.Float64() < 0.2 {
		domains := []string{"example.com", "mysite.com", "portfolio.com", "blog.com"}
		return fmt.Sprintf("https://%s", randomString(domains))
	}
	return ""
}

func (f *UserFactory) getLocation() string {
	if val, exists := f.attributes["location"]; exists {
		return val.(string)
	}
	// 60% chance of having location
	if rand.Float64() < 0.6 {
		locations := []string{
			"New York, NY", "Los Angeles, CA", "Chicago, IL", "Houston, TX",
			"Phoenix, AZ", "Philadelphia, PA", "San Antonio, TX", "San Diego, CA",
			"Dallas, TX", "San Jose, CA", "Austin, TX", "Jacksonville, FL",
		}
		return randomString(locations)
	}
	return ""
}

func (f *UserFactory) getTimezone() string {
	if val, exists := f.attributes["timezone"]; exists {
		return val.(string)
	}
	timezones := []string{
		"UTC", "America/New_York", "America/Chicago", "America/Denver",
		"America/Los_Angeles", "Europe/London", "Europe/Paris", "Asia/Tokyo",
		"Asia/Shanghai", "Australia/Sydney",
	}
	return randomString(timezones)
}

func (f *UserFactory) getLocale() string {
	if val, exists := f.attributes["locale"]; exists {
		return val.(string)
	}
	locales := []string{"en", "es", "fr", "de", "it", "pt", "ja", "zh", "ko", "ru"}
	return randomString(locales)
}

func (f *UserFactory) getIsActive() bool {
	if val, exists := f.attributes["is_active"]; exists {
		return val.(bool)
	}
	return rand.Float64() < 0.9 // 90% chance of being active
}

func (f *UserFactory) getIsEmailVerified() bool {
	if val, exists := f.attributes["is_email_verified"]; exists {
		return val.(bool)
	}
	return f.getEmailVerifiedAt() != nil
}

func (f *UserFactory) getIsPhoneVerified() bool {
	if val, exists := f.attributes["is_phone_verified"]; exists {
		return val.(bool)
	}
	// Only verified if phone exists
	if f.getPhone() != "" {
		return rand.Float64() < 0.7 // 70% chance of phone being verified
	}
	return false
}

func (f *UserFactory) getTwoFactorEnabled() bool {
	if val, exists := f.attributes["two_factor_enabled"]; exists {
		return val.(bool)
	}
	return rand.Float64() < 0.2 // 20% chance of 2FA being enabled
}

func (f *UserFactory) getTwoFactorSecret() string {
	if val, exists := f.attributes["two_factor_secret"]; exists {
		return val.(string)
	}
	// Only if 2FA is enabled
	if f.getTwoFactorEnabled() {
		return ulid.Make().String()
	}
	return ""
}

func (f *UserFactory) getLastLoginAt() *time.Time {
	if val, exists := f.attributes["last_login_at"]; exists {
		if val == nil {
			return nil
		}
		lastLogin := val.(time.Time)
		return &lastLogin
	}
	// 80% chance of having logged in
	if rand.Float64() < 0.8 {
		lastLogin := time.Now().Add(-time.Duration(rand.Intn(168)) * time.Hour) // Within last week
		return &lastLogin
	}
	return nil
}

func (f *UserFactory) getLastLoginIP() string {
	if val, exists := f.attributes["last_login_ip"]; exists {
		return val.(string)
	}
	// Only if has logged in
	if f.getLastLoginAt() != nil {
		return fmt.Sprintf("192.168.%d.%d", rand.Intn(255), rand.Intn(255))
	}
	return ""
}

func (f *UserFactory) getLoginCount() int {
	if val, exists := f.attributes["login_count"]; exists {
		return val.(int)
	}
	// Only if has logged in
	if f.getLastLoginAt() != nil {
		return rand.Intn(100) + 1
	}
	return 0
}

func (f *UserFactory) getFailedLoginCount() int {
	if val, exists := f.attributes["failed_login_count"]; exists {
		return val.(int)
	}
	return rand.Intn(5) // 0-4 failed attempts
}

func (f *UserFactory) getLockedAt() *time.Time {
	if val, exists := f.attributes["locked_at"]; exists {
		if val == nil {
			return nil
		}
		lockedAt := val.(time.Time)
		return &lockedAt
	}
	// 5% chance of being locked
	if rand.Float64() < 0.05 {
		lockedAt := time.Now().Add(-time.Duration(rand.Intn(168)) * time.Hour)
		return &lockedAt
	}
	return nil
}

func (f *UserFactory) getSettings() map[string]interface{} {
	if val, exists := f.attributes["settings"]; exists {
		return val.(map[string]interface{})
	}
	return map[string]interface{}{
		"theme":         randomString([]string{"light", "dark", "auto"}),
		"language":      randomString([]string{"en", "es", "fr", "de"}),
		"notifications": rand.Float64() < 0.8,
		"newsletter":    rand.Float64() < 0.6,
	}
}

func (f *UserFactory) getMetadata() map[string]interface{} {
	if val, exists := f.attributes["metadata"]; exists {
		return val.(map[string]interface{})
	}
	return map[string]interface{}{
		"source":          randomString([]string{"web", "mobile", "api"}),
		"referrer":        randomString([]string{"google", "facebook", "twitter", "direct"}),
		"registration_ip": fmt.Sprintf("192.168.%d.%d", rand.Intn(255), rand.Intn(255)),
		"user_agent":      "Mozilla/5.0 (compatible; UserFactory/1.0)",
	}
}

func (f *UserFactory) getCreatedBy() string {
	if val, exists := f.attributes["created_by"]; exists {
		return val.(string)
	}
	return ulid.Make().String()
}

func (f *UserFactory) applyCustomAttributes(user *models.User, index int) {
	// Apply sequence functions
	for attr, fn := range f.sequences {
		value := fn(index)
		switch attr {
		case "name":
			user.Name = value.(string)
		case "email":
			user.Email = value.(string)
		}
	}

	// Apply direct attributes
	for attr, value := range f.attributes {
		switch attr {
		case "name":
			user.Name = value.(string)
		case "email":
			user.Email = value.(string)
		case "password":
			user.Password = value.(string)
		case "avatar":
			user.Avatar = value.(string)
		case "is_active":
			user.IsActive = value.(bool)
		case "email_verified_at":
			if value == nil {
				user.EmailVerifiedAt = nil
			} else {
				verifiedAt := value.(time.Time)
				user.EmailVerifiedAt = &verifiedAt
			}
		case "last_login_at":
			if value == nil {
				user.LastLoginAt = nil
			} else {
				lastLogin := value.(time.Time)
				user.LastLoginAt = &lastLogin
			}
		case "remember_token":
			user.RememberToken = value.(string)
		}
	}
}

func (f *UserFactory) applyStates(user *models.User) {
	for _, state := range f.states {
		switch state {
		case "unverified":
			user.EmailVerifiedAt = nil
		case "inactive":
			user.IsActive = false
		case "admin":
			user.Name = "Administrator"
			user.Email = "admin@example.com"
			user.IsActive = true
			now := time.Now()
			user.EmailVerifiedAt = &now
		}
	}
}

// State methods
func (f *UserFactory) Unverified() *UserFactory {
	return f.State("unverified")
}

func (f *UserFactory) Inactive() *UserFactory {
	return f.State("inactive")
}

func (f *UserFactory) Admin() *UserFactory {
	return f.State("admin")
}

// Helper methods
func (f *UserFactory) WithName(name string) *UserFactory {
	return f.With(map[string]interface{}{"name": name})
}

func (f *UserFactory) WithEmail(email string) *UserFactory {
	return f.With(map[string]interface{}{"email": email})
}

func (f *UserFactory) WithPassword(password string) *UserFactory {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return f.With(map[string]interface{}{"password": string(hash)})
}

func (f *UserFactory) SequentialEmails(domain string) *UserFactory {
	return f.Sequence("email", func(index int) interface{} {
		return fmt.Sprintf("user%d@%s", index, domain)
	})
}

func (f *UserFactory) SequentialNames(prefix string) *UserFactory {
	return f.Sequence("name", func(index int) interface{} {
		return fmt.Sprintf("%s%d", prefix, index)
	})
}
