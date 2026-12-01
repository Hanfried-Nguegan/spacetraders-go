package spacetraders

import (
	"encoding/json"
	"errors"
	"io"
)

// Response represents a generic response from the SpaceTraders API.
type Response[T any] struct {
	Data T `json:"data"`
}

func decodeResponse[T any](body io.ReadCloser) (T, error) {
	var zero T

	if body == nil {
		return zero, errors.New("response body must not be nil")
	}

	defer body.Close()

	var response Response[*T]

	decoder := json.NewDecoder(body)

	if err := decoder.Decode(&response); err != nil {
		return zero, errors.New("failed to decode API response")
	}

	if response.Data == nil {
		return zero, errors.New("API response is missing data")
	}

	var extra json.RawMessage

	if err := decoder.Decode(&extra); err != io.EOF {
		return zero, errors.New("unexpected content after API response")
	}

	return *response.Data, nil
}
