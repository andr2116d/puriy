import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import { crearRuteador } from '../../router'
import type { Busqueda } from '../aplicacion/busqueda'
import { llaveBusqueda } from './llaveBusqueda'

const acceso = { sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => null) } as unknown as Acceso

const busqueda: Busqueda = {
  buscar: vi.fn<Busqueda['buscar']>(),
  ciudades: vi.fn<Busqueda['ciudades']>(async () => ['Chiclayo', 'Lima', 'Trujillo']),
  servicios: vi.fn<Busqueda['servicios']>(),
  ficha: vi.fn<Busqueda['ficha']>(),
  hoy: () => '2026-12-09',
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaInicio', () => {
  it('lleva a los resultados con lo elegido en el buscador', async () => {
    const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
    await ruteador.push('/')
    const app = mount(App, {
      global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso, [llaveBusqueda as symbol]: busqueda } },
      attachTo: document.body,
    })
    await flushPromises()

    const [origen, destino] = app.findAll('input[role="combobox"]')
    await origen!.setValue('lima')
    await origen!.trigger('blur')
    await destino!.setValue('trujillo')
    await destino!.trigger('blur')
    await app.get('form').trigger('submit')

    // La vista de resultados se carga aparte, así que la navegación termina unos instantes después.
    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('viajes'))
    expect(ruteador.currentRoute.value.query).toEqual({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-09' })
  })

  it('avisa que todavía no hay viajes a la venta cuando no hay ninguna ciudad', async () => {
    vi.mocked(busqueda.ciudades).mockResolvedValueOnce([])
    const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
    await ruteador.push('/')
    const app = mount(App, {
      global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso, [llaveBusqueda as symbol]: busqueda } },
    })
    await flushPromises()

    expect(app.get('[data-test="sin-ciudades"]').text()).toContain('Todavía no hay viajes a la venta')
  })

  it('no muestra el aviso mientras hay ciudades', async () => {
    const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
    await ruteador.push('/')
    const app = mount(App, {
      global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso, [llaveBusqueda as symbol]: busqueda } },
    })
    await flushPromises()

    expect(app.find('[data-test="sin-ciudades"]').exists()).toBe(false)
  })
})
