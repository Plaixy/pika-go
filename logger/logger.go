package logger

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	globalLogger *Logger
	once         sync.Once
)

// Logger wraps logrus logger with custom functionality
type Logger struct {
	logger       *logrus.Logger
	formatter    Formatter
	serviceName  string
	serviceType  string
	extraFields  map[string]interface{}
	mu           sync.RWMutex
}

// Formatter interface for different log formats
type Formatter interface {
	Format(entry *LogEntry) ([]byte, error)
}

// LogEntry represents a single log entry
type LogEntry struct {
	Timestamp   string                 `json:"log_timestamp"`
	Level       string                 `json:"level,omitempty"`
	Message     string                 `json:"message,omitempty"`
	Type        string                 `json:"type,omitempty"`
	ActionType  string                 `json:"action_type,omitempty"`
	UserID      string                 `json:"user_id,omitempty"`
	SessionID   string                 `json:"session_id,omitempty"`
	MessageID   string                 `json:"message_id,omitempty"`
	ElapsedTime float64                `json:"elapsed_time,omitempty"`
	Error       string                 `json:"error,omitempty"`
	FileName    string                 `json:"file_name,omitempty"`
	LineNumber  int                    `json:"line_number,omitempty"`
	Function    string                 `json:"function,omitempty"`
	Extra       map[string]interface{} `json:"-"`
}

// Config for logger initialization
type Config struct {
	ServiceName string                 // Service name (e.g., "chaac", "rosemary")
	ServiceType string                 // Service type for JSON logs
	LogDir      string                 // Log directory
	LogFile     string                 // Log file name
	MaxSize     int                    // Max size in MB
	MaxBackups  int                    // Max number of backups
	MaxAge      int                    // Max age in days
	Compress    bool                   // Compress old logs
	Format      string                 // "json" or "text"
	Level       string                 // Log level
	ExtraFields map[string]interface{} // Extra fields for all logs
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		ServiceName: "pika",
		ServiceType: "pika-service",
		LogDir:      "logs",
		LogFile:     "pika.log",
		MaxSize:     10,
		MaxBackups:  30,
		MaxAge:      30,
		Compress:    true,
		Format:      "json",
		Level:       "info",
		ExtraFields: make(map[string]interface{}),
	}
}

// Initialize creates and returns a logger instance
func Initialize(config *Config) *Logger {
	if config == nil {
		config = DefaultConfig()
	}

	logger := &Logger{
		logger:      logrus.New(),
		serviceName: config.ServiceName,
		serviceType: config.ServiceType,
		extraFields: config.ExtraFields,
	}

	// Set log level
	level, err := logrus.ParseLevel(config.Level)
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.logger.SetLevel(level)

	// Set formatter
	if config.Format == "json" {
		logger.formatter = &JSONFormatter{
			ServiceType: config.ServiceType,
			ExtraFields: config.ExtraFields,
		}
		logger.logger.SetFormatter(&logrusJSONAdapter{formatter: logger.formatter})
	} else {
		logger.formatter = &TextFormatter{}
		logger.logger.SetFormatter(&logrusTextAdapter{formatter: logger.formatter})
	}

	// Create log directory if not exists
	logDir := config.LogDir
	if _, err := os.Stat(logDir); os.IsNotExist(err) {
		os.MkdirAll(logDir, 0755)
	}

	// Set output to rotating file
	logFile := filepath.Join(logDir, config.LogFile)
	logger.logger.SetOutput(&lumberjack.Logger{
		Filename:   logFile,
		MaxSize:    config.MaxSize,
		MaxBackups: config.MaxBackups,
		MaxAge:     config.MaxAge,
		Compress:   config.Compress,
	})

	logger.logger.SetReportCaller(true)

	return logger
}

// GetLogger returns the global logger instance
func GetLogger() *Logger {
	once.Do(func() {
		globalLogger = Initialize(nil)
	})
	return globalLogger
}

// SetGlobalLogger sets the global logger instance
func SetGlobalLogger(logger *Logger) {
	globalLogger = logger
}

// WithField adds a field to the logger
func (l *Logger) WithField(key string, value interface{}) *Logger {
	newLogger := &Logger{
		logger:      l.logger,
		formatter:   l.formatter,
		serviceName: l.serviceName,
		serviceType: l.serviceType,
		extraFields: make(map[string]interface{}),
	}
	
	l.mu.RLock()
	for k, v := range l.extraFields {
		newLogger.extraFields[k] = v
	}
	l.mu.RUnlock()
	
	newLogger.extraFields[key] = value
	return newLogger
}

// WithFields adds multiple fields to the logger
func (l *Logger) WithFields(fields map[string]interface{}) *Logger {
	newLogger := &Logger{
		logger:      l.logger,
		formatter:   l.formatter,
		serviceName: l.serviceName,
		serviceType: l.serviceType,
		extraFields: make(map[string]interface{}),
	}
	
	l.mu.RLock()
	for k, v := range l.extraFields {
		newLogger.extraFields[k] = v
	}
	l.mu.RUnlock()
	
	for k, v := range fields {
		newLogger.extraFields[k] = v
	}
	
	return newLogger
}

// buildEntry creates a LogEntry with caller information
func (l *Logger) buildEntry(level, message string) *LogEntry {
	_, file, line, _ := runtime.Caller(2)
	fileName := filepath.Base(file)
	
	// Get function name
	pc, _, _, _ := runtime.Caller(2)
	funcName := runtime.FuncForPC(pc).Name()
	
	entry := &LogEntry{
		Timestamp:  time.Now().Format("2006-01-02 15:04:05"),
		Level:      level,
		Message:    message,
		Type:       l.serviceType,
		FileName:   fileName,
		LineNumber: line,
		Function:   funcName,
		Extra:      make(map[string]interface{}),
	}
	
	l.mu.RLock()
	for k, v := range l.extraFields {
		entry.Extra[k] = v
	}
	l.mu.RUnlock()
	
	return entry
}

// Info logs an info message
func (l *Logger) Info(message string) {
	entry := l.buildEntry("INFO", message)
	l.logEntry(logrus.InfoLevel, entry)
}

// Infof logs a formatted info message
func (l *Logger) Infof(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.Info(message)
}

// Error logs an error message
func (l *Logger) Error(message string) {
	entry := l.buildEntry("ERROR", message)
	l.logEntry(logrus.ErrorLevel, entry)
}

// Errorf logs a formatted error message
func (l *Logger) Errorf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.Error(message)
}

// Debug logs a debug message
func (l *Logger) Debug(message string) {
	entry := l.buildEntry("DEBUG", message)
	l.logEntry(logrus.DebugLevel, entry)
}

// Debugf logs a formatted debug message
func (l *Logger) Debugf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.Debug(message)
}

// Warn logs a warning message
func (l *Logger) Warn(message string) {
	entry := l.buildEntry("WARN", message)
	l.logEntry(logrus.WarnLevel, entry)
}

// Warnf logs a formatted warning message
func (l *Logger) Warnf(format string, args ...interface{}) {
	message := fmt.Sprintf(format, args...)
	l.Warn(message)
}

// logEntry logs an entry with the appropriate level
func (l *Logger) logEntry(level logrus.Level, entry *LogEntry) {
	fields := logrus.Fields{
		"log_entry": entry,
	}
	
	switch level {
	case logrus.InfoLevel:
		l.logger.WithFields(fields).Info(entry.Message)
	case logrus.ErrorLevel:
		l.logger.WithFields(fields).Error(entry.Message)
	case logrus.DebugLevel:
		l.logger.WithFields(fields).Debug(entry.Message)
	case logrus.WarnLevel:
		l.logger.WithFields(fields).Warn(entry.Message)
	default:
		l.logger.WithFields(fields).Info(entry.Message)
	}
}

// LogJSON logs a structured JSON message (for compatibility with Python logs)
func (l *Logger) LogJSON(data map[string]interface{}) {
	// Add timestamp if not present
	if _, ok := data["log_timestamp"]; !ok {
		data["log_timestamp"] = time.Now().Format("2006-01-02 15:04:05")
	}
	
	// Add type if not present
	if _, ok := data["type"]; !ok && l.serviceType != "" {
		data["type"] = l.serviceType
	}
	
	// Log as JSON
	jsonBytes, _ := json.Marshal(data)
	l.logger.Info(string(jsonBytes))
}