package pill

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"

	"github.com/datapointchris/weatherboard/internal/reading"
	"github.com/datapointchris/weatherboard/internal/theme"
)

// waybar shows no tooltip for markup that Pango cannot parse, so the card must be well formed even
// when a summary carries a character that markup reserves.
func TestRenderWritesWellFormedMarkup(t *testing.T) {
	r := reading.Reading{
		Fetched: 1_800_000_000, Units: "metric", WindUnit: "km/h", Credit: "Data & more",
		Current: reading.Current{Icon: "clear-day", Summary: "Hail <heavy>", Temperature: 21.4},
	}
	for i := range 24 {
		r.Hours = append(r.Hours, reading.Hour{Time: r.Fetched + int64(i)*3600, Temperature: float64(10 + i), Precip: float64(i%5) / 4})
	}
	for i := range 7 {
		r.Days = append(r.Days, reading.Day{Time: r.Fetched + int64(i)*86400, Icon: "rain", High: float64(20 + i), Low: float64(10 + i), Precip: 0.4, Sunrise: 1, Sunset: 2})
	}
	out := Render(r, true, theme.Theme{Colors: map[string]string{"fg": "#dcd7ba", "bg": "#1f1f28", "blue": "#7fb4ca"}}.WithDims())

	decoder := xml.NewDecoder(strings.NewReader("<markup>" + out.Tooltip + "</markup>"))
	for {
		if _, err := decoder.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("the tooltip is not well formed: %v\n%s", err, out.Tooltip)
		}
	}
	if out.Text != "\ue30d 21°" || strings.Join(out.Class, " ") != "clear stale" {
		t.Errorf("text %q, class %v", out.Text, out.Class)
	}
}
