package catastrogps

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
)

const searchAreaPath = "/v1/search/area"

var ParcelMainUses = []string{
	"residential", "industrial", "office", "retail", "hospitality", "sports", "entertainment", "cultural",
	"healthcare", "religious", "public", "storage", "agricultural", "agroIndustrial", "vacant", "other",
}

type ParcelFilters struct {
	Country          string
	Region           string
	Municipality     string
	MunicipalityCode string
	PostalCode       string
	Circle           *Circle
	MainUses         []string
	LandType         string
	Built            *bool
	Pool             *bool
	YearBuilt        Range
	RenovationYear   Range
	Floors           Range
	Dwellings        Range
	Units            Range
	ParcelArea       Range
	BuiltArea        Range
	ResidentialArea  Range
	IndustrialArea   Range
	OfficeArea       Range
	RetailArea       Range
	HospitalityArea  Range
	StorageArea      Range
	PoolArea         Range
	Crops            []string
	Irrigated        *bool
	CropAreaHa       Range
}

type ParcelSearch struct {
	ParcelFilters
	Sort   string
	Lang   string
	Cursor string
	Limit  int
}

type AreaSearch struct {
	Country  string
	Circle   *Circle
	BBox     *BBox
	Polygon  []LatLng
	Geometry string
	Cursor   string
	Limit    int
}

type FoundCrop struct {
	CropCode     string `json:"cropCode"`
	Crop         string `json:"crop,omitempty"`
	CropOriginal string `json:"cropOriginal,omitempty"`
	Area         int    `json:"area"`
	Matched      bool   `json:"matched,omitempty"`
}

type FoundParcel struct {
	Reference        string         `json:"reference"`
	Country          string         `json:"country"`
	Address          string         `json:"address,omitempty"`
	PostalCode       string         `json:"postalCode,omitempty"`
	Municipality     string         `json:"municipality,omitempty"`
	MunicipalityCode string         `json:"municipalityCode,omitempty"`
	Region           string         `json:"region,omitempty"`
	RuralPolygon     string         `json:"ruralPolygon,omitempty"`
	RuralParcel      string         `json:"ruralParcel,omitempty"`
	PlaceName        string         `json:"placeName,omitempty"`
	Latitude         *float64       `json:"latitude,omitempty"`
	Longitude        *float64       `json:"longitude,omitempty"`
	LandType         string         `json:"landType"`
	MainUse          string         `json:"mainUse,omitempty"`
	YearBuilt        *int           `json:"yearBuilt,omitempty"`
	RenovationYear   *int           `json:"renovationYear,omitempty"`
	Floors           *int           `json:"floors,omitempty"`
	Dwellings        int            `json:"dwellings"`
	Units            int            `json:"units"`
	ParcelArea       *int           `json:"parcelArea,omitempty"`
	BuiltArea        int            `json:"builtArea"`
	AreaByUse        map[string]int `json:"areaByUse,omitempty"`
	PoolArea         *int           `json:"poolArea,omitempty"`
	Crops            []FoundCrop    `json:"crops,omitempty"`
	MatchedCropArea  *int           `json:"matchedCropArea,omitempty"`
}

type ParcelSearchPage struct {
	Country     string        `json:"country"`
	Count       int           `json:"count"`
	Items       []FoundParcel `json:"items"`
	NextCursor  string        `json:"nextCursor,omitempty"`
	QuotaCut    bool          `json:"quotaCut,omitempty"`
	UnitsSpent  int           `json:"unitsSpent"`
	DataDate    string        `json:"dataDate,omitempty"`
	Attribution string        `json:"attribution"`
}

type ParcelSearchCount struct {
	Country        string `json:"country"`
	Municipalities int    `json:"municipalities"`
	Parcels        int    `json:"parcels"`
	Dwellings      int    `json:"dwellings"`
	BuiltArea      int    `json:"builtArea"`
	ParcelArea     *int   `json:"parcelArea,omitempty"`
	CropArea       *int   `json:"cropArea,omitempty"`
	UnitsForAll    int    `json:"unitsForAll"`
	DataDate       string `json:"dataDate,omitempty"`
	Attribution    string `json:"attribution"`
}

type SearchFilterCrop struct {
	Name           string   `json:"name"`
	UseClass       string   `json:"useClass"`
	IrrigatedCodes []string `json:"irrigatedCodes"`
	OtherCodes     []string `json:"otherCodes"`
}

type SearchFilters struct {
	Countries      []string           `json:"countries"`
	Parameters     []string           `json:"parameters"`
	MainUses       []string           `json:"mainUses"`
	Measures       []string           `json:"measures"`
	Sorts          []string           `json:"sorts"`
	Crops          []SearchFilterCrop `json:"crops"`
	UnitsPerParcel int                `json:"unitsPerParcel"`
	MinimumUnits   int                `json:"minimumUnits"`
	MaxLimit       int                `json:"maxLimit"`
}

type ParcelInArea struct {
	Reference    string          `json:"reference"`
	Country      string          `json:"country"`
	Label        string          `json:"label,omitempty"`
	Latitude     float64         `json:"latitude"`
	Longitude    float64         `json:"longitude"`
	MeasuredArea *float64        `json:"measuredArea,omitempty"`
	AreaInside   float64         `json:"areaInside"`
	ShareInside  *float64        `json:"shareInside,omitempty"`
	GeometryCut  bool            `json:"geometryCut,omitempty"`
	Geometry     json.RawMessage `json:"geometry,omitempty"`
}

type AreaSource struct {
	LicensedSource
	DataDate string `json:"dataDate,omitempty"`
}

type SearchedArea struct {
	Shape   string  `json:"shape"`
	Surface float64 `json:"surface"`
}

type ParcelsInArea struct {
	Country     string         `json:"country"`
	Area        SearchedArea   `json:"area"`
	Total       int            `json:"total"`
	Count       int            `json:"count"`
	NextCursor  string         `json:"nextCursor,omitempty"`
	QuotaCut    bool           `json:"quotaCut,omitempty"`
	UnitsSpent  int            `json:"unitsSpent"`
	Notice      string         `json:"notice"`
	Sources     []AreaSource   `json:"sources,omitempty"`
	Attribution string         `json:"attribution,omitempty"`
	Items       []ParcelInArea `json:"items"`
}

func (f ParcelFilters) query() (url.Values, error) {
	q := countryQuery(f.Country)
	setIf(q, "region", f.Region)
	setIf(q, "municipality", f.Municipality)
	setIf(q, "municipalityCode", f.MunicipalityCode)
	setIf(q, "postalCode", f.PostalCode)
	setList(q, "mainUse", f.MainUses)
	setIf(q, "landType", f.LandType)
	setBool(q, "built", f.Built)
	setBool(q, "pool", f.Pool)
	setRange(q, "YearBuilt", f.YearBuilt)
	setRange(q, "RenovationYear", f.RenovationYear)
	setRange(q, "Floors", f.Floors)
	setRange(q, "Dwellings", f.Dwellings)
	setRange(q, "Units", f.Units)
	setRange(q, "ParcelArea", f.ParcelArea)
	setRange(q, "BuiltArea", f.BuiltArea)
	setRange(q, "ResidentialArea", f.ResidentialArea)
	setRange(q, "IndustrialArea", f.IndustrialArea)
	setRange(q, "OfficeArea", f.OfficeArea)
	setRange(q, "RetailArea", f.RetailArea)
	setRange(q, "HospitalityArea", f.HospitalityArea)
	setRange(q, "StorageArea", f.StorageArea)
	setRange(q, "PoolArea", f.PoolArea)
	setList(q, "crop", f.Crops)
	setBool(q, "irrigated", f.Irrigated)
	setRange(q, "CropAreaHa", f.CropAreaHa)
	return q, setCircle(q, f.Circle)
}

func (s ParcelSearch) query() (url.Values, error) {
	q, err := s.ParcelFilters.query()
	if err != nil {
		return nil, err
	}
	lang, err := cropLanguage(s.Lang)
	if err != nil {
		return nil, err
	}
	setIf(q, "lang", lang)
	setIf(q, "sort", s.Sort)
	setPage(q, s.Cursor, s.Limit)
	return q, nil
}

func (s AreaSearch) query() (url.Values, error) {
	q, err := requiredCountryQuery(s.Country)
	if err != nil {
		return nil, err
	}
	if s.shapes() != 1 {
		return nil, errors.New("catastrogps: send one shape: Circle, BBox or Polygon")
	}
	setBBox(q, s.BBox)
	setPolygon(q, s.Polygon)
	setIf(q, "geometry", s.Geometry)
	setPage(q, s.Cursor, s.Limit)
	return q, setCircle(q, s.Circle)
}

func (s AreaSearch) shapes() int {
	count := 0
	for _, given := range []bool{s.Circle != nil, s.BBox != nil, len(s.Polygon) > 0} {
		if given {
			count++
		}
	}
	return count
}

func (c *Client) SearchParcels(ctx context.Context, search ParcelSearch) (*ParcelSearchPage, error) {
	q, err := search.query()
	if err != nil {
		return nil, err
	}
	return call[ParcelSearchPage](ctx, c, http.MethodGet, "/v1/search/parcels", q, nil)
}

func (c *Client) SearchParcelPages(search ParcelSearch) *Pager[ParcelSearchPage] {
	return newPager(search.Cursor, func(ctx context.Context, cursor string) (*ParcelSearchPage, error) {
		search.Cursor = cursor
		return c.SearchParcels(ctx, search)
	}, func(page *ParcelSearchPage) string { return page.NextCursor })
}

func (c *Client) CountParcels(ctx context.Context, filters ParcelFilters) (*ParcelSearchCount, error) {
	q, err := filters.query()
	if err != nil {
		return nil, err
	}
	return call[ParcelSearchCount](ctx, c, http.MethodGet, "/v1/search/parcels/count", q, nil)
}

func (c *Client) SearchFilters(ctx context.Context) (*SearchFilters, error) {
	return call[SearchFilters](ctx, c, http.MethodGet, "/v1/reference/search-filters", nil, nil)
}

func (c *Client) SearchArea(ctx context.Context, search AreaSearch) (*ParcelsInArea, error) {
	q, err := search.query()
	if err != nil {
		return nil, err
	}
	return call[ParcelsInArea](ctx, c, http.MethodGet, searchAreaPath, q, nil)
}

func (c *Client) SearchAreaPages(search AreaSearch) *Pager[ParcelsInArea] {
	return newPager(search.Cursor, func(ctx context.Context, cursor string) (*ParcelsInArea, error) {
		search.Cursor = cursor
		return c.SearchArea(ctx, search)
	}, func(page *ParcelsInArea) string { return page.NextCursor })
}

func (c *Client) SearchAreaGeoJSON(ctx context.Context, search AreaSearch) ([]byte, error) {
	q, err := search.query()
	if err != nil {
		return nil, err
	}
	return c.getFile(ctx, searchAreaPath, q, fileGeoJSON)
}
