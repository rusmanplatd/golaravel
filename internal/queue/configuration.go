package queue

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"
)

// QueueConfiguration represents the complete queue configuration
type QueueConfiguration struct {
	Default    string                  `json:"default" yaml:"default" validate:"required"`
	Queues     map[string]QueueConfig  `json:"queues" yaml:"queues" validate:"required,dive"`
	Workers    WorkerConfiguration     `json:"workers" yaml:"workers"`
	Batching   BatchConfiguration      `json:"batching" yaml:"batching"`
	Encryption EncryptionConfiguration `json:"encryption" yaml:"encryption"`
	Monitoring MonitoringConfiguration `json:"monitoring" yaml:"monitoring"`
	Logging    LoggingConfiguration    `json:"logging" yaml:"logging"`
	Health     HealthConfiguration     `json:"health" yaml:"health"`
}

// QueueConfig represents configuration for a specific queue
type QueueConfig struct {
	Driver        string                     `json:"driver" yaml:"driver" validate:"required,oneof=sync database redis"`
	Connection    string                     `json:"connection" yaml:"connection"`
	Table         string                     `json:"table" yaml:"table"`
	Queue         string                     `json:"queue" yaml:"queue" validate:"required"`
	Retry         RetryConfiguration         `json:"retry" yaml:"retry"`
	Timeout       time.Duration              `json:"timeout" yaml:"timeout"`
	MaxJobs       int                        `json:"max_jobs" yaml:"max_jobs" validate:"min=1"`
	Priority      PriorityConfiguration      `json:"priority" yaml:"priority"`
	RateLimit     RateLimitConfiguration     `json:"rate_limit" yaml:"rate_limit"`
	Serialization SerializationConfiguration `json:"serialization" yaml:"serialization"`
	Options       map[string]interface{}     `json:"options" yaml:"options"`
}

// WorkerConfiguration represents worker configuration
type WorkerConfiguration struct {
	Count       int           `json:"count" yaml:"count" validate:"min=1"`
	Timeout     time.Duration `json:"timeout" yaml:"timeout"`
	Sleep       time.Duration `json:"sleep" yaml:"sleep"`
	MaxMemory   int64         `json:"max_memory" yaml:"max_memory"`
	StopTimeout time.Duration `json:"stop_timeout" yaml:"stop_timeout"`
	Restart     bool          `json:"restart" yaml:"restart"`
}

// BatchConfiguration represents batch processing configuration
type BatchConfiguration struct {
	Enabled    bool          `json:"enabled" yaml:"enabled"`
	Size       int           `json:"size" yaml:"size" validate:"min=1"`
	Timeout    time.Duration `json:"timeout" yaml:"timeout"`
	MaxRetries int           `json:"max_retries" yaml:"max_retries"`
	Storage    string        `json:"storage" yaml:"storage" validate:"oneof=database memory"`
	CleanupAge time.Duration `json:"cleanup_age" yaml:"cleanup_age"`
}

// RetryConfiguration represents retry configuration
type RetryConfiguration struct {
	Attempts    int           `json:"attempts" yaml:"attempts" validate:"min=0"`
	Delay       time.Duration `json:"delay" yaml:"delay"`
	Multiplier  float64       `json:"multiplier" yaml:"multiplier" validate:"min=1"`
	MaxDelay    time.Duration `json:"max_delay" yaml:"max_delay"`
	Jitter      bool          `json:"jitter" yaml:"jitter"`
	BackoffType string        `json:"backoff_type" yaml:"backoff_type" validate:"oneof=linear exponential"`
}

// PriorityConfiguration represents priority configuration
type PriorityConfiguration struct {
	Enabled  bool `json:"enabled" yaml:"enabled"`
	Levels   int  `json:"levels" yaml:"levels" validate:"min=1,max=10"`
	Default  int  `json:"default" yaml:"default"`
	Weighted bool `json:"weighted" yaml:"weighted"`
}

// RateLimitConfiguration represents rate limiting configuration
type RateLimitConfiguration struct {
	Enabled   bool          `json:"enabled" yaml:"enabled"`
	Algorithm string        `json:"algorithm" yaml:"algorithm" validate:"oneof=token_bucket sliding_window fixed_window"`
	Limit     int           `json:"limit" yaml:"limit" validate:"min=1"`
	Window    time.Duration `json:"window" yaml:"window"`
	Burst     int           `json:"burst" yaml:"burst"`
}

// SerializationConfiguration represents serialization configuration
type SerializationConfiguration struct {
	Format      string `json:"format" yaml:"format" validate:"oneof=json msgpack gob protobuf"`
	Compression bool   `json:"compression" yaml:"compression"`
	Version     string `json:"version" yaml:"version"`
}

// EncryptionConfiguration represents encryption configuration
type EncryptionConfiguration struct {
	Enabled   bool   `json:"enabled" yaml:"enabled"`
	Algorithm string `json:"algorithm" yaml:"algorithm" validate:"oneof=aes256gcm chacha20poly1305"`
	KeyID     string `json:"key_id" yaml:"key_id"`
	KeyPath   string `json:"key_path" yaml:"key_path"`
}

// MonitoringConfiguration represents monitoring configuration
type MonitoringConfiguration struct {
	Enabled    bool          `json:"enabled" yaml:"enabled"`
	Interval   time.Duration `json:"interval" yaml:"interval"`
	Metrics    bool          `json:"metrics" yaml:"metrics"`
	Prometheus bool          `json:"prometheus" yaml:"prometheus"`
	StatsD     bool          `json:"statsd" yaml:"statsd"`
	Dashboard  bool          `json:"dashboard" yaml:"dashboard"`
}

// LoggingConfiguration represents logging configuration
type LoggingConfiguration struct {
	Level      string `json:"level" yaml:"level" validate:"oneof=debug info warn error"`
	Format     string `json:"format" yaml:"format" validate:"oneof=json text"`
	Output     string `json:"output" yaml:"output"`
	Structured bool   `json:"structured" yaml:"structured"`
}

// HealthConfiguration represents health check configuration
type HealthConfiguration struct {
	Enabled          bool          `json:"enabled" yaml:"enabled"`
	Interval         time.Duration `json:"interval" yaml:"interval"`
	Timeout          time.Duration `json:"timeout" yaml:"timeout"`
	Endpoint         string        `json:"endpoint" yaml:"endpoint"`
	FailureThreshold int           `json:"failure_threshold" yaml:"failure_threshold" validate:"min=1"`
}

// DatabaseConfiguration represents database-specific configuration
type DatabaseConfiguration struct {
	Connection      string        `json:"connection" yaml:"connection"`
	Table           string        `json:"table" yaml:"table"`
	BatchSize       int           `json:"batch_size" yaml:"batch_size"`
	MaxConnections  int           `json:"max_connections" yaml:"max_connections"`
	IdleTimeout     time.Duration `json:"idle_timeout" yaml:"idle_timeout"`
	ConnMaxLifetime time.Duration `json:"conn_max_lifetime" yaml:"conn_max_lifetime"`
}

// RedisConfiguration represents Redis-specific configuration
type RedisConfiguration struct {
	Host        string        `json:"host" yaml:"host"`
	Port        int           `json:"port" yaml:"port"`
	Password    string        `json:"password" yaml:"password"`
	Database    int           `json:"database" yaml:"database"`
	MaxRetries  int           `json:"max_retries" yaml:"max_retries"`
	PoolSize    int           `json:"pool_size" yaml:"pool_size"`
	IdleTimeout time.Duration `json:"idle_timeout" yaml:"idle_timeout"`
	Prefix      string        `json:"prefix" yaml:"prefix"`
}

// ConfigurationManager manages queue configurations
type ConfigurationManager struct {
	config    *QueueConfiguration
	validator *validator.Validate
	viper     *viper.Viper
}

// NewConfigurationManager creates a new configuration manager
func NewConfigurationManager() *ConfigurationManager {
	v := viper.New()
	v.SetConfigName("queue")
	v.SetConfigType("yaml")
	v.AddConfigPath("./config")
	v.AddConfigPath(".")

	// Set defaults
	v.SetDefault("default", "default")
	v.SetDefault("workers.count", 1)
	v.SetDefault("workers.timeout", "30s")
	v.SetDefault("workers.sleep", "1s")
	v.SetDefault("workers.stop_timeout", "10s")
	v.SetDefault("workers.restart", true)
	v.SetDefault("batching.enabled", false)
	v.SetDefault("batching.size", 100)
	v.SetDefault("batching.timeout", "5m")
	v.SetDefault("batching.storage", "database")
	v.SetDefault("batching.cleanup_age", "24h")
	v.SetDefault("monitoring.enabled", false)
	v.SetDefault("monitoring.interval", "30s")
	v.SetDefault("logging.level", "info")
	v.SetDefault("logging.format", "json")
	v.SetDefault("health.enabled", true)
	v.SetDefault("health.interval", "30s")
	v.SetDefault("health.timeout", "5s")
	v.SetDefault("health.failure_threshold", 3)

	// Environment variable support
	v.SetEnvPrefix("QUEUE")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	return &ConfigurationManager{
		validator: validator.New(),
		viper:     v,
	}
}

// LoadConfiguration loads configuration from file and environment
func (m *ConfigurationManager) LoadConfiguration() (*QueueConfiguration, error) {
	// Read configuration file
	if err := m.viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
	}

	// Load environment variables
	m.loadEnvironmentVariables()

	// Unmarshal configuration
	var config QueueConfiguration
	if err := m.viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal configuration: %w", err)
	}

	// Apply defaults
	m.applyDefaults(&config)

	// Validate configuration
	if err := m.validator.Struct(&config); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	// Custom validation
	if err := m.validateConfiguration(&config); err != nil {
		return nil, fmt.Errorf("custom validation failed: %w", err)
	}

	m.config = &config
	return &config, nil
}

// loadEnvironmentVariables loads environment variables with proper parsing
func (m *ConfigurationManager) loadEnvironmentVariables() {
	// Queue-specific environment variables
	if driver := os.Getenv("QUEUE_DEFAULT_DRIVER"); driver != "" {
		m.viper.Set("queues.default.driver", driver)
	}

	if connection := os.Getenv("QUEUE_DEFAULT_CONNECTION"); connection != "" {
		m.viper.Set("queues.default.connection", connection)
	}

	if table := os.Getenv("QUEUE_DEFAULT_TABLE"); table != "" {
		m.viper.Set("queues.default.table", table)
	}

	if queue := os.Getenv("QUEUE_DEFAULT_QUEUE"); queue != "" {
		m.viper.Set("queues.default.queue", queue)
	}

	// Worker configuration
	if count := os.Getenv("QUEUE_WORKERS_COUNT"); count != "" {
		if c, err := strconv.Atoi(count); err == nil {
			m.viper.Set("workers.count", c)
		}
	}

	if timeout := os.Getenv("QUEUE_WORKERS_TIMEOUT"); timeout != "" {
		if t, err := time.ParseDuration(timeout); err == nil {
			m.viper.Set("workers.timeout", t)
		}
	}

	if sleep := os.Getenv("QUEUE_WORKERS_SLEEP"); sleep != "" {
		if s, err := time.ParseDuration(sleep); err == nil {
			m.viper.Set("workers.sleep", s)
		}
	}

	// Redis configuration
	if host := os.Getenv("REDIS_HOST"); host != "" {
		m.viper.Set("redis.host", host)
	}

	if port := os.Getenv("REDIS_PORT"); port != "" {
		if p, err := strconv.Atoi(port); err == nil {
			m.viper.Set("redis.port", p)
		}
	}

	if password := os.Getenv("REDIS_PASSWORD"); password != "" {
		m.viper.Set("redis.password", password)
	}

	if database := os.Getenv("REDIS_DATABASE"); database != "" {
		if db, err := strconv.Atoi(database); err == nil {
			m.viper.Set("redis.database", db)
		}
	}

	// Database configuration
	if dsn := os.Getenv("DATABASE_URL"); dsn != "" {
		m.viper.Set("database.connection", dsn)
	}

	// Encryption configuration
	if enabled := os.Getenv("QUEUE_ENCRYPTION_ENABLED"); enabled != "" {
		if e, err := strconv.ParseBool(enabled); err == nil {
			m.viper.Set("encryption.enabled", e)
		}
	}

	if algorithm := os.Getenv("QUEUE_ENCRYPTION_ALGORITHM"); algorithm != "" {
		m.viper.Set("encryption.algorithm", algorithm)
	}

	if keyID := os.Getenv("QUEUE_ENCRYPTION_KEY_ID"); keyID != "" {
		m.viper.Set("encryption.key_id", keyID)
	}

	if keyPath := os.Getenv("QUEUE_ENCRYPTION_KEY_PATH"); keyPath != "" {
		m.viper.Set("encryption.key_path", keyPath)
	}

	// Monitoring configuration
	if enabled := os.Getenv("QUEUE_MONITORING_ENABLED"); enabled != "" {
		if e, err := strconv.ParseBool(enabled); err == nil {
			m.viper.Set("monitoring.enabled", e)
		}
	}

	if metrics := os.Getenv("QUEUE_MONITORING_METRICS"); metrics != "" {
		if metricsEnabled, err := strconv.ParseBool(metrics); err == nil {
			m.viper.Set("monitoring.metrics", metricsEnabled)
		}
	}

	if prometheus := os.Getenv("QUEUE_MONITORING_PROMETHEUS"); prometheus != "" {
		if p, err := strconv.ParseBool(prometheus); err == nil {
			m.viper.Set("monitoring.prometheus", p)
		}
	}
}

// applyDefaults applies default values to configuration
func (m *ConfigurationManager) applyDefaults(config *QueueConfiguration) {
	// Ensure default queue exists
	if config.Queues == nil {
		config.Queues = make(map[string]QueueConfig)
	}

	if _, exists := config.Queues[config.Default]; !exists {
		config.Queues[config.Default] = QueueConfig{
			Driver:  "database",
			Table:   "jobs",
			Queue:   "default",
			MaxJobs: 1000,
			Timeout: 30 * time.Second,
			Retry: RetryConfiguration{
				Attempts:    3,
				Delay:       time.Second,
				Multiplier:  2.0,
				MaxDelay:    5 * time.Minute,
				BackoffType: "exponential",
			},
			Priority: PriorityConfiguration{
				Enabled: false,
				Levels:  5,
				Default: 0,
			},
			RateLimit: RateLimitConfiguration{
				Enabled:   false,
				Algorithm: "token_bucket",
				Limit:     100,
				Window:    time.Minute,
				Burst:     10,
			},
			Serialization: SerializationConfiguration{
				Format:      "json",
				Compression: false,
				Version:     "1.0",
			},
		}
	}

	// Apply queue-specific defaults
	for name, queueConfig := range config.Queues {
		if queueConfig.MaxJobs == 0 {
			queueConfig.MaxJobs = 1000
		}
		if queueConfig.Timeout == 0 {
			queueConfig.Timeout = 30 * time.Second
		}
		if queueConfig.Retry.Attempts == 0 {
			queueConfig.Retry.Attempts = 3
		}
		if queueConfig.Retry.Delay == 0 {
			queueConfig.Retry.Delay = time.Second
		}
		if queueConfig.Retry.Multiplier == 0 {
			queueConfig.Retry.Multiplier = 2.0
		}
		if queueConfig.Retry.MaxDelay == 0 {
			queueConfig.Retry.MaxDelay = 5 * time.Minute
		}
		if queueConfig.Retry.BackoffType == "" {
			queueConfig.Retry.BackoffType = "exponential"
		}
		if queueConfig.Serialization.Format == "" {
			queueConfig.Serialization.Format = "json"
		}
		if queueConfig.Serialization.Version == "" {
			queueConfig.Serialization.Version = "1.0"
		}

		config.Queues[name] = queueConfig
	}

	// Worker defaults
	if config.Workers.Count == 0 {
		config.Workers.Count = 1
	}
	if config.Workers.Timeout == 0 {
		config.Workers.Timeout = 30 * time.Second
	}
	if config.Workers.Sleep == 0 {
		config.Workers.Sleep = time.Second
	}
	if config.Workers.StopTimeout == 0 {
		config.Workers.StopTimeout = 10 * time.Second
	}

	// Batch defaults
	if config.Batching.Size == 0 {
		config.Batching.Size = 100
	}
	if config.Batching.Timeout == 0 {
		config.Batching.Timeout = 5 * time.Minute
	}
	if config.Batching.Storage == "" {
		config.Batching.Storage = "database"
	}
	if config.Batching.CleanupAge == 0 {
		config.Batching.CleanupAge = 24 * time.Hour
	}

	// Monitoring defaults
	if config.Monitoring.Interval == 0 {
		config.Monitoring.Interval = 30 * time.Second
	}

	// Logging defaults
	if config.Logging.Level == "" {
		config.Logging.Level = "info"
	}
	if config.Logging.Format == "" {
		config.Logging.Format = "json"
	}

	// Health defaults
	if config.Health.Interval == 0 {
		config.Health.Interval = 30 * time.Second
	}
	if config.Health.Timeout == 0 {
		config.Health.Timeout = 5 * time.Second
	}
	if config.Health.FailureThreshold == 0 {
		config.Health.FailureThreshold = 3
	}
}

// validateConfiguration performs custom validation
func (m *ConfigurationManager) validateConfiguration(config *QueueConfiguration) error {
	// Validate default queue exists
	if _, exists := config.Queues[config.Default]; !exists {
		return fmt.Errorf("default queue '%s' not found in configuration", config.Default)
	}

	// Validate queue configurations
	for name, queueConfig := range config.Queues {
		if err := m.validateQueueConfig(name, queueConfig); err != nil {
			return fmt.Errorf("queue '%s' validation failed: %w", name, err)
		}
	}

	// Validate worker configuration
	if config.Workers.Count < 1 {
		return fmt.Errorf("worker count must be at least 1")
	}

	if config.Workers.Timeout < time.Second {
		return fmt.Errorf("worker timeout must be at least 1 second")
	}

	// Validate batch configuration
	if config.Batching.Enabled {
		if config.Batching.Size < 1 {
			return fmt.Errorf("batch size must be at least 1")
		}
		if config.Batching.Timeout < time.Second {
			return fmt.Errorf("batch timeout must be at least 1 second")
		}
	}

	// Validate encryption configuration
	if config.Encryption.Enabled {
		if config.Encryption.Algorithm == "" {
			return fmt.Errorf("encryption algorithm must be specified when encryption is enabled")
		}
		if config.Encryption.KeyID == "" {
			return fmt.Errorf("encryption key ID must be specified when encryption is enabled")
		}
	}

	return nil
}

// validateQueueConfig validates a specific queue configuration
func (m *ConfigurationManager) validateQueueConfig(name string, config QueueConfig) error {
	if config.Driver == "" {
		return fmt.Errorf("driver is required")
	}

	if config.Queue == "" {
		return fmt.Errorf("queue name is required")
	}

	if config.MaxJobs < 1 {
		return fmt.Errorf("max_jobs must be at least 1")
	}

	if config.Timeout < time.Second {
		return fmt.Errorf("timeout must be at least 1 second")
	}

	// Validate retry configuration
	if config.Retry.Attempts < 0 {
		return fmt.Errorf("retry attempts cannot be negative")
	}

	if config.Retry.Multiplier < 1.0 {
		return fmt.Errorf("retry multiplier must be at least 1.0")
	}

	// Validate priority configuration
	if config.Priority.Enabled {
		if config.Priority.Levels < 1 || config.Priority.Levels > 10 {
			return fmt.Errorf("priority levels must be between 1 and 10")
		}
		if config.Priority.Default < 0 || config.Priority.Default >= config.Priority.Levels {
			return fmt.Errorf("default priority must be between 0 and %d", config.Priority.Levels-1)
		}
	}

	// Validate rate limit configuration
	if config.RateLimit.Enabled {
		if config.RateLimit.Limit < 1 {
			return fmt.Errorf("rate limit must be at least 1")
		}
		if config.RateLimit.Window < time.Second {
			return fmt.Errorf("rate limit window must be at least 1 second")
		}
		if config.RateLimit.Burst < 1 {
			return fmt.Errorf("rate limit burst must be at least 1")
		}
	}

	return nil
}

// GetConfiguration returns the current configuration
func (m *ConfigurationManager) GetConfiguration() *QueueConfiguration {
	return m.config
}

// GetQueueConfig returns configuration for a specific queue
func (m *ConfigurationManager) GetQueueConfig(name string) (QueueConfig, error) {
	if m.config == nil {
		return QueueConfig{}, fmt.Errorf("configuration not loaded")
	}

	if name == "" {
		name = m.config.Default
	}

	config, exists := m.config.Queues[name]
	if !exists {
		return QueueConfig{}, fmt.Errorf("queue configuration not found: %s", name)
	}

	return config, nil
}

// UpdateConfiguration updates the configuration dynamically
func (m *ConfigurationManager) UpdateConfiguration(config *QueueConfiguration) error {
	// Validate the new configuration
	if err := m.validator.Struct(config); err != nil {
		return fmt.Errorf("configuration validation failed: %w", err)
	}

	if err := m.validateConfiguration(config); err != nil {
		return fmt.Errorf("custom validation failed: %w", err)
	}

	m.config = config
	return nil
}

// ReloadConfiguration reloads configuration from file and environment
func (m *ConfigurationManager) ReloadConfiguration() (*QueueConfiguration, error) {
	return m.LoadConfiguration()
}

// SaveConfiguration saves configuration to file
func (m *ConfigurationManager) SaveConfiguration(config *QueueConfiguration) error {
	m.viper.Set("default", config.Default)
	m.viper.Set("queues", config.Queues)
	m.viper.Set("workers", config.Workers)
	m.viper.Set("batching", config.Batching)
	m.viper.Set("encryption", config.Encryption)
	m.viper.Set("monitoring", config.Monitoring)
	m.viper.Set("logging", config.Logging)
	m.viper.Set("health", config.Health)

	return m.viper.WriteConfig()
}

// ConfigurationBuilder provides a fluent interface for building configurations
type ConfigurationBuilder struct {
	config *QueueConfiguration
}

// NewConfigurationBuilder creates a new configuration builder
func NewConfigurationBuilder() *ConfigurationBuilder {
	return &ConfigurationBuilder{
		config: &QueueConfiguration{
			Default: "default",
			Queues:  make(map[string]QueueConfig),
			Workers: WorkerConfiguration{
				Count:       1,
				Timeout:     30 * time.Second,
				Sleep:       time.Second,
				StopTimeout: 10 * time.Second,
				Restart:     true,
			},
			Batching: BatchConfiguration{
				Enabled:    false,
				Size:       100,
				Timeout:    5 * time.Minute,
				Storage:    "database",
				CleanupAge: 24 * time.Hour,
			},
			Monitoring: MonitoringConfiguration{
				Enabled:  false,
				Interval: 30 * time.Second,
			},
			Logging: LoggingConfiguration{
				Level:  "info",
				Format: "json",
			},
			Health: HealthConfiguration{
				Enabled:          true,
				Interval:         30 * time.Second,
				Timeout:          5 * time.Second,
				FailureThreshold: 3,
			},
		},
	}
}

// WithDefaultQueue sets the default queue
func (b *ConfigurationBuilder) WithDefaultQueue(name string) *ConfigurationBuilder {
	b.config.Default = name
	return b
}

// WithQueue adds a queue configuration
func (b *ConfigurationBuilder) WithQueue(name string, config QueueConfig) *ConfigurationBuilder {
	b.config.Queues[name] = config
	return b
}

// WithWorkers sets worker configuration
func (b *ConfigurationBuilder) WithWorkers(config WorkerConfiguration) *ConfigurationBuilder {
	b.config.Workers = config
	return b
}

// WithBatching sets batch configuration
func (b *ConfigurationBuilder) WithBatching(config BatchConfiguration) *ConfigurationBuilder {
	b.config.Batching = config
	return b
}

// WithEncryption sets encryption configuration
func (b *ConfigurationBuilder) WithEncryption(config EncryptionConfiguration) *ConfigurationBuilder {
	b.config.Encryption = config
	return b
}

// WithMonitoring sets monitoring configuration
func (b *ConfigurationBuilder) WithMonitoring(config MonitoringConfiguration) *ConfigurationBuilder {
	b.config.Monitoring = config
	return b
}

// WithLogging sets logging configuration
func (b *ConfigurationBuilder) WithLogging(config LoggingConfiguration) *ConfigurationBuilder {
	b.config.Logging = config
	return b
}

// WithHealth sets health configuration
func (b *ConfigurationBuilder) WithHealth(config HealthConfiguration) *ConfigurationBuilder {
	b.config.Health = config
	return b
}

// Build builds the configuration
func (b *ConfigurationBuilder) Build() *QueueConfiguration {
	return b.config
}

// EnvironmentConfigurationLoader loads configuration from environment variables
type EnvironmentConfigurationLoader struct {
	prefix string
}

// NewEnvironmentConfigurationLoader creates a new environment configuration loader
func NewEnvironmentConfigurationLoader(prefix string) *EnvironmentConfigurationLoader {
	return &EnvironmentConfigurationLoader{
		prefix: prefix,
	}
}

// LoadConfiguration loads configuration from environment variables
func (l *EnvironmentConfigurationLoader) LoadConfiguration() (*QueueConfiguration, error) {
	config := &QueueConfiguration{
		Default: l.getEnvString("DEFAULT", "default"),
		Queues:  make(map[string]QueueConfig),
		Workers: WorkerConfiguration{
			Count:       l.getEnvInt("WORKERS_COUNT", 1),
			Timeout:     l.getEnvDuration("WORKERS_TIMEOUT", 30*time.Second),
			Sleep:       l.getEnvDuration("WORKERS_SLEEP", time.Second),
			StopTimeout: l.getEnvDuration("WORKERS_STOP_TIMEOUT", 10*time.Second),
			Restart:     l.getEnvBool("WORKERS_RESTART", true),
		},
		Batching: BatchConfiguration{
			Enabled:    l.getEnvBool("BATCHING_ENABLED", false),
			Size:       l.getEnvInt("BATCHING_SIZE", 100),
			Timeout:    l.getEnvDuration("BATCHING_TIMEOUT", 5*time.Minute),
			Storage:    l.getEnvString("BATCHING_STORAGE", "database"),
			CleanupAge: l.getEnvDuration("BATCHING_CLEANUP_AGE", 24*time.Hour),
		},
		Encryption: EncryptionConfiguration{
			Enabled:   l.getEnvBool("ENCRYPTION_ENABLED", false),
			Algorithm: l.getEnvString("ENCRYPTION_ALGORITHM", "aes256gcm"),
			KeyID:     l.getEnvString("ENCRYPTION_KEY_ID", ""),
			KeyPath:   l.getEnvString("ENCRYPTION_KEY_PATH", ""),
		},
		Monitoring: MonitoringConfiguration{
			Enabled:    l.getEnvBool("MONITORING_ENABLED", false),
			Interval:   l.getEnvDuration("MONITORING_INTERVAL", 30*time.Second),
			Metrics:    l.getEnvBool("MONITORING_METRICS", false),
			Prometheus: l.getEnvBool("MONITORING_PROMETHEUS", false),
			StatsD:     l.getEnvBool("MONITORING_STATSD", false),
			Dashboard:  l.getEnvBool("MONITORING_DASHBOARD", false),
		},
		Logging: LoggingConfiguration{
			Level:      l.getEnvString("LOGGING_LEVEL", "info"),
			Format:     l.getEnvString("LOGGING_FORMAT", "json"),
			Output:     l.getEnvString("LOGGING_OUTPUT", ""),
			Structured: l.getEnvBool("LOGGING_STRUCTURED", true),
		},
		Health: HealthConfiguration{
			Enabled:          l.getEnvBool("HEALTH_ENABLED", true),
			Interval:         l.getEnvDuration("HEALTH_INTERVAL", 30*time.Second),
			Timeout:          l.getEnvDuration("HEALTH_TIMEOUT", 5*time.Second),
			Endpoint:         l.getEnvString("HEALTH_ENDPOINT", "/health"),
			FailureThreshold: l.getEnvInt("HEALTH_FAILURE_THRESHOLD", 3),
		},
	}

	// Load default queue configuration
	defaultQueueConfig := QueueConfig{
		Driver:     l.getEnvString("DEFAULT_DRIVER", "database"),
		Connection: l.getEnvString("DEFAULT_CONNECTION", ""),
		Table:      l.getEnvString("DEFAULT_TABLE", "jobs"),
		Queue:      l.getEnvString("DEFAULT_QUEUE", "default"),
		MaxJobs:    l.getEnvInt("DEFAULT_MAX_JOBS", 1000),
		Timeout:    l.getEnvDuration("DEFAULT_TIMEOUT", 30*time.Second),
		Retry: RetryConfiguration{
			Attempts:    l.getEnvInt("DEFAULT_RETRY_ATTEMPTS", 3),
			Delay:       l.getEnvDuration("DEFAULT_RETRY_DELAY", time.Second),
			Multiplier:  l.getEnvFloat("DEFAULT_RETRY_MULTIPLIER", 2.0),
			MaxDelay:    l.getEnvDuration("DEFAULT_RETRY_MAX_DELAY", 5*time.Minute),
			BackoffType: l.getEnvString("DEFAULT_RETRY_BACKOFF_TYPE", "exponential"),
		},
		Priority: PriorityConfiguration{
			Enabled: l.getEnvBool("DEFAULT_PRIORITY_ENABLED", false),
			Levels:  l.getEnvInt("DEFAULT_PRIORITY_LEVELS", 5),
			Default: l.getEnvInt("DEFAULT_PRIORITY_DEFAULT", 0),
		},
		RateLimit: RateLimitConfiguration{
			Enabled:   l.getEnvBool("DEFAULT_RATE_LIMIT_ENABLED", false),
			Algorithm: l.getEnvString("DEFAULT_RATE_LIMIT_ALGORITHM", "token_bucket"),
			Limit:     l.getEnvInt("DEFAULT_RATE_LIMIT_LIMIT", 100),
			Window:    l.getEnvDuration("DEFAULT_RATE_LIMIT_WINDOW", time.Minute),
			Burst:     l.getEnvInt("DEFAULT_RATE_LIMIT_BURST", 10),
		},
		Serialization: SerializationConfiguration{
			Format:      l.getEnvString("DEFAULT_SERIALIZATION_FORMAT", "json"),
			Compression: l.getEnvBool("DEFAULT_SERIALIZATION_COMPRESSION", false),
			Version:     l.getEnvString("DEFAULT_SERIALIZATION_VERSION", "1.0"),
		},
	}

	config.Queues[config.Default] = defaultQueueConfig

	return config, nil
}

// Helper methods for environment variable parsing
func (l *EnvironmentConfigurationLoader) getEnvString(key, defaultValue string) string {
	if value := os.Getenv(l.prefix + "_" + key); value != "" {
		return value
	}
	return defaultValue
}

func (l *EnvironmentConfigurationLoader) getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(l.prefix + "_" + key); value != "" {
		if i, err := strconv.Atoi(value); err == nil {
			return i
		}
	}
	return defaultValue
}

func (l *EnvironmentConfigurationLoader) getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(l.prefix + "_" + key); value != "" {
		if b, err := strconv.ParseBool(value); err == nil {
			return b
		}
	}
	return defaultValue
}

func (l *EnvironmentConfigurationLoader) getEnvFloat(key string, defaultValue float64) float64 {
	if value := os.Getenv(l.prefix + "_" + key); value != "" {
		if f, err := strconv.ParseFloat(value, 64); err == nil {
			return f
		}
	}
	return defaultValue
}

func (l *EnvironmentConfigurationLoader) getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(l.prefix + "_" + key); value != "" {
		if d, err := time.ParseDuration(value); err == nil {
			return d
		}
	}
	return defaultValue
}
