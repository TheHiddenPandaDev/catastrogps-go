package catastrogps

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

var errEmptyReference = errors.New("catastrogps: reference must not be empty")

func parcelPath(reference, suffix string) (string, error) {
	cleaned := strings.TrimSpace(reference)
	if cleaned == "" {
		return "", errEmptyReference
	}
	return "/v1/parcels/" + url.PathEscape(cleaned) + suffix, nil
}

func countryQuery(country string) url.Values {
	q := url.Values{}
	if c := strings.ToUpper(strings.TrimSpace(country)); c != "" {
		q.Set("country", c)
	}
	return q
}

func formatFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func (c *Client) GetParcel(ctx context.Context, reference, country string) (*Parcel, error) {
	return c.GetParcelWith(ctx, reference, ParcelOptions{Country: country})
}

func (c *Client) GetParcelWith(ctx context.Context, reference string, opts ParcelOptions) (*Parcel, error) {
	return getParcelWith[Parcel](ctx, c, reference, "", opts)
}

func (c *Client) Subparcels(ctx context.Context, reference string, opts ParcelOptions) (*ParcelSubparcels, error) {
	return getParcelWith[ParcelSubparcels](ctx, c, reference, "/subparcels", opts)
}

func (c *Client) Neighbors(ctx context.Context, reference, country string) (*Neighbors, error) {
	return getParcelData[Neighbors](ctx, c, reference, "/neighbors", country)
}

func (c *Client) SIGPAC(ctx context.Context, reference string, opts ParcelOptions) (*ParcelSIGPAC, error) {
	return getParcelWith[ParcelSIGPAC](ctx, c, reference, "/sigpac", opts)
}

func (c *Client) SIGPACGeoJSON(ctx context.Context, reference string, opts ParcelOptions) ([]byte, error) {
	path, q, err := parcelLangRequest(reference, "/sigpac", opts)
	if err != nil {
		return nil, err
	}
	return c.getFile(ctx, path, q, fileGeoJSON)
}

func parcelLangRequest(reference, suffix string, opts ParcelOptions) (string, url.Values, error) {
	path, err := parcelPath(reference, suffix)
	if err != nil {
		return "", nil, err
	}
	lang, err := cropLanguage(opts.Lang)
	if err != nil {
		return "", nil, err
	}
	q := countryQuery(opts.Country)
	setIf(q, "lang", lang)
	return path, q, nil
}

func getParcelWith[T any](ctx context.Context, c *Client, reference, suffix string, opts ParcelOptions) (*T, error) {
	path, q, err := parcelLangRequest(reference, suffix, opts)
	if err != nil {
		return nil, err
	}
	var out T
	if err := c.getJSON(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func cropLanguage(lang string) (string, error) {
	cleaned := strings.ToLower(strings.TrimSpace(lang))
	if cleaned == "" {
		return "", nil
	}
	for _, supported := range CropLanguages {
		if cleaned == supported {
			return cleaned, nil
		}
	}
	return "", fmt.Errorf("catastrogps: lang must be one of %s, got %q", strings.Join(CropLanguages, ", "), lang)
}

func (c *Client) ParcelAt(ctx context.Context, lat, lng float64, country string) (*PointMatch, error) {
	q := countryQuery(country)
	if err := setPoint(q, lat, lng); err != nil {
		return nil, err
	}
	var out PointMatch
	if err := c.getJSON(ctx, "/v1/search/coordinates", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func validCoordinate(v, limit float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && math.Abs(v) <= limit
}

func (c *Client) FindByAddress(ctx context.Context, address string) (*AddressMatch, error) {
	if strings.TrimSpace(address) == "" {
		return nil, errors.New("catastrogps: address must not be empty")
	}
	var out AddressMatch
	if err := c.postJSON(ctx, "/v1/search/address/parse", map[string]string{"address": strings.TrimSpace(address)}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SearchAddressCandidates(ctx context.Context, query AddressQuery) (*AddressCandidates, error) {
	q := countryQuery(query.Country)
	setIf(q, "q", query.Q)
	setIf(q, "street", query.Street)
	setIf(q, "municipality", query.Municipality)
	setIf(q, "postcode", query.Postcode)
	if q.Get("q") == "" && q.Get("street") == "" {
		return nil, errors.New("catastrogps: Q or Street is required")
	}
	if query.Number > 0 {
		q.Set("number", strconv.Itoa(query.Number))
	}
	if query.Limit > 0 {
		q.Set("limit", strconv.Itoa(query.Limit))
	}
	resp, err := c.do(ctx, request{method: http.MethodGet, path: "/v1/search/address/candidates", query: q, ifNoneMatch: query.IfNoneMatch})
	if err != nil {
		return nil, err
	}
	out := &AddressCandidates{ETag: resp.etag, NotModified: resp.notModified, Quota: resp.quota}
	if resp.notModified {
		return out, nil
	}
	if err := decodeData(resp.body, out); err != nil {
		return nil, err
	}
	return out, nil
}

func setIf(q url.Values, key, value string) {
	if v := strings.TrimSpace(value); v != "" {
		q.Set(key, v)
	}
}

func (c *Client) Geometry(ctx context.Context, reference, country string) (*Geometry, error) {
	path, err := parcelPath(reference, "/polygon")
	if err != nil {
		return nil, err
	}
	var out Geometry
	if err := c.getJSON(ctx, path, countryQuery(country), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func getParcelData[T any](ctx context.Context, c *Client, reference, suffix, country string) (*T, error) {
	path, err := parcelPath(reference, suffix)
	if err != nil {
		return nil, err
	}
	var out T
	if err := c.getJSON(ctx, path, countryQuery(country), &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Solar(ctx context.Context, reference, country string) (*SolarEstimate, error) {
	return getParcelData[SolarEstimate](ctx, c, reference, "/solar", country)
}

func (c *Client) Agriculture(ctx context.Context, reference, country string) (map[string]any, error) {
	out, err := getParcelData[map[string]any](ctx, c, reference, "/agriculture", country)
	if err != nil {
		return nil, err
	}
	return *out, nil
}

func (c *Client) Market(ctx context.Context, reference, country string) (*Market, error) {
	return getParcelData[Market](ctx, c, reference, "/market", country)
}

func (c *Client) Score(ctx context.Context, reference, country string) (*Score, error) {
	return getParcelData[Score](ctx, c, reference, "/score", country)
}

func (c *Client) ValueHistory(ctx context.Context, reference, country string) (*ValueHistory, error) {
	return getParcelData[ValueHistory](ctx, c, reference, "/value-history", country)
}

func locatedQuery(opts LocatedOptions) (url.Values, error) {
	q := countryQuery(opts.Country)
	if (opts.Lat == nil) != (opts.Lng == nil) {
		return nil, errors.New("catastrogps: Lat and Lng go together")
	}
	if opts.Lat == nil {
		return q, nil
	}
	return q, setPoint(q, *opts.Lat, *opts.Lng)
}

func (c *Client) Terrain(ctx context.Context, reference string, opts LocatedOptions) (*Terrain, error) {
	path, err := parcelPath(reference, "/terrain")
	if err != nil {
		return nil, err
	}
	q, err := locatedQuery(opts)
	if err != nil {
		return nil, err
	}
	var out Terrain
	if err := c.getJSON(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GroundMotion(ctx context.Context, reference string, opts LocatedOptions) (*GroundMotion, error) {
	path, err := parcelPath(reference, "/ground-motion")
	if err != nil {
		return nil, err
	}
	q, err := locatedQuery(opts)
	if err != nil {
		return nil, err
	}
	var out GroundMotion
	if err := c.getJSON(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

const (
	minCompare = 2
	maxCompare = 3
)

type compareParcel struct {
	Reference string `json:"reference"`
	Country   string `json:"country"`
}

func (c *Client) Compare(ctx context.Context, items []CompareItem) (*Comparison, error) {
	if len(items) < minCompare || len(items) > maxCompare {
		return nil, fmt.Errorf("catastrogps: compare takes %d or %d parcels", minCompare, maxCompare)
	}
	parcels := make([]compareParcel, 0, len(items))
	for _, item := range items {
		ref := strings.TrimSpace(item.Reference)
		if ref == "" {
			return nil, errEmptyReference
		}
		parcels = append(parcels, compareParcel{Reference: ref, Country: strings.ToUpper(strings.TrimSpace(item.Country))})
	}
	var out Comparison
	if err := c.postJSON(ctx, "/v1/parcels/compare", map[string]any{"parcels": parcels}, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) Export(ctx context.Context, reference string, format ExportFormat, country string) ([]byte, error) {
	switch format {
	case ExportKML, ExportGPX:
	default:
		return nil, fmt.Errorf("catastrogps: format must be kml or gpx, got %q", format)
	}
	ref := strings.TrimSpace(reference)
	if ref == "" {
		return nil, errEmptyReference
	}
	q := countryQuery(country)
	q.Set("reference", ref)
	resp, err := c.do(ctx, request{method: http.MethodGet, path: "/v1/export/" + string(format), query: q, raw: true})
	if err != nil {
		return nil, err
	}
	return resp.body, nil
}

func (c *Client) Resolve(ctx context.Context, text, hint string) (*ResolveResult, error) {
	if strings.TrimSpace(text) == "" {
		return nil, errors.New("catastrogps: text must not be empty")
	}
	q := url.Values{}
	q.Set("q", text)
	setIf(q, "hint", strings.ToUpper(hint))
	var out ResolveResult
	if err := c.getJSON(ctx, "/v1/resolve", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
