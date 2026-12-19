// Package theme reads waybar's current theme, so the pill's tooltip and the forecast page share its
// colors and font. It also holds the temperature bands that color both.
package theme

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/datapointchris/weatherboard/internal/config"
)

// Theme is waybar's named colors and its font family. Both are empty where waybar has no theme.
type Theme struct {
	Colors map[string]string `json:"colors"`
	Font   string            `json:"font"`
}

var (
	colorLine = regexp.MustCompile(`@define-color\s+([A-Za-z0-9_-]+)\s+(#[0-9a-fA-F]{6})\b`)
	fontLine  = regexp.MustCompile(`font-family:\s*"([^"]+)"`)
)

// Load reads waybar's themes/current.css and fonts/current.css under configHome.
func Load(configHome string) Theme {
	t := Theme{Colors: map[string]string{}}
	waybar := filepath.Join(configHome, "waybar")
	if css, err := os.ReadFile(filepath.Join(waybar, "themes", "current.css")); err == nil {
		for _, match := range colorLine.FindAllStringSubmatch(string(css), -1) {
			t.Colors[match[1]] = strings.ToLower(match[2])
		}
	}
	if css, err := os.ReadFile(filepath.Join(waybar, "fonts", "current.css")); err == nil {
		if match := fontLine.FindStringSubmatch(string(css)); match != nil {
			t.Font = match[1]
		}
	}
	return t
}

// Band names the color of temperatures below Under, in °F.
type Band struct {
	Under float64 `json:"under"`
	Color string  `json:"color"`
}

// Bands are the temperature colors from coldest up. Hottest colors everything above the last band.
var Bands = []Band{
	{32, "blue"},
	{50, "cyan"},
	{65, "green"},
	{80, "yellow"},
	{90, "orange"},
}

// Hottest is the color of temperatures above every band.
const Hottest = "red"

// TemperatureColor names the band's color for a temperature in units.
func TemperatureColor(temperature float64, units config.Units) string {
	fahrenheit := temperature
	if units != config.Imperial {
		fahrenheit = temperature*9/5 + 32
	}
	for _, band := range Bands {
		if fahrenheit < band.Under {
			return band.Color
		}
	}
	return Hottest
}

// ConditionColor names the color of a pill condition's glyph.
func ConditionColor(condition string) string {
	switch condition {
	case "clear":
		return "yellow"
	case "rain":
		return "blue"
	case "snow":
		return "fg"
	case "storm":
		return "red"
	}
	return "fg-muted"
}
