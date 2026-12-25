package catastrogps

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestWatchlistLifecycle(t *testing.T) {
	watchlist := map[string]any{"id": "w1", "name": "Portfolio", "parcelCount": 2, "createdAt": "2026-12-01T10:00:00Z"}
	api := newFakeAPI(t, echoData(watchlist))
	client := api.client(t)
	ctx := context.Background()
	created, err := client.CreateWatchlist(ctx, "  Portfolio ")
	if err != nil || created.ID != "w1" || api.last().Body["name"] != "Portfolio" || api.last().Method != http.MethodPost {
		t.Fatalf("create %+v %v %+v", created, err, api.last())
	}
	if _, err := client.GetWatchlist(ctx, " w1 "); err != nil || api.last().Path != "/v1/watchlists/w1" {
		t.Fatalf("get %v %+v", err, api.last())
	}
	if _, err := client.DeleteWatchlist(ctx, "w1"); err != nil || api.last().Method != http.MethodDelete {
		t.Fatalf("delete %v %+v", err, api.last())
	}
	listAPI := newFakeAPI(t, echoData(map[string]any{"count": 1, "items": []any{watchlist}}))
	list, err := listAPI.client(t).ListWatchlists(ctx)
	if err != nil || list.Count != 1 || list.Items[0].ParcelCount != 2 {
		t.Fatalf("list %+v %v", list, err)
	}
}

func TestAddWatchlistParcels(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"watchlistId": "w1", "received": 2, "added": 1, "alreadyWatched": 0,
		"rejected": []any{map[string]any{"reference": "x", "reason": "unrecognised"}}, "organisationTotal": 1,
		"organisationLimit": 50000}))
	out, err := api.client(t).AddWatchlistParcels(context.Background(), "w1", []string{" 46250A01200034 ", "", "x"}, " ES ")
	if err != nil || out.Rejected[0].Reason != "unrecognised" || out.OrganisationLimit != 50000 {
		t.Fatalf("out %+v err %v", out, err)
	}
	req := api.last()
	refs := req.Body["references"].([]any)
	if req.Path != "/v1/watchlists/w1/parcels" || len(refs) != 2 || req.Body["country"] != "ES" {
		t.Fatalf("request %+v", req)
	}
	if _, err := api.client(t).AddWatchlistParcels(context.Background(), "w1", []string{"A"}, ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := api.last().Body["country"]; ok {
		t.Fatal("empty country must be omitted")
	}
}

func TestGrowthClientSideRefusals(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{}))
	client := api.client(t)
	ctx := context.Background()
	many := make([]string, MaxWatchlistReferences+1)
	for i := range many {
		many[i] = "R"
	}
	geometry := json.RawMessage(`{"type":"Polygon","coordinates":[]}`)
	cases := map[string]func() error{
		"empty references": func() error { _, err := client.AddWatchlistParcels(ctx, "w1", []string{" "}, ""); return err },
		"too many":         func() error { _, err := client.AddWatchlistParcels(ctx, "w1", many, ""); return err },
		"empty name":       func() error { _, err := client.CreateWatchlist(ctx, " "); return err },
		"empty id":         func() error { _, err := client.GetWatchlist(ctx, " "); return err },
		"empty reference":  func() error { _, err := client.RemoveWatchlistParcel(ctx, "w1", " "); return err },
		"zone name": func() error {
			_, err := client.CreateWatchZone(ctx, WatchZoneRequest{Name: " ", Geometry: geometry})
			return err
		},
		"zone neither": func() error { _, err := client.CreateWatchZone(ctx, WatchZoneRequest{Name: "z"}); return err },
		"zone both": func() error {
			_, err := client.CreateWatchZone(ctx, WatchZoneRequest{Name: "z", Geometry: geometry, MunicipalityCodes: []string{"1"}})
			return err
		},
		"unknown event": func() error {
			_, err := client.ListEvents(ctx, EventQuery{Types: []string{"weather_alert"}})
			return err
		},
		"http webhook": func() error {
			_, err := client.CreateWebhook(ctx, WebhookRequest{URL: "http://h.example.com"})
			return err
		},
		"webhook events": func() error {
			_, err := client.CreateWebhook(ctx, WebhookRequest{URL: "https://h.example.com", Events: []string{"x"}})
			return err
		},
		"empty webhook id": func() error { _, err := client.TestWebhook(ctx, " "); return err },
		"empty zone id":    func() error { _, err := client.DeleteWatchZone(ctx, ""); return err },
	}
	for name, run := range cases {
		if err := run(); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	if api.count() != 0 {
		t.Fatalf("refusals reached the API %d times", api.count())
	}
}

func TestWatchlistParcelsPageAndRemove(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if r.Method == http.MethodDelete {
			writeJSON(w, 200, ok(map[string]any{"reference": "600016-12/3", "removed": true}))
			return
		}
		writeJSON(w, 200, ok(map[string]any{"watchlistId": "w1", "count": 1, "nextCursor": "c2",
			"items": []any{map[string]any{"reference": "R", "country": "ES", "addedAt": "2026-12-01T10:00:00Z"}}}))
	})
	client := api.client(t)
	page, err := client.ListWatchlistParcels(context.Background(), "w1", "c1", 50)
	q := url.Values(api.last().Query)
	if err != nil || page.NextCursor != "c2" || q.Get("cursor") != "c1" || q.Get("limit") != "50" {
		t.Fatalf("page %+v err %v query %v", page, err, q)
	}
	if _, err := client.ListWatchlistParcels(context.Background(), "w1", "", 0); err != nil || len(api.last().Query) != 0 {
		t.Fatalf("defaults %v %v", err, api.last().Query)
	}
	removed, err := client.RemoveWatchlistParcel(context.Background(), "w1", "600016-12/3")
	if err != nil || !removed.Removed || api.last().RawPath != "/v1/watchlists/w1/parcels/600016-12%2F3" {
		t.Fatalf("remove %+v %v %+v", removed, err, api.last())
	}
}

func TestWatchZones(t *testing.T) {
	zone := map[string]any{"id": "z1", "name": "North", "kind": "polygon", "areaKm2": 76.3, "createdAt": "2026-12-01T10:00:00Z"}
	api := newFakeAPI(t, echoData(zone))
	client := api.client(t)
	ctx := context.Background()
	geometry := json.RawMessage(`{"type":"Polygon","coordinates":[[[0,40],[1,40],[1,41],[0,40]]]}`)
	got, err := client.CreateWatchZone(ctx, WatchZoneRequest{Name: "North", Geometry: geometry})
	if err != nil || got.AreaKm2 != 76.3 || api.last().Body["geometry"] == nil {
		t.Fatalf("create %+v %v %+v", got, err, api.last())
	}
	if _, err := client.CreateWatchZone(ctx, WatchZoneRequest{Name: "M", Country: "ES", MunicipalityCodes: []string{"46250"}}); err != nil {
		t.Fatal(err)
	}
	if api.last().Body["country"] != "ES" {
		t.Fatalf("munis body %+v", api.last().Body)
	}
	if _, err := client.GetWatchZone(ctx, "z1"); err != nil || api.last().Path != "/v1/watch-zones/z1" {
		t.Fatalf("get %v", err)
	}
	if _, err := client.DeleteWatchZone(ctx, "z1"); err != nil || api.last().Method != http.MethodDelete {
		t.Fatalf("delete %v", err)
	}
	listAPI := newFakeAPI(t, echoData(map[string]any{"count": 1, "items": []any{zone}}))
	if list, err := listAPI.client(t).ListWatchZones(ctx); err != nil || list.Count != 1 {
		t.Fatalf("list %+v %v", list, err)
	}
}

func TestListEvents(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"count": 1, "nextCursor": "c2", "items": []any{map[string]any{
		"id": "e1", "type": "hazard.fire", "createdAt": "2026-12-02T08:00:00Z", "data": map[string]any{"matches": []any{}}}}}))
	page, err := api.client(t).ListEvents(context.Background(), EventQuery{Since: "2026-12-01",
		Types: []string{EventHazardFire, EventHazardFlood}, Cursor: "c1", Limit: 10})
	q := url.Values(api.last().Query)
	if err != nil || page.Items[0].Type != EventHazardFire || q.Get("type") != "hazard.fire,hazard.flood" ||
		q.Get("since") != "2026-12-01" || q.Get("cursor") != "c1" || q.Get("limit") != "10" {
		t.Fatalf("page %+v err %v query %v", page, err, q)
	}
	if len(GrowthEventTypes) != 5 {
		t.Fatal("five event types")
	}
}

func TestWebhooks(t *testing.T) {
	webhook := map[string]any{"id": "h1", "url": "https://hooks.example.com/x", "events": []string{"hazard.fire"},
		"active": true, "consecutiveFailures": 0, "secret": "whsec_x"}
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/test"):
			writeJSON(w, 200, ok(map[string]any{"eventId": "e1", "sent": true}))
		case strings.HasSuffix(r.URL.Path, "/deliveries"):
			writeJSON(w, 200, ok(map[string]any{"webhookId": "h1", "count": 1, "items": []any{map[string]any{
				"id": "d1", "eventType": "hazard.fire", "status": "retrying", "attempt": 2, "statusCode": 503}}}))
		case r.URL.Path == "/v1/webhooks" && r.Method == http.MethodGet:
			writeJSON(w, 200, ok(map[string]any{"count": 1, "items": []any{webhook}}))
		default:
			writeJSON(w, 200, ok(webhook))
		}
	})
	client := api.client(t)
	ctx := context.Background()
	created, err := client.CreateWebhook(ctx, WebhookRequest{URL: " https://hooks.example.com/x ", Events: []string{EventHazardFire}})
	if err != nil || created.Secret != "whsec_x" || api.last().Body["url"] != "https://hooks.example.com/x" {
		t.Fatalf("create %+v %v %+v", created, err, api.last())
	}
	if list, err := client.ListWebhooks(ctx); err != nil || list.Count != 1 {
		t.Fatalf("list %v", err)
	}
	if _, err := client.GetWebhook(ctx, "h1"); err != nil {
		t.Fatal(err)
	}
	if sent, err := client.TestWebhook(ctx, "h1"); err != nil || !sent.Sent || api.last().Method != http.MethodPost {
		t.Fatalf("test %+v %v", sent, err)
	}
	deliveries, err := client.WebhookDeliveries(ctx, "h1", 20)
	if err != nil || deliveries.Items[0].Attempt != 2 || url.Values(api.last().Query).Get("limit") != "20" {
		t.Fatalf("deliveries %+v %v", deliveries, err)
	}
	if _, err := client.DeleteWebhook(ctx, "h1"); err != nil || api.last().Method != http.MethodDelete {
		t.Fatalf("delete %v", err)
	}
}

func TestGrowthPlanRequired(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 403, map[string]any{"success": false, "code": "KEY_PLAN_001", "message": "Growth plan"})
	})
	_, err := api.client(t).ListWatchlists(context.Background())
	if !errors.Is(err, ErrPlanRequired) || api.count() != 1 {
		t.Fatalf("err %v count %d", err, api.count())
	}
	badJSON := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"data":{"count":"many"}}`))
	})
	if _, err := badJSON.client(t).ListWatchZones(context.Background()); err == nil {
		t.Fatal("a wrong shape must fail")
	}
}

const (
	testSecret    = "whsec_test"
	testTimestamp = "1764662400"
	testBody      = `{"id":"e1","type":"hazard.fire","createdAt":"2026-12-02T08:00:00Z","data":{"matches":[]}}`
)

func serverSignature(body string) string {
	mac := hmac.New(sha256.New, []byte(testSecret))
	mac.Write([]byte(testTimestamp + "." + body))
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestVerifyWebhookSignature(t *testing.T) {
	now := time.Unix(1764662400+60, 0)
	if got := SignWebhookPayload(testSecret, testTimestamp, []byte(testBody)); got != serverSignature(testBody) {
		t.Fatalf("signature %s", got)
	}
	event, err := VerifyWebhookSignature([]byte(testBody), serverSignature(testBody), testTimestamp, testSecret, now, 0)
	if err != nil || event.Type != EventHazardFire {
		t.Fatalf("event %+v err %v", event, err)
	}
	cases := []struct {
		name                     string
		body, sig, stamp, secret string
		at                       time.Time
		tolerance                time.Duration
		want                     error
	}{
		{"tampered", strings.Replace(testBody, "fire", "flood", 1), serverSignature(testBody), testTimestamp, testSecret, now, 0, ErrWebhookSignature},
		{"other secret", testBody, serverSignature(testBody), testTimestamp, "whsec_other", now, 0, ErrWebhookSignature},
		{"empty secret", testBody, serverSignature(testBody), testTimestamp, "", now, 0, ErrWebhookMalformed},
		{"no scheme", testBody, serverSignature(testBody)[7:], testTimestamp, testSecret, now, 0, ErrWebhookMalformed},
		{"bad timestamp", testBody, serverSignature(testBody), "yesterday", testSecret, now, 0, ErrWebhookMalformed},
		{"stale", testBody, serverSignature(testBody), testTimestamp, testSecret, time.Unix(1764662400+301, 0), 0, ErrWebhookExpired},
		{"future", testBody, serverSignature(testBody), testTimestamp, testSecret, time.Unix(1764662400-301, 0), 0, ErrWebhookExpired},
		{"short", testBody, "sha256=abc", testTimestamp, testSecret, now, 0, ErrWebhookSignature},
		{"not json", "not json", serverSignature("not json"), testTimestamp, testSecret, now, 0, ErrWebhookBody},
	}
	for _, tc := range cases {
		if _, err := VerifyWebhookSignature([]byte(tc.body), tc.sig, tc.stamp, tc.secret, tc.at, tc.tolerance); !errors.Is(err, tc.want) {
			t.Errorf("%s: err %v, want %v", tc.name, err, tc.want)
		}
	}
	if _, err := VerifyWebhookSignature([]byte(testBody), serverSignature(testBody), testTimestamp, testSecret,
		time.Unix(1764662400+3600, 0), 2*time.Hour); err != nil {
		t.Fatalf("wider tolerance: %v", err)
	}
}
