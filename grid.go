package catastrogps

import (
	"context"
	"net/http"
	"net/url"
)

const substationsPath = "/v1/grid/substations"

var SubstationKinds = []string{"transmission", "distribution", "generation", "industrial", "traction", "converter"}

type GridOptions struct {
	Country         string
	Radius          float64
	MinFreeCapacity *float64
	Limit           int
}

type SubstationSearch struct {
	Country         string
	Region          string
	Circle          *Circle
	Direction       string
	MinFreeCapacity *float64
	MinVoltage      float64
	Kind            string
	IncludeReserved bool
	Sort            string
	Cursor          string
	Limit           int
}

type GridCapacity struct {
	Direction        string   `json:"direction"`
	Voltage          float64  `json:"voltage"`
	Free             float64  `json:"free"`
	Occupied         *float64 `json:"occupied,omitempty"`
	Pending          *float64 `json:"pending,omitempty"`
	Unit             string   `json:"unit"`
	Reserved         bool     `json:"reserved"`
	FaultLimited     bool     `json:"faultLimited"`
	TransmissionNode string   `json:"transmissionNode,omitempty"`
	DataDate         string   `json:"dataDate"`
}

type GridSubstation struct {
	ID           string         `json:"id"`
	Country      string         `json:"country"`
	Name         string         `json:"name,omitempty"`
	Operator     string         `json:"operator,omitempty"`
	Kind         string         `json:"kind,omitempty"`
	Region       string         `json:"region,omitempty"`
	Municipality string         `json:"municipality,omitempty"`
	Latitude     float64        `json:"latitude"`
	Longitude    float64        `json:"longitude"`
	Voltages     []float64      `json:"voltages"`
	Distance     *int           `json:"distance,omitempty"`
	Capacity     []GridCapacity `json:"capacity"`
}

type GridLine struct {
	Kind          string    `json:"kind"`
	Operator      string    `json:"operator,omitempty"`
	Voltages      []float64 `json:"voltages"`
	Distance      int       `json:"distance"`
	CrossesParcel bool      `json:"crossesParcel"`
	LengthInside  *int      `json:"lengthInside,omitempty"`
}

type GridSource struct {
	LicensedSource
	DataDate string `json:"dataDate"`
}

type GridNearestFree struct {
	Generation *GridSubstation `json:"generation"`
	Demand     *GridSubstation `json:"demand"`
}

type ParcelGrid struct {
	CapacityPublished       bool             `json:"capacityPublished"`
	Reference               string           `json:"reference"`
	Country                 string           `json:"country"`
	Latitude                float64          `json:"latitude"`
	Longitude               float64          `json:"longitude"`
	Radius                  int              `json:"radius"`
	Nearest                 []GridSubstation `json:"nearest"`
	NearestWithFreeCapacity GridNearestFree  `json:"nearestWithFreeCapacity"`
	Lines                   []GridLine       `json:"lines"`
	Notice                  string           `json:"notice"`
	Sources                 []GridSource     `json:"sources"`
	Attribution             string           `json:"attribution"`
}

type GridSubstationPage struct {
	CapacityPublished bool             `json:"capacityPublished"`
	Items             []GridSubstation `json:"items"`
	Count             int              `json:"count"`
	NextCursor        string           `json:"nextCursor,omitempty"`
	Notice            string           `json:"notice"`
	Sources           []GridSource     `json:"sources"`
	Attribution       string           `json:"attribution"`
}

type GridPastCapacity struct {
	DataDate  string   `json:"dataDate"`
	Direction string   `json:"direction"`
	Voltage   float64  `json:"voltage"`
	Unit      string   `json:"unit"`
	Free      float64  `json:"free"`
	Occupied  *float64 `json:"occupied,omitempty"`
}

type GridSubstationDetail struct {
	GridSubstation
	CapacityPublished bool               `json:"capacityPublished"`
	History           []GridPastCapacity `json:"history"`
	Notice            string             `json:"notice"`
	Sources           []GridSource       `json:"sources"`
	Attribution       string             `json:"attribution"`
}

type GridFreeCapacity struct {
	Substations int     `json:"substations"`
	Free        float64 `json:"free"`
}

type GridRoom struct {
	Name        string           `json:"name"`
	Substations int              `json:"substations"`
	Generation  GridFreeCapacity `json:"generation"`
	Demand      GridFreeCapacity `json:"demand"`
}

type GridRegion struct {
	GridRoom
	Code      string     `json:"code"`
	Operators []GridRoom `json:"operators"`
}

type GridRegionRanking struct {
	CapacityPublished bool         `json:"capacityPublished"`
	Country           string       `json:"country"`
	Unit              string       `json:"unit"`
	Items             []GridRegion `json:"items"`
	Notice            string       `json:"notice"`
	Sources           []GridSource `json:"sources"`
	Attribution       string       `json:"attribution"`
}

func (s SubstationSearch) query() (url.Values, error) {
	q := countryQuery(s.Country)
	setIf(q, "region", s.Region)
	setIf(q, "direction", s.Direction)
	setNumber(q, "minFreeCapacity", s.MinFreeCapacity)
	setFloat(q, "minVoltage", s.MinVoltage)
	setIf(q, "kind", s.Kind)
	setTrue(q, "includeReserved", s.IncludeReserved)
	setIf(q, "sort", s.Sort)
	setPage(q, s.Cursor, s.Limit)
	return q, setCircle(q, s.Circle)
}

func (c *Client) ParcelGrid(ctx context.Context, reference string, opts GridOptions) (*ParcelGrid, error) {
	q := countryQuery(opts.Country)
	setFloat(q, "radius", opts.Radius)
	setNumber(q, "minFreeCapacity", opts.MinFreeCapacity)
	setInt(q, "limit", opts.Limit)
	return callParcel[ParcelGrid](ctx, c, reference, "/grid", q)
}

func (c *Client) GridSubstations(ctx context.Context, search SubstationSearch) (*GridSubstationPage, error) {
	q, err := search.query()
	if err != nil {
		return nil, err
	}
	return call[GridSubstationPage](ctx, c, http.MethodGet, substationsPath, q, nil)
}

func (c *Client) GridSubstationPages(search SubstationSearch) *Pager[GridSubstationPage] {
	return newPager(search.Cursor, func(ctx context.Context, cursor string) (*GridSubstationPage, error) {
		search.Cursor = cursor
		return c.GridSubstations(ctx, search)
	}, func(page *GridSubstationPage) string { return page.NextCursor })
}

func (c *Client) GridSubstation(ctx context.Context, id string) (*GridSubstationDetail, error) {
	return callID[GridSubstationDetail](ctx, c, http.MethodGet, substationsPath, id, "substation", "", nil, nil)
}

func (c *Client) GridRegions(ctx context.Context, country string) (*GridRegionRanking, error) {
	return call[GridRegionRanking](ctx, c, http.MethodGet, "/v1/grid/regions", countryQuery(country), nil)
}
