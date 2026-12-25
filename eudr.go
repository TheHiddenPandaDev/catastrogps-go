package catastrogps

import (
	"context"
	"encoding/json"
	"net/url"
)

type EUDROptions struct {
	Country         string
	Geometry        string
	ProducerName    string
	ProductionPlace string
}

type EUDRTreeCover struct {
	AreaHa  float64 `json:"areaHa"`
	Percent float64 `json:"percent"`
}

type EUDRTreeLossYear struct {
	Year   int     `json:"year"`
	AreaHa float64 `json:"areaHa"`
}

type EUDRTreeLoss struct {
	AreaHa float64            `json:"areaHa"`
	ByYear []EUDRTreeLossYear `json:"byYear"`
}

type EUDRForest struct {
	Signal            string        `json:"signal"`
	TreeCover2020     EUDRTreeCover `json:"treeCover2020"`
	TreeLossSince2021 EUDRTreeLoss  `json:"treeLossSince2021"`
	LastYear          int           `json:"lastYear"`
}

type EUDRSource struct {
	Name     string `json:"name"`
	Licence  string `json:"licence,omitempty"`
	URL      string `json:"url,omitempty"`
	DataDate string `json:"dataDate,omitempty"`
}

type EUDRShape struct {
	Polygons       int  `json:"polygons"`
	Points         int  `json:"points"`
	HolesSplit     int  `json:"holesSplit"`
	CrossingsFixed bool `json:"crossingsFixed"`
}

type EUDRPlot struct {
	Reference      string          `json:"reference"`
	Country        string          `json:"country"`
	AreaHa         float64         `json:"areaHa"`
	OfficialAreaHa *float64        `json:"officialAreaHa,omitempty"`
	AreaCheck      string          `json:"areaCheck"`
	Shape          EUDRShape       `json:"shape"`
	Forest         EUDRForest      `json:"forest"`
	Geolocation    json.RawMessage `json:"geolocation"`
	Notice         string          `json:"notice"`
	Sources        []EUDRSource    `json:"sources"`
	Attribution    string          `json:"attribution"`
}

func (o EUDROptions) query() url.Values {
	q := countryQuery(o.Country)
	setIf(q, "geometry", o.Geometry)
	setIf(q, "producerName", o.ProducerName)
	setIf(q, "productionPlace", o.ProductionPlace)
	return q
}

func (c *Client) EUDRPlot(ctx context.Context, reference string, opts EUDROptions) (*EUDRPlot, error) {
	return callParcel[EUDRPlot](ctx, c, reference, "/eudr", opts.query())
}

func (c *Client) EUDRGeoJSON(ctx context.Context, reference string, opts EUDROptions) ([]byte, error) {
	path, err := parcelPath(reference, "/eudr")
	if err != nil {
		return nil, err
	}
	return c.getFile(ctx, path, opts.query(), fileGeoJSON)
}
