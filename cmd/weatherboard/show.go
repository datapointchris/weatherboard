package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"

	"github.com/datapointchris/weatherboard/internal/openmeteo"
	"github.com/datapointchris/weatherboard/internal/reading"
)

const shownHours = 12

func showCommand() *cobra.Command {
	var asJSON bool
	command := &cobra.Command{
		Use:   "show",
		Short: "Print the forecast as text, or as JSON",
		Long: fmt.Sprintf(`show prints the conditions now, the next %d hours and the next %d days, then the data's
credit. --json prints the whole reading, %d hours and %d days, with whether it is stale.`,
			shownHours, openmeteo.Days, openmeteo.Hours, openmeteo.Days),
		Example: `  weatherboard show
  weatherboard show --json | jq '.reading.days[] | {time, high, low}'`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, r, stale, err := currentReading(cmd.Context())
			if err != nil {
				return err
			}
			if asJSON {
				encoder := json.NewEncoder(cmd.OutOrStdout())
				encoder.SetIndent("", "  ")
				return encoder.Encode(struct {
					Reading reading.Reading `json:"reading"`
					Stale   bool            `json:"stale"`
				}{r, stale})
			}
			return printForecast(cmd.OutOrStdout(), r, stale)
		},
	}
	command.Flags().BoolVar(&asJSON, "json", false, "print the reading as JSON")
	return command
}

func printForecast(out io.Writer, r reading.Reading, stale bool) error {
	zone := time.FixedZone(r.Timezone, int(r.Offset))
	at := func(unix int64, layout string) string { return time.Unix(unix, 0).In(zone).Format(layout) }
	degrees := func(t float64) string { return fmt.Sprintf("%d°", int(math.Round(t))) }
	percent := func(p float64) string { return fmt.Sprintf("%d%%", int(math.Round(p*100))) }

	c := r.Current
	_, _ = fmt.Fprintf(out, "%s, %s, feels like %s, wind %d %s\n", c.Summary, degrees(c.Temperature),
		degrees(c.FeelsLike), int(math.Round(c.Wind)), r.WindUnit)
	if stale {
		_, _ = fmt.Fprintf(out, "Last reading %s\n", at(r.Fetched, "3:04 PM"))
	}
	_, _ = fmt.Fprintln(out)

	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "Hour\tTemp\tPrecip\tSky")
	for _, h := range r.Hours[:min(shownHours, len(r.Hours))] {
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", at(h.Time, "3 PM"), degrees(h.Temperature), percent(h.Precip), h.Summary)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(out)

	table = tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(table, "Day\tHigh\tLow\tPrecip\tSummary")
	for _, d := range r.Days {
		_, _ = fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", at(d.Time, "Mon 2"), degrees(d.High), degrees(d.Low), percent(d.Precip), d.Summary)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintf(out, "\n%s\n", r.Credit)
	return err
}
