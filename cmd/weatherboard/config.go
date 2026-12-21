package main

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/datapointchris/weatherboard/internal/config"
)

const exampleConfig = `latitude = 52.52     # decimal degrees, north positive
longitude = 13.41    # decimal degrees, east positive
units = "metric"     # or "imperial"; metric when unset`

func configCommand() *cobra.Command {
	command := &cobra.Command{
		Use:   "config",
		Short: "Name the config file and show what it sets",
		Example: `  weatherboard config show   the place and units the forecast uses
  weatherboard config path   where to write latitude, longitude and units`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	command.AddCommand(&cobra.Command{
		Use:     "path",
		Short:   "Print the config file's path, whether or not it exists",
		Example: `  weatherboard config path   where to write latitude, longitude and units`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), config.Path())
			return err
		},
	}, &cobra.Command{
		Use:   "show",
		Short: "Show the place and units the config file sets",
		Long: `show prints the config file's path and the place and units it sets. With no place set,
it prints the keys the file takes and exits 1.`,
		Example: `  weatherboard config show   check the place and units before reading a forecast`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			out := cmd.OutOrStdout()
			path := config.Path()
			cfg, err := config.Load(path)
			if errors.Is(err, config.ErrNoPlace) {
				_, _ = fmt.Fprintf(out, "%s sets no place. It takes:\n\n%s\n", path, exampleConfig)
				return fmt.Errorf("no place to forecast: set latitude and longitude in %s", path)
			}
			if err != nil {
				return err
			}
			units := string(cfg.Units)
			if !cfg.UnitsSet {
				units += " (unset, so the default)"
			}
			_, err = fmt.Fprintf(out, "file       %s\nlatitude   %v\nlongitude  %v\nunits      %s\n",
				path, cfg.Latitude, cfg.Longitude, units)
			return err
		},
	})
	return command
}
