package catastrogps

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const (
	maxLatitude  = 90
	maxLongitude = 180
	fileCSV      = "csv"
	fileGeoJSON  = "geojson"
)

type Point struct {
	Country string
	Lat     float64
	Lng     float64
}

type Circle struct {
	Lat    float64
	Lng    float64
	Radius float64
}

type BBox struct {
	West  float64
	South float64
	East  float64
	North float64
}

type Range struct {
	Min *float64
	Max *float64
}

type Days struct {
	Date string `json:"date,omitempty"`
	From string `json:"from,omitempty"`
	To   string `json:"to,omitempty"`
}

func Ptr[T any](value T) *T {
	return &value
}

func AtLeast(low float64) Range {
	return Range{Min: &low}
}

func AtMost(high float64) Range {
	return Range{Max: &high}
}

func Between(low, high float64) Range {
	return Range{Min: &low, Max: &high}
}

func Day(date string) Days {
	return Days{Date: date}
}

func Period(from, to string) Days {
	return Days{From: from, To: to}
}

func (d Days) complete() bool {
	if d.Date != "" {
		return d.From == "" && d.To == ""
	}
	return d.From != "" && d.To != ""
}

func (d Days) addTo(q url.Values) error {
	if !d.complete() {
		return errors.New("catastrogps: send either Date, or From and To")
	}
	setIf(q, "date", d.Date)
	setIf(q, "from", d.From)
	setIf(q, "to", d.To)
	return nil
}

func (p Point) query() (url.Values, error) {
	q, err := requiredCountryQuery(p.Country)
	if err != nil {
		return nil, err
	}
	return q, setPoint(q, p.Lat, p.Lng)
}

func requiredCountryQuery(country string) (url.Values, error) {
	q := countryQuery(country)
	if len(q) == 0 {
		return nil, errors.New("catastrogps: country must not be empty")
	}
	return q, nil
}

func setPoint(q url.Values, lat, lng float64) error {
	if !validCoordinate(lat, maxLatitude) || !validCoordinate(lng, maxLongitude) {
		return errors.New("catastrogps: lat must be within ±90 and lng within ±180")
	}
	q.Set("lat", formatFloat(lat))
	q.Set("lng", formatFloat(lng))
	return nil
}

func setCircle(q url.Values, circle *Circle) error {
	if circle == nil {
		return nil
	}
	setFloat(q, "radius", circle.Radius)
	return setPoint(q, circle.Lat, circle.Lng)
}

func setBBox(q url.Values, box *BBox) {
	if box != nil {
		q.Set("bbox", joinNumbers(box.West, box.South, box.East, box.North))
	}
}

func setPolygon(q url.Values, corners []LatLng) {
	var numbers []float64
	for _, corner := range corners {
		numbers = append(numbers, corner.Longitude, corner.Latitude)
	}
	setIf(q, "polygon", joinNumbers(numbers...))
}

func setRange(q url.Values, measure string, limits Range) {
	setNumber(q, "min"+measure, limits.Min)
	setNumber(q, "max"+measure, limits.Max)
}

func setNumber(q url.Values, key string, value *float64) {
	if value != nil {
		q.Set(key, formatFloat(*value))
	}
}

func setFloat(q url.Values, key string, value float64) {
	if value != 0 {
		q.Set(key, formatFloat(value))
	}
}

func setInt(q url.Values, key string, value int) {
	if value != 0 {
		q.Set(key, strconv.Itoa(value))
	}
}

func setBool(q url.Values, key string, value *bool) {
	if value != nil {
		q.Set(key, strconv.FormatBool(*value))
	}
}

func setTrue(q url.Values, key string, value bool) {
	if value {
		q.Set(key, "true")
	}
}

func setList(q url.Values, key string, values []string) {
	setIf(q, key, strings.Join(values, ","))
}

func setPage(q url.Values, cursor string, limit int) {
	setIf(q, "cursor", cursor)
	setInt(q, "limit", limit)
}

func joinNumbers(numbers ...float64) string {
	texts := make([]string, 0, len(numbers))
	for _, number := range numbers {
		texts = append(texts, formatFloat(number))
	}
	return strings.Join(texts, ",")
}

func callParcel[T any](ctx context.Context, c *Client, reference, suffix string, q url.Values) (*T, error) {
	path, err := parcelPath(reference, suffix)
	if err != nil {
		return nil, err
	}
	return call[T](ctx, c, http.MethodGet, path, q, nil)
}

func callPoint[T any](ctx context.Context, c *Client, path string, at Point) (*T, error) {
	q, err := at.query()
	if err != nil {
		return nil, err
	}
	return call[T](ctx, c, http.MethodGet, path, q, nil)
}

func (c *Client) getFile(ctx context.Context, path string, q url.Values, format string) ([]byte, error) {
	q.Set("format", format)
	resp, err := c.do(ctx, request{method: http.MethodGet, path: path, query: q, raw: true})
	if err != nil {
		return nil, err
	}
	return resp.body, nil
}
