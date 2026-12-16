package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/egorka-hub/weather-cli/internal/cache"
	"github.com/egorka-hub/weather-cli/internal/config"
	"github.com/egorka-hub/weather-cli/internal/provider/openmeteo"
)

const (
	forecastHours = 6
	forecastDays  = 7
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	c := cache.New()
	c.Set("today:Moscow", "Sunny, 20°C", 5*time.Second)

	value, fetchedAt, ok := c.Get("today:Moscow")
	if ok {
		fmt.Printf("Cached: %v (fetched %v ago)\n", value, time.Since(fetchedAt))
	}

	time.Sleep(6 * time.Second)

	_, _, ok = c.Get("today:Moscow")
	if !ok {
		fmt.Println("Cache expired — need fresh data")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client := openmeteo.NewClient()

	today, err := client.GetToday(ctx, cfg.DefaultCity)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("City: %s\n", today.City)
	fmt.Printf("Temperature: %.1f°C (feels like %.1f°C)\n", today.TemperatureC, today.FeelsLikeC)
	fmt.Printf("Condition: %s\n", today.Condition)
	fmt.Printf("Wind: %.1f m/s at %d°\n", today.WindSpeedMS, today.WindDirectionDeg)
	fmt.Printf("Humidity: %d%%\n", today.HumidityPercent)

	hourly, err := client.GetHourly(ctx, cfg.DefaultCity, forecastHours)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("\nHourly forecast (%s, %d hours):\n", cfg.DefaultCity, forecastHours)
	for _, h := range hourly {
		fmt.Printf("  %s  %.1f°C  precip %d%%  wind %.1f m/s\n",
			h.Time.Format("15:04"), h.TemperatureC, h.POPPercent, h.WindSpeedMS)
	}

	daily, err := client.GetDaily(ctx, cfg.DefaultCity, forecastDays)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("\nDaily forecast (%s, %d days):\n", cfg.DefaultCity, forecastDays)
	for _, d := range daily {
		fmt.Printf("  %s  %.1f°C - %.1f°C  %-21s  precip %d%%\n",
			d.Date.Format("Jan 02"), d.TempMinC, d.TempMaxC, d.Condition, d.POPPercent)
	}
}
