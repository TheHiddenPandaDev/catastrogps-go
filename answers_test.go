package catastrogps

import (
	"context"
	"encoding/json"
	"testing"
)

const licensed = `
	"notice": "They have no legal value.",
	"sources": [{"name": "Register", "licence": "CC BY 4.0", "url": "https://example.test/", "dataDate": "2026-11"}],
	"attribution": "Source: official register"`

const inventedSales = `{"reference": "33529000CO0004", "country": "FR", "latitude": 44.5487, "longitude": -1.1666,
	"radius": 1000, "currency": "EUR", "soldHere": {"matches": 0, "sales": []}, "matches": 12,
	"nearby": [{"id": "fr-invented-1", "soldOn": "2025-06-12", "nature": "sale", "propertyType": "house",
		"price": 312000, "pricePerM2": 3000, "areaBasis": "built", "builtArea": 104, "parcels": 1,
		"references": ["33529000CO0001"], "position": "exact", "latitude": 44.5561, "longitude": -1.1534,
		"distance": 412}],
	"statistics": [{"propertyType": "house", "areaBasis": "built", "sales": 10, "medianPrice": 305000,
		"medianPricePerM2": 2950, "lowerQuartilePricePerM2": 2600, "upperQuartilePricePerM2": 3300,
		"years": [{"year": "2025", "sales": 6, "medianPrice": 310000, "medianPricePerM2": 3000,
			"lowerQuartilePricePerM2": 2700, "upperQuartilePricePerM2": 3350}]}],
	"coverage": {"from": "2021-07-01", "to": "2026-06-30", "published": "2026-10-20"},` + licensed + `}`

const officialLandValue = `{"reference": "12050102300744", "country": "DE", "latitude": 52.39451,
	"longitude": 13.03909, "area": 465, "currency": "EUR", "officialValues": [{"id": "DE-BB-00401005", "pricePerM2": 850,
		"date": "2026-01-01", "share": 92, "area": 426, "development": "building_land", "uses": ["residential"],
		"officialUse": "W", "standardPlot": {"floorAreaRatio": "1.4"}}],
	"farmland": {"regionCode": "DE40", "prices": [{"landType": "arable_land", "pricePerHa": 9000, "pricePerM2": 0.9,
		"year": 2024, "level": "region"}], "rents": [{"landType": "arable_land", "rentPerHaPerYear": 130,
		"year": 2024, "level": "country"}]},` + licensed + `}`

const parisPlanning = `{"reference": "75101000AJ0002", "country": "FR", "latitude": 48.86038, "longitude": 2.33854,
	"area": 27227, "landClasses": [{"landClass": "urban", "share": 100}],
	"zones": [{"id": "z4497363", "level": "general_plan", "code": "UG", "landClass": "urban", "share": 65,
		"officialClass": {"code": "U"}, "limits": {"maxFloors": 7, "maxSiteCoverage": 60},
		"plan": {"id": "75056_PLU_20260616", "name": "PLU PARIS"}}],` + licensed + `}`

const dutchBuildings = `{"reference": "ZDK00-A-2605", "country": "NL", "latitude": 52.476123, "longitude": 4.809194,
	"parcelArea": 179, "summary": {"buildings": 1, "notInRegister": 0, "footprint": 56.9, "coveredShare": 31.8,
		"dwellings": 1, "oldestYear": 1906},
	"buildings": [{"id": "0479100000022660", "inRegister": true, "use": "residential", "height": 6.5,
		"yearBuilt": 1906, "footprint": 56.9, "estimates": {"floorsAboveGround": 2, "floorsFrom": "height"},
		"sources": {"height": "NL-3DBAG", "yearBuilt": "NL-BAG"}, "geometry": {"type":"Polygon","coordinates":[]}}],
	"notice": "'estimates' holds what is calculated.", "sources": [{"id": "NL-BAG", "name": "Kadaster",
		"basis": "official", "licence": "CC0 1.0", "url": "https://www.pdok.nl/"}], "attribution": "© Kadaster, BAG"}`

const flatEnergy = `{"reference": "5535601XM7153F", "country": "ES", "summary": {"certificates": 1, "units": 1,
	"energyRating": {"mostFrequent": "E", "best": "E", "worst": "E"}},
	"certificates": [{"energyRating": "E", "use": "flat", "primaryEnergy": 180.5, "unit": {"floor": "01", "door": "B"},
		"linkedBy": "reference"}],
	"notice": "A property without certificates here may still have one.", "sources": [{"name": "Register",
		"licence": "CC BY 4.0", "url": "https://example.test/", "updatedOn": "2026-12-16"}],
	"attribution": "Fuente: registro oficial"}`

const potsdamWeather = `{"reference": "12050102300744", "country": "DE", "latitude": 52.39451, "longitude": 13.03909,
	"from": "2025-07-03", "to": "2025-07-03", "measurements": "available",
	"summary": {"measured": {"maxGustKmh": {"value": 49.3, "date": "2025-07-03", "stationId": "DE-03987", "days": 1}},
		"estimated": {"rainMm": {"value": 0.4, "days": 1}}},
	"days": [{"date": "2025-07-03", "measured": {"maxGustKmh": {"value": 49.3, "stationId": "DE-03987"},
		"rainMm": {"value": 0.5, "stationId": "DE-03987"}}, "estimated": {"rainMm": 0.4}}],
	"stations": [{"id": "DE-03987", "name": "Potsdam", "latitude": 52.3812, "longitude": 13.0622, "altitude": 81,
		"distance": 2157, "rainDay": "from 06:00 UTC of the day to 06:00 UTC of the next day"}],` + licensed + `}`

const magallon = `"id": "es-r1-299-magallon", "country": "ES", "name": "MAGALLON", "latitude": 41.846378,
	"longitude": -1.378845, "voltages": [400, 220, 66, 15], "distance": 338, "capacity": [{"direction": "demand",
		"voltage": 66, "free": 4.3, "unit": "MW", "reserved": false, "faultLimited": false, "dataDate": "2026-11"}]`

const parcelGrid = `{"reference": "50154A50100100", "country": "ES", "latitude": 41.8427524, "longitude": -1.3804716,
	"radius": 15000, "nearest": [{` + magallon + `}], "nearestWithFreeCapacity": {"generation": null,
		"demand": {` + magallon + `}},
	"lines": [{"kind": "line", "voltages": [220], "distance": 0, "crossesParcel": true, "lengthInside": 188}],
	"capacityPublished": true,` + licensed + `}`

const forestPlot = `{"reference": "33529000CO0004", "country": "FR", "areaHa": 22.4695, "areaCheck": "matches",
	"shape": {"polygons": 1, "points": 32, "holesSplit": 0, "crossingsFixed": false},
	"forest": {"signal": "tree_loss_detected", "treeCover2020": {"areaHa": 22.4695, "percent": 100},
		"treeLossSince2021": {"areaHa": 6.6698, "byYear": [{"year": 2022, "areaHa": 6.6698}]}, "lastYear": 2025},
	"geolocation": {"type":"FeatureCollection","features":[]},` + licensed + `}`

const communeLand = `{"reference": "33529000CO0025", "country": "FR", "dataDate": "2026-01-01",
	"companies": [{"id": "213305295", "siren": "213305295", "name": "COMMUNE DE LA TESTE DE BUCH", "legalForm": "COM",
		"type": "municipality", "rights": ["owner"]}],` + licensed + `}`

const zaragozaParcels = `{"country": "ES", "count": 1, "items": [{"reference": "3629401XM7133B", "country": "ES",
	"landType": "urban", "mainUse": "residential", "yearBuilt": 1975, "dwellings": 604, "units": 900,
	"builtArea": 61000, "areaByUse": {"residential": 52000}, "crops": [{"cropCode": "O-", "area": 5000,
	"matched": true}]}], "unitsSpent": 5, "dataDate": "2026-08-14", "attribution": "Source: Catastro, 2026-08-14"}`

const zaragozaCount = `{"country": "ES", "municipalities": 1, "parcels": 1203, "dwellings": 50210,
	"builtArea": 6100000, "unitsForAll": 6015, "attribution": "Source: Catastro, 2026-08-14"}`

const searchFilters = `{"countries": ["ES"], "parameters": ["region"], "mainUses": ["residential"],
	"measures": ["YearBuilt"], "sorts": ["dwellings"], "crops": [{"name": "olive", "useClass": "olive",
	"irrigatedCodes": ["OR"], "otherCodes": ["O-"]}], "unitsPerParcel": 5, "minimumUnits": 5, "maxLimit": 100}`

const parcelsInside = `{"country": "ES", "area": {"shape": "circle", "surface": 11292}, "total": 24, "count": 1,
	"items": [{"reference": "2432103UK2523S", "country": "ES", "latitude": 40.2, "longitude": -5.08,
		"measuredArea": 90.1, "areaInside": 85.8, "shareInside": 95.2, "geometryCut": true,
		"geometry": {"type":"Polygon","coordinates":[]}}], "unitsSpent": 1, "quotaCut": true,` + licensed + `}`

const vineyards = `{"country": "ES", "latitude": 42.46, "longitude": -2.45, "radius": 20000, "matches": 1167,
	"totalAreaHa": 4227.03, "crops": [{"group": "vineyard", "name": "Vineyard", "fields": 1167, "areaHa": 4227.03}],
	"fields": [{"id": "ES-1", "crop": {"group": "vineyard", "name": "Vineyard", "code": "102"}, "year": 2026,
		"areaHa": 3.2, "latitude": 42.4, "longitude": -2.4, "distance": 900, "irrigated": false}],
	"count": 1, "unitsSpent": 1, "notice": "Declared crops.", "sources": [{"name": "FEGA", "licence": "CC BY 4.0",
		"url": "https://example.test/", "territory": "Spain", "year": 2026}], "attribution": "Source: FEGA"}`

const fieldCrops = `{"language": "en", "languages": ["en", "es"], "classes": [{"name": "cereals", "label": "Cereals",
	"crops": [{"name": "wheat", "label": "Wheat"}]}], "coverage": [{"country": "CZ", "territory": "Czechia",
	"organic": true, "irrigated": false, "landUseOnly": true, "name": "LPIS", "licence": "CC BY 4.0",
	"url": "https://example.test/"}]}`

func answering(t *testing.T, data string) *Client {
	t.Helper()
	return newFakeAPI(t, echoData(json.RawMessage(data))).client(t)
}

func must[T any](t *testing.T) func(answer *T, err error) *T {
	return func(answer *T, err error) *T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return answer
	}
}

func check(t *testing.T, conditions map[string]bool) {
	t.Helper()
	for what, holds := range conditions {
		if !holds {
			t.Errorf("wrong %s", what)
		}
	}
}

func TestSalesKeepTheStatisticsTheNoticeAndTheCredit(t *testing.T) {
	c := answering(t, inventedSales)
	sales := must[Sales](t)(c.ParcelSales(context.Background(), "33529000CO0004", "", SalesFilters{}))
	house := sales.Statistics[0]
	check(t, map[string]bool{
		"median":       house.MedianPricePerM2 == 2950 && house.Years[0].MedianPricePerM2 == 3000,
		"year":         house.Years[0].Year == "2025",
		"sale":         *sales.Nearby[0].PricePerM2 == 3000 && *sales.Nearby[0].Distance == 412,
		"partial sale": !sales.Nearby[0].PartialShare,
		"unknown":      sales.Nearby[0].LandArea == nil,
		"sold here":    sales.SoldHere != nil && sales.SoldHere.Matches == 0,
		"coverage":     sales.Coverage.Published == "2026-10-20",
		"credit":       sales.Attribution == "Source: official register" && sales.Sources[0].Licence == "CC BY 4.0",
		"notice":       sales.Notice != "",
	})
}

func TestLandValueGivesTheOfficialValueAndTheFarmlandPrice(t *testing.T) {
	value := must[LandValue](t)(answering(t, officialLandValue).SearchLandValue(context.Background(), potsdam))
	check(t, map[string]bool{
		"official value": value.OfficialValues[0].PricePerM2 == 850,
		"standard plot":  value.OfficialValues[0].StandardPlot.FloorAreaRatio == "1.4",
		"farmland price": value.Farmland.Prices[0].PricePerHa == 9000,
		"farmland rent":  value.Farmland.Rents[0].RentPerHaPerYear == 130,
		"credit":         value.Attribution != "",
	})
}

func TestPlanningGivesEachZoneWithItsLimits(t *testing.T) {
	planning := must[Planning](t)(answering(t, parisPlanning).ParcelPlanning(context.Background(), "75101000AJ0002", ""))
	zone := planning.Zones[0]
	check(t, map[string]bool{
		"limits":         *zone.Limits.MaxFloors == 7 && zone.Limits.MaxHeight == nil,
		"plan":           zone.Plan.Name == "PLU PARIS",
		"official class": zone.OfficialClass.Code == "U",
		"land class":     planning.LandClasses[0].Share == 100,
	})
}

func TestBuildingsSayWhereEachValueComesFrom(t *testing.T) {
	c := answering(t, dutchBuildings)
	answer := must[ParcelBuildings](t)(c.ParcelBuildings(context.Background(), "ZDK00-A-2605", BuildingsOptions{}))
	building := answer.Buildings[0]
	check(t, map[string]bool{
		"register":  *building.InRegister && *answer.Summary.NotInRegister == 0,
		"measured":  *building.Height == 6.5 && building.Sources["height"] == "NL-3DBAG",
		"estimated": *building.Estimates.FloorsAboveGround == 2 && building.FloorsAboveGround == nil,
		"outline":   string(building.Geometry) == `{"type":"Polygon","coordinates":[]}`,
		"source":    answer.Sources[0].Basis == "official" && answer.Sources[0].Licence == "CC0 1.0",
	})
}

func TestEnergyGivesTheRatings(t *testing.T) {
	energy := must[Energy](t)(answering(t, flatEnergy).ParcelEnergy(context.Background(), "5535601XM7153F", ""))
	check(t, map[string]bool{
		"summary":     energy.Summary.EnergyRating.MostFrequent == "E" && energy.Summary.EmissionsRating == nil,
		"certificate": *energy.Certificates[0].PrimaryEnergy == 180.5 && energy.Certificates[0].Unit.Door == "B",
		"source":      energy.Sources[0].UpdatedOn == "2026-12-16",
	})
}

func TestWeatherKeepsMeasuredAndEstimatedApart(t *testing.T) {
	c := answering(t, potsdamWeather)
	weather := must[Weather](t)(c.ParcelWeather(context.Background(), "12050102300744", "DE", Day("2025-07-03")))
	day := weather.Days[0]
	check(t, map[string]bool{
		"measured":    day.Measured.MaxGustKmh.Value == 49.3 && day.Measured.RainMM.Value == 0.5,
		"estimated":   *day.Estimated.RainMM == 0.4 && day.Estimated.MaxWindKmh == nil,
		"no snow":     day.Measured.SnowDepthCm == nil,
		"station":     weather.Stations[0].Distance == 2157 && *weather.Stations[0].Altitude == 81,
		"summary":     weather.Summary.Measured.MaxGustKmh.StationID == "DE-03987",
		"measurement": weather.Measurements == "available",
	})
}

func TestGridTellsNoCapacityFromAnUnknownOne(t *testing.T) {
	c := answering(t, parcelGrid)
	grid := must[ParcelGrid](t)(c.ParcelGrid(context.Background(), "50154A50100100", GridOptions{}))
	check(t, map[string]bool{
		"nearest":       grid.Nearest[0].Name == "MAGALLON" && *grid.Nearest[0].Distance == 338,
		"free":          grid.Nearest[0].Capacity[0].Free == 4.3 && grid.Nearest[0].Capacity[0].Occupied == nil,
		"no generation": grid.NearestWithFreeCapacity.Generation == nil,
		"demand":        grid.NearestWithFreeCapacity.Demand.ID == "es-r1-299-magallon",
		"line":          grid.Lines[0].CrossesParcel && *grid.Lines[0].LengthInside == 188,
		"published":     grid.CapacityPublished && grid.Sources[0].DataDate == "2026-11",
	})
}

func TestSubstationsAndRegions(t *testing.T) {
	ctx := context.Background()
	page := must[GridSubstationPage](t)(answering(t, `{"items": [{`+magallon+`}], "count": 1,
		"capacityPublished": true,`+licensed+`}`).GridSubstations(ctx, SubstationSearch{Country: "ES"}))
	detail := must[GridSubstationDetail](t)(answering(t, `{`+magallon+`, "capacityPublished": true, "history":
		[{"dataDate": "2026-10", "direction": "demand", "voltage": 66, "unit": "MW", "free": 5.1}],`+licensed+`}`).
		GridSubstation(ctx, "es-r1-299-magallon"))
	room := `"substations": 122, "generation": {"substations": 81, "free": 10652.2},
		"demand": {"substations": 38, "free": 654.8}`
	ranking := must[GridRegionRanking](t)(answering(t, `{"country": "ES", "unit": "MW", "capacityPublished": true,
		"items": [{"code": "08", "name": "Barcelona",`+room+`, "operators": [{"name": "E-DISTRIBUCIÓN",`+room+`}]}],`+
		licensed+`}`).GridRegions(ctx, ""))
	check(t, map[string]bool{
		"page":     page.Count == 1 && page.Items[0].Voltages[0] == 400,
		"detail":   detail.Name == "MAGALLON" && detail.History[0].Free == 5.1,
		"region":   ranking.Items[0].Name == "Barcelona" && ranking.Items[0].Generation.Free == 10652.2,
		"operator": ranking.Items[0].Operators[0].Name == "E-DISTRIBUCIÓN",
	})
}

func TestEUDRPlotGivesTheSignalAndTheFile(t *testing.T) {
	plot := must[EUDRPlot](t)(answering(t, forestPlot).EUDRPlot(context.Background(), "33529000CO0004", EUDROptions{}))
	check(t, map[string]bool{
		"signal":        plot.Forest.Signal == "tree_loss_detected" && plot.Forest.TreeLossSince2021.ByYear[0].Year == 2022,
		"area":          plot.AreaHa == 22.4695 && plot.OfficialAreaHa == nil && plot.AreaCheck == "matches",
		"file":          string(plot.Geolocation) == `{"type":"FeatureCollection","features":[]}`,
		"credit of all": plot.Attribution != "" && plot.Sources[0].Name == "Register",
	})
}

func TestTheFilesComeAsTheyAre(t *testing.T) {
	file := `{"type":"FeatureCollection","features":[]}`
	ctx := context.Background()
	fields := FieldSearch{Country: "ES", Circle: &rioja}
	files := map[string]func(c *Client) ([]byte, error){
		"EUDR": func(c *Client) ([]byte, error) { return c.EUDRGeoJSON(ctx, "33529000CO0004", EUDROptions{}) },
		"area": func(c *Client) ([]byte, error) {
			return c.SearchAreaGeoJSON(ctx, AreaSearch{Country: "ES", BBox: &farmBox})
		},
		"fields": func(c *Client) ([]byte, error) { return c.SearchFieldsGeoJSON(ctx, fields) },
		"batch":  func(c *Client) ([]byte, error) { return c.BatchGeoJSON(ctx, "b1") },
	}
	for name, download := range files {
		content, err := download(newFakeAPI(t, sendText(file)).client(t))
		if err != nil || string(content) != file {
			t.Errorf("%s: %q, %v", name, content, err)
		}
	}
}

func TestCompaniesOfAParcelAndLandOfACompany(t *testing.T) {
	ctx := context.Background()
	holders := must[ParcelCompanies](t)(answering(t, communeLand).ParcelCompanies(ctx, "33529000CO0025", ""))
	commune := `{"id": "213305295", "siren": "213305295", "name": "COMMUNE DE LA TESTE DE BUCH", "legalForm": "COM",
		"type": "municipality", "parcels": 1101, "area": 7173238, "ownedParcels": 1098, "ownedArea": 7169358,
		"departments": [{"code": "33", "parcels": 1101, "area": 7173238}]}`
	company := must[CompanyDetail](t)(answering(t, `{"country": "FR", "dataDate": "2026-01-01", "company": `+commune+`,`+
		licensed+`}`).GetCompany(ctx, "213305295"))
	land := must[CompanyParcelPage](t)(answering(t, `{"country": "FR", "dataDate": "2026-01-01", "company": `+commune+`,
		"items": [{"reference": "33529000CO0025", "municipalityCode": "33529", "area": 50160, "rights": ["owner"]}],
		"count": 1, "unitsSpent": 1, "quotaCut": true,`+licensed+`}`).
		CompanyParcels(ctx, "213305295", CompanyParcelFilters{}))
	check(t, map[string]bool{
		"holder":     holders.Companies[0].Rights[0] == "owner" && holders.Companies[0].SIREN == "213305295",
		"date":       holders.DataDate == "2026-01-01",
		"department": company.Company.Departments[0].Code == "33" && company.Company.OwnedParcels == 1098,
		"land":       land.Company.Name == company.Company.Name && *land.Items[0].Area == 50160,
		"quota cut":  land.QuotaCut && land.UnitsSpent == 1,
	})
}

func TestParcelSearchCountAndFilters(t *testing.T) {
	ctx := context.Background()
	page := must[ParcelSearchPage](t)(answering(t, zaragozaParcels).SearchParcels(ctx, ParcelSearch{}))
	count := must[ParcelSearchCount](t)(answering(t, zaragozaCount).CountParcels(ctx, ParcelFilters{}))
	filters := must[SearchFilters](t)(answering(t, searchFilters).SearchFilters(ctx))
	check(t, map[string]bool{
		"parcel":       page.Items[0].Dwellings == 604 && *page.Items[0].YearBuilt == 1975,
		"area by use":  page.Items[0].AreaByUse["residential"] == 52000,
		"matched crop": page.Items[0].Crops[0].Matched && page.UnitsSpent == 5,
		"whole page":   !page.QuotaCut && page.NextCursor == "",
		"count":        count.Parcels == 1203 && count.UnitsForAll == 6015 && count.CropArea == nil,
		"filters":      filters.Crops[0].OtherCodes[0] == "O-" && filters.UnitsPerParcel == 5,
	})
}

func TestParcelsInsideAnAreaAndFieldsOfACrop(t *testing.T) {
	ctx := context.Background()
	inside := must[ParcelsInArea](t)(answering(t, parcelsInside).
		SearchArea(ctx, AreaSearch{Country: "ES", BBox: &farmBox}))
	fields := must[CropFieldPage](t)(answering(t, vineyards).
		SearchFields(ctx, FieldSearch{Country: "ES", Circle: &rioja}))
	crops := must[FieldCrops](t)(answering(t, fieldCrops).FieldCrops(ctx, "en"))
	check(t, map[string]bool{
		"total":        inside.Total == 24 && inside.Area.Surface == 11292 && inside.QuotaCut,
		"share":        *inside.Items[0].ShareInside == 95.2 && inside.Items[0].GeometryCut,
		"outline":      string(inside.Items[0].Geometry) == `{"type":"Polygon","coordinates":[]}`,
		"field":        fields.Fields[0].Crop.Code == "102" && !*fields.Fields[0].Irrigated,
		"no organic":   fields.Fields[0].Organic == nil && !fields.LandUseOnly,
		"totals":       fields.Matches == 1167 && fields.Crops[0].AreaHa == 4227.03,
		"field credit": fields.Sources[0].Territory == "Spain" && fields.Attribution == "Source: FEGA",
		"crop names":   crops.Classes[0].Crops[0].Label == "Wheat" && crops.Coverage[0].LandUseOnly,
	})
}

func TestTheAnswersThatAlreadyExistedCarryTheirNewFields(t *testing.T) {
	ctx := context.Background()
	solar := must[SolarEstimate](t)(answering(t, `{"available": true, "potentialKw": 42.5, "mounting": "ground",
		"economics": {"electricityPriceEurKwh": 0.18}}`).Solar(ctx, "R", "AT"))
	score := must[Score](t)(answering(t, `{"score": 40, "cappedByFloodRisk": true}`).Score(ctx, "R", "AT"))
	market := must[Market](t)(answering(t, `{"available": true, "priceNote": "Not a valuation.", "cropPrices": [
		{"cropGroup": "vineyard", "landUseCodes": ["VI"], "basis": "sigpac_enclosures", "areaHa": 1.2,
		"pricePerHaEur": 21000, "level": "province_median", "period": "2024", "authority": "MAPA",
		"statistic": "median"}]}`).Market(ctx, "R", "ES"))
	address := must[AddressMatch](t)(answering(t, `{"reference": "R", "cadastreAddress": "CL MAYOR 1"}`).
		FindByAddress(ctx, "Calle Mayor 1"))
	check(t, map[string]bool{
		"solar":   *solar.PotentialKW == 42.5 && solar.Mounting == "ground",
		"tariff":  *solar.Economics.ElectricityPriceEURKWh == 0.18,
		"score":   score.CappedByFloodRisk,
		"market":  market.CropPrices[0].PricePerHaEUR == 21000 && market.CropPrices[0].SalesCount == nil,
		"note":    market.PriceNote == "Not a valuation.",
		"address": address.CadastreAddress == "CL MAYOR 1",
	})
}
