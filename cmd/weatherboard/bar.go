package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/datapointchris/weatherboard/internal/config"
	"github.com/datapointchris/weatherboard/internal/icon"
	"github.com/datapointchris/weatherboard/internal/pill"
	"github.com/datapointchris/weatherboard/internal/reading"
	"github.com/datapointchris/weatherboard/internal/theme"
)

func barCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "bar",
		Short: "Print the weather as waybar's custom-module JSON",
		Long: fmt.Sprintf(`bar prints one line of waybar's JSON: the sky's glyph and the temperature as text, a
forecast card in Pango markup as the tooltip, and the sky's condition as the class:
%s, plus %s for an old reading.
The card shows the conditions now, %d hours of temperature and precipitation as
sparklines, and %d days of range bars. It takes waybar's theme colors where waybar has a
theme.

bar prints nothing and exits 0 when no place is set, or when no reading is younger than
%s, so waybar hides the module. It names a failed request on stderr.`,
			strings.Join(icon.Conditions(), ", "), pill.StaleClass, pill.SparkHours, pill.CardDays,
			inWords(reading.DefaultKeep)),
		Example: `  weatherboard bar | jq -r .text`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, r, stale, err := currentReading(cmd.Context())
			if errors.Is(err, config.ErrNoPlace) {
				return nil
			}
			if err != nil {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "weatherboard: %v\n", err)
				return nil
			}
			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetEscapeHTML(false)
			return encoder.Encode(pill.Render(r, stale, theme.Load(config.ConfigHome())))
		},
	}
}
