package catastrogps

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

const companiesPath = "/v1/companies"

var CompanyTypes = []string{
	"department", "municipality", "partners", "private", "public_body", "region", "semi_public", "social_housing",
	"state",
}

type CompanySearch struct {
	Name       string
	SIREN      string
	Department string
	Country    string
	Cursor     string
	Limit      int
}

type CompanyParcelFilters struct {
	Department   string
	Municipality string
	Country      string
	Owned        bool
	Area         Range
	Cursor       string
	Limit        int
}

type CompanyParcelSearch struct {
	Municipality string
	Type         string
	LegalForm    string
	Country      string
	Owned        bool
	Area         Range
	Cursor       string
	Limit        int
}

type CompanyDepartment struct {
	Code    string `json:"code"`
	Parcels int    `json:"parcels"`
	Area    int    `json:"area"`
}

type LandCompany struct {
	ID           string              `json:"id"`
	SIREN        string              `json:"siren,omitempty"`
	Name         string              `json:"name"`
	LegalForm    string              `json:"legalForm"`
	Type         string              `json:"type"`
	Parcels      int                 `json:"parcels"`
	Area         int                 `json:"area"`
	OwnedParcels int                 `json:"ownedParcels"`
	OwnedArea    int                 `json:"ownedArea"`
	Departments  []CompanyDepartment `json:"departments,omitempty"`
}

type ParcelHolder struct {
	ID        string   `json:"id"`
	SIREN     string   `json:"siren,omitempty"`
	Name      string   `json:"name"`
	LegalForm string   `json:"legalForm"`
	Type      string   `json:"type"`
	Rights    []string `json:"rights"`
}

type CompanyParcel struct {
	Reference        string         `json:"reference"`
	MunicipalityCode string         `json:"municipalityCode"`
	Latitude         *float64       `json:"latitude,omitempty"`
	Longitude        *float64       `json:"longitude,omitempty"`
	Area             *int           `json:"area,omitempty"`
	Rights           []string       `json:"rights,omitempty"`
	Companies        []ParcelHolder `json:"companies,omitempty"`
}

type CompanyPage struct {
	Country     string           `json:"country"`
	DataDate    string           `json:"dataDate"`
	Items       []LandCompany    `json:"items"`
	Count       int              `json:"count"`
	NextCursor  string           `json:"nextCursor,omitempty"`
	Notice      string           `json:"notice"`
	Sources     []LicensedSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

type CompanyDetail struct {
	Country     string           `json:"country"`
	DataDate    string           `json:"dataDate"`
	Company     LandCompany      `json:"company"`
	Notice      string           `json:"notice"`
	Sources     []LicensedSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

type CompanyParcelPage struct {
	Country     string           `json:"country"`
	DataDate    string           `json:"dataDate"`
	Company     *LandCompany     `json:"company,omitempty"`
	Items       []CompanyParcel  `json:"items"`
	Count       int              `json:"count"`
	UnitsSpent  int              `json:"unitsSpent"`
	QuotaCut    bool             `json:"quotaCut,omitempty"`
	NextCursor  string           `json:"nextCursor,omitempty"`
	Notice      string           `json:"notice"`
	Sources     []LicensedSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

type ParcelCompanies struct {
	Country     string           `json:"country"`
	DataDate    string           `json:"dataDate"`
	Reference   string           `json:"reference"`
	Companies   []ParcelHolder   `json:"companies"`
	Notice      string           `json:"notice"`
	Sources     []LicensedSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

func (s CompanySearch) query() (url.Values, error) {
	q := countryQuery(s.Country)
	setIf(q, "name", s.Name)
	setIf(q, "siren", s.SIREN)
	if q.Get("name") == "" && q.Get("siren") == "" {
		return nil, errors.New("catastrogps: Name or SIREN is required")
	}
	setIf(q, "department", s.Department)
	setPage(q, s.Cursor, s.Limit)
	return q, nil
}

func (f CompanyParcelFilters) query() url.Values {
	q := countryQuery(f.Country)
	setIf(q, "department", f.Department)
	setIf(q, "municipality", f.Municipality)
	setTrue(q, "owned", f.Owned)
	setRange(q, "Area", f.Area)
	setPage(q, f.Cursor, f.Limit)
	return q
}

func (s CompanyParcelSearch) query() url.Values {
	q := countryQuery(s.Country)
	setIf(q, "municipality", s.Municipality)
	setIf(q, "type", s.Type)
	setIf(q, "legalForm", s.LegalForm)
	setTrue(q, "owned", s.Owned)
	setRange(q, "Area", s.Area)
	setPage(q, s.Cursor, s.Limit)
	return q
}

func nextCompanyParcels(page *CompanyParcelPage) string {
	return page.NextCursor
}

func (c *Client) ParcelCompanies(ctx context.Context, reference, country string) (*ParcelCompanies, error) {
	return getParcelData[ParcelCompanies](ctx, c, reference, "/companies", country)
}

func (c *Client) SearchCompanies(ctx context.Context, search CompanySearch) (*CompanyPage, error) {
	q, err := search.query()
	if err != nil {
		return nil, err
	}
	return call[CompanyPage](ctx, c, http.MethodGet, companiesPath, q, nil)
}

func (c *Client) SearchCompanyPages(search CompanySearch) *Pager[CompanyPage] {
	return newPager(search.Cursor, func(ctx context.Context, cursor string) (*CompanyPage, error) {
		search.Cursor = cursor
		return c.SearchCompanies(ctx, search)
	}, func(page *CompanyPage) string { return page.NextCursor })
}

func (c *Client) GetCompany(ctx context.Context, id string) (*CompanyDetail, error) {
	return callID[CompanyDetail](ctx, c, http.MethodGet, companiesPath, id, "company", "", nil, nil)
}

func (c *Client) CompanyParcels(ctx context.Context, id string, filters CompanyParcelFilters) (*CompanyParcelPage,
	error) {
	return callID[CompanyParcelPage](ctx, c, http.MethodGet, companiesPath, id, "company", "/parcels",
		filters.query(), nil)
}

func (c *Client) CompanyParcelPages(id string, filters CompanyParcelFilters) *Pager[CompanyParcelPage] {
	return newPager(filters.Cursor, func(ctx context.Context, cursor string) (*CompanyParcelPage, error) {
		filters.Cursor = cursor
		return c.CompanyParcels(ctx, id, filters)
	}, nextCompanyParcels)
}

func (c *Client) SearchCompanyParcels(ctx context.Context, search CompanyParcelSearch) (*CompanyParcelPage, error) {
	return call[CompanyParcelPage](ctx, c, http.MethodGet, "/v1/search/company-parcels", search.query(), nil)
}

func (c *Client) SearchCompanyParcelPages(search CompanyParcelSearch) *Pager[CompanyParcelPage] {
	return newPager(search.Cursor, func(ctx context.Context, cursor string) (*CompanyParcelPage, error) {
		search.Cursor = cursor
		return c.SearchCompanyParcels(ctx, search)
	}, nextCompanyParcels)
}
