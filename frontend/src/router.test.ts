import { describe, expect, it } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory } from 'vue-router'

import App from './App.vue'
import { crearRuteador } from './router'

async function montarEn(ruta: string) {
  const ruteador = crearRuteador(createMemoryHistory())
  await ruteador.push(ruta)
  const app = mount(App, { global: { plugins: [ruteador] } })
  await flushPromises()
  return app
}

describe('crearRuteador', () => {
  it('muestra la página no encontrada en una ruta que no existe', async () => {
    const app = await montarEn('/ruta/que/no/existe')

    expect(app.text()).toContain('Página no encontrada')
  })

  it('muestra la página no encontrada aunque la ruta tenga parámetros de consulta', async () => {
    const app = await montarEn('/viajes?origen=lima&destino=tacna')

    expect(app.text()).toContain('Página no encontrada')
  })
})
