package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/egorka-hub/weather-cli/internal/cache"
	"github.com/egorka-hub/weather-cli/internal/config"
	"github.com/egorka-hub/weather-cli/internal/provider/openmeteo"
	"github.com/egorka-hub/weather-cli/internal/retry"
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

	var wg sync.WaitGroup

	for i := range 10 {
		wg.Go(func() {
			c.Set("today:Moscow", i, time.Minute)
		})
	}

	for range 5 {
		wg.Go(func() {
			c.Get("today:Moscow")
		})
	}

	wg.Wait()
	fmt.Println("10 writers + 5 readers: OK")

	attempt := 0
	err = retry.Do(context.Background(), 3, 250*time.Millisecond, func() error {
		attempt++
		if attempt < 3 {
			err := errors.New("temporary failure")
			fmt.Printf("Attempt %d: %v\n", attempt, err)
			return err
		}
		fmt.Printf("Attempt %d: success!\n", attempt)
		return nil
	})
	if err != nil {
		fmt.Printf("Error: %v (after %d attempts)\n", err, attempt)
	} else {
		fmt.Println("Result: OK")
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
