import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Le binaire Go sert l'IHM sur /ui/ via go:embed (ADR-0013) :
// base /ui/ pour les assets. Deux entrées : la console (index.html)
// et les pages hébergées Vue 3 (hosted.html, phase 5), servies par Go
// sur /login, /signup, /forgotPassword avec données injectées.
// En dev, Vite proxifie l'API vers Go.
export default defineConfig({
  plugins: [vue()],
  base: '/ui/',
  build: {
    rollupOptions: {
      input: {
        main: 'index.html',
        hosted: 'hosted.html',
      },
    },
  },
  server: {
    proxy: {
      '/healthz': 'http://localhost:9229',
      '/_ui': 'http://localhost:9229',
      '/_dev': 'http://localhost:9229',
    },
  },
})
