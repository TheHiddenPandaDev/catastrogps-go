package catastrogps

import (
	"context"
	"net/http"
	"net/url"
)

var PermitTypes = []string{
	"building_permit", "prior_declaration", "development_permit", "demolition_permit",
}

var PermitStatuses = []string{"authorised", "started", "completed", "cancelled"}

var PermitWorks = []string{
	"new_build", "extension", "conversion", "existing_building", "reduction", "land_development", "demolition",
}

var PermitUses = []string{
	"housing", "offices", "retail", "hotel", "industry", "warehouse", "agriculture", "public_service",
}

var PermitFeatures = []string{"pool", "garage", "veranda", "garden_shed", "solar", "other"}

type PermitFilters struct {
	Radius          int
	Types           []string
	Statuses        []string
	Works           []string
	Uses            []string
	Features        []string
	From            string
	To              string
	RegisteredSince string
	MinDwellings    int
	MinNewArea      float64
	CompaniesOnly   bool
	Sort            string
	Cursor          string
	Limit           int
}

type PermitFloorArea struct {
	Use string  `json:"use"`
	M2  float64 `json:"m2"`
}

type PermitCompany struct {
	Name     string `json:"name"`
	SIREN    string `json:"siren"`
	Activity string `json:"activity,omitempty"`
}

type BuildingPermit struct {
	ID                  string            `json:"id"`
	Type                string            `json:"type"`
	Status              string            `json:"status"`
	Work                string            `json:"work,omitempty"`
	Use                 string            `json:"use,omitempty"`
	FiledOn             string            `json:"filedOn,omitempty"`
	AuthorisedOn        string            `json:"authorisedOn,omitempty"`
	StartedOn           string            `json:"startedOn,omitempty"`
	CompletedOn         string            `json:"completedOn,omitempty"`
	RegisteredIn        string            `json:"registeredIn,omitempty"`
	UpdatedIn           string            `json:"updatedIn,omitempty"`
	Dwellings           int               `json:"dwellings,omitempty"`
	Houses              int               `json:"houses,omitempty"`
	Flats               int               `json:"flats,omitempty"`
	DemolishedDwellings int               `json:"demolishedDwellings,omitempty"`
	Residence           string            `json:"residence,omitempty"`
	NewArea             float64           `json:"newArea,omitempty"`
	ConvertedArea       float64           `json:"convertedArea,omitempty"`
	DemolishedArea      float64           `json:"demolishedArea,omitempty"`
	FloorAreas          []PermitFloorArea `json:"floorAreas,omitempty"`
	Storeys             int               `json:"storeys,omitempty"`
	HotelRooms          int               `json:"hotelRooms,omitempty"`
	LandArea            float64           `json:"landArea,omitempty"`
	Zone                string            `json:"zone,omitempty"`
	Features            []string          `json:"features,omitempty"`
	Company             *PermitCompany    `json:"company,omitempty"`
	Parcels             int               `json:"parcels"`
	References          []string          `json:"references"`
	Address             string            `json:"address,omitempty"`
	PostalCode          string            `json:"postalCode,omitempty"`
	MunicipalityCode    string            `json:"municipalityCode,omitempty"`
	Municipality        string            `json:"municipality,omitempty"`
	Position            string            `json:"position"`
	Latitude            float64           `json:"latitude"`
	Longitude           float64           `json:"longitude"`
	Distance            *int              `json:"distance,omitempty"`
}

type PermitsOnParcel struct {
	Matches int              `json:"matches"`
	Permits []BuildingPermit `json:"permits"`
}

type PermitTally struct {
	Name      string  `json:"name"`
	Permits   int     `json:"permits"`
	Dwellings int     `json:"dwellings"`
	NewArea   float64 `json:"newArea"`
}

type PermitSummary struct {
	Dwellings int           `json:"dwellings"`
	NewArea   float64       `json:"newArea"`
	Types     []PermitTally `json:"types"`
	Statuses  []PermitTally `json:"statuses"`
	Uses      []PermitTally `json:"uses"`
	Years     []PermitTally `json:"years"`
}

type PermitCoverage struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Published string `json:"published"`
}

type BuildingPermits struct {
	Reference   string           `json:"reference,omitempty"`
	Country     string           `json:"country"`
	Latitude    float64          `json:"latitude"`
	Longitude   float64          `json:"longitude"`
	Radius      int              `json:"radius"`
	OnParcel    *PermitsOnParcel `json:"onParcel,omitempty"`
	Matches     int              `json:"matches"`
	Nearby      []BuildingPermit `json:"nearby"`
	NextCursor  string           `json:"nextCursor,omitempty"`
	Summary     PermitSummary    `json:"summary"`
	Coverage    PermitCoverage   `json:"coverage"`
	Notice      string           `json:"notice"`
	Sources     []LicensedSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

func (f PermitFilters) addTo(q url.Values) {
	setInt(q, "radius", f.Radius)
	setList(q, "type", f.Types)
	setList(q, "status", f.Statuses)
	setList(q, "work", f.Works)
	setList(q, "use", f.Uses)
	setList(q, "feature", f.Features)
	setIf(q, "from", f.From)
	setIf(q, "to", f.To)
	setIf(q, "registeredSince", f.RegisteredSince)
	setInt(q, "minDwellings", f.MinDwellings)
	setFloat(q, "minNewArea", f.MinNewArea)
	setTrue(q, "companiesOnly", f.CompaniesOnly)
	setIf(q, "sort", f.Sort)
	setPage(q, f.Cursor, f.Limit)
}

func nextPermits(page *BuildingPermits) string {
	return page.NextCursor
}

func (c *Client) ParcelBuildingPermits(
	ctx context.Context, reference, country string, filters PermitFilters,
) (*BuildingPermits, error) {
	q := countryQuery(country)
	filters.addTo(q)
	return callParcel[BuildingPermits](ctx, c, reference, "/building-permits", q)
}

func (c *Client) ParcelBuildingPermitPages(reference, country string, filters PermitFilters) *Pager[BuildingPermits] {
	return newPager(filters.Cursor, func(ctx context.Context, cursor string) (*BuildingPermits, error) {
		filters.Cursor = cursor
		return c.ParcelBuildingPermits(ctx, reference, country, filters)
	}, nextPermits)
}

func (c *Client) SearchBuildingPermits(
	ctx context.Context, at Point, filters PermitFilters,
) (*BuildingPermits, error) {
	q, err := at.query()
	if err != nil {
		return nil, err
	}
	filters.addTo(q)
	return call[BuildingPermits](ctx, c, http.MethodGet, "/v1/search/building-permits", q, nil)
}

func (c *Client) SearchBuildingPermitPages(at Point, filters PermitFilters) *Pager[BuildingPermits] {
	return newPager(filters.Cursor, func(ctx context.Context, cursor string) (*BuildingPermits, error) {
		filters.Cursor = cursor
		return c.SearchBuildingPermits(ctx, at, filters)
	}, nextPermits)
}
