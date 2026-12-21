package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/datapointchris/weatherboard/internal/config"
	"github.com/datapointchris/weatherboard/internal/openmeteo"
	"github.com/datapointchris/weatherboard/internal/page"
	"github.com/datapointchris/weatherboard/internal/theme"
)

// The window's title and name are both weatherboard, so a window manager rule can match the
// title, and a second open focuses the window already showing.
const (
	windowName   = "weatherboard"
	windowWidth  = 1120
	windowHeight = 960
)

func openCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "open",
		Short: "Show the forecast as a page in a native window",
		Long: fmt.Sprintf(`open shows the forecast in a window drawn by webviewrs: the conditions now, %d hours of
temperature and precipitation on a chart, and %d days of highs and lows. The page takes
waybar's theme colors and font where waybar has a theme.

The window closes on Esc or the window manager's close, and stays open when another
window takes focus. open serves the page on 127.0.0.1 at a random path while the window
is open, and exits when it closes. Its title is weatherboard, for a window manager rule
to match. When it is already open, open focuses it.`, openmeteo.Hours, openmeteo.Days),
		Example: `  weatherboard open`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			webviewrs, err := exec.LookPath("webviewrs")
			if err != nil {
				return errors.New("webviewrs is not on PATH, and it draws the forecast window. Install it, or read the forecast with weatherboard show")
			}
			_, r, stale, err := currentReading(cmd.Context())
			if err != nil {
				return err
			}
			html, err := page.HTML(page.NewData(r, stale, theme.Load(config.ConfigHome())))
			if err != nil {
				return err
			}
			return page.Serve(cmd.Context(), html, func(url string) *exec.Cmd {
				// The window stays open on blur. Where focus follows the pointer, it can blur before the
				// pointer gets from the bar to the page.
				window := exec.CommandContext(cmd.Context(), webviewrs, "-n", windowName, "-t", windowName, "--dark",
					"--width", strconv.Itoa(windowWidth), "--height", strconv.Itoa(windowHeight), url)
				window.Stdout, window.Stderr = os.Stdout, os.Stderr
				return window
			})
		},
	}
}
