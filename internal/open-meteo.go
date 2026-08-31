package internal

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
	"weather/model"
)

const (
	geocodingBaseURL = "https://geocoding-api.open-meteo.com/v1"
	forecastBaseURL  = "https://api.open-meteo.com/v1"
)

// Client is an HTTP client for the Open-Meteo APIs. It is safe to reuse
// across calls — construct one with NewClient and hold onto it.
type Client struct {
	httpClient *http.Client
}

// NewClient returns a ready-to-use Open-Meteo API client with a sane
// default timeout.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetWeather resolves city to coordinates via the Geocoding API, then
// fetches the current forecast for those coordinates.
func (c *Client) GetWeather(ctx context.Context, city string) (*model.Weather, error) {
	geo, err := c.geocode(ctx, city)
	if err != nil {
		return nil, fmt.Errorf("geocoding %q: %w", city, err)
	}

	forecast, err := c.getForecast(ctx, geo.Latitude, geo.Longitude)
	if err != nil {
		return nil, fmt.Errorf("fetching forecast for %q: %w", city, err)
	}

	return &model.Weather{
		City:      geo.Name,
		Country:   geo.Country,
		Latitude:  geo.Latitude,
		Longitude: geo.Longitude,
		Current:   *forecast,
	}, nil
}

// geocode looks up latitude/longitude for a city name using the
// Open-Meteo Geocoding API. If multiple matches are returned, it uses
// the first (best-ranked) result.
func (c *Client) geocode(ctx context.Context, city string) (*model.GeocodeResult, error) {
	reqURL := fmt.Sprintf("%s/search?%s", geocodingBaseURL, url.Values{
		"name":  {city},
		"count": {"1"},
	}.Encode())

	var raw struct {
		Results []model.GeocodeResult `json:"results"`
	}

	if err := c.doGet(ctx, reqURL, &raw); err != nil {
		return nil, err
	}

	if len(raw.Results) == 0 {
		return nil, fmt.Errorf("no location found for %q", city)
	}

	return &raw.Results[0], nil
}

// getForecast fetches current weather conditions for the given
// coordinates using the Open-Meteo Forecast API.
func (c *Client) getForecast(ctx context.Context, lat, lon float64) (*model.CurrentWeather, error) {
	reqURL := fmt.Sprintf("%s/forecast?%s", forecastBaseURL, url.Values{
		"latitude":  {strconv.FormatFloat(lat, 'f', -1, 64)},
		"longitude": {strconv.FormatFloat(lon, 'f', -1, 64)},
		"current":   {"temperature_2m,relative_humidity_2m,wind_speed_10m,weather_code"},
	}.Encode())

	var raw struct {
		Current model.CurrentWeather `json:"current"`
	}

	if err := c.doGet(ctx, reqURL, &raw); err != nil {
		return nil, err
	}

	return &raw.Current, nil
}

// doGet performs a GET request against url and decodes the JSON
// response body into dest. It returns an error for non-2xx responses.
func (c *Client) doGet(ctx context.Context, reqURL string, dest any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("performing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status %d: %s", resp.StatusCode, body)
	}

	if err := json.NewDecoder(resp.Body).Decode(dest); err != nil {
		return fmt.Errorf("decoding response: %w", err)
	}

	return nil
}
