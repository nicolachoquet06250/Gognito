import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Le binaire Go sert l'IHM sur /ui/ via go:embed (ADR-0013) :
// base /ui/ pour les assets. En dev, Vite proxifie l'API vers Go.
export default defineConfig({
  plugins: [vue()],
  base: '/ui/',
  server: {
    proxy: {
      '/healthz': 'http://localhost:9229',
      '/_ui': 'http://localhost:9229',
      '/_dev': 'http://localhost:9229',
    },
  },
})
