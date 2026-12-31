// Package theme reads waybar's current theme, so the pill's tooltip and the forecast page share its
// colors and font. It also holds the temperature bands and condition colors that color both.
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

// Load reads waybar's themes/current.css and fonts/current.css under configHome, and mixes the
// theme's dim colors.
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
	return t.WithDims()
}

// Band names the color of temperatures below Under.
type Band struct {
	Under float64 `json:"under"`
	Color string  `json:"color"`
}

// fahrenheitBands are the temperature colors from coldest up, in °F. Hottest colors everything
// above the last band.
var fahrenheitBands = []Band{
	{32, "blue"},
	{50, "cyan"},
	{65, "green"},
	{80, "yellow"},
	{90, "orange"},
}

// Hottest is the color of temperatures above every band.
const Hottest = "red"

// Bands are the temperature colors from coldest up, with each Under in units. The page receives
// them in the reading's units, so it compares a temperature as it stands.
func Bands(units config.Units) []Band {
	bands := make([]Band, len(fahrenheitBands))
	for i, band := range fahrenheitBands {
		bands[i] = band
		if units != config.Imperial {
			bands[i].Under = (band.Under - 32) * 5 / 9
		}
	}
	return bands
}

// TemperatureColor names the band's color for a temperature in units.
func TemperatureColor(temperature float64, units config.Units) string {
	for _, band := range Bands(units) {
		if temperature < band.Under {
			return band.Color
		}
	}
	return Hottest
}

// ConditionColors names the glyph color of each icon.Table condition that has one of its own.
var ConditionColors = map[string]string{
	"clear": "yellow",
	"rain":  "blue",
	"snow":  "fg",
	"storm": "red",
}

// UnlistedConditionColor colors the glyph of a condition that ConditionColors does not name, such
// as cloud.
const UnlistedConditionColor = DimText

// ConditionColor names the color of a condition's glyph.
func ConditionColor(condition string) string {
	if color, ok := ConditionColors[condition]; ok {
		return color
	}
	return UnlistedConditionColor
}
