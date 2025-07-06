package logger

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// LogLevel represents the log level
type LogLevel int

const (
	DebugLevel LogLevel = iota
	InfoLevel
	WarnLevel
	ErrorLevel
	FatalLevel
)

// Logger interface similar to Laravel's logger
type Logger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)

	// Contextual logging
	WithContext(ctx context.Context) Logger
	WithFields(fields ...Field) Logger
	WithChannel(channel string) Logger

	// Laravel-like methods
	Emergency(msg string, fields ...Field)
	Alert(msg string, fields ...Field)
	Critical(msg string, fields ...Field)
	Notice(msg string, fields ...Field)

	// Structured logging
	Log(level LogLevel, msg string, fields ...Field)

	// Channel methods
	Channel(name string) Logger
	Stack(channels ...string) Logger

	// Laravel-like convenience methods
	Write(level LogLevel, msg string, context map[string]interface{})
	Listen(callback func(LogEntry))

	// Performance logging
	Profile(name string) func() // Returns a function to call when done

	// Deprecation logging
	Deprecation(msg string, fields ...Field)

	// Conditional logging
	When(condition bool) ConditionalLogger
	Unless(condition bool) ConditionalLogger

	// Sync flushes any buffered log entries
	Sync() error
}

// Field represents a log field
type Field struct {
	Key   string
	Value interface{}
}

// String creates a string field
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

// Int creates an int field
func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

// Int64 creates an int64 field
func Int64(key string, value int64) Field {
	return Field{Key: key, Value: value}
}

// Error creates an error field
func Error(value error) Field {
	return Field{Key: "error", Value: value}
}

// Float64 creates a float64 field
func Float64(key string, value float64) Field {
	return Field{Key: key, Value: value}
}

// Bool creates a bool field
func Bool(key string, value bool) Field {
	return Field{Key: key, Value: value}
}

// Time creates a time field
func Time(key string, value time.Time) Field {
	return Field{Key: key, Value: value}
}

// Duration creates a duration field
func Duration(key string, value time.Duration) Field {
	return Field{Key: key, Value: value}
}

// ErrorField creates an error field
func ErrorField(err error) Field {
	return Field{Key: "error", Value: err}
}

// Any creates a field with any value
func Any(key string, value interface{}) Field {
	return Field{Key: key, Value: value}
}

// LogEntry represents a log entry for listeners
type LogEntry struct {
	Level     LogLevel
	Message   string
	Fields    []Field
	Context   map[string]interface{}
	Timestamp time.Time
	Channel   string
}

// ConditionalLogger allows conditional logging
type ConditionalLogger interface {
	Debug(msg string, fields ...Field)
	Info(msg string, fields ...Field)
	Warn(msg string, fields ...Field)
	Error(msg string, fields ...Field)
	Fatal(msg string, fields ...Field)
	Log(level LogLevel, msg string, fields ...Field)
}

// conditionalLogger implements ConditionalLogger
type conditionalLogger struct {
	logger    Logger
	condition bool
}

func (c *conditionalLogger) Debug(msg string, fields ...Field) {
	if c.condition {
		c.logger.Debug(msg, fields...)
	}
}

func (c *conditionalLogger) Info(msg string, fields ...Field) {
	if c.condition {
		c.logger.Info(msg, fields...)
	}
}

func (c *conditionalLogger) Warn(msg string, fields ...Field) {
	if c.condition {
		c.logger.Warn(msg, fields...)
	}
}

func (c *conditionalLogger) Error(msg string, fields ...Field) {
	if c.condition {
		c.logger.Error(msg, fields...)
	}
}

func (c *conditionalLogger) Fatal(msg string, fields ...Field) {
	if c.condition {
		c.logger.Fatal(msg, fields...)
	}
}

func (c *conditionalLogger) Log(level LogLevel, msg string, fields ...Field) {
	if c.condition {
		c.logger.Log(level, msg, fields...)
	}
}

// ZapLogger implements Logger interface using zap
type ZapLogger struct {
	logger    *zap.Logger
	sugar     *zap.SugaredLogger
	config    *Config
	channels  map[string]*zap.Logger
	listeners []func(LogEntry)
}

// Config represents logger configuration
type Config struct {
	Level        LogLevel
	Environment  string
	Channels     map[string]ChannelConfig
	DefaultStack []string
	Deprecations DeprecationConfig
	Replace      map[string]string
}

// ChannelConfig represents channel configuration
type ChannelConfig struct {
	Driver     string
	Path       string
	Level      LogLevel
	Format     string
	MaxSize    int               // Maximum size in MB before rotation
	MaxBackups int               // Maximum number of backup files
	MaxAge     int               // Maximum age in days
	Compress   bool              // Whether to compress rotated files
	Permission string            // File permissions (e.g., "0644")
	Bubble     bool              // Whether to bubble up to parent handlers
	URL        string            // For remote logging (webhook, slack, etc.)
	Headers    map[string]string // HTTP headers for webhook logging
}

// DeprecationConfig represents deprecation logging configuration
type DeprecationConfig struct {
	Channel     string
	Trace       bool
	IgnorePaths []string
}

// NewLogger creates a new zap-based logger
func NewLogger(config *Config) (Logger, error) {
	if config == nil {
		config = &Config{
			Level:       InfoLevel,
			Environment: "production",
			Channels:    make(map[string]ChannelConfig),
		}
	}

	// Create the main logger
	zapConfig := zap.NewProductionConfig()
	if config.Environment == "development" {
		zapConfig = zap.NewDevelopmentConfig()
	}

	// Set log level
	zapConfig.Level = zap.NewAtomicLevelAt(zapLevelFromLogLevel(config.Level))

	// Create logger
	logger, err := zapConfig.Build(
		zap.AddCaller(),
		zap.AddCallerSkip(1),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create logger: %w", err)
	}

	zapLogger := &ZapLogger{
		logger:   logger,
		sugar:    logger.Sugar(),
		config:   config,
		channels: make(map[string]*zap.Logger),
	}

	// Initialize channels
	for name, channelConfig := range config.Channels {
		channelLogger, err := zapLogger.createChannelLogger(name, channelConfig)
		if err != nil {
			return nil, fmt.Errorf("failed to create channel %s: %w", name, err)
		}
		zapLogger.channels[name] = channelLogger
	}

	return zapLogger, nil
}

// createChannelLogger creates a logger for a specific channel
func (l *ZapLogger) createChannelLogger(name string, config ChannelConfig) (*zap.Logger, error) {
	var core zapcore.Core

	switch config.Driver {
	case "file":
		if config.Path == "" {
			config.Path = fmt.Sprintf("storage/logs/%s.log", name)
		}

		// Ensure directory exists
		if err := os.MkdirAll(filepath.Dir(config.Path), 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory: %w", err)
		}

		// Create file writer
		file, err := os.OpenFile(config.Path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file: %w", err)
		}

		encoder := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
		if config.Format == "console" {
			encoder = zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
		}

		core = zapcore.NewCore(
			encoder,
			zapcore.AddSync(file),
			zapLevelFromLogLevel(config.Level),
		)

	case "stderr":
		encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
		core = zapcore.NewCore(
			encoder,
			zapcore.AddSync(os.Stderr),
			zapLevelFromLogLevel(config.Level),
		)

	default:
		// Default to console
		encoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
		core = zapcore.NewCore(
			encoder,
			zapcore.AddSync(os.Stdout),
			zapLevelFromLogLevel(config.Level),
		)
	}

	return zap.New(core, zap.AddCaller(), zap.AddCallerSkip(1)), nil
}

// zapLevelFromLogLevel converts our LogLevel to zap level
func zapLevelFromLogLevel(level LogLevel) zapcore.Level {
	switch level {
	case DebugLevel:
		return zapcore.DebugLevel
	case InfoLevel:
		return zapcore.InfoLevel
	case WarnLevel:
		return zapcore.WarnLevel
	case ErrorLevel:
		return zapcore.ErrorLevel
	case FatalLevel:
		return zapcore.FatalLevel
	default:
		return zapcore.InfoLevel
	}
}

// fieldsToZapFields converts our fields to zap fields
func fieldsToZapFields(fields []Field) []zap.Field {
	zapFields := make([]zap.Field, len(fields))
	for i, field := range fields {
		zapFields[i] = zap.Any(field.Key, field.Value)
	}
	return zapFields
}

// Debug logs a debug message
func (l *ZapLogger) Debug(msg string, fields ...Field) {
	l.logger.Debug(msg, fieldsToZapFields(fields)...)
	l.notifyListeners(DebugLevel, msg, fields, "")
}

// Info logs an info message
func (l *ZapLogger) Info(msg string, fields ...Field) {
	l.logger.Info(msg, fieldsToZapFields(fields)...)
	l.notifyListeners(InfoLevel, msg, fields, "")
}

// Warn logs a warning message
func (l *ZapLogger) Warn(msg string, fields ...Field) {
	l.logger.Warn(msg, fieldsToZapFields(fields)...)
}

// Error logs an error message
func (l *ZapLogger) Error(msg string, fields ...Field) {
	l.logger.Error(msg, fieldsToZapFields(fields)...)
	l.notifyListeners(ErrorLevel, msg, fields, "")
}

// Fatal logs a fatal message
func (l *ZapLogger) Fatal(msg string, fields ...Field) {
	l.logger.Fatal(msg, fieldsToZapFields(fields)...)
}

// Emergency logs an emergency message (maps to Fatal in zap)
func (l *ZapLogger) Emergency(msg string, fields ...Field) {
	l.logger.Fatal(msg, fieldsToZapFields(fields)...)
}

// Alert logs an alert message (maps to Error in zap)
func (l *ZapLogger) Alert(msg string, fields ...Field) {
	l.logger.Error(msg, fieldsToZapFields(fields)...)
}

// Critical logs a critical message (maps to Error in zap)
func (l *ZapLogger) Critical(msg string, fields ...Field) {
	l.logger.Error(msg, fieldsToZapFields(fields)...)
}

// Notice logs a notice message (maps to Info in zap)
func (l *ZapLogger) Notice(msg string, fields ...Field) {
	l.logger.Info(msg, fieldsToZapFields(fields)...)
}

// Log logs a message at the specified level
func (l *ZapLogger) Log(level LogLevel, msg string, fields ...Field) {
	zapLevel := zapLevelFromLogLevel(level)
	l.logger.Log(zapLevel, msg, fieldsToZapFields(fields)...)
}

// WithContext returns a logger with context
func (l *ZapLogger) WithContext(ctx context.Context) Logger {
	// Extract relevant context values
	fields := []Field{}

	if requestID := ctx.Value("request_id"); requestID != nil {
		fields = append(fields, String("request_id", requestID.(string)))
	}

	if userID := ctx.Value("user_id"); userID != nil {
		fields = append(fields, String("user_id", userID.(string)))
	}

	if traceID := ctx.Value("trace_id"); traceID != nil {
		fields = append(fields, String("trace_id", traceID.(string)))
	}

	return l.WithFields(fields...)
}

// WithFields returns a logger with additional fields
func (l *ZapLogger) WithFields(fields ...Field) Logger {
	newLogger := l.logger.With(fieldsToZapFields(fields)...)
	return &ZapLogger{
		logger:   newLogger,
		sugar:    newLogger.Sugar(),
		config:   l.config,
		channels: l.channels,
	}
}

// WithChannel returns a logger with a specific channel
func (l *ZapLogger) WithChannel(channel string) Logger {
	if channelLogger, exists := l.channels[channel]; exists {
		return &ZapLogger{
			logger:   channelLogger,
			sugar:    channelLogger.Sugar(),
			config:   l.config,
			channels: l.channels,
		}
	}
	return l
}

// Channel returns a logger for a specific channel
func (l *ZapLogger) Channel(name string) Logger {
	return l.WithChannel(name)
}

// Stack returns a logger that writes to multiple channels
func (l *ZapLogger) Stack(channels ...string) Logger {
	var cores []zapcore.Core

	// Add main logger core
	cores = append(cores, l.logger.Core())

	// Add channel cores
	for _, channel := range channels {
		if channelLogger, exists := l.channels[channel]; exists {
			cores = append(cores, channelLogger.Core())
		}
	}

	// Create multi-core logger
	multiCore := zapcore.NewTee(cores...)
	stackLogger := zap.New(multiCore, zap.AddCaller(), zap.AddCallerSkip(1))

	return &ZapLogger{
		logger:   stackLogger,
		sugar:    stackLogger.Sugar(),
		config:   l.config,
		channels: l.channels,
	}
}

// Sync flushes any buffered log entries
func (l *ZapLogger) Sync() error {
	return l.logger.Sync()
}

// Global logger instance
var globalLogger Logger

// SetGlobalLogger sets the global logger
func SetGlobalLogger(logger Logger) {
	globalLogger = logger
}

// GetGlobalLogger returns the global logger
func GetGlobalLogger() Logger {
	if globalLogger == nil {
		// Create a default logger if none exists
		logger, _ := NewLogger(nil)
		globalLogger = logger
	}
	return globalLogger
}

// Helper functions for global logging
func Debug(msg string, fields ...Field) {
	GetGlobalLogger().Debug(msg, fields...)
}

func Info(msg string, fields ...Field) {
	GetGlobalLogger().Info(msg, fields...)
}

func Warn(msg string, fields ...Field) {
	GetGlobalLogger().Warn(msg, fields...)
}

func ErrorLog(msg string, fields ...Field) {
	GetGlobalLogger().Error(msg, fields...)
}

func Fatal(msg string, fields ...Field) {
	GetGlobalLogger().Fatal(msg, fields...)
}

func WithContext(ctx context.Context) Logger {
	return GetGlobalLogger().WithContext(ctx)
}

func WithFields(fields ...Field) Logger {
	return GetGlobalLogger().WithFields(fields...)
}

func Channel(name string) Logger {
	return GetGlobalLogger().Channel(name)
}

// Write implements Laravel-like write method
func (l *ZapLogger) Write(level LogLevel, msg string, context map[string]interface{}) {
	fields := make([]Field, 0, len(context))
	for k, v := range context {
		fields = append(fields, Any(k, v))
	}
	l.Log(level, msg, fields...)
}

// Listen adds a listener for log entries
func (l *ZapLogger) Listen(callback func(LogEntry)) {
	l.listeners = append(l.listeners, callback)
}

// Profile creates a performance logger that measures execution time
func (l *ZapLogger) Profile(name string) func() {
	start := time.Now()
	return func() {
		duration := time.Since(start)
		l.Info("Profile completed",
			String("name", name),
			Duration("duration", duration),
		)
	}
}

// Deprecation logs deprecation warnings
func (l *ZapLogger) Deprecation(msg string, fields ...Field) {
	// Add deprecation context
	deprecationFields := append(fields,
		String("type", "deprecation"),
		Time("timestamp", time.Now()),
	)

	// Use deprecation channel if configured
	if l.config.Deprecations.Channel != "" {
		if depLogger, exists := l.channels[l.config.Deprecations.Channel]; exists {
			depLogger.Warn(msg, fieldsToZapFields(deprecationFields)...)
			return
		}
	}

	// Fallback to main logger
	l.Warn(msg, deprecationFields...)
}

// When returns a conditional logger that logs only when condition is true
func (l *ZapLogger) When(condition bool) ConditionalLogger {
	return &conditionalLogger{
		logger:    l,
		condition: condition,
	}
}

// Unless returns a conditional logger that logs only when condition is false
func (l *ZapLogger) Unless(condition bool) ConditionalLogger {
	return &conditionalLogger{
		logger:    l,
		condition: !condition,
	}
}

// notifyListeners notifies all registered listeners
func (l *ZapLogger) notifyListeners(level LogLevel, msg string, fields []Field, channel string) {
	if len(l.listeners) == 0 {
		return
	}

	entry := LogEntry{
		Level:     level,
		Message:   msg,
		Fields:    fields,
		Timestamp: time.Now(),
		Channel:   channel,
	}

	for _, listener := range l.listeners {
		go listener(entry) // Async notification
	}
}
