package spacetraders

import (
	"net/http"
	"testing"
)

func TestNewClient(t *testing.T) {
	httpClient := &http.Client{}

	tests := []struct {
		name       string
		baseURL    string
		token      string
		httpClient *http.Client
		wantURL    string
		wantErr    bool
	}{
		{
			name:       "valid configuration",
			baseURL:    "https://api.spacetraders.io/v2",
			token:      "test-token",
			httpClient: httpClient,
			wantURL:    "https://api.spacetraders.io/v2",
		},
		{
			name:       "trailing slash normalization",
			baseURL:    "https://api.spacetraders.io/v2/",
			token:      "test-token",
			httpClient: httpClient,
			wantURL:    "https://api.spacetraders.io/v2",
		},
		{
			name:       "local HTTP server",
			baseURL:    "http://localhost:8080",
			token:      "test-token",
			httpClient: httpClient,
			wantURL:    "http://localhost:8080",
		},
		{
			name:       "empty token",
			baseURL:    "https://api.spacetraders.io/v2",
			token:      "",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "whitespace token",
			baseURL:    "https://api.spacetraders.io/v2",
			token:      "   ",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "nil HTTP client",
			baseURL:    "https://api.spacetraders.io/v2",
			token:      "test-token",
			httpClient: nil,
			wantErr:    true,
		},
		{
			name:       "empty base URL",
			baseURL:    "",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "malformed base URL",
			baseURL:    "https://%",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "unsupported URL scheme",
			baseURL:    "ftp://example.com",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "missing host",
			baseURL:    "https:///v2",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "embedded credentials",
			baseURL:    "https://user:password@example.com",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "query parameters",
			baseURL:    "https://example.com/v2?page=1",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "empty query delimiter",
			baseURL:    "https://example.com/v2?",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
		{
			name:       "URL fragment",
			baseURL:    "https://example.com/v2#agent",
			token:      "test-token",
			httpClient: httpClient,
			wantErr:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(tt.baseURL, tt.token, tt.httpClient)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}

				if client != nil {
					t.Fatal("expected nil client on failure")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if client == nil {
				t.Fatal("expected initialized client")
			}

			if client.baseURL != tt.wantURL {
				t.Errorf("baseURL = %q, want %q", client.baseURL, tt.wantURL)
			}

			if client.token != tt.token {
				t.Error("authentication token was not preserved")
			}

			if client.httpClient != tt.httpClient {
				t.Error("injected HTTP client was not preserved")
			}
		})
	}
}
