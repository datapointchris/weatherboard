<template>
  <header class="now">
    <div class="headline">
      <span
        class="glyph"
        :style="{ color: paint(conditionColor(data, sky.condition)) }">
        {{ sky.glyph }}
      </span>
      <span class="temperature">{{ degrees(current.temperature) }}</span>
      <div class="conditions">
        <div class="sky">{{ current.summary }}</div>
        <div class="details">
          feels {{ degrees(current.feels_like) }} · wind {{ Math.round(current.wind) }} {{ reading.wind_unit }} from
          {{ compass(current.wind_direction) }} · gusts {{ Math.round(current.gusts) }}
        </div>
        <div class="details">humidity {{ Math.round(current.humidity) }}%</div>
      </div>
    </div>
    <div
      v-if="today"
      class="today">
      <div class="row">
        <span class="muted">high</span>
        <b :style="{ color: paint(temperatureColor(data, today.high)) }">{{ degrees(today.high) }}</b>
        <span class="muted">low</span>
        <b :style="{ color: paint(temperatureColor(data, today.low)) }">{{ degrees(today.low) }}</b>
      </div>
      <div class="row muted">
        <span
          class="small-glyph"
          :style="{ color: paint('yellow') }">
          {{ sunriseGlyph }}
        </span>
        <span>{{ at(today.sunrise, reading.offset, clock) }}</span>
        <span
          class="small-glyph"
          :style="{ color: paint('orange') }">
          {{ sunsetGlyph }}
        </span>
        <span>{{ at(today.sunset, reading.offset, clock) }}</span>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { at, clock, compass, conditionColor, degrees, icon, paint, temperatureColor, type ForecastData } from '../forecast'

const props = defineProps<{ data: ForecastData }>()

const sunriseGlyph = '\ue34c'
const sunsetGlyph = '\ue34d'

const reading = computed(() => props.data.reading)
const current = computed(() => props.data.reading.current)
const sky = computed(() => icon(props.data, current.value.icon))
const today = computed(() => props.data.reading.days[0])
</script>

<style scoped>
.now {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 2em;
}
.headline {
  display: flex;
  align-items: center;
  gap: 0.8em;
}
/* A Nerd Font weather glyph draws wider than its advance, so each one gets room on its right. */
.glyph {
  font-size: 3.4em;
  line-height: 1;
  margin-right: 0.25em;
}
.small-glyph {
  margin-left: 0.6em;
  margin-right: 0.3em;
}
.temperature {
  font-size: 3.4em;
  font-weight: 700;
  line-height: 1;
  letter-spacing: -0.08em;
}
.sky {
  font-size: 1.3em;
  font-weight: 700;
}
.details {
  color: var(--fg-muted);
}
.today {
  text-align: right;
  display: grid;
  gap: 0.3em;
  font-size: 1.1em;
}
.row {
  display: flex;
  justify-content: flex-end;
  align-items: baseline;
  gap: 0.4em;
}
.row b + .muted {
  margin-left: 0.6em;
}
</style>
