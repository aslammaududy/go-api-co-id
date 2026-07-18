// Package goapicoid provides a Go client for the api.co.id Indonesia
// Regional API and Shipping Cost API.
//
// The package wraps the REST API at https://api.co.id and provides
// typed Go structs for all responses, functional options for client
// configuration, and comprehensive error handling.
//
// # Quick Start
//
//	client := goapicoid.NewClient("your-api-key")
//	provinces, err := client.ListProvinces(context.Background())
//
// # Error Handling
//
// Errors from the API are returned as typed errors:
//
//	var apiErr *goapicoid.APIError
//	if errors.As(err, &apiErr) {
//	    log.Printf("API error %d: %s", apiErr.Code, apiErr.Message)
//	}
package goapicoid
