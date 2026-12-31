// Package openmeteo reads a forecast from Open-Meteo, which needs no key, and maps it to a reading.
// It is the only code that knows Open-Meteo's request and response.
package openmeteo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"syscall"
	"time"

	"github.com/datapointchris/weatherboard/internal/config"
	"github.com/datapointchris/weatherboard/internal/icon"
	"github.com/datapointchris/weatherboard/internal/reading"
)

// Endpoint is Open-Meteo's forecast API.
const Endpoint = "https://api.open-meteo.com/v1/forecast"

// Credit is the attribution that Open-Meteo's CC BY 4.0 license asks a display to carry.
const Credit = "Weather data by Open-Meteo.com"

// CreditURL is the page that a display's credit links to.
const CreditURL = "https://open-meteo.com/"

// Hours and Days are how far ahead a reading reaches.
const (
	Hours = 48
	Days  = 7
)

// URL is the request for cfg's place and units at endpoint.
func URL(endpoint string, cfg config.Config) string {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(cfg.Latitude, 'f', -1, 64))
	q.Set("longitude", strconv.FormatFloat(cfg.Longitude, 'f', -1, 64))
	q.Set("current", "temperature_2m,apparent_temperature,relative_humidity_2m,weather_code,wind_speed_10m,wind_gusts_10m,wind_direction_10m,is_day")
	q.Set("hourly", "temperature_2m,apparent_temperature,precipitation_probability,weather_code,wind_speed_10m,is_day")
	q.Set("daily", "weather_code,temperature_2m_max,temperature_2m_min,precipitation_probability_max,precipitation_sum,wind_speed_10m_max,uv_index_max,sunrise,sunset")
	q.Set("forecast_hours", strconv.Itoa(Hours))
	q.Set("forecast_days", strconv.Itoa(Days))
	q.Set("timezone", "auto")
	q.Set("timeformat", "unixtime")
	if cfg.Units == config.Imperial {
		q.Set("temperature_unit", "fahrenheit")
		q.Set("wind_speed_unit", "mph")
		q.Set("precipitation_unit", "inch")
	}
	return endpoint + "?" + q.Encode()
}

// Read asks endpoint for cfg's forecast and maps the answer to a reading fetched at now.
func Read(ctx context.Context, client *http.Client, endpoint string, cfg config.Config, now time.Time) (reading.Reading, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, URL(endpoint, cfg), nil)
	if err != nil {
		return reading.Reading{}, err
	}
	// The endpoint is built in, so the error names no flag or file that chose it.
	server := fmt.Sprintf("Open-Meteo at %s (built in)", request.URL.Host)
	answer, err := client.Do(request)
	if err != nil {
		cause := causeOf(err, client.Timeout)
		if attempts := attemptsOf(err); attempts > 1 {
			cause = fmt.Errorf("%w, %d attempts", cause, attempts)
		}
		if unreachable(err) {
			return reading.Reading{}, fmt.Errorf("%w from %s: %w; `weatherboard show` tries again", ErrNoAnswer, server, cause)
		}
		return reading.Reading{}, fmt.Errorf("ask %s: %w", server, cause)
	}
	defer func() { _ = answer.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(answer.Body, largestAnswer))
	if err != nil {
		return reading.Reading{}, fmt.Errorf("read Open-Meteo's answer: %w", causeOf(err, client.Timeout))
	}
	if answer.StatusCode != http.StatusOK {
		var refusal struct {
			Reason string `json:"reason"`
		}
		_ = json.Unmarshal(body, &refusal)
		if noAnswerStatus(answer.StatusCode) {
			return reading.Reading{}, fmt.Errorf("%w from %s: it answered %s; `weatherboard show` tries again",
				ErrNoAnswer, server, answer.Status)
		}
		return reading.Reading{}, fmt.Errorf("Open-Meteo answered %s: %s", answer.Status, refusal.Reason)
	}
	var parsed response
	if err := json.Unmarshal(body, &parsed); err != nil {
		return reading.Reading{}, fmt.Errorf("Open-Meteo's answer is not the forecast shape: %w", err)
	}
	return parsed.toReading(cfg, now)
}

// causeOf is why a request failed, in words. The error that http returns prints the whole query URL,
// and the ones inside it name system calls and addresses, so the cause is taken from beneath them.
func causeOf(err error, timeout time.Duration) error {
	var lookup *net.DNSError
	var system syscall.Errno
	var transport *url.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return fmt.Errorf("timed out after %s", timeout)
	case errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		return errors.New("the connection closed early")
	case errors.As(err, &lookup):
		return errors.New(lookup.Err)
	case errors.As(err, &system):
		return system
	case errors.As(err, &transport):
		return transport.Err
	}
	return err
}

type response struct {
	Timezone         string `json:"timezone"`
	UTCOffsetSeconds int64  `json:"utc_offset_seconds"`
	Current          *struct {
		Time          int64   `json:"time"`
		Temperature   float64 `json:"temperature_2m"`
		FeelsLike     float64 `json:"apparent_temperature"`
		Humidity      float64 `json:"relative_humidity_2m"`
		Code          int     `json:"weather_code"`
		Wind          float64 `json:"wind_speed_10m"`
		Gusts         float64 `json:"wind_gusts_10m"`
		WindDirection float64 `json:"wind_direction_10m"`
		IsDay         int     `json:"is_day"`
	} `json:"current"`
	Hourly struct {
		Time        []int64    `json:"time"`
		Temperature []float64  `json:"temperature_2m"`
		FeelsLike   []float64  `json:"apparent_temperature"`
		Precip      []*float64 `json:"precipitation_probability"`
		Code        []int      `json:"weather_code"`
		Wind        []float64  `json:"wind_speed_10m"`
		IsDay       []int      `json:"is_day"`
	} `json:"hourly"`
	Daily struct {
		Time         []int64    `json:"time"`
		Code         []int      `json:"weather_code"`
		High         []float64  `json:"temperature_2m_max"`
		Low          []float64  `json:"temperature_2m_min"`
		Precip       []*float64 `json:"precipitation_probability_max"`
		PrecipAmount []float64  `json:"precipitation_sum"`
		Wind         []float64  `json:"wind_speed_10m_max"`
		UVIndex      []float64  `json:"uv_index_max"`
		Sunrise      []int64    `json:"sunrise"`
		Sunset       []int64    `json:"sunset"`
	} `json:"daily"`
}

func (p response) toReading(cfg config.Config, now time.Time) (reading.Reading, error) {
	if p.Current == nil || len(p.Hourly.Time) == 0 || len(p.Daily.Time) == 0 {
		return reading.Reading{}, fmt.Errorf("Open-Meteo's answer has no current, hourly or daily block")
	}
	r := reading.Reading{
		Fetched:         now.Unix(),
		Latitude:        cfg.Latitude,
		Longitude:       cfg.Longitude,
		Units:           cfg.Units,
		TemperatureUnit: "°C",
		WindUnit:        "km/h",
		PrecipUnit:      "mm",
		Timezone:        p.Timezone,
		Offset:          p.UTCOffsetSeconds,
		Credit:          Credit,
		CreditURL:       CreditURL,
		Current: reading.Current{
			Time:          p.Current.Time,
			Icon:          iconOf(p.Current.Code, p.Current.IsDay),
			Summary:       summaryOf(p.Current.Code),
			Temperature:   p.Current.Temperature,
			FeelsLike:     p.Current.FeelsLike,
			Humidity:      p.Current.Humidity,
			Wind:          p.Current.Wind,
			Gusts:         p.Current.Gusts,
			WindDirection: p.Current.WindDirection,
		},
	}
	if cfg.Units == config.Imperial {
		r.TemperatureUnit, r.WindUnit, r.PrecipUnit = "°F", "mph", "in"
	}
	h := p.Hourly
	for i, t := range h.Time {
		code := at(h.Code, i)
		r.Hours = append(r.Hours, reading.Hour{
			Time:        t,
			Icon:        iconOf(code, at(h.IsDay, i)),
			Summary:     summaryOf(code),
			Temperature: at(h.Temperature, i),
			FeelsLike:   at(h.FeelsLike, i),
			Precip:      chance(at(h.Precip, i)),
			Wind:        at(h.Wind, i),
		})
	}
	d := p.Daily
	for i, t := range d.Time {
		code := at(d.Code, i)
		r.Days = append(r.Days, reading.Day{
			Time:         t,
			Icon:         iconOf(code, 1),
			Summary:      summaryOf(code),
			High:         at(d.High, i),
			Low:          at(d.Low, i),
			Precip:       chance(at(d.Precip, i)),
			PrecipAmount: at(d.PrecipAmount, i),
			Wind:         at(d.Wind, i),
			UVIndex:      at(d.UVIndex, i),
			Sunrise:      at(d.Sunrise, i),
			Sunset:       at(d.Sunset, i),
		})
	}
	return r, nil
}

// at is the slice's value at i, or its zero value where Open-Meteo sent a shorter series.
func at[T any](values []T, i int) T {
	var zero T
	if i < len(values) {
		return values[i]
	}
	return zero
}

// chance turns Open-Meteo's percentage into a fraction, reading a missing value as no chance.
func chance(percent *float64) float64 {
	if percent == nil {
		return 0
	}
	return *percent / 100
}

type code struct {
	summary string
	icon    string
}

// codes is every WMO weather code that Open-Meteo documents, each with its icon by day.
var codes = map[int]code{
	0:  {"Clear sky", icon.ClearDay},
	1:  {"Mainly clear", icon.ClearDay},
	2:  {"Partly cloudy", icon.PartlyCloudyDay},
	3:  {"Overcast", icon.Cloudy},
	45: {"Fog", icon.Fog},
	48: {"Freezing fog", icon.Fog},
	51: {"Light drizzle", icon.Rain},
	53: {"Moderate drizzle", icon.Rain},
	55: {"Dense drizzle", icon.Rain},
	56: {"Light freezing drizzle", icon.Sleet},
	57: {"Dense freezing drizzle", icon.Sleet},
	61: {"Slight rain", icon.Rain},
	63: {"Moderate rain", icon.Rain},
	65: {"Heavy rain", icon.Rain},
	66: {"Light freezing rain", icon.Sleet},
	67: {"Heavy freezing rain", icon.Sleet},
	71: {"Slight snowfall", icon.Snow},
	73: {"Moderate snowfall", icon.Snow},
	75: {"Heavy snowfall", icon.Snow},
	77: {"Snow grains", icon.Snow},
	80: {"Slight rain showers", icon.Rain},
	81: {"Moderate rain showers", icon.Rain},
	82: {"Violent rain showers", icon.Rain},
	85: {"Slight snow showers", icon.Snow},
	86: {"Heavy snow showers", icon.Snow},
	95: {"Thunderstorm", icon.Thunderstorm},
	96: {"Thunderstorm with slight hail", icon.Thunderstorm},
	97: {"Heavy thunderstorm", icon.Thunderstorm},
	99: {"Thunderstorm with heavy hail", icon.Thunderstorm},
}

// nightIcons is the night icon of each day icon that has one. Every other icon draws both.
var nightIcons = map[string]string{
	icon.ClearDay:        icon.ClearNight,
	icon.PartlyCloudyDay: icon.PartlyCloudyNight,
}

func summaryOf(weatherCode int) string {
	if c, ok := codes[weatherCode]; ok {
		return c.summary
	}
	return "Unknown"
}

// iconOf is the code's icon by day or by night, from isDay.
func iconOf(weatherCode, isDay int) string {
	c, ok := codes[weatherCode]
	if !ok {
		return icon.None
	}
	if night, ok := nightIcons[c.icon]; ok && isDay != 1 {
		return night
	}
	return c.icon
}
