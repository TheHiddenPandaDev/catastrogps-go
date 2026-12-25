package catastrogps

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

const parcelMaps = `{"count": 1, "items": [{"code": "FR", "country": "FR", "name": "France", "format": "vector",
	"contentType": "application/vnd.mapbox-vector-tile", "minZoom": 13, "maxZoom": 16,
	"bounds": [-5.15, 41.3, 9.6, 51.1], "tileJson": "https://api.parcelgps.com/v1/tiles/FR",
	"tiles": "https://api.parcelgps.com/v1/tiles/FR/{z}/{x}/{y}", "layer": "parcels",
	"fields": {"ref": "Parcel reference"}, "notice": "Outlines have no legal value.",
	"sources": [{"name": "Cadastre Etalab", "licence": "Licence Ouverte 2.0", "url": "https://cadastre.data.gouv.fr/",
		"attribution": "DGFiP / Etalab", "updated": "2026-08-21"}],
	"attribution": "DGFiP / Etalab – cadastre (2026-08-21)"}],
	"notAvailable": [{"country": "SE", "reason": "The Swedish licence does not allow it."}], "tilesPerUnit": 100}`

var mapKey = "pk_map_" + strings.Repeat("0", 64)

func TestTheListBringsTheMapsTheirCreditAndWhatIsMissing(t *testing.T) {
	maps := must[ParcelMapList](t)(answering(t, parcelMaps).ParcelMaps(context.Background()))
	france := maps.Items[0]
	check(t, map[string]bool{
		"code":    contains(ParcelMapCodes, france.Code),
		"format":  france.Format == "vector" && france.Layer == "parcels" && france.TileSize == nil,
		"credit":  strings.HasPrefix(france.Attribution, "DGFiP") && france.Sources[0].Licence == "Licence Ouverte 2.0",
		"missing": maps.NotAvailable[0].Country == "SE",
		"units":   maps.TilesPerUnit == 100,
	})
}

func TestTheTileJSONComesWithoutAnEnvelope(t *testing.T) {
	api := newFakeAPI(t, func(w http.ResponseWriter, r *http.Request, n int) {
		writeJSON(w, http.StatusOK, map[string]any{"tilejson": "3.0.0", "attribution": "DGFiP / Etalab",
			"tiles": []string{"https://api.parcelgps.com/v1/tiles/FR/{z}/{x}/{y}"}, "minzoom": 13, "maxzoom": 16,
			"vector_layers": []any{map[string]any{"id": "parcels", "fields": map[string]string{"ref": "Reference"}}}})
	})
	tileJSON := must[TileJSON](t)(api.client(t).TileJSON(context.Background(), "FR"))
	check(t, map[string]bool{
		"version": tileJSON.Version == "3.0.0" && tileJSON.MinZoom == 13,
		"tiles":   tileJSON.Tiles[0] == "https://api.parcelgps.com/v1/tiles/FR/{z}/{x}/{y}",
		"layer":   tileJSON.VectorLayers[0].ID == "parcels",
		"credit":  tileJSON.Attribution == "DGFiP / Etalab",
	})
}

func TestTheMapAddressesNeedNoSecretKey(t *testing.T) {
	c := NewPublic()
	custom := NewPublic(WithBaseURL("https://api.example.test/"))
	for want, address := range map[string]func() (string, error){
		"https://api.parcelgps.com/v1/tiles/FR/{z}/{x}/{y}?key=": func() (string, error) {
			return c.TileURL("FR", mapKey)
		},
		"https://api.parcelgps.com/v1/tiles/DE-NW?key=": func() (string, error) {
			return c.TileJSONURL("DE-NW", mapKey)
		},
		"https://api.example.test/v1/tiles/FR/16/32551/23500?key=": func() (string, error) {
			return custom.TileURLAt("FR", mapKey, Tile{Z: 16, X: 32551, Y: 23500})
		},
	} {
		if got, err := address(); err != nil || got != want+mapKey {
			t.Errorf("got %q, want %q, err %v", got, want+mapKey, err)
		}
	}
}

func TestAMapAddressIsRefusedWhenItCannotWork(t *testing.T) {
	c := NewPublic()
	for _, secret := range []string{"cgps_live_secret", "", "pk_live_0"} {
		for _, err := range []error{errorOf(c.TileURL("FR", secret)), errorOf(c.TileJSONURL("FR", secret)),
			errorOf(c.TileURLAt("FR", secret, Tile{}))} {
			if err == nil || !strings.Contains(err.Error(), "never a secret key") {
				t.Errorf("key %q: %v", secret, err)
			}
			if secret != "" && err != nil && strings.Contains(err.Error(), secret) {
				t.Errorf("the key is in the error: %v", err)
			}
		}
	}
	if err := errorOf(c.TileURLAt("FR", mapKey, Tile{Z: 16, X: -1})); err == nil ||
		!strings.Contains(err.Error(), "whole numbers") {
		t.Errorf("negative tile: %v", err)
	}
	if err := errorOf(c.TileURL(" ", mapKey)); err == nil || !strings.Contains(err.Error(), "map code") {
		t.Errorf("empty map code: %v", err)
	}
}
