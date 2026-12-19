// Package icon maps a reading's icon name to the Nerd Font glyph that draws it and the condition
// that colors it. The pill and the page both read this one table.
package icon

// Entry is how one icon name draws.
type Entry struct {
	Glyph     string `json:"glyph"`
	Condition string `json:"condition"`
}

// None is the icon of an undocumented weather code.
const None = "none"

// Table holds every icon name a reading uses. Its conditions are the pill's CSS classes: clear,
// cloud, rain, snow and storm.
var Table = map[string]Entry{
	"clear-day":           {"\ue30d", "clear"},
	"clear-night":         {"\ue32b", "clear"},
	"partly-cloudy-day":   {"\ue302", "cloud"},
	"partly-cloudy-night": {"\ue37e", "cloud"},
	"cloudy":              {"\ue312", "cloud"},
	"fog":                 {"\ue313", "cloud"},
	"rain":                {"\ue318", "rain"},
	"sleet":               {"\ue3ad", "snow"},
	"snow":                {"\ue31a", "snow"},
	"thunderstorm":        {"\ue31d", "storm"},
	None:                  {"\ue374", "cloud"},
}

// Of returns the entry for name, or None's where the name is unknown.
func Of(name string) Entry {
	if entry, ok := Table[name]; ok {
		return entry
	}
	return Table[None]
}
