package config

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/spf13/viper"
)

// ConfigManager provides Laravel-like configuration management
type ConfigManager struct {
	config *Config
	viper  *viper.Viper
	cache  ConfigCache
	mu     sync.RWMutex
}

// ConfigCache interface for configuration caching
type ConfigCache interface {
	Get(key string) (interface{}, bool)
	Set(key string, value interface{}, ttl time.Duration)
	Delete(key string)
	Clear()
	Has(key string) bool
}

// MemoryConfigCache provides in-memory configuration caching
type MemoryConfigCache struct {
	items map[string]*cacheItem
	mu    sync.RWMutex
}

type cacheItem struct {
	value     interface{}
	expiresAt time.Time
}

// NewConfigManager creates a new configuration manager
func NewConfigManager() *ConfigManager {
	return &ConfigManager{
		viper: viper.New(),
		cache: NewMemoryConfigCache(),
	}
}

// NewMemoryConfigCache creates a new memory configuration cache
func NewMemoryConfigCache() *MemoryConfigCache {
	cache := &MemoryConfigCache{
		items: make(map[string]*cacheItem),
	}
	// Start cleanup goroutine
	go cache.cleanup()
	return cache
}

// Config holds all configuration for the application
type Config struct {
	App          AppConfig          `mapstructure:"app"`
	Database     DatabaseConfig     `mapstructure:"database"`
	Cache        CacheConfig        `mapstructure:"cache"`
	Mail         MailConfig         `mapstructure:"mail"`
	JWT          JWTConfig          `mapstructure:"jwt"`
	OAuth        OAuthConfig        `mapstructure:"oauth"`
	Queue        QueueConfig        `mapstructure:"queue"`
	Log          LogConfig          `mapstructure:"log"`
	Storage      StorageConfig      `mapstructure:"storage"`
	Session      SessionConfig      `mapstructure:"session"`
	Broadcasting BroadcastingConfig `mapstructure:"broadcasting"`
	Localization LocalizationConfig `mapstructure:"localization"`
	View         ViewConfig         `mapstructure:"view"`
	Security     SecurityConfig     `mapstructure:"security"`
}

// AppConfig holds application-specific configuration
type AppConfig struct {
	Name           string `mapstructure:"name"`
	Env            string `mapstructure:"env"`
	Debug          bool   `mapstructure:"debug"`
	URL            string `mapstructure:"url"`
	Port           string `mapstructure:"port"`
	Timezone       string `mapstructure:"timezone"`
	Key            string `mapstructure:"key"`
	Cipher         string `mapstructure:"cipher"`
	Locale         string `mapstructure:"locale"`
	FallbackLocale string `mapstructure:"fallback_locale"`
}

// DatabaseConfig holds database configuration
type DatabaseConfig struct {
	Connection string `mapstructure:"connection"`
	Host       string `mapstructure:"host"`
	Port       string `mapstructure:"port"`
	Database   string `mapstructure:"database"`
	Username   string `mapstructure:"username"`
	Password   string `mapstructure:"password"`
	SSLMode    string `mapstructure:"sslmode"`
	MaxIdle    int    `mapstructure:"max_idle"`
	MaxOpen    int    `mapstructure:"max_open"`
	MaxLife    int    `mapstructure:"max_life"`
	Prefix     string `mapstructure:"prefix"`
	Charset    string `mapstructure:"charset"`
	Collation  string `mapstructure:"collation"`
	Strict     bool   `mapstructure:"strict"`
}

// CacheConfig holds cache configuration
type CacheConfig struct {
	Driver        string `mapstructure:"driver"`
	RedisHost     string `mapstructure:"redis_host"`
	RedisPort     string `mapstructure:"redis_port"`
	RedisPass     string `mapstructure:"redis_password"`
	RedisDB       int    `mapstructure:"redis_db"`
	Prefix        string `mapstructure:"prefix"`
	TTL           int    `mapstructure:"ttl"`
	Serializer    string `mapstructure:"serializer"`
	DatabaseTable string `mapstructure:"database_table"`
}

// MailConfig holds mail configuration
type MailConfig struct {
	Driver      string `mapstructure:"driver"`
	Host        string `mapstructure:"host"`
	Port        string `mapstructure:"port"`
	Username    string `mapstructure:"username"`
	Password    string `mapstructure:"password"`
	FromAddress string `mapstructure:"from_address"`
	FromName    string `mapstructure:"from_name"`
	ReplyTo     string `mapstructure:"reply_to"`
	Encryption  string `mapstructure:"encryption"`
	AuthMode    string `mapstructure:"auth_mode"`
	LocalName   string `mapstructure:"local_name"`
	Timeout     int    `mapstructure:"timeout"`
	KeepAlive   bool   `mapstructure:"keep_alive"`
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret       string `mapstructure:"secret"`
	ExpireHours  int    `mapstructure:"expire_hours"`
	RefreshHours int    `mapstructure:"refresh_hours"`
	Issuer       string `mapstructure:"issuer"`
	Audience     string `mapstructure:"audience"`
	Algorithm    string `mapstructure:"algorithm"`
}

// OAuthConfig holds OAuth2 configuration
type OAuthConfig struct {
	EncryptionKey      string `mapstructure:"encryption_key"`
	PrivateKeyPath     string `mapstructure:"private_key_path"`
	PublicKeyPath      string `mapstructure:"public_key_path"`
	AccessTokenTTL     int    `mapstructure:"access_token_ttl"`
	RefreshTokenTTL    int    `mapstructure:"refresh_token_ttl"`
	PersonalClientID   string `mapstructure:"personal_client_id"`
	AuthCodeTTL        int    `mapstructure:"auth_code_ttl"`
	PruneRevokedTokens bool   `mapstructure:"prune_revoked_tokens"`
}

// QueueConfig holds queue configuration
type QueueConfig struct {
	Connection string `mapstructure:"connection"`
	RedisHost  string `mapstructure:"redis_host"`
	RedisPort  string `mapstructure:"redis_port"`
	RedisPass  string `mapstructure:"redis_password"`
	RedisDB    int    `mapstructure:"redis_db"`
	Prefix     string `mapstructure:"prefix"`
	Retry      int    `mapstructure:"retry"`
	RetryDelay int    `mapstructure:"retry_delay"`
	MaxJobs    int    `mapstructure:"max_jobs"`
	Timeout    int    `mapstructure:"timeout"`
	Sleep      int    `mapstructure:"sleep"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level      string `mapstructure:"level"`
	Channel    string `mapstructure:"channel"`
	Path       string `mapstructure:"path"`
	MaxSize    int    `mapstructure:"max_size"`
	MaxAge     int    `mapstructure:"max_age"`
	MaxBackups int    `mapstructure:"max_backups"`
	Compress   bool   `mapstructure:"compress"`
	Format     string `mapstructure:"format"`
}

// StorageConfig holds storage configuration
type StorageConfig struct {
	Default string      `mapstructure:"default"`
	S3      S3Config    `mapstructure:"s3"`
	GCS     GCSConfig   `mapstructure:"gcs"`
	Azure   AzureConfig `mapstructure:"azure"`
	Local   LocalConfig `mapstructure:"local"`
}

// S3Config holds Amazon S3 configuration
type S3Config struct {
	Bucket       string `mapstructure:"bucket"`
	Region       string `mapstructure:"region"`
	Key          string `mapstructure:"key"`
	Secret       string `mapstructure:"secret"`
	Endpoint     string `mapstructure:"endpoint"`
	UsePathStyle bool   `mapstructure:"use_path_style"`
	URL          string `mapstructure:"url"`
	Visibility   string `mapstructure:"visibility"`
}

// GCSConfig holds Google Cloud Storage configuration
type GCSConfig struct {
	ProjectID       string `mapstructure:"project_id"`
	Bucket          string `mapstructure:"bucket"`
	KeyFilePath     string `mapstructure:"key_file_path"`
	CredentialsJSON string `mapstructure:"credentials_json"`
	BaseURL         string `mapstructure:"base_url"`
	Visibility      string `mapstructure:"visibility"`
}

// AzureConfig holds Azure Blob Storage configuration
type AzureConfig struct {
	AccountName      string `mapstructure:"account_name"`
	AccountKey       string `mapstructure:"account_key"`
	Container        string `mapstructure:"container"`
	BaseURL          string `mapstructure:"base_url"`
	ConnectionString string `mapstructure:"connection_string"`
	Visibility       string `mapstructure:"visibility"`
}

// LocalConfig holds local storage configuration
type LocalConfig struct {
	Root       string `mapstructure:"root"`
	URL        string `mapstructure:"url"`
	Visibility string `mapstructure:"visibility"`
}

// SessionConfig holds session configuration
type SessionConfig struct {
	Driver   string `mapstructure:"driver"`
	Lifetime int    `mapstructure:"lifetime"`
	Name     string `mapstructure:"name"`
	Path     string `mapstructure:"path"`
	Domain   string `mapstructure:"domain"`
	Secure   bool   `mapstructure:"secure"`
	HTTPOnly bool   `mapstructure:"http_only"`
	SameSite string `mapstructure:"same_site"`
	Store    string `mapstructure:"store"`
	Table    string `mapstructure:"table"`
}

// BroadcastingConfig holds broadcasting configuration
type BroadcastingConfig struct {
	Default     string                      `mapstructure:"default"`
	Connections map[string]ConnectionConfig `mapstructure:"connections"`
}

// ConnectionConfig holds connection configuration for broadcasting
type ConnectionConfig struct {
	Driver    string            `mapstructure:"driver"`
	Host      string            `mapstructure:"host"`
	Port      string            `mapstructure:"port"`
	AppID     string            `mapstructure:"app_id"`
	Key       string            `mapstructure:"key"`
	Secret    string            `mapstructure:"secret"`
	Cluster   string            `mapstructure:"cluster"`
	Encrypted bool              `mapstructure:"encrypted"`
	Options   map[string]string `mapstructure:"options"`
}

// LocalizationConfig holds localization configuration
type LocalizationConfig struct {
	Locale           string   `mapstructure:"locale"`
	FallbackLocale   string   `mapstructure:"fallback_locale"`
	Path             string   `mapstructure:"path"`
	SupportedLocales []string `mapstructure:"supported_locales"`
}

// ViewConfig holds view configuration
type ViewConfig struct {
	Paths     []string `mapstructure:"paths"`
	Compiled  string   `mapstructure:"compiled"`
	Cache     bool     `mapstructure:"cache"`
	Extension string   `mapstructure:"extension"`
}

// SecurityConfig holds security configuration
type SecurityConfig struct {
	CSRFTokenLength    int      `mapstructure:"csrf_token_length"`
	CSRFCookieName     string   `mapstructure:"csrf_cookie_name"`
	CSRFHeaderName     string   `mapstructure:"csrf_header_name"`
	CSRFTokenLookup    string   `mapstructure:"csrf_token_lookup"`
	CSRFCookiePath     string   `mapstructure:"csrf_cookie_path"`
	CSRFCookieDomain   string   `mapstructure:"csrf_cookie_domain"`
	CSRFCookieSecure   bool     `mapstructure:"csrf_cookie_secure"`
	CSRFCookieHTTPOnly bool     `mapstructure:"csrf_cookie_http_only"`
	CSRFCookieSameSite string   `mapstructure:"csrf_cookie_same_site"`
	CSRFCookieMaxAge   int      `mapstructure:"csrf_cookie_max_age"`
	CSRFErrorHandler   string   `mapstructure:"csrf_error_handler"`
	TrustedProxies     []string `mapstructure:"trusted_proxies"`
	TrustedHosts       []string `mapstructure:"trusted_hosts"`
	ForceHTTPS         bool     `mapstructure:"force_https"`
	HSTSMaxAge         int      `mapstructure:"hsts_max_age"`
}

// LoadConfig loads configuration from environment variables and .env file
func LoadConfig() (*Config, error) {
	manager := NewConfigManager()
	return manager.Load()
}

// Load loads the configuration
func (cm *ConfigManager) Load() (*Config, error) {
	cm.setDefaults()
	cm.bindEnvVars()

	// Configure Viper
	cm.viper.SetConfigName(".env")
	cm.viper.SetConfigType("env")
	cm.viper.AddConfigPath(".")
	cm.viper.AddConfigPath("./config")
	cm.viper.AutomaticEnv()

	// Replace dots with underscores for environment variables
	cm.viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read config file
	if err := cm.viper.ReadInConfig(); err != nil {
		// It's okay if config file doesn't exist
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Unmarshal config
	config := &Config{}
	if err := cm.viper.Unmarshal(config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	cm.config = config
	return config, nil
}

// Get retrieves a configuration value using dot notation with caching
func (cm *ConfigManager) Get(key string, defaultValue ...interface{}) interface{} {
	cm.mu.RLock()
	defer cm.mu.RUnlock()

	if cm.viper == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return nil
	}

	// Check cache first
	if cm.cache != nil {
		if value, exists := cm.cache.Get(key); exists {
			return value
		}
	}

	// Get from viper
	var value interface{}
	if cm.viper.IsSet(key) {
		value = cm.viper.Get(key)
	} else if len(defaultValue) > 0 {
		value = defaultValue[0]
	} else {
		return nil
	}

	// Cache the value
	if cm.cache != nil && value != nil {
		cm.cache.Set(key, value, 0) // Use default TTL
	}

	return value
}

// GetString retrieves a string configuration value
func (cm *ConfigManager) GetString(key string, defaultValue ...string) string {
	if cm.viper == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return ""
	}

	value := cm.viper.GetString(key)
	if value == "" && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return value
}

// GetInt retrieves an integer configuration value
func (cm *ConfigManager) GetInt(key string, defaultValue ...int) int {
	if cm.viper == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0
	}

	if !cm.viper.IsSet(key) && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return cm.viper.GetInt(key)
}

// GetBool retrieves a boolean configuration value
func (cm *ConfigManager) GetBool(key string, defaultValue ...bool) bool {
	if cm.viper == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return false
	}

	if !cm.viper.IsSet(key) && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return cm.viper.GetBool(key)
}

// GetFloat64 retrieves a float64 configuration value
func (cm *ConfigManager) GetFloat64(key string, defaultValue ...float64) float64 {
	if cm.viper == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0
	}

	if !cm.viper.IsSet(key) && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return cm.viper.GetFloat64(key)
}

// GetDuration retrieves a duration configuration value
func (cm *ConfigManager) GetDuration(key string, defaultValue ...time.Duration) time.Duration {
	if cm.viper == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return 0
	}

	if !cm.viper.IsSet(key) && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return cm.viper.GetDuration(key)
}

// GetStringSlice retrieves a string slice configuration value
func (cm *ConfigManager) GetStringSlice(key string, defaultValue ...[]string) []string {
	if cm.viper == nil {
		if len(defaultValue) > 0 {
			return defaultValue[0]
		}
		return nil
	}

	if !cm.viper.IsSet(key) && len(defaultValue) > 0 {
		return defaultValue[0]
	}
	return cm.viper.GetStringSlice(key)
}

// Set sets a configuration value
func (cm *ConfigManager) Set(key string, value interface{}) {
	if cm.viper != nil {
		cm.viper.Set(key, value)
	}
}

// Has checks if a configuration key exists
func (cm *ConfigManager) Has(key string) bool {
	if cm.viper == nil {
		return false
	}
	return cm.viper.IsSet(key)
}

// Env retrieves an environment variable with fallback
func (cm *ConfigManager) Env(key string, defaultValue ...string) string {
	envKey := strings.ToUpper(strings.ReplaceAll(key, ".", "_"))
	value := cm.GetString(envKey)

	if value == "" && len(defaultValue) > 0 {
		return defaultValue[0]
	}

	return value
}

// setDefaults sets default configuration values
func (cm *ConfigManager) setDefaults() {
	// App defaults
	cm.viper.SetDefault("app.name", "GoLaravel")
	cm.viper.SetDefault("app.env", "development")
	cm.viper.SetDefault("app.debug", true)
	cm.viper.SetDefault("app.url", "http://localhost:8080")
	cm.viper.SetDefault("app.port", "8080")
	cm.viper.SetDefault("app.timezone", "UTC")
	cm.viper.SetDefault("app.locale", "en")
	cm.viper.SetDefault("app.fallback_locale", "en")
	cm.viper.SetDefault("app.cipher", "AES-256-CBC")

	// Database defaults
	cm.viper.SetDefault("database.connection", "postgres")
	cm.viper.SetDefault("database.host", "localhost")
	cm.viper.SetDefault("database.port", "5432")
	cm.viper.SetDefault("database.database", "golaravel")
	cm.viper.SetDefault("database.username", "postgres")
	cm.viper.SetDefault("database.password", "password")
	cm.viper.SetDefault("database.sslmode", "disable")
	cm.viper.SetDefault("database.max_idle", 10)
	cm.viper.SetDefault("database.max_open", 100)
	cm.viper.SetDefault("database.max_life", 3600)
	cm.viper.SetDefault("database.charset", "utf8mb4")
	cm.viper.SetDefault("database.collation", "utf8mb4_unicode_ci")
	cm.viper.SetDefault("database.strict", true)

	// Cache defaults
	cm.viper.SetDefault("cache.driver", "memory")
	cm.viper.SetDefault("cache.redis_host", "localhost")
	cm.viper.SetDefault("cache.redis_port", "6379")
	cm.viper.SetDefault("cache.redis_db", 0)
	cm.viper.SetDefault("cache.prefix", "golaravel_cache")
	cm.viper.SetDefault("cache.ttl", 3600)
	cm.viper.SetDefault("cache.serializer", "json")
	cm.viper.SetDefault("cache.database_table", "cache")

	// Mail defaults
	cm.viper.SetDefault("mail.driver", "smtp")
	cm.viper.SetDefault("mail.host", "smtp.gmail.com")
	cm.viper.SetDefault("mail.port", "587")
	cm.viper.SetDefault("mail.from_address", "noreply@golaravel.com")
	cm.viper.SetDefault("mail.from_name", "GoLaravel")
	cm.viper.SetDefault("mail.encryption", "tls")
	cm.viper.SetDefault("mail.timeout", 30)
	cm.viper.SetDefault("mail.keep_alive", false)

	// JWT defaults
	cm.viper.SetDefault("jwt.expire_hours", 24)
	cm.viper.SetDefault("jwt.refresh_hours", 168) // 7 days
	cm.viper.SetDefault("jwt.algorithm", "HS256")

	// OAuth defaults
	cm.viper.SetDefault("oauth.access_token_ttl", 86400)    // 24 hours
	cm.viper.SetDefault("oauth.refresh_token_ttl", 2592000) // 30 days
	cm.viper.SetDefault("oauth.auth_code_ttl", 600)         // 10 minutes
	cm.viper.SetDefault("oauth.prune_revoked_tokens", true)

	// Queue defaults
	cm.viper.SetDefault("queue.connection", "sync")
	cm.viper.SetDefault("queue.redis_host", "localhost")
	cm.viper.SetDefault("queue.redis_port", "6379")
	cm.viper.SetDefault("queue.redis_db", 0)
	cm.viper.SetDefault("queue.prefix", "golaravel_queue")
	cm.viper.SetDefault("queue.retry", 3)
	cm.viper.SetDefault("queue.retry_delay", 60)
	cm.viper.SetDefault("queue.max_jobs", 0)
	cm.viper.SetDefault("queue.timeout", 60)
	cm.viper.SetDefault("queue.sleep", 3)

	// Log defaults
	cm.viper.SetDefault("log.level", "info")
	cm.viper.SetDefault("log.channel", "stack")
	cm.viper.SetDefault("log.path", "storage/logs")
	cm.viper.SetDefault("log.max_size", 100)
	cm.viper.SetDefault("log.max_age", 30)
	cm.viper.SetDefault("log.max_backups", 5)
	cm.viper.SetDefault("log.compress", true)
	cm.viper.SetDefault("log.format", "json")

	// Storage defaults
	cm.viper.SetDefault("storage.default", "local")
	cm.viper.SetDefault("storage.local.root", "storage/app")
	cm.viper.SetDefault("storage.local.url", "/storage")
	cm.viper.SetDefault("storage.local.visibility", "private")

	// Session defaults
	cm.viper.SetDefault("session.driver", "file")
	cm.viper.SetDefault("session.lifetime", 120) // 2 hours in minutes
	cm.viper.SetDefault("session.name", "golaravel_session")
	cm.viper.SetDefault("session.path", "/")
	cm.viper.SetDefault("session.secure", false)
	cm.viper.SetDefault("session.http_only", true)
	cm.viper.SetDefault("session.same_site", "lax")
	cm.viper.SetDefault("session.store", "file")
	cm.viper.SetDefault("session.table", "sessions")

	// Broadcasting defaults
	cm.viper.SetDefault("broadcasting.default", "pusher")

	// Localization defaults
	cm.viper.SetDefault("localization.locale", "en")
	cm.viper.SetDefault("localization.fallback_locale", "en")
	cm.viper.SetDefault("localization.path", "resources/lang")
	cm.viper.SetDefault("localization.supported_locales", []string{"en", "es", "fr"})

	// View defaults
	cm.viper.SetDefault("view.paths", []string{"resources/views"})
	cm.viper.SetDefault("view.compiled", "storage/framework/views")
	cm.viper.SetDefault("view.cache", true)
	cm.viper.SetDefault("view.extension", ".html")

	// Security defaults
	cm.viper.SetDefault("security.csrf_token_length", 32)
	cm.viper.SetDefault("security.csrf_cookie_name", "csrf_token")
	cm.viper.SetDefault("security.csrf_header_name", "X-CSRF-Token")
	cm.viper.SetDefault("security.csrf_token_lookup", "header:X-CSRF-Token,form:_token")
	cm.viper.SetDefault("security.csrf_cookie_path", "/")
	cm.viper.SetDefault("security.csrf_cookie_domain", "")
	cm.viper.SetDefault("security.csrf_cookie_secure", false)
	cm.viper.SetDefault("security.csrf_cookie_http_only", true)
	cm.viper.SetDefault("security.csrf_cookie_same_site", "lax")
	cm.viper.SetDefault("security.csrf_cookie_max_age", 0)
	cm.viper.SetDefault("security.csrf_error_handler", "default")
	cm.viper.SetDefault("security.trusted_proxies", []string{})
	cm.viper.SetDefault("security.trusted_hosts", []string{})
	cm.viper.SetDefault("security.force_https", false)
	cm.viper.SetDefault("security.hsts_max_age", 31536000)
}

// bindEnvVars binds environment variables to viper keys
func (cm *ConfigManager) bindEnvVars() {
	// App
	cm.viper.BindEnv("app.name", "APP_NAME")
	cm.viper.BindEnv("app.env", "APP_ENV")
	cm.viper.BindEnv("app.debug", "APP_DEBUG")
	cm.viper.BindEnv("app.url", "APP_URL")
	cm.viper.BindEnv("app.port", "APP_PORT")
	cm.viper.BindEnv("app.timezone", "APP_TIMEZONE")
	cm.viper.BindEnv("app.locale", "APP_LOCALE")
	cm.viper.BindEnv("app.fallback_locale", "APP_FALLBACK_LOCALE")
	cm.viper.BindEnv("app.cipher", "APP_CIPHER")

	// Database
	cm.viper.BindEnv("database.connection", "DB_CONNECTION")
	cm.viper.BindEnv("database.host", "DB_HOST")
	cm.viper.BindEnv("database.port", "DB_PORT")
	cm.viper.BindEnv("database.database", "DB_DATABASE")
	cm.viper.BindEnv("database.username", "DB_USERNAME")
	cm.viper.BindEnv("database.password", "DB_PASSWORD")
	cm.viper.BindEnv("database.sslmode", "DB_SSLMODE")
	cm.viper.BindEnv("database.max_idle", "DB_MAX_IDLE")
	cm.viper.BindEnv("database.max_open", "DB_MAX_OPEN")
	cm.viper.BindEnv("database.max_life", "DB_MAX_LIFE")
	cm.viper.BindEnv("database.charset", "DB_CHARSET")
	cm.viper.BindEnv("database.collation", "DB_COLLATION")
	cm.viper.BindEnv("database.strict", "DB_STRICT")

	// Cache
	cm.viper.BindEnv("cache.driver", "CACHE_DRIVER")
	cm.viper.BindEnv("cache.redis_host", "REDIS_HOST")
	cm.viper.BindEnv("cache.redis_port", "REDIS_PORT")
	cm.viper.BindEnv("cache.redis_password", "REDIS_PASSWORD")
	cm.viper.BindEnv("cache.redis_db", "REDIS_DB")
	cm.viper.BindEnv("cache.prefix", "CACHE_PREFIX")
	cm.viper.BindEnv("cache.ttl", "CACHE_TTL")
	cm.viper.BindEnv("cache.serializer", "CACHE_SERIALIZER")
	cm.viper.BindEnv("cache.database_table", "CACHE_DATABASE_TABLE")

	// Mail
	cm.viper.BindEnv("mail.driver", "MAIL_DRIVER")
	cm.viper.BindEnv("mail.host", "MAIL_HOST")
	cm.viper.BindEnv("mail.port", "MAIL_PORT")
	cm.viper.BindEnv("mail.username", "MAIL_USERNAME")
	cm.viper.BindEnv("mail.password", "MAIL_PASSWORD")
	cm.viper.BindEnv("mail.from_address", "MAIL_FROM_ADDRESS")
	cm.viper.BindEnv("mail.from_name", "MAIL_FROM_NAME")
	cm.viper.BindEnv("mail.reply_to", "MAIL_REPLY_TO")
	cm.viper.BindEnv("mail.encryption", "MAIL_ENCRYPTION")
	cm.viper.BindEnv("mail.timeout", "MAIL_TIMEOUT")
	cm.viper.BindEnv("mail.keep_alive", "MAIL_KEEP_ALIVE")

	// JWT
	cm.viper.BindEnv("jwt.secret", "JWT_SECRET")
	cm.viper.BindEnv("jwt.expire_hours", "JWT_EXPIRE_HOURS")
	cm.viper.BindEnv("jwt.refresh_hours", "JWT_REFRESH_HOURS")
	cm.viper.BindEnv("jwt.algorithm", "JWT_ALGORITHM")

	// OAuth
	cm.viper.BindEnv("oauth.encryption_key", "OAUTH_ENCRYPTION_KEY")
	cm.viper.BindEnv("oauth.private_key_path", "OAUTH_PRIVATE_KEY_PATH")
	cm.viper.BindEnv("oauth.public_key_path", "OAUTH_PUBLIC_KEY_PATH")
	cm.viper.BindEnv("oauth.access_token_ttl", "OAUTH_ACCESS_TOKEN_TTL")
	cm.viper.BindEnv("oauth.refresh_token_ttl", "OAUTH_REFRESH_TOKEN_TTL")
	cm.viper.BindEnv("oauth.personal_client_id", "OAUTH_PERSONAL_CLIENT_ID")
	cm.viper.BindEnv("oauth.auth_code_ttl", "OAUTH_AUTH_CODE_TTL")
	cm.viper.BindEnv("oauth.prune_revoked_tokens", "OAUTH_PRUNE_REVOKED_TOKENS")

	// Queue
	cm.viper.BindEnv("queue.connection", "QUEUE_CONNECTION")
	cm.viper.BindEnv("queue.redis_host", "QUEUE_REDIS_HOST")
	cm.viper.BindEnv("queue.redis_port", "QUEUE_REDIS_PORT")
	cm.viper.BindEnv("queue.redis_password", "QUEUE_REDIS_PASSWORD")
	cm.viper.BindEnv("queue.redis_db", "QUEUE_REDIS_DB")
	cm.viper.BindEnv("queue.prefix", "QUEUE_PREFIX")
	cm.viper.BindEnv("queue.retry", "QUEUE_RETRY")
	cm.viper.BindEnv("queue.retry_delay", "QUEUE_RETRY_DELAY")
	cm.viper.BindEnv("queue.max_jobs", "QUEUE_MAX_JOBS")
	cm.viper.BindEnv("queue.timeout", "QUEUE_TIMEOUT")
	cm.viper.BindEnv("queue.sleep", "QUEUE_SLEEP")

	// Log
	cm.viper.BindEnv("log.level", "LOG_LEVEL")
	cm.viper.BindEnv("log.channel", "LOG_CHANNEL")
	cm.viper.BindEnv("log.path", "LOG_PATH")
	cm.viper.BindEnv("log.max_size", "LOG_MAX_SIZE")
	cm.viper.BindEnv("log.max_age", "LOG_MAX_AGE")
	cm.viper.BindEnv("log.max_backups", "LOG_MAX_BACKUPS")
	cm.viper.BindEnv("log.compress", "LOG_COMPRESS")
	cm.viper.BindEnv("log.format", "LOG_FORMAT")

	// Storage
	cm.viper.BindEnv("storage.default", "STORAGE_DEFAULT")

	// S3
	cm.viper.BindEnv("storage.s3.bucket", "AWS_S3_BUCKET")
	cm.viper.BindEnv("storage.s3.region", "AWS_S3_REGION")
	cm.viper.BindEnv("storage.s3.key", "AWS_ACCESS_KEY_ID")
	cm.viper.BindEnv("storage.s3.secret", "AWS_SECRET_ACCESS_KEY")
	cm.viper.BindEnv("storage.s3.endpoint", "AWS_S3_ENDPOINT")
	cm.viper.BindEnv("storage.s3.use_path_style", "AWS_S3_USE_PATH_STYLE")
	cm.viper.BindEnv("storage.s3.url", "AWS_S3_URL")
	cm.viper.BindEnv("storage.s3.visibility", "AWS_S3_VISIBILITY")

	// GCS
	cm.viper.BindEnv("storage.gcs.project_id", "GCS_PROJECT_ID")
	cm.viper.BindEnv("storage.gcs.bucket", "GCS_BUCKET")
	cm.viper.BindEnv("storage.gcs.key_file_path", "GCS_KEY_FILE_PATH")
	cm.viper.BindEnv("storage.gcs.credentials_json", "GCS_CREDENTIALS_JSON")
	cm.viper.BindEnv("storage.gcs.base_url", "GCS_BASE_URL")
	cm.viper.BindEnv("storage.gcs.visibility", "GCS_VISIBILITY")

	// Azure
	cm.viper.BindEnv("storage.azure.account_name", "AZURE_STORAGE_ACCOUNT_NAME")
	cm.viper.BindEnv("storage.azure.account_key", "AZURE_STORAGE_ACCOUNT_KEY")
	cm.viper.BindEnv("storage.azure.container", "AZURE_STORAGE_CONTAINER")
	cm.viper.BindEnv("storage.azure.base_url", "AZURE_STORAGE_BASE_URL")
	cm.viper.BindEnv("storage.azure.connection_string", "AZURE_STORAGE_CONNECTION_STRING")
	cm.viper.BindEnv("storage.azure.visibility", "AZURE_STORAGE_VISIBILITY")

	// Session
	cm.viper.BindEnv("session.driver", "SESSION_DRIVER")
	cm.viper.BindEnv("session.lifetime", "SESSION_LIFETIME")
	cm.viper.BindEnv("session.name", "SESSION_NAME")
	cm.viper.BindEnv("session.path", "SESSION_PATH")
	cm.viper.BindEnv("session.domain", "SESSION_DOMAIN")
	cm.viper.BindEnv("session.secure", "SESSION_SECURE")
	cm.viper.BindEnv("session.http_only", "SESSION_HTTP_ONLY")
	cm.viper.BindEnv("session.same_site", "SESSION_SAME_SITE")
	cm.viper.BindEnv("session.store", "SESSION_STORE")
	cm.viper.BindEnv("session.table", "SESSION_TABLE")

	// Broadcasting
	cm.viper.BindEnv("broadcasting.default", "BROADCASTING_DEFAULT")

	// Localization
	cm.viper.BindEnv("localization.locale", "LOCALIZATION_LOCALE")
	cm.viper.BindEnv("localization.fallback_locale", "LOCALIZATION_FALLBACK_LOCALE")
	cm.viper.BindEnv("localization.path", "LOCALIZATION_PATH")
	cm.viper.BindEnv("localization.supported_locales", "LOCALIZATION_SUPPORTED_LOCALES")

	// View
	cm.viper.BindEnv("view.paths", "VIEW_PATHS")
	cm.viper.BindEnv("view.compiled", "VIEW_COMPILED")
	cm.viper.BindEnv("view.cache", "VIEW_CACHE")
	cm.viper.BindEnv("view.extension", "VIEW_EXTENSION")

	// Security
	cm.viper.BindEnv("security.csrf_token_length", "SECURITY_CSRF_TOKEN_LENGTH")
	cm.viper.BindEnv("security.csrf_cookie_name", "SECURITY_CSRF_COOKIE_NAME")
	cm.viper.BindEnv("security.csrf_header_name", "SECURITY_CSRF_HEADER_NAME")
	cm.viper.BindEnv("security.trusted_proxies", "SECURITY_TRUSTED_PROXIES")
	cm.viper.BindEnv("security.trusted_hosts", "SECURITY_TRUSTED_HOSTS")
	cm.viper.BindEnv("security.force_https", "SECURITY_FORCE_HTTPS")
	cm.viper.BindEnv("security.hsts_max_age", "SECURITY_HSTS_MAX_AGE")
}

// IsProduction checks if the application is running in production
func (c *Config) IsProduction() bool {
	return c.App.Env == "production"
}

// IsDevelopment checks if the application is running in development
func (c *Config) IsDevelopment() bool {
	return c.App.Env == "development"
}

// IsDebug checks if debug mode is enabled
func (c *Config) IsDebug() bool {
	return c.App.Debug
}

// GetDSN returns the database connection string
func (c *Config) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.Username,
		c.Database.Password,
		c.Database.Database,
		c.Database.SSLMode,
	)
}

// GetRedisAddr returns the Redis connection address
func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%s", c.Cache.RedisHost, c.Cache.RedisPort)
}

// GetMailAddr returns the mail server address
func (c *Config) GetMailAddr() string {
	return fmt.Sprintf("%s:%s", c.Mail.Host, c.Mail.Port)
}

// GetAppAddr returns the application address
func (c *Config) GetAppAddr() string {
	return fmt.Sprintf(":%s", c.App.Port)
}

// MemoryConfigCache implementation

// Get retrieves a value from cache
func (mcc *MemoryConfigCache) Get(key string) (interface{}, bool) {
	mcc.mu.RLock()
	defer mcc.mu.RUnlock()

	item, exists := mcc.items[key]
	if !exists {
		return nil, false
	}

	if time.Now().After(item.expiresAt) {
		delete(mcc.items, key)
		return nil, false
	}

	return item.value, true
}

// Set stores a value in cache with TTL
func (mcc *MemoryConfigCache) Set(key string, value interface{}, ttl time.Duration) {
	mcc.mu.Lock()
	defer mcc.mu.Unlock()

	if ttl == 0 {
		ttl = time.Hour // Default TTL
	}

	mcc.items[key] = &cacheItem{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
}

// Delete removes a value from cache
func (mcc *MemoryConfigCache) Delete(key string) {
	mcc.mu.Lock()
	defer mcc.mu.Unlock()
	delete(mcc.items, key)
}

// Clear removes all values from cache
func (mcc *MemoryConfigCache) Clear() {
	mcc.mu.Lock()
	defer mcc.mu.Unlock()
	mcc.items = make(map[string]*cacheItem)
}

// Has checks if a key exists in cache
func (mcc *MemoryConfigCache) Has(key string) bool {
	_, exists := mcc.Get(key)
	return exists
}

// cleanup removes expired items from cache
func (mcc *MemoryConfigCache) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		mcc.mu.Lock()
		now := time.Now()
		for key, item := range mcc.items {
			if now.After(item.expiresAt) {
				delete(mcc.items, key)
			}
		}
		mcc.mu.Unlock()
	}
}
