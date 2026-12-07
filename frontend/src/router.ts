import { createRouter, createWebHistory, type RouterHistory } from 'vue-router'

export function crearRuteador(historial: RouterHistory = createWebHistory(import.meta.env.BASE_URL)) {
  return createRouter({
    history: historial,
    routes: [
      {
        path: '/:pathMatch(.*)*',
        name: 'no-encontrada',
        component: () => import('./VistaNoEncontrada.vue'),
      },
    ],
  })
}
