package goapicoid

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetShippingCost_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/shipping-cost" {
			t.Errorf("expected path /shipping-cost, got %s", r.URL.Path)
		}
		origin := r.URL.Query().Get("origin_village_code")
		destination := r.URL.Query().Get("destination_village_code")
		weight := r.URL.Query().Get("weight")

		if origin != "3172051003" {
			t.Errorf("expected origin 3172051003, got %s", origin)
		}
		if destination != "3204282004" {
			t.Errorf("expected destination 3204282004, got %s", destination)
		}
		if weight != "1" {
			t.Errorf("expected weight 1, got %s", weight)
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expeditionResponse[[]ShippingCost]{
			Status: "success",
			Result: []ShippingCost{
				{CourierCode: "JNE", CourierName: "JNE Express", Price: 12000, Weight: 1, Estimation: "1-2 days"},
				{CourierCode: "SiCepat", CourierName: "SiCepat Express", Price: 11000, Weight: 1, Estimation: "2-3 days"},
			},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithExpeditionBaseURL(ts.URL))
	costs, err := client.GetShippingCost(context.Background(), "3172051003", "3204282004", 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(costs) != 2 {
		t.Fatalf("expected 2 shipping options, got %d", len(costs))
	}
	if costs[0].CourierCode != "JNE" || costs[0].Price != 12000 {
		t.Errorf("expected JNE at 12000, got %s at %v", costs[0].CourierCode, costs[0].Price)
	}
}

func TestGetShippingCost_FiltersUnavailable(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expeditionResponse[[]ShippingCost]{
			Status: "success",
			Result: []ShippingCost{
				{CourierCode: "JNE", CourierName: "JNE Express", Price: 12000, Weight: 1},
				{CourierCode: "paxel", CourierName: "Paxel", Price: 0, Weight: 1},
			},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithExpeditionBaseURL(ts.URL))
	costs, err := client.GetShippingCost(context.Background(), "3172051003", "3204282004", 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(costs) != 1 {
		t.Fatalf("expected 1 available shipping option, got %d", len(costs))
	}
}

func TestGetShippingCostDetail_IncludesUnavailable(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expeditionResponse[[]ShippingCost]{
			Status: "success",
			Result: []ShippingCost{
				{CourierCode: "JNE", CourierName: "JNE Express", Price: 12000, Weight: 1},
				{CourierCode: "paxel", CourierName: "Paxel", Price: 0, Weight: 1},
			},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithExpeditionBaseURL(ts.URL))
	costs, err := client.GetShippingCostDetail(context.Background(), "3172051003", "3204282004", 1)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(costs) != 2 {
		t.Fatalf("expected 2 shipping options (including unavailable), got %d", len(costs))
	}
}

func TestGetShippingCost_QueryParams(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(expeditionResponse[[]ShippingCost]{
			Status: "success",
			Result: []ShippingCost{},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithExpeditionBaseURL(ts.URL))
	_, err := client.GetShippingCost(context.Background(), "3172051003", "3204282004", 2.5)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetShippingCost_Error(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"is_success": false,
			"message":    "origin_village_code is required",
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithExpeditionBaseURL(ts.URL))
	_, err := client.GetShippingCost(context.Background(), "", "3204282004", 1)

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
