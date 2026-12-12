import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'

import type { Rol } from '../dominio/rol'
import EncabezadoSitio from './EncabezadoSitio.vue'
import { llaveAcceso } from './llaveAcceso'
import { useSesionStore } from './sesionStore'

async function montar(rol: Rol | null) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: ['/', '/mis-compras', '/mis-viajes', '/iniciar-sesion', '/programacion', '/resumen', '/anulaciones'].map((path) => ({
      path,
      name: path === '/' ? 'inicio' : path.slice(1),
      component: vacia,
    })),
  })
  await ruteador.push('/')
  const pinia = createPinia()
  setActivePinia(pinia)
  useSesionStore().rol = rol
  const encabezado = mount(EncabezadoSitio, { global: { plugins: [ruteador, pinia], provide: { [llaveAcceso as symbol]: {} } } })
  await flushPromises()
  return encabezado
}

describe('EncabezadoSitio', () => {
  it('sin sesión lleva a buscar una compra sin cuenta', async () => {
    const encabezado = await montar(null)

    expect(encabezado.get('[data-test="mis-compras"]').attributes('href')).toBe('/mis-compras')
    expect(encabezado.find('[data-test="iniciar-sesion"]').exists()).toBe(true)
  })

  it('solo al supervisor le muestra las anulaciones', async () => {
    expect((await montar('supervisor')).get('[data-test="ir-anulaciones"]').attributes('href')).toBe('/anulaciones')
    expect((await montar('administracion')).find('[data-test="ir-anulaciones"]').exists()).toBe(false)
  })

  it('con sesión de pasajero no muestra la búsqueda sin cuenta', async () => {
    const encabezado = await montar('pasajero')

    expect(encabezado.find('[data-test="mis-compras"]').exists()).toBe(false)
  })
})
