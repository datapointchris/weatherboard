// Package page builds the forecast page, with the reading inlined, and serves it to the native
// window that draws it.
package page

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os/exec"
	"time"

	"github.com/datapointchris/weatherboard/internal/display"
	"github.com/datapointchris/weatherboard/internal/icon"
	"github.com/datapointchris/weatherboard/internal/reading"
	"github.com/datapointchris/weatherboard/internal/theme"
)

// dist holds forecast.html, the page that the web build writes, and placeholder.html for a build
// made without it.
//
//go:embed dist
var dist embed.FS

// Marker is the comment in the page that HTML replaces with the data tag. A formatter rewraps a
// tag's attributes and leaves a comment alone, so the marker survives formatting.
const Marker = `<!-- weatherboard-data -->`

// Data holds the reading, the theme and the tables for the page, inlined as JSON.
type Data struct {
	Reading                reading.Reading       `json:"reading"`
	Stale                  bool                  `json:"stale"`
	Theme                  theme.Theme           `json:"theme"`
	Icons                  map[string]icon.Entry `json:"icons"`
	Bands                  []theme.Band          `json:"bands"`
	Hottest                string                `json:"hottest"`
	ConditionColors        map[string]string     `json:"condition_colors"`
	UnlistedConditionColor string                `json:"unlisted_condition_color"`
	ShownChance            float64               `json:"shown_chance"`
}

// NewData gathers the page's data for a reading. Its bands are in the reading's units, and its
// theme falls back to theme.Fallback for each color that waybar's lacks.
func NewData(r reading.Reading, stale bool, t theme.Theme) Data {
	return Data{
		Reading: r, Stale: stale, Theme: t.OrFallback(), Icons: icon.Table, Bands: theme.Bands(r.Units), Hottest: theme.Hottest,
		ConditionColors: theme.ConditionColors, UnlistedConditionColor: theme.UnlistedConditionColor,
		ShownChance: display.ShownChance,
	}
}

// HTML is the page with d inlined. Go's JSON encoder escapes <, > and &, so no value in d can close
// the script tag that holds it.
func HTML(d Data) ([]byte, error) {
	page, err := fs.ReadFile(dist, "dist/forecast.html")
	if errors.Is(err, fs.ErrNotExist) {
		page, err = fs.ReadFile(dist, "dist/placeholder.html")
	}
	if err != nil {
		return nil, err
	}
	if !bytes.Contains(page, []byte(Marker)) {
		return nil, errors.New("the embedded page has no data marker, so it cannot show a reading")
	}
	data, err := json.Marshal(d)
	if err != nil {
		return nil, err
	}
	tag := append([]byte(`<script id="weatherboard-data" type="application/json">`), data...)
	tag = append(tag, "</script>"...)
	return bytes.Replace(page, []byte(Marker), tag, 1), nil
}

// Serve serves page on 127.0.0.1 at a random path, runs the window that window builds for its
// address, and stops serving once that window exits. A page served over http can close its own
// window on Esc, which a file:// page cannot.
func Serve(ctx context.Context, page []byte, window func(url string) *exec.Cmd) error {
	secret := make([]byte, 16)
	if _, err := rand.Read(secret); err != nil {
		return err
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", "127.0.0.1:0")
	if err != nil {
		return fmt.Errorf("listen for the window: %w", err)
	}
	host := listener.Addr().String()
	path := "/" + hex.EncodeToString(secret) + "/"
	mux := http.NewServeMux()
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host || r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(page)
	})
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() { _ = server.Serve(listener) }()
	defer func() { _ = server.Close() }()
	return window("http://" + host + path).Run()
}
