import { mount } from '@vue/test-utils'
import { describe, expect, it } from 'vitest'
import App from './App.vue'
import type { ForecastData } from './forecast'
import sample from './testdata/forecast-data.json'

const data = sample as ForecastData

describe('the forecast page', () => {
  it('draws the conditions, the week and a readout of the hour under the pointer', async () => {
    const page = mount(App, { props: { data } })

    expect(page.find('.temperature').text()).toBe(`${Math.round(data.reading.current.temperature)}°`)
    expect(page.findAll('.week .day')).toHaveLength(data.reading.days.length)
    expect(page.find('.readout').exists()).toBe(false)

    const chart = page.find('svg')
    chart.element.getBoundingClientRect = () => ({ left: 0, top: 0, width: 1000, height: 400 }) as DOMRect
    await chart.trigger('mousemove', { clientX: 984, clientY: 200 })

    const last = data.reading.hours[data.reading.hours.length - 1]!
    expect(page.find('.readout').text()).toContain(last.summary)
    expect(page.find('.readout').text()).toContain(`${Math.round(last.temperature)}°`)
  })
})
