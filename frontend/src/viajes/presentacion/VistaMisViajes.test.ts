import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { SinPermisoError } from '../../acceso/dominio/errores'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import { crearRuteador } from '../../router'

async function montar(abrirPanel: Acceso['abrirPanel'] = async () => 'Mis viajes') {
  const acceso = {
    sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => ({
      grupo: 'pasajeros',
      rol: 'pasajero',
      acceso: 'a',
      renovacion: 'r',
      venceEn: 0,
    })),
    abrirPanel: vi.fn<Acceso['abrirPanel']>(abrirPanel),
  } as unknown as Acceso
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push('/mis-viajes')
  const app = mount(App, { global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso } } })
  await flushPromises()
  return app
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaMisViajes', () => {
  it('recibe a la pasajera con su historial', async () => {
    const app = await montar()

    expect(app.find('h1').text()).toBe('Tus próximos buenos recuerdos.')
  })

  it('invita a buscar el primer viaje cuando aún no hay boletos', async () => {
    const app = await montar()

    expect(app.text()).toContain('El próximo recuerdo empieza aquí.')
    expect(app.find('[data-test="buscar-pasaje"]').attributes('href')).toBe('/')
  })

  it('marca la pestaña elegida', async () => {
    const app = await montar()

    await app.find('[data-test="pestana-anteriores"]').trigger('click')

    expect(app.find('[data-test="pestana-anteriores"]').attributes('aria-pressed')).toBe('true')
    expect(app.find('[data-test="pestana-proximos"]').attributes('aria-pressed')).toBe('false')
  })

  it('no muestra el historial si la API no lo permite', async () => {
    const app = await montar(async () => {
      throw new SinPermisoError()
    })

    expect(app.find('[role="alert"]').text()).toBe('Esta sección no es parte de tu panel.')
    expect(app.text()).not.toContain('El próximo recuerdo empieza aquí.')
  })
})
