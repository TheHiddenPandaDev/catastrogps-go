package catastrogps

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestGetParcelWithLangAndCropSummary(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "46063A00100121", "parcelReference": "46063A00100121", "propertyType": "rustic",
		"latitude": 39.21, "longitude": -0.56, "subparcelCount": 3,
		"cropSummary": []map[string]any{{"cropCode": "G-", "crop": "Algarrobo de secano", "cropOriginal": "Algarrobo secano", "useClass": "orchard", "area": 6623, "share": 0.75}},
	}))
	p, err := api.client(t).GetParcelWith(context.Background(), "46063A00100121", ParcelOptions{Country: "es", Lang: " ES "})
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/parcels/46063A00100121" || req.Query["lang"][0] != "es" || req.Query["country"][0] != "ES" {
		t.Fatalf("request: %+v", req)
	}
	if p.SubparcelCount != 3 || len(p.CropSummary) != 1 || p.CropSummary[0].CropCode != "G-" || p.CropSummary[0].Share != 0.75 || p.CropSummary[0].Area != 6623 {
		t.Fatalf("parcel: %+v", p)
	}
	if p.ParcelReference != "46063A00100121" || p.PropertyType != "rustic" {
		t.Fatalf("parcel ids: %+v", p)
	}
}

func TestGetParcelWithoutLangSendsNoLang(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"reference": "X"}))
	if _, err := api.client(t).GetParcel(context.Background(), "X", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := api.last().Query["lang"]; ok {
		t.Fatal("lang must not be sent when empty")
	}
}

func TestUnsupportedLangRejectedBeforeRequest(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{}))
	c := api.client(t)
	ctx := context.Background()
	calls := []func() error{
		func() error { _, err := c.GetParcelWith(ctx, "X", ParcelOptions{Lang: "ru"}); return err },
		func() error { _, err := c.Subparcels(ctx, "X", ParcelOptions{Lang: "xx"}); return err },
		func() error { _, err := c.CropCatalog(ctx, "jp"); return err },
	}
	for i, call := range calls {
		if err := call(); err == nil || !strings.Contains(err.Error(), "lang must be one of") {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if api.count() != 0 {
		t.Fatalf("no request expected, got %d", api.count())
	}
}

func TestSubparcels(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"reference": "46063A00100121", "country": "ES", "parcelArea": 8814, "count": 1,
		"subparcels": []map[string]any{{
			"id": "a", "cropCode": "G-", "crop": "Rainfed carob", "cropOriginal": "Algarrobo secano", "intensity": 1, "area": 6623,
			"landType": "rustic", "landClass": "R", "kind": "cadastral", "useClass": "orchard", "useClassName": "Orchard",
			"source": "Catastro", "geometry": map[string]any{"type": "MultiPolygon", "coordinates": []any{}},
		}},
	}))
	s, err := api.client(t).Subparcels(context.Background(), "46063A00100121", ParcelOptions{Country: "ES", Lang: "en"})
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/parcels/46063A00100121/subparcels" || req.Query["lang"][0] != "en" || req.Query["country"][0] != "ES" {
		t.Fatalf("request: %+v", req)
	}
	sp := s.Subparcels[0]
	if s.Count != 1 || s.ParcelArea != 8814 || sp.CropCode != "G-" || sp.CropOriginal != "Algarrobo secano" || *sp.Intensity != 1 ||
		sp.Kind != "cadastral" || sp.UseClass != "orchard" || sp.UseClassName != "Orchard" || sp.Source != "Catastro" ||
		sp.LandType != "rustic" || sp.LandClass != "R" || len(sp.Geometry) == 0 {
		t.Fatalf("subparcels: %+v", s)
	}
}

func TestSubparcelsEmpty(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"reference": "X", "count": 0, "subparcels": []any{}}))
	s, err := api.client(t).Subparcels(context.Background(), "X", ParcelOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s.Count != 0 || len(s.Subparcels) != 0 {
		t.Fatalf("subparcels: %+v", s)
	}
}

func TestSubparcelsSourceDownIsRetriedThenServiceUnavailable(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("Retry-After", "2")
		writeJSON(w, 503, fail("SUB_001", "The subparcels of this parcel could not be read right now.", nil))
	})
	_, err := api.client(t, WithMaxRetries(1)).Subparcels(context.Background(), "X", ParcelOptions{})
	var apiErr *APIError
	if !errors.Is(err, ErrServiceUnavailable) || !errors.As(err, &apiErr) || apiErr.Code != "SUB_001" || apiErr.RetryAfter != 2*time.Second {
		t.Fatalf("err: %v", err)
	}
	if api.count() != 2 {
		t.Fatalf("expected one retry, got %d requests", api.count())
	}
}

func TestNeighbors(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"country": "ES", "supported": true, "count": 2,
		"neighbors": []map[string]any{
			{"reference": "9871005VH5797S", "latitude": 38.64, "longitude": -3.46},
			{"reference": "9871006VH5797S", "latitude": 38.65, "longitude": -3.47},
		},
	}))
	n, err := api.client(t).Neighbors(context.Background(), "9872023VH5797S", "es")
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/parcels/9872023VH5797S/neighbors" || req.Query["country"][0] != "ES" {
		t.Fatalf("request: %+v", req)
	}
	if !n.Supported || n.Count != 2 || n.Neighbors[1].Reference != "9871006VH5797S" || n.Neighbors[0].Latitude != 38.64 {
		t.Fatalf("neighbors: %+v", n)
	}
}

func TestNeighborsUnsupported(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"country": "HR", "supported": false, "count": 0, "neighbors": []any{}}))
	n, err := api.client(t).Neighbors(context.Background(), "X", "HR")
	if err != nil {
		t.Fatal(err)
	}
	if n.Supported || n.Count != 0 {
		t.Fatalf("neighbors: %+v", n)
	}
}

func TestProvinces(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"total": 2, "provinces": []map[string]any{{"code": "2", "name": "ALBACETE"}, {"code": "13", "name": "CIUDAD REAL"}}}))
	p, err := api.client(t).Provinces(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/locations/provinces" || len(req.Query) != 0 {
		t.Fatalf("request: %+v", req)
	}
	if p.Total != 2 || p.Provinces[1].Name != "CIUDAD REAL" || p.Provinces[0].Code != "2" {
		t.Fatalf("provinces: %+v", p)
	}
}

func TestMunicipalities(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"total": 1, "municipalities": []map[string]any{{"code": "77", "ineCode": "077", "name": "SANTA CRUZ DE MUDELA"}}}))
	m, err := api.client(t).Municipalities(context.Background(), " CIUDAD REAL ")
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/locations/municipalities" || req.Query["region"][0] != "CIUDAD REAL" {
		t.Fatalf("request: %+v", req)
	}
	if m.Total != 1 || m.Municipalities[0].INECode != "077" || m.Municipalities[0].Name != "SANTA CRUZ DE MUDELA" {
		t.Fatalf("municipalities: %+v", m)
	}
}

func TestStreets(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"total": 1, "streets": []map[string]any{{"code": "33", "type": "CL", "name": "GLORIA", "fullName": "CL GLORIA"}}}))
	s, err := api.client(t).Streets(context.Background(), "CIUDAD REAL", "SANTA CRUZ DE MUDELA", "glor")
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/locations/streets" || req.Query["region"][0] != "CIUDAD REAL" || req.Query["municipality"][0] != "SANTA CRUZ DE MUDELA" || req.Query["name"][0] != "glor" {
		t.Fatalf("request: %+v", req)
	}
	if s.Total != 1 || s.Streets[0].Type != "CL" || s.Streets[0].FullName != "CL GLORIA" {
		t.Fatalf("streets: %+v", s)
	}
	if _, err := api.client(t).Streets(context.Background(), "CIUDAD REAL", "AGUDO", ""); err != nil {
		t.Fatal(err)
	}
	if _, ok := api.last().Query["name"]; ok {
		t.Fatal("empty name must not be sent")
	}
}

func TestLocationsValidation(t *testing.T) {
	c, _ := New("k")
	ctx := context.Background()
	if _, err := c.Municipalities(ctx, " "); err == nil {
		t.Fatal("empty region must fail")
	}
	if _, err := c.Streets(ctx, "CIUDAD REAL", "", ""); err == nil {
		t.Fatal("empty municipality must fail")
	}
	if _, err := c.Streets(ctx, "", "AGUDO", ""); err == nil {
		t.Fatal("empty region must fail")
	}
	if _, err := c.Neighbors(ctx, " ", ""); !errors.Is(err, errEmptyReference) {
		t.Fatalf("neighbors: %v", err)
	}
	if _, err := c.Subparcels(ctx, "", ParcelOptions{}); !errors.Is(err, errEmptyReference) {
		t.Fatalf("subparcels: %v", err)
	}
}

func TestCropCatalogWithoutKey(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{
		"locale": "es", "locales": CropLanguages, "sources": []string{"ES", "AT"}, "count": 1,
		"useClasses": []map[string]any{{"code": "orchard", "name": "Frutales", "labels": map[string]string{"en": "Orchard"}}},
		"crops":      []map[string]any{{"code": "AT:53", "source": "AT", "name": "Viñedo", "original": "Weingärten", "useClass": "vineyard", "labels": map[string]string{"de": "Weingärten"}}},
	}))
	c := NewPublic(WithBaseURL(api.server.URL))
	cat, err := c.CropCatalog(context.Background(), "ES")
	if err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Path != "/v1/reference/crops" || req.Query["lang"][0] != "es" || req.Header.Get("X-API-Key") != "" {
		t.Fatalf("request: %+v", req)
	}
	if cat.Locale != "es" || cat.Count != 1 || len(cat.Locales) != 10 || cat.Crops[0].UseClass != "vineyard" || cat.Crops[0].Labels["de"] != "Weingärten" || cat.UseClasses[0].Labels["en"] != "Orchard" {
		t.Fatalf("catalog: %+v", cat)
	}
}

func TestCropCatalogWithKeyStillSendsKey(t *testing.T) {
	api := newFakeAPI(t, echoData(map[string]any{"locale": "en", "count": 0}))
	if _, err := api.client(t).CropCatalog(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	req := api.last()
	if req.Header.Get("X-API-Key") != "pk_test" {
		t.Fatalf("key: %q", req.Header.Get("X-API-Key"))
	}
	if _, ok := req.Query["lang"]; ok {
		t.Fatal("empty lang must not be sent")
	}
}

func TestPublicClientDefaultsAndPaidEndpoint401(t *testing.T) {
	c := NewPublic()
	if c.baseURL != DefaultBaseURL || c.maxRetries != DefaultMaxRetries || c.httpClient == nil {
		t.Fatalf("defaults: %+v", c)
	}
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, 401, fail("UNAUTHORIZED", "A valid X-API-Key header is required.", nil))
	})
	_, err := NewPublic(WithBaseURL(api.server.URL)).Provinces(context.Background())
	var apiErr *APIError
	if !errors.Is(err, ErrAuthentication) || !errors.As(err, &apiErr) || apiErr.Code != "UNAUTHORIZED" || api.count() != 1 {
		t.Fatalf("err: %v", err)
	}
}

func TestNewEndpointsQuotaExceeded(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		w.Header().Set("X-Quota-Remaining", "0")
		writeJSON(w, 429, fail("KEY_AUTH_004", "Monthly quota used up (5000/5000).", nil))
	})
	c := api.client(t)
	ctx := context.Background()
	calls := []func() error{
		func() error { _, err := c.Subparcels(ctx, "X", ParcelOptions{}); return err },
		func() error { _, err := c.Neighbors(ctx, "X", ""); return err },
		func() error { _, err := c.Provinces(ctx); return err },
		func() error { _, err := c.Municipalities(ctx, "MADRID"); return err },
		func() error { _, err := c.Streets(ctx, "MADRID", "MADRID", ""); return err },
	}
	for i, call := range calls {
		if err := call(); !errors.Is(err, ErrQuotaExceeded) {
			t.Fatalf("call %d: %v", i, err)
		}
	}
	if api.count() != len(calls) {
		t.Fatalf("KEY_AUTH_004 must not be retried: %d requests", api.count())
	}
}

func TestMarketZonePricesAndTerrainNitrateZones(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		if strings.HasSuffix(r.URL.Path, "/market") {
			writeJSON(w, 200, ok(map[string]any{
				"available": true, "status": "complete", "estimatedPriceEur": 0, "pricePerM2Eur": 0, "salesCount": 0,
				"zonePrices": map[string]any{
					"zone": "Ciudad Real", "zoneLevel": "province", "municipality": "Santa Cruz de Mudela",
					"urban": map[string]any{"pricePerM2Eur": 812.4, "statistic": "mean", "authority": "MIVAU", "period": "2026Q1"},
					"rural": map[string]any{"pricePerM2Eur": 0.9, "pricePerHaEur": 9000, "statistic": "mean", "authority": "MAPA", "period": "2024"},
				},
			}))
			return
		}
		writeJSON(w, 200, ok(map[string]any{"reference": "X", "country": "ES", "nitrateZones": map[string]any{"status": "ok", "intersects": false}}))
	})
	c := api.client(t)
	m, err := c.Market(context.Background(), "X", "ES")
	if err != nil {
		t.Fatal(err)
	}
	z := m.ZonePrices
	if z == nil || z.ZoneLevel != "province" || z.Urban.PricePerM2EUR != 812.4 || z.Rural.PricePerHaEUR != 9000 || z.Rural.Authority != "MAPA" {
		t.Fatalf("zone prices: %+v", z)
	}
	tr, err := c.Terrain(context.Background(), "X", LocatedOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tr.NitrateZones), `"status":"ok"`) {
		t.Fatalf("nitrate zones: %s", tr.NitrateZones)
	}
}
