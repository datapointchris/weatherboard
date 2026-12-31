<template>
  <div
    class="chart"
    @mouseleave="hovered = null">
    <svg
      :viewBox="`0 0 ${width} ${height}`"
      role="img"
      aria-label="Temperature and chance of precipitation by hour"
      @mousemove="hover">
      <defs>
        <linearGradient
          id="temperature-stroke"
          gradientUnits="userSpaceOnUse"
          x1="0"
          :y1="top"
          x2="0"
          :y2="bottom">
          <stop
            v-for="stop in stops"
            :key="stop.offset"
            :offset="stop.offset"
            :style="{ stopColor: stop.color }" />
        </linearGradient>
        <linearGradient
          id="temperature-fill"
          gradientUnits="userSpaceOnUse"
          x1="0"
          :y1="top"
          x2="0"
          :y2="bottom">
          <stop
            v-for="stop in stops"
            :key="stop.offset"
            :offset="stop.offset"
            :style="{ stopColor: stop.color, stopOpacity: 0.22 - stop.offset * 0.18 }" />
        </linearGradient>
      </defs>

      <rect
        v-for="night in nights"
        :key="night.x"
        class="night"
        :x="night.x"
        :y="dayLabelY - 18"
        :width="night.width"
        :height="precipBottom - dayLabelY + 18" />

      <g
        v-for="tick in temperatureTicks"
        :key="tick.value">
        <line
          class="grid"
          :x1="left"
          :x2="right"
          :y1="tick.y"
          :y2="tick.y" />
        <text
          class="axis"
          :x="left - 12"
          :y="tick.y"
          text-anchor="end"
          dominant-baseline="middle">
          {{ degrees(tick.value) }}
        </text>
      </g>

      <text
        class="day"
        :x="left + 8"
        :y="dayLabelY">
        Today
      </text>
      <g
        v-for="midnight in midnights"
        :key="midnight.x">
        <line
          class="midnight"
          :x1="midnight.x"
          :x2="midnight.x"
          :y1="dayLabelY - 18"
          :y2="precipBottom" />
        <text
          class="day"
          :x="midnight.x + 8"
          :y="dayLabelY">
          {{ midnight.label }}
        </text>
      </g>

      <path
        :d="areaPath"
        fill="url(#temperature-fill)" />
      <path
        class="feels"
        :d="feelsPath" />
      <path
        class="temperature"
        :d="temperaturePath"
        stroke="url(#temperature-stroke)" />

      <text
        v-for="extreme in extremes"
        :key="extreme.key"
        class="extreme"
        :x="extreme.x"
        :y="extreme.y"
        :text-anchor="extreme.anchor"
        :style="{ fill: extreme.color }">
        {{ extreme.label }}
      </text>

      <text
        class="axis"
        :x="left - 12"
        :y="precipTop + 16"
        text-anchor="end">
        precip
      </text>
      <line
        class="baseline"
        :x1="left"
        :x2="right"
        :y1="precipBottom"
        :y2="precipBottom" />
      <rect
        v-for="bar in precipBars"
        :key="bar.x"
        class="precip"
        :x="bar.x"
        :y="bar.y"
        :width="bar.width"
        :height="bar.height"
        :style="{ opacity: bar.opacity }" />

      <text
        v-for="sky in skies"
        :key="sky.x"
        class="sky"
        :x="sky.x"
        :y="skyY"
        text-anchor="middle"
        :style="{ fill: sky.color }">
        {{ sky.glyph }}
      </text>

      <text
        v-for="label in hourLabels"
        :key="label.x"
        class="axis"
        :x="label.x"
        :y="height - 10"
        text-anchor="middle">
        {{ label.text }}
      </text>

      <g v-if="hoveredHour">
        <line
          class="cursor"
          :x1="xAt(hovered!)"
          :x2="xAt(hovered!)"
          :y1="dayLabelY - 18"
          :y2="precipBottom" />
        <circle
          class="dot"
          :cx="xAt(hovered!)"
          :cy="yOf(hoveredHour.feels_like)"
          r="5"
          :style="{ fill: paint('dim-text') }" />
        <circle
          class="dot"
          :cx="xAt(hovered!)"
          :cy="yOf(hoveredHour.temperature)"
          r="8"
          :style="{ fill: paint(temperatureColor(data, hoveredHour.temperature)) }" />
      </g>
    </svg>

    <div
      v-if="hoveredHour"
      class="readout"
      :class="{ flipped: xAt(hovered!) > width * 0.6 }"
      :style="{ left: `${(xAt(hovered!) / width) * 100}%` }">
      <div class="when">{{ at(hoveredHour.time, reading.offset, weekday) }} {{ at(hoveredHour.time, reading.offset, hourOnly) }}</div>
      <div class="line">
        <span :style="{ color: paint(conditionColor(data, icon(data, hoveredHour.icon).condition)) }">
          {{ icon(data, hoveredHour.icon).glyph }}
        </span>
        <span>{{ hoveredHour.summary }}</span>
      </div>
      <div class="line">
        <b :style="{ color: paint(temperatureColor(data, hoveredHour.temperature)) }">{{ degrees(hoveredHour.temperature) }}</b>
        <span class="muted">feels {{ degrees(hoveredHour.feels_like) }}</span>
      </div>
      <div class="line">
        <span :style="{ color: paint('blue') }">precip {{ percent(hoveredHour.precip) }}</span>
        <span class="muted">·</span>
        <span class="muted">wind {{ Math.round(hoveredHour.wind) }} {{ reading.wind_unit }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { smoothPath, ticks, type Point } from '../chart-geometry'
import { at, conditionColor, degrees, hourOnly, icon, paint, percent, temperatureColor, weekday, type ForecastData } from '../forecast'

const props = defineProps<{ data: ForecastData }>()

// The chart draws in viewBox units and scales with the window's width.
const width = 1000
const height = 340
const left = 72
const right = 984
const skyY = 28
const dayLabelY = 56
const top = 78
const bottom = 224
const precipTop = 242
const precipBottom = 294

const reading = computed(() => props.data.reading)
const hours = computed(() => props.data.reading.hours)
const plotWidth = right - left

const temperatureRange = computed(() => {
  const values = hours.value.flatMap((h) => [h.temperature, h.feels_like])
  const low = Math.min(...values)
  const high = Math.max(...values)
  const margin = Math.max(2, (high - low) * 0.08)
  return { low: low - margin, high: high + margin }
})

function xAt(index: number): number {
  return left + (index / Math.max(1, hours.value.length - 1)) * plotWidth
}

function xOfTime(unix: number): number {
  const first = hours.value[0]?.time ?? 0
  const last = hours.value[hours.value.length - 1]?.time ?? first + 1
  return left + ((unix - first) / Math.max(1, last - first)) * plotWidth
}

function yOf(temperature: number): number {
  const { low, high } = temperatureRange.value
  return bottom - ((temperature - low) / (high - low)) * (bottom - top)
}

const temperaturePath = computed(() => smoothPath(hours.value.map((h, i): Point => [xAt(i), yOf(h.temperature)])))
const feelsPath = computed(() => smoothPath(hours.value.map((h, i): Point => [xAt(i), yOf(h.feels_like)])))
const areaPath = computed(() => (temperaturePath.value ? `${temperaturePath.value} L${right},${bottom} L${left},${bottom} Z` : ''))

// stops color the line by temperature from the top of the chart down.
const stops = computed(() => {
  const { low, high } = temperatureRange.value
  const count = 24
  return Array.from({ length: count }, (_, k) => {
    const offset = k / (count - 1)
    return { offset, color: paint(temperatureColor(props.data, high - offset * (high - low))) }
  })
})

const temperatureTicks = computed(() => {
  const { low, high } = temperatureRange.value
  return ticks(low, high, 4).map((value) => ({ value, y: yOf(value) }))
})

const nights = computed(() => {
  const first = hours.value[0]?.time ?? 0
  const last = hours.value[hours.value.length - 1]?.time ?? 0
  const days = reading.value.days
  const spans: [number, number][] = []
  if (days[0]) spans.push([first, days[0].sunrise])
  days.forEach((day, i) => spans.push([day.sunset, days[i + 1]?.sunrise ?? last]))
  return spans
    .map(([start, end]) => [Math.max(start, first), Math.min(end, last)] as const)
    .filter(([start, end]) => end > start)
    .map(([start, end]) => ({ x: xOfTime(start), width: xOfTime(end) - xOfTime(start) }))
})

const midnights = computed(() => {
  const first = hours.value[0]?.time ?? 0
  const last = hours.value[hours.value.length - 1]?.time ?? 0
  return reading.value.days
    .filter((day) => day.time > first && day.time <= last)
    .map((day) => ({ x: xOfTime(day.time), label: at(day.time, reading.value.offset, weekday) }))
})

const extremes = computed(() => {
  if (hours.value.length === 0) return []
  let warmest = 0
  let coldest = 0
  hours.value.forEach((h, i) => {
    if (h.temperature > hours.value[warmest]!.temperature) warmest = i
    if (h.temperature < hours.value[coldest]!.temperature) coldest = i
  })
  const place = (index: number, key: string, dy: number) => {
    const t = hours.value[index]!.temperature
    const x = xAt(index)
    const anchor = x < left + 30 ? 'start' : x > right - 30 ? 'end' : 'middle'
    return { key, x, y: yOf(t) + dy, anchor, label: degrees(t), color: paint(temperatureColor(props.data, t)) }
  }
  return [place(warmest, 'warmest', -16), place(coldest, 'coldest', 30)]
})

const precipBars = computed(() => {
  const barWidth = (plotWidth / Math.max(1, hours.value.length)) * 0.62
  return hours.value.map((h, i) => {
    const barHeight = h.precip * (precipBottom - precipTop)
    return {
      x: xAt(i) - barWidth / 2,
      y: precipBottom - barHeight,
      width: barWidth,
      height: barHeight,
      opacity: 0.35 + 0.65 * h.precip,
    }
  })
})

const skies = computed(() =>
  hours.value
    .map((h, i) => ({ h, i }))
    .filter(({ i }) => i % 3 === 0)
    .map(({ h, i }) => {
      const entry = icon(props.data, h.icon)
      return { x: xAt(i), glyph: entry.glyph, color: paint(conditionColor(props.data, entry.condition)) }
    }),
)

const hourLabels = computed(() =>
  hours.value
    .map((h, i) => ({ h, i }))
    .filter(({ i }) => i % 6 === 0)
    .map(({ h, i }) => ({ x: xAt(i), text: at(h.time, reading.value.offset, hourOnly) })),
)

// Hovering anywhere over the chart reads out the nearest hour.
const hovered = ref<number | null>(null)
const hoveredHour = computed(() => (hovered.value === null ? null : (hours.value[hovered.value] ?? null)))

function hover(event: MouseEvent): void {
  const box = (event.currentTarget as SVGSVGElement).getBoundingClientRect()
  if (box.width === 0 || hours.value.length === 0) return
  const x = ((event.clientX - box.left) / box.width) * width
  const index = Math.round(((x - left) / plotWidth) * (hours.value.length - 1))
  hovered.value = Math.min(hours.value.length - 1, Math.max(0, index))
}
</script>

<style scoped>
.chart {
  position: relative;
}
svg {
  display: block;
  width: 100%;
  height: auto;
  font-family: var(--font);
  overflow: visible;
}
.night {
  fill: var(--bg-dark);
  opacity: 0.55;
}
.grid {
  stroke: var(--border);
  stroke-opacity: 0.45;
  stroke-width: 1;
}
.midnight {
  stroke: var(--dim-graphic);
  stroke-width: 1.5;
  stroke-dasharray: 4 5;
}
.axis {
  fill: var(--dim-text);
  font-size: 15px;
}
.day {
  fill: var(--fg);
  font-size: 16px;
  font-weight: 700;
}
.temperature {
  fill: none;
  stroke-width: 4;
  stroke-linecap: round;
  stroke-linejoin: round;
}
.feels {
  fill: none;
  stroke: var(--dim-text);
  stroke-width: 2;
  stroke-dasharray: 2 6;
  stroke-linecap: round;
}
.extreme {
  font-size: 17px;
  font-weight: 700;
}
.baseline {
  stroke: var(--dim-graphic);
  stroke-width: 1.5;
}
.precip {
  fill: var(--blue);
}
.sky {
  font-size: 24px;
}
.cursor {
  stroke: var(--dim-text);
  stroke-width: 1.5;
}
.dot {
  stroke: var(--bg);
  stroke-width: 3;
}
.readout {
  position: absolute;
  top: 18%;
  transform: translateX(1.2em);
  pointer-events: none;
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: 8px;
  padding: 0.5em 0.8em;
  white-space: nowrap;
  display: grid;
  gap: 0.15em;
  box-shadow: 0 6px 18px rgb(0 0 0 / 35%);
}
.readout.flipped {
  transform: translateX(calc(-100% - 1.2em));
}
.when {
  color: var(--dim-text);
}
.line {
  display: flex;
  align-items: baseline;
  gap: 0.45em;
}
</style>
