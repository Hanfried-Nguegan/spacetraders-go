package spacetraders

import (
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"
	"testing"
)

func TestDecodeResponseAgent(t *testing.T) {
	payload := `{
		"data": {
			"accountId": "test-account",
			"symbol": "COMMANDER",
			"headquarters": "X1-TEST-A1",
			"credits": 175000,
			"startingFaction": "COSMIC",
			"shipCount": 2
		}
	}`

	body := io.NopCloser(strings.NewReader(payload))

	want := Agent{
		AccountID:       "test-account",
		Symbol:          "COMMANDER",
		Headquarters:    "X1-TEST-A1",
		Credits:         175000,
		StartingFaction: "COSMIC",
		ShipCount:       2,
	}

	got, err := decodeResponse[Agent](body)

	if err != nil {
		t.Fatalf("unexpected decoding error: %v", err)
	}

	if got != want {
		t.Errorf("agent = %+v, want %+v", got, want)
	}
}

func TestDecodeResponseAgentSlice(t *testing.T) {
	payload := `{
		"data": [
			{"symbol": "AGENT-1", "credits": 1000},
			{"symbol": "AGENT-2", "credits": 2000}
		]
	}`

	body := io.NopCloser(strings.NewReader(payload))

	want := []Agent{
		{Symbol: "AGENT-1", Credits: 1000},
		{Symbol: "AGENT-2", Credits: 2000},
	}

	got, err := decodeResponse[[]Agent](body)

	if err != nil {
		t.Fatalf("unexpected decoding error: %v", err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("agent = %+v, want %+v", got, want)
	}
}

func TestDecodeResponseInteger(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    int
	}{
		{
			name:    "positive integer",
			payload: `{"data": 500}`,
			want:    500,
		},
		{
			name:    "zero value",
			payload: `{"data": 0}`,
			want:    0,
		},
		{
			name:    "negative integer",
			payload: `{"data": -10}`,
			want:    -10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := io.NopCloser(strings.NewReader(tt.payload))

			got, err := decodeResponse[int](body)

			if err != nil {
				t.Fatalf("unexpected decoding error: %v", err)
			}

			if got != tt.want {
				t.Errorf("value = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDecodeResponseCompatibility(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		want    Agent
	}{
		{
			name:    "trailing whitespaces",
			payload: "{\"data\":{\"symbol\":\"COMMANDER\"}}\n\t ",
			want:    Agent{Symbol: "COMMANDER"},
		},
		{
			name:    "unknown agent field",
			payload: `{"data": {"symbol": "COMMANDER","futureField": "new-value"}}`,
			want:    Agent{Symbol: "COMMANDER"},
		},
		{
			name:    "additional envelope metadata",
			payload: `{"data": {"symbol": "COMMANDER"},"meta": {"total": 1}}`,
			want:    Agent{Symbol: "COMMANDER"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := io.NopCloser(strings.NewReader(tt.payload))

			got, err := decodeResponse[Agent](body)

			if err != nil {
				t.Fatalf("unexpected decoding error: %v", err)
			}

			if got != tt.want {
				t.Errorf("agent = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDecodeResponseInvalidInput(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		nilBody bool
		wantErr string
	}{
		{
			name:    "nil response body",
			nilBody: true,
			wantErr: "response body must not be nil",
		},
		{
			name:    "empty response body",
			payload: "",
			wantErr: "failed to decode API response",
		},
		{
			name:    "whitespace response body",
			payload: "   \n\t",
			wantErr: "failed to decode API response",
		},
		{
			name:    "malformed JSON",
			payload: `{"data":`,
			wantErr: "failed to decode API response",
		},
		{
			name:    "missing data property",
			payload: `{}`,
			wantErr: "API response is missing data",
		},
		{
			name:    "null data property",
			payload: `{"data": null}`,
			wantErr: "API response is missing data",
		},
		{
			name:    "null response envelope",
			payload: `null`,
			wantErr: "API response is missing data",
		},
		{
			name:    "incorrect data type",
			payload: `{"data": "invalid-agent"}`,
			wantErr: "failed to decode API response",
		},
		{
			name:    "incorrect field type",
			payload: `{"data": {"credits": "invalid"}}`,
			wantErr: "failed to decode API response",
		},
		{
			name:    "multiple JSON objects",
			payload: `{"data": {}} {"unexpected": true}`,
			wantErr: "unexpected content after API response",
		},
		{
			name:    "unexpected trailing content",
			payload: `{"data": {}} INVALID`,
			wantErr: "unexpected content after API response",
		},
		{
			name:    "integer overflow",
			payload: `{"data": {"credits": 9223372036854775808}}`,
			wantErr: "failed to decode API response",
		},
		{
			name:    "partially decoded agent",
			payload: `{"data": {"symbol": "COMMANDER", "credits": "invalid"}}`,
			wantErr: "failed to decode API response",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body io.ReadCloser

			if !tt.nilBody {
				body = io.NopCloser(strings.NewReader(tt.payload))
			}

			got, err := decodeResponse[Agent](body)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if err.Error() != tt.wantErr {
				t.Errorf("error = %q, want %q", err.Error(), tt.wantErr)
			}

			if got != (Agent{}) {
				t.Error("expected zero-value agent on failure")
			}
		})
	}
}

type trackingReadCloser struct {
	io.Reader
	closeCount int
}

func (r *trackingReadCloser) Close() error {
	r.closeCount++
	return nil
}

func TestDecodeResponseBodyClosure(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr bool
	}{
		{
			name:    "successful decoding",
			payload: `{"data": {"symbol": "COMMANDER"}}`,
		},
		{
			name:    "malformed JSON",
			payload: `{"data":`,
			wantErr: true,
		},
		{
			name:    "missing data",
			payload: `{}`,
			wantErr: true,
		},
		{
			name:    "unexpected trailing content",
			payload: `{"data": {}} INVALID`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body := &trackingReadCloser{
				Reader: strings.NewReader(tt.payload),
			}

			_, err := decodeResponse[Agent](body)

			if (err != nil) != tt.wantErr {
				t.Errorf("error presence = %t, want %t",
					err != nil, tt.wantErr)
			}

			if body.closeCount != 1 {
				t.Errorf("Close called %d times, want 1",
					body.closeCount)
			}
		})
	}
}

// failingReader simulates a failure while reading response data.
type failingReader struct{}

func (failingReader) Read(_ []byte) (int, error) {
	return 0, errors.New("simulated sensitive transport error")
}

func TestDecodeResponseReadFailure(t *testing.T) {
	body := &trackingReadCloser{
		Reader: failingReader{},
	}

	got, err := decodeResponse[Agent](body)

	if err == nil {
		t.Fatal("expected a read error")
	}

	var transportErr *TransportError

	if !errors.As(err, &transportErr) {
		t.Fatalf("expected TransportError, got %T", err)
	}

	if err.Error() != "SpaceTraders HTTP communication failed" {
		t.Error("unexpected or unsanitized transport error")
	}

	if strings.Contains(
		err.Error(),
		"simulated sensitive transport error",
	) {
		t.Error("sensitive transport error exposed")
	}

	cause := errors.Unwrap(transportErr)

	if cause == nil {
		t.Fatal("expected underlying transport error")
	}

	if cause.Error() != "simulated sensitive transport error" {
		t.Error("underlying transport error was not preserved")
	}

	if got != (Agent{}) {
		t.Error("expected zero-value agent on failure")
	}

	if body.closeCount != 1 {
		t.Errorf(
			"Close called %d times, want 1",
			body.closeCount,
		)
	}
}

func TestDecodeResponseSensitiveDataExclusion(t *testing.T) {
	const sensitive = "synthetic-sensitive-value"

	payload := `{"data": {"credits": "` + sensitive + `"}}`

	body := io.NopCloser(strings.NewReader(payload))

	_, err := decodeResponse[Agent](body)

	if err == nil {
		t.Fatal("expected a decoding error")
	}

	if strings.Contains(err.Error(), sensitive) {
		t.Error("sensitive response content exposed in error")
	}
}

func TestDecodeResponseBodySize(t *testing.T) {
	tests := []struct {
		name     string
		bodySize int
		wantErr  bool
	}{
		{
			name:     "one byte below limit",
			bodySize: maxResponseBodySize - 1,
		},
		{
			name:     "exactly at limit",
			bodySize: maxResponseBodySize,
		},
		{
			name:     "one byte above limit",
			bodySize: maxResponseBodySize + 1,
			wantErr:  true,
		},
		{
			name:     "twice the maximum size",
			bodySize: maxResponseBodySize * 2,
			wantErr:  true,
		},
	}

	const payload = `{"data":42}`

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			padding := strings.Repeat(
				" ",
				tt.bodySize-len(payload),
			)

			reader := strings.NewReader(payload + padding)

			body := &trackingReadCloser{
				Reader: reader,
			}

			got, err := decodeResponse[int](body)

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected response size error")
				}

				want := "API response exceeds maximum allowed size"

				if err.Error() != want {
					t.Errorf(
						"error = %q, want %q",
						err.Error(),
						want,
					)
				}

				if got != 0 {
					t.Errorf(
						"result = %d, want zero value",
						got,
					)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if got != 42 {
					t.Errorf(
						"result = %d, want 42",
						got,
					)
				}
			}

			bytesRead := tt.bodySize - reader.Len()

			wantBytesRead := min(
				tt.bodySize,
				maxResponseBodySize+1,
			)

			if bytesRead != wantBytesRead {
				t.Errorf(
					"bytes read = %d, want %d",
					bytesRead,
					wantBytesRead,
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

type responseErrorReader struct {
	err error
}

func (r responseErrorReader) Read(_ []byte) (int, error) {
	return 0, r.err
}

func TestDecodeResponseErrorPropagation(t *testing.T) {
	connectionErr := errors.New(
		"synthetic-sensitive-connection-error",
	)

	tests := []struct {
		name      string
		readErr   error
		wantCause error
		prefix    string
	}{
		{
			name:      "context canceled",
			readErr:   context.Canceled,
			wantCause: context.Canceled,
		},
		{
			name:      "context deadline exceeded",
			readErr:   context.DeadlineExceeded,
			wantCause: context.DeadlineExceeded,
		},
		{
			name: "wrapped context cancellation",
			readErr: fmt.Errorf(
				"response read failed: %w",
				context.Canceled,
			),
			wantCause: context.Canceled,
		},
		{
			name: "wrapped context deadline",
			readErr: fmt.Errorf(
				"response read failed: %w",
				context.DeadlineExceeded,
			),
			wantCause: context.DeadlineExceeded,
		},
		{
			name:      "unexpected EOF",
			readErr:   io.ErrUnexpectedEOF,
			wantCause: io.ErrUnexpectedEOF,
		},
		{
			name:      "connection failure",
			readErr:   connectionErr,
			wantCause: connectionErr,
		},
		{
			name:      "cancellation after partial response",
			readErr:   context.Canceled,
			wantCause: context.Canceled,
			prefix:    `{"data":`,
		},
		{
			name:      "deadline after partial response",
			readErr:   context.DeadlineExceeded,
			wantCause: context.DeadlineExceeded,
			prefix:    `{"data":`,
		},
		{
			name:      "failure after complete JSON",
			readErr:   io.ErrUnexpectedEOF,
			wantCause: io.ErrUnexpectedEOF,
			prefix:    `{"data":42}`,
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

			got, err := decodeResponse[int](body)

			if err == nil {
				t.Fatal("expected response read error")
			}

			var transportErr *TransportError

			if !errors.As(err, &transportErr) {
				t.Fatalf(
					"expected TransportError, got %T",
					err,
				)
			}

			if !errors.Is(err, tt.wantCause) {
				t.Error("underlying error was not preserved")
			}

			if errors.Unwrap(transportErr) != tt.readErr {
				t.Error("original error identity was not preserved")
			}

			if err.Error() !=
				"SpaceTraders HTTP communication failed" {
				t.Error("unexpected or unsanitized transport error")
			}

			if got != 0 {
				t.Errorf(
					"result = %d, want zero value",
					got,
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
