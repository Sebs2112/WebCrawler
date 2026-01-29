package logger

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestLogger_JSONOutput(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter("test-service", &buf)

	log.Info("test message", "key", "value")

	var entry map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &entry); err != nil {
		t.Fatalf("Failed to parse log output as JSON: %v", err)
	}

	if entry["level"] != "INFO" {
		t.Errorf("Expected level INFO, got %v", entry["level"])
	}
	if entry["msg"] != "test message" {
		t.Errorf("Expected msg 'test message', got %v", entry["msg"])
	}
	if entry["service"] != "test-service" {
		t.Errorf("Expected service 'test-service', got %v", entry["service"])
	}
	if entry["key"] != "value" {
		t.Errorf("Expected key 'value', got %v", entry["key"])
	}
	if _, ok := entry["time"]; !ok {
		t.Error("Expected time field")
	}
}

func TestLogger_Levels(t *testing.T) {
	var buf bytes.Buffer
	log := NewWithWriter("test-service", &buf)

	tests := []struct {
		name  string
		fn    func(string, ...any)
		level string
	}{
		{"Info", log.Info, "INFO"},
		{"Debug", log.Debug, "DEBUG"},
		{"Warn", log.Warn, "WARN"},
		{"Error", log.Error, "ERROR"},
	}

	for _, tt := range tests {
		buf.Reset()
		tt.fn("msg")

		if !strings.Contains(buf.String(), `"level":"`+tt.level+`"`) {
			t.Errorf("%s log did not contain level %s", tt.name, tt.level)
		}
	}
}
