package config

import (
	"log/slog"
	"os"
	"testing"
)

const tokenEnvKey = "SPACETRADERS_TOKEN"

func TestLoad(t *testing.T) {
	t.Setenv("LOG_LEVEL", "INFO")

	tests := []struct {
		name    string
		token   string
		exists  bool
		wantErr bool
	}{
		{
			name:    "missing token",
			exists:  false,
			wantErr: true,
		},
		{
			name:    "empty token",
			token:   "",
			exists:  true,
			wantErr: true,
		},
		{
			name:    "whitespace token",
			token:   "   ",
			exists:  true,
			wantErr: true,
		},
		{
			name:    "valid token",
			token:   "test-token",
			exists:  true,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tokenEnvKey, tt.token)

			if !tt.exists {
				if err := os.Unsetenv(tokenEnvKey); err != nil {
					t.Fatal(err)
				}
			}

			cfg, err := Load()

			if (err != nil) != tt.wantErr {
				t.Fatal("unexpected error status")
			}

			if tt.wantErr {
				if cfg != (Config{}) {
					t.Error("expected empty configuration")
				}
				return
			}

			if cfg.Token != tt.token {
				t.Error("unexpected configuration token")
			}
		})
	}
}

func TestLoadLogLevel(t *testing.T) {
	tests := []struct {
		name      string
		value     string
		unset     bool
		wantLevel slog.Level
		wantErr   bool
	}{
		{
			name:      "default level",
			unset:     true,
			wantLevel: slog.LevelInfo,
		},
		{
			name:      "empty level",
			value:     "",
			wantLevel: slog.LevelInfo,
		},
		{
			name:      "debug level",
			value:     "DEBUG",
			wantLevel: slog.LevelDebug,
		},
		{
			name:      "info level",
			value:     "INFO",
			wantLevel: slog.LevelInfo,
		},
		{
			name:      "warn level",
			value:     "WARN",
			wantLevel: slog.LevelWarn,
		},
		{
			name:      "error level",
			value:     "ERROR",
			wantLevel: slog.LevelError,
		},
		{
			name:      "lowercase level",
			value:     "debug",
			wantLevel: slog.LevelDebug,
		},
		{
			name:      "level with whitespace",
			value:     " Debug ",
			wantLevel: slog.LevelDebug,
		},
		{
			name:      "whitespace only",
			value:     "   ",
			wantLevel: slog.LevelInfo,
		},
		{
			name:    "invalid level",
			value:   "INVALID",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(tokenEnvKey, "test-token")
			t.Setenv("LOG_LEVEL", tt.value)

			if tt.unset {
				if err := os.Unsetenv("LOG_LEVEL"); err != nil {
					t.Fatal(err)
				}
			}

			cfg, err := Load()

			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error status: %v", err)
			}

			if tt.wantErr {
				if cfg != (Config{}) {
					t.Error("expected empty configuration on error")
				}
				return
			}

			if cfg.LogLevel != tt.wantLevel {
				t.Errorf(
					"expected log level %s, got %s",
					tt.wantLevel,
					cfg.LogLevel,
				)
			}

			if cfg.Token != "test-token" {
				t.Error("unexpected configuration token")
			}
		})
	}
}
