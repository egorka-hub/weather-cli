package provider

import (
	"context"
	"errors"

	"github.com/egorka-hub/weather-cli/internal/domain"
)

var ErrCityNotFound = errors.New("city not found")

type WeatherProvider interface {
	GetToday(ctx context.Context, city string) (domain.Today, error)
	GetHourly(ctx context.Context, city string, hours int) ([]domain.HourlyEntry, error)
	GetDaily(ctx context.Context, city string, days int) ([]domain.DailyEntry, error)
}
