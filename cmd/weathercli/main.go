package main

import (
	"fmt"
	"os"

	"github.com/egorka-hub/weather-cli/internal/app"
)

func main() {
	if err := app.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}
