package catastrogps

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const (
	mapKeyPrefix = "pk_map_"
	mapsPath     = "/v1/tiles"
	tileTemplate = "/{z}/{x}/{y}"
)

type Tile struct {
	Z int
	X int
	Y int
}

type ParcelMapSource struct {
	LicensedSource
	Attribution string `json:"attribution"`
	Updated     string `json:"updated"`
}

type ParcelMap struct {
	Code        string            `json:"code"`
	Country     string            `json:"country"`
	Name        string            `json:"name"`
	Format      string            `json:"format"`
	ContentType string            `json:"contentType"`
	TileSize    *int              `json:"tileSize,omitempty"`
	MinZoom     int               `json:"minZoom"`
	MaxZoom     int               `json:"maxZoom"`
	Bounds      []float64         `json:"bounds"`
	TileJSON    string            `json:"tileJson"`
	Tiles       string            `json:"tiles"`
	Layer       string            `json:"layer,omitempty"`
	Fields      map[string]string `json:"fields,omitempty"`
	Notice      string            `json:"notice"`
	Sources     []ParcelMapSource `json:"sources"`
	Attribution string            `json:"attribution"`
}

type UnavailableMap struct {
	Country string `json:"country"`
	Reason  string `json:"reason"`
}

type ParcelMapList struct {
	Count        int              `json:"count"`
	Items        []ParcelMap      `json:"items"`
	NotAvailable []UnavailableMap `json:"notAvailable"`
	TilesPerUnit int              `json:"tilesPerUnit"`
}

type TileJSONLayer struct {
	ID          string            `json:"id"`
	Description string            `json:"description,omitempty"`
	MinZoom     *int              `json:"minzoom,omitempty"`
	MaxZoom     *int              `json:"maxzoom,omitempty"`
	Fields      map[string]string `json:"fields"`
}

type TileJSON struct {
	Version      string          `json:"tilejson"`
	Name         string          `json:"name,omitempty"`
	Description  string          `json:"description,omitempty"`
	Attribution  string          `json:"attribution"`
	Scheme       string          `json:"scheme,omitempty"`
	Tiles        []string        `json:"tiles"`
	MinZoom      int             `json:"minzoom"`
	MaxZoom      int             `json:"maxzoom"`
	Bounds       []float64       `json:"bounds,omitempty"`
	VectorLayers []TileJSONLayer `json:"vector_layers,omitempty"`
}

func mapPath(mapCode string) (string, error) {
	cleaned := strings.TrimSpace(mapCode)
	if cleaned == "" {
		return "", errors.New("catastrogps: map code must not be empty")
	}
	return mapsPath + "/" + url.PathEscape(cleaned), nil
}

func (c *Client) mapAddress(mapCode, suffix, mapKey string) (string, error) {
	path, err := mapPath(mapCode)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(mapKey, mapKeyPrefix) {
		return "", fmt.Errorf("catastrogps: only a map key (%s...) may go in a map address, never a secret key",
			mapKeyPrefix)
	}
	return c.baseURL + path + suffix + "?key=" + url.QueryEscape(mapKey), nil
}

func (c *Client) ParcelMaps(ctx context.Context) (*ParcelMapList, error) {
	return call[ParcelMapList](ctx, c, http.MethodGet, mapsPath, nil, nil)
}

func (c *Client) TileJSON(ctx context.Context, mapCode string) (*TileJSON, error) {
	path, err := mapPath(mapCode)
	if err != nil {
		return nil, err
	}
	return call[TileJSON](ctx, c, http.MethodGet, path, nil, nil)
}

func (c *Client) TileJSONURL(mapCode, mapKey string) (string, error) {
	return c.mapAddress(mapCode, "", mapKey)
}

func (c *Client) TileURL(mapCode, mapKey string) (string, error) {
	return c.mapAddress(mapCode, tileTemplate, mapKey)
}

func (c *Client) TileURLAt(mapCode, mapKey string, tile Tile) (string, error) {
	if tile.Z < 0 || tile.X < 0 || tile.Y < 0 {
		return "", errors.New("catastrogps: z, x and y must be whole numbers from 0 up")
	}
	return c.mapAddress(mapCode, fmt.Sprintf("/%d/%d/%d", tile.Z, tile.X, tile.Y), mapKey)
}
