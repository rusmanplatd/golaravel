package session

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rusman-plat-d/golaravel/internal/logger"
	"gorm.io/gorm"
)

// SessionData represents session data
type SessionData struct {
	ID        string                 `json:"id"`
	Data      map[string]interface{} `json:"data"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
	ExpiresAt time.Time              `json:"expires_at"`
	IPAddress string                 `json:"ip_address"`
	UserAgent string                 `json:"user_agent"`
	UserID    string                 `json:"user_id,omitempty"`
}

// IsExpired checks if the session is expired
func (s *SessionData) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// Touch updates the session's last activity time
func (s *SessionData) Touch(lifetime time.Duration) {
	s.UpdatedAt = time.Now()
	s.ExpiresAt = s.UpdatedAt.Add(lifetime)
}

// Store interface for session storage
type Store interface {
	Get(ctx context.Context, id string) (*SessionData, error)
	Put(ctx context.Context, id string, data *SessionData) error
	Delete(ctx context.Context, id string) error
	Exists(ctx context.Context, id string) bool
	GC(ctx context.Context) error
	All(ctx context.Context) (map[string]*SessionData, error)
	Flush(ctx context.Context) error
}

// Session represents a user session
type Session struct {
	id       string
	data     map[string]interface{}
	store    Store
	started  bool
	lifetime time.Duration
	logger   logger.Logger
}

// NewSession creates a new session
func NewSession(store Store, lifetime time.Duration, logger logger.Logger) *Session {
	return &Session{
		data:     make(map[string]interface{}),
		store:    store,
		lifetime: lifetime,
		logger:   logger,
	}
}

// Start starts the session
func (s *Session) Start(ctx context.Context, id string) error {
	if s.started {
		return nil
	}

	s.id = id
	if s.id == "" {
		s.id = s.generateID()
	}

	// Load existing session data
	if sessionData, err := s.store.Get(ctx, s.id); err == nil && sessionData != nil {
		if !sessionData.IsExpired() {
			s.data = sessionData.Data
			// Touch the session to extend its lifetime
			sessionData.Touch(s.lifetime)
			s.store.Put(ctx, s.id, sessionData)
		}
	}

	s.started = true
	return nil
}

// ID returns the session ID
func (s *Session) ID() string {
	return s.id
}

// Get retrieves a value from the session
func (s *Session) Get(key string) interface{} {
	return s.data[key]
}

// GetString retrieves a string value from the session
func (s *Session) GetString(key string) string {
	if val, ok := s.data[key].(string); ok {
		return val
	}
	return ""
}

// GetInt retrieves an int value from the session
func (s *Session) GetInt(key string) int {
	if val, ok := s.data[key].(int); ok {
		return val
	}
	return 0
}

// GetBool retrieves a bool value from the session
func (s *Session) GetBool(key string) bool {
	if val, ok := s.data[key].(bool); ok {
		return val
	}
	return false
}

// GetFloat retrieves a float64 value from the session
func (s *Session) GetFloat(key string) float64 {
	if val, ok := s.data[key].(float64); ok {
		return val
	}
	// Try to convert from other numeric types
	if val, ok := s.data[key].(float32); ok {
		return float64(val)
	}
	if val, ok := s.data[key].(int); ok {
		return float64(val)
	}
	if val, ok := s.data[key].(int64); ok {
		return float64(val)
	}
	return 0.0
}

// Put stores a value in the session
func (s *Session) Put(key string, value interface{}) {
	s.data[key] = value
}

// Has checks if a key exists in the session
func (s *Session) Has(key string) bool {
	_, exists := s.data[key]
	return exists
}

// Remove removes a key from the session
func (s *Session) Remove(key string) {
	delete(s.data, key)
}

// Forget removes multiple keys from the session
func (s *Session) Forget(keys ...string) {
	for _, key := range keys {
		delete(s.data, key)
	}
}

// Flush removes all data from the session
func (s *Session) Flush() {
	s.data = make(map[string]interface{})
}

// Flash stores a value that will be available for the next request only
func (s *Session) Flash(key string, value interface{}) {
	s.data["_flash."+key] = value
}

// GetFlash retrieves and removes a flash value
func (s *Session) GetFlash(key string) interface{} {
	flashKey := "_flash." + key
	value := s.data[flashKey]
	delete(s.data, flashKey)
	return value
}

// GetFlashString retrieves and removes a flash string value
func (s *Session) GetFlashString(key string) string {
	if val, ok := s.GetFlash(key).(string); ok {
		return val
	}
	return ""
}

// HasFlash checks if a flash key exists
func (s *Session) HasFlash(key string) bool {
	_, exists := s.data["_flash."+key]
	return exists
}

// KeepFlash keeps flash data for another request
func (s *Session) KeepFlash(keys ...string) {
	for _, key := range keys {
		flashKey := "_flash." + key
		if value, exists := s.data[flashKey]; exists {
			s.data["_new_flash."+key] = value
		}
	}
}

// Reflash keeps all flash data for another request
func (s *Session) Reflash() {
	for key, value := range s.data {
		if len(key) > 7 && key[:7] == "_flash." {
			newKey := "_new_flash." + key[7:]
			s.data[newKey] = value
		}
	}
}

// All returns all session data
func (s *Session) All() map[string]interface{} {
	result := make(map[string]interface{})
	for key, value := range s.data {
		result[key] = value
	}
	return result
}

// Save saves the session data to storage
func (s *Session) Save(ctx context.Context, c *gin.Context) error {
	if !s.started {
		return fmt.Errorf("session not started")
	}

	// Move new flash data to flash data
	for key, value := range s.data {
		if len(key) > 11 && key[:11] == "_new_flash." {
			flashKey := "_flash." + key[11:]
			s.data[flashKey] = value
			delete(s.data, key)
		}
	}

	sessionData := &SessionData{
		ID:        s.id,
		Data:      s.data,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ExpiresAt: time.Now().Add(s.lifetime),
		IPAddress: c.ClientIP(),
		UserAgent: c.GetHeader("User-Agent"),
	}

	// Set user ID if available
	if userID, exists := c.Get("user_id"); exists {
		if userIDStr, ok := userID.(string); ok {
			sessionData.UserID = userIDStr
		}
	}

	return s.store.Put(ctx, s.id, sessionData)
}

// Destroy destroys the session
func (s *Session) Destroy(ctx context.Context) error {
	if !s.started {
		return nil
	}

	s.data = make(map[string]interface{})
	s.started = false
	return s.store.Delete(ctx, s.id)
}

// Regenerate regenerates the session ID
func (s *Session) Regenerate(ctx context.Context, destroy bool) error {
	if !s.started {
		return fmt.Errorf("session not started")
	}

	oldID := s.id
	s.id = s.generateID()

	if destroy {
		s.store.Delete(ctx, oldID)
	}

	return nil
}

// generateID generates a new session ID
func (s *Session) generateID() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// SetID sets the session ID
func (s *Session) SetID(id string) error {
	if s.started {
		return fmt.Errorf("cannot set ID on started session")
	}
	s.id = id
	return nil
}

// IsStarted returns whether the session is started
func (s *Session) IsStarted() bool {
	return s.started
}

// FlashNow stores a value that will be available for the current request only
func (s *Session) FlashNow(key string, value interface{}) {
	s.data["_flash_now."+key] = value
}

// GetFlashData returns all flash data
func (s *Session) GetFlashData() map[string]interface{} {
	result := make(map[string]interface{})

	// Get regular flash data
	for key, value := range s.data {
		if len(key) > 7 && key[:7] == "_flash." {
			result[key[7:]] = value
		}
	}

	// Get flash now data
	for key, value := range s.data {
		if len(key) > 11 && key[:11] == "_flash_now." {
			result[key[11:]] = value
		}
	}

	return result
}

// Manager manages sessions
type Manager struct {
	store    Store
	lifetime time.Duration
	logger   logger.Logger
	config   Config
}

// Config represents session configuration
type Config struct {
	Driver     string        `mapstructure:"driver"`
	Lifetime   time.Duration `mapstructure:"lifetime"`
	Encrypt    bool          `mapstructure:"encrypt"`
	CookieName string        `mapstructure:"cookie_name"`
	CookiePath string        `mapstructure:"cookie_path"`
	Domain     string        `mapstructure:"domain"`
	Secure     bool          `mapstructure:"secure"`
	HttpOnly   bool          `mapstructure:"http_only"`
	SameSite   string        `mapstructure:"same_site"`
	Files      FileConfig    `mapstructure:"files"`
	Database   DBConfig      `mapstructure:"database"`
	Redis      RedisConfig   `mapstructure:"redis"`
}

// FileConfig represents file session configuration
type FileConfig struct {
	Path string `mapstructure:"path"`
}

// DBConfig represents database session configuration
type DBConfig struct {
	Connection string `mapstructure:"connection"`
	Table      string `mapstructure:"table"`
}

// RedisConfig represents Redis session configuration
type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     string `mapstructure:"port"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

// NewManager creates a new session manager
func NewManager(store Store, config Config, logger logger.Logger) *Manager {
	if config.Lifetime == 0 {
		config.Lifetime = 2 * time.Hour
	}
	if config.CookieName == "" {
		config.CookieName = "golaravel_session"
	}

	return &Manager{
		store:    store,
		lifetime: config.Lifetime,
		logger:   logger,
		config:   config,
	}
}

// StartSession starts a session for the given context
func (m *Manager) StartSession(ctx context.Context, c *gin.Context) (*Session, error) {
	// Get session ID from cookie
	sessionID, err := c.Cookie(m.config.CookieName)
	if err != nil {
		sessionID = ""
	}

	session := NewSession(m.store, m.lifetime, m.logger)
	if err := session.Start(ctx, sessionID); err != nil {
		return nil, err
	}

	// Set session cookie
	c.SetCookie(
		m.config.CookieName,
		session.ID(),
		int(m.lifetime.Seconds()),
		m.config.CookiePath,
		m.config.Domain,
		m.config.Secure,
		m.config.HttpOnly,
	)

	return session, nil
}

// GC performs garbage collection on expired sessions
func (m *Manager) GC(ctx context.Context) error {
	return m.store.GC(ctx)
}

// MemoryStore implements session storage in memory
type MemoryStore struct {
	sessions map[string]*SessionData
	mutex    sync.RWMutex
}

// NewMemoryStore creates a new memory store
func NewMemoryStore() Store {
	return &MemoryStore{
		sessions: make(map[string]*SessionData),
	}
}

// Get retrieves session data
func (s *MemoryStore) Get(ctx context.Context, id string) (*SessionData, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if data, exists := s.sessions[id]; exists {
		if !data.IsExpired() {
			return data, nil
		}
		// Clean up expired session
		delete(s.sessions, id)
	}

	return nil, fmt.Errorf("session not found")
}

// Put stores session data
func (s *MemoryStore) Put(ctx context.Context, id string, data *SessionData) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.sessions[id] = data
	return nil
}

// Delete removes session data
func (s *MemoryStore) Delete(ctx context.Context, id string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	delete(s.sessions, id)
	return nil
}

// Exists checks if session exists
func (s *MemoryStore) Exists(ctx context.Context, id string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	if data, exists := s.sessions[id]; exists {
		return !data.IsExpired()
	}
	return false
}

// GC performs garbage collection
func (s *MemoryStore) GC(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	for id, data := range s.sessions {
		if data.IsExpired() {
			delete(s.sessions, id)
		}
	}

	return nil
}

// All returns all sessions
func (s *MemoryStore) All(ctx context.Context) (map[string]*SessionData, error) {
	s.mutex.RLock()
	defer s.mutex.RUnlock()

	result := make(map[string]*SessionData)
	for id, data := range s.sessions {
		if !data.IsExpired() {
			result[id] = data
		}
	}

	return result, nil
}

// Flush removes all sessions
func (s *MemoryStore) Flush(ctx context.Context) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	s.sessions = make(map[string]*SessionData)
	return nil
}

// FileStore implements file-based session storage
type FileStore struct {
	path   string
	mutex  sync.RWMutex
	logger logger.Logger
}

// NewFileStore creates a new file-based session store
func NewFileStore(path string, logger logger.Logger) (Store, error) {
	// Create directory if it doesn't exist
	if err := os.MkdirAll(path, 0755); err != nil {
		return nil, fmt.Errorf("failed to create session directory: %w", err)
	}

	return &FileStore{
		path:   path,
		logger: logger,
	}, nil
}

// Get retrieves session data from file
func (fs *FileStore) Get(ctx context.Context, id string) (*SessionData, error) {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	filePath := filepath.Join(fs.path, id+".json")

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("failed to read session file: %w", err)
	}

	var sessionData SessionData
	if err := json.Unmarshal(data, &sessionData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session data: %w", err)
	}

	return &sessionData, nil
}

// Put stores session data to file
func (fs *FileStore) Put(ctx context.Context, id string, data *SessionData) error {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	filePath := filepath.Join(fs.path, id+".json")

	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	if err := os.WriteFile(filePath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	return nil
}

// Delete removes session data from file
func (fs *FileStore) Delete(ctx context.Context, id string) error {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	filePath := filepath.Join(fs.path, id+".json")

	if err := os.Remove(filePath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete session file: %w", err)
	}

	return nil
}

// Exists checks if session exists in file
func (fs *FileStore) Exists(ctx context.Context, id string) bool {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	filePath := filepath.Join(fs.path, id+".json")
	_, err := os.Stat(filePath)
	return err == nil
}

// GC performs garbage collection on file sessions
func (fs *FileStore) GC(ctx context.Context) error {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	entries, err := os.ReadDir(fs.path)
	if err != nil {
		return fmt.Errorf("failed to read session directory: %w", err)
	}

	cutoff := time.Now()

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(fs.path, entry.Name())

		// Read session data to check expiration
		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		var sessionData SessionData
		if err := json.Unmarshal(data, &sessionData); err != nil {
			continue
		}

		if sessionData.ExpiresAt.Before(cutoff) {
			if err := os.Remove(filePath); err != nil {
				fs.logger.Error("Failed to remove expired session file",
					logger.String("file", filePath),
					logger.Any("error", err))
			}
		}
	}

	return nil
}

// All returns all sessions from files
func (fs *FileStore) All(ctx context.Context) (map[string]*SessionData, error) {
	fs.mutex.RLock()
	defer fs.mutex.RUnlock()

	sessions := make(map[string]*SessionData)

	entries, err := os.ReadDir(fs.path)
	if err != nil {
		return nil, fmt.Errorf("failed to read session directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}

		sessionID := strings.TrimSuffix(entry.Name(), ".json")
		filePath := filepath.Join(fs.path, entry.Name())

		data, err := os.ReadFile(filePath)
		if err != nil {
			continue
		}

		var sessionData SessionData
		if err := json.Unmarshal(data, &sessionData); err != nil {
			continue
		}

		sessions[sessionID] = &sessionData
	}

	return sessions, nil
}

// Flush removes all session files
func (fs *FileStore) Flush(ctx context.Context) error {
	fs.mutex.Lock()
	defer fs.mutex.Unlock()

	entries, err := os.ReadDir(fs.path)
	if err != nil {
		return fmt.Errorf("failed to read session directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(fs.path, entry.Name())
		if err := os.Remove(filePath); err != nil {
			fs.logger.Error("Failed to remove session file",
				logger.String("file", filePath),
				logger.Any("error", err))
		}
	}

	return nil
}

// DatabaseStore implements database-based session storage
type DatabaseStore struct {
	db     *gorm.DB
	table  string
	logger logger.Logger
}

// SessionModel represents the session table structure
type SessionModel struct {
	ID           string    `json:"id" gorm:"primaryKey;type:varchar(255)"`
	UserID       string    `json:"user_id" gorm:"type:char(26);index"`
	IPAddress    string    `json:"ip_address" gorm:"type:varchar(45)"`
	UserAgent    string    `json:"user_agent" gorm:"type:text"`
	Payload      string    `json:"payload" gorm:"type:text"`
	LastActivity time.Time `json:"last_activity" gorm:"index"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	ExpiresAt    time.Time `json:"expires_at" gorm:"index"`
}

// TableName returns the table name for sessions
func (SessionModel) TableName() string {
	return "sessions"
}

// NewDatabaseStore creates a new database-based session store
func NewDatabaseStore(db *gorm.DB, table string, logger logger.Logger) (Store, error) {
	store := &DatabaseStore{
		db:     db,
		table:  table,
		logger: logger,
	}

	// Auto-migrate session table
	if err := db.AutoMigrate(&SessionModel{}); err != nil {
		return nil, fmt.Errorf("failed to migrate session table: %w", err)
	}

	return store, nil
}

// Get retrieves session data from database
func (ds *DatabaseStore) Get(ctx context.Context, id string) (*SessionData, error) {
	var session SessionModel

	if err := ds.db.WithContext(ctx).Where("id = ?", id).First(&session).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var data map[string]interface{}
	if err := json.Unmarshal([]byte(session.Payload), &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal session payload: %w", err)
	}

	return &SessionData{
		ID:        session.ID,
		Data:      data,
		UserID:    session.UserID,
		IPAddress: session.IPAddress,
		UserAgent: session.UserAgent,
		CreatedAt: session.CreatedAt,
		UpdatedAt: session.UpdatedAt,
		ExpiresAt: session.ExpiresAt,
	}, nil
}

// Put stores session data to database
func (ds *DatabaseStore) Put(ctx context.Context, id string, data *SessionData) error {
	payload, err := json.Marshal(data.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	session := SessionModel{
		ID:           id,
		UserID:       data.UserID,
		IPAddress:    data.IPAddress,
		UserAgent:    data.UserAgent,
		Payload:      string(payload),
		LastActivity: data.UpdatedAt,
		UpdatedAt:    time.Now(),
		ExpiresAt:    data.ExpiresAt,
	}

	// Use UPSERT operation
	if err := ds.db.WithContext(ctx).Save(&session).Error; err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	return nil
}

// Delete removes session data from database
func (ds *DatabaseStore) Delete(ctx context.Context, id string) error {
	if err := ds.db.WithContext(ctx).Delete(&SessionModel{}, "id = ?", id).Error; err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}
	return nil
}

// Exists checks if session exists in database
func (ds *DatabaseStore) Exists(ctx context.Context, id string) bool {
	var count int64
	ds.db.WithContext(ctx).Model(&SessionModel{}).Where("id = ?", id).Count(&count)
	return count > 0
}

// GC performs garbage collection on database sessions
func (ds *DatabaseStore) GC(ctx context.Context) error {
	cutoff := time.Now()

	if err := ds.db.WithContext(ctx).Where("expires_at < ?", cutoff).Delete(&SessionModel{}).Error; err != nil {
		return fmt.Errorf("failed to garbage collect sessions: %w", err)
	}

	return nil
}

// All returns all sessions from database
func (ds *DatabaseStore) All(ctx context.Context) (map[string]*SessionData, error) {
	var sessions []SessionModel

	if err := ds.db.WithContext(ctx).Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("failed to get all sessions: %w", err)
	}

	result := make(map[string]*SessionData)

	for _, session := range sessions {
		var data map[string]interface{}
		if err := json.Unmarshal([]byte(session.Payload), &data); err != nil {
			ds.logger.Error("Failed to unmarshal session payload",
				logger.String("session_id", session.ID),
				logger.Any("error", err))
			continue
		}

		result[session.ID] = &SessionData{
			ID:        session.ID,
			Data:      data,
			UserID:    session.UserID,
			IPAddress: session.IPAddress,
			UserAgent: session.UserAgent,
			CreatedAt: session.CreatedAt,
			UpdatedAt: session.UpdatedAt,
			ExpiresAt: session.ExpiresAt,
		}
	}

	return result, nil
}

// Flush removes all sessions from database
func (ds *DatabaseStore) Flush(ctx context.Context) error {
	if err := ds.db.WithContext(ctx).Where("1 = 1").Delete(&SessionModel{}).Error; err != nil {
		return fmt.Errorf("failed to flush sessions: %w", err)
	}
	return nil
}

// GetName returns the session name
func (m *Manager) GetName() string {
	return m.config.CookieName
}

// SetName sets the session name
func (m *Manager) SetName(name string) {
	m.config.CookieName = name
}

// GetHandler returns the session handler name
func (m *Manager) GetHandler() string {
	return m.config.Driver
}

// GetConfig returns session configuration as map
func (m *Manager) GetConfig() map[string]interface{} {
	config := make(map[string]interface{})
	config["driver"] = m.config.Driver
	config["lifetime"] = m.config.Lifetime
	config["encrypt"] = m.config.Encrypt
	config["cookie_name"] = m.config.CookieName
	config["cookie_path"] = m.config.CookiePath
	config["domain"] = m.config.Domain
	config["secure"] = m.config.Secure
	config["http_only"] = m.config.HttpOnly
	config["same_site"] = m.config.SameSite
	return config
}

// CreateStore creates a session store based on configuration
func CreateStore(config Config, logger logger.Logger) (Store, error) {
	switch config.Driver {
	case "memory":
		return NewMemoryStore(), nil
	case "file":
		return NewFileStore(config.Files.Path, logger)
	case "database":
		return nil, fmt.Errorf("database session store requires a database connection, use CreateStoreWithDB instead")
	default:
		return nil, fmt.Errorf("unsupported session driver: %s", config.Driver)
	}
}

// CreateStoreWithDB creates a session store with database connection
func CreateStoreWithDB(config Config, db *gorm.DB, logger logger.Logger) (Store, error) {
	switch config.Driver {
	case "memory":
		return NewMemoryStore(), nil
	case "file":
		return NewFileStore(config.Files.Path, logger)
	case "database":
		if db == nil {
			return nil, fmt.Errorf("database connection is required for database session driver")
		}
		table := config.Database.Table
		if table == "" {
			table = "sessions"
		}
		return NewDatabaseStore(db, table, logger)
	default:
		return nil, fmt.Errorf("unsupported session driver: %s", config.Driver)
	}
}
