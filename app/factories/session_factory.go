package factories

import (
	"math/rand"
	"time"

	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"

	"github.com/rusman-plat-d/golaravel/app/models"
)

// SessionFactory creates session instances for testing
type SessionFactory struct {
	db     *gorm.DB
	count  int
	states map[string]interface{}
}

// NewSessionFactory creates a new session factory
func NewSessionFactory(db *gorm.DB) *SessionFactory {
	return &SessionFactory{
		db:     db,
		count:  1,
		states: make(map[string]interface{}),
	}
}

// Count sets the number of sessions to create
func (f *SessionFactory) Count(count int) *SessionFactory {
	f.count = count
	return f
}

// Create generates session instances
func (f *SessionFactory) Create() []*models.Session {
	sessions := make([]*models.Session, f.count)

	for i := 0; i < f.count; i++ {
		sessions[i] = f.makeSession()
	}

	return sessions
}

// makeSession creates a single session instance
func (f *SessionFactory) makeSession() *models.Session {
	now := time.Now()

	session := &models.Session{
		BaseModel: models.BaseModel{
			ID:        ulid.Make().String(),
			CreatedAt: now,
			UpdatedAt: now,
		},
		UserID:       f.getUserID(),
		Token:        f.generateSessionToken(),
		IPAddress:    f.getRandomIP(),
		UserAgent:    f.getRandomUserAgent(),
		Status:       models.SessionStatusActive,
		LastActivity: now,
		ExpiresAt:    now.Add(24 * time.Hour),
		Data:         f.getSessionData(),
	}

	// Apply states
	f.applyStates(session)

	return session
}

// getUserID returns a user ID for the session
func (f *SessionFactory) getUserID() string {
	// Try to get from state first
	if userID, exists := f.states["user_id"]; exists {
		return userID.(string)
	}

	// Generate random user ID
	return ulid.Make().String()
}

// generateSessionToken generates a session token
func (f *SessionFactory) generateSessionToken() string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	token := make([]byte, 64)
	for i := range token {
		token[i] = charset[rand.Intn(len(charset))]
	}
	return string(token)
}

// getRandomIP returns a random IP address
func (f *SessionFactory) getRandomIP() string {
	ips := []string{
		"192.168.1.1",
		"10.0.0.1",
		"172.16.0.1",
		"203.0.113.1",
		"198.51.100.1",
		"127.0.0.1",
		"::1",
		"2001:db8::1",
	}
	return ips[rand.Intn(len(ips))]
}

// getRandomUserAgent returns a random user agent
func (f *SessionFactory) getRandomUserAgent() string {
	userAgents := []string{
		"Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Mobile/15E148 Safari/604.1",
		"Mozilla/5.0 (iPad; CPU OS 14_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Mobile/15E148 Safari/604.1",
		"Mozilla/5.0 (Android 11; Mobile; rv:89.0) Gecko/89.0 Firefox/89.0",
	}
	return userAgents[rand.Intn(len(userAgents))]
}

// getSessionData returns session data
func (f *SessionFactory) getSessionData() map[string]interface{} {
	return map[string]interface{}{
		"login_time":   time.Now().Unix(),
		"login_method": "password",
		"remember_me":  rand.Intn(2) == 1,
		"device_type":  f.getRandomDeviceType(),
		"browser":      f.getRandomBrowser(),
		"os":           f.getRandomOS(),
	}
}

// getRandomDeviceType returns a random device type
func (f *SessionFactory) getRandomDeviceType() string {
	types := []string{"desktop", "mobile", "tablet"}
	return types[rand.Intn(len(types))]
}

// getRandomBrowser returns a random browser
func (f *SessionFactory) getRandomBrowser() string {
	browsers := []string{"Chrome", "Firefox", "Safari", "Edge", "Opera"}
	return browsers[rand.Intn(len(browsers))]
}

// getRandomOS returns a random operating system
func (f *SessionFactory) getRandomOS() string {
	systems := []string{"Windows", "macOS", "Linux", "iOS", "Android"}
	return systems[rand.Intn(len(systems))]
}

// applyStates applies factory states to the session
func (f *SessionFactory) applyStates(session *models.Session) {
	for state, value := range f.states {
		switch state {
		case "expired":
			if value.(bool) {
				session.ExpiresAt = time.Now().Add(-1 * time.Hour)
				session.Status = models.SessionStatusExpired
			}
		case "active":
			if value.(bool) {
				session.Status = models.SessionStatusActive
				session.ExpiresAt = time.Now().Add(24 * time.Hour)
			}
		case "inactive":
			if value.(bool) {
				session.Status = models.SessionStatusExpired
				session.LastActivity = time.Now().Add(-2 * time.Hour)
			}
		case "mobile":
			if value.(bool) {
				session.UserAgent = "Mozilla/5.0 (iPhone; CPU iPhone OS 14_6 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/14.1.1 Mobile/15E148 Safari/604.1"
				session.DeviceType = "mobile"
				session.Platform = "iOS"
				session.Browser = "Safari"
				if session.Data == nil {
					session.Data = make(map[string]interface{})
				}
				session.Data["device_type"] = "mobile"
				session.Data["browser"] = "Safari"
				session.Data["os"] = "iOS"
			}
		case "desktop":
			if value.(bool) {
				session.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/91.0.4472.124 Safari/537.36"
				session.DeviceType = "desktop"
				session.Platform = "Windows"
				session.Browser = "Chrome"
				if session.Data == nil {
					session.Data = make(map[string]interface{})
				}
				session.Data["device_type"] = "desktop"
				session.Data["browser"] = "Chrome"
				session.Data["os"] = "Windows"
			}
		case "long_session":
			if value.(bool) {
				session.ExpiresAt = time.Now().Add(30 * 24 * time.Hour) // 30 days
				session.IsRemembered = true
				if session.Data == nil {
					session.Data = make(map[string]interface{})
				}
				session.Data["remember_me"] = true
			}
		case "suspicious":
			if value.(bool) {
				session.IPAddress = "1.2.3.4" // Suspicious IP
				session.UserAgent = "curl/7.68.0"
				if session.Data == nil {
					session.Data = make(map[string]interface{})
				}
				session.Data["suspicious"] = true
			}
		}
	}
}

// State methods
func (f *SessionFactory) Expired() *SessionFactory {
	f.states["expired"] = true
	return f
}

func (f *SessionFactory) Active() *SessionFactory {
	f.states["active"] = true
	return f
}

func (f *SessionFactory) Inactive() *SessionFactory {
	f.states["inactive"] = true
	return f
}

func (f *SessionFactory) Mobile() *SessionFactory {
	f.states["mobile"] = true
	return f
}

func (f *SessionFactory) Desktop() *SessionFactory {
	f.states["desktop"] = true
	return f
}

func (f *SessionFactory) LongSession() *SessionFactory {
	f.states["long_session"] = true
	return f
}

func (f *SessionFactory) Suspicious() *SessionFactory {
	f.states["suspicious"] = true
	return f
}

func (f *SessionFactory) ForUser(userID string) *SessionFactory {
	f.states["user_id"] = userID
	return f
}

func (f *SessionFactory) WithIP(ip string) *SessionFactory {
	f.states["ip_address"] = ip
	return f
}

func (f *SessionFactory) WithUserAgent(userAgent string) *SessionFactory {
	f.states["user_agent"] = userAgent
	return f
}

func (f *SessionFactory) Sequence(field string, values []interface{}) *SessionFactory {
	f.states[field+"_sequence"] = values
	return f
}

// CreateAndSave creates and saves sessions to the database
func (f *SessionFactory) CreateAndSave() []*models.Session {
	sessions := f.Create()

	for _, session := range sessions {
		f.db.Create(session)
	}

	return sessions
}

// Make creates a single session instance
func (f *SessionFactory) Make() *models.Session {
	oldCount := f.count
	f.count = 1
	sessions := f.Create()
	f.count = oldCount
	return sessions[0]
}

// MakeAndSave creates and saves a single session
func (f *SessionFactory) MakeAndSave() *models.Session {
	session := f.Make()
	f.db.Create(session)
	return session
}
