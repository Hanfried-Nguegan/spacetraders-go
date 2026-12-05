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

func TestExecuteRedirectBlocked(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		sameOrigin bool
	}{
		{
			name:       "301 moved permanently",
			statusCode: http.StatusMovedPermanently,
		},
		{
			name:       "302 found",
			statusCode: http.StatusFound,
		},
		{
			name:       "303 see other",
			statusCode: http.StatusSeeOther,
		},
		{
			name:       "307 temporary redirect",
			statusCode: http.StatusTemporaryRedirect,
		},
		{
			name:       "308 permanent redirect",
			statusCode: http.StatusPermanentRedirect,
		},
		{
			name:       "same origin redirect",
			statusCode: http.StatusFound,
			sameOrigin: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

			source := httptest.NewServer(
				http.HandlerFunc(func(
					w http.ResponseWriter,
					r *http.Request,
				) {
					if r.URL.Path == "/destination" {
						destinationRequests.Add(1)
						w.WriteHeader(http.StatusOK)
						return
					}

					sourceRequests.Add(1)

					if r.Header.Get("Authorization") !=
						"Bearer synthetic-test-token" {
						t.Error("incorrect authorization header")
					}

					location := destination.URL + "/destination"

					if tt.sameOrigin {
						location = "/destination"
					}

					w.Header().Set("Location", location)
					w.WriteHeader(tt.statusCode)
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
				t.Fatal("expected redirect error")
			}

			var apiErr *APIError

			if !errors.As(err, &apiErr) {
				t.Fatalf("expected APIError, got %T", err)
			}

			if apiErr.StatusCode != tt.statusCode {
				t.Errorf(
					"status code = %d, want %d",
					apiErr.StatusCode,
					tt.statusCode,
				)
			}

			var transportErr *TransportError

			if errors.As(err, &transportErr) {
				t.Error("redirect classified as transport error")
			}

			if got := sourceRequests.Load(); got != 1 {
				t.Errorf(
					"source requests = %d, want 1",
					got,
				)
			}

			if got := destinationRequests.Load(); got != 0 {
				t.Errorf(
					"destination requests = %d, want 0",
					got,
				)
			}
		})
	}
}

func TestNewClientRedirectPolicy(t *testing.T) {
	tests := []struct {
		name          string
		originalError error
	}{
		{
			name: "caller allows redirects",
		},
		{
			name: "caller rejects redirects",
			originalError: errors.New(
				"caller redirect policy",
			),
		},
		{
			name:          "caller uses last response",
			originalError: http.ErrUseLastResponse,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var originalCalls atomic.Int64

			original := &http.Client{
				CheckRedirect: func(
					_ *http.Request,
					_ []*http.Request,
				) error {
					originalCalls.Add(1)
					return tt.originalError
				},
			}

			client, err := NewClient(
				"https://api.spacetraders.io/v2",
				"synthetic-test-token",
				original,
			)

			if err != nil {
				t.Fatalf("unexpected constructor error: %v", err)
			}

			if client == nil || client.httpClient == nil {
				t.Fatal("expected initialized HTTP client")
			}

			if client.httpClient.CheckRedirect == nil {
				t.Fatal("expected configured redirect policy")
			}

			req, err := http.NewRequest(
				http.MethodGet,
				"https://example.com/destination",
				nil,
			)

			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			err = client.httpClient.CheckRedirect(req, nil)

			if err != http.ErrUseLastResponse {
				t.Errorf(
					"redirect policy returned %v, want %v",
					err,
					http.ErrUseLastResponse,
				)
			}

			if got := originalCalls.Load(); got != 0 {
				t.Errorf(
					"original policy called %d times, want 0",
					got,
				)
			}

			if original.CheckRedirect == nil {
				t.Fatal("original redirect policy was removed")
			}

			err = original.CheckRedirect(req, nil)

			if err != tt.originalError {
				t.Errorf(
					"original policy returned %v, want %v",
					err,
					tt.originalError,
				)
			}

			if got := originalCalls.Load(); got != 1 {
				t.Errorf(
					"original policy called %d times, want 1",
					got,
				)
			}
		})
	}
}
