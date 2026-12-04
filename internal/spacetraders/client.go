package spacetraders

import (
	"context"
	"errors"
	"io"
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
		parsedURL.ForceQuery || strings.Contains(baseURL, "#") {
		return nil, errors.New("base URL must not contain credentials, query parameters or fragments")
	}

	return &Client{
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
		httpClient: httpClient,
	}, nil
}

// newRequest constructs an HTTP request for the SpaceTraders API with the appropriate headers and context.
func (c *Client) newRequest(
	ctx context.Context,
	method string,
	endpoint string,
	body io.Reader,
) (*http.Request, error) {
	if endpoint == "" || !strings.HasPrefix(endpoint, "/") ||
		strings.HasPrefix(endpoint, "//") {
		return nil, errors.New("invalid API endpoint")
	}

	parsedEndpoint, err := url.Parse(endpoint)
	if err != nil {
		return nil, errors.New("invalid API endpoint")
	}

	if strings.Contains(endpoint, "#") {
		return nil, errors.New("invalid API endpoint")
	}

	for _, segment := range strings.Split(parsedEndpoint.Path, "/") {
		if segment == "." || segment == ".." {
			return nil, errors.New("invalid API endpoint path")
		}
	}

	requestURL := c.baseURL + endpoint

	req, err := http.NewRequestWithContext(
		ctx,
		method,
		requestURL,
		body,
	)
	if err != nil {
		return nil, errors.New("failed to construct HTTP request")
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return req, nil
}

func (c *Client) execute(req *http.Request) (*http.Response, error) {
	if req == nil {
		return nil, errors.New("HTTP request must not be nil")
	}

	resp, err := c.httpClient.Do(req)

	if err != nil {
		return nil, wrapTransportError(err)
	}

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, decodeAPIError(resp)
	}

	return resp, nil
}
