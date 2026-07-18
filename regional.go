package goapicoid

import (
	"context"
	"fmt"
)

// ListProvinces returns all Indonesian provinces.
func (c *Client) ListProvinces(ctx context.Context) ([]Province, error) {
	var resp apiResponse[[]Province]
	if err := c.get(ctx, c.regionalBaseURL, "provinces", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetProvince returns a single province by its code.
func (c *Client) GetProvince(ctx context.Context, code string) (*Province, error) {
	var resp apiResponse[Province]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("provinces/%s", code), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListRegenciesByProvince returns all regencies in a province.
func (c *Client) ListRegenciesByProvince(ctx context.Context, provinceCode string) ([]Regency, error) {
	var resp apiResponse[[]Regency]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("provinces/%s/regencies", provinceCode), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ListRegencies returns all regencies.
func (c *Client) ListRegencies(ctx context.Context) ([]Regency, error) {
	var resp apiResponse[[]Regency]
	if err := c.get(ctx, c.regionalBaseURL, "regencies", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetRegency returns a single regency by its code.
func (c *Client) GetRegency(ctx context.Context, code string) (*Regency, error) {
	var resp apiResponse[Regency]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("regencies/%s", code), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListDistrictsByRegency returns all districts in a regency.
func (c *Client) ListDistrictsByRegency(ctx context.Context, regencyCode string) ([]District, error) {
	var resp apiResponse[[]District]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("regencies/%s/districts", regencyCode), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ListDistricts returns all districts.
func (c *Client) ListDistricts(ctx context.Context) ([]District, error) {
	var resp apiResponse[[]District]
	if err := c.get(ctx, c.regionalBaseURL, "districts", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetDistrict returns a single district by its code.
func (c *Client) GetDistrict(ctx context.Context, code string) (*District, error) {
	var resp apiResponse[District]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("districts/%s", code), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// ListVillagesByDistrict returns all villages in a district.
func (c *Client) ListVillagesByDistrict(ctx context.Context, districtCode string) ([]Village, error) {
	var resp apiResponse[[]Village]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("districts/%s/villages", districtCode), nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// ListVillages returns all villages.
func (c *Client) ListVillages(ctx context.Context) ([]Village, error) {
	var resp apiResponse[[]Village]
	if err := c.get(ctx, c.regionalBaseURL, "villages", nil, &resp); err != nil {
		return nil, err
	}
	return resp.Data, nil
}

// GetVillage returns a single village by its code.
func (c *Client) GetVillage(ctx context.Context, code string) (*Village, error) {
	var resp apiResponse[Village]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("villages/%s", code), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// GetPostalCode returns postal code information.
func (c *Client) GetPostalCode(ctx context.Context, code string) (*PostalCode, error) {
	var resp apiResponse[PostalCode]
	if err := c.get(ctx, c.regionalBaseURL, fmt.Sprintf("postal-codes/%s", code), nil, &resp); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

// Search searches for locations by name.
func (c *Client) Search(ctx context.Context, query string) ([]SearchResult, error) {
	params := map[string]string{"q": query}
	var resp searchResponse[[]SearchResult]
	if err := c.get(ctx, c.regionalBaseURL, "search", params, &resp); err != nil {
		return nil, err
	}
	return resp.Result, nil
}

// get is a helper method for making GET requests to the API.
func (c *Client) get(ctx context.Context, baseURL, path string, params map[string]string, v interface{}) error {
	u := c.buildURL(baseURL, path)
	if len(params) > 0 {
		u = c.buildQueryURL(u, params)
	}

	req, err := c.NewRequest("GET", u, nil)
	if err != nil {
		return err
	}

	return c.ContextDo(ctx, req, v)
}
