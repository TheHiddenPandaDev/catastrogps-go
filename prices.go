package catastrogps

import (
	"context"
	"net/http"
	"net/url"
)

var SalePropertyTypes = []string{
	"house", "houses", "apartment", "apartments", "commercial", "farm_building", "outbuilding", "land",
	"new_build", "mixed", "other",
}

var SaleLandUses = []string{
	"building_land", "farmland", "arable", "grassland", "garden", "orchard", "vineyard", "forest", "moor",
	"wetland", "water", "ground", "quarry", "transport", "other",
}

type SalesFilters struct {
	Radius        int
	PropertyTypes []string
	LandUses      []string
	Market        string
	From          string
	To            string
	Price         Range
	BuiltArea     Range
	LandArea      Range
	Sort          string
	Cursor        string
	Limit         int
}

type LicensedSource struct {
	Name    string `json:"name"`
	Licence string `json:"licence"`
	URL     string `json:"url"`
}

type PropertySale struct {
	ID               string   `json:"id"`
	SoldOn           string   `json:"soldOn"`
	Nature           string   `json:"nature"`
	Market           string   `json:"market,omitempty"`
	PropertyType     string   `json:"propertyType"`
	Price            float64  `json:"price"`
	PricePerM2       *float64 `json:"pricePerM2,omitempty"`
	AreaBasis        string   `json:"areaBasis,omitempty"`
	Units            *int     `json:"units,omitempty"`
	BuiltArea        *float64 `json:"builtArea,omitempty"`
	Rooms            *int     `json:"rooms,omitempty"`
	Floor            string   `json:"floor,omitempty"`
	BuiltYear        *int     `json:"builtYear,omitempty"`
	LandArea         *float64 `json:"landArea,omitempty"`
	LandUse          string   `json:"landUse,omitempty"`
	DesignatedUses   []string `json:"designatedUses,omitempty"`
	PartialShare     bool     `json:"partialShare,omitempty"`
	Parcels          int      `json:"parcels"`
	References       []string `json:"references"`
	Address          string   `json:"address,omitempty"`
	PostalCode       string   `json:"postalCode,omitempty"`
	MunicipalityCode string   `json:"municipalityCode,omitempty"`
	Municipality     string   `json:"municipality,omitempty"`
	Position         string   `json:"position"`
	Latitude         float64  `json:"latitude"`
	Longitude        float64  `json:"longitude"`
	Distance         *int     `json:"distance,omitempty"`
}

type SalesFigures struct {
	Sales                   int     `json:"sales"`
	MedianPrice             float64 `json:"medianPrice"`
	MedianPricePerM2        float64 `json:"medianPricePerM2"`
	LowerQuartilePricePerM2 float64 `json:"lowerQuartilePricePerM2"`
	UpperQuartilePricePerM2 float64 `json:"upperQuartilePricePerM2"`
}

type SalesYear struct {
	SalesFigures
	Year string `json:"year"`
}

type SalesStatistic struct {
	SalesFigures
	PropertyType string      `json:"propertyType"`
	LandUse      string      `json:"landUse,omitempty"`
	AreaBasis    string      `json:"areaBasis"`
	Years        []SalesYear `json:"years"`
}

type SoldHere struct {
	Matches int            `json:"matches"`
	Sales   []PropertySale `json:"sales"`
}

type SalesCoverage struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Published string `json:"published"`
}

type Sales struct {
	Reference   string           `json:"reference,omitempty"`
	Country     string           `json:"country"`
	Latitude    float64          `json:"latitude"`
	Longitude   float64          `json:"longitude"`
	Radius      int              `json:"radius"`
	Currency    string           `json:"currency"`
	SoldHere    *SoldHere        `json:"soldHere,omitempty"`
	Matches     int              `json:"matches"`
	Nearby      []PropertySale   `json:"nearby"`
	NextCursor  string           `json:"nextCursor,omitempty"`
	Statistics  []SalesStatistic `json:"statistics"`
	Coverage    SalesCoverage    `json:"coverage"`
	Notice      string           `json:"notice"`
	Sources     []LicensedSource `json:"sources"`
	Attribution string           `json:"attribution"`
}

type StandardPlot struct {
	Area           string `json:"area,omitempty"`
	Depth          string `json:"depth,omitempty"`
	Width          string `json:"width,omitempty"`
	Storeys        string `json:"storeys,omitempty"`
	FloorAreaRatio string `json:"floorAreaRatio,omitempty"`
	SiteCoverage   string `json:"siteCoverage,omitempty"`
	SoilIndex      string `json:"soilIndex,omitempty"`
	GrasslandIndex string `json:"grasslandIndex,omitempty"`
}

type OfficialLandValue struct {
	ID                 string        `json:"id"`
	PricePerM2         float64       `json:"pricePerM2"`
	Date               string        `json:"date"`
	Share              float64       `json:"share"`
	Area               *float64      `json:"area,omitempty"`
	Development        string        `json:"development"`
	Uses               []string      `json:"uses"`
	BuildingTypes      []string      `json:"buildingTypes,omitempty"`
	OfficialUse        string        `json:"officialUse"`
	DevelopmentCharges string        `json:"developmentCharges,omitempty"`
	UrbanRenewal       string        `json:"urbanRenewal,omitempty"`
	StandardPlot       *StandardPlot `json:"standardPlot,omitempty"`
	Zone               string        `json:"zone,omitempty"`
	ZoneName           string        `json:"zoneName,omitempty"`
	Municipality       string        `json:"municipality,omitempty"`
	OfficialSheet      string        `json:"officialSheet,omitempty"`
}

type FarmlandPrice struct {
	LandType   string  `json:"landType"`
	PricePerHa float64 `json:"pricePerHa"`
	PricePerM2 float64 `json:"pricePerM2"`
	Year       int     `json:"year"`
	Level      string  `json:"level"`
}

type FarmlandRent struct {
	LandType         string  `json:"landType"`
	RentPerHaPerYear float64 `json:"rentPerHaPerYear"`
	Year             int     `json:"year"`
	Level            string  `json:"level"`
}

type Farmland struct {
	RegionCode string          `json:"regionCode"`
	RegionName string          `json:"regionName,omitempty"`
	Prices     []FarmlandPrice `json:"prices"`
	Rents      []FarmlandRent  `json:"rents"`
}

type LandValue struct {
	Reference      string              `json:"reference,omitempty"`
	Country        string              `json:"country"`
	Latitude       float64             `json:"latitude"`
	Longitude      float64             `json:"longitude"`
	Area           *float64            `json:"area,omitempty"`
	Currency       string              `json:"currency"`
	OfficialValues []OfficialLandValue `json:"officialValues"`
	Farmland       *Farmland           `json:"farmland,omitempty"`
	Notice         string              `json:"notice"`
	Sources        []LicensedSource    `json:"sources"`
	Attribution    string              `json:"attribution"`
}

func (f SalesFilters) addTo(q url.Values) {
	setInt(q, "radius", f.Radius)
	setList(q, "propertyType", f.PropertyTypes)
	setList(q, "landUse", f.LandUses)
	setIf(q, "market", f.Market)
	setIf(q, "from", f.From)
	setIf(q, "to", f.To)
	setRange(q, "Price", f.Price)
	setRange(q, "BuiltArea", f.BuiltArea)
	setRange(q, "LandArea", f.LandArea)
	setIf(q, "sort", f.Sort)
	setPage(q, f.Cursor, f.Limit)
}

func nextSales(page *Sales) string {
	return page.NextCursor
}

func (c *Client) ParcelSales(ctx context.Context, reference, country string, filters SalesFilters) (*Sales, error) {
	q := countryQuery(country)
	filters.addTo(q)
	return callParcel[Sales](ctx, c, reference, "/sales", q)
}

func (c *Client) ParcelSalesPages(reference, country string, filters SalesFilters) *Pager[Sales] {
	return newPager(filters.Cursor, func(ctx context.Context, cursor string) (*Sales, error) {
		filters.Cursor = cursor
		return c.ParcelSales(ctx, reference, country, filters)
	}, nextSales)
}

func (c *Client) SearchSales(ctx context.Context, at Point, filters SalesFilters) (*Sales, error) {
	q, err := at.query()
	if err != nil {
		return nil, err
	}
	filters.addTo(q)
	return call[Sales](ctx, c, http.MethodGet, "/v1/search/sales", q, nil)
}

func (c *Client) SearchSalesPages(at Point, filters SalesFilters) *Pager[Sales] {
	return newPager(filters.Cursor, func(ctx context.Context, cursor string) (*Sales, error) {
		filters.Cursor = cursor
		return c.SearchSales(ctx, at, filters)
	}, nextSales)
}

func (c *Client) ParcelLandValue(ctx context.Context, reference, country string) (*LandValue, error) {
	return getParcelData[LandValue](ctx, c, reference, "/land-value", country)
}

func (c *Client) SearchLandValue(ctx context.Context, at Point) (*LandValue, error) {
	return callPoint[LandValue](ctx, c, "/v1/search/land-value", at)
}
