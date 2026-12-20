package ui

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/egorka-hub/weather-cli/internal/domain"
)

const (
	reset  = "\x1b[0m"
	bold   = "\x1b[1m"
	cyan   = "\x1b[36m"
	blue   = "\x1b[34m"
	yellow = "\x1b[33m"
	red    = "\x1b[31m"
	gray   = "\x1b[90m"
)

func colorsEnabled() bool {
	return os.Getenv("TERM") != "dumb"
}

func paint(style, text string) string {
	if !colorsEnabled() {
		return text
	}
	return style + text + reset
}

func colorTemp(celsius float64, text string) string {
	switch {
	case celsius < 0:
		return paint(blue, text)
	case celsius <= 25:
		return paint(yellow, text)
	default:
		return paint(red, text)
	}
}

func iconForCondition(cond string) string {
	cond = strings.ToLower(cond)

	switch {
	case strings.Contains(cond, "гроз"):
		return "⚡"
	case strings.Contains(cond, "дожд"), strings.Contains(cond, "ливен"), strings.Contains(cond, "морос"):
		return "☔"
	case strings.Contains(cond, "сне"):
		return "⛄"
	case strings.Contains(cond, "ясн"):
		return "🌞"
	case strings.Contains(cond, "облачн"):
		return "⛅"
	case strings.Contains(cond, "туман"):
		return "🌁"
	default:
		return ""
	}
}

func Header(city string, cached bool, fetchedAt time.Time) string {
	mins := int(time.Since(fetchedAt).Minutes())
	ago := fmt.Sprintf("%d мин назад", mins)

	if mins < 1 {
		ago = "только что"
	}

	info := " • обновлено " + ago

	if cached {
		info += " • из кэша"
	}

	return paint(bold, city) + paint(gray, info)
}

func RenderToday(t domain.Today) string {
	var b strings.Builder

	fmt.Fprintf(&b, "%s [%s]\n", paint(bold, "Сегодня в "+t.City), iconForCondition(t.Condition))

	temp := colorTemp(t.TemperatureC, fmt.Sprintf("%.1f°C", t.TemperatureC))
	feels := colorTemp(t.FeelsLikeC, fmt.Sprintf("%.1f°C", t.FeelsLikeC))
	fmt.Fprintf(&b, "  %-18s%s (ощущается как %s)\n", "Температура:", temp, feels)

	fmt.Fprintf(&b, "  %-18s%s\n", "Условие:", t.Condition)
	fmt.Fprintf(&b, "  %-18s%.1f м/с (%d°)\n", "Ветер:", t.WindSpeedMS, t.WindDirectionDeg)
	fmt.Fprintf(&b, "  %-18s%d%%\n", "Влажность:", t.HumidityPercent)
	fmt.Fprintf(&b, "  %-18s%d hPa\n", "Давление:", t.PressureHPa)

	vis := "—"
	if t.VisibilityKm > 0 {
		vis = fmt.Sprintf("%.1f км", t.VisibilityKm)
	}
	fmt.Fprintf(&b, "  %-18s%s\n", "Видимость:", vis)

	fmt.Fprintf(&b, "  %-18s%.1f мм\n", "Осадки (1ч):", t.PrecipitationMm)

	return b.String()
}

func RenderMenu() string {
	key := func(k, label string) string {
		return paint(cyan, "["+k+"]") + " " + label
	}

	line := paint(gray, strings.Repeat("─", 60))
	items := strings.Join([]string{
		key("1", "Почасовой (12 ч)"),
		key("2", "На 7 дней"),
		key("C", "Сменить город"),
		key("R", "Обновить"),
		key("Q", "Выход"),
	}, "  ")

	return line + "\n" + items + "\n"
}
