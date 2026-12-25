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
)

const (
	MaxWatchlistReferences    = 10000
	EventNoticePublished      = "notice.published"
	EventOpportunityPublished = "opportunity.published"
	EventParcelChanged        = "parcel.changed"
	EventHazardFire           = "hazard.fire"
	EventHazardFlood          = "hazard.flood"
)

var GrowthEventTypes = []string{EventNoticePublished, EventOpportunityPublished, EventParcelChanged, EventHazardFire,
	EventHazardFlood}

type Watchlist struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	ParcelCount int    `json:"parcelCount"`
	CreatedAt   string `json:"createdAt"`
}

type WatchlistList struct {
	Count int         `json:"count"`
	Items []Watchlist `json:"items"`
}

type RejectedReference struct {
	Reference string `json:"reference"`
	Reason    string `json:"reason"`
}

type AddParcelsResult struct {
	WatchlistID       string              `json:"watchlistId"`
	Received          int                 `json:"received"`
	Added             int                 `json:"added"`
	AlreadyWatched    int                 `json:"alreadyWatched"`
	Rejected          []RejectedReference `json:"rejected"`
	OrganisationTotal int                 `json:"organisationTotal"`
	OrganisationLimit int                 `json:"organisationLimit"`
}

type WatchedParcel struct {
	Reference string `json:"reference"`
	Country   string `json:"country"`
	AddedAt   string `json:"addedAt"`
}

type WatchlistParcelPage struct {
	WatchlistID string          `json:"watchlistId"`
	Count       int             `json:"count"`
	Items       []WatchedParcel `json:"items"`
	NextCursor  string          `json:"nextCursor,omitempty"`
}

type WatchZoneRequest struct {
	Name              string          `json:"name"`
	Geometry          json.RawMessage `json:"geometry,omitempty"`
	Country           string          `json:"country,omitempty"`
	MunicipalityCodes []string        `json:"municipalityCodes,omitempty"`
}

type WatchZone struct {
	ID                string          `json:"id"`
	Name              string          `json:"name"`
	Kind              string          `json:"kind"`
	Country           string          `json:"country,omitempty"`
	MunicipalityCodes []string        `json:"municipalityCodes,omitempty"`
	Geometry          json.RawMessage `json:"geometry,omitempty"`
	AreaKm2           float64         `json:"areaKm2,omitempty"`
	CreatedAt         string          `json:"createdAt"`
}

type WatchZoneList struct {
	Count int         `json:"count"`
	Items []WatchZone `json:"items"`
}

type EventMatch struct {
	By          string   `json:"by"`
	WatchlistID string   `json:"watchlistId,omitempty"`
	ZoneID      string   `json:"zoneId,omitempty"`
	ZoneName    string   `json:"zoneName,omitempty"`
	Reference   string   `json:"reference,omitempty"`
	DistanceKm  *float64 `json:"distanceKm,omitempty"`
}

type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	CreatedAt string          `json:"createdAt"`
	Data      json.RawMessage `json:"data"`
}

type EventPage struct {
	Count      int     `json:"count"`
	Items      []Event `json:"items"`
	NextCursor string  `json:"nextCursor,omitempty"`
}

type EventQuery struct {
	Since  string
	Types  []string
	Cursor string
	Limit  int
}

type WebhookRequest struct {
	URL         string   `json:"url"`
	Events      []string `json:"events,omitempty"`
	Description string   `json:"description,omitempty"`
}

type Webhook struct {
	ID                  string   `json:"id"`
	URL                 string   `json:"url"`
	Description         string   `json:"description,omitempty"`
	Events              []string `json:"events"`
	Active              bool     `json:"active"`
	Secret              string   `json:"secret,omitempty"`
	ConsecutiveFailures int      `json:"consecutiveFailures"`
	LastSuccessAt       string   `json:"lastSuccessAt,omitempty"`
	LastFailureAt       string   `json:"lastFailureAt,omitempty"`
	DisabledAt          string   `json:"disabledAt,omitempty"`
	CreatedAt           string   `json:"createdAt,omitempty"`
}

type WebhookList struct {
	Count int       `json:"count"`
	Items []Webhook `json:"items"`
}

type WebhookDelivery struct {
	ID             string `json:"id"`
	EventID        string `json:"eventId,omitempty"`
	EventType      string `json:"eventType"`
	Status         string `json:"status"`
	Attempt        int    `json:"attempt"`
	StatusCode     int    `json:"statusCode,omitempty"`
	ResponseTimeMs int    `json:"responseTimeMs,omitempty"`
	Error          string `json:"error,omitempty"`
	NextRetryAt    string `json:"nextRetryAt,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

type WebhookDeliveries struct {
	WebhookID string            `json:"webhookId"`
	Count     int               `json:"count"`
	Items     []WebhookDelivery `json:"items"`
}

type Deleted struct {
	ID      string `json:"id"`
	Deleted bool   `json:"deleted"`
}

type RemovedParcel struct {
	Reference string `json:"reference"`
	Removed   bool   `json:"removed"`
}

type WebhookTest struct {
	EventID string `json:"eventId"`
	Sent    bool   `json:"sent"`
}

func idPath(prefix, id, what string) (string, error) {
	trimmed := strings.TrimSpace(id)
	if trimmed == "" {
		return "", fmt.Errorf("catastrogps: %s id must not be empty", what)
	}
	return prefix + "/" + url.PathEscape(trimmed), nil
}

func checkEvents(events []string) error {
	for _, event := range events {
		if !contains(GrowthEventTypes, event) {
			return fmt.Errorf("catastrogps: events must be among %s", strings.Join(GrowthEventTypes, ", "))
		}
	}
	return nil
}

func call[T any](ctx context.Context, c *Client, method, path string, query url.Values, body any) (*T, error) {
	resp, err := c.do(ctx, request{method: method, path: path, query: query, body: body})
	if err != nil {
		return nil, err
	}
	var out T
	if err := decodeData(resp.body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func callID[T any](ctx context.Context, c *Client, method, prefix, id, what, suffix string, query url.Values,
	body any) (*T, error) {
	path, err := idPath(prefix, id, what)
	if err != nil {
		return nil, err
	}
	return call[T](ctx, c, method, path+suffix, query, body)
}

func (c *Client) CreateWatchlist(ctx context.Context, name string) (*Watchlist, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("catastrogps: name must not be empty")
	}
	body := map[string]string{"name": strings.TrimSpace(name)}
	return call[Watchlist](ctx, c, http.MethodPost, "/v1/watchlists", nil, body)
}

func (c *Client) ListWatchlists(ctx context.Context) (*WatchlistList, error) {
	return call[WatchlistList](ctx, c, http.MethodGet, "/v1/watchlists", nil, nil)
}

func (c *Client) GetWatchlist(ctx context.Context, id string) (*Watchlist, error) {
	return callID[Watchlist](ctx, c, http.MethodGet, "/v1/watchlists", id, "watchlist", "", nil, nil)
}

func (c *Client) DeleteWatchlist(ctx context.Context, id string) (*Deleted, error) {
	return callID[Deleted](ctx, c, http.MethodDelete, "/v1/watchlists", id, "watchlist", "", nil, nil)
}

func (c *Client) AddWatchlistParcels(ctx context.Context, id string, references []string,
	country string) (*AddParcelsResult, error) {
	cleaned := make([]string, 0, len(references))
	for _, reference := range references {
		if trimmed := strings.TrimSpace(reference); trimmed != "" {
			cleaned = append(cleaned, trimmed)
		}
	}
	if len(cleaned) == 0 {
		return nil, errors.New("catastrogps: references must not be empty")
	}
	if len(cleaned) > MaxWatchlistReferences {
		return nil, fmt.Errorf("catastrogps: a call takes up to %d references", MaxWatchlistReferences)
	}
	body := struct {
		References []string `json:"references"`
		Country    string   `json:"country,omitempty"`
	}{References: cleaned, Country: strings.TrimSpace(country)}
	return callID[AddParcelsResult](ctx, c, http.MethodPost, "/v1/watchlists", id, "watchlist", "/parcels", nil, body)
}

func pageQuery(cursor string, limit int) url.Values {
	query := url.Values{}
	if cursor != "" {
		query.Set("cursor", cursor)
	}
	if limit > 0 {
		query.Set("limit", strconv.Itoa(limit))
	}
	return query
}

func (c *Client) ListWatchlistParcels(ctx context.Context, id, cursor string, limit int) (*WatchlistParcelPage, error) {
	return callID[WatchlistParcelPage](ctx, c, http.MethodGet, "/v1/watchlists", id, "watchlist", "/parcels",
		pageQuery(cursor, limit), nil)
}

func (c *Client) RemoveWatchlistParcel(ctx context.Context, id, reference string) (*RemovedParcel, error) {
	trimmed := strings.TrimSpace(reference)
	if trimmed == "" {
		return nil, errors.New("catastrogps: reference must not be empty")
	}
	return callID[RemovedParcel](ctx, c, http.MethodDelete, "/v1/watchlists", id, "watchlist",
		"/parcels/"+url.PathEscape(trimmed), nil, nil)
}

func (c *Client) CreateWatchZone(ctx context.Context, zone WatchZoneRequest) (*WatchZone, error) {
	if strings.TrimSpace(zone.Name) == "" {
		return nil, errors.New("catastrogps: name must not be empty")
	}
	if (len(zone.Geometry) > 0) == (len(zone.MunicipalityCodes) > 0) {
		return nil, errors.New("catastrogps: send either Geometry or Country with MunicipalityCodes")
	}
	return call[WatchZone](ctx, c, http.MethodPost, "/v1/watch-zones", nil, zone)
}

func (c *Client) ListWatchZones(ctx context.Context) (*WatchZoneList, error) {
	return call[WatchZoneList](ctx, c, http.MethodGet, "/v1/watch-zones", nil, nil)
}

func (c *Client) GetWatchZone(ctx context.Context, id string) (*WatchZone, error) {
	return callID[WatchZone](ctx, c, http.MethodGet, "/v1/watch-zones", id, "watch zone", "", nil, nil)
}

func (c *Client) DeleteWatchZone(ctx context.Context, id string) (*Deleted, error) {
	return callID[Deleted](ctx, c, http.MethodDelete, "/v1/watch-zones", id, "watch zone", "", nil, nil)
}

func (c *Client) ListEvents(ctx context.Context, q EventQuery) (*EventPage, error) {
	if err := checkEvents(q.Types); err != nil {
		return nil, err
	}
	query := pageQuery(q.Cursor, q.Limit)
	if q.Since != "" {
		query.Set("since", q.Since)
	}
	if len(q.Types) > 0 {
		query.Set("type", strings.Join(q.Types, ","))
	}
	return call[EventPage](ctx, c, http.MethodGet, "/v1/events", query, nil)
}

func (c *Client) CreateWebhook(ctx context.Context, req WebhookRequest) (*Webhook, error) {
	req.URL = strings.TrimSpace(req.URL)
	if !strings.HasPrefix(req.URL, "https://") {
		return nil, errors.New("catastrogps: url must be an https address")
	}
	if err := checkEvents(req.Events); err != nil {
		return nil, err
	}
	return call[Webhook](ctx, c, http.MethodPost, "/v1/webhooks", nil, req)
}

func (c *Client) ListWebhooks(ctx context.Context) (*WebhookList, error) {
	return call[WebhookList](ctx, c, http.MethodGet, "/v1/webhooks", nil, nil)
}

func (c *Client) GetWebhook(ctx context.Context, id string) (*Webhook, error) {
	return callID[Webhook](ctx, c, http.MethodGet, "/v1/webhooks", id, "webhook", "", nil, nil)
}

func (c *Client) DeleteWebhook(ctx context.Context, id string) (*Deleted, error) {
	return callID[Deleted](ctx, c, http.MethodDelete, "/v1/webhooks", id, "webhook", "", nil, nil)
}

func (c *Client) TestWebhook(ctx context.Context, id string) (*WebhookTest, error) {
	return callID[WebhookTest](ctx, c, http.MethodPost, "/v1/webhooks", id, "webhook", "/test", nil, nil)
}

func (c *Client) WebhookDeliveries(ctx context.Context, id string, limit int) (*WebhookDeliveries, error) {
	return callID[WebhookDeliveries](ctx, c, http.MethodGet, "/v1/webhooks", id, "webhook", "/deliveries",
		pageQuery("", limit), nil)
}
