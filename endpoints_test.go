package catastrogps

import (
	"context"
	"errors"
	"math"
	"net/http"
	"testing"
)

func echoData(data any) func(w http.ResponseWriter, r *http.Request, n int) {
	return func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 200, ok(data))
	}
}

func TestGetParcel(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "9872023VH5797S0001WX", "country": "ES", "latitude": 41.38, "longitude": 2.17,
		"parcelArea": 412, "polygon": [][]float64{{41.1, 2.1}, {41.2, 2.2}}, "availableFields": map[string]bool{"use": true},
	}))
	p, err := api.client(t).GetParcel(context.Background(), " 9872023VH5797S0001WX ", "es")
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/parcels/9872023VH5797S0001WX" || req.Query["country"][0] != "ES" || req.Method != "GET" {
		t.Fatalf("request: %+v", req)
	}
	if p.Country != "ES" || p.ParcelArea != 412 || len(p.Polygon) != 2 || p.AvailableFields == nil || !p.AvailableFields.Use {
		t.Fatalf("parcel: %+v", p)
	}
}

func TestReferenceIsPathEscaped(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"reference": "a/b"}))
	if _, err := api.client(t).GetParcel(context.Background(), "12/34 5", ""); err != nil {
		t.Fatal(err)
	}
	if got := api.last().RawPath; got != "/v1/parcels/12%2F34%205" {
		t.Fatalf("raw path %q", got)
	}
	if _, ok := api.last().Query["country"]; ok {
		t.Fatal("empty country must not be sent")
	}
}

func TestEmptyReferenceRejectedEverywhere(t *testing.T) {
	c, _ := New("k")
	ctx := context.Background()
	calls := []func() error{
		func() error { _, err := c.GetParcel(ctx, " ", ""); return err },
		func() error { _, err := c.Geometry(ctx, "", ""); return err },
		func() error { _, err := c.Solar(ctx, "", ""); return err },
		func() error { _, err := c.Agriculture(ctx, "", ""); return err },
		func() error { _, err := c.Market(ctx, "", ""); return err },
		func() error { _, err := c.Score(ctx, "", ""); return err },
		func() error { _, err := c.ValueHistory(ctx, "", ""); return err },
		func() error { _, err := c.Terrain(ctx, "", LocatedOptions{}); return err },
		func() error { _, err := c.GroundMotion(ctx, "", LocatedOptions{}); return err },
		func() error { _, err := c.UnitsPage(ctx, "", UnitsPageOptions{}); return err },
		func() error { _, err := c.Units(ctx, "", UnitsOptions{}); return err },
		func() error { _, err := c.Export(ctx, "", ExportKML, ""); return err },
		func() error { _, err := c.Compare(ctx, []CompareItem{{Reference: "A"}, {Reference: " "}}); return err },
	}
	for i, call := range calls {
		if err := call(); !errors.Is(err, errEmptyReference) {
			t.Fatalf("call %d: %v", i, err)
		}
	}
}

func TestParcelAt(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "PL1", "parcelReference": "PL1", "country": "PL", "latitude": 52.2297, "longitude": 21.0122,
	}))
	m, err := api.client(t).ParcelAt(context.Background(), 52.2297, 21.0122, "PL")
	if err != nil {
		t.Fatal(err)
	}
	q := api.last().Query
	if api.last().Path != "/v1/search/coordinates" || q["lat"][0] != "52.2297" || q["lng"][0] != "21.0122" || q["country"][0] != "PL" {
		t.Fatalf("query: %v", q)
	}
	if m.Reference != "PL1" || m.ParcelReference != "PL1" || m.Longitude != 21.0122 {
		t.Fatalf("match: %+v", m)
	}
	c, _ := New("k")
	for _, bad := range [][2]float64{{91, 0}, {0, 181}, {math.NaN(), 0}, {0, math.Inf(1)}} {
		if _, err := c.ParcelAt(context.Background(), bad[0], bad[1], ""); err == nil {
			t.Fatalf("expected error for %v", bad)
		}
	}
}

func TestFindByAddress(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"reference": "R20", "number": 213}))
	m, err := api.client(t).FindByAddress(context.Background(), " Calle Mallorca 213, Barcelona ")
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Method != "POST" || req.Path != "/v1/search/address/parse" || req.Body["address"] != "Calle Mallorca 213, Barcelona" || req.Header.Get("Content-Type") != "application/json" {
		t.Fatalf("request: %+v", req)
	}
	if m.Reference != "R20" || m.Number != 213 {
		t.Fatalf("match: %+v", m)
	}
	c, _ := New("k")
	if _, err := c.FindByAddress(context.Background(), "  "); err == nil {
		t.Fatal("empty address must fail")
	}
}

func TestSearchAddressCandidates(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if r.Header.Get("If-None-Match") == `"v1"` {
			w.Header().Set("ETag", `"v1"`)
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", `"v1"`)
		w.Header().Set("X-Quota-Remaining", "10")
		writeJSON(w, 200, ok(map[string]any{
			"query":       map[string]any{"text": "Damrak 1, Amsterdam"},
			"candidates":  []map[string]any{{"reference": "ASD01", "country": "NL", "confidence": 0.9, "numberMatches": true}},
			"attribution": "PDOK",
		}))
	})
	c := api.client(t)
	res, err := c.SearchAddressCandidates(context.Background(), AddressQuery{Q: "Damrak 1, Amsterdam", Country: "nl", Number: 1, Municipality: "Amsterdam", Postcode: "1012 LG", Limit: 3, Street: "Damrak"})
	if err != nil {
		t.Fatal(err)
	}
	q := api.last().Query
	if q["country"][0] != "NL" || q["number"][0] != "1" || q["limit"][0] != "3" || q["postcode"][0] != "1012 LG" || q["street"][0] != "Damrak" || q["municipality"][0] != "Amsterdam" {
		t.Fatalf("query: %v", q)
	}
	if len(res.Candidates) != 1 || res.Candidates[0].Country != "NL" || res.ETag != `"v1"` || res.NotModified || *res.Quota.Remaining != 10 || res.Attribution != "PDOK" {
		t.Fatalf("result: %+v", res)
	}
	again, err := c.SearchAddressCandidates(context.Background(), AddressQuery{Q: "Damrak 1, Amsterdam", Country: "NL", IfNoneMatch: `"v1"`})
	if err != nil || !again.NotModified || again.ETag != `"v1"` || again.Candidates != nil {
		t.Fatalf("304: %v %+v", err, again)
	}
	if _, err := c.SearchAddressCandidates(context.Background(), AddressQuery{Municipality: "x"}); err == nil {
		t.Fatal("Q or Street required")
	}
}

func TestSearchAddressCandidatesErrors(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if n == 1 {
			writeJSON(w, 422, fail("CNV_COVERAGE", "no address search", map[string]any{"supportedCountries": []string{"ES", "FR"}}))
			return
		}
		w.WriteHeader(200)
		_, _ = w.Write([]byte("{"))
	})
	c := api.client(t)
	_, err := c.SearchAddressCandidates(context.Background(), AddressQuery{Q: "x y z", Country: "SE"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, ErrCoverage) || len(apiErr.SupportedCountries()) != 2 {
		t.Fatalf("coverage: %v", err)
	}
	if _, err := c.SearchAddressCandidates(context.Background(), AddressQuery{Q: "x y z"}); !errors.Is(err, ErrServer) {
		t.Fatalf("bad json: %v", err)
	}
}

func TestGeometry(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "R", "centroid": map[string]any{"latitude": 1.5, "longitude": 2.5}, "area": 120.5,
		"geojson": map[string]any{"type": "Polygon"},
	}))
	g, err := api.client(t).Geometry(context.Background(), "R", "FR")
	if err != nil {
		t.Fatal(err)
	}
	if api.last().Path != "/v1/parcels/R/polygon" || g.Centroid.Longitude != 2.5 || g.Area != 120.5 || string(g.GeoJSON) != `{"type":"Polygon"}` {
		t.Fatalf("geometry: %+v", g)
	}
}

func TestAnalysisEndpoints(t *testing.T) {
	cases := []struct {
		name string
		path string
		data map[string]any
		call func(c *Client) (bool, error)
	}{
		{"solar", "/v1/parcels/R/solar", map[string]any{"available": true, "annualProductionKwh": 7200.0}, func(c *Client) (bool, error) {
			out, err := c.Solar(context.Background(), "R", "PT")
			return err == nil && out.Available && out.AnnualProductionKWh == 7200, err
		}},
		{"market", "/v1/parcels/R/market", map[string]any{"available": true, "pricePerM2Eur": 3100.0}, func(c *Client) (bool, error) {
			out, err := c.Market(context.Background(), "R", "PT")
			return err == nil && out.Available && out.PricePerM2EUR == 3100, err
		}},
		{"score", "/v1/parcels/R/score", map[string]any{"score": 72.5, "rating": "good", "components": map[string]any{"solar": 8.1}}, func(c *Client) (bool, error) {
			out, err := c.Score(context.Background(), "R", "PT")
			return err == nil && out.Rating == "good" && out.Components.Solar == 8.1, err
		}},
		{"value history", "/v1/parcels/R/value-history", map[string]any{"reference": "R", "totalEntries": 1.0, "entries": []any{map[string]any{"area": 512.0, "capturedOn": "2026-09-01"}}}, func(c *Client) (bool, error) {
			out, err := c.ValueHistory(context.Background(), "R", "PT")
			return err == nil && out.TotalEntries == 1 && out.Entries[0].CapturedOn == "2026-09-01", err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			api := newFakeAPI(t, echoData(tc.data))
			ok, err := tc.call(api.client(t))
			if !ok || api.last().Path != tc.path || api.last().Query["country"][0] != "PT" {
				t.Fatalf("%v %+v", err, api.last())
			}
		})
	}
	failing := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 422, fail("CNV_COVERAGE", "x", map[string]any{"feature": "solar"}))
	})
	if _, err := failing.client(t).Solar(context.Background(), "R", "AT"); !errors.Is(err, ErrCoverage) {
		t.Fatalf("coverage: %v", err)
	}
}

func TestAgricultureReadsTheV1Route(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"landUse": "TA", "mainCrop": "olivar"}))
	out, err := api.client(t).Agriculture(context.Background(), "R", "")
	if err != nil || out["mainCrop"] != "olivar" || api.last().Path != "/v1/parcels/R/agriculture" {
		t.Fatalf("%v %v", err, out)
	}
	failing := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) { writeJSON(w, 404, fail("NOT_FOUND", "x", nil)) })
	if _, err := failing.client(t).Agriculture(context.Background(), "R", ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

func TestTerrain(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "BE1", "country": "BE",
		"relief":         map[string]any{"status": "ok", "elevationM": map[string]any{"mean": 365.8, "min": 212.3, "max": 506.6}, "slope": map[string]any{"class": "steep"}, "source": map[string]any{"name": "Copernicus DEM GLO-30"}},
		"protectedAreas": map[string]any{"status": "ok", "intersects": true, "inside": true, "maxOverlapPct": 100, "natura2000": []map[string]any{{"code": "ES0000014", "type": "SPA", "overlapPct": 100}}},
		"climate":        map[string]any{"status": "ok", "baseline": map[string]any{"startYear": 1991, "endYear": 2020, "meanTempC": 15.2}, "change": map[string]any{"meanTempC": 0.8}, "cell": map[string]any{"lat": 39.8, "lng": -6.0, "resolutionDeg": 0.1}},
	}))
	lat, lng := 50.848139, 4.353613
	tr, err := api.client(t).Terrain(context.Background(), "BE1", LocatedOptions{Country: "BE", Lat: &lat, Lng: &lng})
	if err != nil {
		t.Fatal(err)
	}
	q := api.last().Query
	if api.last().Path != "/v1/parcels/BE1/terrain" || q["lat"][0] != "50.848139" || q["lng"][0] != "4.353613" || q["country"][0] != "BE" {
		t.Fatalf("query: %v", q)
	}
	if tr.Relief.ElevationM.Mean != 365.8 || tr.Relief.Source.Name == "" || *tr.ProtectedAreas.Natura2000[0].OverlapPct != 100 || tr.Climate.Baseline.StartYear != 1991 || tr.Climate.Change.MeanTempC != 0.8 || tr.Climate.Cell.ResolutionDeg != 0.1 {
		t.Fatalf("terrain: %+v", tr)
	}
}

func TestLocatedOptionsValidation(t *testing.T) {
	c, _ := New("k")
	lat := 40.0
	bad := 200.0
	if _, err := c.Terrain(context.Background(), "R", LocatedOptions{Lat: &lat}); err == nil {
		t.Fatal("lat without lng must fail")
	}
	if _, err := c.GroundMotion(context.Background(), "R", LocatedOptions{Lat: &lat, Lng: &bad}); err == nil {
		t.Fatal("out of range lng must fail")
	}
}

func TestGroundMotion(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "R", "country": "ES", "status": "ok", "period": map[string]any{"from": "2020-01", "to": "2024-12", "label": "2020-2024"},
		"groundMotion": map[string]any{"class": "slow_subsidence", "vertical": map[string]any{"meanMmYear": -2.4}, "yearlyDisplacement": []map[string]any{{"year": 2021, "mm": -2.1}}, "cellsWithData": 3},
		"source":       map[string]any{"attribution": "EGMS"},
	}))
	gm, err := api.client(t).GroundMotion(context.Background(), "R", LocatedOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if api.last().Path != "/v1/parcels/R/ground-motion" || len(api.last().Query) != 0 {
		t.Fatalf("request: %+v", api.last())
	}
	if gm.GroundMotion.Vertical.MeanMMYear != -2.4 || gm.Period.Label != "2020-2024" || gm.GroundMotion.YearlyDisplacement[0].Year != 2021 || gm.Source.Attribution != "EGMS" {
		t.Fatalf("gm: %+v", gm)
	}
	nodata := newFakeAPI(t, echoData(map[string]any{"status": "no_data", "reason": "no_reflectors"}))
	gm, err = nodata.client(t).GroundMotion(context.Background(), "R", LocatedOptions{})
	if err != nil || gm.GroundMotion != nil || gm.Reason != "no_reflectors" {
		t.Fatalf("no data: %v %+v", err, gm)
	}
	failing := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) { writeJSON(w, 404, fail("NOT_FOUND", "x", nil)) })
	if _, err := failing.client(t).GroundMotion(context.Background(), "R", LocatedOptions{}); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := failing.client(t).Terrain(context.Background(), "R", LocatedOptions{}); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := failing.client(t).Geometry(context.Background(), "R", ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := failing.client(t).ParcelAt(context.Background(), 1, 1, ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := failing.client(t).FindByAddress(context.Background(), "x"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := failing.client(t).Resolve(context.Background(), "x", ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := failing.client(t).Compare(context.Background(), []CompareItem{{Reference: "A"}, {Reference: "B"}}); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if _, err := failing.client(t).Export(context.Background(), "R", ExportGPX, ""); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

func TestCompare(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"parcels": []any{map[string]any{"reference": "A", "score": map[string]any{"rating": "good"}}, map[string]any{"reference": "B", "error": "Parcel not found."}}, "total": 2}))
	out, err := api.client(t).Compare(context.Background(), []CompareItem{{Reference: " A ", Country: "es"}, {Reference: "B", Country: "FR"}})
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	parcelas := req.Body["parcels"].([]any)
	first := parcelas[0].(map[string]any)
	if req.Method != "POST" || req.Path != "/v1/parcels/compare" || len(parcelas) != 2 || first["reference"] != "A" || first["country"] != "ES" {
		t.Fatalf("body: %+v", req.Body)
	}
	if len(out.Parcels) != 2 || out.Parcels[0].Score.Rating != "good" || out.Parcels[1].Error == "" {
		t.Fatalf("out: %v", out)
	}
	c, _ := New("k")
	if _, err := c.Compare(context.Background(), []CompareItem{{Reference: "A"}}); err == nil {
		t.Fatal("one parcel must fail")
	}
	if _, err := c.Compare(context.Background(), make([]CompareItem, 4)); err == nil {
		t.Fatal("four parcels must fail")
	}
}

func TestExport(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Content-Type", "application/vnd.google-earth.kml+xml")
		_, _ = w.Write([]byte("<kml/>"))
	})
	body, err := api.client(t).Export(context.Background(), " R ", ExportKML, "es")
	if err != nil || string(body) != "<kml/>" {
		t.Fatalf("%v %s", err, body)
	}
	req := api.last()
	if req.Path != "/v1/export/kml" || req.Query["reference"][0] != "R" || req.Query["country"][0] != "ES" || req.Header.Get("Accept") != "*/*" {
		t.Fatalf("request: %+v", req)
	}
	c, _ := New("k")
	if _, err := c.Export(context.Background(), "R", ExportFormat("pdf"), ""); err == nil {
		t.Fatal("pdf must fail")
	}
}

func TestResolve(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"input": "05102200100005", "ambiguous": true,
		"candidates": []map[string]any{{"country": "DE", "kind": "reference", "normalized": "051022001", "confidence": 0.6, "supported": true}},
	}))
	res, err := api.client(t).Resolve(context.Background(), "05102200100005", "de")
	if err != nil {
		t.Fatal(err)
	}
	q := api.last().Query
	if api.last().Path != "/v1/resolve" || q["q"][0] != "05102200100005" || q["hint"][0] != "DE" {
		t.Fatalf("query: %v", q)
	}
	if !res.Ambiguous || res.Candidates[0].Country != "DE" || !res.Candidates[0].Supported {
		t.Fatalf("resolve: %+v", res)
	}
	c, _ := New("k")
	if _, err := c.Resolve(context.Background(), " ", ""); err == nil {
		t.Fatal("empty text must fail")
	}
}

func TestAmbiguousReferenceFlow(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if r.URL.Query().Get("country") == "" {
			writeJSON(w, 300, fail("CNV_AMBIGUOUS", "several countries", map[string]any{"candidates": []map[string]any{{"country": "LV", "confidence": 0.5, "supported": true}}}))
			return
		}
		writeJSON(w, 200, ok(map[string]any{"reference": "01000010001", "country": "LV"}))
	})
	c := api.client(t)
	_, err := c.GetParcel(context.Background(), "01000010001", "")
	var apiErr *APIError
	if !errors.As(err, &apiErr) || !errors.Is(err, ErrAmbiguous) {
		t.Fatalf("want ambiguous, got %v", err)
	}
	p, err := c.GetParcel(context.Background(), "01000010001", apiErr.Candidates()[0].Country)
	if err != nil || p.Country != "LV" || api.count() != 2 {
		t.Fatalf("retry with country: %v %+v", err, p)
	}
}

func TestDefaultBaseURLIsTheEnglishAPIHost(t *testing.T) {
	if DefaultBaseURL != "https://api.parcelgps.com" || Version != "2.8.0" {
		t.Fatalf("base %s version %s", DefaultBaseURL, Version)
	}
	path, err := parcelPath("R", "/units")
	if err != nil || path != "/v1/parcels/R/units" {
		t.Fatalf("path %q %v", path, err)
	}
}
