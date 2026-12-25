package catastrogps

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

var reportQueued = map[string]any{"id": "r1", "status": "queued", "reference": "46250A01200034", "language": "es",
	"branding": true, "charge": map[string]any{"amount": "19.95", "currency": "EUR", "status": "charged"}}

func reportWith(status string) map[string]any {
	out := map[string]any{}
	for k, v := range reportQueued {
		out[k] = v
	}
	out["status"] = status
	if status == ReportStatusSucceeded {
		out["download"] = map[string]any{"url": "https://signed/r1.pdf", "expiresAt": "x"}
	}
	return out
}

func TestBrandingCalls(t *testing.T) {
	branding := map[string]any{"companyName": "Acme", "primaryColor": "#0F766E", "logo": nil}
	api := newFakeAPI(t, echoData(branding))
	client := api.client(t)
	ctx := context.Background()
	got, err := client.GetBranding(ctx)
	if err != nil || got.CompanyName != "Acme" || api.last().Path != "/v1/branding" {
		t.Fatalf("get %+v %v", got, err)
	}
	if _, err := client.SetBranding(ctx, BrandingRequest{CompanyName: " Acme ", PrimaryColor: "0F766E"}); err != nil {
		t.Fatal(err)
	}
	if api.last().Method != http.MethodPut || api.last().Body["companyName"] != "Acme" || api.last().Body["website"] != nil {
		t.Fatalf("set %+v", api.last())
	}
	if _, err := client.DeleteLogo(ctx); err != nil || api.last().Method != http.MethodDelete {
		t.Fatalf("delete %v %+v", err, api.last())
	}
}

func TestUploadLogoSendsTheRawImage(t *testing.T) {
	var gotType, gotBody string
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, ok(map[string]any{"companyName": "Acme", "logo": map[string]any{"sourceFormat": "svg"}}))
	})
	client := api.client(t)
	api.server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		gotType, gotBody = r.Header.Get("Content-Type"), string(raw)
		writeJSON(w, 200, ok(map[string]any{"companyName": "Acme", "logo": map[string]any{"sourceFormat": "svg"}}))
	})
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`)
	out, err := client.UploadLogo(context.Background(), svg, "")
	if err != nil || out.Logo == nil || out.Logo.SourceFormat != "svg" {
		t.Fatalf("upload %+v %v", out, err)
	}
	if gotType != "image/svg+xml" || gotBody != string(svg) {
		t.Fatalf("type %q body %q", gotType, gotBody)
	}
	if _, err := client.UploadLogo(context.Background(), []byte{1}, "image/png"); err != nil || gotType != "image/png" {
		t.Fatalf("explicit type %v %q", err, gotType)
	}
}

func TestLogoContentType(t *testing.T) {
	if got, _ := LogoContentType([]byte{0x89, 'P', 'N', 'G', 1}); got != "image/png" {
		t.Fatal(got)
	}
	long := append([]byte(strings.Repeat(" ", 2000)), []byte("<svg")...)
	if _, err := LogoContentType(long); err == nil {
		t.Fatal("svg tag after the sniffed head must not count")
	}
}

func TestBrandingClientSideRefusals(t *testing.T) {
	api := newFakeAPI(t, echoData(nil))
	client := api.client(t)
	ctx := context.Background()
	checks := []error{}
	_, err := client.SetBranding(ctx, BrandingRequest{CompanyName: " "})
	checks = append(checks, err)
	_, err = client.SetBranding(ctx, BrandingRequest{CompanyName: "A", PrimaryColor: "teal"})
	checks = append(checks, err)
	_, err = client.UploadLogo(ctx, nil, "")
	checks = append(checks, err)
	_, err = client.UploadLogo(ctx, make([]byte, MaxLogoBytes+1), "")
	checks = append(checks, err)
	_, err = client.UploadLogo(ctx, []byte{1, 2}, "")
	checks = append(checks, err)
	_, err = client.CreateReport(ctx, " ", ReportRequest{})
	checks = append(checks, err)
	_, err = client.CreateReport(ctx, "R", ReportRequest{Language: "xx"})
	checks = append(checks, err)
	_, err = client.CreateReport(ctx, "R", ReportRequest{IdempotencyKey: "has space"})
	checks = append(checks, err)
	_, err = client.CreateReport(ctx, "R", ReportRequest{IdempotencyKey: strings.Repeat("k", 256)})
	checks = append(checks, err)
	_, err = client.GetReport(ctx, " ")
	checks = append(checks, err)
	for i, err := range checks {
		if err == nil {
			t.Errorf("check %d accepted", i)
		}
	}
	if api.count() != 0 {
		t.Fatalf("%d calls made", api.count())
	}
}

func TestCreateReportSendsTheKeyAndReusesItOnRetry(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			writeJSON(w, 503, fail("RPJ_500", "busy", nil))
			return
		}
		writeJSON(w, 202, ok(reportQueued))
	})
	report, err := api.client(t).CreateReport(context.Background(), " 46250A01200034 ",
		ReportRequest{Branding: true, Language: "es", Country: "es"})
	if err != nil || report.Charge.Amount != "19.95" {
		t.Fatalf("create %+v %v", report, err)
	}
	last := api.last()
	if last.Path != "/v1/parcels/46250A01200034/report" || last.Body["branding"] != true || last.Body["language"] != "es" ||
		last.Body["country"] != "ES" {
		t.Fatalf("request %+v", last)
	}
	key := last.Header.Get("Idempotency-Key")
	if len(key) != 2*idempotencyKeyBytes || api.requests[0].Header.Get("Idempotency-Key") != key {
		t.Fatalf("keys %q %q", api.requests[0].Header.Get("Idempotency-Key"), key)
	}
	explicit := newFakeAPI(t, echoData(reportQueued))
	if _, err := explicit.client(t).CreateReport(context.Background(), "R", ReportRequest{IdempotencyKey: "order-42"}); err != nil {
		t.Fatal(err)
	}
	if explicit.last().Header.Get("Idempotency-Key") != "order-42" || explicit.last().Body["language"] != nil {
		t.Fatalf("explicit %+v", explicit.last())
	}
}

func TestCreateReportTakesEveryLanguageAndReferencesWithSlashes(t *testing.T) {
	api := newFakeAPI(t, echoData(reportQueued))
	client := api.client(t)
	asked := map[any]bool{}
	for _, language := range ReportLanguages {
		request := ReportRequest{Language: language, Country: "AT"}
		if _, err := client.CreateReport(context.Background(), "01503-804/2", request); err != nil {
			t.Fatalf("%s: %v", language, err)
		}
		asked[api.last().Body["language"]] = true
	}
	if len(asked) != 29 || api.last().RawPath != "/v1/parcels/01503-804%2F2/report" {
		t.Fatalf("%d languages at %s", len(asked), api.last().RawPath)
	}
}

func TestCreateReportErrors(t *testing.T) {
	cases := []struct {
		status int
		code   string
		want   error
	}{
		{http.StatusPaymentRequired, "KEY_BAL_001", ErrInsufficientBalance},
		{http.StatusPaymentRequired, "", ErrInsufficientBalance},
		{http.StatusForbidden, "KEY_PLAN_001", ErrPlanRequired},
	}
	for _, tc := range cases {
		api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
			writeJSON(w, tc.status, fail(tc.code, "no", nil))
		})
		_, err := api.client(t).CreateReport(context.Background(), "R", ReportRequest{})
		if !errors.Is(err, tc.want) || api.count() != 1 {
			t.Errorf("%d %s: %v after %d calls", tc.status, tc.code, err, api.count())
		}
	}
}

func TestReportReadListAndWait(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		switch {
		case r.URL.Path == "/v1/reports":
			writeJSON(w, 200, ok(map[string]any{"items": []any{reportQueued}, "nextCursor": "c2"}))
		case n < 3:
			writeJSON(w, 200, ok(reportWith(ReportStatusRunning)))
		default:
			writeJSON(w, 200, ok(reportWith(ReportStatusSucceeded)))
		}
	})
	client := api.client(t)
	ctx := context.Background()
	page, err := client.ListReports(ctx, "c1", 10)
	if err != nil || page.NextCursor != "c2" || api.last().Query["cursor"][0] != "c1" || api.last().Query["limit"][0] != "10" {
		t.Fatalf("list %+v %v %+v", page, err, api.last())
	}
	report, err := client.WaitReport(ctx, "r1", time.Millisecond)
	if err != nil || !report.Finished() || report.Download.URL != "https://signed/r1.pdf" {
		t.Fatalf("wait %+v %v", report, err)
	}
	if _, err := client.ListReports(ctx, "", 0); err != nil || len(api.last().Query) != 0 {
		t.Fatalf("plain list %v %+v", err, api.last())
	}
}

func TestWaitReportStopsOnContextAndErrors(t *testing.T) {
	running := newFakeAPI(t, echoData(reportWith(ReportStatusRunning)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := running.client(t).WaitReport(ctx, "r1", 0); err == nil {
		t.Fatal("cancelled wait must fail")
	}
	missing := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 404, fail("RPJ_007", "no", nil))
	})
	if _, err := missing.client(t).WaitReport(context.Background(), "r1", time.Millisecond); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
