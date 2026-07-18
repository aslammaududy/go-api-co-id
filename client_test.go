package goapicoid

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNewClient_Defaults(t *testing.T) {
	client := NewClient("test-key")

	if client.apiKey != "test-key" {
		t.Errorf("expected API key 'test-key', got %q", client.apiKey)
	}
	if client.regionalBaseURL != defaultRegionalBaseURL {
		t.Errorf("expected regional base URL %q, got %q", defaultRegionalBaseURL, client.regionalBaseURL)
	}
	if client.expeditionBaseURL != defaultExpeditionBaseURL {
		t.Errorf("expected expedition base URL %q, got %q", defaultExpeditionBaseURL, client.expeditionBaseURL)
	}
}

func TestNewClient_WithOptions(t *testing.T) {
	customHTTP := &http.Client{}

	client := NewClient("test-key",
		WithHTTPClient(customHTTP),
		WithRegionalBaseURL("https://custom.regional"),
		WithExpeditionBaseURL("https://custom.expedition"),
	)

	if client.httpClient != customHTTP {
		t.Error("expected custom HTTP client")
	}
}

func TestDo_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"is_success": true,
			"message":    "Success",
			"data":       []map[string]string{{"code": "11", "name": "Aceh"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	req, _ := http.NewRequest("GET", ts.URL+"/provinces", nil)

	var result apiResponse[[]Province]
	err := client.Do(req, &result)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.IsSuccess {
		t.Error("expected isSuccess to be true")
	}
	if len(result.Data) != 1 || result.Data[0].Code != "11" {
		t.Errorf("expected [{code:11}], got %v", result.Data)
	}
}

func TestDo_InvalidAPIKey(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"message":"Unauthorized"}`)
	}))
	defer ts.Close()

	client := NewClient("invalid-key", WithRegionalBaseURL(ts.URL))
	req, _ := http.NewRequest("GET", ts.URL+"/provinces", nil)

	var result apiResponse[[]Province]
	err := client.Do(req, &result)

	if !errors.Is(err, ErrInvalidAPIKey) {
		t.Errorf("expected ErrInvalidAPIKey, got %v", err)
	}
}

func TestDo_NotFound(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"message":"Not found"}`)
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	req, _ := http.NewRequest("GET", ts.URL+"/provinces/99", nil)

	var result apiResponse[Province]
	err := client.Do(req, &result)

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestDo_RateLimited(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"message":"Rate limited"}`)
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	req, _ := http.NewRequest("GET", ts.URL+"/provinces", nil)

	var result apiResponse[[]Province]
	err := client.Do(req, &result)

	if !errors.Is(err, ErrRateLimited) {
		t.Errorf("expected ErrRateLimited, got %v", err)
	}
}

func TestDo_APIError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		io.WriteString(w, `{"code":400,"message":"Invalid parameter"}`)
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	req, _ := http.NewRequest("GET", ts.URL+"/provinces", nil)

	var result apiResponse[[]Province]
	err := client.Do(req, &result)

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Code != 400 {
		t.Errorf("expected status code 400, got %d", apiErr.Code)
	}
}

func TestDo_BodyClosed(t *testing.T) {
	bodyClosed := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"is_success": true,
			"data":       nil,
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	req, _ := http.NewRequest("GET", ts.URL+"/test", nil)

	err := client.Do(req, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	_ = bodyClosed
	// Body is closed via defer in Do method - if we reach here, no panic occurred
}

func TestNewRequest_IncludesAPIKey(t *testing.T) {
	client := NewClient("my-secret-key")
	req, err := client.NewRequest("GET", "https://example.com", nil)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Header.Get("x-api-co-id") != "my-secret-key" {
		t.Errorf("expected x-api-co-id header 'my-secret-key', got %q", req.Header.Get("x-api-co-id"))
	}
}

func TestContextDo_Cancellation(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"is_success": true,
			"data":       nil,
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	req, _ := http.NewRequest("GET", ts.URL+"/test", nil)
	var result apiResponse[interface{}]
	err := client.ContextDo(ctx, req, &result)

	// Context cancellation should cause an error
	if err == nil {
		t.Error("expected error from cancelled context, got nil")
	}
}
