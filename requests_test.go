package catastrogps

import (
	"context"
	"errors"
	"math"
	"net/http"
	"reflect"
	"strings"
	"testing"
)

const planMessage = "This needs the Startup plan or a higher one: Buildings. See https://parcelgps.com/developers#plans"

var (
	teste        = Point{Country: "FR", Lat: 44.5487, Lng: -1.1666}
	potsdam      = Point{Country: "de", Lat: 52.39451, Lng: 13.03909}
	potsdamQuery = map[string]string{"country": "DE", "lat": "52.39451", "lng": "13.03909"}
	rioja        = Circle{Lat: 42.46, Lng: -2.45, Radius: 20000}
	farmBox      = BBox{West: -5.09, South: 40.2, East: -5.08, North: 40.21}
	forest       = []LatLng{{44.54, -1.17}, {44.54, -1.16}, {44.55, -1.16}}
)

type endpointCase struct {
	name  string
	call  func(ctx context.Context, c *Client) error
	path  string
	query map[string]string
}

func errorOf[T any](_ T, err error) error {
	return err
}

func params(pairs ...string) map[string]string {
	query := map[string]string{}
	for i := 0; i < len(pairs); i += 2 {
		query[pairs[i]] = pairs[i+1]
	}
	return query
}

var endpointCases = []endpointCase{
	{"ParcelSales", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelSales(ctx, " 33529000CO0004 ", "fr", SalesFilters{
			Radius: 1000, PropertyTypes: []string{"house", "apartment"}, LandUses: []string{"farmland"},
			Market: "resale", From: "2024", To: "2025-12-31", Price: Between(50000, 400000),
			BuiltArea: Between(60, 200), LandArea: Between(0, 900.5), Sort: "date", Cursor: "2", Limit: 50,
		}))
	}, "/v1/parcels/33529000CO0004/sales", params("country", "FR", "radius", "1000", "propertyType", "house,apartment",
		"landUse", "farmland", "market", "resale", "from", "2024", "to", "2025-12-31", "minPrice", "50000",
		"maxPrice", "400000", "minBuiltArea", "60", "maxBuiltArea", "200", "minLandArea", "0", "maxLandArea", "900.5",
		"sort", "date", "cursor", "2", "limit", "50")},
	{"SearchSales", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchSales(ctx, teste, SalesFilters{Radius: 500, Sort: "price"}))
	}, "/v1/search/sales", params("country", "FR", "lat", "44.5487", "lng", "-1.1666", "radius", "500",
		"sort", "price")},
	{"ParcelBuildingPermits", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelBuildingPermits(ctx, " 34172000SE0104 ", "fr", PermitFilters{
			Radius: 1000, Types: []string{"building_permit", "demolition_permit"}, Statuses: []string{"started"},
			Works: []string{"new_build"}, Uses: []string{"housing", "offices"}, Features: []string{"solar"},
			From: "2024", To: "2026-06", RegisteredSince: "2026-10", MinDwellings: 10, MinNewArea: 500.5,
			CompaniesOnly: true, Sort: "dwellings", Cursor: "2", Limit: 50,
		}))
	}, "/v1/parcels/34172000SE0104/building-permits", params("country", "FR", "radius", "1000",
		"type", "building_permit,demolition_permit", "status", "started", "work", "new_build", "use", "housing,offices",
		"feature", "solar", "from", "2024", "to", "2026-06", "registeredSince", "2026-10", "minDwellings", "10",
		"minNewArea", "500.5", "companiesOnly", "true", "sort", "dwellings", "cursor", "2", "limit", "50")},
	{"SearchBuildingPermits", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchBuildingPermits(ctx, teste, PermitFilters{Radius: 500}))
	}, "/v1/search/building-permits", params("country", "FR", "lat", "44.5487", "lng", "-1.1666", "radius", "500")},
	{"ParcelCropHistory", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelCropHistory(ctx, "28070000ZH0036", CropHistoryOptions{Country: "FR", From: 2018, To: 2025,
			Language: "es"}))
	}, "/v1/parcels/28070000ZH0036/crop-history", params("country", "FR", "from", "2018", "to", "2025", "lang", "es")},
	{"ParcelLandValue", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelLandValue(ctx, "12050102300744", "DE"))
	}, "/v1/parcels/12050102300744/land-value", params("country", "DE")},
	{"SearchLandValue", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchLandValue(ctx, potsdam))
	}, "/v1/search/land-value", potsdamQuery},
	{"ParcelPlanning", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelPlanning(ctx, "75101000AJ0002", "FR"))
	}, "/v1/parcels/75101000AJ0002/planning", params("country", "FR")},
	{"SearchPlanning", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchPlanning(ctx, potsdam))
	}, "/v1/search/planning", potsdamQuery},
	{"SearchRisks", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchRisks(ctx, " Damrak 1, 1012 LG Amsterdam ", "nl"))
	}, "/v1/search/risks", params("address", "Damrak 1, 1012 LG Amsterdam", "country", "NL")},
	{"SearchRisks in Spain", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchRisks(ctx, "Calle Gloria 51, Santa Cruz de Mudela", ""))
	}, "/v1/search/risks", params("address", "Calle Gloria 51, Santa Cruz de Mudela")},
	{"ParcelBuildings", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelBuildings(ctx, "ZDK00-A-2605", BuildingsOptions{Country: "NL", Geometry: "polygon"}))
	}, "/v1/parcels/ZDK00-A-2605/buildings", params("country", "NL", "geometry", "polygon")},
	{"ParcelEnergy", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelEnergy(ctx, "5535601XM7153F", "ES"))
	}, "/v1/parcels/5535601XM7153F/energy", params("country", "ES")},
	{"ParcelWeather", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelWeather(ctx, "12050102300744", "DE", Day("2025-07-03")))
	}, "/v1/parcels/12050102300744/weather", params("country", "DE", "date", "2025-07-03")},
	{"SearchWeather", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchWeather(ctx, potsdam, Period("2025-07-01", "2025-07-03")))
	}, "/v1/search/weather", params("country", "DE", "lat", "52.39451", "lng", "13.03909", "from", "2025-07-01",
		"to", "2025-07-03")},
	{"ParcelGrid", func(ctx context.Context, c *Client) error {
		opts := GridOptions{Radius: 5000, MinFreeCapacity: Ptr(0.0), Limit: 3}
		return errorOf(c.ParcelGrid(ctx, "50154A50100100", opts))
	}, "/v1/parcels/50154A50100100/grid", params("radius", "5000", "minFreeCapacity", "0", "limit", "3")},
	{"EUDRPlot", func(ctx context.Context, c *Client) error {
		return errorOf(c.EUDRPlot(ctx, "33529000CO0004", EUDROptions{Country: "FR", Geometry: "polygon",
			ProducerName: "Scierie de l'Exemple", ProductionPlace: "Les Pins"}))
	}, "/v1/parcels/33529000CO0004/eudr", params("country", "FR", "geometry", "polygon",
		"producerName", "Scierie de l'Exemple", "productionPlace", "Les Pins")},
	{"EUDRGeoJSON", func(ctx context.Context, c *Client) error {
		return errorOf(c.EUDRGeoJSON(ctx, "33529000CO0004", EUDROptions{Country: "FR", ProducerName: "Exemple"}))
	}, "/v1/parcels/33529000CO0004/eudr", params("country", "FR", "producerName", "Exemple", "format", "geojson")},
	{"ParcelCompanies", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelCompanies(ctx, "33529000CO0025", "FR"))
	}, "/v1/parcels/33529000CO0025/companies", params("country", "FR")},
	{"SearchParcels in a municipality", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchParcels(ctx, ParcelSearch{ParcelFilters: ParcelFilters{
			Region: "Zaragoza", Municipality: "Zaragoza", MunicipalityCode: "50297", PostalCode: "50001",
			MainUses: []string{"residential", "office"}, LandType: "urban", Built: Ptr(true), Pool: Ptr(false),
			YearBuilt: AtMost(1980), RenovationYear: AtMost(1999), Floors: AtLeast(4), Dwellings: AtLeast(20),
			Units: AtLeast(30),
		}, Sort: "dwellings", Lang: "EN", Cursor: "c1", Limit: 10}))
	}, "/v1/search/parcels", params("region", "Zaragoza", "municipality", "Zaragoza", "municipalityCode", "50297",
		"postalCode", "50001", "mainUse", "residential,office", "landType", "urban", "built", "true", "pool", "false",
		"maxYearBuilt", "1980", "maxRenovationYear", "1999", "minFloors", "4", "minDwellings", "20", "minUnits", "30",
		"sort", "dwellings", "lang", "en", "cursor", "c1", "limit", "10")},
	{"SearchParcels in a circle", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchParcels(ctx, ParcelSearch{ParcelFilters: ParcelFilters{
			Country: "es", Circle: &Circle{Lat: 41.65, Lng: -0.88, Radius: 5000}, ParcelArea: AtLeast(1),
			BuiltArea: AtLeast(2), ResidentialArea: AtLeast(3), IndustrialArea: AtLeast(2000), OfficeArea: AtLeast(5),
			RetailArea: AtLeast(6), HospitalityArea: AtLeast(7), StorageArea: AtLeast(8), PoolArea: AtLeast(9),
		}}))
	}, "/v1/search/parcels", params("country", "ES", "lat", "41.65", "lng", "-0.88", "radius", "5000",
		"minParcelArea", "1", "minBuiltArea", "2", "minResidentialArea", "3", "minIndustrialArea", "2000",
		"minOfficeArea", "5", "minRetailArea", "6", "minHospitalityArea", "7", "minStorageArea", "8",
		"minPoolArea", "9")},
	{"CountParcels", func(ctx context.Context, c *Client) error {
		return errorOf(c.CountParcels(ctx, ParcelFilters{Municipality: "Martos", Crops: []string{"olive"},
			Irrigated: Ptr(false), CropAreaHa: Between(5, 7.5)}))
	}, "/v1/search/parcels/count", params("municipality", "Martos", "crop", "olive", "irrigated", "false",
		"minCropAreaHa", "5", "maxCropAreaHa", "7.5")},
	{"SearchFilters", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchFilters(ctx))
	}, "/v1/reference/search-filters", params()},
	{"SearchArea with a circle", func(ctx context.Context, c *Client) error {
		circle := Circle{Lat: 40.2088, Lng: -5.0873, Radius: 60}
		return errorOf(c.SearchArea(ctx, AreaSearch{Country: "ES", Circle: &circle, Geometry: "none"}))
	}, "/v1/search/area", params("country", "ES", "lat", "40.2088", "lng", "-5.0873", "radius", "60",
		"geometry", "none")},
	{"SearchArea with a rectangle", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchArea(ctx, AreaSearch{Country: "ES", BBox: &farmBox, Cursor: "c1", Limit: 500}))
	}, "/v1/search/area", params("country", "ES", "bbox", "-5.09,40.2,-5.08,40.21", "cursor", "c1", "limit", "500")},
	{"SearchAreaGeoJSON", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchAreaGeoJSON(ctx, AreaSearch{Country: "FR", Polygon: forest}))
	}, "/v1/search/area", params("country", "FR", "polygon", "-1.17,44.54,-1.16,44.54,-1.16,44.55",
		"format", "geojson")},
	{"SearchFields", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchFields(ctx, FieldSearch{
			Country: "ES", Circle: &rioja, Crops: []string{"vineyard", "olive"}, CropCodes: []string{"102"},
			AreaHa: Between(2, 9.5), Irrigated: Ptr(false), Sort: "area", Geometry: "polygon", Lang: "en",
			Cursor: "c1", Limit: 100,
		}))
	}, "/v1/search/fields", params("country", "ES", "lat", "42.46", "lng", "-2.45", "radius", "20000",
		"crop", "vineyard,olive", "cropCode", "102", "minAreaHa", "2", "maxAreaHa", "9.5", "irrigated", "false",
		"sort", "area", "geometry", "polygon", "lang", "en", "cursor", "c1", "limit", "100")},
	{"SearchFields for the totals", func(ctx context.Context, c *Client) error {
		circle := Circle{Lat: 42.46, Lng: -2.45}
		return errorOf(c.SearchFields(ctx, FieldSearch{Country: "ES", Circle: &circle, Limit: 20, TotalsOnly: true}))
	}, "/v1/search/fields", params("country", "ES", "lat", "42.46", "lng", "-2.45", "limit", "0")},
	{"SearchFieldsGeoJSON", func(ctx context.Context, c *Client) error {
		box := BBox{West: 23, South: 42, East: 23.5, North: 42.5}
		return errorOf(c.SearchFieldsGeoJSON(ctx, FieldSearch{Country: "BG", BBox: &box, Organic: Ptr(true)}))
	}, "/v1/search/fields", params("country", "BG", "bbox", "23,42,23.5,42.5", "organic", "true",
		"format", "geojson")},
	{"FieldCrops", func(ctx context.Context, c *Client) error {
		return errorOf(c.FieldCrops(ctx, "fr"))
	}, "/v1/reference/field-crops", params("lang", "fr")},
	{"SearchCompanies", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchCompanies(ctx, CompanySearch{Name: "commune teste buch", SIREN: "213305295",
			Department: "33", Country: "FR", Cursor: "c1", Limit: 5}))
	}, "/v1/companies", params("name", "commune teste buch", "siren", "213305295", "department", "33",
		"country", "FR", "cursor", "c1", "limit", "5")},
	{"GetCompany", func(ctx context.Context, c *Client) error {
		return errorOf(c.GetCompany(ctx, " 213305295 "))
	}, "/v1/companies/213305295", params()},
	{"CompanyParcels", func(ctx context.Context, c *Client) error {
		return errorOf(c.CompanyParcels(ctx, "213305295", CompanyParcelFilters{Department: "33",
			Municipality: "33529", Country: "FR", Owned: true, Area: Between(1000, 90000), Cursor: "c1", Limit: 200}))
	}, "/v1/companies/213305295/parcels", params("department", "33", "municipality", "33529", "country", "FR",
		"owned", "true", "minArea", "1000", "maxArea", "90000", "cursor", "c1", "limit", "200")},
	{"SearchCompanyParcels", func(ctx context.Context, c *Client) error {
		return errorOf(c.SearchCompanyParcels(ctx, CompanyParcelSearch{Municipality: "33529", Type: "municipality",
			LegalForm: "COM", Country: "FR", Owned: true, Area: AtLeast(5000), Cursor: "c1", Limit: 20}))
	}, "/v1/search/company-parcels", params("municipality", "33529", "type", "municipality", "legalForm", "COM",
		"country", "FR", "owned", "true", "minArea", "5000", "cursor", "c1", "limit", "20")},
	{"GridSubstations of a region", func(ctx context.Context, c *Client) error {
		return errorOf(c.GridSubstations(ctx, SubstationSearch{Country: "ES", Region: "Zaragoza",
			Direction: "generation", MinFreeCapacity: Ptr(5.0), MinVoltage: 66, Kind: "distribution",
			IncludeReserved: true, Sort: "freeCapacity", Cursor: "c1", Limit: 50}))
	}, "/v1/grid/substations", params("country", "ES", "region", "Zaragoza", "direction", "generation",
		"minFreeCapacity", "5", "minVoltage", "66", "kind", "distribution", "includeReserved", "true",
		"sort", "freeCapacity", "cursor", "c1", "limit", "50")},
	{"GridSubstations in a circle", func(ctx context.Context, c *Client) error {
		circle := Circle{Lat: 41.84, Lng: -1.38, Radius: 10000}
		return errorOf(c.GridSubstations(ctx, SubstationSearch{Circle: &circle}))
	}, "/v1/grid/substations", params("lat", "41.84", "lng", "-1.38", "radius", "10000")},
	{"GridSubstation", func(ctx context.Context, c *Client) error {
		return errorOf(c.GridSubstation(ctx, "es-r1-299-magallon"))
	}, "/v1/grid/substations/es-r1-299-magallon", params()},
	{"GridRegions", func(ctx context.Context, c *Client) error {
		return errorOf(c.GridRegions(ctx, "ES"))
	}, "/v1/grid/regions", params("country", "ES")},
	{"ParcelMaps", func(ctx context.Context, c *Client) error {
		return errorOf(c.ParcelMaps(ctx))
	}, "/v1/tiles", params()},
	{"TileJSON", func(ctx context.Context, c *Client) error {
		return errorOf(c.TileJSON(ctx, "DE-NW"))
	}, "/v1/tiles/DE-NW", params()},
	{"GetBatchPage", func(ctx context.Context, c *Client) error {
		return errorOf(c.GetBatchPage(ctx, "b1", BatchPageOptions{Cursor: "1000", Limit: 500}))
	}, "/v1/batch/b1", params("cursor", "1000", "limit", "500")},
	{"BatchGeoJSON", func(ctx context.Context, c *Client) error {
		return errorOf(c.BatchGeoJSON(ctx, "b1"))
	}, "/v1/batch/b1", params("format", "geojson")},
}

func TestEachFunctionAsksTheRightAddress(t *testing.T) {
	for _, tc := range endpointCases {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeAPI(t, echoData(map[string]any{"attribution": "Source: test"}))
			if err := tc.call(context.Background(), api.client(t)); err != nil {
				t.Fatal(err)
			}
			req := api.last()
			if api.count() != 1 || req.Method != http.MethodGet || req.Path != tc.path {
				t.Fatalf("%d requests, last %s %s", api.count(), req.Method, req.Path)
			}
			if got := api.query(0); !reflect.DeepEqual(got, tc.query) {
				t.Fatalf("query\n got %v\nwant %v", got, tc.query)
			}
		})
	}
}

func TestEachFunctionReturnsTheSentenceOfTheAPI(t *testing.T) {
	failures := []struct {
		status        int
		code, message string
		target        error
	}{
		{http.StatusBadRequest, "FND_004", "Unknown parameter: pools", ErrValidation},
		{http.StatusUnauthorized, "UNAUTHORIZED", "Missing or invalid API key", ErrAuthentication},
		{http.StatusForbidden, "KEY_PLAN_001", planMessage, ErrPlanRequired},
		{http.StatusNotFound, "NOT_FOUND", "The source has no parcel", ErrNotFound},
		{http.StatusUnprocessableEntity, "SAL_003", "There are no sales in that country", ErrValidation},
		{http.StatusTooManyRequests, "KEY_RATE_002", "Too many requests", ErrRateLimited},
		{http.StatusTooManyRequests, "KEY_AUTH_004", "Quota used up", ErrQuotaExceeded},
		{http.StatusServiceUnavailable, "BLD_500", "The source is down", ErrServiceUnavailable},
	}
	for _, tc := range endpointCases {
		for _, failure := range failures {
			t.Run(tc.name+" "+failure.code, func(t *testing.T) {
				api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
					writeJSON(w, failure.status, fail(failure.code, failure.message, nil))
				})
				err := tc.call(context.Background(), api.client(t, WithMaxRetries(0)))
				var apiErr *APIError
				if !errors.Is(err, failure.target) || !errors.As(err, &apiErr) {
					t.Fatalf("err %v", err)
				}
				if apiErr.StatusCode != failure.status || apiErr.Code != failure.code ||
					apiErr.Message != failure.message {
					t.Fatalf("err %+v", apiErr)
				}
				if api.count() != 1 {
					t.Fatalf("%d requests", api.count())
				}
			})
		}
	}
}

func TestAPlanThatIsNotEnoughIsNotRetried(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusForbidden, fail("KEY_PLAN_001", planMessage, nil))
	})
	c := api.client(t, WithMaxRetries(3))
	err := errorOf(c.ParcelBuildings(context.Background(), "ZDK00-A-2605", BuildingsOptions{}))
	if !errors.Is(err, ErrForbidden) || !strings.Contains(err.Error(), planMessage) || api.count() != 1 {
		t.Fatalf("err %v after %d requests", err, api.count())
	}
}

func TestErrorsListTheValuesTheAPITakes(t *testing.T) {
	options := []string{"residential", "industrial"}
	for _, tc := range []struct {
		details any
		want    []string
	}{{map[string]any{"options": options}, options}, {nil, nil}} {
		api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
			writeJSON(w, http.StatusBadRequest, fail("FND_004", "mainUse is not valid", tc.details))
		})
		err := errorOf(api.client(t).SearchParcels(context.Background(), ParcelSearch{}))
		var apiErr *APIError
		if !errors.As(err, &apiErr) || !reflect.DeepEqual(apiErr.Options(), tc.want) {
			t.Fatalf("err %v", err)
		}
	}
}

func TestWhatCannotWorkIsRefusedWithoutCalling(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{}))
	c, ctx, day := api.client(t), context.Background(), Day("2025-07-03")
	dayAndPeriod := Days{Date: "2025-07-03", From: "2025-07-01", To: "2025-07-03"}
	twoShapes := AreaSearch{Country: "ES", BBox: &farmBox, Circle: &rioja}
	outside := &Circle{Lat: 91}
	cases := []struct {
		name, want string
		err        error
	}{
		{"sales of no parcel", "reference", errorOf(c.ParcelSales(ctx, " ", "", SalesFilters{}))},
		{"permits of no parcel", "reference", errorOf(c.ParcelBuildingPermits(ctx, " ", "", PermitFilters{}))},
		{"crops of no parcel", "reference", errorOf(c.ParcelCropHistory(ctx, "", CropHistoryOptions{}))},
		{"land value of no parcel", "reference", errorOf(c.ParcelLandValue(ctx, "", ""))},
		{"planning of no parcel", "reference", errorOf(c.ParcelPlanning(ctx, "", ""))},
		{"buildings of no parcel", "reference", errorOf(c.ParcelBuildings(ctx, "", BuildingsOptions{}))},
		{"energy of no parcel", "reference", errorOf(c.ParcelEnergy(ctx, "", ""))},
		{"weather of no parcel", "reference", errorOf(c.ParcelWeather(ctx, "", "", day))},
		{"grid of no parcel", "reference", errorOf(c.ParcelGrid(ctx, "", GridOptions{}))},
		{"EUDR of no parcel", "reference", errorOf(c.EUDRPlot(ctx, "", EUDROptions{}))},
		{"EUDR file of no parcel", "reference", errorOf(c.EUDRGeoJSON(ctx, "", EUDROptions{}))},
		{"companies of no parcel", "reference", errorOf(c.ParcelCompanies(ctx, "", ""))},
		{"sales in no country", "country", errorOf(c.SearchSales(ctx, Point{Lat: 1, Lng: 1}, SalesFilters{}))},
		{"area in no country", "country", errorOf(c.SearchArea(ctx, AreaSearch{BBox: &farmBox}))},
		{"fields in no country", "country", errorOf(c.SearchFields(ctx, FieldSearch{Circle: &rioja}))},
		{"land value nowhere", "lat must", errorOf(c.SearchLandValue(ctx, Point{"DE", 91, 0}))},
		{"risks at no address", "address must not be empty", errorOf(c.SearchRisks(ctx, "  ", "ES"))},
		{"planning nowhere", "lat must", errorOf(c.SearchPlanning(ctx, Point{"DE", 0, 181}))},
		{"weather nowhere", "lat must", errorOf(c.SearchWeather(ctx, Point{"DE", math.NaN(), 0}, day))},
		{"parcels nowhere", "lat must", errorOf(c.SearchParcels(ctx,
			ParcelSearch{ParcelFilters: ParcelFilters{Circle: outside}}))},
		{"count nowhere", "lat must", errorOf(c.CountParcels(ctx, ParcelFilters{Circle: outside}))},
		{"area nowhere", "lat must", errorOf(c.SearchArea(ctx, AreaSearch{Country: "ES", Circle: outside}))},
		{"fields nowhere", "lat must", errorOf(c.SearchFields(ctx, FieldSearch{Country: "ES", Circle: outside}))},
		{"substations nowhere", "lat must", errorOf(c.GridSubstations(ctx, SubstationSearch{Circle: outside}))},
		{"weather of no day", "send either Date", errorOf(c.ParcelWeather(ctx, "R", "", Days{}))},
		{"weather of half a period", "send either Date", errorOf(c.SearchWeather(ctx, potsdam, Period("2025", "")))},
		{"weather of a day and a period", "send either Date", errorOf(c.ParcelWeather(ctx, "R", "", dayAndPeriod))},
		{"area without a shape", "send one shape", errorOf(c.SearchArea(ctx, AreaSearch{Country: "ES"}))},
		{"area with two shapes", "send one shape", errorOf(c.SearchAreaGeoJSON(ctx, twoShapes))},
		{"crops in no language", "lang must", errorOf(c.FieldCrops(ctx, "xx"))},
		{"fields in no language", "lang must", errorOf(c.SearchFields(ctx, FieldSearch{Country: "ES", Lang: "xx"}))},
		{"parcels in no language", "lang must", errorOf(c.SearchParcels(ctx, ParcelSearch{Lang: "xx"}))},
		{"companies without a name", "Name or SIREN", errorOf(c.SearchCompanies(ctx, CompanySearch{Name: " "}))},
		{"no company", "company id", errorOf(c.GetCompany(ctx, " "))},
		{"parcels of no company", "company id", errorOf(c.CompanyParcels(ctx, "", CompanyParcelFilters{}))},
		{"no substation", "substation id", errorOf(c.GridSubstation(ctx, ""))},
		{"no map", "map code", errorOf(c.TileJSON(ctx, " "))},
		{"no batch page", "batch id", errorOf(c.GetBatchPage(ctx, "", BatchPageOptions{}))},
		{"no batch file", "batch id", errorOf(c.BatchGeoJSON(ctx, ""))},
	}
	for _, tc := range cases {
		if tc.err == nil || !strings.Contains(tc.err.Error(), tc.want) {
			t.Errorf("%s: %v", tc.name, tc.err)
		}
	}
	if api.count() != 0 {
		t.Fatalf("%d requests", api.count())
	}
}
