<template>
  <ol class="week">
    <li
      v-for="(day, index) in data.reading.days"
      :key="day.time"
      class="day">
      <span class="name">{{ index === 0 ? 'Today' : at(day.time, data.reading.offset, weekday) }}</span>
      <span
        class="glyph"
        :style="{ color: paint(conditionColor(icon(data, day.icon).condition)) }">
        {{ icon(data, day.icon).glyph }}
      </span>
      <span class="summary">{{ day.summary }}</span>
      <span class="precip">{{ day.precip >= shownChance ? `${umbrella} ${percent(day.precip)}` : '' }}</span>
      <span class="low">{{ degrees(day.low) }}</span>
      <span class="track">
        <span
          class="range"
          :style="rangeStyle(day)"></span>
        <span
          v-if="index === 0"
          class="now"
          :style="{ left: position(data.reading.current.temperature) }"></span>
      </span>
      <span class="high">{{ degrees(day.high) }}</span>
    </li>
  </ol>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { at, conditionColor, degrees, icon, paint, percent, temperatureColor, weekday, type Day, type ForecastData } from '../forecast'

const props = defineProps<{ data: ForecastData }>()

const umbrella = '\ue37c'
const shownChance = 0.1

// Every day's bar sits on one track from the week's lowest low to its highest high.
const span = computed(() => {
  const days = props.data.reading.days
  return { low: Math.min(...days.map((d) => d.low)), high: Math.max(...days.map((d) => d.high)) }
})

function position(t: number): string {
  const { low, high } = span.value
  return `${((Math.min(high, Math.max(low, t)) - low) / Math.max(1, high - low)) * 100}%`
}

function rangeStyle(day: Day): Record<string, string> {
  const samples = 8
  const colors = Array.from({ length: samples }, (_, k) => {
    const t = day.low + ((day.high - day.low) * k) / (samples - 1)
    return `${paint(temperatureColor(props.data, t))} ${(k / (samples - 1)) * 100}%`
  })
  const { low, high } = span.value
  return {
    left: position(day.low),
    width: `${((day.high - day.low) / Math.max(1, high - low)) * 100}%`,
    background: `linear-gradient(to right, ${colors.join(', ')})`,
  }
}
</script>

<style scoped>
.week {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.15em;
}
.day {
  display: grid;
  grid-template-columns: 4.5em 1.8em 1fr 4.5em 3em 14em 3em;
  align-items: center;
  gap: 0.6em;
  padding: 0.35em 0;
  border-top: 1px solid color-mix(in srgb, var(--border) 45%, transparent);
}
.day:first-child {
  border-top: none;
}
.name {
  font-weight: 700;
}
.glyph {
  font-size: 1.3em;
  text-align: center;
}
.summary {
  color: var(--fg-muted);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.precip {
  color: var(--blue);
  text-align: right;
}
.low {
  color: var(--fg-muted);
  text-align: right;
}
.high {
  font-weight: 700;
}
.track {
  position: relative;
  height: 0.45em;
  border-radius: 999px;
  background: color-mix(in srgb, var(--border) 70%, transparent);
}
.range {
  position: absolute;
  top: 0;
  bottom: 0;
  min-width: 0.45em;
  border-radius: 999px;
}
.now {
  position: absolute;
  top: 50%;
  width: 0.75em;
  height: 0.75em;
  border-radius: 50%;
  background: var(--fg);
  border: 2px solid var(--bg);
  transform: translate(-50%, -50%);
}
</style>
