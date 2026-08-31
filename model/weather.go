// Package model holds the shared data types for the weather CLI.
package model

import "fmt"

// GeocodeResult is a single match from the Open-Meteo Geocoding API.
type GeocodeResult struct {
	Name      string  `json:"name"`
	Country   string  `json:"country"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// CurrentWeather is the "current" block from the Open-Meteo Forecast API.
type CurrentWeather struct {
	Temperature float64 `json:"temperature_2m"`
	Humidity    float64 `json:"relative_humidity_2m"`
	WindSpeed   float64 `json:"wind_speed_10m"`
	WeatherCode int     `json:"weather_code"`
}

// Weather is the combined result returned to callers: geocoded location
// plus current conditions.
type Weather struct {
	City      string
	Country   string
	Latitude  float64
	Longitude float64
	Current   CurrentWeather
}

func (w *Weather) String() string {
	return fmt.Sprintf("%s\n%s\n%s\n%s\n",
		fmt.Sprintf("weather for: %s (%s)", w.City, w.Country),
		fmt.Sprintf("  Temp: %.1f°C", w.Current.Temperature),
		fmt.Sprintf("  Condition: %s", w.Current.Description()),
		fmt.Sprintf("  Wind: %.1f km/h", w.Current.WindSpeed),
	)
}

func (c CurrentWeather) Description() string {
	return DescribeWeather(c.WeatherCode)
}
