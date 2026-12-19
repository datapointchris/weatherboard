import { fileURLToPath, URL } from 'node:url'
import vue from '@vitejs/plugin-vue'
import { viteSingleFile } from 'vite-plugin-singlefile'
import { defineConfig } from 'vitest/config'

// The build is one HTML file, written where go:embed reads it beside the committed placeholder.
const embedded = fileURLToPath(new URL('../internal/page/dist', import.meta.url))

export default defineConfig({
  plugins: [vue(), viteSingleFile()],
  build: {
    outDir: embedded,
    emptyOutDir: false,
    rollupOptions: { input: 'forecast.html' },
  },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.spec.ts'],
  },
})
