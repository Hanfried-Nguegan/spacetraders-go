package spacetraders

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (f roundTripperFunc) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	return f(req)
}

var _ http.RoundTripper = roundTripperFunc(nil)

func TestExecuteHTTPStatus(t *testing.T) {
	const successPayload = `{
		"data": {
			"symbol": "COMMANDER",
			"credits": 175000
		}
	}`

	const errorPayload = `{
		"error": {
			"code": 4100,
			"message": "Invalid token",
			"requestId": "test-request-id"
		}
	}`

	tests := []struct {
		name        string
		statusCode  int
		payload     string
		wantSuccess bool
		wantAPICode int
	}{
		{
			name:        "HTTP 200 OK",
			statusCode:  http.StatusOK,
			payload:     successPayload,
			wantSuccess: true,
		},
		{
			name:        "HTTP 201 Created",
			statusCode:  http.StatusCreated,
			payload:     successPayload,
			wantSuccess: true,
		},
		{
			name:        "HTTP 204 No Content",
			statusCode:  http.StatusNoContent,
			wantSuccess: true,
		},
		{
			name:        "HTTP 299 success boundary",
			statusCode:  299,
			payload:     successPayload,
			wantSuccess: true,
		},
		{
			name:       "HTTP 300 failure boundary",
			statusCode: http.StatusMultipleChoices,
			payload:    `{}`,
		},
		{
			name:        "HTTP 401 Unauthorized",
			statusCode:  http.StatusUnauthorized,
			payload:     errorPayload,
			wantAPICode: 4100,
		},
		{
			name:        "HTTP 429 Too Many Requests",
			statusCode:  http.StatusTooManyRequests,
			payload:     `{"error":{"code":4000,"message":"Rate limited"}}`,
			wantAPICode: 4000,
		},
		{
			name:        "HTTP 500 Internal Server Error",
			statusCode:  http.StatusInternalServerError,
			payload:     `{"error":{"code":5000,"message":"Server failure"}}`,
			wantAPICode: 5000,
		},
		{
			name:       "HTTP 502 malformed error response",
			statusCode: http.StatusBadGateway,
			payload:    "<html>Bad Gateway</html>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := &trackingReadCloser{
				Reader: strings.NewReader(tt.payload),
			}

			t.Cleanup(func() {
				if body.closeCount == 0 {
					_ = body.Close()
				}
			})

			transport := roundTripperFunc(
				func(req *http.Request) (*http.Response, error) {
					return &http.Response{
						StatusCode: tt.statusCode,
						Header:     make(http.Header),
						Body:       body,
						Request:    req,
					}, nil
				},
			)

			httpClient := &http.Client{
				Transport: transport,
			}

			client, err := NewClient(
				"https://example.invalid/v2",
				"synthetic-test-token",
				httpClient,
			)

			if err != nil {
				t.Fatalf("client construction failed: %v", err)
			}

			req, err := client.newRequest(
				context.Background(),
				http.MethodGet,
				"/my/agent",
				nil,
			)

			if err != nil {
				t.Fatalf("request construction failed: %v", err)
			}

			resp, err := client.execute(req)

			if tt.wantSuccess {
				if err != nil {
					t.Fatalf("unexpected execution error: %v", err)
				}

				if resp == nil {
					t.Fatal("expected non-nil HTTP response")
				}

				if resp.StatusCode != tt.statusCode {
					t.Errorf(
						"status = %d, want %d",
						resp.StatusCode,
						tt.statusCode,
					)
				}

				if body.closeCount != 0 {
					t.Errorf(
						"Close called %d times, want 0",
						body.closeCount,
					)
				}

				gotBody, readErr := io.ReadAll(resp.Body)

				if readErr != nil {
					t.Fatalf("response read failed: %v", readErr)
				}

				if string(gotBody) != tt.payload {
					t.Error("successful response payload changed")
				}

				if closeErr := resp.Body.Close(); closeErr != nil {
					t.Fatalf("response close failed: %v", closeErr)
				}

				if body.closeCount != 1 {
					t.Errorf(
						"Close called %d times, want 1",
						body.closeCount,
					)
				}

				return
			}

			if resp != nil {
				t.Error("expected nil response on API failure")
			}

			var apiErr *APIError

			if !errors.As(err, &apiErr) || apiErr == nil {
				t.Fatalf("expected *APIError, got %T", err)
			}

			if apiErr.StatusCode != tt.statusCode {
				t.Errorf(
					"status = %d, want %d",
					apiErr.StatusCode,
					tt.statusCode,
				)
			}

			if apiErr.Code != tt.wantAPICode {
				t.Errorf(
					"API code = %d, want %d",
					apiErr.Code,
					tt.wantAPICode,
				)
			}

			if body.closeCount != 1 {
				t.Errorf(
					"Close called %d times, want 1",
					body.closeCount,
				)
			}
		})
	}
}

func TestExecuteTransportFailure(t *testing.T) {
	connectionErr := errors.New("connection refused")
	dnsErr := errors.New("DNS resolution failed")
	tlsErr := errors.New("TLS handshake failed")
	sensitiveErr := errors.New("synthetic-secret-value")

	tests := []struct {
		name      string
		cause     error
		sensitive string
	}{
		{
			name:  "connection refused",
			cause: connectionErr,
		},
		{
			name:  "DNS failure",
			cause: dnsErr,
		},
		{
			name:  "TLS failure",
			cause: tlsErr,
		},
		{
			name:  "context canceled",
			cause: context.Canceled,
		},
		{
			name:  "deadline exceeded",
			cause: context.DeadlineExceeded,
		},
		{
			name:      "sensitive transport error",
			cause:     sensitiveErr,
			sensitive: "synthetic-secret-value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transport := roundTripperFunc(
				func(req *http.Request) (*http.Response, error) {
					return nil, tt.cause
				},
			)

			httpClient := &http.Client{
				Transport: transport,
			}

			client, err := NewClient(
				"https://example.invalid/v2",
				"synthetic-test-token",
				httpClient,
			)

			if err != nil {
				t.Fatalf("client construction failed: %v", err)
			}

			req, err := client.newRequest(
				context.Background(),
				http.MethodGet,
				"/my/agent",
				nil,
			)

			if err != nil {
				t.Fatalf("request construction failed: %v", err)
			}

			resp, err := client.execute(req)

			if resp != nil {
				t.Error("expected nil response on transport failure")
			}

			if err == nil {
				t.Fatal("expected transport error")
			}

			var transportErr *TransportError

			if !errors.As(err, &transportErr) ||
				transportErr == nil {
				t.Fatalf("expected *TransportError, got %T", err)
			}

			if !errors.Is(err, tt.cause) {
				t.Error("underlying error was not preserved")
			}

			var apiErr *APIError

			if errors.As(err, &apiErr) {
				t.Error("transport failure incorrectly classified as APIError")
			}

			want := "SpaceTraders HTTP communication failed"

			if err.Error() != want {
				t.Errorf(
					"error = %q, want %q",
					err.Error(),
					want,
				)
			}

			if tt.sensitive != "" &&
				strings.Contains(err.Error(), tt.sensitive) {
				t.Error("transport error exposes sensitive information")
			}
		})
	}
}

func TestExecuteNilRequest(t *testing.T) {
	calls := 0

	transport := roundTripperFunc(
		func(req *http.Request) (*http.Response, error) {
			calls++

			return nil, errors.New("unexpected transport call")
		},
	)

	httpClient := &http.Client{
		Transport: transport,
	}

	client, err := NewClient(
		"https://example.invalid/v2",
		"synthetic-test-token",
		httpClient,
	)

	if err != nil {
		t.Fatalf("client construction failed: %v", err)
	}

	resp, err := client.execute(nil)

	if resp != nil {
		t.Error("expected nil response")
	}

	if err == nil {
		t.Fatal("expected error for nil request")
	}

	want := "HTTP request must not be nil"

	if err.Error() != want {
		t.Errorf("error = %q, want %q", err.Error(), want)
	}

	if calls != 0 {
		t.Errorf("transport called %d times, want 0", calls)
	}

	var transportErr *TransportError

	if errors.As(err, &transportErr) {
		t.Error("invalid request incorrectly classified as transport failure")
	}

	var apiErr *APIError

	if errors.As(err, &apiErr) {
		t.Error("invalid request incorrectly classified as API failure")
	}
}

func TestExecuteIntegration(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		payload    string
		wantAgent  Agent
		wantAPI    *APIError
	}{
		{
			name:       "successful agent retrieval",
			statusCode: http.StatusOK,
			payload: `{
				"data": {
					"accountId": "test-account",
					"symbol": "COMMANDER",
					"headquarters": "X1-TEST-A1",
					"credits": 175000,
					"startingFaction": "COSMIC",
					"shipCount": 2
				}
			}`,
			wantAgent: Agent{
				AccountID:       "test-account",
				Symbol:          "COMMANDER",
				Headquarters:    "X1-TEST-A1",
				Credits:         175000,
				StartingFaction: "COSMIC",
				ShipCount:       2,
			},
		},
		{
			name:       "authentication failure",
			statusCode: http.StatusUnauthorized,
			payload: `{
				"error": {
					"code": 4100,
					"message": "Invalid token",
					"requestId": "test-request-id"
				}
			}`,
			wantAPI: &APIError{
				StatusCode: http.StatusUnauthorized,
				Code:       4100,
				Message:    "Invalid token",
				RequestID:  "test-request-id",
			},
		},
		{
			name:       "rate limiting",
			statusCode: http.StatusTooManyRequests,
			payload: `{
				"error": {
					"code": 4000,
					"message": "Rate limit exceeded"
				}
			}`,
			wantAPI: &APIError{
				StatusCode: http.StatusTooManyRequests,
				Code:       4000,
				Message:    "Rate limit exceeded",
			},
		},
		{
			name:       "malformed gateway response",
			statusCode: http.StatusBadGateway,
			payload:    "<html>Bad Gateway</html>",
			wantAPI: &APIError{
				StatusCode: http.StatusBadGateway,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const token = "synthetic-test-token"

			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {
						if r.Method != http.MethodGet {
							t.Errorf(
								"method = %q, want GET",
								r.Method,
							)
						}

						if r.URL.Path != "/v2/my/agent" {
							t.Errorf(
								"path = %q, want /v2/my/agent",
								r.URL.Path,
							)
						}

						if r.Header.Get("Authorization") !=
							"Bearer "+token {
							t.Error("incorrect authorization header")
						}

						if r.Header.Get("Accept") !=
							"application/json" {
							t.Error("incorrect Accept header")
						}

						if r.Header.Get("Content-Type") != "" {
							t.Error("unexpected Content-Type header")
						}

						w.Header().Set(
							"Content-Type",
							"application/json",
						)

						w.WriteHeader(tt.statusCode)

						if _, err := io.WriteString(
							w,
							tt.payload,
						); err != nil {
							t.Error("failed to write test response")
						}
					},
				),
			)

			defer server.Close()

			httpClient := server.Client()
			httpClient.Timeout = 5 * time.Second

			client, err := NewClient(
				server.URL+"/v2",
				token,
				httpClient,
			)

			if err != nil {
				t.Fatalf("client construction failed: %v", err)
			}

			req, err := client.newRequest(
				context.Background(),
				http.MethodGet,
				"/my/agent",
				nil,
			)

			if err != nil {
				t.Fatalf("request construction failed: %v", err)
			}

			resp, err := client.execute(req)

			if tt.wantAPI != nil {
				if resp != nil {
					defer resp.Body.Close()
					t.Error("expected nil response on API failure")
				}

				var apiErr *APIError

				if !errors.As(err, &apiErr) || apiErr == nil {
					t.Fatalf(
						"expected *APIError, got %T",
						err,
					)
				}

				if *apiErr != *tt.wantAPI {
					t.Errorf(
						"API error = %+v, want %+v",
						*apiErr,
						*tt.wantAPI,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected execution error: %v", err)
			}

			if resp == nil {
				t.Fatal("expected non-nil HTTP response")
			}

			agent, err := decodeResponse[Agent](resp.Body)

			if err != nil {
				t.Fatalf("response decoding failed: %v", err)
			}

			if agent != tt.wantAgent {
				t.Errorf(
					"agent = %+v, want %+v",
					agent,
					tt.wantAgent,
				)
			}
		})
	}
}
