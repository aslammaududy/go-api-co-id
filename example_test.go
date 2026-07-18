package goapicoid_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"

	goapicoid "github.com/aslammaududy/go-api-co-id"
)

func ExampleNewClient() {
	client := goapicoid.NewClient("your-api-key")
	fmt.Println(client != nil)
	// Output: true
}

func ExampleNewClient_withOptions() {
	customHTTP := &http.Client{}
	client := goapicoid.NewClient("your-api-key",
		goapicoid.WithHTTPClient(customHTTP),
		goapicoid.WithRegionalBaseURL("https://custom.api.com"),
	)
	fmt.Println(client != nil)
	// Output: true
}

func ExampleClient_ListProvinces() {
	// Create a test server that mimics the api.co.id regional response
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"is_success": true,
			"data": []map[string]string{
				{"code": "11", "name": "Aceh"},
				{"code": "12", "name": "Sumatera Utara"},
			},
		})
	}))
	defer ts.Close()

	client := goapicoid.NewClient("test-key", goapicoid.WithRegionalBaseURL(ts.URL))
	provinces, err := client.ListProvinces(context.Background())
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	for _, p := range provinces {
		fmt.Printf("%s: %s\n", p.Code, p.Name)
	}
	// Output:
	// 11: Aceh
	// 12: Sumatera Utara
}

func ExampleClient_GetShippingCost() {
	// Create a test server that mimics the api.co.id expedition response
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"status": "success",
			"result": []map[string]interface{}{
				{"courier_code": "JNE", "courier_name": "JNE Express", "price": 12000, "estimation": "1-2 days"},
			},
		})
	}))
	defer ts.Close()

	client := goapicoid.NewClient("test-key", goapicoid.WithExpeditionBaseURL(ts.URL))
	costs, err := client.GetShippingCost(context.Background(), "3172051003", "3204282004", 1)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	for _, c := range costs {
		fmt.Printf("%s: Rp %.0f (%s)\n", c.CourierName, c.Price, c.Estimation)
	}
	// Output:
	// JNE Express: Rp 12000 (1-2 days)
}

func ExampleAPIError() {
	err := &goapicoid.APIError{Code: 402, Message: "Insufficient balance"}
	fmt.Println(err)
	// Output: api error 402: Insufficient balance
}

func ExampleErrInvalidAPIKey() {
	err := goapicoid.ErrInvalidAPIKey
	fmt.Println(err)
	// Output: invalid or missing API key
}
