// Package pill draws a reading as waybar's custom-module JSON: the glyph and temperature for the
// bar, and a forecast card in Pango markup for the tooltip.
package pill

import (
	"fmt"
	"html"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/datapointchris/weatherboard/internal/display"
	"github.com/datapointchris/weatherboard/internal/icon"
	"github.com/datapointchris/weatherboard/internal/reading"
	"github.com/datapointchris/weatherboard/internal/theme"
)

// Output is one waybar custom-module update.
type Output struct {
	Text    string   `json:"text"`
	Tooltip string   `json:"tooltip"`
	Class   []string `json:"class"`
}

// Pango measures every percentage size against the label's font rather than the enclosing span,
// so the headline and footer sizes already include cardSize.
const (
	cardSize     = "150%"
	headlineSize = "260%"
	footerSize   = "125%"
)

// SparkHours and CardDays are how far ahead the card reaches: hours drawn as sparklines, and
// days drawn as range bars.
const (
	SparkHours = 24
	CardDays   = 5
)

// StaleClass is the CSS class that Render adds beside the condition for a stale reading.
const StaleClass = "stale"

const (
	rangeCells = 16
	axisEvery  = 6
	wetChance  = 0.05
)

var blocks = []string{"▁", "▂", "▃", "▄", "▅", "▆", "▇", "█"}

type card struct {
	r     reading.Reading
	theme theme.Theme
	zone  *time.Location
}

// Render draws r for waybar. A stale reading carries the stale class and says when it was read.
func Render(r reading.Reading, stale bool, t theme.Theme) Output {
	c := card{r: r, theme: t, zone: time.FixedZone(r.Timezone, int(r.Offset))}
	now := icon.Of(r.Current.Icon)
	class := []string{now.Condition}
	if stale {
		class = append(class, StaleClass)
	}
	return Output{
		Text:    now.Glyph + " " + display.Degrees(r.Current.Temperature),
		Tooltip: c.tooltip(stale),
		Class:   class,
	}
}

func (c card) tooltip(stale bool) string {
	r := c.r
	lines := []string{
		fmt.Sprintf(`<span size=%q>%s  <b>%s</b></span>`, headlineSize, c.glyph(r.Current.Icon), display.Degrees(r.Current.Temperature)),
		fmt.Sprintf("<b>%s</b> · feels %s · wind %d %s", html.EscapeString(r.Current.Summary),
			display.Degrees(r.Current.FeelsLike), int(math.Round(r.Current.Wind)), html.EscapeString(r.WindUnit)),
	}
	if len(r.Days) > 0 && r.Days[0].Sunrise != 0 {
		lines = append(lines, c.paint(theme.DimText, fmt.Sprintf("Sunrise %s · sunset %s",
			c.at(r.Days[0].Sunrise, "3:04 PM"), c.at(r.Days[0].Sunset, "3:04 PM"))))
	}
	if hours := r.Hours[:min(SparkHours, len(r.Hours))]; len(hours) > 0 {
		lines = append(lines, "")
		lines = append(lines, c.sparkline(hours)...)
	}
	if days := r.Days[:min(CardDays, len(r.Days))]; len(days) > 0 {
		lines = append(lines, "")
		lines = append(lines, c.week(days)...)
	}
	lines = append(lines, "", fmt.Sprintf(`<span size=%q>%s%s</span>`, footerSize, c.updated(stale),
		c.paint(theme.DimText, " · "+html.EscapeString(r.Credit))))
	return fmt.Sprintf(`<span size=%q>%s</span>`, cardSize, strings.Join(lines, "\n"))
}

// sparkline draws the hours' temperatures two rows tall, then their chance of precipitation, then
// a time axis.
func (c card) sparkline(hours []reading.Hour) []string {
	cold, warm := hours[0].Temperature, hours[0].Temperature
	wettest := hours[0]
	for _, h := range hours {
		cold, warm = math.Min(cold, h.Temperature), math.Max(warm, h.Temperature)
		if h.Precip > wettest.Precip {
			wettest = h
		}
	}
	level := func(t float64) int {
		if warm == cold {
			return 8
		}
		return int(math.Round((t-cold)/(warm-cold)*15)) + 1
	}
	var top, bottom, precip, axis strings.Builder
	for i, h := range hours {
		color := theme.TemperatureColor(h.Temperature, c.r.Units)
		l := level(h.Temperature)
		upper, lower := " ", "█"
		if l > 8 {
			upper = blocks[l-9]
		}
		if l < 8 {
			lower = blocks[l-1]
		}
		top.WriteString(c.paint(color, upper))
		bottom.WriteString(c.paint(color, lower))
		if h.Precip <= 0 {
			precip.WriteString(c.paint(theme.DimGraphic, blocks[0]))
		} else {
			precip.WriteString(c.paint("blue", blocks[int(math.Round(h.Precip*7))]))
		}
		if i%axisEvery == 0 {
			axis.WriteString(pad(c.at(h.Time, "3pm"), axisEvery))
		}
	}
	wet := "dry"
	if wettest.Precip >= wetChance {
		wet = fmt.Sprintf("precip %s at %s", display.Percent(wettest.Precip), c.at(wettest.Time, "3 PM"))
	}
	return []string{
		top.String() + "  " + c.paint(theme.DimText, display.Degrees(warm)),
		bottom.String() + "  " + c.paint(theme.DimText, display.Degrees(cold)),
		precip.String() + "  " + c.paint(theme.DimText, wet),
		c.paint(theme.DimText, axis.String()),
	}
}

// week draws one row a day, each range bar placed on the span of the whole week.
func (c card) week(days []reading.Day) []string {
	floor, ceiling := days[0].Low, days[0].High
	for _, d := range days {
		floor, ceiling = math.Min(floor, d.Low), math.Max(ceiling, d.High)
	}
	rows := make([]string, 0, len(days))
	for i, d := range days {
		label := "Today"
		if i > 0 {
			label = c.at(d.Time, "Mon")
		}
		row := fmt.Sprintf("%s %s%s %s %s", c.glyph(d.Icon), pad(label, 6), lpad(display.Degrees(d.Low), 4),
			c.rangeBar(d.Low, d.High, floor, ceiling), pad(display.Degrees(d.High), 4))
		if d.Precip >= display.ShownChance {
			row += c.paint("blue", lpad(display.Percent(d.Precip), 4))
		}
		rows = append(rows, row)
	}
	return rows
}

// rangeBar paints the cells between low and high by temperature on a track from floor to ceiling.
// A range narrower than one cell still paints the cell under its middle.
func (c card) rangeBar(low, high, floor, ceiling float64) string {
	step := (ceiling - floor) / rangeCells
	middle := -1
	if step > 0 {
		middle = min(rangeCells-1, int(((low+high)/2-floor)/step))
	}
	var bar strings.Builder
	for i := range rangeCells {
		t := floor + (float64(i)+0.5)*step
		if (t >= low && t <= high) || i == middle && high-low < step {
			bar.WriteString(c.paint(theme.TemperatureColor(t, c.r.Units), "━"))
		} else {
			bar.WriteString(c.paint(theme.DimGraphic, "─"))
		}
	}
	return bar.String()
}

func (c card) updated(stale bool) string {
	at := c.at(c.r.Fetched, "3:04 PM")
	if stale {
		return c.paint("orange", "stale · Last reading "+at)
	}
	return c.paint(theme.DimText, "updated "+at)
}

func (c card) glyph(name string) string {
	entry := icon.Of(name)
	return c.paint(theme.ConditionColor(entry.Condition), entry.Glyph)
}

// paint colors text with the theme's named color, and leaves it plain where the theme lacks it.
func (c card) paint(name, text string) string {
	color, ok := c.theme.Colors[name]
	if !ok {
		return text
	}
	return fmt.Sprintf(`<span foreground=%q>%s</span>`, color, text)
}

// at formats a Unix time on the place's clock.
func (c card) at(unix int64, layout string) string {
	return time.Unix(unix, 0).In(c.zone).Format(layout)
}

func pad(s string, width int) string {
	return s + strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s)))
}

func lpad(s string, width int) string {
	return strings.Repeat(" ", max(0, width-utf8.RuneCountInString(s))) + s
}
