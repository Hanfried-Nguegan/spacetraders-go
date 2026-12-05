package spacetraders

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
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
		{
			name:       "empty URL fragment",
			baseURL:    "https://example.com/v2#",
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

			if client.httpClient == tt.httpClient {
				t.Error("expected an independent HTTP client")
			}
		})
	}
}

func TestNewRequest(t *testing.T) {
	client, err := NewClient(
		"https://api.spacetraders.io/v2",
		"test-token",
		&http.Client{},
	)

	if err != nil {
		t.Fatalf("failed to initialize client: %v", err)
	}

	tests := []struct {
		name            string
		method          string
		endpoint        string
		body            string
		wantURL         string
		wantContentType string
	}{
		{
			name:     "GET agent",
			method:   http.MethodGet,
			endpoint: "/my/agent",
			wantURL:  "https://api.spacetraders.io/v2/my/agent",
		},
		{
			name:     "GET ships with query parameters",
			method:   http.MethodGet,
			endpoint: "/my/ships?page=1&limit=10",
			wantURL:  "https://api.spacetraders.io/v2/my/ships?page=1&limit=10",
		},
		{
			name:            "POST with JSON body",
			method:          http.MethodPost,
			endpoint:        "/my/ships",
			body:            `{"shipType":"SHIP_MINING_DRONE","waypointSymbol":"X1-TEST-A1"}`,
			wantURL:         "https://api.spacetraders.io/v2/my/ships",
			wantContentType: "application/json",
		},
		{
			name:     "POST without body",
			method:   http.MethodPost,
			endpoint: "/my/ships/TEST-1/orbit",
			wantURL:  "https://api.spacetraders.io/v2/my/ships/TEST-1/orbit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			var body io.Reader

			if tt.body != "" {
				body = strings.NewReader(tt.body)
			}

			req, err := client.newRequest(
				ctx,
				tt.method,
				tt.endpoint,
				body,
			)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if req == nil {
				t.Fatal("expected initialized request")
			}

			if req.Method != tt.method {
				t.Errorf("method = %q, want %q", req.Method, tt.method)
			}

			if req.URL.String() != tt.wantURL {
				t.Errorf("URL = %q, want %q", req.URL.String(), tt.wantURL)
			}

			if req.Header.Get("Authorization") != "Bearer test-token" {
				t.Error("incorrect authorization header")
			}

			if req.Header.Get("Accept") != "application/json" {
				t.Error("incorrect Accept header")
			}

			if req.Header.Get("Content-Type") != tt.wantContentType {
				t.Errorf(
					"Content-Type = %q, want %q",
					req.Header.Get("Content-Type"),
					tt.wantContentType,
				)
			}

			if req.Context() != ctx {
				t.Error("request context was not preserved")
			}

			if tt.body == "" {
				if req.Body != nil {
					req.Body.Close()
					t.Error("expected nil request body")
				}

				return
			}

			if req.Body == nil {
				t.Fatal("expected request body")
			}

			defer req.Body.Close()

			data, err := io.ReadAll(req.Body)
			if err != nil {
				t.Fatalf("failed to read request body: %v", err)
			}

			if string(data) != tt.body {
				t.Errorf("body = %q, want %q", string(data), tt.body)
			}
		})
	}
}

func TestNewRequestInvalidInput(t *testing.T) {
	client, err := NewClient(
		"https://api.spacetraders.io/v2",
		"test-token",
		&http.Client{},
	)

	if err != nil {
		t.Fatalf("failed to initialize client: %v", err)
	}

	tests := []struct {
		name     string
		ctx      context.Context
		method   string
		endpoint string
	}{
		{
			name:     "empty endpoint",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "",
		},
		{
			name:     "relative endpoint without leading slash",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "my/agent",
		},
		{
			name:     "absolute external URL",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "https://example.com/agent",
		},
		{
			name:     "protocol relative URL",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "//example.com/agent",
		},
		{
			name:     "malformed endpoint",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "/my/%",
		},
		{
			name:     "URL fragment",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "/my/agent#details",
		},
		{
			name:     "parent path traversal",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "/../agent",
		},
		{
			name:     "current directory segment",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "/my/./agent",
		},
		{
			name:     "encoded path traversal",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "/my/%2e%2e/agent",
		},
		{
			name:     "invalid HTTP method",
			ctx:      context.Background(),
			method:   "INVALID METHOD",
			endpoint: "/my/agent",
		},
		{
			name:     "nil context",
			ctx:      nil,
			method:   http.MethodGet,
			endpoint: "/my/agent",
		},
		{
			name:     "empty URL fragment",
			ctx:      context.Background(),
			method:   http.MethodGet,
			endpoint: "/my/agent#",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := client.newRequest(
				tt.ctx,
				tt.method,
				tt.endpoint,
				nil,
			)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if req != nil {
				t.Fatal("expected nil request on failure")
			}
		})
	}
}

func TestNewRequestSensitiveDataExclusion(t *testing.T) {
	const token = "synthetic-sensitive-token"

	client, err := NewClient(
		"https://api.spacetraders.io/v2",
		token,
		&http.Client{},
	)

	if err != nil {
		t.Fatalf("failed to initialize client: %v", err)
	}

	tests := []struct {
		name     string
		method   string
		endpoint string
	}{
		{
			name:     "token in malformed endpoint",
			method:   http.MethodGet,
			endpoint: "/my/" + token + "/%",
		},
		{
			name:     "token in external URL",
			method:   http.MethodGet,
			endpoint: "https://example.com/" + token,
		},
		{
			name:     "token in invalid HTTP method",
			method:   "INVALID " + token,
			endpoint: "/my/agent",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := client.newRequest(
				context.Background(),
				tt.method,
				tt.endpoint,
				nil,
			)

			if err == nil {
				t.Fatal("expected an error")
			}

			if req != nil {
				t.Fatal("expected nil request on failure")
			}

			if strings.Contains(err.Error(), token) {
				t.Error("authentication token exposed in error")
			}
		})
	}
}

func TestNewClientTimeout(t *testing.T) {
	tests := []struct {
		name        string
		timeout     time.Duration
		wantTimeout time.Duration
		wantErr     bool
	}{
		{
			name:        "default timeout",
			timeout:     0,
			wantTimeout: 10 * time.Second,
		},
		{
			name:        "short custom timeout",
			timeout:     3 * time.Second,
			wantTimeout: 3 * time.Second,
		},
		{
			name:        "long custom timeout",
			timeout:     30 * time.Second,
			wantTimeout: 30 * time.Second,
		},
		{
			name:        "minimum positive timeout",
			timeout:     time.Nanosecond,
			wantTimeout: time.Nanosecond,
		},
		{
			name:    "negative timeout",
			timeout: -1 * time.Second,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := &http.Client{
				Timeout: tt.timeout,
			}

			client, err := NewClient(
				"https://api.spacetraders.io/v2",
				"synthetic-test-token",
				original,
			)

			if original.Timeout != tt.timeout {
				t.Errorf(
					"original timeout = %v, want %v",
					original.Timeout,
					tt.timeout,
				)
			}

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected timeout configuration error")
				}

				if client != nil {
					t.Error("expected nil client on failure")
				}

				want := "HTTP client timeout must not be negative"

				if err.Error() != want {
					t.Errorf(
						"error = %q, want %q",
						err.Error(),
						want,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if client == nil || client.httpClient == nil {
				t.Fatal("expected initialized HTTP client")
			}

			if client.httpClient == original {
				t.Error("expected independent HTTP client")
			}

			if client.httpClient.Timeout != tt.wantTimeout {
				t.Errorf(
					"timeout = %v, want %v",
					client.httpClient.Timeout,
					tt.wantTimeout,
				)
			}
		})
	}
}

func TestNewClientTransportPreservation(t *testing.T) {
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()

	original := &http.Client{
		Transport: transport,
		Timeout:   0,
	}

	client, err := NewClient(
		"https://api.spacetraders.io/v2",
		"synthetic-test-token",
		original,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if client == nil || client.httpClient == nil {
		t.Fatal("expected initialized HTTP client")
	}

	if client.httpClient == original {
		t.Error("expected independent HTTP client")
	}

	if client.httpClient.Transport != transport {
		t.Error("injected HTTP transport was not preserved")
	}

	if client.httpClient.Timeout != defaultHTTPTimeout {
		t.Errorf(
			"timeout = %v, want %v",
			client.httpClient.Timeout,
			defaultHTTPTimeout,
		)
	}

	if original.Timeout != 0 {
		t.Error("original client timeout was modified")
	}

	client.httpClient.Timeout = 20 * time.Second

	if original.Timeout != 0 {
		t.Error("client configuration is not independent")
	}

	if original.Transport != transport {
		t.Error("original transport was modified")
	}
}
