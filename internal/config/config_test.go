package config

import (
	"os"
	"testing"
)

const tokenEnvKey = "SPACETRADERS_TOKEN"

func TestLoad(t *testing.T) {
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
