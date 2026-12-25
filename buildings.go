package catastrogps

import (
	"context"
	"encoding/json"
)

type BuildingsOptions struct {
	Country  string
	Geometry string
}

type BuildingEstimates struct {
	Height            *float64 `json:"height,omitempty"`
	HeightFrom        string   `json:"heightFrom,omitempty"`
	FloorsAboveGround *int     `json:"floorsAboveGround,omitempty"`
	FloorsFrom        string   `json:"floorsFrom,omitempty"`
}

type Building struct {
	ID                string             `json:"id"`
	OtherIDs          []string           `json:"otherIds,omitempty"`
	InRegister        *bool              `json:"inRegister,omitempty"`
	Use               string             `json:"use,omitempty"`
	OfficialUse       *OfficialLabel     `json:"officialUse,omitempty"`
	Condition         string             `json:"condition,omitempty"`
	Height            *float64           `json:"height,omitempty"`
	FloorsAboveGround *int               `json:"floorsAboveGround,omitempty"`
	FloorsBelowGround *int               `json:"floorsBelowGround,omitempty"`
	YearBuilt         *int               `json:"yearBuilt,omitempty"`
	RenovationYear    *int               `json:"renovationYear,omitempty"`
	Dwellings         *int               `json:"dwellings,omitempty"`
	Footprint         *float64           `json:"footprint,omitempty"`
	BuiltArea         *float64           `json:"builtArea,omitempty"`
	AreaInside        *float64           `json:"areaInside,omitempty"`
	ShareInside       *float64           `json:"shareInside,omitempty"`
	Estimates         *BuildingEstimates `json:"estimates,omitempty"`
	Sources           map[string]string  `json:"sources"`
	Geometry          json.RawMessage    `json:"geometry,omitempty"`
}

type BuildingsSummary struct {
	Buildings         int      `json:"buildings"`
	NotInRegister     *int     `json:"notInRegister,omitempty"`
	Footprint         float64  `json:"footprint"`
	CoveredShare      float64  `json:"coveredShare"`
	BuiltArea         *float64 `json:"builtArea,omitempty"`
	Dwellings         *int     `json:"dwellings,omitempty"`
	FloorsAboveGround *int     `json:"floorsAboveGround,omitempty"`
	Height            *float64 `json:"height,omitempty"`
	OldestYear        *int     `json:"oldestYear,omitempty"`
	NewestYear        *int     `json:"newestYear,omitempty"`
	RenovationYear    *int     `json:"renovationYear,omitempty"`
}

type BuildingSource struct {
	LicensedSource
	ID       string `json:"id"`
	Basis    string `json:"basis"`
	DataDate string `json:"dataDate,omitempty"`
}

type ParcelBuildings struct {
	Reference   string           `json:"reference"`
	Country     string           `json:"country"`
	Latitude    float64          `json:"latitude"`
	Longitude   float64          `json:"longitude"`
	ParcelArea  *float64         `json:"parcelArea,omitempty"`
	Summary     BuildingsSummary `json:"summary"`
	Buildings   []Building       `json:"buildings"`
	Notice      string           `json:"notice"`
	Sources     []BuildingSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

type EnergyRatings struct {
	MostFrequent string `json:"mostFrequent,omitempty"`
	Best         string `json:"best,omitempty"`
	Worst        string `json:"worst,omitempty"`
}

type EnergyUnit struct {
	Reference string `json:"reference,omitempty"`
	Stair     string `json:"stair,omitempty"`
	Floor     string `json:"floor,omitempty"`
	Door      string `json:"door,omitempty"`
}

type EnergyCertificate struct {
	RegistrationNumber string      `json:"registrationNumber,omitempty"`
	IssuedOn           string      `json:"issuedOn,omitempty"`
	ExpiresOn          string      `json:"expiresOn,omitempty"`
	Status             string      `json:"status,omitempty"`
	EnergyRating       string      `json:"energyRating,omitempty"`
	EmissionsRating    string      `json:"emissionsRating,omitempty"`
	PrimaryEnergy      *float64    `json:"primaryEnergy,omitempty"`
	Emissions          *float64    `json:"emissions,omitempty"`
	Stage              string      `json:"stage,omitempty"`
	Use                string      `json:"use,omitempty"`
	OfficialUse        string      `json:"officialUse,omitempty"`
	Area               *float64    `json:"area,omitempty"`
	BuiltYear          *int        `json:"builtYear,omitempty"`
	Reason             string      `json:"reason,omitempty"`
	Unit               *EnergyUnit `json:"unit,omitempty"`
	CoveredUnits       *int        `json:"coveredUnits,omitempty"`
	Building           string      `json:"building,omitempty"`
	LinkedBy           string      `json:"linkedBy"`
}

type EnergySource struct {
	LicensedSource
	UpdatedOn         string `json:"updatedOn,omitempty"`
	LatestCertificate string `json:"latestCertificate,omitempty"`
}

type EnergySummary struct {
	Certificates    int            `json:"certificates"`
	Units           int            `json:"units"`
	LatestIssuedOn  string         `json:"latestIssuedOn,omitempty"`
	EnergyRating    *EnergyRatings `json:"energyRating,omitempty"`
	EmissionsRating *EnergyRatings `json:"emissionsRating,omitempty"`
}

type Energy struct {
	Reference    string              `json:"reference"`
	Country      string              `json:"country"`
	Summary      EnergySummary       `json:"summary"`
	Certificates []EnergyCertificate `json:"certificates"`
	Notice       string              `json:"notice"`
	Sources      []EnergySource      `json:"sources"`
	Attribution  string              `json:"attribution"`
}

func (c *Client) ParcelBuildings(ctx context.Context, reference string, opts BuildingsOptions) (*ParcelBuildings,
	error) {
	q := countryQuery(opts.Country)
	setIf(q, "geometry", opts.Geometry)
	return callParcel[ParcelBuildings](ctx, c, reference, "/buildings", q)
}

func (c *Client) ParcelEnergy(ctx context.Context, reference, country string) (*Energy, error) {
	return getParcelData[Energy](ctx, c, reference, "/energy", country)
}
