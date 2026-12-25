package catastrogps

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func sigpacFixture() map[string]any {
	return map[string]any{
		"reference": "46063A00100121", "country": "ES",
		"sigpacParcel": map[string]any{"province": 46, "municipality": 63, "aggregate": 0, "zone": 0, "polygon": 1, "parcel": 121},
		"match":        "reference", "count": 2, "totalAreaHa": 0.8815,
		"crs":         "EPSG:4258 (ETRS89, lon/lat; equal to WGS84 within about 1 m)",
		"retrievedAt": "2026-10-22T13:47:26Z",
		"source": map[string]any{
			"name": "SIGPAC", "provider": "FEGA", "license": "Ley 37/2007", "attribution": "Fuente: FEGA — SIGPAC",
			"url": "https://sigpac-hubcloud.es/servicioconsultassigpac/",
		},
		"enclosures": []map[string]any{
			{
				"id": "46:63:0:0:1:121:2", "province": 46, "municipality": 63, "aggregate": 0, "zone": 0, "polygon": 1, "parcel": 121,
				"enclosure": 2, "landUseCode": "FY", "landUse": "Fruit trees", "cropCode": "SIGPAC:FY", "useClass": "orchard",
				"useClassName": "Orchard", "areaHa": 0.0513, "irrigationPct": 0, "meanSlopePct": 7.6, "altitudeM": 117,
				"pastureEligibilityPct": nil, "capRegion": 12,
				"incidents": []map[string]any{{"code": 199, "description": "Recinto inactivo"}},
				"geometry":  map[string]any{"type": "Polygon", "coordinates": []any{}},
			},
			{
				"id": "46:63:0:0:1:121:9", "province": 46, "municipality": 63, "aggregate": 0, "zone": 0, "polygon": 1, "parcel": 121,
				"enclosure": 9, "landUseCode": "ZZ", "areaHa": 0.0039, "irrigationPct": nil, "meanSlopePct": nil, "altitudeM": nil,
				"pastureEligibilityPct": 45.5, "capRegion": nil, "incidents": []any{}, "geometry": nil,
			},
		},
	}
}

func TestSIGPAC(t *testing.T) {
	api := newFakeAPI(t, echoData(sigpacFixture()))
	s, err := api.client(t).SIGPAC(context.Background(), " 46063A00100121 ", ParcelOptions{Country: "es", Lang: "EN"})
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/parcels/46063A00100121/sigpac" || req.Query["lang"][0] != "en" || req.Query["country"][0] != "ES" ||
		len(req.Query["format"]) != 0 || req.Header.Get("Accept") != "application/json" {
		t.Fatalf("request: %+v", req)
	}
	if s.Reference != "46063A00100121" || s.Country != "ES" || s.Match != "reference" || s.Count != 2 || s.TotalAreaHa != 0.8815 ||
		s.SIGPACParcel == nil || s.SIGPACParcel.Province != 46 || s.SIGPACParcel.Parcel != 121 || !strings.HasPrefix(s.CRS, "EPSG:4258") ||
		s.RetrievedAt != "2026-10-22T13:47:26Z" || s.Source == nil || s.Source.Attribution != "Fuente: FEGA — SIGPAC" {
		t.Fatalf("sigpac: %+v", s)
	}
	e := s.Enclosures[0]
	if e.ID != "46:63:0:0:1:121:2" || e.Province != 46 || e.Municipality != 63 || e.Polygon != 1 || e.Parcel != 121 || e.Enclosure != 2 ||
		e.LandUseCode != "FY" || e.LandUse != "Fruit trees" || e.CropCode != "SIGPAC:FY" || e.UseClass != "orchard" ||
		e.UseClassName != "Orchard" || e.AreaHa != 0.0513 || e.IrrigationPct == nil || *e.IrrigationPct != 0 ||
		*e.MeanSlopePct != 7.6 || *e.AltitudeM != 117 || e.PastureEligibilityPct != nil || *e.CAPRegion != 12 ||
		len(e.Incidents) != 1 || e.Incidents[0].Code != 199 || e.Incidents[0].Description != "Recinto inactivo" ||
		!strings.Contains(string(e.Geometry), `"Polygon"`) {
		t.Fatalf("enclosure: %+v", e)
	}
	n := s.Enclosures[1]
	if n.IrrigationPct != nil || n.MeanSlopePct != nil || n.AltitudeM != nil || n.CAPRegion != nil || *n.PastureEligibilityPct != 45.5 ||
		len(n.Incidents) != 0 || n.LandUse != "" || n.CropCode != "" || (len(n.Geometry) != 0 && string(n.Geometry) != "null") {
		t.Fatalf("enclosure with nulls: %+v", n)
	}
}

func TestSIGPACWithoutOptionsSendsNoQuery(t *testing.T) {
	api := newFakeAPI(t, echoData(sigpacFixture()))
	if _, err := api.client(t).SIGPAC(context.Background(), "46063A00100121", ParcelOptions{}); err != nil {
		t.Fatal(err)
	}
	if len(api.last().Query) != 0 {
		t.Fatalf("query: %+v", api.last().Query)
	}
}

func TestSIGPACNoEnclosures(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "9872023VH5797S0001WX", "country": "ES", "sigpacParcel": nil, "match": "point", "count": 0,
		"totalAreaHa": 0, "crs": "EPSG:4258", "source": map[string]any{"name": "SIGPAC"}, "enclosures": []any{},
	}))
	s, err := api.client(t).SIGPAC(context.Background(), "9872023VH5797S0001WX", ParcelOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s.SIGPACParcel != nil || s.Count != 0 || len(s.Enclosures) != 0 || s.Match != "point" {
		t.Fatalf("sigpac: %+v", s)
	}
}

func TestSIGPACValidationBeforeRequest(t *testing.T) {
	api := newFakeAPI(t, echoData(sigpacFixture()))
	c := api.client(t)
	if _, err := c.SIGPAC(context.Background(), "  ", ParcelOptions{}); !errors.Is(err, errEmptyReference) {
		t.Fatalf("empty reference: %v", err)
	}
	if _, err := c.SIGPAC(context.Background(), "R", ParcelOptions{Lang: "ja"}); err == nil {
		t.Fatal("unsupported lang must fail")
	}
	if _, err := c.SIGPACGeoJSON(context.Background(), "", ParcelOptions{}); !errors.Is(err, errEmptyReference) {
		t.Fatalf("geojson empty reference: %v", err)
	}
	if _, err := c.SIGPACGeoJSON(context.Background(), "R", ParcelOptions{Lang: "xx"}); err == nil {
		t.Fatal("geojson unsupported lang must fail")
	}
	if api.count() != 0 {
		t.Fatalf("no request expected, got %d", api.count())
	}
}

func TestSIGPACGeoJSON(t *testing.T) {
	const fc = `{"type":"FeatureCollection","reference":"46063A00100121","count":1,"features":[{"type":"Feature","properties":{"landUseCode":"FY"},"geometry":{"type":"Polygon","coordinates":[]}}]}`
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Content-Type", "application/geo+json")
		w.Header().Set("Content-Disposition", `attachment; filename="sigpac-46063A00100121.geojson"`)
		w.Header().Set("X-Quota-Remaining", "41")
		_, _ = w.Write([]byte(fc))
	})
	c := api.client(t)
	body, err := c.SIGPACGeoJSON(context.Background(), "46063A00100121", ParcelOptions{Country: "NA", Lang: "de"})
	if err != nil || string(body) != fc {
		t.Fatalf("%v %s", err, body)
	}
	req := api.last()
	if req.Path != "/v1/parcels/46063A00100121/sigpac" || req.Query["format"][0] != "geojson" || req.Query["lang"][0] != "de" ||
		req.Query["country"][0] != "NA" || req.Header.Get("Accept") != "*/*" {
		t.Fatalf("request: %+v", req)
	}
	if q := c.LastQuota(); q == nil || q.Remaining == nil || *q.Remaining != 41 {
		t.Fatalf("quota: %+v", q)
	}
}

func TestSIGPACErrors(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		code     string
		want     error
		requests int
	}{
		{"unauthorized", 401, "KEY_AUTH_002", ErrAuthentication, 1},
		{"coverage", 422, "CNV_COVERAGE", ErrCoverage, 1},
		{"not found", 404, "NOT_FOUND", ErrNotFound, 1},
		{"quota", 429, "KEY_AUTH_004", ErrQuotaExceeded, 1},
		{"rate limit", 429, "KEY_RATE_002", ErrRateLimited, 2},
		{"server", 500, "INTERNAL", ErrServer, 1},
		{"sigpac down", 503, "SIG_001", ErrServiceUnavailable, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
				w.Header().Set("Retry-After", "3")
				writeJSON(w, tc.status, fail(tc.code, "failure", map[string]any{"feature": "sigpac", "supportedCountries": []string{"ES", "PV", "NA"}}))
			})
			c := api.client(t, WithMaxRetries(1))
			_, err := c.SIGPAC(context.Background(), "CH119192997709", ParcelOptions{})
			var apiErr *APIError
			if !errors.Is(err, tc.want) || !errors.As(err, &apiErr) || apiErr.Code != tc.code {
				t.Fatalf("err: %v", err)
			}
			if api.count() != tc.requests {
				t.Fatalf("requests: %d", api.count())
			}
			if _, err := c.SIGPACGeoJSON(context.Background(), "CH119192997709", ParcelOptions{}); !errors.Is(err, tc.want) {
				t.Fatalf("geojson err: %v", err)
			}
		})
	}
}

func TestSIGPACDownRetryAfter(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			w.Header().Set("Retry-After", "2")
			writeJSON(w, 503, fail("SIG_001", "The SIGPAC enclosures of this parcel could not be read right now.", nil))
			return
		}
		writeJSON(w, 200, ok(sigpacFixture()))
	})
	var slept time.Duration
	c := api.client(t)
	c.sleep = func(ctx context.Context, d time.Duration) error { slept = d; return nil }
	s, err := c.SIGPAC(context.Background(), "46063A00100121", ParcelOptions{})
	if err != nil || s.Count != 2 || api.count() != 2 || slept != 2*time.Second {
		t.Fatalf("err %v count %d slept %v", err, api.count(), slept)
	}
}

func TestSIGPACTimeout(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		time.Sleep(200 * time.Millisecond)
		writeJSON(w, 200, ok(sigpacFixture()))
	})
	c := api.client(t, WithTimeout(20*time.Millisecond), WithMaxRetries(0))
	if _, err := c.SIGPAC(context.Background(), "46063A00100121", ParcelOptions{}); !errors.Is(err, ErrTimeout) {
		t.Fatalf("err: %v", err)
	}
}
