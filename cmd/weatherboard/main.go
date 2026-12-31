// weatherboard shows the weather from Open-Meteo as a waybar pill with a forecast card, and the
// forecast as a page in a native window.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/datapointchris/goclikit"
	"github.com/datapointchris/goselfupdate"
	"github.com/datapointchris/goselfupdate/autoupdate"
	"github.com/datapointchris/gotermstyle/cobrahelp"
	"github.com/spf13/cobra"

	"github.com/datapointchris/weatherboard/internal/config"
	"github.com/datapointchris/weatherboard/internal/openmeteo"
	"github.com/datapointchris/weatherboard/internal/reading"
)

// version is set through -ldflags by goreleaser.
var version = "dev"

// buildVersion falls back to the module version, because go install applies no
// ldflags but does stamp a tagged build.
func buildVersion() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && goselfupdate.IsReleaseVersion(info.Main.Version) {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return version
}

// updateConfig is shared by the update command and the update check, so the two
// cannot name different releases.
func updateConfig() goselfupdate.Config {
	return goselfupdate.Config{
		Owner:   "datapointchris",
		Repo:    "weatherboard",
		Binary:  "weatherboard",
		Version: buildVersion(),
	}
}

func main() {
	err := goclikit.Execute(context.Background(), rootCommand(), autoupdate.Config{Update: updateConfig()})
	os.Exit(exitCode(err, os.Stderr))
}

func exitCode(err error, stderr io.Writer) int {
	if err == nil {
		return 0
	}
	if !errors.Is(err, goclikit.ErrReported) {
		_, _ = fmt.Fprintf(stderr, "error: %v\n", err)
	}
	switch {
	case errors.Is(err, goclikit.ErrUsage):
		return 2
	case errors.Is(err, openmeteo.ErrNoAnswer):
		return 4
	}
	return 1
}

func rootCommand() *cobra.Command {
	root := goclikit.AsNamespace(&cobra.Command{
		Use:   "weatherboard",
		Short: "The weather from Open-Meteo as a waybar pill, and the forecast in a window",
		Long: fmt.Sprintf(`weatherboard reads the forecast for one place from Open-Meteo, which needs no key.
weatherboard bar prints waybar's JSON: the sky and temperature for the bar, and a forecast
card for the tooltip. weatherboard open shows the forecast as a page in a native window,
drawn by webviewrs. weatherboard show prints it as text.

The place and units are set in a config file, and weatherboard config show names it.
A reading is reused for %s. When Open-Meteo cannot be reached, the last reading
is shown as stale for up to %s.

A request is tried %d times when Open-Meteo gives no answer. weatherboard exits 0 on
success, 2 on a mistyped command, 4 when Open-Meteo gave no answer and no reading is kept,
and 1 on any other failure. bar always exits 0.`, inWords(reading.DefaultReuse), inWords(reading.DefaultKeep),
			openmeteo.RequestAttempts),
		Example: `  weatherboard config show
  weatherboard bar
  weatherboard open
  weatherboard show --json | jq .reading.current`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       buildVersion(),
	})
	root.SetVersionTemplate("weatherboard {{.Version}}\n")
	// Registered here because cobra's own version flag takes -v.
	root.Flags().Bool("version", false, "print the version")
	root.AddCommand(barCommand(), openCommand(), showCommand(), configCommand(), goclikit.UpdateCommand(updateConfig()))
	cobrahelp.Install(root)
	return root
}

// inWords spells d for help text, in hours where it is a whole number of them and in minutes
// otherwise.
func inWords(d time.Duration) string {
	if d%time.Hour == 0 {
		return fmt.Sprintf("%d hours", d/time.Hour)
	}
	return fmt.Sprintf("%d minutes", d/time.Minute)
}

// currentReading loads the config and returns the kept reading, or a fresh one from Open-Meteo.
func currentReading(ctx context.Context) (config.Config, reading.Reading, bool, error) {
	cfg, err := config.Load(config.Path())
	if err != nil {
		return config.Config{}, reading.Reading{}, false, err
	}
	client := openmeteo.NewClient(15 * time.Second)
	r, stale, err := reading.DefaultStore().Get(ctx, cfg, func(ctx context.Context) (reading.Reading, error) {
		return openmeteo.Read(ctx, client, openmeteo.Endpoint, cfg, time.Now())
	})
	return cfg, r, stale, err
}
