# catastrogps (Go)

Official Go client for the [Catastro GPS API](https://www.catastrogps.es/developers): the official cadastre of **25 European countries, and partial in Sweden and Scotland**, with one API key, by cadastral reference or by coordinates. Standard library only, Go 1.21+.

- Parcel by **official cadastral reference** or by **coordinates**, country detected for you.
- **Address search** with ranked candidates, and the **risks** of the parcel at an address.
- **Find parcels**: by use, year, dwellings, areas or crop in Spain, every parcel inside an area, the fields of a crop, or the land of a company in France.
- **Prices**: real sales nearby with medians per m², official land values and farmland prices.
- **What stands there and what may be built**: buildings, planning zones, energy certificates and the building permits of France.
- **Weather** of any past day, what was **grown** each year, the **electricity grid** with its free capacity, and the **EUDR** file of a plot with its tree-loss screening.
- Every **unit (dwelling, shop, garage) of a Spanish finca**, paginated and with `ETag` re-imports that cost nothing when nothing changed.
- **Terrain** (Copernicus DEM relief, Natura 2000 and national protected areas, ERA5-Land climate normals) and **ground motion** (Copernicus EGMS, mm/year).
- **Subparcels**: what grows on each part of the parcel (Spain with the foral territories, AT, DE, CZ, NL, FR, PT, SE, FI, BE, IE, SI, EE, GR), with crop names in 10 languages and a free crop catalogue.
- **SIGPAC**: every SIGPAC enclosure (recinto) of a Spanish parcel with land use, irrigation, slope, CAP eligibility, incidents and outline, also as a GeoJSON download.
- **Neighbours** of a parcel, and the Spanish provinces, municipalities and streets the address search expects.
- Outline, solar, agriculture, market, score, value history, comparison, KML / GPX exports and **parcel maps** for the browser.
- **Batches** of up to 1,000 parcels, by reference or by address, with 19 layers.
- Monthly quota, prepaid overage balance and per-minute limit read from every response.

**Free tier: 25 calls a month, forever. Failed lookups are not charged.** Get a key at [catastrogps.es/developers](https://www.catastrogps.es/developers).

## Install

```bash
go get github.com/TheHiddenPandaDev/catastrogps-go/v2
```

There are also official clients for [Python](https://pypi.org/project/catastrogps/) and [JavaScript](https://www.npmjs.com/package/catastrogps), and an [MCP server](https://github.com/TheHiddenPandaDev/catastro_gps_mcp) for AI assistants.

## Quick start

```go
import catastrogps "github.com/TheHiddenPandaDev/catastrogps-go/v2"

client, err := catastrogps.New(os.Getenv("CATASTROGPS_API_KEY"))
if err != nil {
	log.Fatal(err)
}
parcel, err := client.GetParcel(ctx, "9872023VH5797S0001WX", "")
fmt.Println(parcel.Municipality, parcel.ParcelArea, parcel.Latitude, parcel.Longitude)
```

`New("")` reads `CATASTROGPS_API_KEY`. Options: `WithBaseURL` (default `https://api.parcelgps.com`; every path is under `/v1`), `WithTimeout` (30 s; official cadastres can be slow), `WithHTTPClient`, `WithMaxRetries` (2).

## Methods

`country` is optional with a reference (`""` = detected), except in `EUDRPlot` and `EUDRGeoJSON` outside Spain and in `ParcelSales` for Latvia and Poland. A `Point`, `SearchArea` and `SearchFields` always need it. Optional numbers and yes/no filters are pointers: `Ptr(false)`, `Ptr(0.0)`. Measures take a `Range`: `AtLeast(20)`, `AtMost(1979)`, `Between(60, 200)`.

| Method | Endpoint | Notes |
|--------|----------|-------|
| `GetParcel(ctx, ref, country)` | `GET /v1/parcels/{ref}` | A 20-character Spanish reference returns that unit; `SubparcelCount` and `CropSummary` |
| `GetParcelWith(ctx, ref, ParcelOptions{Country, Lang})` | same | `Lang` names the crops in `CropSummary` |
| `Subparcels(ctx, ref, ParcelOptions{Country, Lang})` | `GET /v1/parcels/{ref}/subparcels` | `CropCode`, `Crop`, `CropOriginal`, `Kind`, `UseClass`, area, outline. 1 unit, 0 when there are none; 503 `SUB_001` is free |
| `SIGPAC(ctx, ref, ParcelOptions{Country, Lang})` | `GET /v1/parcels/{ref}/sigpac` | ES, PV, NA. Enclosures with `LandUseCode`, `LandUse`, `AreaHa`, `IrrigationPct`, `MeanSlopePct`, `PastureEligibilityPct`, `Incidents`, outline. 1 unit, 0 when there are none; 503 `SIG_001` is free |
| `SIGPACGeoJSON(ctx, ref, ParcelOptions{Country, Lang})` | `GET /v1/parcels/{ref}/sigpac?format=geojson` | The same as a GeoJSON FeatureCollection (`[]byte`) |
| `Neighbors(ctx, ref, country)` | `GET /v1/parcels/{ref}/neighbors` | Up to 60 adjoining parcels with their centre; `Supported: false` (free) where not available |
| `Provinces(ctx)`, `Municipalities(ctx, region)`, `Streets(ctx, region, municipality, name)` | `GET /v1/locations/...` | Spain (common territory); the names `FindByAddress` expects |
| `CropCatalog(ctx, lang)` | `GET /v1/reference/crops` | Every `CropCode` with its name in 10 languages; free, no key: `NewPublic().CropCatalog(ctx, "en")` |
| `ParcelAt(ctx, lat, lng, country)` | `GET /v1/search/coordinates` | WGS84 |
| `SearchAddressCandidates(ctx, AddressQuery{...})` | `GET /v1/search/address/candidates` | `Country` ES by default. All but SE and HR; in the United Kingdom, Scotland only. `IfNoneMatch` for a free 304 |
| `FindByAddress(ctx, address)` | `POST /v1/search/address/parse` | Spain only, asks the Catastro live; prefer the candidates search |
| `UnitsPage(ctx, ref14, UnitsPageOptions{...})` | `GET /v1/parcels/{ref14}/units` | One page (200 units) with its `ETag` and `Quota` |
| `Units(ctx, ref14, UnitsOptions{...})` | same | Follows `nextCursor`; with `Previous`, unchanged pages come back as 304 and are reused (`Changed`) |
| `Geometry(ctx, ref, country)` | `GET /v1/parcels/{ref}/polygon` | GeoJSON, centroid, area |
| `Terrain(ctx, ref, LocatedOptions{...})` | `GET /v1/parcels/{ref}/terrain` | Relief, protected areas, climate |
| `GroundMotion(ctx, ref, LocatedOptions{...})` | `GET /v1/parcels/{ref}/ground-motion` | EGMS 2020-2024 |
| `Solar(ctx, ref, country)`, `Score(ctx, ref, country)` | `/solar`, `/score` | Every country served by reference |
| `Agriculture(ctx, ref, country)` | `/agriculture` | ES, PV, NA, PT, FR, IT, DE, AT, NL, CZ, PL |
| `Market(ctx, ref, country)` | `/market` | **Developer plan and above.** Rural land of ES, PV and NA: price per hectare by crop (`CropPrices`) and the official farmland price of the province (`ZonePrices`). Urban parcels and land without a price answer `422 MKT_001`, free |
| `ValueHistory(ctx, ref, country)` | `/value-history` | **Developer.** ES, PV, NA, PT, FR, IT, DE, AT. Snapshots recorded since the parcel was first looked up |
| `ParcelSales(ctx, ref, country, SalesFilters{...})`, `ParcelSalesPages(...)`, `SearchSales(ctx, Point{...}, SalesFilters{...})`, `SearchSalesPages(...)` | `GET /v1/parcels/{ref}/sales`, `GET /v1/search/sales` | **Developer.** Real sales with their price, and medians and quartiles per m² by kind and year: France (since July 2021, without Bas-Rhin, Haut-Rhin, Moselle and Mayotte), Latvia (since 2016) and Poland (since July 2021). 1 unit per page |
| `ParcelLandValue(ctx, ref, country)`, `SearchLandValue(ctx, Point{...})` | `GET /v1/parcels/{ref}/land-value`, `GET /v1/search/land-value` | **Developer.** Germany: the official land value (Bodenrichtwert) of each price zone, in nine states. AT, BE, BG, CZ, DK, EE, ES, FI, FR, GR, HR, IE, IT, LT, LU, LV, NL, NO, PL, PT, SE, SI, SK, PV and NA: farmland price and rent of the region |
| `ParcelPlanning(ctx, ref, country)`, `SearchPlanning(ctx, Point{...})` | `GET /v1/parcels/{ref}/planning`, `GET /v1/search/planning` | **Startup plan and above.** Planning zones, share of the parcel in each one, use, limits and plan: AT, BE, CY, CZ, DE, DK, EE, ES, FI, FR, IE, IT, LT, LU, LV, NL, PV, NA. Some of them in part: see the [coverage](https://www.parcelgps.com/en/api/docs) |
| `ParcelBuildings(ctx, ref, BuildingsOptions{Country, Geometry})` | `GET /v1/parcels/{ref}/buildings` | **Startup.** Buildings with outline, height, floors, year, use and dwellings, from the official register where there is one and from open maps in the rest; `Sources` says where each value comes from |
| `ParcelEnergy(ctx, ref, country)` | `GET /v1/parcels/{ref}/energy` | **Startup.** Energy certificates: France, Latvia, Piedmont in Italy, twelve regions of Spain, the Basque Country and Navarre |
| `ParcelWeather(ctx, ref, country, Day(date))` or `Period(from, to)`, `SearchWeather(ctx, Point{...}, days)` | `GET /v1/parcels/{ref}/weather`, `GET /v1/search/weather` | **Startup.** Rain, gust, temperatures and snow of any finished day since 1981, up to 31 days per call. `Measured` comes from official stations, `Estimated` from a model |
| `ParcelCropHistory(ctx, ref, CropHistoryOptions{Country, From, To, Language})` | `GET /v1/parcels/{ref}/crop-history` | **Growth.** What was declared on the parcel for the CAP aid, year by year: AT, BE (Wallonia), FR and SE since 2015, FI since 2021, PT since 2023. 1 unit, whatever the years |
| `ParcelBuildingPermits(ctx, ref, country, PermitFilters{...})`, `ParcelBuildingPermitPages(...)`, `SearchBuildingPermits(ctx, Point{...}, PermitFilters{...})`, `SearchBuildingPermitPages(...)` | `GET /v1/parcels/{ref}/building-permits`, `GET /v1/search/building-permits` | **Growth.** France: permits granted since 2013 (new homes and floor area, demolitions, land development) on the parcel and around it, with the company that asked for each one, and totals by type, status, use and year. About a quarter are placed at the centre of their cadastral section (`approximate`). These data must not be used to identify private people. 1 unit per page |
| `ParcelGrid(ctx, ref, GridOptions{...})`, `GridSubstations(ctx, SubstationSearch{...})`, `GridSubstationPages(...)`, `GridSubstation(ctx, id)`, `GridRegions(ctx, country)` | `GET /v1/parcels/{ref}/grid`, `/v1/grid/...` | **Growth.** Substations and lines of 30 kV or more in every covered country; free connection capacity in Spain and Denmark |
| `EUDRPlot(ctx, ref, EUDROptions{...})`, `EUDRGeoJSON(...)` | `GET /v1/parcels/{ref}/eudr` | **Growth.** Geolocation file for the EU deforestation regulation and tree loss since 2021. A satellite screening, not a legal assessment. Set `Country` outside Spain. 5 units |
| `ParcelCompanies(ctx, ref, country)`, `SearchCompanies(ctx, CompanySearch{...})`, `SearchCompanyPages(...)`, `GetCompany(ctx, id)`, `CompanyParcels(ctx, id, CompanyParcelFilters{...})`, `CompanyParcelPages(...)`, `SearchCompanyParcels(ctx, CompanyParcelSearch{...})`, `SearchCompanyParcelPages(...)` | `GET /v1/parcels/{ref}/companies`, `/v1/companies...`, `GET /v1/search/company-parcels` | **Growth.** France: companies, associations and public bodies with a right on the land. Never people. 1 unit per parcel listed |
| `SearchParcels(ctx, ParcelSearch{...})`, `SearchParcelPages(...)`, `CountParcels(ctx, ParcelFilters{...})`, `SearchFilters(ctx)` | `GET /v1/search/parcels`, `/v1/search/parcels/count`, `/v1/reference/search-filters` | **Growth.** Spain (common territory). 5 units per parcel returned, 1 per count; the list of filters is free |
| `SearchArea(ctx, AreaSearch{...})`, `SearchAreaPages(...)`, `SearchAreaGeoJSON(...)` | `GET /v1/search/area` | **Growth.** Every parcel inside a `Circle`, `BBox` or `Polygon` of up to 10 km²: AT, DE (North Rhine-Westphalia and Brandenburg), ES, PV, NA, FR, HR, IE, IT, LU, LV, PT. 1 unit per parcel returned |
| `SearchFields(ctx, FieldSearch{...})`, `SearchFieldPages(...)`, `SearchFieldsGeoJSON(...)`, `FieldCrops(ctx, lang)` | `GET /v1/search/fields`, `GET /v1/reference/field-crops` | **Growth.** Fields by declared crop: AT, BE, BG, CZ (land use), DE (six states), DK, ES, FI, FR, IE, LV, NL, PL, PT, SE, SI, SK. 1 unit per field, 1 for the totals alone with `TotalsOnly`; the list of crops is free |
| `ParcelMaps(ctx)`, `TileJSON(ctx, code)`, `TileJSONURL(code, mapKey)`, `TileURL(code, mapKey)`, `TileURLAt(code, mapKey, Tile{Z, X, Y})` | `GET /v1/tiles`, `GET /v1/tiles/{map}` | **Startup** (the list is free, without a key). [Parcel maps](#parcel-maps) for your website |
| `Compare(ctx, []CompareItem{...})` | `POST /v1/parcels/compare` | 2 or 3 parcels in ES, PT, FR, IT, DE; one quota unit per parcel found |
| `Export(ctx, ref, ExportKML\|ExportGPX, country)` | `GET /v1/export/{format}` | Returns the file bytes |
| `Resolve(ctx, text, hint)` | `GET /v1/resolve` | Which country a reference or text belongs to; free |
| `ParcelNotices(ctx, ref, limit)` | `GET /v1/parcels/{ref}/notices` | **Startup plan and above.** Official notices that cite the parcel, 19 countries |
| `SearchNotices(ctx, NoticeSearch{...})` | `GET /v1/notices` | **Startup.** Filters by country, municipality, kind, dates, `HasParcels`; page with `NextCursor` |
| `ParcelChanges(ctx, ref, country, since)` | `GET /v1/parcels/{ref}/changes` | **Startup.** ES only (surface, use, outline); `Monitored` says whether we keep snapshots |
| `ReportLayer(ctx, ref, ReportLayerRisks\|Water\|Soil\|Protections\|Services, country)` | `GET /v1/parcels/{ref}/{layer}` | **Startup.** Level and one sentence per item; limited in different parcels per month (Startup 2,000, Growth 10,000); show `Attribution` ("Source: Catastro GPS") |
| `SearchRisks(ctx, address, country)` | `GET /v1/search/risks` | **Startup plan and above.** The risks of the parcel at an exact address, each with a level and one sentence: flood, wildfire, earthquake, drought, heat and more, as they are today, not a forecast. Same monthly limit as `ReportLayer`. 24 countries (`ExactAddressCountryCodes`): AT, BE, BG, CY, CZ, DE, DK, EE, ES, FI, FR, GR, IE, IS, IT, LT, LU, LV, NL, NO, PL, PT, SI, SK; `ES` also finds the Basque Country and Navarre |
| `SubmitBatch(ctx, BatchRequest{...})`, `GetBatch(ctx, id)`, `GetBatchPage(ctx, id, BatchPageOptions{Cursor, Limit})`, `BatchPages(...)`, `WaitBatch(ctx, id, every)`, `BatchCSV(ctx, id)`, `BatchGeoJSON(ctx, id)` | `POST /v1/batch`, `GET /v1/batch/{id}` | **Startup.** Up to 1,000 references or addresses and 19 layers; `grid`, `crop-history`, `building-permits`, `eudr` and `companies` need Growth. The units are set aside when it is accepted and what finds nothing comes back at the end; reading is free. See [Batches](#batches) |
| `CreateWatchlist`, `ListWatchlists`, `GetWatchlist`, `DeleteWatchlist`, `AddWatchlistParcels`, `ListWatchlistParcels`, `RemoveWatchlistParcel` | `/v1/watchlists...` | **Growth plan and above.** Up to 10,000 references per call and 50,000 watched parcels per organisation |
| `CreateWatchZone`, `ListWatchZones`, `GetWatchZone`, `DeleteWatchZone` | `/v1/watch-zones...` | **Growth.** GeoJSON polygon up to 2,500 km² or up to 500 municipality codes; up to 100 zones |
| `ListEvents(ctx, EventQuery{...})` | `GET /v1/events` | **Growth.** Free. `notice.published`, `opportunity.published`, `parcel.changed`, `hazard.fire`, `hazard.flood` |
| `CreateWebhook`, `ListWebhooks`, `GetWebhook`, `DeleteWebhook`, `TestWebhook`, `WebhookDeliveries` | `/v1/webhooks...` | **Growth.** Signed deliveries, retried for 12 hours; verify them with `VerifyWebhookSignature` |
| `GetBranding`, `SetBranding(BrandingRequest)`, `UploadLogo(data, contentType)`, `DeleteLogo` | `/v1/branding`, `/v1/branding/logo` | **Growth.** Your name, colour, contact and logo (PNG or SVG, up to 512 KB) replace ours in the report; data-source attributions stay |
| `CreateReport(ref, ReportRequest{Branding, Language, Country, IdempotencyKey})`, `GetReport`, `ListReports`, `WaitReport` | `POST /v1/parcels/{ref}/report`, `/v1/reports...` | **Growth.** Full parcel report as a PDF in 29 languages (`ReportLanguages`), whatever the country of the parcel; 19.95 EUR + VAT per report from the prepaid balance; failed reports are refunded; `ErrInsufficientBalance` on 402. The SDK sends an `Idempotency-Key` (yours or a generated one) so retries never charge twice |

Verify a webhook delivery before trusting it:

```go
body, _ := io.ReadAll(r.Body)
event, err := catastrogps.VerifyWebhookSignature(body, r.Header.Get(catastrogps.SignatureHeader),
	r.Header.Get(catastrogps.TimestampHeader), secret, time.Now(), catastrogps.DefaultSignatureTolerance)
if err != nil {
	http.Error(w, "invalid signature", http.StatusUnauthorized)
	return
}
fmt.Println(event.Type, string(event.Data))
```

`Terrain` and `GroundMotion` need `Lat` and `Lng` (the `Latitude`/`Longitude` of `GetParcel` or `ParcelAt`) when the reference alone cannot locate the parcel:

```go
lat, lng := 50.848139, 4.353613
t, err := client.Terrain(ctx, "21004B0123/00A000", catastrogps.LocatedOptions{Country: "BE", Lat: &lat, Lng: &lng})
```

## Searches with pages

Each search has two methods: one gives a page, the other (`...Pages`) gives a `Pager` that follows `NextCursor`.

```go
oldBlocks := catastrogps.ParcelFilters{
	Municipality: "Zaragoza", MainUses: []string{"residential"},
	YearBuilt: catastrogps.AtMost(1979), Dwellings: catastrogps.AtLeast(20),
}
count, err := client.CountParcels(ctx, oldBlocks)
fmt.Println(count.Parcels, count.UnitsForAll)

pages := client.SearchParcelPages(catastrogps.ParcelSearch{ParcelFilters: oldBlocks, Sort: "dwellings", Limit: 100})
for pages.Next(ctx) {
	for _, parcel := range pages.Page().Items {
		fmt.Println(parcel.Reference, parcel.Address, parcel.Dwellings)
	}
}
if err := pages.Err(); err != nil {
	log.Fatal(err)
}
```

A pager gives whole pages, because each page has its own totals, credit and cost. A page is charged when it is read: leave the loop when you have enough. When the units run out in the middle, that page comes with `QuotaCut` and the next one ends the loop with `ErrQuotaExceeded` in `Err()`.

## Prices

The sales in this example are invented.

```go
sales, err := client.ParcelSales(ctx, "33529000CO0004", "FR", catastrogps.SalesFilters{
	PropertyTypes: []string{"house"}, From: "2024", Radius: 1000,
})
fmt.Println(sales.Nearby[0].Price, sales.Statistics[0].MedianPricePerM2, sales.Notice)

land, err := client.ParcelLandValue(ctx, "12050102300744", "DE")
fmt.Println(land.OfficialValues[0].PricePerM2, land.OfficialValues[0].Share)

farmland, err := client.SearchLandValue(ctx, catastrogps.Point{Country: "ES", Lat: 41.83, Lng: -1.46})
fmt.Println(farmland.Farmland.Prices[0].PricePerHa)
```

French law forbids using the French sales to identify people and letting search engines index them: keep the pages where you show them out of search engines.

## What is on the land

```go
built, err := client.ParcelBuildings(ctx, "3038303UK2533N", catastrogps.BuildingsOptions{Country: "ES"})
certificates, err := client.ParcelEnergy(ctx, "5535601XM7153F", "ES")
zones, err := client.SearchPlanning(ctx, catastrogps.Point{Country: "DK", Lat: 56.1629, Lng: 10.2039})

storm, err := client.ParcelWeather(ctx, "12050102300744", "DE", catastrogps.Day("2025-07-03"))
if gust := storm.Days[0].Measured.MaxGustKmh; gust != nil {
	fmt.Println(gust.Value, storm.Stations[0].Distance)
}

grid, err := client.ParcelGrid(ctx, "50154A50100100", catastrogps.GridOptions{MinFreeCapacity: catastrogps.Ptr(5.0)})
if free := grid.NearestWithFreeCapacity.Generation; free != nil {
	fmt.Println(free.Name, *free.Distance)
}

plot, err := client.EUDRPlot(ctx, "33529000CO0004", catastrogps.EUDROptions{Country: "FR"})
fmt.Println(plot.Forest.Signal)
file, err := client.EUDRGeoJSON(ctx, "33529000CO0004", catastrogps.EUDROptions{Country: "FR", ProducerName: "Exemple"})

holders, err := client.ParcelCompanies(ctx, "33529000CO0025", "FR")
commune, err := client.GetCompany(ctx, "213305295")

vineyards, err := client.SearchFields(ctx, catastrogps.FieldSearch{
	Country: "ES", Circle: &catastrogps.Circle{Lat: 42.46, Lng: -2.45, Radius: 20000},
	Crops: []string{"vineyard"}, AreaHa: catastrogps.AtLeast(2),
})
fmt.Println(vineyards.Matches, vineyards.TotalAreaHa)

inside, err := client.SearchArea(ctx, catastrogps.AreaSearch{
	Country: "FR", BBox: &catastrogps.BBox{West: 4.834, South: 45.763, East: 4.837, North: 45.765},
})
fmt.Println(inside.Total)
```

## Show the credit and the notice

Every answer carries `Attribution`: **whoever shows the data must show it next to them**. The new answers also bring `Sources`, with the name, licence and address of each one, and `Notice`, which says what the data are not: a certificate, a valuation or a legal assessment.

## Parcel maps

`TileJSONURL` and `TileURL` build the address that MapLibre, Mapbox, Leaflet or OpenLayers takes in the browser. They need no secret key:

```go
address, err := catastrogps.NewPublic().TileJSONURL("FR", mapKey)
```

Create a map key (`pk_map_...`) in the developer portal and write your domains in it. A map key is seen in the page, so it only opens the maps, and only from those domains. Both functions refuse any other key: a secret key never goes in a page. `ParcelMaps(ctx)` says which maps there are, vector or image, and their credit line. The map library asks for the tiles; one unit pays for 100 tiles with parcels.

## Batches

```go
job, err := client.SubmitBatch(ctx, catastrogps.BatchRequest{
	References: []string{"12050102300744"},
	DetailedReferences: []catastrogps.BatchReference{
		{Reference: "33529000CO0004", Country: "FR", ProducerName: "Scierie de l'Exemple", ProductionPlace: "Les Pins"},
		{Reference: "9872023VH5797S", Days: catastrogps.Day("2026-06-14")},
	},
	Layers: []string{catastrogps.LayerParcel, catastrogps.LayerWeather, catastrogps.LayerEUDR},
	Days:   catastrogps.Day("2025-07-03"),
})

batch, err := client.WaitBatch(ctx, job.ID, 0)
fmt.Println(batch.Succeeded, batch.Summary)

var weather catastrogps.Weather
err = json.Unmarshal(batch.Results[0].Layers[catastrogps.LayerWeather], &weather)

declaration, err := client.BatchGeoJSON(ctx, job.ID)
```

A row can also be a postal address, with its country next to it or for the whole batch:

```go
job, err := client.SubmitBatch(ctx, catastrogps.BatchRequest{
	DetailedReferences: []catastrogps.BatchReference{
		{Address: "Calle Gran Vía 31, Madrid", Country: "ES"},
		{Address: "Damrak 1, 1012 LG Amsterdam", Country: "NL"},
	},
	Layers: []string{catastrogps.LayerParcel, catastrogps.ReportLayerRisks},
})
```

Each result has the official address that was found in `MatchedAddress`. It needs the exact house number: a row without a parcel is `not_found`, is not charged and brings the closest addresses in `SimilarAddresses`. Address search works in 24 countries (`ExactAddressCountryCodes`).

The layers are in `BatchLayers`: `parcel`, `risks`, `water`, `soil`, `protections`, `services`, `grid`, `planning`, `land-value`, `sales`, `buildings`, `energy`, `weather`, `eudr`, `companies`, `notices`, `changes`, `crop-history` and `building-permits`: 1 unit each, `eudr` 5. `weather` needs a day (`Day`, or `Period`) for the whole batch or in each reference. The references with details go after the plain ones. Large batches come in pages: `WaitBatch` reads them all and gives you every result, and `BatchPages` gives them one by one. `BatchCSV` is the whole batch in one file and `BatchGeoJSON` is the EUDR file of all its plots.

## Crops and subparcels

`Lang` is one of `CropLanguages` (`es`, `ca`, `en`, `pt`, `fr`, `it`, `de`, `pl`, `nl`, `cs`); without it the API uses English. `CropOriginal` always keeps the label as the source writes it.

```go
subs, err := client.Subparcels(ctx, "46063A00100121", catastrogps.ParcelOptions{Lang: "en"})
for _, s := range subs.Subparcels {
	fmt.Println(s.CropCode, s.Crop, s.CropOriginal, s.UseClass, s.Area)
}
catalog, _ := catastrogps.NewPublic().CropCatalog(ctx, "de")
```

## SIGPAC enclosures (Spain)

```go
sig, err := client.SIGPAC(ctx, "46063A00100121", catastrogps.ParcelOptions{Lang: "en"})
for _, e := range sig.Enclosures {
	fmt.Println(e.ID, e.LandUseCode, e.LandUse, e.AreaHa, e.IrrigationPct, e.Incidents)
}
geojson, err := client.SIGPACGeoJSON(ctx, "46063A00100121", catastrogps.ParcelOptions{})
```

Nullable coefficients (`IrrigationPct`, `MeanSlopePct`, `AltitudeM`, `PastureEligibilityPct`, `CAPRegion`) are pointers; `nil` means SIGPAC does not apply one. `Match` says whether the SIGPAC parcel was found by reference or under the parcel's point. Show `Source.Attribution` ("Fuente: FEGA — SIGPAC") next to the data.

## Importing a building (Spain)

```go
found, _ := client.SearchAddressCandidates(ctx, catastrogps.AddressQuery{Q: "Calle Gran Vía 31, Madrid"})
finca := found.Candidates[0]
units, _ := client.Units(ctx, finca.Reference, catastrogps.UnitsOptions{})
for _, u := range units.Units {
	fmt.Println(u.Reference, u.Use, u.Area, u.OwnershipShare, u.Staircase, u.Floor, u.Door)
}
later, _ := client.Units(ctx, finca.Reference, catastrogps.UnitsOptions{Previous: units})
later.Changed
```

Basque Country and Navarre: pass `Country: "PV"` or `"NA"` and the foral reference of any unit (or the finca key as the reference). The foral open data carry no participation coefficient. `/units` costs one quota unit per unit served (minimum one per page); a 304 is free. Organisations with a per-finca cap agreed by contract (Startup and Growth) see it in `page.Quota.FincaCap`.

## Quota and prepaid balance

```go
q := client.LastQuota()
*q.Remaining
q.ResetsAt
q.Overage.BalanceEUR
q.Overage.RemainingUnits
q.RateLimit.Remaining
```

Read from `X-Quota-Tier/Limit/Remaining/Reset`, `X-Quota-Overage`, `X-Quota-Balance`, `X-Quota-Overage-Unit-Price`, `X-Quota-Overage-Remaining`, `X-RateLimit-Limit/Remaining/Reset` and, on `/units`, `X-Quota-Finca-Cap/-Used`. Fields the response did not carry are `nil`. When the monthly quota runs out, calls keep working and are paid from the prepaid balance (top up at `/app/developer`). With both empty the API answers `429 KEY_AUTH_004` (never 402): `ErrQuotaExceeded`, with the `Quota` of that response on the error. Only 2xx responses with data spend quota; 300, 304, 4xx and 5xx are free.

What each call costs:

| Call | Units |
|------|-------|
| Most calls | 1, and 0 when there is no data |
| `ParcelSales`, `SearchSales`, `SearchCompanies`, `GridSubstations` | 1 per page |
| `SearchParcels` | 5 per parcel returned, minimum 1; `CountParcels` 1 |
| `SearchArea`, `SearchCompanyParcels`, `CompanyParcels` | 1 per parcel returned |
| `SearchFields` | 1 per field; 1 for the totals alone |
| `EUDRPlot`, `EUDRGeoJSON` | 5 |
| Maps | 1 per 100 tiles with parcels |
| `SubmitBatch` | The sum of its layers, only for what it finds; finding an address is charged too (see the [API reference](https://www.parcelgps.com/en/api/docs)) |
| `ParcelMaps`, `TileJSON`, `SearchFilters`, `FieldCrops`, `CropCatalog`, `Resolve`, reading a batch, `ListEvents` | Free |

## Errors

Every API error is an `*APIError` (`StatusCode`, `Code`, `Message`, `Details`, `RetryAfter`, `Quota`) and matches one sentinel with `errors.Is`:

| Sentinel | When |
|----------|------|
| `ErrAmbiguous` | 300 `CNV_AMBIGUOUS`: bare digits of several countries; `Candidates()` lists them, call again with `country` |
| `ErrCoverage` | 422 `CNV_COVERAGE`: country not covered, or an analysis outside its countries; `Country()`, `Feature()`, `SupportedCountries()` |
| `ErrPlaceName` | 422 `CNV_PLACE_NAME`: a place name, not a reference; `PlaceLocation()` has the geocoded point when found (also matches `ErrValidation`) |
| `ErrQuotaExceeded` | 429 `KEY_AUTH_004`: monthly quota and prepaid balance used up. Never retried |
| `ErrRateLimited` | 429 `KEY_RATE_002` / `RATE_LIMIT_EXCEEDED`: per-minute limit of your plan (Free 10, Developer 60, Startup 120, Growth 300) or the per-IP guard |
| `ErrValidation` | 400, other 422: a parameter that is not valid, or a country or place without that data (`SAL_003`, `LVL_003`, `PLN_003`...). `Options()` lists the values the API takes, when it sends them |
| `ErrAuthentication`, `ErrForbidden`, `ErrNotFound` | 401, 403, 404; after `SearchRisks`, `SimilarAddresses()` lists the closest addresses |
| `ErrPlanRequired` (also `ErrForbidden`) | 403 `KEY_PLAN_001`: the key's plan does not include the endpoint; `Message` says which plan does; not charged, not retried |
| `ErrPlanLimit` | 429 `KEY_LAYER_001` (different parcels per month of report layers) or `BAT_015` (not enough units for the batch); not retried |
| `ErrServiceUnavailable` | 503: the official source is down; `RetryAfter` set |
| `ErrServer`, `ErrTimeout`, `ErrNetwork` | 5xx, timeouts, transport failures |

Timeouts, network errors, rate limits and 502/503/504 are retried up to `WithMaxRetries` times with exponential backoff (500 ms base), honouring `Retry-After` (capped at 60 s) and the context.

## Coverage

The official cadastre of 25 European countries, and partial in Sweden and Scotland. The Basque Country and Navarre have their own cadastres inside Spain, with codes of their own.

| Code | Country / region | Reference | Coordinates | Address | Notes |
|------|------------------|:---:|:---:|:---:|-------|
| `ES` | Spain | Yes | Yes | Yes | Units of a finca |
| `PV` · `NA` | Basque Country · Navarre | Yes | Yes | With `ES` | Foral cadastres; units without participation coefficient |
| `FR` · `IT` · `AT` · `NL` · `PL` | France, Italy, Austria, Netherlands, Poland | Yes | Yes | Yes | |
| `DE` | Germany | Yes | Yes | Yes | 15 of 16 Länder: **not Bavaria** |
| `BE` · `CZ` · `DK` · `NO` · `FI` · `EE` | Belgium, Czechia, Denmark, Norway, Finland, Estonia | Yes | Yes | Yes | Belgium is slow (3-15 s) |
| `LT` · `SI` · `SK` · `BG` · `LU` · `IS` · `CY` | Lithuania, Slovenia, Slovakia, Bulgaria, Luxembourg, Iceland, Cyprus | Yes | Yes | Yes | |
| `GR` · `LV` | Greece · Latvia | With `country` | Yes | Yes | |
| `PT` | Portugal | Yes | Partial | Partial | The cadastre does not cover Lisbon, Porto or Coimbra |
| `IE` | Ireland | With `country` | Partial | Partial | Registered land; numeric SP_ID |
| `SE` | Sweden | Farm blocks | Farm blocks | No | `SEJB61773462828`: the licence of its cadastre does not cover the API |
| `HR` | Croatia | Yes | Yes | No | `334553-6250/3` |
| `UK` | Scotland | No | Partial | Partial | Scotland only |

Not covered: Hungary, Romania and the rest (`ErrCoverage`). Each function has its own countries: see [Methods](#methods). The `...CountryCodes` variables hold them. Data comes from each official source, so availability follows theirs.

## Pricing

| Plan | Price | Calls / month | Overage per 1,000 |
|------|-------|---------------|-------------------|
| Free | 0 EUR | 25 | 10 EUR |
| Developer | 19 EUR / month | 5,000 | 5 EUR |
| Startup | 49 EUR / month | 15,000 | 4 EUR |
| Growth | 99 EUR / month | 50,000 | 2.50 EUR |

Developer adds price data: real sales, official land values, market prices, value history and price fields. Startup adds everything about a parcel: planning, buildings, energy certificates, weather, report layers, official notices, cadastral changes, parcel maps and batches. Growth adds the search by filters, the parcels of an area, company land, building permits, fields by crop, crop history, the electricity grid, EUDR plots, watchlists, watch zones, events, webhooks and the white-label PDF report (19.95 EUR + VAT per report from the prepaid balance). The full table is at https://parcelgps.com/developers#plans and in `x-plan-matrix` of the OpenAPI spec.

Overage is paid from a prepaid balance (net prices, VAT added on top-up).

## License

MIT
