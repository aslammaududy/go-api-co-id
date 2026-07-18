# go-api-co-id

[![Go Reference](https://pkg.go.dev/badge/github.com/aslammaududy/go-api-co-id.svg)](https://pkg.go.dev/github.com/aslammaududy/go-api-co-id)
[![Go Report Card](https://goreportcard.com/badge/github.com/aslammaududy/go-api-co-id)](https://goreportcard.com/report/github.com/aslammaududy/go-api-co-id)

A Go client library for the [api.co.id](https://api.co.id) Indonesia Regional API and Shipping Cost API.

## Features

- 🇮🇩 **Indonesia Regional Data** — Provinces, regencies, districts, villages, postal codes
- 📦 **Shipping Cost Calculator** — Compare shipping rates from 14+ couriers
- 🔒 **Type-Safe** — Full Go type definitions for all API responses
- ⚡ **Go-Idiomatic** — Functional options, context support, comprehensive error handling
- 📚 **Well-Documented** — Testable examples that serve as documentation

## Installation

```bash
go get github.com/aslammaududy/go-api-co-id
```

## Quick Start

```go
package main

import (
	"context"
	"fmt"
	"log"

	goapicoid "github.com/aslammaududy/go-api-co-id"
)

func main() {
	// Create a new client with your API key
	client := goapicoid.NewClient("your-api-key")

	// List all provinces
	provinces, err := client.ListProvinces(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, p := range provinces {
		fmt.Printf("%s: %s\n", p.Code, p.Name)
	}
}
```

## API Reference

### Regional Indonesia API

| Method | Description | Returns |
|--------|-------------|---------|
| `ListProvinces(ctx)` | List all provinces | `[]Province` |
| `GetProvince(ctx, code)` | Get province by code | `*Province` |
| `ListRegencies(ctx)` | List all regencies | `[]Regency` |
| `GetRegency(ctx, code)` | Get regency by code | `*Regency` |
| `ListRegenciesByProvince(ctx, code)` | List regencies in a province | `[]Regency` |
| `ListDistricts(ctx)` | List all districts | `[]District` |
| `GetDistrict(ctx, code)` | Get district by code | `*District` |
| `ListDistrictsByRegency(ctx, code)` | List districts in a regency | `[]District` |
| `ListVillages(ctx)` | List all villages | `[]Village` |
| `GetVillage(ctx, code)` | Get village by code | `*Village` |
| `ListVillagesByDistrict(ctx, code)` | List villages in a district | `[]Village` |
| `GetPostalCode(ctx, code)` | Get postal code info | `*PostalCode` |
| `Search(ctx, query)` | Search locations | `[]SearchResult` |

### Shipping Cost API

| Method | Description | Returns |
|--------|-------------|---------|
| `GetShippingCost(ctx, origin, dest, weight)` | Get shipping cost options | `[]ShippingCost` |
| `GetShippingCostDetail(ctx, origin, dest, weight)` | Get all options including unavailable | `[]ShippingCost` |

## Configuration

```go
client := goapicoid.NewClient("your-api-key",
	goapicoid.WithHTTPClient(customHTTP),       // Custom HTTP client
	goapicoid.WithBaseURL("https://custom"),     // Override base URL
	goapicoid.WithRegionalBaseURL("https://..."),    // Override regional URL
	goapicoid.WithExpeditionBaseURL("https://..."),  // Override expedition URL
)
```

## Error Handling

The library returns typed errors for different failure scenarios:

```go
provinces, err := client.ListProvinces(ctx)
if err != nil {
	switch {
	case errors.Is(err, goapicoid.ErrInvalidAPIKey):
		fmt.Println("Invalid API key")
	case errors.Is(err, goapicoid.ErrNotFound):
		fmt.Println("Resource not found")
	case errors.Is(err, goapicoid.ErrRateLimited):
		fmt.Println("Rate limited, try again later")
	default:
		var apiErr *goapicoid.APIError
		if errors.As(err, &apiErr) {
			fmt.Printf("API error %d: %s\n", apiErr.Code, apiErr.Message)
		}
	}
}
```

## Shipping Cost Example

```go
// Calculate shipping cost from Jakarta to Bandung (1kg package)
costs, err := client.GetShippingCost(ctx,
	"3172051003",  // Origin village code (Jakarta)
	"3204282004",  // Destination village code (Bandung)
	1,             // Weight in kg
)

for _, cost := range costs {
	fmt.Printf("%s: Rp %.0f (%s)\n", cost.CourierName, cost.Price, cost.Estimation)
}
// Output:
// JNE Express: Rp 12000 (1-2 days)
// SiCepat Express: Rp 11000 (2-3 days)
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

MIT License

## Credits

- [api.co.id](https://api.co.id) for providing the Indonesia Regional and Shipping Cost APIs
