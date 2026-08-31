# weather-cli

A simple CLI that fetches current weather for a city, using [Open-Meteo](https://open-meteo.com/) (no API key needed).

Built to learn HTTP requests and Cobra in Go.

## Usage

```bash
go run . now "San Francisco"
```

## Structure

```
cmd/       # Cobra commands (root, now)
internal/  # Open-Meteo client
model/     # response structs
```
