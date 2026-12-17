import { defineConfig } from 'vitest/config'
import vue from '@vitejs/plugin-vue'

// Tests IHM phase 5 : parcours création/suppression et confirmations
// destructives, API interne mockée (fetch), jsdom.
export default defineConfig({
  plugins: [vue()],
  test: { environment: 'jsdom', include: ['src/**/*.spec.ts'] },
})
