// Package display holds what every display of a reading prints the same way: a temperature in
// whole degrees, a chance as a whole percent, and the chance below which a day's precipitation is
// left out. The pill and show call it, and page.Data sends ShownChance to the page.
package display

import (
	"fmt"
	"math"
)

// ShownChance is the chance of precipitation at or above which a day's row shows it.
const ShownChance = 0.1

// Degrees prints a temperature rounded to whole degrees, half away from zero.
func Degrees(t float64) string {
	return fmt.Sprintf("%d°", int(math.Round(t)))
}

// Percent prints a chance from 0 to 1 as a whole percent.
func Percent(chance float64) string {
	return fmt.Sprintf("%d%%", int(math.Round(chance*100)))
}
