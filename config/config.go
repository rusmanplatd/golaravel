package config

import (
	"fmt"
	"strings"

	"github.com/spf13/viper"
)

// Config holds all configuration for the application
type Config struct {
	App      AppConfig      `mapstructure:"app"`
	Database DatabaseConfig `mapstructure:"database"`
	Cache    CacheConfig    `mapstructure:"cache"`
	Mail     MailConfig     `mapstructure:"mail"`
	JWT      JWTConfig      `mapstructure:"jwt"`
	OAuth    OAuthConfig    `mapstructure:"oauth"`
	Queue    QueueConfig    `mapstructure:"queue"`
	Log      LogConfig      `mapstructure:"log"`
	Storage  StorageConfig  `mapstructure:"storage"`
	Session  SessionConfig  `mapstructure:"session"`
}

// AppConfig holds application-specific configuration
type AppConfig struct {
	Name     string `mapstructure:"name"`
	Env      string `mapstructure:"env"`
	Debug    bool   `mapstructure:"debug"`
	URL      string `mapstructure:"url"`
	Port     string `mapstructure:"port"`
	Timezone string `mapstructure:"timezone"`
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
}

// CacheConfig holds cache configuration
type CacheConfig struct {
	Driver    string `mapstructure:"driver"`
	RedisHost string `mapstructure:"redis_host"`
	RedisPort string `mapstructure:"redis_port"`
	RedisPass string `mapstructure:"redis_password"`
	RedisDB   int    `mapstructure:"redis_db"`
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
}

// JWTConfig holds JWT configuration
type JWTConfig struct {
	Secret      string `mapstructure:"secret"`
	ExpireHours int    `mapstructure:"expire_hours"`
}

// OAuthConfig holds OAuth2 configuration
type OAuthConfig struct {
	EncryptionKey    string `mapstructure:"encryption_key"`
	PrivateKeyPath   string `mapstructure:"private_key_path"`
	PublicKeyPath    string `mapstructure:"public_key_path"`
	AccessTokenTTL   int    `mapstructure:"access_token_ttl"`
	RefreshTokenTTL  int    `mapstructure:"refresh_token_ttl"`
	PersonalClientID string `mapstructure:"personal_client_id"`
}

// QueueConfig holds queue configuration
type QueueConfig struct {
	Connection string `mapstructure:"connection"`
	RedisHost  string `mapstructure:"redis_host"`
	RedisPort  string `mapstructure:"redis_port"`
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level   string `mapstructure:"level"`
	Channel string `mapstructure:"channel"`
}

// StorageConfig holds storage configuration
type StorageConfig struct {
	Default string      `mapstructure:"default"`
	S3      S3Config    `mapstructure:"s3"`
	GCS     GCSConfig   `mapstructure:"gcs"`
	Azure   AzureConfig `mapstructure:"azure"`
}

// S3Config holds Amazon S3 configuration
type S3Config struct {
	Bucket       string `mapstructure:"bucket"`
	Region       string `mapstructure:"region"`
	Key          string `mapstructure:"key"`
	Secret       string `mapstructure:"secret"`
	Endpoint     string `mapstructure:"endpoint"`
	UsePathStyle bool   `mapstructure:"use_path_style"`
}

// GCSConfig holds Google Cloud Storage configuration
type GCSConfig struct {
	ProjectID       string `mapstructure:"project_id"`
	Bucket          string `mapstructure:"bucket"`
	KeyFilePath     string `mapstructure:"key_file_path"`
	CredentialsJSON string `mapstructure:"credentials_json"`
	BaseURL         string `mapstructure:"base_url"`
}

// AzureConfig holds Azure Blob Storage configuration
type AzureConfig struct {
	AccountName      string `mapstructure:"account_name"`
	AccountKey       string `mapstructure:"account_key"`
	Container        string `mapstructure:"container"`
	BaseURL          string `mapstructure:"base_url"`
	ConnectionString string `mapstructure:"connection_string"`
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
}

// LoadConfig loads configuration from environment variables and .env file
func LoadConfig() (*Config, error) {
	// Set default values
	viper.SetDefault("app.name", "GoLaravel")
	viper.SetDefault("app.env", "development")
	viper.SetDefault("app.debug", true)
	viper.SetDefault("app.url", "http://localhost:8080")
	viper.SetDefault("app.port", "8080")
	viper.SetDefault("app.timezone", "UTC")

	viper.SetDefault("database.connection", "postgres")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5432")
	viper.SetDefault("database.database", "golaravel")
	viper.SetDefault("database.username", "postgres")
	viper.SetDefault("database.password", "password")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_idle", 10)
	viper.SetDefault("database.max_open", 100)
	viper.SetDefault("database.max_life", 3600)

	viper.SetDefault("cache.driver", "memory")
	viper.SetDefault("cache.redis_host", "localhost")
	viper.SetDefault("cache.redis_port", "6379")
	viper.SetDefault("cache.redis_db", 0)

	viper.SetDefault("mail.driver", "smtp")
	viper.SetDefault("mail.host", "smtp.gmail.com")
	viper.SetDefault("mail.port", "587")
	viper.SetDefault("mail.from_address", "noreply@golaravel.com")
	viper.SetDefault("mail.from_name", "GoLaravel")

	viper.SetDefault("jwt.expire_hours", 24)

	viper.SetDefault("oauth.access_token_ttl", 86400)    // 24 hours
	viper.SetDefault("oauth.refresh_token_ttl", 2592000) // 30 days

	viper.SetDefault("queue.connection", "sync")
	viper.SetDefault("queue.redis_host", "localhost")
	viper.SetDefault("queue.redis_port", "6379")

	viper.SetDefault("log.level", "info")
	viper.SetDefault("log.channel", "stack")

	viper.SetDefault("storage.default", "local")

	viper.SetDefault("session.driver", "file")
	viper.SetDefault("session.lifetime", 120) // 2 hours in minutes
	viper.SetDefault("session.name", "golaravel_session")
	viper.SetDefault("session.path", "/")
	viper.SetDefault("session.secure", false)
	viper.SetDefault("session.http_only", true)
	viper.SetDefault("session.same_site", "lax")

	// Configure Viper
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AutomaticEnv()

	// Map environment variables to config keys
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read .env file if it exists
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	// Override with environment variables
	bindEnvVars()

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	return &config, nil
}

// bindEnvVars binds environment variables to viper keys
func bindEnvVars() {
	// App
	viper.BindEnv("app.name", "APP_NAME")
	viper.BindEnv("app.env", "APP_ENV")
	viper.BindEnv("app.debug", "APP_DEBUG")
	viper.BindEnv("app.url", "APP_URL")
	viper.BindEnv("app.port", "APP_PORT")
	viper.BindEnv("app.timezone", "APP_TIMEZONE")

	// Database
	viper.BindEnv("database.connection", "DB_CONNECTION")
	viper.BindEnv("database.host", "DB_HOST")
	viper.BindEnv("database.port", "DB_PORT")
	viper.BindEnv("database.database", "DB_DATABASE")
	viper.BindEnv("database.username", "DB_USERNAME")
	viper.BindEnv("database.password", "DB_PASSWORD")
	viper.BindEnv("database.sslmode", "DB_SSLMODE")
	viper.BindEnv("database.max_idle", "DB_MAX_IDLE")
	viper.BindEnv("database.max_open", "DB_MAX_OPEN")
	viper.BindEnv("database.max_life", "DB_MAX_LIFE")

	// Cache
	viper.BindEnv("cache.driver", "CACHE_DRIVER")
	viper.BindEnv("cache.redis_host", "REDIS_HOST")
	viper.BindEnv("cache.redis_port", "REDIS_PORT")
	viper.BindEnv("cache.redis_password", "REDIS_PASSWORD")
	viper.BindEnv("cache.redis_db", "REDIS_DB")

	// Mail
	viper.BindEnv("mail.driver", "MAIL_DRIVER")
	viper.BindEnv("mail.host", "MAIL_HOST")
	viper.BindEnv("mail.port", "MAIL_PORT")
	viper.BindEnv("mail.username", "MAIL_USERNAME")
	viper.BindEnv("mail.password", "MAIL_PASSWORD")
	viper.BindEnv("mail.from_address", "MAIL_FROM_ADDRESS")
	viper.BindEnv("mail.from_name", "MAIL_FROM_NAME")

	// JWT
	viper.BindEnv("jwt.secret", "JWT_SECRET")
	viper.BindEnv("jwt.expire_hours", "JWT_EXPIRE_HOURS")

	// OAuth
	viper.BindEnv("oauth.encryption_key", "OAUTH_ENCRYPTION_KEY")
	viper.BindEnv("oauth.private_key_path", "OAUTH_PRIVATE_KEY_PATH")
	viper.BindEnv("oauth.public_key_path", "OAUTH_PUBLIC_KEY_PATH")
	viper.BindEnv("oauth.access_token_ttl", "OAUTH_ACCESS_TOKEN_TTL")
	viper.BindEnv("oauth.refresh_token_ttl", "OAUTH_REFRESH_TOKEN_TTL")
	viper.BindEnv("oauth.personal_client_id", "OAUTH_PERSONAL_CLIENT_ID")

	// Queue
	viper.BindEnv("queue.connection", "QUEUE_CONNECTION")
	viper.BindEnv("queue.redis_host", "QUEUE_REDIS_HOST")
	viper.BindEnv("queue.redis_port", "QUEUE_REDIS_PORT")

	// Log
	viper.BindEnv("log.level", "LOG_LEVEL")
	viper.BindEnv("log.channel", "LOG_CHANNEL")

	// Storage
	viper.BindEnv("storage.default", "STORAGE_DEFAULT")

	// S3
	viper.BindEnv("storage.s3.bucket", "AWS_S3_BUCKET")
	viper.BindEnv("storage.s3.region", "AWS_S3_REGION")
	viper.BindEnv("storage.s3.key", "AWS_ACCESS_KEY_ID")
	viper.BindEnv("storage.s3.secret", "AWS_SECRET_ACCESS_KEY")
	viper.BindEnv("storage.s3.endpoint", "AWS_S3_ENDPOINT")
	viper.BindEnv("storage.s3.use_path_style", "AWS_S3_USE_PATH_STYLE")

	// GCS
	viper.BindEnv("storage.gcs.project_id", "GCS_PROJECT_ID")
	viper.BindEnv("storage.gcs.bucket", "GCS_BUCKET")
	viper.BindEnv("storage.gcs.key_file_path", "GCS_KEY_FILE_PATH")
	viper.BindEnv("storage.gcs.credentials_json", "GCS_CREDENTIALS_JSON")
	viper.BindEnv("storage.gcs.base_url", "GCS_BASE_URL")

	// Azure
	viper.BindEnv("storage.azure.account_name", "AZURE_STORAGE_ACCOUNT_NAME")
	viper.BindEnv("storage.azure.account_key", "AZURE_STORAGE_ACCOUNT_KEY")
	viper.BindEnv("storage.azure.container", "AZURE_STORAGE_CONTAINER")
	viper.BindEnv("storage.azure.base_url", "AZURE_STORAGE_BASE_URL")
	viper.BindEnv("storage.azure.connection_string", "AZURE_STORAGE_CONNECTION_STRING")

	// Session
	viper.BindEnv("session.driver", "SESSION_DRIVER")
	viper.BindEnv("session.lifetime", "SESSION_LIFETIME")
	viper.BindEnv("session.name", "SESSION_NAME")
	viper.BindEnv("session.path", "SESSION_PATH")
	viper.BindEnv("session.domain", "SESSION_DOMAIN")
	viper.BindEnv("session.secure", "SESSION_SECURE")
	viper.BindEnv("session.http_only", "SESSION_HTTP_ONLY")
	viper.BindEnv("session.same_site", "SESSION_SAME_SITE")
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
