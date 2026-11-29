package logging

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	var output bytes.Buffer

	logger := New(&output, slog.LevelInfo)

	logger.Info("Test message")

	var record map[string]any

	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatalf("expected JSON but got %v", err)
	}

	if record["msg"] != "Test message" {
		t.Error("unexpected log message")
	}

	if record["level"] != "INFO" {
		t.Error("unexpected log level")
	}

	if record["service"] != "galactic-mission-control" {
		t.Error("unexpected service attribute")
	}

	if _, exists := record["time"]; !exists {
		t.Error("expected timestamp in log record")
	}
}

func TestLogLevelFiltering(t *testing.T) {
	tests := []struct {
		name       string
		level      slog.Level
		wantLevels []string
	}{
		{
			name:       "debug level",
			level:      slog.LevelDebug,
			wantLevels: []string{"DEBUG", "INFO", "WARN", "ERROR"},
		},
		{
			name:       "info level",
			level:      slog.LevelInfo,
			wantLevels: []string{"INFO", "WARN", "ERROR"},
		},
		{
			name:       "warn level",
			level:      slog.LevelWarn,
			wantLevels: []string{"WARN", "ERROR"},
		},
		{
			name:       "error level",
			level:      slog.LevelError,
			wantLevels: []string{"ERROR"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var output bytes.Buffer

			logger := New(&output, tt.level)

			logger.Debug("Debug message")
			logger.Info("Info message")
			logger.Warn("Warning message")
			logger.Error("Error message")

			lines := strings.Split(
				strings.TrimSpace(output.String()), "\n",
			)

			if len(lines) != len(tt.wantLevels) {
				t.Fatalf("expected %d log records, got %d", len(tt.wantLevels), len(lines))
			}

			for i, line := range lines {
				var record map[string]any

				if err := json.Unmarshal([]byte(line), &record); err != nil {
					t.Fatalf("invalid JSON: %v", err)
				}

				if record["level"] != tt.wantLevels[i] {
					t.Errorf("expected level %s, got %v", tt.wantLevels[i], record["level"])
				}
			}
		})
	}
}

func TestDynamicLogLevel(t *testing.T) {
	var output bytes.Buffer

	var level slog.LevelVar
	level.Set(slog.LevelInfo)

	logger := New(&output, &level)

	logger.Debug("Before level change")

	if output.Len() != 0 {
		t.Fatal("expected DEBUG message to be filtered out")
	}

	level.Set(slog.LevelDebug)

	logger.Debug("After level change")

	var record map[string]any

	if err := json.Unmarshal(output.Bytes(), &record); err != nil {
		t.Fatalf("expected valid JSON, got %v", err)
	}

	if record["level"] != "DEBUG" {
		t.Error("expected DEBUG log level")
	}

	if record["msg"] != "After level change" {
		t.Error("unexpected log message")
	}
}
