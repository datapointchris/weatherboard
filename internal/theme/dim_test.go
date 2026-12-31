package theme

import "testing"

// Rose Pine's own muted color stands at 3.4:1 on its bg, under what text needs, so each dim color
// is mixed to its ratio and still reads dimmer than fg.
func TestEachDimColorReadsAtItsContrastAndDimmerThanFg(t *testing.T) {
	themes := map[string]Theme{
		"rose-pine": Theme{Colors: map[string]string{"bg": "#191724", "fg": "#e0def4", "fg-muted": "#6e6a86"}}.WithDims(),
		"light":     Theme{Colors: map[string]string{"bg": "#fdf6e3", "fg": "#073642"}}.WithDims(),
		"fallback":  Theme{}.OrFallback(),
	}
	for name, theme := range themes {
		bg, _ := parse(theme.Colors["bg"])
		fg, _ := parse(theme.Colors["fg"])
		for dimName, target := range Dims {
			color, ok := parse(theme.Colors[dimName])
			if !ok {
				t.Fatalf("%s: no %s in %v", name, dimName, theme.Colors)
			}
			if got := contrast(color, bg); got < target || got >= contrast(fg, bg) {
				t.Errorf("%s: %s is %s at %.2f:1, want at least %.1f:1 and under fg's %.2f:1",
					name, dimName, theme.Colors[dimName], got, target, contrast(fg, bg))
			}
		}
	}
}
