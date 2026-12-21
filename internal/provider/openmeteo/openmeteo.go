package openmeteo

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/egorka-hub/weather-cli/internal/domain"
	"github.com/egorka-hub/weather-cli/internal/retry"
)

type geocodingResp struct {
	Results []struct {
		Name    string  `json:"name"`
		Region  string  `json:"admin1"`
		Country string  `json:"country"`
		Lat     float64 `json:"latitude"`
		Lon     float64 `json:"longitude"`
	} `json:"results"`
}

type forecastResp struct {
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

	Daily struct {
		Time                        []string  `json:"time"`
		WeatherCode                 []int     `json:"weather_code"`
		TemperatureMin              []float64 `json:"temperature_2m_min"`
		TemperatureMax              []float64 `json:"temperature_2m_max"`
		PrecipitationProbabilityMax []float64 `json:"precipitation_probability_max"`
		WindSpeedMax                []float64 `json:"wind_speed_10m_max"`
	} `json:"daily"`

	Hourly struct {
		Time                     []string  `json:"time"`
		Temperature              []float64 `json:"temperature_2m"`
		PrecipitationProbability []float64 `json:"precipitation_probability"`
		WindSpeed                []float64 `json:"wind_speed_10m"`
	} `json:"hourly"`
}

type Client struct {
	HTTPClient *http.Client
}

const geocodingURL = "https://geocoding-api.open-meteo.com/v1/search"
const forecastURL = "https://api.open-meteo.com/v1/forecast"
const forecastTimeLayout = "2006-01-02T15:04"
const forecastDateLayout = "2006-01-02"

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

var hourlyVars = []string{
	"temperature_2m",
	"precipitation_probability",
	"wind_speed_10m",
}

var dailyVars = []string{
	"weather_code",
	"temperature_2m_min",
	"temperature_2m_max",
	"precipitation_probability_max",
	"wind_speed_10m_max",
}

func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *Client) geocode(ctx context.Context, city string) (name string, lat, lon float64, err error) {
	params := url.Values{}
	params.Set("name", city)
	params.Set("count", "1")
	params.Set("language", "en")

	requestURL := geocodingURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return "", 0, 0, fmt.Errorf("create geocoding request: %w", err)
	}

	var resp *http.Response

	err = retry.Do(ctx, 3, 250*time.Millisecond, func() error {
		resp, err = c.HTTPClient.Do(req)
		return err
	})
	if err != nil {
		return "", 0, 0, fmt.Errorf("geocoding request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", 0, 0, fmt.Errorf("geocoding: unexpected status: %s", resp.Status)
	}

	var data geocodingResp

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

func (c *Client) forecast(ctx context.Context, lat, lon float64, days int) (*forecastResp, error) {
	params := url.Values{}
	params.Set("latitude", fmt.Sprint(lat))
	params.Set("longitude", fmt.Sprint(lon))
	params.Set("current", strings.Join(currentVars, ","))
	params.Set("wind_speed_unit", "ms")
	params.Set("forecast_days", fmt.Sprint(days))
	params.Set("hourly", strings.Join(hourlyVars, ","))
	params.Set("daily", strings.Join(dailyVars, ","))
	params.Set("timezone", "auto")

	requestURL := forecastURL + "?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("forecast request: %w", err)
	}

	var resp *http.Response

	err = retry.Do(ctx, 3, 250*time.Millisecond, func() error {
		resp, err = c.HTTPClient.Do(req)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("forecast request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("forecast: unexpected status: %s", resp.Status)
	}

	var data forecastResp

	err = json.NewDecoder(resp.Body).Decode(&data)
	if err != nil {
		return nil, fmt.Errorf("forecast response: %w", err)
	}

	return &data, nil
}

func (c *Client) GetToday(ctx context.Context, city string) (domain.Today, error) {
	name, lat, lon, err := c.geocode(ctx, city)
	if err != nil {
		return domain.Today{}, err
	}

	resp, err := c.forecast(ctx, lat, lon, 1)
	if err != nil {
		return domain.Today{}, err
	}

	r := resp.Current

	updatedAt, err := parseForecastTime(r.Time)
	if err != nil {
		return domain.Today{}, fmt.Errorf("parse forecast time: %w", err)
	}

	return domain.Today{
		City:             name,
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

func (c *Client) GetHourly(ctx context.Context, city string, hours int) ([]domain.HourlyEntry, error) {
	_, lat, lon, err := c.geocode(ctx, city)
	if err != nil {
		return nil, err
	}

	// +1 день: ответ начинается с полуночи, и вечером часов одного дня не хватит.
	days := (hours+23)/24 + 1

	resp, err := c.forecast(ctx, lat, lon, days)
	if err != nil {
		return nil, err
	}

	// Current.Time приходит в часовом поясе города, как и Hourly.Time.
	now, err := parseForecastTime(resp.Current.Time)
	if err != nil {
		return nil, fmt.Errorf("parse current time: %w", err)
	}
	currentHour := now.Truncate(time.Hour)

	r := resp.Hourly

	var entries []domain.HourlyEntry

	for i, t := range r.Time {
		if len(entries) == hours {
			break
		}

		parsed, err := parseForecastTime(t)
		if err != nil {
			return nil, fmt.Errorf("parse hourly time: %w", err)
		}

		if parsed.Before(currentHour) {
			continue
		}

		entries = append(entries, domain.HourlyEntry{
			Time:         parsed,
			TemperatureC: r.Temperature[i],
			POPPercent:   int(r.PrecipitationProbability[i]),
			WindSpeedMS:  r.WindSpeed[i],
		})
	}

	return entries, nil
}

func (c *Client) GetDaily(ctx context.Context, city string, days int) ([]domain.DailyEntry, error) {
	_, lat, lon, err := c.geocode(ctx, city)
	if err != nil {
		return nil, err
	}

	resp, err := c.forecast(ctx, lat, lon, days)
	if err != nil {
		return nil, err
	}

	r := resp.Daily

	var entries []domain.DailyEntry

	for i, t := range r.Time {
		if i == days {
			break
		}

		parsed, err := parseForecastTime(t)
		if err != nil {
			return nil, fmt.Errorf("parse daily: %w", err)
		}

		entries = append(entries, domain.DailyEntry{
			Date:        parsed,
			TempMinC:    r.TemperatureMin[i],
			TempMaxC:    r.TemperatureMax[i],
			POPPercent:  int(r.PrecipitationProbabilityMax[i]),
			WindSpeedMS: r.WindSpeedMax[i],
			Condition:   weatherCodeToText(r.WeatherCode[i]),
		})
	}

	return entries, nil
}

func parseForecastTime(s string) (time.Time, error) {
	layouts := []string{forecastTimeLayout, forecastDateLayout}

	for _, layout := range layouts {
		t, err := time.Parse(layout, s)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("unknown time format: %q", s)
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
