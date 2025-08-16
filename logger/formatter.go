package logger

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/sirupsen/logrus"
)

// JSONFormatter formats logs as JSON (compatible with ELK)
type JSONFormatter struct {
	ServiceType string
	ExtraFields map[string]interface{}
}

// Format formats the log entry as JSON
func (f *JSONFormatter) Format(entry *LogEntry) ([]byte, error) {
	data := make(map[string]interface{})
	
	// Standard fields
	data["log_timestamp"] = entry.Timestamp
	data["type"] = f.ServiceType
	
	// Add level if present
	if entry.Level != "" {
		data["level"] = entry.Level
	}
	
	// Add message
	if entry.Message != "" {
		data["message"] = entry.Message
	}
	
	// Add caller information
	if entry.FileName != "" {
		data["file_name"] = entry.FileName
		data["line_number"] = entry.LineNumber
		data["function"] = entry.Function
	}
	
	// Add action type if present
	if entry.ActionType != "" {
		data["action_type"] = entry.ActionType
	}
	
	// Add user and session info
	if entry.UserID != "" {
		data["user_id"] = entry.UserID
	}
	if entry.SessionID != "" {
		data["session_id"] = entry.SessionID
	}
	if entry.MessageID != "" {
		data["message_id"] = entry.MessageID
	}
	
	// Add elapsed time if present
	if entry.ElapsedTime > 0 {
		data["elapsed_time"] = entry.ElapsedTime
	}
	
	// Add error if present
	if entry.Error != "" {
		data["error"] = entry.Error
	}
	
	// Add extra fields from formatter
	for k, v := range f.ExtraFields {
		if _, exists := data[k]; !exists {
			data[k] = v
		}
	}
	
	// Add extra fields from entry
	for k, v := range entry.Extra {
		if _, exists := data[k]; !exists {
			data[k] = v
		}
	}
	
	// Marshal to JSON
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		return nil, err
	}
	
	// Add newline
	jsonBytes = append(jsonBytes, '\n')
	return jsonBytes, nil
}

// TextFormatter formats logs as text (similar to rosemary format)
type TextFormatter struct{}

// Format formats the log entry as text
func (f *TextFormatter) Format(entry *LogEntry) ([]byte, error) {
	// Format: timestamp - function - file:line - level - message
	output := fmt.Sprintf("%s - %s - %s:%d - %s - %s",
		entry.Timestamp,
		entry.Function,
		entry.FileName,
		entry.LineNumber,
		strings.ToUpper(entry.Level),
		entry.Message,
	)
	
	// Add extra fields if any
	if len(entry.Extra) > 0 {
		extraJSON, _ := json.Marshal(entry.Extra)
		output += fmt.Sprintf(" - extra: %s", string(extraJSON))
	}
	
	output += "\n"
	return []byte(output), nil
}

// logrusJSONAdapter adapts our JSONFormatter to logrus
type logrusJSONAdapter struct {
	formatter Formatter
}

func (a *logrusJSONAdapter) Format(entry *logrus.Entry) ([]byte, error) {
	// Extract our LogEntry from fields
	if logEntry, ok := entry.Data["log_entry"].(*LogEntry); ok {
		return a.formatter.Format(logEntry)
	}
	
	// Fallback for direct JSON logging
	if entry.Message != "" {
		// If message is already JSON, return it as-is
		if strings.HasPrefix(entry.Message, "{") && strings.HasSuffix(entry.Message, "}") {
			return []byte(entry.Message + "\n"), nil
		}
	}
	
	// Default format
	logEntry := &LogEntry{
		Timestamp: entry.Time.Format("2006-01-02 15:04:05"),
		Level:     strings.ToUpper(entry.Level.String()),
		Message:   entry.Message,
	}
	
	return a.formatter.Format(logEntry)
}

// logrusTextAdapter adapts our TextFormatter to logrus
type logrusTextAdapter struct {
	formatter Formatter
}

func (a *logrusTextAdapter) Format(entry *logrus.Entry) ([]byte, error) {
	// Extract our LogEntry from fields
	if logEntry, ok := entry.Data["log_entry"].(*LogEntry); ok {
		return a.formatter.Format(logEntry)
	}
	
	// Default format
	logEntry := &LogEntry{
		Timestamp: entry.Time.Format("2006-01-02 15:04:05"),
		Level:     strings.ToUpper(entry.Level.String()),
		Message:   entry.Message,
	}
	
	if entry.HasCaller() {
		logEntry.FileName = entry.Caller.File
		logEntry.LineNumber = entry.Caller.Line
		logEntry.Function = entry.Caller.Function
	}
	
	return a.formatter.Format(logEntry)
}