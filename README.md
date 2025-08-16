# Pika-Go Logger

A unified logging library for Go applications, compatible with ELK stack and designed to match existing Python logging formats.

## Features

- **JSON Format**: ELK-compatible JSON logging for structured log analysis
- **Text Format**: Human-readable text format similar to traditional logs
- **Log Rotation**: Automatic log file rotation with compression
- **Structured Logging**: Support for additional fields and context
- **Compatible with Python Logs**: Maintains field consistency with existing Python services
- **Thread-Safe**: Safe for concurrent use

## Installation

```bash
go get github.com/your-org/pika-go
```

## Quick Start

### Basic Usage

```go
package main

import "github.com/your-org/pika-go/logger"

func main() {
    log := logger.GetLogger()
    
    log.Info("Application started")
    log.Errorf("Failed to connect: %v", err)
}
```

### Custom Configuration

```go
config := &logger.Config{
    ServiceName: "my-service",
    ServiceType: "my-service-type",
    LogDir:      "logs",
    LogFile:     "my-service.log",
    MaxSize:     10,        // MB
    MaxBackups:  30,        // number of old files
    MaxAge:      30,        // days
    Compress:    true,
    Format:      "json",    // or "text"
    Level:       "info",
}

log := logger.Initialize(config)
```

## Log Formats

### JSON Format (ELK Compatible)

```json
{
  "log_timestamp": "2025-08-16 10:30:45",
  "type": "chaac-mail",
  "level": "INFO",
  "message": "Email sent successfully",
  "user_id": "8000715676009488244",
  "session_id": "abc123",
  "file_name": "mail.go",
  "line_number": 42,
  "function": "SendEmail"
}
```

### Text Format

```
2025-08-16 10:30:45 - SendEmail - mail.go:42 - INFO - Email sent successfully
```

## Structured Logging

### With Fields

```go
log.WithFields(map[string]interface{}{
    "user_id": "12345",
    "action": "login",
    "ip": "192.168.1.1",
}).Info("User logged in")
```

### Direct JSON Logging (Python Compatible)

```go
log.LogJSON(map[string]interface{}{
    "type": "user_action",
    "action_type": "login",
    "user_id": "12345",
    "session_id": "abc123",
    "elapsed_time": 1.27,
})
```

## Field Mapping

Common fields used across services:

| Field | Description | Example |
|-------|-------------|---------|
| `log_timestamp` | Timestamp of the log | "2025-08-16 10:30:45" |
| `type` | Service or event type | "chaac-mail", "ws_user_enter" |
| `level` | Log level | "INFO", "ERROR", "DEBUG" |
| `message` | Log message | "Processing request" |
| `user_id` | User identifier | "8000715676009488244" |
| `session_id` | Session identifier | "abc123def456" |
| `message_id` | Message identifier | "msg_001" |
| `action_type` | Type of action | "on_chat_respond" |
| `elapsed_time` | Execution time | 1.27 |
| `error` | Error message | "Connection timeout" |

## ELK Integration

### Filebeat Configuration

```yaml
filebeat.inputs:
- type: log
  enabled: true
  paths:
    - /path/to/logs/*.log
  json.keys_under_root: true
  json.add_error_key: true
  fields:
    service: ${SERVICE_NAME}
    environment: production
```

### Logstash Configuration

```ruby
input {
  beats {
    port => 5044
  }
}

filter {
  if [type] {
    mutate {
      add_field => { "service_type" => "%{type}" }
    }
  }
  
  date {
    match => [ "log_timestamp", "yyyy-MM-dd HH:mm:ss" ]
    target => "@timestamp"
  }
}

output {
  elasticsearch {
    hosts => ["localhost:9200"]
    index => "logs-%{+YYYY.MM.dd}"
  }
}
```

## Examples

See the [example](./example) directory for more usage examples.

## Migration from Python

If migrating from Python logging:

```python
# Python
logger.info({
    "type": "user_action",
    "user_id": "12345",
    "action": "login"
})
```

```go
// Go equivalent
log.LogJSON(map[string]interface{}{
    "type": "user_action",
    "user_id": "12345",
    "action": "login",
})
```

## License

MIT