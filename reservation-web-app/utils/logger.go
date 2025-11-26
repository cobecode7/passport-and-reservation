package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

// LogLevel represents the logging level
type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARNING
	ERROR
	FATAL
)

// Logger represents a structured logger
type Logger struct {
	level   LogLevel
	logFile *os.File
}

// Global logger instance
var globalLogger *Logger

// Initialize the global logger
func init() {
	var err error
	globalLogger, err = NewLogger(INFO, "app.log")
	if err != nil {
		log.Printf("Failed to initialize logger: %v", err)
		// Fallback to basic logger
		globalLogger = &Logger{level: INFO}
	}
}

// NewLogger creates a new logger instance
func NewLogger(level LogLevel, logFile string) (*Logger, error) {
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err != nil {
		return nil, err
	}

	return &Logger{
		level:   level,
		logFile: file,
	}, nil
}

// Log logs a message with the specified level and format
func (l *Logger) Log(level LogLevel, format string, args ...interface{}) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	levelStr := l.levelToString(level)
	
	message := fmt.Sprintf("[%s] %s %s\n", timestamp, levelStr, fmt.Sprintf(format, args...))
	
	// Write to file if available
	if l.logFile != nil {
		l.logFile.WriteString(message)
	}
	
	// Write to standard output
	fmt.Print(message)
	
	// Exit on fatal errors
	if level == FATAL {
		os.Exit(1)
	}
}

// LogWithFields logs a structured message with additional fields
func (l *Logger) LogWithFields(level LogLevel, message string, fields map[string]interface{}) {
	if level < l.level {
		return
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	levelStr := l.levelToString(level)
	
	// Format fields
	fieldStr := ""
	for k, v := range fields {
		fieldStr += fmt.Sprintf(" %s=%v", k, v)
	}
	
	logMsg := fmt.Sprintf("[%s] %s %s%s\n", timestamp, levelStr, message, fieldStr)
	
	// Write to file if available
	if l.logFile != nil {
		l.logFile.WriteString(logMsg)
	}
	
	// Write to standard output
	fmt.Print(logMsg)
	
	// Exit on fatal errors
	if level == FATAL {
		os.Exit(1)
	}
}

// Debug logs a debug message
func (l *Logger) Debug(format string, args ...interface{}) {
	l.Log(DEBUG, format, args...)
}

// Info logs an info message
func (l *Logger) Info(format string, args ...interface{}) {
	l.Log(INFO, format, args...)
}

// Warning logs a warning message
func (l *Logger) Warning(format string, args ...interface{}) {
	l.Log(WARNING, format, args...)
}

// Error logs an error message
func (l *Logger) Error(format string, args ...interface{}) {
	l.Log(ERROR, format, args...)
}

// Fatal logs a fatal error message and exits
func (l *Logger) Fatal(format string, args ...interface{}) {
	l.Log(FATAL, format, args...)
}

// DebugWithFields logs a debug message with fields
func (l *Logger) DebugWithFields(message string, fields map[string]interface{}) {
	l.LogWithFields(DEBUG, message, fields)
}

// InfoWithFields logs an info message with fields
func (l *Logger) InfoWithFields(message string, fields map[string]interface{}) {
	l.LogWithFields(INFO, message, fields)
}

// WarningWithFields logs a warning message with fields
func (l *Logger) WarningWithFields(message string, fields map[string]interface{}) {
	l.LogWithFields(WARNING, message, fields)
}

// ErrorWithFields logs an error message with fields
func (l *Logger) ErrorWithFields(message string, fields map[string]interface{}) {
	l.LogWithFields(ERROR, message, fields)
}

// SetLevel sets the minimum logging level
func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

// Close closes the log file
func (l *Logger) Close() error {
	if l.logFile != nil {
		return l.logFile.Close()
	}
	return nil
}

// Helper function to convert LogLevel to string
func (l *Logger) levelToString(level LogLevel) string {
	switch level {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
	case WARNING:
		return "WARNING"
	case ERROR:
		return "ERROR"
	case FATAL:
		return "FATAL"
	default:
		return "UNKNOWN"
	}
}

// Global logger functions
func Debug(format string, args ...interface{}) {
	globalLogger.Debug(format, args...)
}

func Info(format string, args ...interface{}) {
	globalLogger.Info(format, args...)
}

func Warning(format string, args ...interface{}) {
	globalLogger.Warning(format, args...)
}

func Error(format string, args ...interface{}) {
	globalLogger.Error(format, args...)
}

func Fatal(format string, args ...interface{}) {
	globalLogger.Fatal(format, args...)
}

func DebugWithFields(message string, fields map[string]interface{}) {
	globalLogger.DebugWithFields(message, fields)
}

func InfoWithFields(message string, fields map[string]interface{}) {
	globalLogger.InfoWithFields(message, fields)
}

func WarningWithFields(message string, fields map[string]interface{}) {
	globalLogger.WarningWithFields(message, fields)
}

func ErrorWithFields(message string, fields map[string]interface{}) {
	globalLogger.ErrorWithFields(message, fields)
}

// SetGlobalLogLevel sets the global logger level
func SetGlobalLogLevel(level LogLevel) {
	globalLogger.SetLevel(level)
}

// CloseGlobalLogger closes the global logger
func CloseGlobalLogger() error {
	return globalLogger.Close()
}