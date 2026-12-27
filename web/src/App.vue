<template>
  <main class="board">
    <CurrentConditions :data="data" />
    <section class="panel">
      <h2>Next {{ data.reading.hours.length }} hours</h2>
      <HourlyChart :data="data" />
    </section>
    <section class="panel">
      <h2>{{ data.reading.days.length }} days</h2>
      <WeekList :data="data" />
    </section>
    <footer>
      <span
        v-if="data.stale"
        class="stale">
        stale · last reading {{ fetched }}
      </span>
      <span v-else>updated {{ fetched }}</span>
      ·
      <a
        :href="data.reading.credit_url"
        target="_blank"
        rel="noopener">
        {{ data.reading.credit }}
      </a>
    </footer>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import CurrentConditions from './components/CurrentConditions.vue'
import HourlyChart from './components/HourlyChart.vue'
import WeekList from './components/WeekList.vue'
import { at, clock, type ForecastData } from './forecast'

const props = defineProps<{ data: ForecastData }>()

const fetched = computed(() => at(props.data.reading.fetched, props.data.reading.offset, clock))

// The theme's colors and font become the page's CSS variables, so the page matches waybar.
const root = document.documentElement
for (const [name, color] of Object.entries(props.data.theme.colors)) {
  root.style.setProperty(`--${name}`, color)
}
if (props.data.theme.font) {
  root.style.setProperty('--font', `"${props.data.theme.font}", ui-monospace, monospace`)
}

function closeOnEscape(event: KeyboardEvent): void {
  if (event.key === 'Escape') {
    window.ipc?.postMessage('close')
  }
}

onMounted(() => window.addEventListener('keydown', closeOnEscape))
onUnmounted(() => window.removeEventListener('keydown', closeOnEscape))
</script>
