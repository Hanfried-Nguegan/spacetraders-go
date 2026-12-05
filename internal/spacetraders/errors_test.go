package spacetraders

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestAPIError(t *testing.T) {
	tests := []struct {
		name   string
		apiErr *APIError
		want   string
	}{
		{
			name: "unauthorized",
			apiErr: &APIError{
				StatusCode: http.StatusUnauthorized,
				Code:       4100,
			},
			want: "SpaceTraders API error: HTTP 401, code 4100",
		},
		{
			name: "rate limited",
			apiErr: &APIError{
				StatusCode: http.StatusTooManyRequests,
				Code:       4000,
			},
			want: "SpaceTraders API error: HTTP 429, code 4000",
		},
		{
			name: "internal server",
			apiErr: &APIError{
				StatusCode: http.StatusInternalServerError,
				Code:       5000,
			},
			want: "SpaceTraders API error: HTTP 500, code 5000",
		},
		{
			name: "missing API error code",
			apiErr: &APIError{
				StatusCode: http.StatusBadGateway,
			},
			want: "SpaceTraders API error: HTTP 502, code 0",
		},
		{
			name:   "zero value",
			apiErr: &APIError{},
			want:   "SpaceTraders API error: HTTP 0, code 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.apiErr.Error()

			if got != tt.want {
				t.Errorf("error = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAPIErrorSensitiveDataExclusion(t *testing.T) {
	tests := []struct {
		name      string
		apiErr    *APIError
		sensitive string
	}{
		{
			name: "sensitive message",
			apiErr: &APIError{
				StatusCode: http.StatusUnauthorized,
				Code:       4100,
				Message:    "synthetic-sensitive-message",
			},
			sensitive: "synthetic-sensitive-message",
		},
		{
			name: "sensitive request ID",
			apiErr: &APIError{
				StatusCode: http.StatusUnauthorized,
				Code:       4100,
				Message:    "synthetic-sensitive-request-id",
			},
			sensitive: "synthetic-sensitive-request-id",
		},
		{
			name: "message containing newline",
			apiErr: &APIError{
				StatusCode: http.StatusBadRequest,
				Message:    "invalid request\nforged-log-entry",
			},
			sensitive: "forged-log-entry",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.apiErr.Error()

			if strings.Contains(got, tt.sensitive) {
				t.Error("API error contains sensitive information")
			}
		})
	}
}

func TestAPIErrorAs(t *testing.T) {
	original := &APIError{
		StatusCode: http.StatusUnauthorized,
		Code:       4100,
		Message:    "Invalid token",
		RequestID:  "test-request-id",
	}
	tests := []struct {
		name      string
		err       error
		want      *APIError
		wantMatch bool
	}{
		{
			name:      "direct API error",
			err:       original,
			want:      original,
			wantMatch: true,
		},
		{
			name:      "wrapped API error",
			err:       fmt.Errorf("request failed: %w", original),
			want:      original,
			wantMatch: true,
		},
		{
			name: "multiple wrapping levels",
			err: fmt.Errorf(
				"navigation failed: %w",
				fmt.Errorf("request failed: %w", original),
			),
			want:      original,
			wantMatch: true,
		},
		{
			name: "unrelated error",
			err:  errors.New("unrelated failure"),
		},
		{
			name: "nil error",
			err:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var target *APIError

			got := errors.As(tt.err, &target)

			if got != tt.wantMatch {
				t.Fatalf(
					"errors.As() = %t, want %t",
					got,
					tt.wantMatch,
				)
			}

			if target != tt.want {
				t.Error("unexpected APIError instance")
			}

			if tt.wantMatch && !errors.Is(tt.err, tt.want) {
				t.Error("error chain does not preserve original error")
			}
		})
	}
}

func TestDecodeAPIError(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		payload    string
		want       APIError
	}{
		{
			name:       "valid authentication error",
			statusCode: http.StatusUnauthorized,
			payload: `{
				"error": {
					"code": 4100,
					"message": "Invalid token",
					"requestId": "test-request-id"
				}
			}`,
			want: APIError{
				StatusCode: http.StatusUnauthorized,
				Code:       4100,
				Message:    "Invalid token",
				RequestID:  "test-request-id",
			},
		},
		{
			name:       "optional request ID missing",
			statusCode: http.StatusBadRequest,
			payload: `{
				"error": {
					"code": 4001,
					"message": "Invalid request"
				}
			}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
				Code:       4001,
				Message:    "Invalid request",
			},
		},
		{
			name:       "unknown JSON fields",
			statusCode: http.StatusBadRequest,
			payload: `{
				"error": {
					"code": 4001,
					"message": "Invalid request",
					"data": {"details": "additional information"}
				},
				"metadata": {}
			}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
				Code:       4001,
				Message:    "Invalid request",
			},
		},
		{
			name:       "malformed JSON",
			statusCode: http.StatusBadRequest,
			payload:    `{"error":`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			name:       "empty body",
			statusCode: http.StatusInternalServerError,
			payload:    "",
			want: APIError{
				StatusCode: http.StatusInternalServerError,
			},
		},
		{
			name:       "HTML response",
			statusCode: http.StatusBadGateway,
			payload:    "<html>Bad Gateway</html>",
			want: APIError{
				StatusCode: http.StatusBadGateway,
			},
		},
		{
			name:       "missing error property",
			statusCode: http.StatusInternalServerError,
			payload:    `{}`,
			want: APIError{
				StatusCode: http.StatusInternalServerError,
			},
		},
		{
			name:       "null error property",
			statusCode: http.StatusInternalServerError,
			payload:    `{"error":null}`,
			want: APIError{
				StatusCode: http.StatusInternalServerError,
			},
		},
		{
			name:       "empty error object",
			statusCode: http.StatusBadRequest,
			payload:    `{"error":{}}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			name:       "missing error code",
			statusCode: http.StatusBadRequest,
			payload:    `{"error":{"message":"Invalid request"}}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			name:       "negative error code",
			statusCode: http.StatusBadRequest,
			payload:    `{"error":{"code":-1,"message":"Invalid request"}}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			name:       "zero error code",
			statusCode: http.StatusBadRequest,
			payload:    `{"error":{"code":0,"message":"Invalid request"}}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			name:       "missing message",
			statusCode: http.StatusUnauthorized,
			payload:    `{"error":{"code":4100}}`,
			want: APIError{
				StatusCode: http.StatusUnauthorized,
			},
		},
		{
			name:       "empty message",
			statusCode: http.StatusUnauthorized,
			payload:    `{"error":{"code":4100,"message":""}}`,
			want: APIError{
				StatusCode: http.StatusUnauthorized,
			},
		},
		{
			name:       "whitespace message",
			statusCode: http.StatusUnauthorized,
			payload:    `{"error":{"code":4100,"message":" \t\n "}}`,
			want: APIError{
				StatusCode: http.StatusUnauthorized,
			},
		},
		{
			name:       "incorrect error code type",
			statusCode: http.StatusBadRequest,
			payload:    `{"error":{"code":"invalid","message":"Failure"}}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
			},
		},
		{
			name:       "multiple JSON objects",
			statusCode: http.StatusBadRequest,
			payload:    `{"error":{"code":4001,"message":"Failure"}} {}`,
			want: APIError{
				StatusCode: http.StatusBadRequest,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := &trackingReadCloser{
				Reader: strings.NewReader(tt.payload),
			}

			resp := &http.Response{
				StatusCode: tt.statusCode,
				Body:       body,
			}

			err := decodeAPIError(resp)

			var apiErr *APIError

			if !errors.As(err, &apiErr) || apiErr == nil {
				t.Fatalf(
					"expected non-nil *APIError, got %T",
					err,
				)
			}

			if *apiErr != tt.want {
				t.Errorf(
					"API error = %+v, want %+v",
					*apiErr,
					tt.want,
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

func TestDecodeAPIErrorUnavailableResponse(t *testing.T) {
	tests := []struct {
		name    string
		resp    *http.Response
		wantAPI bool
		wantErr string
	}{
		{
			name:    "nil response",
			resp:    nil,
			wantAPI: false,
			wantErr: "HTTP response must not be nil",
		},
		{
			name: "nil response body",
			resp: &http.Response{
				StatusCode: http.StatusBadGateway,
			},
			wantAPI: true,
			wantErr: "SpaceTraders API error: HTTP 502, code 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := decodeAPIError(tt.resp)

			if err == nil {
				t.Fatal("expected an error")
			}

			if err.Error() != tt.wantErr {
				t.Errorf(
					"error = %q, want %q",
					err.Error(),
					tt.wantErr,
				)
			}

			var apiErr *APIError

			if got := errors.As(err, &apiErr); got != tt.wantAPI {
				t.Errorf(
					"APIError match = %t, want %t",
					got,
					tt.wantAPI,
				)
			}
		})
	}
}

func TestDecodeAPIErrorReadFailure(t *testing.T) {
	body := &trackingReadCloser{
		Reader: failingReader{},
	}

	resp := &http.Response{
		StatusCode: http.StatusBadGateway,
		Body:       body,
	}

	err := decodeAPIError(resp)

	var apiErr *APIError

	if !errors.As(err, &apiErr) || apiErr == nil {
		t.Fatal("expected fallback APIError")
	}

	want := APIError{
		StatusCode: http.StatusBadGateway,
	}

	if *apiErr != want {
		t.Errorf(
			"API error = %+v, want %+v",
			*apiErr,
			want,
		)
	}

	if body.closeCount != 1 {
		t.Errorf(
			"Close called %d times, want 1",
			body.closeCount,
		)
	}

	if strings.Contains(
		err.Error(),
		"simulated sensitive transport error",
	) {
		t.Error("underlying read error exposed sensitive information")
	}
}

func TestDecodeAPIErrorBodySize(t *testing.T) {
	payload := `{"error":{"code":4100,"message":"Invalid token"}}`

	tests := []struct {
		name     string
		bodySize int
		wantCode int
	}{
		{
			name:     "one byte below limit",
			bodySize: maxErrorBodySize - 1,
			wantCode: 4100,
		},
		{
			name:     "exactly at limit",
			bodySize: maxErrorBodySize,
			wantCode: 4100,
		},
		{
			name:     "one byte above limit",
			bodySize: maxErrorBodySize + 1,
			wantCode: 0,
		},
		{
			name:     "significantly oversized body",
			bodySize: maxErrorBodySize * 2,
			wantCode: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			paddedPayload := payload + strings.Repeat(
				" ",
				tt.bodySize-len(payload),
			)

			reader := strings.NewReader(paddedPayload)

			body := &trackingReadCloser{
				Reader: reader,
			}

			resp := &http.Response{
				StatusCode: http.StatusUnauthorized,
				Body:       body,
			}

			err := decodeAPIError(resp)

			var apiErr *APIError

			if !errors.As(err, &apiErr) || apiErr == nil {
				t.Fatal("expected *APIError")
			}

			if apiErr.Code != tt.wantCode {
				t.Errorf(
					"API code = %d, want %d",
					apiErr.Code,
					tt.wantCode,
				)
			}

			if apiErr.StatusCode != http.StatusUnauthorized {
				t.Error("HTTP status code was not preserved")
			}

			if body.closeCount != 1 {
				t.Errorf(
					"Close called %d times, want 1",
					body.closeCount,
				)
			}

			bytesRead := tt.bodySize - reader.Len()

			wantBytesRead := min(
				tt.bodySize,
				maxErrorBodySize+1,
			)

			if bytesRead != wantBytesRead {
				t.Errorf(
					"bytes read = %d, want %d",
					bytesRead,
					wantBytesRead,
				)
			}
		})
	}
}

func TestDecodeAPIErrorSensitiveDataExclusion(t *testing.T) {
	const sensitiveMessage = "synthetic-sensitive-message"
	const sensitiveRequestID = "synthetic-sensitive-request-id"

	payload := fmt.Sprintf(
		`{"error":{"code":4100,"message":%q,"requestId":%q}}`,
		sensitiveMessage,
		sensitiveRequestID,
	)

	resp := &http.Response{
		StatusCode: http.StatusUnauthorized,

		Body: io.NopCloser(strings.NewReader(payload)),
	}

	err := decodeAPIError(resp)

	var apiErr *APIError

	if !errors.As(err, &apiErr) || apiErr == nil {
		t.Fatal("expected *APIError")
	}

	if apiErr.Message != sensitiveMessage {
		t.Error("expected original message to be preserved")
	}

	if apiErr.RequestID != sensitiveRequestID {
		t.Error("expected original request ID to be preserved")
	}

	for _, sensitive := range []string{
		sensitiveMessage,
		sensitiveRequestID,
	} {
		if strings.Contains(err.Error(), sensitive) {
			t.Error("API error string exposes sensitive information")
		}
	}
}

func TestWrapTransportError(t *testing.T) {
	originalErr := errors.New("connection failed")

	tests := []struct {
		name    string
		cause   error
		wantNil bool
	}{
		{
			name:  "regular transport error",
			cause: originalErr,
		},
		{
			name:  "context canceled",
			cause: context.Canceled,
		},
		{
			name:  "context deadline exceeded",
			cause: context.DeadlineExceeded,
		},
		{
			name:    "nil error",
			cause:   nil,
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapTransportError(tt.cause)

			if tt.wantNil {
				if got != nil {
					t.Error("expected nil error")
				}

				return
			}

			var transportErr *TransportError

			if !errors.As(got, &transportErr) ||
				transportErr == nil {
				t.Fatal("expected non-nil *TransportError")
			}

			want := "SpaceTraders HTTP communication failed"

			if got.Error() != want {
				t.Errorf(
					"error = %q, want %q",
					got.Error(),
					want,
				)
			}

			if errors.Unwrap(got) != tt.cause {
				t.Error("original error was not preserved")
			}

			if !errors.Is(got, tt.cause) {
				t.Error("error chain does not preserve cause")
			}
		})
	}
}

func TestTransportErrorChain(t *testing.T) {
	connectionErr := errors.New("connection failure")

	tests := []struct {
		name      string
		cause     error
		target    error
		wantMatch bool
	}{
		{
			name:      "direct cancellation",
			cause:     context.Canceled,
			target:    context.Canceled,
			wantMatch: true,
		},
		{
			name:      "direct deadline exceeded",
			cause:     context.DeadlineExceeded,
			target:    context.DeadlineExceeded,
			wantMatch: true,
		},
		{
			name: "nested cancellation",
			cause: &url.Error{
				Op:  "Get",
				URL: "https://example.invalid",
				Err: context.Canceled,
			},
			target:    context.Canceled,
			wantMatch: true,
		},
		{
			name: "nested deadline exceeded",
			cause: &url.Error{
				Op:  "Get",
				URL: "https://example.invalid",
				Err: context.DeadlineExceeded,
			},
			target:    context.DeadlineExceeded,
			wantMatch: true,
		},
		{
			name: "multiple wrapping levels",
			cause: fmt.Errorf(
				"network operation failed: %w",
				connectionErr,
			),
			target:    connectionErr,
			wantMatch: true,
		},
		{
			name:      "unrelated target",
			cause:     context.Canceled,
			target:    context.DeadlineExceeded,
			wantMatch: false,
		},
		{
			name:      "identical message different instance",
			cause:     connectionErr,
			target:    errors.New("connection failure"),
			wantMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := wrapTransportError(tt.cause)

			outer := fmt.Errorf(
				"fleet operation failed: %w",
				wrapped,
			)

			got := errors.Is(outer, tt.target)

			if got != tt.wantMatch {
				t.Errorf(
					"errors.Is() = %t, want %t",
					got,
					tt.wantMatch,
				)
			}
		})
	}
}

func TestTransportErrorAs(t *testing.T) {
	original := &url.Error{
		Op:  "Get",
		URL: "https://example.invalid",
		Err: context.DeadlineExceeded,
	}

	tests := []struct {
		name      string
		cause     error
		want      *url.Error
		wantMatch bool
	}{
		{
			name:      "direct URL error",
			cause:     original,
			want:      original,
			wantMatch: true,
		},
		{
			name: "wrapped URL error",
			cause: fmt.Errorf(
				"request failed: %w",
				original,
			),
			want:      original,
			wantMatch: true,
		},
		{
			name:  "unrelated error",
			cause: errors.New("unrelated failure"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := wrapTransportError(tt.cause)

			var target *url.Error

			got := errors.As(wrapped, &target)

			if got != tt.wantMatch {
				t.Fatalf(
					"errors.As() = %t, want %t",
					got,
					tt.wantMatch,
				)
			}

			if target != tt.want {
				t.Error("unexpected URL error instance")
			}
		})
	}
}

func TestTransportErrorSensitiveDataExclusion(t *testing.T) {
	tests := []struct {
		name      string
		cause     error
		sensitive string
	}{
		{
			name: "sensitive error message",
			cause: errors.New(
				"request failed: synthetic-secret-value",
			),
			sensitive: "synthetic-secret-value",
		},
		{
			name: "sensitive URL query parameter",
			cause: &url.Error{
				Op: "Get",
				URL: "https://example.invalid" +
					"?token=synthetic-query-secret",
				Err: errors.New("connection refused"),
			},
			sensitive: "synthetic-query-secret",
		},
		{
			name: "potential log injection",
			cause: errors.New(
				"request failed\nforged-log-entry",
			),
			sensitive: "forged-log-entry",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			wrapped := wrapTransportError(tt.cause)

			if strings.Contains(
				wrapped.Error(),
				tt.sensitive,
			) {
				t.Error(
					"transport error exposes sensitive information",
				)
			}

			formatted := fmt.Sprintf("%v", wrapped)

			if strings.Contains(formatted, tt.sensitive) {
				t.Error(
					"formatted error exposes sensitive information",
				)
			}

			outer := fmt.Errorf(
				"navigation failed: %w",
				wrapped,
			)

			if strings.Contains(
				outer.Error(),
				tt.sensitive,
			) {
				t.Error(
					"wrapped error exposes sensitive information",
				)
			}

			if !errors.Is(outer, tt.cause) {
				t.Error("original error was not preserved")
			}
		})
	}
}

func TestDecodeAPIErrorPropagation(t *testing.T) {
	connectionErr := errors.New(
		"synthetic-sensitive-connection-error",
	)

	tests := []struct {
		name       string
		statusCode int
		readErr    error
		wantCause  error
		prefix     string
	}{
		{
			name:       "context canceled",
			statusCode: http.StatusUnauthorized,
			readErr:    context.Canceled,
			wantCause:  context.Canceled,
		},
		{
			name:       "context deadline exceeded",
			statusCode: http.StatusTooManyRequests,
			readErr:    context.DeadlineExceeded,
			wantCause:  context.DeadlineExceeded,
		},
		{
			name:       "wrapped context cancellation",
			statusCode: http.StatusBadGateway,
			readErr: fmt.Errorf(
				"read interrupted: %w",
				context.Canceled,
			),
			wantCause: context.Canceled,
		},
		{
			name:       "wrapped context deadline",
			statusCode: http.StatusServiceUnavailable,
			readErr: fmt.Errorf(
				"read timed out: %w",
				context.DeadlineExceeded,
			),
			wantCause: context.DeadlineExceeded,
		},
		{
			name:       "unexpected EOF",
			statusCode: http.StatusInternalServerError,
			readErr:    io.ErrUnexpectedEOF,
			wantCause:  io.ErrUnexpectedEOF,
		},
		{
			name:       "connection failure",
			statusCode: http.StatusBadGateway,
			readErr:    connectionErr,
			wantCause:  connectionErr,
		},
		{
			name:       "cancellation after partial error response",
			statusCode: http.StatusUnauthorized,
			readErr:    context.Canceled,
			wantCause:  context.Canceled,
			prefix:     `{"error":{"code":4100,`,
		},
		{
			name:       "deadline after partial error response",
			statusCode: http.StatusTooManyRequests,
			readErr:    context.DeadlineExceeded,
			wantCause:  context.DeadlineExceeded,
			prefix:     `{"error":`,
		},
		{
			name:       "failure after complete error JSON",
			statusCode: http.StatusUnauthorized,
			readErr:    io.ErrUnexpectedEOF,
			wantCause:  io.ErrUnexpectedEOF,
			prefix:     `{"error":{"code":4100,"message":"Invalid token"}}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := io.MultiReader(
				strings.NewReader(tt.prefix),
				responseErrorReader{
					err: tt.readErr,
				},
			)

			body := &trackingReadCloser{
				Reader: reader,
			}

			resp := &http.Response{
				StatusCode: tt.statusCode,
				Body:       body,
			}

			err := decodeAPIError(resp)

			if err == nil {
				t.Fatal("expected combined API and transport error")
			}

			var apiErr *APIError

			if !errors.As(err, &apiErr) || apiErr == nil {
				t.Fatal("expected preserved APIError")
			}

			wantAPIError := APIError{
				StatusCode: tt.statusCode,
			}

			if *apiErr != wantAPIError {
				t.Error("unexpected fallback API error")
			}

			var transportErr *TransportError

			if !errors.As(err, &transportErr) ||
				transportErr == nil {
				t.Fatal("expected preserved TransportError")
			}

			if !errors.Is(err, tt.wantCause) {
				t.Error("underlying error was not preserved")
			}

			if errors.Unwrap(transportErr) != tt.readErr {
				t.Error("original error identity was not preserved")
			}

			wantMessage := fmt.Sprintf(
				"SpaceTraders API error: HTTP %d, code 0\n"+
					"SpaceTraders HTTP communication failed",
				tt.statusCode,
			)

			if err.Error() != wantMessage {
				t.Error("unexpected or unsanitized combined error")
			}

			if strings.Contains(
				err.Error(),
				"synthetic-sensitive-connection-error",
			) {
				t.Error("sensitive transport error exposed")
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
