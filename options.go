package goapicoid

import "net/http"

// Option configures the Client.
type Option func(*Client)

// WithHTTPClient sets a custom HTTP client.
func WithHTTPClient(client *http.Client) Option {
	return func(c *Client) {
		c.httpClient = client
	}
}

// WithRegionalBaseURL sets a custom base URL for the Regional API.
func WithRegionalBaseURL(url string) Option {
	return func(c *Client) {
		c.regionalBaseURL = url
	}
}

// WithExpeditionBaseURL sets a custom base URL for the Expedition API.
func WithExpeditionBaseURL(url string) Option {
	return func(c *Client) {
		c.expeditionBaseURL = url
	}
}
