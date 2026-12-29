package catastrogps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	MaxBatchReferences     = 1000
	defaultBatchPollEvery  = 5 * time.Second
	batchStatusCompleted   = "completed"
	batchStatusPartial     = "partial_failure"
	batchStatusFailed      = "failed"
	resultsWhileWaiting    = 1
	LayerParcel            = "parcel"
	LayerGrid              = "grid"
	LayerPlanning          = "planning"
	LayerLandValue         = "land-value"
	LayerSales             = "sales"
	LayerBuildings         = "buildings"
	LayerEnergy            = "energy"
	LayerWeather           = "weather"
	LayerEUDR              = "eudr"
	LayerCompanies         = "companies"
	LayerNotices           = "notices"
	LayerChanges           = "changes"
	LayerCropHistory       = "crop-history"
	LayerBuildingPermits   = "building-permits"
	ReportLayerRisks       = "risks"
	ReportLayerWater       = "water"
	ReportLayerSoil        = "soil"
	ReportLayerProtections = "protections"
	ReportLayerServices    = "services"
	ReportLayerAttribution = "Source: Catastro GPS"
)

var (
	ReportLayers = []string{ReportLayerRisks, ReportLayerWater, ReportLayerSoil, ReportLayerProtections, ReportLayerServices}
	BatchLayers  = []string{
		LayerParcel, ReportLayerRisks, ReportLayerWater, ReportLayerSoil, ReportLayerProtections, ReportLayerServices,
		LayerGrid, LayerPlanning, LayerLandValue, LayerSales, LayerBuildings, LayerEnergy, LayerWeather, LayerEUDR,
		LayerCompanies, LayerNotices, LayerChanges, LayerCropHistory, LayerBuildingPermits,
	}
)

type NoticeMatch struct {
	Kind       string  `json:"kind"`
	Confidence float64 `json:"confidence"`
}

type NoticeParcel struct {
	Reference  string  `json:"reference"`
	Confidence float64 `json:"confidence,omitempty"`
}

type Notice struct {
	ID                string         `json:"id"`
	Country           string         `json:"country"`
	Source            string         `json:"source"`
	Kind              string         `json:"kind"`
	PublishedAt       string         `json:"publishedAt"`
	Issuer            string         `json:"issuer,omitempty"`
	Title             string         `json:"title"`
	URL               string         `json:"url"`
	PDFURL            string         `json:"pdfUrl,omitempty"`
	Municipalities    []string       `json:"municipalities"`
	MunicipalityCodes []string       `json:"municipalityCodes"`
	Match             *NoticeMatch   `json:"match,omitempty"`
	Parcels           []NoticeParcel `json:"parcels,omitempty"`
}

type ParcelNotices struct {
	Reference string   `json:"reference"`
	Count     int      `json:"count"`
	Items     []Notice `json:"items"`
}

type NoticePage struct {
	Count      int      `json:"count"`
	Items      []Notice `json:"items"`
	NextCursor string   `json:"nextCursor,omitempty"`
}

type NoticeSearch struct {
	Country          string
	MunicipalityCode string
	Municipality     string
	Kind             string
	From             string
	To               string
	HasParcels       *bool
	Cursor           string
	Limit            int
}

type ChangeValue struct {
	AreaM2 *float64 `json:"areaM2,omitempty"`
	Use    string   `json:"use,omitempty"`
}

type ParcelChange struct {
	Type       string       `json:"type"`
	Severity   string       `json:"severity"`
	DetectedAt string       `json:"detectedAt"`
	Before     *ChangeValue `json:"before,omitempty"`
	After      *ChangeValue `json:"after,omitempty"`
}

type ParcelChanges struct {
	Reference     string         `json:"reference"`
	Country       string         `json:"country"`
	Monitored     bool           `json:"monitored"`
	LastCheckedAt string         `json:"lastCheckedAt,omitempty"`
	Since         string         `json:"since,omitempty"`
	Count         int            `json:"count"`
	Items         []ParcelChange `json:"items"`
}

type LayerItem struct {
	Key     string `json:"key"`
	Level   string `json:"level"`
	Summary string `json:"summary"`
}

type ReportLayer struct {
	Reference   string      `json:"reference"`
	Country     string      `json:"country"`
	Address     string      `json:"address,omitempty"`
	Layer       string      `json:"layer"`
	Items       []LayerItem `json:"items"`
	Attribution string      `json:"attribution"`
}

type BatchReference struct {
	Reference       string `json:"reference,omitempty"`
	Address         string `json:"address,omitempty"`
	Country         string `json:"country,omitempty"`
	ProducerName    string `json:"producerName,omitempty"`
	ProductionPlace string `json:"productionPlace,omitempty"`
	Days
}

type BatchRequest struct {
	References         []string         `json:"references"`
	Layers             []string         `json:"layers,omitempty"`
	Country            string           `json:"country,omitempty"`
	DetailedReferences []BatchReference `json:"-"`
	Days
}

type batchBody struct {
	References []any    `json:"references"`
	Layers     []string `json:"layers,omitempty"`
	Country    string   `json:"country,omitempty"`
	Days
}

type BatchPageOptions struct {
	Cursor string
	Limit  int
}

type SimilarAddress struct {
	Reference string `json:"reference,omitempty"`
	Address   string `json:"address"`
}

type BatchResult struct {
	Index            int                        `json:"index"`
	Reference        string                     `json:"reference"`
	Address          string                     `json:"address,omitempty"`
	MatchedAddress   string                     `json:"matchedAddress,omitempty"`
	Status           string                     `json:"status"`
	Country          string                     `json:"country,omitempty"`
	Units            *int                       `json:"units,omitempty"`
	Layers           map[string]json.RawMessage `json:"layers,omitempty"`
	LayerErrors      map[string]string          `json:"layerErrors,omitempty"`
	Error            string                     `json:"error,omitempty"`
	SimilarAddresses []SimilarAddress           `json:"similarAddresses,omitempty"`
}

type Batch struct {
	ID             string        `json:"id"`
	Status         string        `json:"status"`
	Country        string        `json:"country,omitempty"`
	Layers         []string      `json:"layers"`
	ReferenceCount int           `json:"referenceCount"`
	Processed      int           `json:"processed"`
	Succeeded      int           `json:"succeeded"`
	Failed         int           `json:"failed"`
	UnitsCharged   int           `json:"unitsCharged"`
	UnitsReturned  *int          `json:"unitsReturned,omitempty"`
	CreatedAt      string        `json:"createdAt"`
	StartedAt      string        `json:"startedAt,omitempty"`
	CompletedAt    string        `json:"completedAt,omitempty"`
	Summary        BatchSummary  `json:"summary,omitempty"`
	Results        []BatchResult `json:"results"`
	NextCursor     string        `json:"nextCursor,omitempty"`
}

type BatchSummary map[string]map[string]map[string]int

func (b *Batch) Finished() bool {
	switch b.Status {
	case batchStatusCompleted, batchStatusPartial, batchStatusFailed:
		return true
	}
	return false
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}
	return false
}

func (c *Client) ParcelNotices(ctx context.Context, reference string, limit int) (*ParcelNotices, error) {
	path, err := parcelPath(reference, "/notices")
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	var out ParcelNotices
	if err := c.getJSON(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) SearchNotices(ctx context.Context, search NoticeSearch) (*NoticePage, error) {
	q := url.Values{}
	setIf(q, "country", search.Country)
	setIf(q, "municipalityCode", search.MunicipalityCode)
	setIf(q, "municipality", search.Municipality)
	setIf(q, "kind", search.Kind)
	setIf(q, "from", search.From)
	setIf(q, "to", search.To)
	setIf(q, "cursor", search.Cursor)
	if search.HasParcels != nil {
		q.Set("hasParcels", strconv.FormatBool(*search.HasParcels))
	}
	if search.Limit > 0 {
		q.Set("limit", strconv.Itoa(search.Limit))
	}
	var out NoticePage
	if err := c.getJSON(ctx, "/v1/notices", q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ParcelChanges(ctx context.Context, reference, country, since string) (*ParcelChanges, error) {
	path, err := parcelPath(reference, "/changes")
	if err != nil {
		return nil, err
	}
	q := countryQuery(country)
	setIf(q, "since", since)
	var out ParcelChanges
	if err := c.getJSON(ctx, path, q, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ReportLayer(ctx context.Context, reference, layer, country string) (*ReportLayer, error) {
	if !contains(ReportLayers, layer) {
		return nil, fmt.Errorf("catastrogps: layer must be one of %s", strings.Join(ReportLayers, ", "))
	}
	return getParcelData[ReportLayer](ctx, c, reference, "/"+layer, country)
}

func (c *Client) SearchRisks(ctx context.Context, address, country string) (*ReportLayer, error) {
	trimmed := strings.TrimSpace(address)
	if trimmed == "" {
		return nil, errors.New("catastrogps: address must not be empty")
	}
	q := countryQuery(country)
	q.Set("address", trimmed)
	return call[ReportLayer](ctx, c, http.MethodGet, "/v1/search/risks", q, nil)
}

func (r BatchReference) trimmed() BatchReference {
	r.Reference = strings.TrimSpace(r.Reference)
	r.Address = strings.TrimSpace(r.Address)
	if r.Reference != "" {
		r.Address = ""
	}
	return r
}

func (r BatchRequest) body() (*batchBody, error) {
	body := &batchBody{Layers: r.Layers, Country: strings.TrimSpace(r.Country), Days: r.Days}
	everyReferenceHasDays := true
	for _, reference := range r.References {
		if trimmed := strings.TrimSpace(reference); trimmed != "" {
			body.References = append(body.References, trimmed)
			everyReferenceHasDays = false
		}
	}
	for _, detailed := range r.DetailedReferences {
		reference := detailed.trimmed()
		if reference.Reference == "" && reference.Address == "" {
			continue
		}
		if reference.Address != "" && reference.Country == "" && body.Country == "" {
			return nil, errors.New("catastrogps: an address needs its country: set Country next to it or in the request")
		}
		body.References = append(body.References, reference)
		everyReferenceHasDays = everyReferenceHasDays && reference.Days.complete()
	}
	if len(body.References) == 0 {
		return nil, errors.New("catastrogps: references must not be empty")
	}
	if len(body.References) > MaxBatchReferences {
		return nil, fmt.Errorf("catastrogps: a batch takes up to %d references", MaxBatchReferences)
	}
	for _, layer := range r.Layers {
		if !contains(BatchLayers, layer) {
			return nil, fmt.Errorf("catastrogps: layers must be among %s", strings.Join(BatchLayers, ", "))
		}
	}
	if contains(r.Layers, LayerWeather) && !r.Days.complete() && !everyReferenceHasDays {
		return nil, errors.New("catastrogps: weather needs a day: set Days in the request or in every reference")
	}
	return body, nil
}

func (c *Client) SubmitBatch(ctx context.Context, req BatchRequest) (*Batch, error) {
	body, err := req.body()
	if err != nil {
		return nil, err
	}
	return call[Batch](ctx, c, http.MethodPost, "/v1/batch", nil, body)
}

func batchPath(id string) (string, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return "", errors.New("catastrogps: batch id must not be empty")
	}
	return "/v1/batch/" + url.PathEscape(trimmed), nil
}

func (c *Client) GetBatch(ctx context.Context, id string) (*Batch, error) {
	return c.GetBatchPage(ctx, id, BatchPageOptions{})
}

func (c *Client) GetBatchPage(ctx context.Context, id string, opts BatchPageOptions) (*Batch, error) {
	path, err := batchPath(id)
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	setPage(q, opts.Cursor, opts.Limit)
	return call[Batch](ctx, c, http.MethodGet, path, q, nil)
}

func (c *Client) BatchPages(id string, opts BatchPageOptions) *Pager[Batch] {
	return newPager(opts.Cursor, func(ctx context.Context, cursor string) (*Batch, error) {
		opts.Cursor = cursor
		return c.GetBatchPage(ctx, id, opts)
	}, func(page *Batch) string { return page.NextCursor })
}

func (c *Client) BatchCSV(ctx context.Context, id string) ([]byte, error) {
	path, err := batchPath(id)
	if err != nil {
		return nil, err
	}
	return c.getFile(ctx, path, url.Values{}, fileCSV)
}

func (c *Client) BatchGeoJSON(ctx context.Context, id string) ([]byte, error) {
	path, err := batchPath(id)
	if err != nil {
		return nil, err
	}
	return c.getFile(ctx, path, url.Values{}, fileGeoJSON)
}

func (c *Client) WaitBatch(ctx context.Context, id string, every time.Duration) (*Batch, error) {
	if every <= 0 {
		every = defaultBatchPollEvery
	}
	for {
		batch, err := c.GetBatchPage(ctx, id, BatchPageOptions{Limit: resultsWhileWaiting})
		if err != nil {
			return nil, err
		}
		if batch.Finished() && batch.NextCursor != "" {
			return c.wholeBatch(ctx, id)
		}
		if batch.Finished() {
			return batch, nil
		}
		if err := c.sleep(ctx, every); err != nil {
			return nil, err
		}
	}
}

func (c *Client) wholeBatch(ctx context.Context, id string) (*Batch, error) {
	first, err := c.GetBatch(ctx, id)
	if err != nil || first.NextCursor == "" {
		return first, err
	}
	pages := c.BatchPages(id, BatchPageOptions{Cursor: first.NextCursor})
	for pages.Next(ctx) {
		first.Results = append(first.Results, pages.Page().Results...)
	}
	if pages.Err() != nil {
		return nil, pages.Err()
	}
	first.NextCursor = ""
	return first, nil
}
