package spacetraders

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const maxErrorBodySize = 64 * 1024 // 64 KiB

type TransportError struct {
	cause error
}

type APIError struct {
	StatusCode int
	Code       int
	Message    string
	RequestID  string
}

func (e *APIError) Error() string {
	return fmt.Sprintf(
		"SpaceTraders API error: HTTP %d, code %d",
		e.StatusCode,
		e.Code,
	)
}

type apiErrorPayload struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

type apiErrorResponse struct {
	Error *apiErrorPayload `json:"error"`
}

func decodeAPIError(resp *http.Response) error {
	if resp == nil {
		return errors.New("HTTP response must not be nil")
	}

	apiErr := &APIError{
		StatusCode: resp.StatusCode,
	}

	if resp.Body == nil {
		return apiErr
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodySize+1))

	if err != nil {
		return errors.Join(apiErr, wrapTransportError(err))
	}

	if len(body) > maxErrorBodySize {
		return apiErr
	}

	var envelope apiErrorResponse

	if err := json.Unmarshal(body, &envelope); err != nil {
		return apiErr
	}

	if envelope.Error == nil ||
		envelope.Error.Code <= 0 ||
		strings.TrimSpace(envelope.Error.Message) == "" {
		return apiErr
	}

	apiErr.Code = envelope.Error.Code
	apiErr.Message = envelope.Error.Message
	apiErr.RequestID = envelope.Error.RequestID

	return apiErr
}

func (e *TransportError) Error() string {
	return "SpaceTraders HTTP communication failed"
}

func (e *TransportError) Unwrap() error {
	return e.cause
}

func wrapTransportError(err error) error {
	if err == nil {
		return nil
	}

	return &TransportError{
		cause: err,
	}
}
