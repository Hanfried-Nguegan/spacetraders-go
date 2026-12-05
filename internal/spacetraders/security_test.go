package spacetraders

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClientHTTPSPolicy(t *testing.T) {
	tests := []struct {
		name    string
		baseURL string
		wantErr bool
	}{
		{
			name:    "official HTTPS endpoint",
			baseURL: "https://api.spacetraders.io/v2",
		},
		{
			name:    "remote HTTPS endpoint",
			baseURL: "https://example.com/v2",
		},
		{
			name:    "official insecure HTTP endpoint",
			baseURL: "http://api.spacetraders.io/v2",
			wantErr: true,
		},
		{
			name:    "remote HTTP endpoint",
			baseURL: "http://example.com/v2",
			wantErr: true,
		},
		{
			name:    "localhost HTTP",
			baseURL: "http://localhost:8080",
		},
		{
			name:    "uppercase localhost HTTP",
			baseURL: "http://LOCALHOST:8080",
		},
		{
			name:    "IPv4 loopback HTTP",
			baseURL: "http://127.0.0.1:8080",
		},
		{
			name:    "alternative IPv4 loopback HTTP",
			baseURL: "http://127.0.0.2:8080",
		},
		{
			name:    "IPv6 loopback HTTP",
			baseURL: "http://[::1]:8080",
		},
		{
			name:    "IPv4 mapped IPv6 loopback HTTP",
			baseURL: "http://[::ffff:127.0.0.1]:8080",
		},
		{
			name:    "private IPv4 address HTTP",
			baseURL: "http://192.168.1.10:8080",
			wantErr: true,
		},
		{
			name:    "private IPv6 address HTTP",
			baseURL: "http://[fd00::1]:8080",
			wantErr: true,
		},
		{
			name:    "unspecified IPv4 address HTTP",
			baseURL: "http://0.0.0.0:8080",
			wantErr: true,
		},
		{
			name:    "unspecified IPv6 address HTTP",
			baseURL: "http://[::]:8080",
			wantErr: true,
		},
		{
			name:    "localhost lookalike domain",
			baseURL: "http://localhost.example.com",
			wantErr: true,
		},
		{
			name:    "loopback lookalike domain",
			baseURL: "http://127.0.0.1.example.com",
			wantErr: true,
		},
		{
			name:    "link local address HTTP",
			baseURL: "http://169.254.169.254",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, err := NewClient(
				tt.baseURL,
				"synthetic-test-token",
				&http.Client{},
			)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected HTTPS policy error")
				}

				if client != nil {
					t.Error("expected nil client on failure")
				}

				want := "HTTPS is required for non-loopback hosts"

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

			if client == nil {
				t.Fatal("expected initialized client")
			}

			if client.baseURL != tt.baseURL {
				t.Errorf(
					"baseURL = %q, want %q",
					client.baseURL,
					tt.baseURL,
				)
			}
		})
	}
}

func TestExecuteHTTPSDowngradeBlocked(t *testing.T) {
	var sourceRequests atomic.Int64
	var destinationRequests atomic.Int64

	destination := httptest.NewServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			destinationRequests.Add(1)
			w.WriteHeader(http.StatusOK)
		}),
	)
	defer destination.Close()

	source := httptest.NewTLSServer(
		http.HandlerFunc(func(
			w http.ResponseWriter,
			r *http.Request,
		) {
			sourceRequests.Add(1)

			if r.TLS == nil {
				t.Error("expected TLS connection")
			}

			if r.Header.Get("Authorization") !=
				"Bearer synthetic-test-token" {
				t.Error("incorrect authorization header")
			}

			w.Header().Set(
				"Location",
				destination.URL+"/destination",
			)

			w.WriteHeader(http.StatusFound)
		}),
	)
	defer source.Close()

	httpClient := source.Client()
	httpClient.Timeout = 5 * time.Second

	client, err := NewClient(
		source.URL,
		"synthetic-test-token",
		httpClient,
	)

	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}

	req, err := client.newRequest(
		context.Background(),
		http.MethodGet,
		"/my/agent",
		nil,
	)

	if err != nil {
		t.Fatalf("failed to construct request: %v", err)
	}

	resp, err := client.execute(req)

	if resp != nil {
		resp.Body.Close()
		t.Error("expected nil response")
	}

	if err == nil {
		t.Fatal("expected downgrade redirect error")
	}

	var apiErr *APIError

	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T", err)
	}

	if apiErr.StatusCode != http.StatusFound {
		t.Errorf(
			"status code = %d, want %d",
			apiErr.StatusCode,
			http.StatusFound,
		)
	}

	var transportErr *TransportError

	if errors.As(err, &transportErr) {
		t.Error("downgrade redirect classified as transport error")
	}

	if got := sourceRequests.Load(); got != 1 {
		t.Errorf(
			"HTTPS source requests = %d, want 1",
			got,
		)
	}

	if got := destinationRequests.Load(); got != 0 {
		t.Errorf(
			"HTTP destination requests = %d, want 0",
			got,
		)
	}
}
