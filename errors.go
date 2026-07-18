package goapicoid

import (
	"errors"
	"fmt"
)

// Sentinel errors for common API error conditions.
var (
	// ErrInvalidAPIKey is returned when the API key is missing or invalid (HTTP 401).
	ErrInvalidAPIKey = errors.New("invalid or missing API key")

	// ErrNotFound is returned when a requested resource is not found (HTTP 404).
	ErrNotFound = errors.New("resource not found")

	// ErrRateLimited is returned when the API rate limit is exceeded (HTTP 429).
	ErrRateLimited = errors.New("rate limit exceeded")
)

// APIError represents an error response from the api.co.id API.
type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// Error returns a formatted error string.
func (e *APIError) Error() string {
	return fmt.Sprintf("api error %d: %s", e.Code, e.Message)
}
