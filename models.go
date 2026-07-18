package goapicoid

// Province represents an Indonesian province.
type Province struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// Regency represents an Indonesian regency (kota/kabupaten).
type Regency struct {
	Code         string `json:"code"`
	ProvinceCode string `json:"province_code"`
	Name         string `json:"name"`
}

// District represents an Indonesian district (kecamatan).
type District struct {
	Code        string `json:"code"`
	RegencyCode string `json:"regency_code"`
	Name        string `json:"name"`
}

// Village represents an Indonesian village (kelurahan/desa).
type Village struct {
	Code         string   `json:"code"`
	DistrictCode string   `json:"district_code"`
	Name         string   `json:"name"`
	PostalCodes  []string `json:"postal_codes"`
}

// PostalCode represents an Indonesian postal code with its location.
type PostalCode struct {
	ID           string `json:"id"`
	PostalCode   string `json:"postal_code"`
	VillageCode  string `json:"village_code"`
	Village      string `json:"village"`
	DistrictCode string `json:"district_code"`
	District     string `json:"district"`
	RegencyCode  string `json:"regency_code"`
	Regency      string `json:"regency"`
	ProvinceCode string `json:"province_code"`
	Province     string `json:"province"`
}

// SearchResult represents a location search result.
type SearchResult struct {
	ProvinceCode string `json:"province_code"`
	Province     string `json:"province"`
	CityCode     string `json:"city_code"`
	City         string `json:"city"`
	DistrictCode string `json:"district_code"`
	District     string `json:"district"`
	VillageCode  string `json:"village_code"`
	Village      string `json:"village"`
	PostalCode   string `json:"postal_code"`
}

// ShippingCost represents a shipping cost option from a courier.
type ShippingCost struct {
	CourierCode string  `json:"courier_code"`
	CourierName string  `json:"courier_name"`
	Price       float64 `json:"price"`
	Weight      float64 `json:"weight"`
	Estimation  string  `json:"estimation"`
}

// apiResponse is the internal wrapper for API responses.
type apiResponse[T any] struct {
	IsSuccess bool    `json:"is_success"`
	Message   string  `json:"message"`
	Data      T       `json:"data"`
	Paging    *Paging `json:"paging,omitempty"`
}

// searchResponse is the internal wrapper for search API responses.
type searchResponse[T any] struct {
	Status    string  `json:"status"`
	Timestamp string  `json:"timestamp"`
	Result    T       `json:"result"`
	Paging    *Paging `json:"paging,omitempty"`
}

// Paging represents pagination information.
type Paging struct {
	Page      int `json:"page"`
	Size      int `json:"size"`
	TotalItem int `json:"total_item"`
	TotalPage int `json:"total_page"`
}
