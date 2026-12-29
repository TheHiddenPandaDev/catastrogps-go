# Changelog

## 2.8.0 (2026-12-29)

- Risks at an address (Startup plan): `SearchRisks`. The parcel that stands at an exact postal address and its risks, each with a level and one sentence, in 23 countries. The levels describe today's hazard, not climate scenarios for the future.
- Batches take postal addresses next to references: `BatchReference.Address`. Each result brings `MatchedAddress`, or the closest addresses in `SimilarAddresses`.
- `APIError.SimilarAddresses()`: the closest addresses, when no parcel has the exact one.
- New list: `ExactAddressCountryCodes`, the 23 countries with address search.

## 2.7.1 (2026-12-28)

- Switzerland (`CH`) and Liechtenstein (`LI`) leave the API: the licence of their cadastral map only covers our own website and app. A parcel there answers `422` with `reason: licence`, not charged. The weather and the electricity grid of a point still answer in both.
- `ParcelMapCodes` no longer lists `LI`.
- README: the API has the full cadastre of 25 European countries, and part of Sweden and Scotland.

## 2.7.0 (2026-12-28)

- Building permits of France (Growth plan): `ParcelBuildingPermits`, `ParcelBuildingPermitPages`, `SearchBuildingPermits` and `SearchBuildingPermitPages`. 2.8 million permits granted since 2013, on a parcel or around a point, with the company that asked for each one.
- Crop history (Growth plan): `ParcelCropHistory`. What was declared on a parcel, year by year, in Austria, Belgium (Wallonia), Finland, France, Portugal and Sweden.
- Two more batch layers, `crop-history` and `building-permits`: 19 in all.
- New lists: `PermitCountryCodes`, `CropHistoryCountryCodes`. Luxembourg joins `AreaCountryCodes` and `ParcelMapCodes`.
- The plan each function needs since 28 December 2026: the electricity grid, EUDR plots, company land, the search by filters, the parcels of an area and the fields by crop need Growth. Prices and units are the same.

## 2.6.1 (2026-12-25)

- The library has its own repository. Module path: `github.com/TheHiddenPandaDev/catastrogps-go/v2`.
- Coverage in the README: Sweden answers with its official farm blocks (`SEJB…`), by point or by reference, because the licence of its cadastre does not cover the API. The API has 27 full cadastres, and partial coverage in Sweden and Scotland. No code changes.

## 2.6.0 (2026-12-25)

- Sales and land prices (Developer plan): `ParcelSales`, `ParcelSalesPages`, `SearchSales`, `SearchSalesPages` (real sales in France, Latvia and Poland, with medians and quartiles per m²) and `ParcelLandValue`, `SearchLandValue` (official land values of Germany; farmland price and rent of the region elsewhere).
- What is on a parcel and what may be built (Startup plan): `ParcelPlanning`, `SearchPlanning`, `ParcelBuildings`, `ParcelEnergy`, `ParcelWeather`, `SearchWeather`, `ParcelGrid`, `EUDRPlot`, `EUDRGeoJSON` and `ParcelCompanies`.
- Searches (Startup plan): `SearchParcels`, `SearchParcelPages`, `CountParcels`, `SearchFilters` (Spain); `SearchArea`, `SearchAreaPages`, `SearchAreaGeoJSON`; `SearchFields`, `SearchFieldPages`, `SearchFieldsGeoJSON`, `FieldCrops`; `SearchCompanies`, `SearchCompanyPages`, `GetCompany`, `CompanyParcels`, `CompanyParcelPages`, `SearchCompanyParcels`, `SearchCompanyParcelPages` (France); `GridSubstations`, `GridSubstationPages`, `GridSubstation`, `GridRegions`.
- `Pager`: `Next(ctx)`, `Page()` and `Err()` follow `NextCursor` and give whole pages. The `...Pages` methods return one.
- Parcel maps (Startup plan): `ParcelMaps`, `TileJSON`, `TileJSONURL`, `TileURL` and `TileURLAt`. The addresses are for the browser and only take a map key (`pk_map_...`).
- Batches: `BatchRequest.DetailedReferences` with `Country`, `ProducerName`, `ProductionPlace` and `Days`, a day for the whole batch, 17 layers in `BatchLayers`, `Batch.UnitsReturned`, `Summary` and `NextCursor`, `GetBatchPage`, `BatchPages` and `BatchGeoJSON`. `WaitBatch` follows `NextCursor` and returns every result.
- `Point`, `Circle`, `BBox`, `Range` (`AtLeast`, `AtMost`, `Between`), `Days` (`Day`, `Period`) and `Ptr` for the filters; the countries of each function in `SalesCountryCodes`, `LandValueCountryCodes`, `PlanningCountryCodes`, `EnergyCountryCodes`, `CompanyCountryCodes`, `AreaCountryCodes`, `FieldCountryCodes`, `AgricultureCountryCodes` and `ParcelMapCodes`.
- White-label reports in 29 languages (`ReportLanguages`), whatever the country of the parcel.
- `APIError.Options()`: the values the API takes, when it sends them.
- `Solar` and `Score` take every country served by reference; `Agriculture` also AT, NL, CZ and PL.
- New optional fields: `SolarEstimate.PotentialKW` and `Mounting`, `SolarEconomics.ElectricityPriceEURKWh`, `Market.CropPrices` and `PriceNote`, `Score.CappedByFloodRisk`, `AddressMatch.CadastreAddress`.
- README states the coverage like the website: the official cadastre of 28 European countries, and partial in Scotland. Sweden and Croatia work by reference.

## 2.5.0 (2026-12-01)

- Growth plan white-label report: `GetBranding`, `SetBranding(BrandingRequest{CompanyName, PrimaryColor, ContactLine, Website})`, `UploadLogo(data, contentType)` (PNG or SVG up to 512 KB; an empty type is detected with `LogoContentType`) and `DeleteLogo`; `CreateReport(ref, ReportRequest{Branding, Language, Country, IdempotencyKey})`, `GetReport`, `ListReports(cursor, limit)` and `WaitReport`. Report languages in `ReportLanguages`.
- `CreateReport` always sends an `Idempotency-Key` (yours or a random one) and keeps it across retries, so a retried order is never charged twice.
- New sentinel error `ErrInsufficientBalance` for `402 KEY_BAL_001`; not retried.

## 2.4.0 (2026-12-01)

- Growth plan monitoring: `CreateWatchlist`, `ListWatchlists`, `GetWatchlist`, `DeleteWatchlist`, `AddWatchlistParcels` (up to 10,000 references per call), `ListWatchlistParcels` (cursor), `RemoveWatchlistParcel`; `CreateWatchZone` (GeoJSON `Geometry` or `Country` with `MunicipalityCodes`), `ListWatchZones`, `GetWatchZone`, `DeleteWatchZone`.
- Events and webhooks: `ListEvents(EventQuery{Since, Types, Cursor, Limit})` (free); `CreateWebhook` (the answer carries the secret once), `ListWebhooks`, `GetWebhook`, `DeleteWebhook`, `TestWebhook`, `WebhookDeliveries`. Event types in `GrowthEventTypes`.
- `VerifyWebhookSignature(payload, signature, timestamp, secret, now, tolerance)` checks `X-CatastroGPS-Signature` (HMAC-SHA256 of `timestamp.body`) in constant time, rejects timestamps outside the tolerance (5 minutes by default) and returns the parsed `Event`; errors are `ErrWebhookSignature`, `ErrWebhookMalformed`, `ErrWebhookExpired`, `ErrWebhookBody`. `SignWebhookPayload` signs a body the same way, for tests.

## 2.3.0 (2026-12-01)

- Startup plan endpoints: `ParcelNotices`, `SearchNotices`, `ParcelChanges`, `ReportLayer` (risks, water, soil, protections, services) and batch jobs `SubmitBatch`, `GetBatch`, `WaitBatch`, `BatchCSV`.
- New sentinel errors `ErrPlanRequired` (403 `KEY_PLAN_001`, also `ErrForbidden`) and `ErrPlanLimit` (429 `KEY_LAYER_001`, `BAT_015`); neither is retried.

## 2.2.0 (2026-10-23)

- `SIGPAC(ctx, ref, ParcelOptions{Country, Lang})`: `GET /v1/parcels/{ref}/sigpac`, every SIGPAC enclosure of a Spanish parcel (ES, PV, NA) as `ParcelSIGPAC` / `SIGPACEnclosure`: SIGPAC key, `LandUseCode`, `LandUse` in `Lang`, `CropCode`, `UseClass`, `AreaHa`, nullable `IrrigationPct`, `MeanSlopePct`, `AltitudeM`, `PastureEligibilityPct`, `CAPRegion`, `Incidents` and `Geometry`. 1 unit, 0 when empty; 503 `SIG_001` is `ErrServiceUnavailable`, retried and not charged.
- `SIGPACGeoJSON(ctx, ref, opts)`: the same with `format=geojson`, the FeatureCollection as `[]byte`.
- README: subparcels coverage lists every country the API answers (adds DE, CZ, NL, FR, PT, SE, CH, FI, BE, IE, SI).

## 2.1.0 (2026-10-21)

- `Subparcels(ctx, ref, ParcelOptions{Country, Lang})`: `GET /v1/parcels/{ref}/subparcels`, with `CropCode`, `Crop`, `CropOriginal`, `Intensity`, `Area`, `LandType`, `LandClass`, `Kind`, `UseClass`, `UseClassName`, `Source` and `Geometry`. A 503 `SUB_001` (source down, not charged) is `ErrServiceUnavailable` and retried.
- `Parcel` follows the API: `SubparcelCount` and `CropSummary []CropShare` replace `Subparcels` (the API no longer sends it); `Subparcel.LandGrade` is now `CropCode`. `ParcelReference` and `PropertyType` move from `PointMatch` into `Parcel` (still promoted on `PointMatch`).
- `GetParcelWith(ctx, ref, ParcelOptions{Country, Lang})` for crop names in one of `CropLanguages`.
- `Neighbors(ctx, ref, country)`: `GET /v1/parcels/{ref}/neighbors`.
- `Provinces`, `Municipalities(region)` and `Streets(region, municipality, name)`: `GET /v1/locations/...` (Spain).
- `CropCatalog(ctx, lang)`: `GET /v1/reference/crops`, free; `NewPublic()` builds a client without a key for it.
- `Market.ZonePrices` (`ZonePrices`, `OfficialZonePrice`): official provincial prices in Spain. `Terrain.NitrateZones`.

## 2.0.0 (2026-10-20)

- Breaking: every call goes to the English v1 API (`https://api.parcelgps.com/v1/...`); the Spanish-named `/api` routes of 1.x are deprecated.
- Breaking: struct fields and JSON tags are English: `Parcel.Reference`, `Country`, `Address`, `PostalCode`, `Municipality`, `Region`, `Latitude`, `Longitude`, `ParcelArea`, `BuiltArea`, `YearBuilt`, `OwnershipShare`, `Polygon`, typed `AvailableFields`; `PointMatch` embeds `Parcel`; `UnitsResult.Units`/`PropertyUnitCount`; `AddressCandidates.Candidates`; terrain and ground motion tags are camelCase.
- `Solar`, `Market`, `Score`, `ValueHistory` and `Compare` return typed structs (`SolarEstimate`, `Market`, `Score`, `ValueHistory`, `Comparison`) instead of `map[string]any`. `Agriculture` calls `/v1/parcels/{ref}/agriculture`.
- `FindByAddress` sends `{"address"}`, `Compare` sends `{"parcels":[{"reference","country"}]}`, `Export` sends `reference` and supports KML and GPX only (`ExportDXF` removed).
- Errors read `{code, message, details}` (legacy `{error, data}` still understood); `PlaceLocation` reads `details.location.latitude/longitude`.
- Default base URL `https://api.parcelgps.com`.

## 1.1.0

Rewritten against the real API; the previous code was never tagged and called routes that do not exist.

- `New(apiKey, opts...)` returns an error without a key and reads `CATASTROGPS_API_KEY`; `X-API-Key` auth only.
- `GetParcel`, `ParcelAt`, `SearchAddressCandidates` (with `ETag`), `FindByAddress`, `UnitsPage` and `Units` (pagination, 304 reuse, `PV`/`NA`), `Geometry`, `Terrain` (relief, protected areas, ERA5-Land climate), `GroundMotion` (EGMS), `Solar`, `Agriculture`, `Market`, `Score`, `ValueHistory`, `Compare`, `Export`, `Resolve`.
- `LastQuota()` with the monthly quota, prepaid overage balance, per-minute limit and per-finca cap.
- `*APIError` with `errors.Is` sentinels for `CNV_AMBIGUOUS`, `CNV_COVERAGE`, `CNV_PLACE_NAME`, `KEY_AUTH_004` and the rest; retries with backoff and `Retry-After`.
- Removed: auth, batch, events, webhooks, ficha, titular, climate risk and valuation (not available with an API key).
