package logger

import (
	"encoding/json"
	"log"
	"os"
	"strings"
	"time"
)

// Package logger provides structured JSON logging with configurable log levels.
//
// Log levels can be controlled via the LOG_LEVEL environment variable:
//   - info (default): logs everything
//   - warn: logs warnings, errors, and fatal messages
//   - error: logs errors and fatal messages only
//   - fatal: logs fatal messages only
//
// Example: LOG_LEVEL=warn will suppress info logs but show warnings and errors.

// Log levels
const (
	LevelInfo  = "info"
	LevelWarn  = "warn"
	LevelError = "error"
	LevelFatal = "fatal"
)

var logLevelPriority = map[string]int{
	LevelInfo:  0,
	LevelWarn:  1,
	LevelError: 2,
	LevelFatal: 3,
}

var minLogLevel string

func init() {
	// Get log level from environment, default to "info"
	minLogLevel = strings.ToLower(os.Getenv("LOG_LEVEL"))
	if minLogLevel == "" {
		minLogLevel = LevelInfo
	}
	// Validate log level
	if _, ok := logLevelPriority[minLogLevel]; !ok {
		minLogLevel = LevelInfo
	}
}

// shouldLog checks if a message with the given level should be logged
func shouldLog(level string) bool {
	minPriority, minExists := logLevelPriority[minLogLevel]
	levelPriority, levelExists := logLevelPriority[level]
	if !minExists || !levelExists {
		return true // Log by default if level is invalid
	}
	return levelPriority >= minPriority
}

// LogJSON logs a message with structured JSON format
func LogJSON(level string, message string, fields map[string]interface{}) {
	if !shouldLog(level) {
		return
	}
	logEntry := map[string]interface{}{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     level,
		"message":   message,
	}
	for k, v := range fields {
		logEntry[k] = v
	}
	jsonBytes, _ := json.Marshal(logEntry)
	log.Println(string(jsonBytes))
}

// Info logs an info level message
func Info(message string, fields map[string]interface{}) {
	LogJSON(LevelInfo, message, fields)
}

// Warn logs a warning level message
func Warn(message string, fields map[string]interface{}) {
	LogJSON(LevelWarn, message, fields)
}

// Error logs an error level message
func Error(message string, fields map[string]interface{}) {
	LogJSON(LevelError, message, fields)
}

// Fatal logs a fatal level message
func Fatal(message string, fields map[string]interface{}) {
	LogJSON(LevelFatal, message, fields)
	os.Exit(1)
}
