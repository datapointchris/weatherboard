# weatherboard

The weather for one place, from [Open-Meteo](https://open-meteo.com/), on a Linux desktop:

- **`weatherboard bar`** prints [waybar](https://github.com/Alexays/Waybar)'s custom-module JSON.
  The bar shows the sky and the temperature. The tooltip is a forecast card: the conditions now,
  the coming hours of temperature and precipitation as sparklines, and the coming days as range
  bars. `weatherboard bar --help` prints how many of each.
- **`weatherboard open`** shows the forecast as a page in a native window: the coming hours on a
  chart that reads out the hour under the pointer, and the coming days' highs and lows.
  `weatherboard open --help` prints how many of each.
- **`weatherboard show`** prints the forecast as text, or as JSON with `--json`.

Open-Meteo needs no key and no account. Both views take waybar's theme colors and font when
waybar has a theme.

## Install

Download a release for your platform from the
[releases page](https://github.com/datapointchris/weatherboard/releases) and put `weatherboard`
on your PATH. `weatherboard update` replaces it with the latest release.

The window is drawn by [webviewrs](https://github.com/datapointchris/webviewrs), which has to be
on your PATH for `weatherboard open`. The glyphs come from a [Nerd Font](https://www.nerdfonts.com/).

`go install github.com/datapointchris/weatherboard/cmd/weatherboard@latest` also works. Building
the forecast page takes Node, and `go install` builds without it. That binary's window prints
the reading as JSON instead.

## Configure

`weatherboard config show` names the config file and the keys it takes. Usually it is
`~/.config/weatherboard/config.toml`:

```toml
latitude = 52.52     # decimal degrees, north positive
longitude = 13.41    # decimal degrees, east positive
units = "metric"     # or "imperial"; metric when unset
```

Without a place, `weatherboard bar` prints nothing, so waybar hides the module.

## waybar

```jsonc
"custom/weather": {
  "exec": "weatherboard bar",
  "return-type": "json",
  "interval": 900,
  "on-click": "weatherboard open"
}
```

The module's class is the sky's condition, `clear`, `cloud`, `rain`, `snow` or `storm`, plus
`stale` for an old reading:

```css
#custom-weather.rain { color: @blue; }
#custom-weather.stale { opacity: 0.6; }
```

A recent reading is reused, so every waybar reload is not a request. When Open-Meteo cannot be
reached, the last reading is shown as stale until it is too old. `weatherboard --help` prints
both times.

## The window

The window's title is `weatherboard`, for a window manager rule to match. It closes on Esc or
the window manager's close, and stays open when another window takes focus. On Hyprland:

```lua
hl.window_rule({
  name = 'weatherboard',
  match = { title = '^(weatherboard)$' },
  float = true,
  center = true,
  size = 'monitor_w*0.42 monitor_h*0.68',
})
```

## Data

Weather data by [Open-Meteo.com](https://open-meteo.com/), under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). Its free API is for non-commercial
use, at up to 10,000 calls a day. Polling every 15 minutes makes 96. Open-Meteo takes
sponsorship through [GitHub Sponsors](https://github.com/sponsors/open-meteo).

## Develop

```bash
npm --prefix web ci && npm --prefix web run build   # the page, into internal/page/dist
go build ./cmd/weatherboard
go test ./... && npm --prefix web run test:unit
npm --prefix web run dev                            # the page on sample data
```

## License

MIT
