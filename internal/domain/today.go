package domain

import "time"

type Today struct {
	City             string
	TemperatureC     float64
	FeelsLikeC       float64
	Condition        string
	WindSpeedMS      float64
	WindDirectionDeg int
	HumidityPercent  int
	PressureHPa      int
	VisibilityKm     float64
	PrecipitationMm  float64
	UpdatedAt        time.Time
}
