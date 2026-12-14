package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/egorka-hub/weather-cli/internal/config"
	"github.com/egorka-hub/weather-cli/internal/provider/openmeteo"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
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
}
