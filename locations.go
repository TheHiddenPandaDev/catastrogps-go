package catastrogps

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

func (c *Client) Provinces(ctx context.Context) (*Provinces, error) {
	var out Provinces
	if err := c.getJSON(ctx, "/v1/locations/provinces", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Municipalities(ctx context.Context, region string) (*Municipalities, error) {
	if strings.TrimSpace(region) == "" {
		return nil, errors.New("catastrogps: region must not be empty")
	}
	q := url.Values{}
	setIf(q, "region", region)
	var out Municipalities
	if err := c.getJSON(ctx, "/v1/locations/municipalities", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Streets(ctx context.Context, region, municipality, name string) (*Streets, error) {
	if strings.TrimSpace(region) == "" || strings.TrimSpace(municipality) == "" {
		return nil, errors.New("catastrogps: region and municipality must not be empty")
	}
	q := url.Values{}
	setIf(q, "region", region)
	setIf(q, "municipality", municipality)
	setIf(q, "name", name)
	var out Streets
	if err := c.getJSON(ctx, "/v1/locations/streets", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CropCatalog(ctx context.Context, lang string) (*CropCatalog, error) {
	cleaned, err := cropLanguage(lang)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	setIf(q, "lang", cleaned)
	var out CropCatalog
	if err := c.getJSON(ctx, "/v1/reference/crops", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
