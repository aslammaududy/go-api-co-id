package goapicoid

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultRegionalBaseURL   = "https://use.api.co.id/regional/indonesia"
	defaultExpeditionBaseURL = "https://use.api.co.id/expedition"
	defaultUserAgent         = "go-api-co-id/1.0"
)

// Client is the API client for api.co.id.
type Client struct {
	httpClient        *http.Client
	apiKey            string
	regionalBaseURL   string
	expeditionBaseURL string
	userAgent         string
}

// NewClient creates a new API client with the given API key.
func NewClient(apiKey string, opts ...Option) *Client {
	c := &Client{
		httpClient:        &http.Client{Timeout: 30 * time.Second},
		apiKey:            apiKey,
		regionalBaseURL:   defaultRegionalBaseURL,
		expeditionBaseURL: defaultExpeditionBaseURL,
		userAgent:         defaultUserAgent,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// NewRequest creates a new HTTP request with the given method, path, and body.
func (c *Client) NewRequest(method, path string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequest(method, path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-api-co-id", c.apiKey)
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	return req, nil
}

// Do sends an HTTP request and decodes the response into v.
func (c *Client) Do(req *http.Request, v interface{}) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	const maxBodySize = 10 * 1024 * 1024 // 10 MB
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return err
	}

	if resp.StatusCode >= 400 {
		return c.handleErrorResponse(resp.StatusCode, body)
	}

	if v != nil && len(body) > 0 {
		if err := json.Unmarshal(body, v); err != nil {
			return err
		}
	}
	return nil
}

// handleErrorResponse maps HTTP status codes to typed errors.
func (c *Client) handleErrorResponse(statusCode int, body []byte) error {
	switch statusCode {
	case http.StatusUnauthorized:
		return ErrInvalidAPIKey
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusTooManyRequests:
		return ErrRateLimited
	default:
		var apiErr APIError
		if err := json.Unmarshal(body, &apiErr); err != nil {
			return &APIError{Code: statusCode, Message: string(body)}
		}
		apiErr.Code = statusCode
		return &apiErr
	}
}

// buildURL constructs a URL from base path and segments.
func (c *Client) buildURL(baseURL string, segments ...string) string {
	parts := []string{strings.TrimRight(baseURL, "/")}
	parts = append(parts, segments...)
	return strings.Join(parts, "/")
}

// buildQueryURL constructs a URL with query parameters.
func (c *Client) buildQueryURL(baseURL string, params map[string]string) string {
	u, err := url.Parse(baseURL)
	if err != nil {
		return baseURL
	}
	q := u.Query()
	for k, v := range params {
		q.Set(k, v)
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// ContextDo sends a request with context support.
func (c *Client) ContextDo(ctx context.Context, req *http.Request, v interface{}) error {
	req = req.WithContext(ctx)
	return c.Do(req, v)
}
