package goapicoid

import (
	"context"
	"strconv"
)

// expeditionResponse is the internal wrapper for expedition API responses.
type expeditionResponse[T any] struct {
	Status    string  `json:"status"`
	Timestamp string  `json:"timestamp"`
	Result    T       `json:"result"`
	Paging    *Paging `json:"paging,omitempty"`
}

// GetShippingCost returns shipping cost options for the given origin, destination, and weight.
// originVillageCode and destinationVillageCode are 10-digit village codes.
// weight is in kilograms.
func (c *Client) GetShippingCost(ctx context.Context, originVillageCode, destinationVillageCode string, weight float64) ([]ShippingCost, error) {
	params := map[string]string{
		"origin_village_code":      originVillageCode,
		"destination_village_code": destinationVillageCode,
		"weight":                   strconv.FormatFloat(weight, 'f', -1, 64),
	}

	u := c.buildQueryURL(c.buildURL(c.expeditionBaseURL, "shipping-cost"), params)

	req, err := c.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}

	var resp expeditionResponse[[]ShippingCost]
	if err := c.ContextDo(ctx, req, &resp); err != nil {
		return nil, err
	}

	// Filter out couriers with price 0 (unavailable)
	result := make([]ShippingCost, 0, len(resp.Result))
	for _, sc := range resp.Result {
		if sc.Price > 0 {
			result = append(result, sc)
		}
	}

	return result, nil
}

// GetShippingCostDetail returns shipping cost options with full details including unavailable couriers.
func (c *Client) GetShippingCostDetail(ctx context.Context, originVillageCode, destinationVillageCode string, weight float64) ([]ShippingCost, error) {
	params := map[string]string{
		"origin_village_code":      originVillageCode,
		"destination_village_code": destinationVillageCode,
		"weight":                   strconv.FormatFloat(weight, 'f', -1, 64),
	}

	u := c.buildQueryURL(c.buildURL(c.expeditionBaseURL, "shipping-cost"), params)

	req, err := c.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}

	var resp expeditionResponse[[]ShippingCost]
	if err := c.ContextDo(ctx, req, &resp); err != nil {
		return nil, err
	}

	return resp.Result, nil
}
