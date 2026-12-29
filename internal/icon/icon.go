// Package icon maps a reading's icon name to the Nerd Font glyph that draws it and the condition
// that colors it. The pill and the page both read this one table.
package icon

import (
	"maps"
	"slices"
)

// Entry is how one icon name draws.
type Entry struct {
	Glyph     string `json:"glyph"`
	Condition string `json:"condition"`
}

// The icon names a reading uses, each with its entry in Table.
const (
	ClearDay          = "clear-day"
	ClearNight        = "clear-night"
	PartlyCloudyDay   = "partly-cloudy-day"
	PartlyCloudyNight = "partly-cloudy-night"
	Cloudy            = "cloudy"
	Fog               = "fog"
	Rain              = "rain"
	Sleet             = "sleet"
	Snow              = "snow"
	Thunderstorm      = "thunderstorm"
	// None is the icon of an undocumented weather code.
	None = "none"
)

// Table holds every icon name a reading uses. Its conditions are the pill's CSS classes.
var Table = map[string]Entry{
	ClearDay:          {"\ue30d", "clear"},
	ClearNight:        {"\ue32b", "clear"},
	PartlyCloudyDay:   {"\ue302", "cloud"},
	PartlyCloudyNight: {"\ue37e", "cloud"},
	Cloudy:            {"\ue312", "cloud"},
	Fog:               {"\ue313", "cloud"},
	Rain:              {"\ue318", "rain"},
	Sleet:             {"\ue3ad", "snow"},
	Snow:              {"\ue31a", "snow"},
	Thunderstorm:      {"\ue31d", "storm"},
	None:              {"\ue374", "cloud"},
}

// Conditions returns Table's distinct conditions, sorted.
func Conditions() []string {
	seen := map[string]bool{}
	for _, entry := range Table {
		seen[entry.Condition] = true
	}
	return slices.Sorted(maps.Keys(seen))
}

// Of returns the entry for name, or None's where the name is unknown.
func Of(name string) Entry {
	if entry, ok := Table[name]; ok {
		return entry
	}
	return Table[None]
}
