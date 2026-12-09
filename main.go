package main

import (
	"fmt"
	"os"

	"github.com/egorka-hub/weather-cli/internal/config"
)

func main() {

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Println("Default city:", cfg.DefaultCity)
}
