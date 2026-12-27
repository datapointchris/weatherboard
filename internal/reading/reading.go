// Package reading holds one forecast for one place, and keeps the last one in a cache so a failed
// request still has something to show.
package reading

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/datapointchris/weatherboard/internal/config"
)

// Reading is one forecast, in the units its config asked for. Times are Unix seconds, and Offset
// is the place's offset from UTC in seconds, so a time plus Offset formats as the place's clock.
type Reading struct {
	Fetched         int64        `json:"fetched"`
	Latitude        float64      `json:"latitude"`
	Longitude       float64      `json:"longitude"`
	Units           config.Units `json:"units"`
	TemperatureUnit string       `json:"temperature_unit"`
	WindUnit        string       `json:"wind_unit"`
	PrecipUnit      string       `json:"precip_unit"`
	Timezone        string       `json:"timezone"`
	Offset          int64        `json:"offset"`
	Credit          string       `json:"credit"`
	CreditURL       string       `json:"credit_url"`
	Current         Current      `json:"current"`
	Hours           []Hour       `json:"hours"`
	Days            []Day        `json:"days"`
}

// Current is the conditions now.
type Current struct {
	Time          int64   `json:"time"`
	Icon          string  `json:"icon"`
	Summary       string  `json:"summary"`
	Temperature   float64 `json:"temperature"`
	FeelsLike     float64 `json:"feels_like"`
	Humidity      float64 `json:"humidity"`
	Wind          float64 `json:"wind"`
	Gusts         float64 `json:"gusts"`
	WindDirection float64 `json:"wind_direction"`
}

// Hour is one hour of the forecast. Precip is the chance of any precipitation, from 0 to 1.
type Hour struct {
	Time        int64   `json:"time"`
	Icon        string  `json:"icon"`
	Summary     string  `json:"summary"`
	Temperature float64 `json:"temperature"`
	FeelsLike   float64 `json:"feels_like"`
	Precip      float64 `json:"precip"`
	Wind        float64 `json:"wind"`
}

// Day is one day of the forecast, its Time the place's midnight. Precip is the day's highest
// hourly chance, from 0 to 1, and PrecipAmount the day's total in PrecipUnit.
type Day struct {
	Time         int64   `json:"time"`
	Icon         string  `json:"icon"`
	Summary      string  `json:"summary"`
	High         float64 `json:"high"`
	Low          float64 `json:"low"`
	Precip       float64 `json:"precip"`
	PrecipAmount float64 `json:"precip_amount"`
	Wind         float64 `json:"wind"`
	UVIndex      float64 `json:"uv_index"`
	Sunrise      int64   `json:"sunrise"`
	Sunset       int64   `json:"sunset"`
}

// For reports whether r is a forecast of the place and units cfg names.
func (r Reading) For(cfg config.Config) bool {
	return r.Latitude == cfg.Latitude && r.Longitude == cfg.Longitude && r.Units == cfg.Units
}

// Store keeps the last reading in one file. A reading younger than Reuse is shown without a
// request. When a request fails, a reading younger than Keep is shown as stale.
type Store struct {
	Path  string
	Reuse time.Duration
	Keep  time.Duration
	Now   func() time.Time
	// Warn receives a failure that still leaves a reading to show: a request that failed while a
	// stale reading stands in, or a reading that could not be kept.
	Warn io.Writer
}

// DefaultReuse and DefaultKeep are DefaultStore's Reuse and Keep, and the help prints them.
const (
	DefaultReuse = 10 * time.Minute
	DefaultKeep  = 3 * time.Hour
)

// DefaultStore keeps the reading under $XDG_CACHE_HOME/weatherboard.
func DefaultStore() Store {
	return Store{
		Path:  filepath.Join(config.CacheHome(), "weatherboard", "reading.json"),
		Reuse: DefaultReuse,
		Keep:  DefaultKeep,
		Now:   time.Now,
		Warn:  os.Stderr,
	}
}

// Get returns a reading for cfg and whether it is stale, asking fetch only when the kept reading
// is older than Reuse or is for another place.
func (s Store) Get(ctx context.Context, cfg config.Config, fetch func(context.Context) (Reading, error)) (Reading, bool, error) {
	kept, keptErr := s.read()
	usable := keptErr == nil && kept.For(cfg)
	age := s.Now().Sub(time.Unix(kept.Fetched, 0))
	if usable && age < s.Reuse {
		return kept, false, nil
	}
	fresh, err := fetch(ctx)
	if err == nil {
		if writeErr := s.write(fresh); writeErr != nil {
			_, _ = fmt.Fprintf(s.Warn, "weatherboard: the reading was not kept in %s, so the next run asks again: %v\n", s.Path, writeErr)
		}
		return fresh, false, nil
	}
	if usable && age < s.Keep {
		_, _ = fmt.Fprintf(s.Warn, "weatherboard: showing the last reading as stale, because the request failed: %v\n", err)
		return kept, true, nil
	}
	return Reading{}, false, err
}

func (s Store) read() (Reading, error) {
	data, err := os.ReadFile(s.Path)
	if err != nil {
		return Reading{}, err
	}
	var r Reading
	if err := json.Unmarshal(data, &r); err != nil {
		return Reading{}, err
	}
	return r, nil
}

func (s Store) write(r Reading) error {
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	return WriteFileAtomic(s.Path, data)
}

// WriteFileAtomic writes data beside path and renames it into place, so a reader never meets a
// partial file.
func WriteFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
