package logger

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"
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

// String returns the string representation of the log level
func (l LogLevel) String() string {
	switch l {
	case DebugLevel:
		return "DEBUG"
	case InfoLevel:
		return "INFO"
	case WarnLevel:
		return "WARN"
	case ErrorLevel:
		return "ERROR"
	case FatalLevel:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Logger interface defines logging methods
type Logger interface {
	Debug(message string)
	Info(message string)
	Warn(message string)
	Error(message string)
	Fatal(message string)
	Log(level LogLevel, message string)
	SetLevel(level LogLevel)
	GetLevel() LogLevel
}

// StandardLogger implements the Logger interface
type StandardLogger struct {
	level   LogLevel
	channel string
	logger  *log.Logger
}

// NewLogger creates a new logger instance
func NewLogger(level, channel string) Logger {
	logLevel := parseLogLevel(level)
	
	logger := &StandardLogger{
		level:   logLevel,
		channel: channel,
		logger:  log.New(os.Stdout, "", 0),
	}
	
	return logger
}

// parseLogLevel parses a string log level to LogLevel
func parseLogLevel(level string) LogLevel {
	switch strings.ToUpper(level) {
	case "DEBUG":
		return DebugLevel
	case "INFO":
		return InfoLevel
	case "WARN", "WARNING":
		return WarnLevel
	case "ERROR":
		return ErrorLevel
	case "FATAL":
		return FatalLevel
	default:
		return InfoLevel
	}
}

// Debug logs a debug message
func (l *StandardLogger) Debug(message string) {
	l.Log(DebugLevel, message)
}

// Info logs an info message
func (l *StandardLogger) Info(message string) {
	l.Log(InfoLevel, message)
}

// Warn logs a warning message
func (l *StandardLogger) Warn(message string) {
	l.Log(WarnLevel, message)
}

// Error logs an error message
func (l *StandardLogger) Error(message string) {
	l.Log(ErrorLevel, message)
}

// Fatal logs a fatal message and exits
func (l *StandardLogger) Fatal(message string) {
	l.Log(FatalLevel, message)
	os.Exit(1)
}

// Log logs a message with the specified level
func (l *StandardLogger) Log(level LogLevel, message string) {
	if level < l.level {
		return
	}
	
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logMessage := fmt.Sprintf("[%s] %s: %s", timestamp, level.String(), message)
	
	// Add color based on level (for terminal output)
	coloredMessage := l.colorizeMessage(level, logMessage)
	
	l.logger.Println(coloredMessage)
}

// SetLevel sets the minimum log level
func (l *StandardLogger) SetLevel(level LogLevel) {
	l.level = level
}

// GetLevel returns the current log level
func (l *StandardLogger) GetLevel() LogLevel {
	return l.level
}

// colorizeMessage adds color to log messages based on level
func (l *StandardLogger) colorizeMessage(level LogLevel, message string) string {
	// ANSI color codes
	const (
		ColorReset  = "\033[0m"
		ColorRed    = "\033[31m"
		ColorYellow = "\033[33m"
		ColorBlue   = "\033[34m"
		ColorGray   = "\033[37m"
		ColorWhite  = "\033[97m"
	)
	
	switch level {
	case DebugLevel:
		return ColorGray + message + ColorReset
	case InfoLevel:
		return ColorBlue + message + ColorReset
	case WarnLevel:
		return ColorYellow + message + ColorReset
	case ErrorLevel:
		return ColorRed + message + ColorReset
	case FatalLevel:
		return ColorRed + message + ColorReset
	default:
		return message
	}
}

// FileLogger logs to a file
type FileLogger struct {
	*StandardLogger
	file *os.File
}

// NewFileLogger creates a new file logger
func NewFileLogger(level, channel, filename string) (Logger, error) {
	file, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, fmt.Errorf("failed to open log file: %w", err)
	}
	
	logLevel := parseLogLevel(level)
	
	logger := &FileLogger{
		StandardLogger: &StandardLogger{
			level:   logLevel,
			channel: channel,
			logger:  log.New(file, "", 0),
		},
		file: file,
	}
	
	return logger, nil
}

// Close closes the file logger
func (f *FileLogger) Close() error {
	return f.file.Close()
}

// colorizeMessage overrides the parent method to not add colors for file output
func (f *FileLogger) colorizeMessage(level LogLevel, message string) string {
	return message
}

// MultiLogger logs to multiple loggers
type MultiLogger struct {
	loggers []Logger
	level   LogLevel
}

// NewMultiLogger creates a logger that writes to multiple loggers
func NewMultiLogger(loggers ...Logger) Logger {
	return &MultiLogger{
		loggers: loggers,
		level:   InfoLevel,
	}
}

// Debug logs a debug message to all loggers
func (m *MultiLogger) Debug(message string) {
	for _, logger := range m.loggers {
		logger.Debug(message)
	}
}

// Info logs an info message to all loggers
func (m *MultiLogger) Info(message string) {
	for _, logger := range m.loggers {
		logger.Info(message)
	}
}

// Warn logs a warning message to all loggers
func (m *MultiLogger) Warn(message string) {
	for _, logger := range m.loggers {
		logger.Warn(message)
	}
}

// Error logs an error message to all loggers
func (m *MultiLogger) Error(message string) {
	for _, logger := range m.loggers {
		logger.Error(message)
	}
}

// Fatal logs a fatal message to all loggers and exits
func (m *MultiLogger) Fatal(message string) {
	for _, logger := range m.loggers {
		logger.Error(message) // Don't call Fatal on sub-loggers to avoid multiple exits
	}
	os.Exit(1)
}

// Log logs a message with the specified level to all loggers
func (m *MultiLogger) Log(level LogLevel, message string) {
	for _, logger := range m.loggers {
		logger.Log(level, message)
	}
}

// SetLevel sets the minimum log level for the multi-logger
func (m *MultiLogger) SetLevel(level LogLevel) {
	m.level = level
	for _, logger := range m.loggers {
		logger.SetLevel(level)
	}
}

// GetLevel returns the current log level
func (m *MultiLogger) GetLevel() LogLevel {
	return m.level
}

// NullLogger is a logger that does nothing
type NullLogger struct{}

// NewNullLogger creates a null logger
func NewNullLogger() Logger {
	return &NullLogger{}
}

// Debug does nothing
func (n *NullLogger) Debug(message string) {}

// Info does nothing
func (n *NullLogger) Info(message string) {}

// Warn does nothing
func (n *NullLogger) Warn(message string) {}

// Error does nothing
func (n *NullLogger) Error(message string) {}

// Fatal does nothing
func (n *NullLogger) Fatal(message string) {}

// Log does nothing
func (n *NullLogger) Log(level LogLevel, message string) {}

// SetLevel does nothing
func (n *NullLogger) SetLevel(level LogLevel) {}

// GetLevel returns InfoLevel
func (n *NullLogger) GetLevel() LogLevel {
	return InfoLevel
}

// Global logger instance
var defaultLogger Logger = NewLogger("info", "default")

// SetDefaultLogger sets the default logger
func SetDefaultLogger(logger Logger) {
	defaultLogger = logger
}

// GetDefaultLogger returns the default logger
func GetDefaultLogger() Logger {
	return defaultLogger
}

// Global logging functions
func Debug(message string) {
	defaultLogger.Debug(message)
}

func Info(message string) {
	defaultLogger.Info(message)
}

func Warn(message string) {
	defaultLogger.Warn(message)
}

func Error(message string) {
	defaultLogger.Error(message)
}

func Fatal(message string) {
	defaultLogger.Fatal(message)
}

func Log(level LogLevel, message string) {
	defaultLogger.Log(level, message)
} 