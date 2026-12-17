import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

// Maquette : base relative pour pouvoir ouvrir dist/index.html tel quel.
// Dans le produit final, le binaire Go servira ces assets sur /ui/
// via go:embed (ADR-0013).
export default defineConfig({
  plugins: [vue()],
  base: './',
})
