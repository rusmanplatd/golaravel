package models

import (
	"fmt"
	"strings"
	"time"

	"github.com/rusman-plat-d/golaravel/internal/eloquent"
)

// UserWithMutators extends User model to demonstrate mutators and accessors
type UserWithMutators struct {
	User
	*eloquent.WithAttributes
}

// NewUserWithMutators creates a new user with mutators and accessors
func NewUserWithMutators() *UserWithMutators {
	user := &UserWithMutators{
		WithAttributes: eloquent.NewWithAttributes(),
	}
	user.setupMutatorsAndAccessors()
	return user
}

// setupMutatorsAndAccessors configures mutators, accessors, and casts
func (u *UserWithMutators) setupMutatorsAndAccessors() {
	manager := u.GetAttributeManager()

	// Set up casts
	manager.SetCasts(map[string]eloquent.CastType{
		"email_verified_at": eloquent.CastDateTime,
		"last_login_at":     eloquent.CastDateTime,
		"is_active":         eloquent.CastBool,
		"metadata":          eloquent.CastJSON,
		"settings":          eloquent.CastObject,
		"tags":              eloquent.CastArray,
	})

	// Set up mutators
	manager.SetMutator("email", eloquent.LowerCaseMutator)
	manager.SetMutator("name", eloquent.TrimMutator)
	manager.SetMutator("first_name", u.nameCapitalizeMutator)
	manager.SetMutator("last_name", u.nameCapitalizeMutator)

	// Set up accessors
	manager.SetAccessor("full_name", u.getFullNameAccessor)
	manager.SetAccessor("initials", u.getInitialsAccessor)
	manager.SetAccessor("display_name", u.getDisplayNameAccessor)
	manager.SetAccessor("masked_email", u.getMaskedEmailAccessor)
	manager.SetAccessor("formatted_created_at", eloquent.FormatDateAccessor("January 2, 2006"))
}

// Custom mutators

// nameCapitalizeMutator capitalizes the first letter of each word
func (u *UserWithMutators) nameCapitalizeMutator(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		str = strings.TrimSpace(str)
		words := strings.Fields(str)
		for i, word := range words {
			if len(word) > 0 {
				words[i] = strings.ToUpper(word[:1]) + strings.ToLower(word[1:])
			}
		}
		return strings.Join(words, " ")
	}
	return value
}

// Custom accessors

// getFullNameAccessor returns the full name
func (u *UserWithMutators) getFullNameAccessor(value interface{}) interface{} {
	firstName := u.GetRawAttribute("first_name")
	lastName := u.GetRawAttribute("last_name")

	var parts []string
	if firstName != nil {
		if str, ok := firstName.(string); ok && str != "" {
			parts = append(parts, str)
		}
	}
	if lastName != nil {
		if str, ok := lastName.(string); ok && str != "" {
			parts = append(parts, str)
		}
	}

	if len(parts) > 0 {
		return strings.Join(parts, " ")
	}

	// Fallback to name field
	if name := u.GetRawAttribute("name"); name != nil {
		return name
	}

	return ""
}

// getInitialsAccessor returns the user's initials
func (u *UserWithMutators) getInitialsAccessor(value interface{}) interface{} {
	fullName := u.getFullNameAccessor(nil)
	if str, ok := fullName.(string); ok && str != "" {
		words := strings.Fields(str)
		var initials []string
		for _, word := range words {
			if len(word) > 0 {
				initials = append(initials, strings.ToUpper(word[:1]))
			}
		}
		return strings.Join(initials, "")
	}
	return ""
}

// getDisplayNameAccessor returns the display name
func (u *UserWithMutators) getDisplayNameAccessor(value interface{}) interface{} {
	fullName := u.getFullNameAccessor(nil)
	if str, ok := fullName.(string); ok && str != "" {
		return str
	}

	// Fallback to email
	if email := u.GetRawAttribute("email"); email != nil {
		if str, ok := email.(string); ok && str != "" {
			return str
		}
	}

	return "Unknown User"
}

// getMaskedEmailAccessor returns a masked email for privacy
func (u *UserWithMutators) getMaskedEmailAccessor(value interface{}) interface{} {
	if email := u.GetRawAttribute("email"); email != nil {
		if str, ok := email.(string); ok && str != "" {
			parts := strings.Split(str, "@")
			if len(parts) == 2 {
				username := parts[0]
				domain := parts[1]

				if len(username) <= 2 {
					return str // Don't mask very short usernames
				}

				maskedUsername := username[:1] + strings.Repeat("*", len(username)-2) + username[len(username)-1:]
				return maskedUsername + "@" + domain
			}
		}
	}
	return ""
}

// Laravel-style attribute methods (these would be auto-registered)

// GetFirstNameAttribute demonstrates a Laravel-style accessor
func (u *UserWithMutators) GetFirstNameAttribute(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.Title(strings.ToLower(str))
	}
	return value
}

// SetFirstNameAttribute demonstrates a Laravel-style mutator
func (u *UserWithMutators) SetFirstNameAttribute(value interface{}) interface{} {
	if str, ok := value.(string); ok {
		return strings.TrimSpace(str)
	}
	return value
}

// GetAvatarUrlAttribute demonstrates a computed attribute
func (u *UserWithMutators) GetAvatarUrlAttribute(value interface{}) interface{} {
	if avatar := u.GetRawAttribute("avatar"); avatar != nil {
		if str, ok := avatar.(string); ok && str != "" {
			// If it's already a full URL, return as is
			if strings.HasPrefix(str, "http") {
				return str
			}
			// Otherwise, prepend the base URL
			return fmt.Sprintf("https://example.com/avatars/%s", str)
		}
	}

	// Return a default avatar based on initials
	initials := u.GetAttribute("initials")
	if str, ok := initials.(string); ok && str != "" {
		return fmt.Sprintf("https://ui-avatars.com/api/?name=%s&background=random", str)
	}

	return "https://ui-avatars.com/api/?name=?&background=cccccc"
}

// GetStatusBadgeAttribute demonstrates a computed attribute for UI
func (u *UserWithMutators) GetStatusBadgeAttribute(value interface{}) interface{} {
	isActive := u.GetAttribute("is_active")
	if active, ok := isActive.(bool); ok {
		if active {
			return map[string]interface{}{
				"text":  "Active",
				"color": "green",
				"icon":  "check-circle",
			}
		}
	}

	return map[string]interface{}{
		"text":  "Inactive",
		"color": "red",
		"icon":  "x-circle",
	}
}

// GetLastSeenAttribute demonstrates a relative time accessor
func (u *UserWithMutators) GetLastSeenAttribute(value interface{}) interface{} {
	if lastLogin := u.GetRawAttribute("last_login_at"); lastLogin != nil {
		if t, ok := lastLogin.(time.Time); ok && !t.IsZero() {
			now := time.Now()
			diff := now.Sub(t)

			switch {
			case diff < time.Minute:
				return "Just now"
			case diff < time.Hour:
				minutes := int(diff.Minutes())
				if minutes == 1 {
					return "1 minute ago"
				}
				return fmt.Sprintf("%d minutes ago", minutes)
			case diff < 24*time.Hour:
				hours := int(diff.Hours())
				if hours == 1 {
					return "1 hour ago"
				}
				return fmt.Sprintf("%d hours ago", hours)
			case diff < 7*24*time.Hour:
				days := int(diff.Hours() / 24)
				if days == 1 {
					return "1 day ago"
				}
				return fmt.Sprintf("%d days ago", days)
			default:
				return t.Format("January 2, 2006")
			}
		}
	}

	return "Never"
}

// SetPasswordAttribute demonstrates a mutator for sensitive data
func (u *UserWithMutators) SetPasswordAttribute(value interface{}) interface{} {
	if str, ok := value.(string); ok && str != "" {
		// In a real implementation, this would hash the password
		// For now, just ensure it's not empty
		if len(str) < 8 {
			// Could throw an error or set a validation flag
			return str // Return as-is for now
		}
		// Hash the password (placeholder)
		return str
	}
	return value
}

// Example usage methods

// DemonstrateUsage shows how to use the mutators and accessors
func (u *UserWithMutators) DemonstrateUsage() {
	// Set attributes (mutators will be applied)
	u.SetAttribute("email", "  JOHN.DOE@EXAMPLE.COM  ")
	u.SetAttribute("first_name", "john")
	u.SetAttribute("last_name", "doe")
	u.SetAttribute("is_active", "true")
	u.SetAttribute("metadata", map[string]interface{}{
		"preferences": map[string]interface{}{
			"theme": "dark",
			"lang":  "en",
		},
	})

	// Get attributes (accessors will be applied)
	email := u.GetAttribute("email")          // "john.doe@example.com" (lowercased)
	firstName := u.GetAttribute("first_name") // "John" (capitalized)
	lastName := u.GetAttribute("last_name")   // "Doe" (capitalized)
	fullName := u.GetAttribute("full_name")   // "John Doe" (computed)
	initials := u.GetAttribute("initials")    // "JD" (computed)
	isActive := u.GetAttribute("is_active")   // true (cast to bool)

	fmt.Printf("Email: %v\n", email)
	fmt.Printf("First Name: %v\n", firstName)
	fmt.Printf("Last Name: %v\n", lastName)
	fmt.Printf("Full Name: %v\n", fullName)
	fmt.Printf("Initials: %v\n", initials)
	fmt.Printf("Is Active: %v\n", isActive)
}

// ToJSON returns the model as JSON with all accessors applied
func (u *UserWithMutators) ToJSON() map[string]interface{} {
	result := u.GetAttributes()

	// Add computed attributes
	result["full_name"] = u.GetAttribute("full_name")
	result["initials"] = u.GetAttribute("initials")
	result["display_name"] = u.GetAttribute("display_name")
	result["masked_email"] = u.GetAttribute("masked_email")
	result["avatar_url"] = u.GetAttribute("avatar_url")
	result["status_badge"] = u.GetAttribute("status_badge")
	result["last_seen"] = u.GetAttribute("last_seen")

	return result
}
