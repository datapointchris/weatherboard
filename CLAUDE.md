# weatherboard — Claude Code instructions

A Go command that reads one place's forecast from Open-Meteo and draws it two ways: waybar's
custom-module JSON with a Pango forecast card for the tooltip, and a Vue page in a webviewrs
window. `cmd/weatherboard` holds the commands. `internal/config` reads
`$XDG_CONFIG_HOME/weatherboard/config.toml`. `internal/openmeteo` is the only code that knows
Open-Meteo's request, its WMO weather codes and its answer, and maps them to a reading.
`internal/reading` holds the reading's shape and its cache. `internal/icon` maps an icon name to
its Nerd Font glyph and condition. `internal/theme` reads waybar's theme and font and holds the
temperature bands and condition colors. `internal/display` holds the degree and percent formats
and the chance at which a day shows its precipitation. `internal/pill` draws the waybar JSON.
`internal/page` embeds the web build, inlines the reading into it, and serves it to the window.
`web/` is the page: Vue 3, Vite and TypeScript, built to one HTML file in
`internal/page/dist`. `task setup` installs `web/node_modules`, which the vue commit hooks run
from.

## Constraints that must not regress

- **weatherboard knows nothing of one person's setup.** Only the config file sets the place.
  Units default to metric. A desktop with no waybar theme gets `theme.Fallback` on the page,
  and a card in GTK's own tooltip colors. Nothing committed names a machine, a home location
  or a private path.
- **A failed request still shows the last reading.** A reading is reused for
  `reading.DefaultReuse` and shown stale for up to `reading.DefaultKeep`. After that, `bar`
  prints nothing so waybar hides the module. `bar` exits 0 in every case, because waybar shows
  a failing command's output as an error.
- **The pill and the page share their tables.** Go holds the icons, the temperature bands, the
  condition colors, the shown-chance threshold and the theme colors. `page.Data` sends them to
  the page, with the bands in the reading's units. A second copy in TypeScript drifts.
  `web/src/forecast.ts` formats degrees itself, so it rounds half away from zero as
  `display.Degrees` does.
- **Nothing dim takes a theme's muted color by name.** Secondary text draws in
  `theme.DimText`, and a chart's track, baseline and markers in `theme.DimGraphic`. Each is fg
  mixed into bg until it reaches its contrast in `theme.Dims`. Over 22 dark waybar themes,
  measured in December 2026 by WCAG's contrast formula, `fg-muted` stood from 1.8:1 to 5.7:1
  against `bg`, and `border` from 1.2:1. Panel outlines, grid lines and row separators stay on
  `border`, because they are decoration.
- **Every display carries Open-Meteo's credit.** Its data is CC BY 4.0. The reading holds the
  credit and the page it links to, so a provider change brings its own.
- **The tooltip's sizes are each a share of the label's font.** Pango measures a percentage
  size against the label's font, not the enclosing span. The card's outer span is `cardSize` in
  `internal/pill`. `headlineSize` and `footerSize` each already include `cardSize`, so a change
  to `cardSize` recomputes both.

## What will look like a bug and is not

**`weatherboard open` serves the page on 127.0.0.1.** webviewrs drops a `file://` page's IPC
message, so only a page served over http can close its window on Esc. The server listens on a
random port at a random path, answers only that path and Host, and stops when the window closes.

**A build without `npm run build` embeds the placeholder.** `internal/page/dist/forecast.html`
is the web build and is gitignored. The committed `placeholder.html` prints the reading as JSON,
so `go install` and `go test` work without Node. A release builds the page in goreleaser's
`before` hooks.

**The page's sample data is Berlin's.** `web/src/testdata/forecast-data.json` feeds the dev
server and the page test. It was made from a real reading through `page.NewData`, so it has
the shape Go sends.

## Generated config — never hand-edit

`.pre-commit-config.yaml`, `.github/workflows/validate.yml`, `.github/actionlint.yaml`,
`.editorconfig`, `.golangci.yml`, `.markdownlint.yaml`, `.prettierrc.yaml`, `.prettierignore`
and `.shellcheckrc` are generated. A hand edit outside a `# > custom:` marker is overwritten on
the next regeneration. `release.yml` and `.goreleaser.yaml` are hand-written.
