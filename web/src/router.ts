import { defineComponent, h } from 'vue'
import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'

// Phase 5 : Vue Router branché. Chaque écran de la console est une
// route /ui/<vue> (le serveur Go retombe sur index.html, ADR-0013) ;
// App.vue lit le nom de route pour afficher la section correspondante,
// ce qui rend les écrans partageables et le bouton retour fonctionnel.
export const VIEWS = [
  'dashboard', 'pools', 'users', 'groups', 'codes', 'testeur',
  'avance', 'extensions', 'seed', 'reglages', 'aide',
] as const
export type View = (typeof VIEWS)[number]

const Ecran = defineComponent({ render: () => h('span', { style: 'display:none' }) })

export function creerRouter(history: RouterHistory = createWebHistory('/ui/')) {
  return createRouter({
    history,
    routes: [
      { path: '/', redirect: '/dashboard' },
      ...VIEWS.map((v) => ({ path: `/${v}`, name: v, component: Ecran })),
      { path: '/:pathMatch(.*)*', redirect: '/dashboard' },
    ],
  })
}
