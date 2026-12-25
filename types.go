package catastrogps

import "encoding/json"

var CountryCodes = []string{
	"ES", "PV", "NA", "PT", "FR", "IT", "DE", "AT", "CH", "LI",
	"BE", "NL", "LU", "PL", "CZ", "SK", "SI", "HR", "BG", "GR",
	"CY", "DK", "SE", "NO", "FI", "IS", "EE", "LV", "LT", "IE",
	"UK",
}

var EnrichmentCountryCodes = []string{"ES", "PV", "NA", "PT", "FR", "IT", "DE"}

type AvailableFields struct {
	Use            bool `json:"use"`
	LandClass      bool `json:"landClass"`
	YearBuilt      bool `json:"yearBuilt"`
	BuiltArea      bool `json:"builtArea"`
	OwnershipShare bool `json:"ownershipShare"`
	Dwellings      bool `json:"dwellings"`
	Floors         bool `json:"floors"`
	Address        bool `json:"address"`
	AddressSearch  bool `json:"addressSearch"`
}

var CropLanguages = []string{"es", "ca", "en", "pt", "fr", "it", "de", "pl", "nl", "cs"}

type ParcelOptions struct {
	Country string
	Lang    string
}

type CropShare struct {
	CropCode     string  `json:"cropCode,omitempty"`
	Crop         string  `json:"crop,omitempty"`
	CropOriginal string  `json:"cropOriginal,omitempty"`
	UseClass     string  `json:"useClass,omitempty"`
	Area         float64 `json:"area"`
	Share        float64 `json:"share"`
}

type Subparcel struct {
	ID           string          `json:"id"`
	CropCode     string          `json:"cropCode,omitempty"`
	Crop         string          `json:"crop,omitempty"`
	CropOriginal string          `json:"cropOriginal,omitempty"`
	Intensity    *int            `json:"intensity,omitempty"`
	Area         float64         `json:"area"`
	LandType     string          `json:"landType,omitempty"`
	LandClass    string          `json:"landClass,omitempty"`
	Kind         string          `json:"kind"`
	UseClass     string          `json:"useClass,omitempty"`
	UseClassName string          `json:"useClassName,omitempty"`
	Source       string          `json:"source,omitempty"`
	Geometry     json.RawMessage `json:"geometry,omitempty"`
}

type ParcelSubparcels struct {
	Reference  string      `json:"reference"`
	Country    string      `json:"country,omitempty"`
	ParcelArea float64     `json:"parcelArea,omitempty"`
	Count      int         `json:"count"`
	Subparcels []Subparcel `json:"subparcels"`
}

type SIGPACParcelKey struct {
	Province     int `json:"province"`
	Municipality int `json:"municipality"`
	Aggregate    int `json:"aggregate"`
	Zone         int `json:"zone"`
	Polygon      int `json:"polygon"`
	Parcel       int `json:"parcel"`
}

type SIGPACIncident struct {
	Code        int    `json:"code"`
	Description string `json:"description,omitempty"`
}

type SIGPACEnclosure struct {
	ID string `json:"id"`
	SIGPACParcelKey
	Enclosure             int              `json:"enclosure"`
	LandUseCode           string           `json:"landUseCode"`
	LandUse               string           `json:"landUse,omitempty"`
	CropCode              string           `json:"cropCode,omitempty"`
	UseClass              string           `json:"useClass,omitempty"`
	UseClassName          string           `json:"useClassName,omitempty"`
	AreaHa                float64          `json:"areaHa"`
	IrrigationPct         *float64         `json:"irrigationPct"`
	MeanSlopePct          *float64         `json:"meanSlopePct"`
	AltitudeM             *float64         `json:"altitudeM"`
	PastureEligibilityPct *float64         `json:"pastureEligibilityPct"`
	CAPRegion             *int             `json:"capRegion"`
	Incidents             []SIGPACIncident `json:"incidents"`
	Geometry              json.RawMessage  `json:"geometry,omitempty"`
}

type ParcelSIGPAC struct {
	Reference    string            `json:"reference"`
	Country      string            `json:"country"`
	SIGPACParcel *SIGPACParcelKey  `json:"sigpacParcel"`
	Match        string            `json:"match,omitempty"`
	Count        int               `json:"count"`
	TotalAreaHa  float64           `json:"totalAreaHa"`
	CRS          string            `json:"crs"`
	RetrievedAt  string            `json:"retrievedAt,omitempty"`
	Source       *DataSource       `json:"source,omitempty"`
	Enclosures   []SIGPACEnclosure `json:"enclosures"`
}

type Neighbor struct {
	Reference string  `json:"reference"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Neighbors struct {
	Country   string     `json:"country"`
	Supported bool       `json:"supported"`
	Count     int        `json:"count"`
	Neighbors []Neighbor `json:"neighbors"`
}

type Province struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type Provinces struct {
	Total     int        `json:"total"`
	Provinces []Province `json:"provinces"`
}

type Municipality struct {
	Code    string `json:"code"`
	INECode string `json:"ineCode,omitempty"`
	Name    string `json:"name"`
}

type Municipalities struct {
	Total          int            `json:"total"`
	Municipalities []Municipality `json:"municipalities"`
}

type Street struct {
	Code     string `json:"code"`
	Type     string `json:"type"`
	Name     string `json:"name"`
	FullName string `json:"fullName"`
}

type Streets struct {
	Total   int      `json:"total"`
	Streets []Street `json:"streets"`
}

type UseClassReference struct {
	Code   string            `json:"code"`
	Name   string            `json:"name"`
	Labels map[string]string `json:"labels"`
}

type CropReference struct {
	Code     string            `json:"code"`
	Source   string            `json:"source"`
	Name     string            `json:"name"`
	Original string            `json:"original"`
	UseClass string            `json:"useClass,omitempty"`
	Labels   map[string]string `json:"labels"`
}

type CropCatalog struct {
	Locale     string              `json:"locale"`
	Locales    []string            `json:"locales"`
	Sources    []string            `json:"sources"`
	Count      int                 `json:"count"`
	UseClasses []UseClassReference `json:"useClasses"`
	Crops      []CropReference     `json:"crops"`
}

type PortugalRecord struct {
	Source           string   `json:"source"`
	OfficialCadastre bool     `json:"officialCadastre"`
	NIC              string   `json:"nic,omitempty"`
	RGGProcess       int      `json:"rggProcess,omitempty"`
	Articles         []string `json:"articles,omitempty"`
	Section          string   `json:"section,omitempty"`
	CadastreID       string   `json:"cadastreId,omitempty"`
	Dicofre          string   `json:"dicofre,omitempty"`
	Parish           string   `json:"parish,omitempty"`
	Municipality     string   `json:"municipality,omitempty"`
}

type Parcel struct {
	Reference       string           `json:"reference"`
	ParcelReference string           `json:"parcelReference,omitempty"`
	Country         string           `json:"country,omitempty"`
	Address         string           `json:"address,omitempty"`
	PostalCode      string           `json:"postalCode,omitempty"`
	Municipality    string           `json:"municipality,omitempty"`
	Region          string           `json:"region,omitempty"`
	Latitude        float64          `json:"latitude"`
	Longitude       float64          `json:"longitude"`
	GoogleMapsURL   string           `json:"googleMapsUrl,omitempty"`
	PropertyType    string           `json:"propertyType,omitempty"`
	Use             string           `json:"use,omitempty"`
	LandClass       string           `json:"landClass,omitempty"`
	BuiltArea       float64          `json:"builtArea,omitempty"`
	ParcelArea      float64          `json:"parcelArea,omitempty"`
	YearBuilt       int              `json:"yearBuilt,omitempty"`
	OwnershipShare  *float64         `json:"ownershipShare,omitempty"`
	Staircase       string           `json:"staircase,omitempty"`
	Floor           string           `json:"floor,omitempty"`
	Door            string           `json:"door,omitempty"`
	Dwellings       int              `json:"dwellings,omitempty"`
	Floors          int              `json:"floors,omitempty"`
	Source          string           `json:"source,omitempty"`
	FromOwnCopy     bool             `json:"fromOwnCopy,omitempty"`
	RuralPolygon    string           `json:"ruralPolygon,omitempty"`
	RuralParcel     string           `json:"ruralParcel,omitempty"`
	PlaceName       string           `json:"placeName,omitempty"`
	Polygon         [][]float64      `json:"polygon,omitempty"`
	SubparcelCount  int              `json:"subparcelCount,omitempty"`
	CropSummary     []CropShare      `json:"cropSummary,omitempty"`
	Portugal        *PortugalRecord  `json:"portugal,omitempty"`
	AvailableFields *AvailableFields `json:"availableFields,omitempty"`
}

type PointMatch struct {
	Parcel
}

type AddressMatch struct {
	Reference       string `json:"reference"`
	ParcelReference string `json:"parcelReference,omitempty"`
	Address         string `json:"address,omitempty"`
	Region          string `json:"region,omitempty"`
	Municipality    string `json:"municipality,omitempty"`
	StreetType      string `json:"streetType,omitempty"`
	StreetName      string `json:"streetName,omitempty"`
	Number          int    `json:"number,omitempty"`
	Floor           string `json:"floor,omitempty"`
	Door            string `json:"door,omitempty"`
	PostalCode      string `json:"postalCode,omitempty"`
	CadastreAddress string `json:"cadastreAddress,omitempty"`
}

type AddressQuery struct {
	Q            string
	Street       string
	Number       int
	Municipality string
	Postcode     string
	Country      string
	Limit        int
	IfNoneMatch  string
}

type AddressCandidate struct {
	Reference           string  `json:"reference"`
	Country             string  `json:"country"`
	Address             string  `json:"address"`
	Number              int     `json:"number,omitempty"`
	PostalCode          string  `json:"postalCode,omitempty"`
	Municipality        string  `json:"municipality"`
	Region              string  `json:"region"`
	Latitude            float64 `json:"latitude"`
	Longitude           float64 `json:"longitude"`
	Confidence          float64 `json:"confidence"`
	NumberMatches       bool    `json:"numberMatches"`
	MunicipalityMatches bool    `json:"municipalityMatches"`
	InOwnCopy           bool    `json:"inOwnCopy"`
	CadastreAddress     string  `json:"cadastreAddress,omitempty"`
	Use                 string  `json:"use,omitempty"`
	Dwellings           int     `json:"dwellings,omitempty"`
	YearBuilt           int     `json:"yearBuilt,omitempty"`
}

type AddressSearchQuery struct {
	Text         string `json:"text"`
	Street       string `json:"street,omitempty"`
	Number       int    `json:"number,omitempty"`
	Municipality string `json:"municipality,omitempty"`
	PostalCode   string `json:"postalCode,omitempty"`
}

type AddressCandidates struct {
	Query       AddressSearchQuery `json:"query"`
	Candidates  []AddressCandidate `json:"candidates"`
	Attribution string             `json:"attribution"`
	ETag        string             `json:"-"`
	NotModified bool               `json:"-"`
	Quota       *Quota             `json:"-"`
}

type Unit struct {
	Reference      string   `json:"reference"`
	Staircase      string   `json:"staircase"`
	Floor          string   `json:"floor"`
	Door           string   `json:"door"`
	Use            string   `json:"use"`
	Area           float64  `json:"area"`
	Description    string   `json:"description"`
	OwnershipShare *float64 `json:"ownershipShare,omitempty"`
	YearBuilt      int      `json:"yearBuilt,omitempty"`
	Address        string   `json:"address,omitempty"`
}

type Construction struct {
	Staircase   string  `json:"staircase"`
	Floor       string  `json:"floor"`
	Door        string  `json:"door"`
	Use         string  `json:"use"`
	Area        float64 `json:"area"`
	Description string  `json:"description"`
}

type UnitsPageData struct {
	Reference         string         `json:"reference"`
	Address           string         `json:"address,omitempty"`
	PostalCode        string         `json:"postalCode,omitempty"`
	Municipality      string         `json:"municipality,omitempty"`
	Region            string         `json:"region,omitempty"`
	MainUse           string         `json:"mainUse,omitempty"`
	TotalArea         float64        `json:"totalArea,omitempty"`
	YearBuilt         int            `json:"yearBuilt,omitempty"`
	OwnershipShare    string         `json:"ownershipShare,omitempty"`
	UnitCount         int            `json:"unitCount"`
	PropertyUnitCount int            `json:"propertyUnitCount"`
	Units             []Unit         `json:"units"`
	Constructions     []Construction `json:"constructions,omitempty"`
	Truncated         bool           `json:"truncated"`
	NextCursor        string         `json:"nextCursor,omitempty"`
	DataSource        string         `json:"dataSource"`
	DataDate          string         `json:"dataDate"`
	Attribution       string         `json:"attribution"`
}

type UnitsPageOptions struct {
	Country     string
	Cursor      string
	IfNoneMatch string
}

type UnitsPage struct {
	Cursor      string
	ETag        string
	NotModified bool
	Data        *UnitsPageData
	Quota       *Quota
}

type UnitsOptions struct {
	Country  string
	Previous *UnitsResult
}

type UnitsResult struct {
	Reference         string
	Address           string
	PostalCode        string
	Municipality      string
	Region            string
	MainUse           string
	YearBuilt         int
	PropertyUnitCount int
	Units             []Unit
	Constructions     []Construction
	DataSource        string
	DataDate          string
	Attribution       string
	Changed           bool
	Pages             []UnitsPage
}

type LatLng struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Geometry struct {
	Reference         string          `json:"reference"`
	Country           string          `json:"country,omitempty"`
	Centroid          LatLng          `json:"centroid"`
	Area              float64         `json:"area,omitempty"`
	GeoJSON           json.RawMessage `json:"geojson,omitempty"`
	OfficialRecordURL string          `json:"officialRecordUrl,omitempty"`
	CadastreURL       string          `json:"cadastreUrl,omitempty"`
	GoogleMapsURL     string          `json:"googleMapsUrl,omitempty"`
}

type LocatedOptions struct {
	Country string
	Lat     *float64
	Lng     *float64
}

type DataSource struct {
	Name        string `json:"name"`
	Provider    string `json:"provider,omitempty"`
	License     string `json:"license,omitempty"`
	Attribution string `json:"attribution,omitempty"`
	URL         string `json:"url,omitempty"`
	Resolution  string `json:"resolution,omitempty"`
	Edition     string `json:"edition,omitempty"`
}

type Relief struct {
	Status     string `json:"status"`
	ElevationM *struct {
		Mean float64 `json:"mean"`
		Min  float64 `json:"min"`
		Max  float64 `json:"max"`
	} `json:"elevationM,omitempty"`
	Slope  json.RawMessage `json:"slope,omitempty"`
	Aspect json.RawMessage `json:"aspect,omitempty"`
	Sample json.RawMessage `json:"sample,omitempty"`
	Source *DataSource     `json:"source,omitempty"`
}

type ProtectedSite struct {
	Code        string   `json:"code"`
	Name        string   `json:"name"`
	Type        string   `json:"type,omitempty"`
	Designation string   `json:"designation,omitempty"`
	Country     string   `json:"country,omitempty"`
	OverlapPct  *float64 `json:"overlapPct"`
}

type ProtectedAreas struct {
	Status        string          `json:"status"`
	Intersects    bool            `json:"intersects"`
	Inside        bool            `json:"inside"`
	MaxOverlapPct *float64        `json:"maxOverlapPct"`
	Natura2000    []ProtectedSite `json:"natura2000,omitempty"`
	National      []ProtectedSite `json:"national,omitempty"`
	Method        string          `json:"method,omitempty"`
	Sources       []DataSource    `json:"sources,omitempty"`
}

type ClimatePeriod struct {
	StartYear        int     `json:"startYear"`
	EndYear          int     `json:"endYear"`
	MeanTempC        float64 `json:"meanTempC"`
	AnnualPrecipMM   float64 `json:"annualPrecipMm"`
	FrostDaysPerYear float64 `json:"frostDaysPerYear"`
	HotDaysPerYear   float64 `json:"hotDaysPerYear"`
}

type ClimateChange struct {
	MeanTempC        float64 `json:"meanTempC"`
	AnnualPrecipMM   float64 `json:"annualPrecipMm"`
	AnnualPrecipPct  float64 `json:"annualPrecipPct"`
	FrostDaysPerYear float64 `json:"frostDaysPerYear"`
	HotDaysPerYear   float64 `json:"hotDaysPerYear"`
}

type Climate struct {
	Status          string         `json:"status"`
	Baseline        *ClimatePeriod `json:"baseline,omitempty"`
	Recent          *ClimatePeriod `json:"recent,omitempty"`
	Change          *ClimateChange `json:"change,omitempty"`
	FrostThresholdC int            `json:"frostThresholdC,omitempty"`
	HotThresholdC   int            `json:"hotThresholdC,omitempty"`
	Cell            *struct {
		Lat           float64 `json:"lat"`
		Lng           float64 `json:"lng"`
		ResolutionDeg float64 `json:"resolutionDeg"`
	} `json:"cell,omitempty"`
	Source *DataSource `json:"source,omitempty"`
}

type Terrain struct {
	Reference      string          `json:"reference"`
	Country        string          `json:"country"`
	Relief         *Relief         `json:"relief,omitempty"`
	ProtectedAreas *ProtectedAreas `json:"protectedAreas,omitempty"`
	Climate        *Climate        `json:"climate,omitempty"`
	NitrateZones   json.RawMessage `json:"nitrateZones,omitempty"`
	CalculatedAt   string          `json:"calculatedAt,omitempty"`
	Provenance     string          `json:"provenance,omitempty"`
}

type GroundMotionPeriod struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label"`
}

type YearlyDisplacement struct {
	Year int     `json:"year"`
	MM   float64 `json:"mm"`
}

type GroundMotionValues struct {
	Class      string `json:"class"`
	WorstClass string `json:"worstClass,omitempty"`
	Vertical   struct {
		MeanMMYear          float64 `json:"meanMmYear"`
		MaxSubsidenceMMYear float64 `json:"maxSubsidenceMmYear"`
		MaxUpliftMMYear     float64 `json:"maxUpliftMmYear"`
		StdMMYear           float64 `json:"stdMmYear"`
		AccelerationMMYear2 float64 `json:"accelerationMmYear2"`
		RMSEMM              float64 `json:"rmseMm"`
	} `json:"vertical"`
	EastWest struct {
		MeanMMYear float64 `json:"meanMmYear"`
		StdMMYear  float64 `json:"stdMmYear"`
	} `json:"eastWest"`
	YearlyDisplacement []YearlyDisplacement `json:"yearlyDisplacement,omitempty"`
	CellsWithData      int                  `json:"cellsWithData"`
	CellsConsidered    int                  `json:"cellsConsidered"`
	CoveragePct        float64              `json:"coveragePct"`
	Basis              string               `json:"basis,omitempty"`
	CellSizeM          int                  `json:"cellSizeM,omitempty"`
}

type GroundMotion struct {
	Reference    string              `json:"reference"`
	Country      string              `json:"country"`
	Status       string              `json:"status"`
	Reason       string              `json:"reason,omitempty"`
	Period       GroundMotionPeriod  `json:"period"`
	GroundMotion *GroundMotionValues `json:"groundMotion,omitempty"`
	Source       *DataSource         `json:"source,omitempty"`
	CalculatedAt string              `json:"calculatedAt,omitempty"`
	Provenance   string              `json:"provenance,omitempty"`
}

type SolarEconomics struct {
	SelfConsumptionKWhYear    float64  `json:"selfConsumptionKwhYear"`
	SelfConsumptionSavingsEUR float64  `json:"selfConsumptionSavingsEur"`
	SurplusKWhYear            float64  `json:"surplusKwhYear"`
	SurplusPriceEURKWh        float64  `json:"surplusPriceEurKwh"`
	ElectricityPriceEURKWh    *float64 `json:"electricityPriceEurKwh,omitempty"`
	SurplusIncomeEUR          float64  `json:"surplusIncomeEur"`
	CapexEUR                  float64  `json:"capexEur"`
	AnnualMaintenanceEUR      float64  `json:"annualMaintenanceEur"`
	NetAnnualIncomeEUR        float64  `json:"netAnnualIncomeEur"`
	PaybackYears              float64  `json:"paybackYears"`
	IRRPct                    float64  `json:"irrPct"`
	TotalReturn25YearsEUR     float64  `json:"totalReturn25YearsEur"`
	LandLeaseAvailable        bool     `json:"landLeaseAvailable"`
	LandLeaseEURPerHaYear     float64  `json:"landLeaseEurPerHaYear"`
	LandLeaseTotalEURYear     float64  `json:"landLeaseTotalEurYear"`
	Note                      string   `json:"note,omitempty"`
	Sources                   []string `json:"sources,omitempty"`
}

type SolarEstimate struct {
	Available           bool            `json:"available"`
	Status              string          `json:"status"`
	AnnualProductionKWh float64         `json:"annualProductionKwh"`
	InstallableKW       float64         `json:"installableKw"`
	PotentialKW         *float64        `json:"potentialKw,omitempty"`
	Mounting            string          `json:"mounting,omitempty"`
	AnnualSavingsEUR    float64         `json:"annualSavingsEur"`
	PaybackYears        float64         `json:"paybackYears"`
	CO2AvoidedKg        float64         `json:"co2AvoidedKg"`
	IrradiationKWhM2    float64         `json:"irradiationKwhM2"`
	SolarGrade          int             `json:"solarGrade"`
	OptimalOrientation  string          `json:"optimalOrientation,omitempty"`
	TiltAngleDeg        float64         `json:"tiltAngleDeg,omitempty"`
	InstallationCostEUR float64         `json:"installationCostEur,omitempty"`
	Source              string          `json:"source,omitempty"`
	Economics           *SolarEconomics `json:"economics,omitempty"`
}

type MarketSale struct {
	ID           string  `json:"id"`
	ParcelID     string  `json:"parcelId"`
	Date         string  `json:"date"`
	PriceEUR     float64 `json:"priceEur"`
	BuiltAreaM2  float64 `json:"builtAreaM2"`
	PropertyType string  `json:"propertyType"`
	Rooms        int     `json:"rooms"`
	Address      string  `json:"address"`
	Municipality string  `json:"municipality"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
}

type Market struct {
	Available         bool            `json:"available"`
	Status            string          `json:"status"`
	EstimatedPriceEUR float64         `json:"estimatedPriceEur"`
	PricePerM2EUR     float64         `json:"pricePerM2Eur"`
	SalesCount        int             `json:"salesCount"`
	LastSaleDate      string          `json:"lastSaleDate,omitempty"`
	Granularity       string          `json:"granularity,omitempty"`
	Source            string          `json:"source,omitempty"`
	Sales             []MarketSale    `json:"sales,omitempty"`
	Message           string          `json:"message,omitempty"`
	DataQuality       string          `json:"dataQuality,omitempty"`
	UpdatedAt         string          `json:"updatedAt,omitempty"`
	ZonePrices        *ZonePrices     `json:"zonePrices,omitempty"`
	CropPrices        []CropLandPrice `json:"cropPrices,omitempty"`
	PriceNote         string          `json:"priceNote,omitempty"`
}

type CropLandPrice struct {
	CropGroup     string   `json:"cropGroup"`
	CropGroupName string   `json:"cropGroupName,omitempty"`
	LandUseCodes  []string `json:"landUseCodes"`
	Basis         string   `json:"basis"`
	AreaHa        float64  `json:"areaHa"`
	PricePerHaEUR float64  `json:"pricePerHaEur"`
	SalesCount    *int     `json:"salesCount,omitempty"`
	Level         string   `json:"level"`
	Zone          string   `json:"zone,omitempty"`
	Period        string   `json:"period"`
	Authority     string   `json:"authority"`
	Statistic     string   `json:"statistic"`
}

type OfficialZonePrice struct {
	PricePerM2EUR float64 `json:"pricePerM2Eur"`
	PricePerHaEUR float64 `json:"pricePerHaEur,omitempty"`
	Statistic     string  `json:"statistic"`
	Authority     string  `json:"authority"`
	Period        string  `json:"period"`
}

type ZonePrices struct {
	Zone         string             `json:"zone"`
	ZoneLevel    string             `json:"zoneLevel"`
	Municipality string             `json:"municipality,omitempty"`
	Urban        *OfficialZonePrice `json:"urban,omitempty"`
	Rural        *OfficialZonePrice `json:"rural,omitempty"`
}

type ScoreComponents struct {
	Solar         float64 `json:"solar"`
	Agriculture   float64 `json:"agriculture"`
	Market        float64 `json:"market"`
	Accessibility float64 `json:"accessibility"`
	Risk          float64 `json:"risk"`
}

type AvailableComponents struct {
	Solar         bool `json:"solar"`
	Agriculture   bool `json:"agriculture"`
	Market        bool `json:"market"`
	Accessibility bool `json:"accessibility"`
	Risk          bool `json:"risk"`
}

type Score struct {
	Score               float64             `json:"score"`
	Rating              string              `json:"rating"`
	Recommendation      string              `json:"recommendation"`
	Components          ScoreComponents     `json:"components"`
	AvailableComponents AvailableComponents `json:"availableComponents"`
	RiskFactors         []string            `json:"riskFactors"`
	OpportunityFactors  []string            `json:"opportunityFactors"`
	CappedByFloodRisk   bool                `json:"cappedByFloodRisk,omitempty"`
}

type ValueHistoryEntry struct {
	ID                string  `json:"id"`
	Reference         string  `json:"reference"`
	Country           string  `json:"country"`
	CadastralValueEUR float64 `json:"cadastralValueEur"`
	Area              float64 `json:"area"`
	Use               string  `json:"use"`
	CapturedOn        string  `json:"capturedOn"`
	Source            string  `json:"source"`
	CreatedAt         string  `json:"createdAt"`
}

type ValueHistory struct {
	Reference     string              `json:"reference"`
	Country       string              `json:"country"`
	Entries       []ValueHistoryEntry `json:"entries"`
	TotalEntries  int                 `json:"totalEntries"`
	AreaChangePct *float64            `json:"areaChangePct"`
}

type ComparedFarmUse struct {
	Available      bool    `json:"available"`
	Status         string  `json:"status"`
	IsAgricultural bool    `json:"isAgricultural"`
	LandUse        string  `json:"landUse,omitempty"`
	CropGroup      string  `json:"cropGroup,omitempty"`
	Crop           string  `json:"crop,omitempty"`
	AreaHa         float64 `json:"areaHa,omitempty"`
}

type ComparedScore struct {
	Available bool    `json:"available"`
	Score     float64 `json:"score"`
	Rating    string  `json:"rating"`
}

type ComparedParcel struct {
	Reference   string           `json:"reference"`
	Country     string           `json:"country"`
	Parcel      *Parcel          `json:"parcel,omitempty"`
	Solar       *SolarEstimate   `json:"solar,omitempty"`
	Agriculture *ComparedFarmUse `json:"agriculture,omitempty"`
	Score       *ComparedScore   `json:"score,omitempty"`
	Error       string           `json:"error,omitempty"`
}

type Comparison struct {
	Parcels []ComparedParcel `json:"parcels"`
	Total   int              `json:"total"`
}

type CompareItem struct {
	Reference string
	Country   string
}

type ResolveCandidate struct {
	Country    string  `json:"country"`
	Kind       string  `json:"kind"`
	Normalized string  `json:"normalized"`
	Confidence float64 `json:"confidence"`
	Supported  bool    `json:"supported"`
}

type ResolveResult struct {
	Input      string             `json:"input"`
	Candidates []ResolveCandidate `json:"candidates"`
	Ambiguous  bool               `json:"ambiguous"`
}

type ExportFormat string

const (
	ExportKML ExportFormat = "kml"
	ExportGPX ExportFormat = "gpx"
)
