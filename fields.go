package catastrogps

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
)

const searchFieldsPath = "/v1/search/fields"

type FieldSearch struct {
	Country    string
	Circle     *Circle
	BBox       *BBox
	Crops      []string
	CropCodes  []string
	AreaHa     Range
	Irrigated  *bool
	Organic    *bool
	Sort       string
	Geometry   string
	Lang       string
	Cursor     string
	Limit      int
	TotalsOnly bool
}

type FieldCrop struct {
	Group        string `json:"group"`
	Name         string `json:"name"`
	Code         string `json:"code"`
	OfficialName string `json:"officialName,omitempty"`
}

type CropField struct {
	ID        string          `json:"id"`
	Crop      FieldCrop       `json:"crop"`
	Year      int             `json:"year"`
	AreaHa    float64         `json:"areaHa"`
	Latitude  float64         `json:"latitude"`
	Longitude float64         `json:"longitude"`
	Distance  *int            `json:"distance,omitempty"`
	Irrigated *bool           `json:"irrigated,omitempty"`
	Organic   *bool           `json:"organic,omitempty"`
	SIGPAC    string          `json:"sigpac,omitempty"`
	Geometry  json.RawMessage `json:"geometry,omitempty"`
}

type CropTotal struct {
	Group  string  `json:"group"`
	Name   string  `json:"name"`
	Fields int     `json:"fields"`
	AreaHa float64 `json:"areaHa"`
}

type CropFieldSource struct {
	LicensedSource
	Territory string `json:"territory"`
	Year      int    `json:"year"`
}

type CropFieldPage struct {
	Country     string            `json:"country"`
	Latitude    *float64          `json:"latitude,omitempty"`
	Longitude   *float64          `json:"longitude,omitempty"`
	Radius      *int              `json:"radius,omitempty"`
	BBox        []float64         `json:"bbox,omitempty"`
	Matches     int               `json:"matches"`
	TotalAreaHa float64           `json:"totalAreaHa"`
	Crops       []CropTotal       `json:"crops"`
	Fields      []CropField       `json:"fields"`
	Count       int               `json:"count"`
	UnitsSpent  int               `json:"unitsSpent"`
	QuotaCut    bool              `json:"quotaCut,omitempty"`
	NextCursor  string            `json:"nextCursor,omitempty"`
	LandUseOnly bool              `json:"landUseOnly,omitempty"`
	Notice      string            `json:"notice"`
	Sources     []CropFieldSource `json:"sources"`
	Attribution string            `json:"attribution"`
}

type FieldCropCoverage struct {
	LicensedSource
	Country     string `json:"country"`
	Territory   string `json:"territory"`
	Organic     bool   `json:"organic"`
	Irrigated   bool   `json:"irrigated"`
	LandUseOnly bool   `json:"landUseOnly"`
}

type FieldCropName struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

type FieldCropClass struct {
	Name  string          `json:"name"`
	Label string          `json:"label"`
	Crops []FieldCropName `json:"crops"`
}

type FieldCrops struct {
	Language  string              `json:"language"`
	Languages []string            `json:"languages"`
	Classes   []FieldCropClass    `json:"classes"`
	Coverage  []FieldCropCoverage `json:"coverage"`
}

func (s FieldSearch) query() (url.Values, error) {
	q, err := requiredCountryQuery(s.Country)
	if err != nil {
		return nil, err
	}
	lang, err := cropLanguage(s.Lang)
	if err != nil {
		return nil, err
	}
	setIf(q, "lang", lang)
	setBBox(q, s.BBox)
	setList(q, "crop", s.Crops)
	setList(q, "cropCode", s.CropCodes)
	setRange(q, "AreaHa", s.AreaHa)
	setBool(q, "irrigated", s.Irrigated)
	setBool(q, "organic", s.Organic)
	setIf(q, "sort", s.Sort)
	setIf(q, "geometry", s.Geometry)
	setPage(q, s.Cursor, s.Limit)
	if s.TotalsOnly {
		q.Set("limit", "0")
	}
	return q, setCircle(q, s.Circle)
}

func (c *Client) SearchFields(ctx context.Context, search FieldSearch) (*CropFieldPage, error) {
	q, err := search.query()
	if err != nil {
		return nil, err
	}
	return call[CropFieldPage](ctx, c, http.MethodGet, searchFieldsPath, q, nil)
}

func (c *Client) SearchFieldPages(search FieldSearch) *Pager[CropFieldPage] {
	return newPager(search.Cursor, func(ctx context.Context, cursor string) (*CropFieldPage, error) {
		search.Cursor = cursor
		return c.SearchFields(ctx, search)
	}, func(page *CropFieldPage) string { return page.NextCursor })
}

func (c *Client) SearchFieldsGeoJSON(ctx context.Context, search FieldSearch) ([]byte, error) {
	q, err := search.query()
	if err != nil {
		return nil, err
	}
	return c.getFile(ctx, searchFieldsPath, q, fileGeoJSON)
}

func (c *Client) FieldCrops(ctx context.Context, lang string) (*FieldCrops, error) {
	cleaned, err := cropLanguage(lang)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	setIf(q, "lang", cleaned)
	return call[FieldCrops](ctx, c, http.MethodGet, "/v1/reference/field-crops", q, nil)
}
