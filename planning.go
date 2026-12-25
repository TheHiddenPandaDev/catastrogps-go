package catastrogps

import "context"

type PlanningLimits struct {
	MaxFloors         *float64 `json:"maxFloors,omitempty"`
	MaxHeight         *float64 `json:"maxHeight,omitempty"`
	MaxFloorAreaRatio *float64 `json:"maxFloorAreaRatio,omitempty"`
	MaxSiteCoverage   *float64 `json:"maxSiteCoverage,omitempty"`
	MaxFloorArea      *float64 `json:"maxFloorArea,omitempty"`
	MinPlotArea       *float64 `json:"minPlotArea,omitempty"`
}

type PlanningPlan struct {
	ID           string `json:"id"`
	Name         string `json:"name,omitempty"`
	Type         string `json:"type,omitempty"`
	ApprovedOn   string `json:"approvedOn,omitempty"`
	InForceSince string `json:"inForceSince,omitempty"`
	ExpiresOn    string `json:"expiresOn,omitempty"`
}

type OfficialLabel struct {
	Code string `json:"code,omitempty"`
	Name string `json:"name,omitempty"`
}

type PlanningZone struct {
	ID            string          `json:"id"`
	Level         string          `json:"level"`
	Code          string          `json:"code"`
	Name          string          `json:"name,omitempty"`
	LandClass     string          `json:"landClass,omitempty"`
	Use           string          `json:"use,omitempty"`
	OfficialClass *OfficialLabel  `json:"officialClass,omitempty"`
	Share         float64         `json:"share"`
	Area          *float64        `json:"area,omitempty"`
	Limits        *PlanningLimits `json:"limits,omitempty"`
	Plan          *PlanningPlan   `json:"plan,omitempty"`
	DocumentURL   string          `json:"documentUrl,omitempty"`
}

type LandClassShare struct {
	LandClass string  `json:"landClass"`
	Share     float64 `json:"share"`
}

type Planning struct {
	Reference   string           `json:"reference,omitempty"`
	Country     string           `json:"country"`
	Latitude    float64          `json:"latitude"`
	Longitude   float64          `json:"longitude"`
	Area        *float64         `json:"area,omitempty"`
	LandClasses []LandClassShare `json:"landClasses"`
	Zones       []PlanningZone   `json:"zones"`
	Notice      string           `json:"notice"`
	Sources     []LicensedSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

func (c *Client) ParcelPlanning(ctx context.Context, reference, country string) (*Planning, error) {
	return getParcelData[Planning](ctx, c, reference, "/planning", country)
}

func (c *Client) SearchPlanning(ctx context.Context, at Point) (*Planning, error) {
	return callPoint[Planning](ctx, c, "/v1/search/planning", at)
}
