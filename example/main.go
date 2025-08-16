package main

import (
	"time"

	"github.com/Plaixy/pika-go/logger"
)

func main() {
	// Example 1: Using default configuration (JSON format)
	log := logger.GetLogger()

	log.Info("Application started")
	log.Infof("Server running on port %d", 8080)

	// Example 2: Custom configuration with JSON format (ELK compatible)
	jsonConfig := &logger.Config{
		ServiceName: "chaac",
		ServiceType: "chaac-mail",
		LogDir:      "logs",
		LogFile:     "chaac.log",
		MaxSize:     10,
		MaxBackups:  30,
		MaxAge:      30,
		Compress:    true,
		Format:      "json",
		Level:       "info",
		ExtraFields: map[string]interface{}{
			"environment": "production",
			"version":     "1.0.0",
		},
	}

	chaacLogger := logger.Initialize(jsonConfig)

	// Log with fields (similar to Python logs)
	chaacLogger.WithFields(map[string]interface{}{
		"user_id":     "8000715676009488244",
		"session_id":  "abc123",
		"action_type": "send_email",
	}).Info("Sending verification email")

	// Log structured JSON data (compatible with existing Python logs)
	chaacLogger.LogJSON(map[string]interface{}{
		"type":                     "rosemary-interactive_quest",
		"action_type":              "on_chat_respond",
		"user_message":             "Hello",
		"ai_role":                  "assistant",
		"message_id":               "msg_123",
		"user_id":                  "8000715676009488244",
		"rosemary_uuid":            "c9fb546c-5a6f-4bf9-a11f-36b195adb6ab",
		"conversation_type":        "interactive_quest",
		"conversation_relation_id": "3902985211",
		"elapsed_time":             1.27,
	})

	// Example 3: Text format (similar to rosemary format)
	textConfig := &logger.Config{
		ServiceName: "rosemary",
		ServiceType: "rosemary-service",
		LogDir:      "logs",
		LogFile:     "rosemary.log",
		Format:      "text",
		Level:       "debug",
	}

	rosemaryLogger := logger.Initialize(textConfig)

	rosemaryLogger.Debug("Processing request")
	rosemaryLogger.Info("Queue Out - Message ID: 10001, Sequence ID: 20")
	rosemaryLogger.Warn("Connection timeout")
	rosemaryLogger.Error("Failed to process message")

	// Example 4: Simulating Kibana-style logs
	kibanaLogger := logger.Initialize(&logger.Config{
		ServiceName: "kibana",
		ServiceType: "ws_user_enter",
		Format:      "json",
		LogFile:     "kibana.log",
	})

	// WebSocket user enter event
	kibanaLogger.LogJSON(map[string]interface{}{
		"type":                     "ws_user_enter",
		"platform":                 "0",
		"user_id":                  "8000715676009486319",
		"parent_user_id":           "6000715738002585843",
		"album_id":                 "80000001",
		"track_id":                 "200000001",
		"rosemary_chat_type":       "None",
		"session_id":               "2d14b11ef82a4ba8",
		"retries":                  "0",
		"source":                   "ios",
		"conversation_relation_id": "390000006",
		"from":                     "home",
		"quest_type":               "quest",
	})

	// WebSocket user exit event
	time.Sleep(5 * time.Second)
	kibanaLogger.LogJSON(map[string]interface{}{
		"type":                     "ws_user_exist",
		"platform":                 "0",
		"user_id":                  "8000715676009486319",
		"parent_user_id":           "6000715738002585843",
		"album_id":                 "80000001",
		"track_id":                 "200000001",
		"user_elapsed_time":        "5.183189672417939",
		"session_id":               "2d14b11ef82a4ba8",
		"conversation_relation_id": "390000006",
		"conversation_exit":        "1",
	})

	// Example 5: Error handling with context
	err := someFunction()
	if err != nil {
		chaacLogger.WithFields(map[string]interface{}{
			"error_code":  "MAIL_SEND_FAILED",
			"user_email":  "user@example.com",
			"retry_count": 3,
		}).Errorf("Failed to send email: %v", err)
	}
}

func someFunction() error {
	// Simulate an error
	return nil
}
