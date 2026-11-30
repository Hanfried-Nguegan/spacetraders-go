package spacetraders

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
)

// Client provides access to the SpaceTraders API.
type Client struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

// NewClient creates a SpaceTraders client with validated configuration.
func NewClient(baseURL string, token string, httpClient *http.Client) (*Client, error) {
	if strings.TrimSpace(token) == "" {
		return nil, errors.New("authentication token must not be empty")
	}

	if httpClient == nil {
		return nil, errors.New("HTTP client must not be nil")
	}

	parsedURL, err := url.Parse(baseURL)
	if err != nil {
		return nil, errors.New("invalid base URL")
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return nil, errors.New("base URL must use HTTP or HTTPS")
	}

	if parsedURL.Hostname() == "" {
		return nil, errors.New("base URL must contain a host")
	}

	if parsedURL.User != nil || parsedURL.RawQuery != "" ||
		parsedURL.ForceQuery || parsedURL.Fragment != "" {
		return nil, errors.New("base URL must not contain credentials, query parameters or fragments")
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
		httpClient: httpClient,
	}, nil
}
