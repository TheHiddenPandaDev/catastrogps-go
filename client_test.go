package catastrogps

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestNewRequiresKey(t *testing.T) {
	t.Setenv("CATASTROGPS_API_KEY", "")
	if _, err := New(""); !errors.Is(err, ErrMissingAPIKey) {
		t.Fatalf("want ErrMissingAPIKey, got %v", err)
	}
}

func TestNewReadsEnvAndDefaults(t *testing.T) {
	t.Setenv("CATASTROGPS_API_KEY", "pk_env")
	c, err := New("  ")
	if err != nil {
		t.Fatal(err)
	}
	if c.apiKey != "pk_env" || c.baseURL != DefaultBaseURL || c.maxRetries != DefaultMaxRetries || c.httpClient.Timeout != DefaultTimeout {
		t.Fatalf("unexpected defaults: %+v", c)
	}
}

func TestOptions(t *testing.T) {
	hc := &http.Client{}
	c, err := New("k", WithBaseURL("https://x.test///"), WithMaxRetries(-3), WithHTTPClient(hc), WithTimeout(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if c.baseURL != "https://x.test" || c.maxRetries != 0 || c.httpClient != hc || c.timeout != time.Second {
		t.Fatalf("options not applied: %+v", c)
	}
	c2, _ := New("k", WithTimeout(5*time.Second))
	if c2.httpClient.Timeout != 5*time.Second {
		t.Fatal("timeout not applied to default http client")
	}
}

func TestHeadersSent(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, ok(map[string]any{"reference": "X"}))
	})
	if _, err := api.client(t).GetParcel(context.Background(), "X", ""); err != nil {
		t.Fatal(err)
	}
	h := api.last().Header
	if h.Get("X-API-Key") != "pk_test" || h.Get("User-Agent") != "catastrogps-go/"+Version || h.Get("Accept") != "application/json" {
		t.Fatalf("headers: %v", h)
	}
}

func TestLastQuotaParsesEveryHeader(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		h := w.Header()
		h.Set("X-Quota-Tier", "developer")
		h.Set("X-Quota-Limit", "5000")
		h.Set("X-Quota-Remaining", "0")
		h.Set("X-Quota-Reset", "2026-11-01T00:00:00Z")
		h.Set("X-Quota-Overage", "on")
		h.Set("X-Quota-Balance", "4.995000")
		h.Set("X-Quota-Overage-Unit-Price", "0.005000")
		h.Set("X-Quota-Overage-Remaining", "999")
		h.Set("X-RateLimit-Limit", "60")
		h.Set("X-RateLimit-Remaining", "59")
		h.Set("X-RateLimit-Reset", "42")
		h.Set("X-Quota-Finca-Cap", "50")
		h.Set("X-Quota-Finca-Cap-Used", "12")
		writeJSON(w, 200, ok(map[string]any{}))
	})
	c := api.client(t)
	if c.LastQuota() != nil {
		t.Fatal("quota before any call")
	}
	if _, err := c.GetParcel(context.Background(), "X", ""); err != nil {
		t.Fatal(err)
	}
	q := c.LastQuota()
	if q.Plan != "developer" || *q.Limit != 5000 || *q.Remaining != 0 || q.ResetsAt != "2026-11-01T00:00:00Z" {
		t.Fatalf("quota: %+v", q)
	}
	if !q.Overage.Enabled || q.Overage.BalanceEUR != 4.995 || q.Overage.UnitPriceEUR != 0.005 || q.Overage.RemainingUnits != 999 {
		t.Fatalf("overage: %+v", q.Overage)
	}
	if *q.RateLimit != (RateLimit{Limit: 60, Remaining: 59, ResetSeconds: 42}) {
		t.Fatalf("rate limit: %+v", q.RateLimit)
	}
	if *q.FincaCap != (FincaCap{Cap: 50, Used: 12}) {
		t.Fatalf("finca cap: %+v", q.FincaCap)
	}
}

func TestQuotaAbsentAndPartial(t *testing.T) {
	h := http.Header{}
	if readQuota(h) != nil {
		t.Fatal("empty headers should give nil quota")
	}
	h.Set("X-Quota-Limit", "abc")
	h.Set("X-Quota-Overage", "off")
	if readQuota(h) != nil {
		t.Fatal("unparseable limit and overage off should give nil")
	}
	h.Set("X-RateLimit-Limit", "10")
	h.Set("X-Quota-Balance", "x")
	q := readQuota(h)
	if q == nil || q.RateLimit.Limit != 10 || q.RateLimit.Remaining != 0 || q.Overage != nil || q.Limit != nil {
		t.Fatalf("partial: %+v", q)
	}
	h.Set("X-Quota-Overage", "ON")
	if readQuota(h).Overage.BalanceEUR != 0 {
		t.Fatal("bad balance should parse as 0")
	}
}

func TestErrorKinds(t *testing.T) {
	cases := []struct {
		name   string
		status int
		code   string
		want   error
	}{
		{"ambiguous", 300, "CNV_AMBIGUOUS", ErrAmbiguous},
		{"ambiguous by status", 300, "", ErrAmbiguous},
		{"coverage", 422, "CNV_COVERAGE", ErrCoverage},
		{"place name", 422, "CNV_PLACE_NAME", ErrPlaceName},
		{"quota", 429, "KEY_AUTH_004", ErrQuotaExceeded},
		{"burst", 429, "KEY_RATE_002", ErrRateLimited},
		{"burst legacy", 429, "KEY_RATE_001", ErrRateLimited},
		{"ip", 429, "RATE_LIMIT_EXCEEDED", ErrRateLimited},
		{"429 other", 429, "", ErrRateLimited},
		{"auth", 401, "KEY_AUTH_003", ErrAuthentication},
		{"forbidden", 403, "", ErrForbidden},
		{"not found", 404, "NOT_FOUND", ErrNotFound},
		{"bad request", 400, "VALIDATION_ERROR", ErrValidation},
		{"unprocessable", 422, "", ErrValidation},
		{"unavailable", 503, "SERVICE_UNAVAILABLE", ErrServiceUnavailable},
		{"server", 500, "INTERNAL_ERROR", ErrServer},
		{"other", 418, "", ErrAPI},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
				writeJSON(w, tc.status, fail(tc.code, "boom", nil))
			})
			_, err := api.client(t, WithMaxRetries(0)).GetParcel(context.Background(), "X", "")
			if !errors.Is(err, tc.want) {
				t.Fatalf("want %v, got %v", tc.want, err)
			}
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.StatusCode != tc.status || apiErr.Code != tc.code || apiErr.Message != "boom" {
				t.Fatalf("APIError: %+v", apiErr)
			}
			if !strings.Contains(err.Error(), "boom") {
				t.Fatalf("message: %s", err)
			}
		})
	}
}

func TestPlaceNameIsAlsoValidation(t *testing.T) {
	err := errorFromResponse(422, []byte(`{"code":"CNV_PLACE_NAME","message":"place","details":{"query":"Tirol 12","place":"Tirol","parcelNumber":"12","location":{"latitude":47.1,"longitude":11.4,"address":"Tirol, AT","label":"Tirol"}}}`), 0, nil)
	if !errors.Is(err, ErrValidation) || !errors.Is(err, ErrPlaceName) {
		t.Fatal("place name should match ErrPlaceName and ErrValidation")
	}
	loc := err.PlaceLocation()
	if loc == nil || !loc.Located || loc.Lat != 47.1 || loc.Lng != 11.4 || loc.Place != "Tirol" || loc.ParcelNumber != "12" || loc.Label != "Tirol" || loc.Address != "Tirol, AT" || loc.Query != "Tirol 12" {
		t.Fatalf("location: %+v", loc)
	}
	bare := errorFromResponse(422, []byte(`{"code":"CNV_PLACE_NAME","message":"place","details":{"query":"Nowhere","place":"Nowhere"}}`), 0, nil)
	if bare.PlaceLocation().Located {
		t.Fatal("no location expected")
	}
	if errorFromResponse(404, nil, 0, nil).PlaceLocation() != nil {
		t.Fatal("PlaceLocation on a non place-name error must be nil")
	}
}

func TestErrorHelpers(t *testing.T) {
	amb := errorFromResponse(300, []byte(`{"code":"CNV_AMBIGUOUS","message":"x","details":{"reference":"123","candidates":[{"country":"LV","confidence":0.6,"supported":true},{"country":"IE","confidence":0.4,"supported":true}]}}`), 0, nil)
	if c := amb.Candidates(); len(c) != 2 || c[0].Country != "LV" || !c[1].Supported {
		t.Fatalf("candidates: %+v", c)
	}
	cov := errorFromResponse(422, []byte(`{"code":"CNV_COVERAGE","message":"x","data":{"country":"AT","feature":"solar","supportedCountries":["ES","PT"]}}`), 0, nil)
	if cov.Country() != "AT" || cov.Feature() != "solar" || len(cov.SupportedCountries()) != 2 {
		t.Fatalf("coverage helpers: %v %v %v", cov.Country(), cov.Feature(), cov.SupportedCountries())
	}
	legacy := errorFromResponse(400, []byte(`{"error":"legacy text","data":{"country":"ES"}}`), 0, nil)
	if legacy.Message != "legacy text" || legacy.Country() != "ES" {
		t.Fatalf("legacy fallback: %+v", legacy)
	}
	empty := errorFromResponse(500, []byte(`not json`), 0, nil)
	if empty.Message != "Internal Server Error" || empty.Candidates() != nil {
		t.Fatalf("empty: %+v", empty)
	}
	unknown := errorFromResponse(599, nil, 0, nil)
	if unknown.Message != "HTTP 599" {
		t.Fatalf("unknown status message: %q", unknown.Message)
	}
	nullData := errorFromResponse(404, []byte(`{"message":"x","data":null}`), 0, nil)
	if nullData.Details != nil {
		t.Fatalf("null details should be nil: %s", nullData.Details)
	}
	transport := &APIError{Message: "network error: down", kind: ErrNetwork}
	if transport.Error() != "catastrogps: network error: down" {
		t.Fatal(transport.Error())
	}
	noCode := &APIError{Message: "m", StatusCode: 500}
	if noCode.Error() != "catastrogps: m (HTTP 500)" {
		t.Fatal(noCode.Error())
	}
}

func TestQuotaExceededCarriesBalanceAndIsNotRetried(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("X-Quota-Limit", "250")
		w.Header().Set("X-Quota-Remaining", "0")
		w.Header().Set("X-Quota-Overage", "on")
		w.Header().Set("X-Quota-Balance", "0.000000")
		w.Header().Set("Retry-After", "5")
		writeJSON(w, 429, fail("KEY_AUTH_004", "Monthly quota used up (250/250) and prepaid balance empty.", nil))
	})
	_, err := api.client(t).GetParcel(context.Background(), "X", "")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("want quota error, got %v", err)
	}
	if apiErr.Quota == nil || apiErr.Quota.Overage.BalanceEUR != 0 || *apiErr.Quota.Remaining != 0 || apiErr.RetryAfter != 5*time.Second {
		t.Fatalf("quota on error: %+v", apiErr.Quota)
	}
	if api.count() != 1 {
		t.Fatalf("quota exceeded must not be retried, got %d calls", api.count())
	}
}

func TestRetriesTransientThenSucceeds(t *testing.T) {
	for _, status := range []int{502, 503, 504, 429} {
		api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
			if n == 1 {
				w.Header().Set("Retry-After", "1")
				writeJSON(w, status, fail("", "transient", nil))
				return
			}
			writeJSON(w, 200, ok(map[string]any{"reference": "OK"}))
		})
		p, err := api.client(t).GetParcel(context.Background(), "X", "")
		if err != nil || p.Reference != "OK" || api.count() != 2 {
			t.Fatalf("status %d: %v %d", status, err, api.count())
		}
	}
}

func TestNoRetryOn500AndGivesUpAfterMax(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 500, fail("INTERNAL_ERROR", "x", nil))
	})
	if _, err := api.client(t).GetParcel(context.Background(), "X", ""); !errors.Is(err, ErrServer) || api.count() != 1 {
		t.Fatalf("500 must not retry: %v %d", err, api.count())
	}
	api2 := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 503, fail("SERVICE_UNAVAILABLE", "x", nil))
	})
	if _, err := api2.client(t, WithMaxRetries(3)).GetParcel(context.Background(), "X", ""); !errors.Is(err, ErrServiceUnavailable) || api2.count() != 4 {
		t.Fatalf("want 4 attempts, got %d (%v)", api2.count(), err)
	}
}

func TestRetryDelay(t *testing.T) {
	if d := retryDelay(&APIError{RetryAfter: 2 * time.Minute}, 0); d != maxRetryAfter {
		t.Fatalf("cap: %v", d)
	}
	if d := retryDelay(&APIError{RetryAfter: 3 * time.Second}, 0); d != 3*time.Second {
		t.Fatalf("retry-after: %v", d)
	}
	if d := retryDelay(errors.New("x"), 2); d != 2*time.Second {
		t.Fatalf("backoff: %v", d)
	}
	if parseRetryAfter("") != 0 || parseRetryAfter("-1") != 0 || parseRetryAfter("1.5") != 1500*time.Millisecond {
		t.Fatal("parseRetryAfter")
	}
	c, _ := New("k")
	if c.shouldRetry(errors.New("plain"), 0) {
		t.Fatal("plain errors are not retried")
	}
}

func TestSleepContext(t *testing.T) {
	if err := sleepContext(context.Background(), time.Millisecond); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleepContext(ctx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestNetworkErrorRetriedThenReported(t *testing.T) {
	c, _ := New("k", WithBaseURL("http://127.0.0.1:1"), WithMaxRetries(1))
	calls := 0
	c.sleep = func(ctx context.Context, d time.Duration) error { calls++; return nil }
	_, err := c.GetParcel(context.Background(), "X", "")
	if !errors.Is(err, ErrNetwork) || calls != 1 {
		t.Fatalf("network: %v, sleeps %d", err, calls)
	}
}

func TestTimeout(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		time.Sleep(200 * time.Millisecond)
		writeJSON(w, 200, ok(map[string]any{}))
	})
	_, err := api.client(t, WithHTTPClient(&http.Client{Timeout: 20 * time.Millisecond}), WithMaxRetries(0)).GetParcel(context.Background(), "X", "")
	if !errors.Is(err, ErrTimeout) {
		t.Fatalf("want timeout, got %v", err)
	}
}

func TestContextCancelStopsRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 503, fail("SERVICE_UNAVAILABLE", "x", nil))
	})
	c := api.client(t, WithMaxRetries(5))
	c.sleep = func(sleepCtx context.Context, d time.Duration) error {
		cancel()
		return sleepContext(sleepCtx, d)
	}
	_, err := c.GetParcel(ctx, "X", "")
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, context.Canceled) || api.count() != 1 {
		t.Fatalf("cancel during backoff: %v %d", err, api.count())
	}
	_, err = c.GetParcel(ctx, "X", "")
	if !errors.Is(err, ErrNetwork) || !errors.Is(err, context.Canceled) || api.count() != 1 {
		t.Fatalf("pre-cancelled: %v", err)
	}
}

func TestInvalidJSONResponse(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.WriteHeader(200)
		_, _ = w.Write([]byte("<html>"))
	})
	if _, err := api.client(t).GetParcel(context.Background(), "X", ""); !errors.Is(err, ErrServer) {
		t.Fatalf("invalid json: %v", err)
	}
	api2 := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, ok([]int{1}))
	})
	if _, err := api2.client(t).GetParcel(context.Background(), "X", ""); !errors.Is(err, ErrServer) {
		t.Fatalf("wrong shape: %v", err)
	}
}

func TestUnwrappedBodyWithoutData(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, map[string]any{"reference": "BARE"})
	})
	p, err := api.client(t).GetParcel(context.Background(), "X", "")
	if err != nil || p.Reference != "BARE" {
		t.Fatalf("%v %+v", err, p)
	}
}

func TestBadBaseURL(t *testing.T) {
	c, _ := New("k", WithBaseURL("http://bad host"))
	if _, err := c.GetParcel(context.Background(), "X", ""); err == nil {
		t.Fatal("expected request build error")
	}
	if err := c.postJSON(context.Background(), "/x", map[string]any{"f": func() {}}, nil); err == nil {
		t.Fatal("expected encoding error")
	}
}
