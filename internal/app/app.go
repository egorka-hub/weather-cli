package app

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/egorka-hub/weather-cli/internal/cache"
	"github.com/egorka-hub/weather-cli/internal/config"
	"github.com/egorka-hub/weather-cli/internal/domain"
	"github.com/egorka-hub/weather-cli/internal/provider"
	"github.com/egorka-hub/weather-cli/internal/provider/openmeteo"
	"github.com/egorka-hub/weather-cli/internal/ui"
)

const (
	todayTTL  = 5 * time.Minute
	hourlyTTL = 15 * time.Minute
	dailyTTL  = 30 * time.Minute

	forecastHours = 12
	forecastDays  = 7

	requestTimeout = 10 * time.Second
)

type screen int

const (
	screenToday screen = iota
	screenHourly
	screenDaily
)

type application struct {
	config   config.Config
	cache    *cache.TTLCache
	provider provider.WeatherProvider
	city     string
	cityName string
	reader   *bufio.Reader
}

func Run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	a := &application{
		config:   cfg,
		cache:    cache.New(),
		provider: openmeteo.NewClient(),
		city:     cfg.DefaultCity,
		reader:   bufio.NewReader(os.Stdin),
	}

	for a.city == "" {
		err := a.changeCity("Введите город по умолчанию: ")
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			printError(err)
		}
	}

	return a.loop()
}

func (a *application) loop() error {
	current := screenToday
	force := false
	redraw := true

	for {
		if redraw {
			fmt.Println()
			if err := a.render(current, force); err != nil {
				printError(err)
			}
			fmt.Println()
			fmt.Print(ui.RenderMenu())
		}
		force = false
		redraw = true

		input, err := a.readLine("> ")
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}

		switch strings.ToLower(input) {
		case "1":
			current = screenHourly
		case "2":
			current = screenDaily
		case "r":
			force = true
		case "c":
			err := a.changeCity("Введите новый город: ")
			if errors.Is(err, io.EOF) {
				return nil
			}
			if err != nil {
				printError(err)
				redraw = false
				continue
			}
			current = screenToday
		case "q":
			fmt.Println("Выход.")
			return nil
		default:
			fmt.Println("Unknown command. Available: 1, 2, C, R, Q")
			redraw = false
		}
	}
}

func (a *application) render(s screen, force bool) error {
	switch s {
	case screenHourly:
		return a.renderHourly(force)
	case screenDaily:
		return a.renderDaily(force)
	default:
		return a.renderToday(force)
	}
}

func (a *application) renderToday(force bool) error {
	key := a.cacheKey("today")

	if !force {
		if value, fetchedAt, ok := a.cache.Get(key); ok {
			a.printHeader(true, fetchedAt)
			fmt.Print(ui.RenderToday(value.(domain.Today)))
			return nil
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	today, err := a.provider.GetToday(ctx, a.city)
	if err != nil {
		return err
	}

	a.cache.Set(key, today, todayTTL)
	a.cityName = today.City

	a.printHeader(false, time.Now())
	fmt.Print(ui.RenderToday(today))
	return nil
}

func (a *application) renderHourly(force bool) error {
	key := a.cacheKey("hourly")
	title := fmt.Sprintf("Почасовой прогноз (%d часов):", forecastHours)

	if !force {
		if value, fetchedAt, ok := a.cache.Get(key); ok {
			a.printHeader(true, fetchedAt)
			fmt.Println(title)
			fmt.Print(ui.RenderHourly(value.([]domain.HourlyEntry)))
			return nil
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	hourly, err := a.provider.GetHourly(ctx, a.city, forecastHours)
	if err != nil {
		return err
	}

	a.cache.Set(key, hourly, hourlyTTL)

	a.printHeader(false, time.Now())
	fmt.Println(title)
	fmt.Print(ui.RenderHourly(hourly))
	return nil
}

func (a *application) renderDaily(force bool) error {
	key := a.cacheKey("daily")
	title := "Прогноз на неделю:"

	if !force {
		if value, fetchedAt, ok := a.cache.Get(key); ok {
			a.printHeader(true, fetchedAt)
			fmt.Println(title)
			fmt.Print(ui.RenderDaily(value.([]domain.DailyEntry)))
			return nil
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	daily, err := a.provider.GetDaily(ctx, a.city, forecastDays)
	if err != nil {
		return err
	}

	a.cache.Set(key, daily, dailyTTL)

	a.printHeader(false, time.Now())
	fmt.Println(title)
	fmt.Print(ui.RenderDaily(daily))
	return nil
}

func (a *application) changeCity(prompt string) error {
	city, err := a.readLine(prompt)
	if err != nil {
		return err
	}
	if city == "" {
		return errors.New("city name cannot be empty")
	}

	ctx, cancel := context.WithTimeout(context.Background(), requestTimeout)
	defer cancel()

	today, err := a.provider.GetToday(ctx, city)
	if err != nil {
		return err
	}

	cfg := a.config
	cfg.DefaultCity = city
	if err := config.Save(cfg); err != nil {
		return err
	}

	a.config = cfg
	a.city = city
	a.cityName = today.City
	return nil
}

func (a *application) readLine(prompt string) (string, error) {
	fmt.Print(prompt)

	line, err := a.reader.ReadString('\n')
	line = strings.TrimSpace(line)

	if errors.Is(err, io.EOF) && line != "" {
		return line, nil
	}
	return line, err
}

func (a *application) cacheKey(kind string) string {
	return kind + ":" + strings.ToLower(a.city)
}

func (a *application) printHeader(cached bool, fetchedAt time.Time) {
	name := a.cityName
	if name == "" {
		name = a.city
	}
	fmt.Println(ui.Header(name, cached, fetchedAt))
}

func printError(err error) {
	if errors.Is(err, provider.ErrCityNotFound) {
		fmt.Println("Error: city not found. Try another name.")
		return
	}
	fmt.Println("Error:", err)
}
