package theme

import (
	"fmt"
	"maps"
	"math"
	"strconv"
)

// The colors that weatherboard mixes from a theme's fg and bg, for parts drawn dimmer than fg.
// DimText draws secondary text, and DimGraphic draws a chart's track, baseline and markers.
const (
	DimText    = "dim-text"
	DimGraphic = "dim-graphic"
)

// Dims is the contrast against bg, in WCAG's ratio, of each mixed color. A theme's own muted
// colors measure from under 2:1 to over 5:1 across common waybar themes, so neither takes one by
// name. WCAG asks 7:1 of text at its enhanced level, and 3:1 of a graphic that carries meaning.
var Dims = map[string]float64{
	DimText:    7,
	DimGraphic: 3,
}

// Fallback is the page's palette on a desktop with no waybar theme.
var Fallback = map[string]string{
	"bg":           "#1c1e24",
	"bg-dark":      "#15161b",
	"bg-highlight": "#272b34",
	"fg":           "#e2dfd4",
	"fg-muted":     "#7f828a",
	"border":       "#3b3f4b",
	"red":          "#e5807f",
	"orange":       "#eda06f",
	"yellow":       "#e6c98a",
	"green":        "#a2cf88",
	"cyan":         "#80c6bc",
	"blue":         "#89aeea",
	"magenta":      "#c79ee2",
}

// OrFallback is t with Fallback's color for each name that t lacks, and its mixed colors.
func (t Theme) OrFallback() Theme {
	colors := maps.Clone(Fallback)
	maps.Copy(colors, t.Colors)
	return Theme{Colors: colors, Font: t.Font}.WithDims()
}

// WithDims is t with each of Dims mixed from its fg and bg, where it has both.
func (t Theme) WithDims() Theme {
	fg, okFg := parse(t.Colors["fg"])
	bg, okBg := parse(t.Colors["bg"])
	if !okFg || !okBg {
		return t
	}
	colors := maps.Clone(t.Colors)
	for name, target := range Dims {
		colors[name] = dim(fg, bg, target).String()
	}
	return Theme{Colors: colors, Font: t.Font}
}

type rgb [3]uint8

func parse(hex string) (rgb, bool) {
	if len(hex) != 7 || hex[0] != '#' {
		return rgb{}, false
	}
	n, err := strconv.ParseUint(hex[1:], 16, 32)
	if err != nil {
		return rgb{}, false
	}
	return rgb{uint8(n >> 16), uint8(n >> 8), uint8(n)}, true
}

func (c rgb) String() string {
	return fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
}

// luminance is WCAG's relative luminance of c.
func (c rgb) luminance() float64 {
	var linear [3]float64
	for i, channel := range c {
		v := float64(channel) / 255
		if v <= 0.04045 {
			linear[i] = v / 12.92
		} else {
			linear[i] = math.Pow((v+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*linear[0] + 0.7152*linear[1] + 0.0722*linear[2]
}

// contrast is WCAG's contrast ratio between two colors, from 1 to 21.
func contrast(a, b rgb) float64 {
	la, lb := a.luminance(), b.luminance()
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// dim is the least share of fg, mixed into bg, that stands at target against bg. A fg that falls
// short of target itself is returned whole, because readable outranks dim.
func dim(fg, bg rgb, target float64) rgb {
	for share := range 256 {
		var mixed rgb
		for i := range mixed {
			mixed[i] = uint8(math.Round(float64(bg[i]) + (float64(fg[i])-float64(bg[i]))*float64(share)/255))
		}
		if contrast(mixed, bg) >= target {
			return mixed
		}
	}
	return fg
}
