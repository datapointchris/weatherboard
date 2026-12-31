package openmeteo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/datapointchris/weatherboard/internal/config"
)

// A recorded answer from Open-Meteo for Berlin in metric maps to a whole reading.
func TestReadMapsARecordedAnswer(t *testing.T) {
	answer, err := os.ReadFile("testdata/forecast-berlin-metric.json")
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("temperature_unit") != "" {
			t.Errorf("metric asked for a temperature unit: %s", r.URL.RawQuery)
		}
		_, _ = w.Write(answer)
	}))
	defer server.Close()

	cfg := config.Config{Latitude: 52.52, Longitude: 13.41, Units: config.Metric}
	now := time.Unix(1_800_000_000, 0)
	r, err := Read(context.Background(), server.Client(), server.URL, cfg, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Hours) != Hours || len(r.Days) != Days {
		t.Fatalf("got %d hours and %d days, want %d and %d", len(r.Hours), len(r.Days), Hours, Days)
	}
	if r.TemperatureUnit != "°C" || r.Timezone != "Europe/Berlin" || r.Offset != 3600 || r.Fetched != now.Unix() {
		t.Errorf("unit %q, zone %q, offset %d, fetched %d", r.TemperatureUnit, r.Timezone, r.Offset, r.Fetched)
	}
	// The recording's current code is 3, overcast, which has one icon by day and by night.
	if r.Current.Summary != "Overcast" || r.Current.Icon != "cloudy" {
		t.Errorf("current is %q with icon %q", r.Current.Summary, r.Current.Icon)
	}
	for _, d := range r.Days {
		if d.Precip < 0 || d.Precip > 1 || d.Low > d.High || d.Sunrise >= d.Sunset {
			t.Errorf("day %d reads precip %v, low %v, high %v, sunrise %d, sunset %d", d.Time, d.Precip, d.Low, d.High, d.Sunrise, d.Sunset)
		}
	}
}

func TestReadNamesOpenMeteosReason(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":true,"reason":"Latitude must be in range of -90 to 90°."}`))
	}))
	defer server.Close()

	_, err := Read(context.Background(), server.Client(), server.URL, config.Config{Units: config.Metric}, time.Now())
	if err == nil || err.Error() != "Open-Meteo answered 400 Bad Request: Latitude must be in range of -90 to 90°." {
		t.Fatalf("got %v", err)
	}
}

// A server that answers 503 on every attempt is asked RequestAttempts times, and the failure is
// marked as no answer, so the command exits 4.
func TestReadRetriesAnUnansweredRequestThenReportsNoAnswer(t *testing.T) {
	pause := pauseBeforeRetry
	pauseBeforeRetry = func(int, *http.Response) time.Duration { return 0 }
	t.Cleanup(func() { pauseBeforeRetry = pause })
	var asked atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	client := &http.Client{Timeout: 5 * time.Second, Transport: retryingTransport{next: server.Client().Transport}}
	_, err := Read(context.Background(), client, server.URL, config.Config{Units: config.Metric}, time.Now())
	if !errors.Is(err, ErrNoAnswer) || asked.Load() != RequestAttempts {
		t.Fatalf("asked %d times, got %v", asked.Load(), err)
	}
}

func TestIconOfGivesClearSkiesADaypart(t *testing.T) {
	for _, tc := range []struct {
		code, isDay int
		want        string
	}{
		{0, 1, "clear-day"},
		{0, 0, "clear-night"},
		{2, 0, "partly-cloudy-night"},
		{95, 0, "thunderstorm"},
		{42, 1, "none"},
	} {
		if got := iconOf(tc.code, tc.isDay); got != tc.want {
			t.Errorf("iconOf(%d, %d) = %q, want %q", tc.code, tc.isDay, got, tc.want)
		}
	}
}
