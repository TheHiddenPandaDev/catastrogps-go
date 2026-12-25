package catastrogps

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

var notice = map[string]any{"id": "n1", "country": "ES", "source": "boe_es", "kind": "expropriation", "publishedAt": "2026-11-30",
	"title": "Anuncio", "url": "https://www.boe.es/x", "municipalities": []string{}, "municipalityCodes": []string{}}

func TestParcelNotices(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"reference": "R1", "count": 1, "items": []any{notice}}))
	out, err := api.client(t).ParcelNotices(context.Background(), " R1 ", 5)
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/parcels/R1/notices" || url.Values(req.Query).Get("limit") != "5" || out.Items[0].Kind != "expropriation" {
		t.Fatalf("request %+v out %+v", req, out)
	}
	if _, err := api.client(t).ParcelNotices(context.Background(), "R1", 0); err != nil {
		t.Fatal(err)
	}
	if _, ok := api.last().Query["limit"]; ok {
		t.Fatal("limit must not be sent when zero")
	}
}

func TestSearchNoticesSendsEveryFilter(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"count": 1, "items": []any{notice}, "nextCursor": "c2"}))
	yes := true
	page, err := api.client(t).SearchNotices(context.Background(), NoticeSearch{Country: "ES", MunicipalityCode: "33024",
		Municipality: "GIJON", Kind: "planning", From: "2026-01-01", To: "2026-02-01", HasParcels: &yes, Cursor: "c1", Limit: 3})
	if err != nil {
		t.Fatal(err)
	}
	q := url.Values(api.last().Query)
	for key, want := range map[string]string{"country": "ES", "municipalityCode": "33024", "municipality": "GIJON", "kind": "planning",
		"from": "2026-01-01", "to": "2026-02-01", "hasParcels": "true", "cursor": "c1", "limit": "3"} {
		if q.Get(key) != want {
			t.Fatalf("%s = %q", key, q.Get(key))
		}
	}
	if page.NextCursor != "c2" {
		t.Fatalf("page %+v", page)
	}
	if _, err := api.client(t).SearchNotices(context.Background(), NoticeSearch{}); err != nil {
		t.Fatal(err)
	}
	if len(api.last().Query) != 0 {
		t.Fatalf("empty search sent %v", api.last().Query)
	}
}

func TestParcelChanges(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"reference": "R", "country": "ES", "monitored": true, "count": 1,
		"items": []any{map[string]any{"type": "surface", "severity": "warning", "detectedAt": "2026-10-02T03:12:44Z",
			"before": map[string]any{"areaM2": 100}, "after": map[string]any{"areaM2": 110}}}}))
	out, err := api.client(t).ParcelChanges(context.Background(), "R", "es", "2026-01-01")
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/parcels/R/changes" || url.Values(req.Query).Get("since") != "2026-01-01" || url.Values(req.Query).Get("country") != "ES" {
		t.Fatalf("request %+v", req)
	}
	if !out.Monitored || *out.Items[0].After.AreaM2 != 110 {
		t.Fatalf("out %+v", out)
	}
}

func TestReportLayers(t *testing.T) {
	for _, layer := range ReportLayers {
		api := newFakeAPI(t, echoData(map[string]any{"reference": "R", "country": "ES", "layer": layer,
			"items": []any{map[string]any{"key": "k", "level": "low", "summary": "S."}}, "attribution": ReportLayerAttribution}))
		out, err := api.client(t).ReportLayer(context.Background(), "R", layer, "ES")
		if err != nil {
			t.Fatal(err)
		}
		if api.last().Path != "/v1/parcels/R/"+layer || out.Attribution != ReportLayerAttribution || out.Items[0].Level != "low" {
			t.Fatalf("%s: %+v", layer, out)
		}
	}
	api := newFakeAPI(t, echoData(map[string]any{}))
	if _, err := api.client(t).ReportLayer(context.Background(), "R", "market", ""); err == nil || !strings.Contains(err.Error(), "layer must be one of") {
		t.Fatalf("err %v", err)
	}
	if _, err := api.client(t).ReportLayer(context.Background(), " ", "risks", ""); err == nil {
		t.Fatal("empty reference accepted")
	}
	if api.count() != 0 {
		t.Fatal("no request expected")
	}
}

func TestPlanErrorsAreTypedAndNotRetried(t *testing.T) {
	cases := []struct {
		status int
		code   string
		target error
	}{
		{http.StatusForbidden, "KEY_PLAN_001", ErrPlanRequired},
		{http.StatusTooManyRequests, "KEY_LAYER_001", ErrPlanLimit},
		{http.StatusTooManyRequests, "BAT_015", ErrPlanLimit},
	}
	for _, tc := range cases {
		api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
			w.Header().Set("Retry-After", "1")
			writeJSON(w, tc.status, fail(tc.code, "nope", nil))
		})
		_, err := api.client(t, WithMaxRetries(3)).ReportLayer(context.Background(), "R", ReportLayerRisks, "")
		if !errors.Is(err, tc.target) {
			t.Fatalf("%s: %v", tc.code, err)
		}
		if tc.target == ErrPlanRequired && !errors.Is(err, ErrForbidden) {
			t.Fatal("plan required must also be forbidden")
		}
		if api.count() != 1 {
			t.Fatalf("%s retried %d times", tc.code, api.count())
		}
	}
}

func TestSubmitBatch(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusAccepted, ok(map[string]any{"id": "b1", "status": "pending", "layers": []string{"parcel"},
			"referenceCount": 2, "unitsCharged": 2, "createdAt": "2026-12-01T10:00:00Z", "results": []any{}}))
	})
	out, err := api.client(t).SubmitBatch(context.Background(), BatchRequest{References: []string{" A1 ", "", "B2"},
		Layers: []string{LayerParcel, LayerNotices}, Country: " ES "})
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Method != http.MethodPost || req.Path != "/v1/batch" || req.Body["country"] != "ES" {
		t.Fatalf("request %+v", req)
	}
	refs := req.Body["references"].([]any)
	if len(refs) != 2 || refs[0] != "A1" || out.UnitsCharged != 2 {
		t.Fatalf("refs %v out %+v", refs, out)
	}
}

func TestSubmitBatchValidation(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{}))
	c := api.client(t)
	tooMany := make([]string, MaxBatchReferences+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("R%d", i)
	}
	cases := map[string]BatchRequest{
		"must not be empty":    {References: []string{" "}},
		"up to 1000":           {References: tooMany},
		"layers must be among": {References: []string{"A"}, Layers: []string{"market"}},
	}
	for want, req := range cases {
		if _, err := c.SubmitBatch(context.Background(), req); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("%s: %v", want, err)
		}
	}
	if _, err := c.GetBatch(context.Background(), " "); err == nil {
		t.Fatal("empty id accepted")
	}
	if _, err := c.BatchCSV(context.Background(), ""); err == nil {
		t.Fatal("empty id accepted")
	}
	if api.count() != 0 {
		t.Fatal("no request expected")
	}
}

func TestGetBatchCSVAndWait(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if r.URL.Query().Get("format") == "csv" {
			w.Header().Set("Content-Type", "text/csv")
			_, _ = w.Write([]byte("index,reference\n0,A1\n"))
			return
		}
		status := "processing"
		if n >= 2 {
			status = "completed"
		}
		writeJSON(w, 200, ok(map[string]any{"id": "b1", "status": status, "layers": []string{"parcel"}, "results": []any{
			map[string]any{"index": 0, "reference": "A1", "status": "ok", "layers": map[string]any{"parcel": map[string]any{"reference": "A1"}}}}}))
	})
	c := api.client(t)
	c.sleep = func(ctx context.Context, d time.Duration) error { return nil }
	batch, err := c.WaitBatch(context.Background(), "b1", 0)
	if err != nil {
		t.Fatal(err)
	}
	if !batch.Finished() || string(batch.Results[0].Layers["parcel"]) != `{"reference":"A1"}` {
		t.Fatalf("batch %+v", batch)
	}
	csv, err := c.BatchCSV(context.Background(), "b1")
	if err != nil || string(csv) != "index,reference\n0,A1\n" {
		t.Fatalf("csv %q %v", csv, err)
	}
}

func TestWaitBatchStopsOnErrorsAndCancellation(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			writeJSON(w, 404, fail("BAT_017", "no batch", nil))
			return
		}
		writeJSON(w, 200, ok(map[string]any{"id": "b1", "status": "processing"}))
	})
	c := api.client(t)
	if _, err := c.WaitBatch(context.Background(), "b1", time.Millisecond); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.WaitBatch(ctx, "b1", time.Millisecond); err == nil {
		t.Fatal("cancelled wait must fail")
	}
	for _, status := range []string{"partial_failure", "failed"} {
		if !(&Batch{Status: status}).Finished() {
			t.Fatal(status)
		}
	}
}

func TestStartupCallsSurfaceAPIErrors(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 400, fail("VALIDATION_ERROR", "bad", nil))
	})
	c := api.client(t)
	ctx := context.Background()
	calls := map[string]func() error{
		"notices":       func() error { _, err := c.ParcelNotices(ctx, "R", 1); return err },
		"search":        func() error { _, err := c.SearchNotices(ctx, NoticeSearch{}); return err },
		"changes":       func() error { _, err := c.ParcelChanges(ctx, "R", "", ""); return err },
		"submit":        func() error { _, err := c.SubmitBatch(ctx, BatchRequest{References: []string{"A"}}); return err },
		"get":           func() error { _, err := c.GetBatch(ctx, "b1"); return err },
		"csv":           func() error { _, err := c.BatchCSV(ctx, "b1"); return err },
		"wait":          func() error { _, err := c.WaitBatch(ctx, "b1", time.Millisecond); return err },
		"empty notices": func() error { _, err := c.ParcelNotices(ctx, " ", 0); return err },
		"empty changes": func() error { _, err := c.ParcelChanges(ctx, "", "", ""); return err },
	}
	for name, call := range calls {
		if err := call(); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}
}
