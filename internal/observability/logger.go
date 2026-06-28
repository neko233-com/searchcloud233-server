package observability

import (
	"log"
	"os"
	"time"
)

type Logger struct {
	level  string
	logger *log.Logger
}

type LogEntry struct {
	Time    string      `json:"time"`
	Level   string      `json:"level"`
	Message string      `json:"message"`
	Fields  interface{} `json:"fields,omitempty"`
}

func NewLogger(level string) *Logger {
	return &Logger{
		level:  level,
		logger: log.New(os.Stdout, "", 0),
	}
}

func (l *Logger) Info(msg string, fields ...interface{}) {
	if l.level == "debug" || l.level == "info" {
		l.log("INFO", msg, fields...)
	}
}

func (l *Logger) Warn(msg string, fields ...interface{}) {
	if l.level != "error" {
		l.log("WARN", msg, fields...)
	}
}

func (l *Logger) Error(msg string, fields ...interface{}) {
	l.log("ERROR", msg, fields...)
}

func (l *Logger) Debug(msg string, fields ...interface{}) {
	if l.level == "debug" {
		l.log("DEBUG", msg, fields...)
	}
}

func (l *Logger) log(level, msg string, fields ...interface{}) {
	entry := LogEntry{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Level:   level,
		Message: msg,
	}
	if len(fields) > 0 && len(fields)%2 == 0 {
		fieldMap := make(map[string]interface{})
		for i := 0; i < len(fields); i += 2 {
			if key, ok := fields[i].(string); ok {
				fieldMap[key] = fields[i+1]
			}
		}
		entry.Fields = fieldMap
	}
	l.logger.Printf("[%s] %s %s\n", entry.Time, entry.Level, entry.Message)
}
