package catastrogps

import (
	"context"
	"net/http"
)

type WeatherMeasure struct {
	Value     float64 `json:"value"`
	StationID string  `json:"stationId"`
}

type WeatherHighlight struct {
	Value     float64 `json:"value"`
	Date      string  `json:"date,omitempty"`
	StationID string  `json:"stationId,omitempty"`
	Days      int     `json:"days"`
}

type MeasuredDay struct {
	RainMM          *WeatherMeasure `json:"rainMm,omitempty"`
	MaxGustKmh      *WeatherMeasure `json:"maxGustKmh,omitempty"`
	MaxTemperatureC *WeatherMeasure `json:"maxTemperatureC,omitempty"`
	MinTemperatureC *WeatherMeasure `json:"minTemperatureC,omitempty"`
	SnowDepthCm     *WeatherMeasure `json:"snowDepthCm,omitempty"`
}

type EstimatedDay struct {
	RainMM          *float64 `json:"rainMm,omitempty"`
	MaxWindKmh      *float64 `json:"maxWindKmh,omitempty"`
	MaxTemperatureC *float64 `json:"maxTemperatureC,omitempty"`
	MinTemperatureC *float64 `json:"minTemperatureC,omitempty"`
}

type WeatherDay struct {
	Date      string       `json:"date"`
	Measured  MeasuredDay  `json:"measured"`
	Estimated EstimatedDay `json:"estimated"`
}

type WeatherStation struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Altitude  *float64 `json:"altitude,omitempty"`
	Distance  int      `json:"distance"`
	RainDay   string   `json:"rainDay"`
}

type MeasuredExtremes struct {
	RainMM          *WeatherHighlight `json:"rainMm,omitempty"`
	MaxGustKmh      *WeatherHighlight `json:"maxGustKmh,omitempty"`
	MaxTemperatureC *WeatherHighlight `json:"maxTemperatureC,omitempty"`
	MinTemperatureC *WeatherHighlight `json:"minTemperatureC,omitempty"`
	SnowDepthCm     *WeatherHighlight `json:"snowDepthCm,omitempty"`
}

type EstimatedExtremes struct {
	RainMM          *WeatherHighlight `json:"rainMm,omitempty"`
	MaxWindKmh      *WeatherHighlight `json:"maxWindKmh,omitempty"`
	MaxTemperatureC *WeatherHighlight `json:"maxTemperatureC,omitempty"`
	MinTemperatureC *WeatherHighlight `json:"minTemperatureC,omitempty"`
}

type WeatherSummary struct {
	Measured  MeasuredExtremes  `json:"measured"`
	Estimated EstimatedExtremes `json:"estimated"`
}

type Weather struct {
	Reference    string           `json:"reference,omitempty"`
	Country      string           `json:"country"`
	Latitude     float64          `json:"latitude"`
	Longitude    float64          `json:"longitude"`
	From         string           `json:"from"`
	To           string           `json:"to"`
	Measurements string           `json:"measurements"`
	Summary      WeatherSummary   `json:"summary"`
	Days         []WeatherDay     `json:"days"`
	Stations     []WeatherStation `json:"stations"`
	Notice       string           `json:"notice"`
	Sources      []LicensedSource `json:"sources"`
	Attribution  string           `json:"attribution"`
}

func (c *Client) ParcelWeather(ctx context.Context, reference, country string, days Days) (*Weather, error) {
	q := countryQuery(country)
	if err := days.addTo(q); err != nil {
		return nil, err
	}
	return callParcel[Weather](ctx, c, reference, "/weather", q)
}

func (c *Client) SearchWeather(ctx context.Context, at Point, days Days) (*Weather, error) {
	q, err := at.query()
	if err != nil {
		return nil, err
	}
	if err := days.addTo(q); err != nil {
		return nil, err
	}
	return call[Weather](ctx, c, http.MethodGet, "/v1/search/weather", q, nil)
}
