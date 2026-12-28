package catastrogps

import "context"

type CropHistoryOptions struct {
	Country  string
	From     int
	To       int
	Language string
}

type CropGroup struct {
	Group string `json:"group"`
	Name  string `json:"name"`
}

type DeclaredCrop struct {
	CropGroup
	Code         string  `json:"code"`
	OfficialName string  `json:"officialName,omitempty"`
	AreaHa       float64 `json:"areaHa"`
	Share        float64 `json:"share"`
}

type CropCampaign struct {
	Year          int            `json:"year"`
	Status        string         `json:"status"`
	DeclaredShare float64        `json:"declaredShare"`
	MainCrop      *CropGroup     `json:"mainCrop,omitempty"`
	Crops         []DeclaredCrop `json:"crops,omitempty"`
}

type RepeatedCrop struct {
	CropGroup
	Campaigns int `json:"campaigns"`
	LastYear  int `json:"lastYear"`
}

type LatestCrop struct {
	CropGroup
	Since int `json:"since"`
}

type CropHistorySummary struct {
	Campaigns               int            `json:"campaigns"`
	DeclaredCampaigns       int            `json:"declaredCampaigns"`
	DifferentMainCrops      int            `json:"differentMainCrops"`
	MainCrops               []RepeatedCrop `json:"mainCrops"`
	LatestMainCrop          *LatestCrop    `json:"latestMainCrop,omitempty"`
	PermanentGrasslandSince int            `json:"permanentGrasslandSince,omitempty"`
}

type CropHistorySource struct {
	LicensedSource
	Territory string `json:"territory"`
}

type CropHistory struct {
	Reference   string              `json:"reference"`
	Country     string              `json:"country"`
	Territory   string              `json:"territory"`
	Surface     float64             `json:"surface"`
	From        int                 `json:"from"`
	To          int                 `json:"to"`
	Summary     CropHistorySummary  `json:"summary"`
	Campaigns   []CropCampaign      `json:"campaigns"`
	Notice      string              `json:"notice"`
	Sources     []CropHistorySource `json:"sources"`
	Attribution string              `json:"attribution"`
}

func (c *Client) ParcelCropHistory(
	ctx context.Context, reference string, opts CropHistoryOptions,
) (*CropHistory, error) {
	q := countryQuery(opts.Country)
	setInt(q, "from", opts.From)
	setInt(q, "to", opts.To)
	setIf(q, "lang", opts.Language)
	return callParcel[CropHistory](ctx, c, reference, "/crop-history", q)
}
