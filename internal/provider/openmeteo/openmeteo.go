package openmeteo

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egorka-hub/weather-cli/internal/domain"
)

type geocodingResponse struct {
	Results []struct {
		Name    string  `json:"name"`
		Region  string  `json:"admin1"`
		Country string  `json:"country"`
		Lat     float64 `json:"latitude"`
		Lon     float64 `json:"longitude"`
	} `json:"results"`
}

const geocodingURL = "https://geocoding-api.open-meteo.com/v1/search"
const forecastURL = "https://api.open-meteo.com/v1/forecast"

var currentVars = []string{
	"temperature_2m",
	"apparent_temperature",
	"weather_code",
	"wind_speed_10m",
	"wind_direction_10m",
	"relative_humidity_2m",
	"pressure_msl",
	"visibility",
	"precipitation",
}

const forecastTimeLayout = "2006-01-02T15:04"

type forecastResponse struct {
	Current struct {
		Time          string  `json:"time"`
		Temperature   float64 `json:"temperature_2m"`
		FeelsLike     float64 `json:"apparent_temperature"`
		WeatherCode   int     `json:"weather_code"`
		WindSpeed     float64 `json:"wind_speed_10m"`
		WindDirection int     `json:"wind_direction_10m"`
		Humidity      int     `json:"relative_humidity_2m"`
		Pressure      float64 `json:"pressure_msl"`
		Visibility    float64 `json:"visibility"`
		Precipitation float64 `json:"precipitation"`
	} `json:"current"`
}

func geocode(city string) (name string, lat, lon float64, err error) {
	params := url.Values{}
	params.Set("name", city)
	params.Set("count", "1")
	params.Set("language", "en")

	requestURL := geocodingURL + "?" + params.Encode()

	resp, err := http.Get(requestURL)
	if err != nil {
		return "", 0, 0, fmt.Errorf("geocoding request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", 0, 0, fmt.Errorf("geocoding: unexpected status: %s", resp.Status)
	}

	var data geocodingResponse

	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return "", 0, 0, fmt.Errorf("decode geocoding response: %w", err)
	}

	if len(data.Results) == 0 {
		return "", 0, 0, fmt.Errorf("city not found: %s", city)
	}

	r := data.Results[0]

	s := fmt.Sprintf("%s, %s, %s", r.Name, r.Region, r.Country)

	return s, r.Lat, r.Lon, nil
}

func getCurrentWeather(lat, lon float64) (domain.Today, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprint(lat))
	params.Set("longitude", fmt.Sprint(lon))
	params.Set("current", strings.Join(currentVars, ","))
	params.Set("wind_speed_unit", "ms")

	requestURL := forecastURL + "?" + params.Encode()

	resp, err := http.Get(requestURL)
	if err != nil {
		return domain.Today{}, fmt.Errorf("current weather request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return domain.Today{}, fmt.Errorf("current weather: unexpected status: %s", resp.Status)
	}

	var data forecastResponse

	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return domain.Today{}, fmt.Errorf("current weather response: %w", err)
	}

	r := data.Current

	updatedAt, err := time.Parse(forecastTimeLayout, r.Time)
	if err != nil {
		return domain.Today{}, fmt.Errorf("parse current weather time: %w", err)
	}

	return domain.Today{
		TemperatureC:     r.Temperature,
		FeelsLikeC:       r.FeelsLike,
		Condition:        weatherCodeToText(r.WeatherCode),
		WindSpeedMS:      r.WindSpeed,
		WindDirectionDeg: r.WindDirection,
		HumidityPercent:  r.Humidity,
		PressureHPa:      int(math.Round(r.Pressure)),
		VisibilityKm:     r.Visibility / 1000,
		PrecipitationMm:  r.Precipitation,
		UpdatedAt:        updatedAt,
	}, nil
}

func weatherCodeToText(code int) string {
	switch code {
	case 0:
		return "Ясно"
	case 1, 2, 3:
		return "Переменная облачность"
	case 45, 48:
		return "Туман"
	case 51, 53, 55:
		return "Морось"
	case 56, 57:
		return "Ледяная морось"
	case 61, 63, 65:
		return "Дождь"
	case 66, 67:
		return "Ледяной дождь"
	case 71, 73, 75:
		return "Снег"
	case 77:
		return "Снежная крупа"
	case 80, 81, 82:
		return "Ливень"
	case 85, 86:
		return "Снегопад"
	case 95:
		return "Гроза"
	case 96, 99:
		return "Гроза с градом"
	default:
		return "unknown"
	}
}
