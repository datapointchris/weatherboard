// Package config reads the place weatherboard forecasts and the units it shows, from a TOML file
// under $XDG_CONFIG_HOME/weatherboard.
package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Units is metric (°C, km/h, mm) or imperial (°F, mph, inches).
type Units string

const (
	Metric   Units = "metric"
	Imperial Units = "imperial"
)

// Config is the place to forecast and the units to show it in.
type Config struct {
	Latitude  float64
	Longitude float64
	Units     Units
	// UnitsSet says whether the file named the units, rather than the metric default.
	UnitsSet bool
}

// ErrNoPlace means no file names both a latitude and a longitude.
var ErrNoPlace = errors.New("no place to forecast: `weatherboard config show` names the file and the keys it takes")

type file struct {
	Latitude  *float64 `toml:"latitude"`
	Longitude *float64 `toml:"longitude"`
	Units     string   `toml:"units"`
}

// ConfigHome is $XDG_CONFIG_HOME, or ~/.config where it is unset.
func ConfigHome() string {
	return xdgHome("XDG_CONFIG_HOME", ".config")
}

// CacheHome is $XDG_CACHE_HOME, or ~/.cache where it is unset.
func CacheHome() string {
	return xdgHome("XDG_CACHE_HOME", ".cache")
}

func xdgHome(variable, fallback string) string {
	if dir := os.Getenv(variable); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return fallback
	}
	return filepath.Join(home, fallback)
}

// Path is the config file's path, whether or not it exists.
func Path() string {
	return filepath.Join(ConfigHome(), "weatherboard", "config.toml")
}

// Load reads the file at path. A missing file, or one without both coordinates, is ErrNoPlace.
func Load(path string) (Config, error) {
	var raw file
	if _, err := toml.DecodeFile(path, &raw); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Config{}, ErrNoPlace
		}
		return Config{}, fmt.Errorf("read %s: %w", path, err)
	}
	if raw.Latitude == nil || raw.Longitude == nil {
		return Config{}, ErrNoPlace
	}
	if *raw.Latitude < -90 || *raw.Latitude > 90 {
		return Config{}, fmt.Errorf("%s: latitude %v is outside -90 to 90", path, *raw.Latitude)
	}
	if *raw.Longitude < -180 || *raw.Longitude > 180 {
		return Config{}, fmt.Errorf("%s: longitude %v is outside -180 to 180", path, *raw.Longitude)
	}
	cfg := Config{Latitude: *raw.Latitude, Longitude: *raw.Longitude, Units: Metric}
	switch Units(raw.Units) {
	case "":
	case Metric, Imperial:
		cfg.Units, cfg.UnitsSet = Units(raw.Units), true
	default:
		return Config{}, fmt.Errorf("%s: units is %q, and takes metric or imperial", path, raw.Units)
	}
	return cfg, nil
}
