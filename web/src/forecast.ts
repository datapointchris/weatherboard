// The data that weatherboard inlines into the page, and the formatting helpers for its components.

export interface Current {
  time: number
  icon: string
  summary: string
  temperature: number
  feels_like: number
  humidity: number
  wind: number
  gusts: number
  wind_direction: number
}

export interface Hour {
  time: number
  icon: string
  summary: string
  temperature: number
  feels_like: number
  precip: number
  wind: number
}

export interface Day {
  time: number
  icon: string
  summary: string
  high: number
  low: number
  precip: number
  precip_amount: number
  wind: number
  uv_index: number
  sunrise: number
  sunset: number
}

export interface Reading {
  fetched: number
  latitude: number
  longitude: number
  units: 'metric' | 'imperial'
  temperature_unit: string
  wind_unit: string
  precip_unit: string
  timezone: string
  offset: number
  credit: string
  credit_url: string
  current: Current
  hours: Hour[]
  days: Day[]
}

export interface IconEntry {
  glyph: string
  condition: string
}

export interface Band {
  under: number
  color: string
}

export interface Theme {
  colors: Record<string, string>
  font: string
}

export interface ForecastData {
  reading: Reading
  stale: boolean
  theme: Theme
  icons: Record<string, IconEntry>
  bands: Band[]
  hottest: string
  condition_colors: Record<string, string>
  unlisted_condition_color: string
  shown_chance: number
}

// readData parses the reading that weatherboard wrote into the page's data tag, or returns null
// where the tag is empty.
export function readData(doc: Document): ForecastData | null {
  const text = doc.getElementById('weatherboard-data')?.textContent?.trim()
  return text ? (JSON.parse(text) as ForecastData) : null
}

// at formats a Unix time on the place's clock, in the reader's locale.
export function at(unix: number, offset: number, options: Intl.DateTimeFormatOptions): string {
  return new Intl.DateTimeFormat(undefined, { ...options, timeZone: 'UTC' }).format(new Date((unix + offset) * 1000))
}

export const clock: Intl.DateTimeFormatOptions = { hour: 'numeric', minute: '2-digit' }
export const hourOnly: Intl.DateTimeFormatOptions = { hour: 'numeric' }
export const weekday: Intl.DateTimeFormatOptions = { weekday: 'short' }

// degrees rounds half away from zero, as Go's display.Degrees does, so the page and the pill print
// one temperature alike. Math.round alone rounds -2.5 to -2 where Go prints -3.
export function degrees(t: number): string {
  return `${Math.sign(t) * Math.round(Math.abs(t)) || 0}°`
}

export function percent(chance: number): string {
  return `${Math.round(chance * 100)}%`
}

// temperatureColor names the theme color of a temperature, from the bands weatherboard sends in the
// reading's units.
export function temperatureColor(data: ForecastData, t: number): string {
  return data.bands.find((band) => t < band.under)?.color ?? data.hottest
}

// conditionColor names the theme color of a sky's glyph, from the colors weatherboard sends.
export function conditionColor(data: ForecastData, condition: string): string {
  return data.condition_colors[condition] ?? data.unlisted_condition_color
}

export function icon(data: ForecastData, name: string): IconEntry {
  return data.icons[name] ?? data.icons['none'] ?? { glyph: '?', condition: 'cloud' }
}

export function paint(color: string): string {
  return `var(--${color})`
}

const points = ['N', 'NNE', 'NE', 'ENE', 'E', 'ESE', 'SE', 'SSE', 'S', 'SSW', 'SW', 'WSW', 'W', 'WNW', 'NW', 'NNW']

// compass gives the 16-point direction for a wind direction in degrees.
export function compass(direction: number): string {
  return points[Math.round((((direction % 360) + 360) % 360) / 22.5) % 16] ?? 'N'
}
