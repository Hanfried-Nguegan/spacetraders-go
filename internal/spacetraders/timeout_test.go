package spacetraders

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type notifyingResponseBody struct {
	io.ReadCloser
	started chan struct{}
	once    sync.Once
}

func (b *notifyingResponseBody) Read(p []byte) (int, error) {
	b.once.Do(func() {
		close(b.started)
	})

	return b.ReadCloser.Read(p)
}

func TestExecuteRequestInterruption(t *testing.T) {
	tests := []struct {
		name           string
		clientTimeout  time.Duration
		contextTimeout time.Duration
		explicitCancel bool
		wantCause      error
	}{
		{
			name:           "explicit context cancellation",
			clientTimeout:  5 * time.Second,
			contextTimeout: 5 * time.Second,
			explicitCancel: true,
			wantCause:      context.Canceled,
		},
		{
			name:           "context deadline expiration",
			clientTimeout:  5 * time.Second,
			contextTimeout: 300 * time.Millisecond,
			wantCause:      context.DeadlineExceeded,
		},
		{
			name:           "HTTP client timeout",
			clientTimeout:  300 * time.Millisecond,
			contextTimeout: 5 * time.Second,
			wantCause:      context.DeadlineExceeded,
		},
		{
			name:           "earliest context deadline wins",
			clientTimeout:  3 * time.Second,
			contextTimeout: 300 * time.Millisecond,
			wantCause:      context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int64

			started := make(chan struct{})
			interrupted := make(chan struct{})
			release := make(chan struct{})

			server := httptest.NewServer(
				http.HandlerFunc(func(
					w http.ResponseWriter,
					r *http.Request,
				) {
					if requests.Add(1) != 1 {
						t.Error("unexpected additional request")
						w.WriteHeader(http.StatusInternalServerError)
						return
					}

					close(started)

					select {
					case <-r.Context().Done():
						close(interrupted)

					case <-release:
					}
				}),
			)

			defer server.Close()
			defer close(release)

			httpClient := server.Client()
			httpClient.Timeout = tt.clientTimeout

			client, err := NewClient(
				server.URL,
				"synthetic-test-token",
				httpClient,
			)

			if err != nil {
				t.Fatalf("unexpected constructor error: %v", err)
			}

			ctx, cancel := context.WithTimeout(
				context.Background(),
				tt.contextTimeout,
			)
			defer cancel()

			req, err := client.newRequest(
				ctx,
				http.MethodGet,
				"/my/agent",
				nil,
			)

			if err != nil {
				t.Fatalf("failed to create request: %v", err)
			}

			type result struct {
				resp *http.Response
				err  error
			}

			results := make(chan result, 1)

			go func() {
				resp, err := client.execute(req)

				results <- result{
					resp: resp,
					err:  err,
				}
			}()

			select {
			case <-started:
			case <-time.After(5 * time.Second):
				t.Fatal("server did not receive request")
			}

			if tt.explicitCancel {
				cancel()
			}

			var got result

			select {
			case got = <-results:
			case <-time.After(6 * time.Second):
				t.Fatal("request did not terminate")
			}

			if got.resp != nil {
				got.resp.Body.Close()
				t.Error("expected nil response")
			}

			if got.err == nil {
				t.Fatal("expected interruption error")
			}

			var transportErr *TransportError

			if !errors.As(got.err, &transportErr) {
				t.Fatalf(
					"expected TransportError, got %T",
					got.err,
				)
			}

			if !errors.Is(got.err, tt.wantCause) {
				t.Errorf(
					"expected preserved cause %v",
					tt.wantCause,
				)
			}

			var apiErr *APIError

			if errors.As(got.err, &apiErr) {
				t.Error("unexpected APIError classification")
			}

			if got.err.Error() !=
				"SpaceTraders HTTP communication failed" {
				t.Error("unexpected or unsanitized error")
			}

			select {
			case <-interrupted:
			case <-time.After(5 * time.Second):
				t.Fatal("server did not observe cancellation")
			}

			if got := requests.Load(); got != 1 {
				t.Errorf(
					"requests = %d, want 1",
					got,
				)
			}

			if tt.explicitCancel &&
				ctx.Err() != context.Canceled {
				t.Error("expected canceled request context")
			}

			if tt.contextTimeout < tt.clientTimeout &&
				ctx.Err() != context.DeadlineExceeded {
				t.Error("expected expired request context")
			}

			if tt.clientTimeout < tt.contextTimeout &&
				ctx.Err() != nil {
				t.Error("HTTP timeout should not cancel parent context")
			}
		})
	}
}

func TestExecuteResponseBodyInterruption(t *testing.T) {
	tests := []struct {
		name           string
		clientTimeout  time.Duration
		contextTimeout time.Duration
		explicitCancel bool
		wantCause      error
	}{
		{
			name:           "explicit cancellation",
			clientTimeout:  5 * time.Second,
			contextTimeout: 5 * time.Second,
			explicitCancel: true,
			wantCause:      context.Canceled,
		},
		{
			name:           "context deadline",
			clientTimeout:  5 * time.Second,
			contextTimeout: 500 * time.Millisecond,
			wantCause:      context.DeadlineExceeded,
		},
		{
			name:           "HTTP client timeout",
			clientTimeout:  500 * time.Millisecond,
			contextTimeout: 5 * time.Second,
			wantCause:      context.DeadlineExceeded,
		},
	}

	responses := []struct {
		name       string
		statusCode int
		payload    string
		wantAPI    bool
	}{
		{
			name:       "successful response",
			statusCode: http.StatusOK,
			payload:    `{"data":`,
		},
		{
			name:       "unsuccessful response",
			statusCode: http.StatusTooManyRequests,
			payload:    `{"error":`,
			wantAPI:    true,
		},
	}

	for _, response := range responses {
		t.Run(response.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					var requests atomic.Int64

					flushed := make(chan struct{})
					interrupted := make(chan struct{})
					release := make(chan struct{})

					server := httptest.NewServer(
						http.HandlerFunc(func(
							w http.ResponseWriter,
							r *http.Request,
						) {
							if requests.Add(1) != 1 {
								t.Error("unexpected additional request")
								w.WriteHeader(
									http.StatusInternalServerError,
								)
								return
							}

							w.Header().Set(
								"Content-Type",
								"application/json",
							)

							w.WriteHeader(response.statusCode)

							if _, err := w.Write(
								[]byte(response.payload),
							); err != nil {
								t.Error("failed to write partial response")
								return
							}

							flusher, ok := w.(http.Flusher)

							if !ok {
								t.Error("response writer does not support flushing")
								return
							}

							flusher.Flush()

							close(flushed)

							select {
							case <-r.Context().Done():
								close(interrupted)

							case <-release:
							}
						}),
					)

					defer server.Close()
					defer close(release)

					httpClient := server.Client()
					httpClient.Timeout = tt.clientTimeout

					bodyReadStarted := make(chan struct{})

					transport := httpClient.Transport

					if transport == nil {
						transport = http.DefaultTransport
					}

					httpClient.Transport = roundTripperFunc(
						func(req *http.Request) (*http.Response, error) {
							resp, err := transport.RoundTrip(req)

							if err != nil {
								return nil, err
							}

							resp.Body = &notifyingResponseBody{
								ReadCloser: resp.Body,
								started:    bodyReadStarted,
							}

							return resp, nil
						},
					)

					client, err := NewClient(
						server.URL,
						"synthetic-test-token",
						httpClient,
					)

					if err != nil {
						t.Fatalf(
							"unexpected constructor error: %v",
							err,
						)
					}

					ctx, cancel := context.WithTimeout(
						context.Background(),
						tt.contextTimeout,
					)
					defer cancel()

					req, err := client.newRequest(
						ctx,
						http.MethodGet,
						"/my/agent",
						nil,
					)

					if err != nil {
						t.Fatalf(
							"failed to create request: %v",
							err,
						)
					}

					type result struct {
						value           int
						err             error
						headersReceived bool
					}

					results := make(chan result, 1)

					go func() {
						resp, err := client.execute(req)

						if err != nil {
							results <- result{
								err: err,
							}
							return
						}

						value, err := decodeResponse[int](
							resp.Body,
						)

						results <- result{
							value:           value,
							err:             err,
							headersReceived: true,
						}
					}()

					select {
					case <-flushed:
					case <-time.After(5 * time.Second):
						t.Fatal("server did not flush response")
					}

					select {
					case <-bodyReadStarted:
					case <-time.After(5 * time.Second):
						t.Fatal("client did not begin reading response body")
					}

					if tt.explicitCancel {
						cancel()
					}

					var got result

					select {
					case got = <-results:
					case <-time.After(6 * time.Second):
						t.Fatal("response reading did not terminate")
					}

					if got.err == nil {
						t.Fatal("expected response interruption error")
					}

					if !response.wantAPI &&
						!got.headersReceived {
						t.Error("request failed before response decoding")
					}

					if got.value != 0 {
						t.Error("expected zero value on failure")
					}

					var transportErr *TransportError

					if !errors.As(got.err, &transportErr) {
						t.Fatalf(
							"expected TransportError, got %T",
							got.err,
						)
					}

					if !errors.Is(got.err, tt.wantCause) {
						t.Errorf(
							"expected preserved cause %v",
							tt.wantCause,
						)
					}

					var apiErr *APIError

					hasAPIError := errors.As(
						got.err,
						&apiErr,
					)

					if hasAPIError != response.wantAPI {
						t.Errorf(
							"APIError presence = %t, want %t",
							hasAPIError,
							response.wantAPI,
						)
					}

					if hasAPIError {
						if apiErr.StatusCode != response.statusCode {
							t.Error("HTTP status was not preserved")
						}

						if apiErr.Code != 0 ||
							apiErr.Message != "" ||
							apiErr.RequestID != "" {
							t.Error("expected fallback API error")
						}
					}

					select {
					case <-interrupted:
					case <-time.After(5 * time.Second):
						t.Fatal("server did not observe interruption")
					}

					if got := requests.Load(); got != 1 {
						t.Errorf(
							"requests = %d, want 1",
							got,
						)
					}

					if tt.explicitCancel &&
						ctx.Err() != context.Canceled {
						t.Error("expected canceled request context")
					}

					if tt.contextTimeout < tt.clientTimeout &&
						ctx.Err() != context.DeadlineExceeded {
						t.Error("expected expired request context")
					}

					if tt.clientTimeout < tt.contextTimeout &&
						ctx.Err() != nil {
						t.Error("HTTP timeout should not cancel parent context")
					}
				})
			}
		})
	}
}
