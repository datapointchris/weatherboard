import { createApp } from 'vue'
import App from './App.vue'
import { readData, type ForecastData } from './forecast'
import './styles.css'

async function start(): Promise<void> {
  let data = readData(document)
  // The dev server serves the page with an empty data tag, so it draws the committed sample.
  if (!data && import.meta.env.DEV) {
    data = (await import('./testdata/forecast-data.json')).default as ForecastData
  }
  if (!data) {
    document.body.textContent = 'weatherboard wrote no reading into this page.'
    return
  }
  createApp(App, { data }).mount('#app')
}

void start()
