package main

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestRunSensitiveDataExclusion(t *testing.T) {
	const secret = "SECRET_TOKEN_MUST_NOT_APPEAR"

	tests := []struct {
		name         string
		logLevel     string
		wantExitCode int
		wantOutput   bool
	}{
		{
			name:         "debug startup",
			logLevel:     "DEBUG",
			wantExitCode: 0,
			wantOutput:   true,
		},
		{
			name:         "info startup",
			logLevel:     "INFO",
			wantExitCode: 0,
			wantOutput:   true,
		},
		{
			name:         "warn startup",
			logLevel:     "WARN",
			wantExitCode: 0,
			wantOutput:   false,
		},
		{
			name:         "error startup",
			logLevel:     "ERROR",
			wantExitCode: 0,
			wantOutput:   false,
		},
		{
			name:         "invalid log level",
			logLevel:     "INVALID",
			wantExitCode: 1,
			wantOutput:   true,
		},
		{
			name:         "sensitive invalid log level",
			logLevel:     secret,
			wantExitCode: 1,
			wantOutput:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SPACETRADERS_TOKEN", secret)
			t.Setenv("LOG_LEVEL", tt.logLevel)

			var output bytes.Buffer

			exitCode := run(&output)

			if exitCode != tt.wantExitCode {
				t.Fatalf(
					"expected exit code %d, got %d",
					tt.wantExitCode,
					exitCode,
				)
			}

			if strings.Contains(output.String(), secret) {
				t.Fatal("sensitive data exposed in application logs")
			}

			if tt.wantOutput && output.Len() == 0 {
				t.Error("expected application log output")
			}

			if !tt.wantOutput && output.Len() != 0 {
				t.Error("expected no application log output")
			}
		})
	}
}
func TestRunSuccess(t *testing.T) {
	t.Setenv("SPACETRADERS_TOKEN", "test-token")
	t.Setenv("LOG_LEVEL", "INFO")

	var output bytes.Buffer
	exitCode := run(&output)

	if exitCode != 0 {
		t.Fatalf("expected exit code 0 got %d", exitCode)
	}

	lines := strings.Split(
		strings.TrimSpace(output.String()), "\n",
	)

	wantMessages := []string{
		"Galactic Mission Control",
		"SpaceTraders Fleet Management Platform",
		"Configuration loaded successfully",
		"Initializing mission control...",
	}

	if len(lines) != len(wantMessages) {
		t.Fatalf("expected %d log records, got %d", len(wantMessages), len(lines))
	}

	for i, line := range lines {
		var record map[string]any

		if err := json.Unmarshal([]byte(line), &record); err != nil {
			t.Fatalf("expected valid JSON, got %v", err)
		}

		if record["msg"] != wantMessages[i] {
			t.Errorf(
				"expected message %q, got %v",
				wantMessages[i],
				record["msg"],
			)
		}

		if record["level"] != "INFO" {
			t.Errorf("expected INFO level, got %v", record["level"])
		}

		if record["service"] != "galactic-mission-control" {
			t.Error("unexpected service attribute")
		}
	}
}

func TestRunConfigurationFailure(t *testing.T) {
	tests := []struct {
		name      string
		token     string
		logLevel  string
		unset     bool
		wantError string
	}{
		{
			name:      "missing token",
			unset:     true,
			logLevel:  "INFO",
			wantError: "SPACETRADERS_TOKEN is not set",
		},
		{
			name:      "empty token",
			token:     "",
			logLevel:  "INFO",
			wantError: "SPACETRADERS_TOKEN must not be empty",
		},
		{
			name:      "whitespace token",
			token:     "   ",
			logLevel:  "INFO",
			wantError: "SPACETRADERS_TOKEN must not be empty",
		},
		{
			name:      "invalid log level",
			token:     "test-token",
			logLevel:  "INVALID",
			wantError: "LOG_LEVEL must be DEBUG, INFO, WARN or ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SPACETRADERS_TOKEN", tt.token)
			t.Setenv("LOG_LEVEL", tt.logLevel)

			if tt.unset {
				if err := os.Unsetenv("SPACETRADERS_TOKEN"); err != nil {
					t.Fatal(err)
				}
			}

			var output bytes.Buffer

			exitCode := run(&output)

			if exitCode != 1 {
				t.Fatalf("expected exit code 1, got %d", exitCode)
			}

			var record map[string]any

			if err := json.Unmarshal(output.Bytes(), &record); err != nil {
				t.Fatalf("expected valid JSON, got %v", err)
			}

			if record["level"] != "ERROR" {
				t.Errorf("expected ERROR level, got %v", record["level"])
			}

			if record["msg"] != "Configuration loading failed" {
				t.Error("unexpected log message")
			}

			if record["error"] != tt.wantError {
				t.Errorf(
					"expected error %q, got %v",
					tt.wantError,
					record["error"],
				)
			}

			if record["service"] != "galactic-mission-control" {
				t.Error("unexpected service attribute")
			}
		})
	}
}

func TestRunLogLevelFiltering(t *testing.T) {
	tests := []struct {
		name       string
		logLevel   string
		wantLevels []string
	}{
		{
			name:     "debug level",
			logLevel: "DEBUG",
			wantLevels: []string{
				"DEBUG", "INFO", "INFO", "INFO", "INFO",
			},
		},
		{
			name:     "info level",
			logLevel: "INFO",
			wantLevels: []string{
				"INFO", "INFO", "INFO", "INFO",
			},
		},
		{
			name:       "warn level",
			logLevel:   "WARN",
			wantLevels: nil,
		},
		{
			name:       "error level",
			logLevel:   "ERROR",
			wantLevels: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("SPACETRADERS_TOKEN", "test-token")
			t.Setenv("LOG_LEVEL", tt.logLevel)

			var output bytes.Buffer

			exitCode := run(&output)

			if exitCode != 0 {
				t.Fatalf("expected exit code 0, got %d", exitCode)
			}

			if len(tt.wantLevels) == 0 {
				if output.Len() != 0 {
					t.Fatal("expected no log records")
				}
				return
			}

			lines := strings.Split(
				strings.TrimSpace(output.String()), "\n",
			)

			if len(lines) != len(tt.wantLevels) {
				t.Fatalf(
					"expected %d log records, got %d",
					len(tt.wantLevels),
					len(lines),
				)
			}

			for i, line := range lines {
				var record map[string]any

				if err := json.Unmarshal([]byte(line), &record); err != nil {
					t.Fatalf("expected valid JSON, got %v", err)
				}

				if record["level"] != tt.wantLevels[i] {
					t.Errorf(
						"expected level %s, got %v",
						tt.wantLevels[i],
						record["level"],
					)
				}
			}
		})
	}
}
