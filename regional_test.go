package goapicoid

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListProvinces(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/provinces" {
			t.Errorf("expected path /provinces, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[[]Province]{
			IsSuccess: true,
			Data:      []Province{{Code: "11", Name: "Aceh"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	provinces, err := client.ListProvinces(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(provinces) != 1 || provinces[0].Name != "Aceh" {
		t.Errorf("expected [Aceh], got %v", provinces)
	}
}

func TestGetProvince(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/provinces/11" {
			t.Errorf("expected path /provinces/11, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[Province]{
			IsSuccess: true,
			Data:      Province{Code: "11", Name: "Aceh"},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	province, err := client.GetProvince(context.Background(), "11")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if province.Name != "Aceh" {
		t.Errorf("expected Aceh, got %s", province.Name)
	}
}

func TestListRegenciesByProvince(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/provinces/11/regencies" {
			t.Errorf("expected path /provinces/11/regencies, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[[]Regency]{
			IsSuccess: true,
			Data:      []Regency{{Code: "1101", Name: "Kab. Aceh Selatan", ProvinceCode: "11"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	regencies, err := client.ListRegenciesByProvince(context.Background(), "11")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(regencies) != 1 || regencies[0].Name != "Kab. Aceh Selatan" {
		t.Errorf("expected [Kab. Aceh Selatan], got %v", regencies)
	}
}

func TestListRegencies(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/regencies" {
			t.Errorf("expected path /regencies, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[[]Regency]{
			IsSuccess: true,
			Data:      []Regency{{Code: "1101", Name: "Kab. Aceh Selatan"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	regencies, err := client.ListRegencies(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(regencies) != 1 {
		t.Errorf("expected 1 regency, got %d", len(regencies))
	}
}

func TestGetRegency(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/regencies/1101" {
			t.Errorf("expected path /regencies/1101, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[Regency]{
			IsSuccess: true,
			Data:      Regency{Code: "1101", Name: "Kab. Aceh Selatan"},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	regency, err := client.GetRegency(context.Background(), "1101")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if regency.Name != "Kab. Aceh Selatan" {
		t.Errorf("expected Kab. Aceh Selatan, got %s", regency.Name)
	}
}

func TestListDistrictsByRegency(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/regencies/1101/districts" {
			t.Errorf("expected path /regencies/1101/districts, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[[]District]{
			IsSuccess: true,
			Data:      []District{{Code: "110101", Name: "Kec. Bakongan", RegencyCode: "1101"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	districts, err := client.ListDistrictsByRegency(context.Background(), "1101")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(districts) != 1 || districts[0].Name != "Kec. Bakongan" {
		t.Errorf("expected [Kec. Bakongan], got %v", districts)
	}
}

func TestListDistricts(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/districts" {
			t.Errorf("expected path /districts, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[[]District]{
			IsSuccess: true,
			Data:      []District{{Code: "110101", Name: "Kec. Bakongan"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	districts, err := client.ListDistricts(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(districts) != 1 {
		t.Errorf("expected 1 district, got %d", len(districts))
	}
}

func TestGetDistrict(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/districts/110101" {
			t.Errorf("expected path /districts/110101, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[District]{
			IsSuccess: true,
			Data:      District{Code: "110101", Name: "Kec. Bakongan"},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	district, err := client.GetDistrict(context.Background(), "110101")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if district.Name != "Kec. Bakongan" {
		t.Errorf("expected Kec. Bakongan, got %s", district.Name)
	}
}

func TestListVillagesByDistrict(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/districts/110101/villages" {
			t.Errorf("expected path /districts/110101/villages, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[[]Village]{
			IsSuccess: true,
			Data:      []Village{{Code: "1101011001", Name: "Desa Bakongan", DistrictCode: "110101"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	villages, err := client.ListVillagesByDistrict(context.Background(), "110101")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(villages) != 1 || villages[0].Name != "Desa Bakongan" {
		t.Errorf("expected [Desa Bakongan], got %v", villages)
	}
}

func TestListVillages(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/villages" {
			t.Errorf("expected path /villages, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[[]Village]{
			IsSuccess: true,
			Data:      []Village{{Code: "1101011001", Name: "Desa Bakongan"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	villages, err := client.ListVillages(context.Background())

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(villages) != 1 {
		t.Errorf("expected 1 village, got %d", len(villages))
	}
}

func TestGetVillage(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/villages/1101011001" {
			t.Errorf("expected path /villages/1101011001, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[Village]{
			IsSuccess: true,
			Data:      Village{Code: "1101011001", Name: "Desa Bakongan"},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	village, err := client.GetVillage(context.Background(), "1101011001")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if village.Name != "Desa Bakongan" {
		t.Errorf("expected Desa Bakongan, got %s", village.Name)
	}
}

func TestGetPostalCode(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/postal-codes/23111" {
			t.Errorf("expected path /postal-codes/23111, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(apiResponse[PostalCode]{
			IsSuccess: true,
			Data:      PostalCode{PostalCode: "23111", Village: "Desa Bakongan"},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	postalCode, err := client.GetPostalCode(context.Background(), "23111")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if postalCode.Village != "Desa Bakongan" {
		t.Errorf("expected Desa Bakongan, got %s", postalCode.Village)
	}
}

func TestSearch(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/search" {
			t.Errorf("expected path /search, got %s", r.URL.Path)
		}
		query := r.URL.Query().Get("q")
		if query != "Jakarta" {
			t.Errorf("expected query 'Jakarta', got %q", query)
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(searchResponse[[]SearchResult]{
			Status: "success",
			Result: []SearchResult{{Province: "DKI Jakarta", City: "Jakarta Selatan"}},
		})
	}))
	defer ts.Close()

	client := NewClient("test-key", WithRegionalBaseURL(ts.URL))
	results, err := client.Search(context.Background(), "Jakarta")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(results) != 1 || results[0].City != "Jakarta Selatan" {
		t.Errorf("expected [Jakarta Selatan], got %v", results)
	}
}
