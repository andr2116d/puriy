import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import { crearRuteador } from '../../router'
import type { Embarque } from '../aplicacion/embarque'
import { EmbarqueRechazadoError } from '../dominio/errores'
import { llaveEmbarque } from './llaveEmbarque'

async function montar(embarcar: Embarque['embarcar'] = async () => undefined) {
  const acceso = {
    sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => ({
      grupo: 'personal',
      rol: 'agente-embarque',
      acceso: 'a',
      renovacion: 'r',
      venceEn: 0,
    })),
    abrirPanel: vi.fn<Acceso['abrirPanel']>(async () => 'Embarque'),
  } as unknown as Acceso
  const servicio = { embarcar: vi.fn<Embarque['embarcar']>(embarcar) } as unknown as Embarque
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push('/embarque')
  const app = mount(App, {
    global: { plugins: [ruteador], provide: { [llaveAcceso as symbol]: acceso, [llaveEmbarque as symbol]: servicio } },
  })
  await flushPromises()
  return { app, servicio }
}

async function escribirYEnviar(app: Awaited<ReturnType<typeof montar>>['app'], salida: string, codigo: string) {
  await app.find('[data-test="salida"]').setValue(salida)
  await app.find('[data-test="codigo"]').setValue(codigo)
  await app.find('[data-test="formulario-embarque"]').trigger('submit')
  await flushPromises()
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaEmbarque', () => {
  it('muestra el panel del agente con los campos para embarcar', async () => {
    const { app } = await montar()

    expect(app.text()).toContain('Embarque')
    expect(app.find('[data-test="salida"]').exists()).toBe(true)
    expect(app.find('[data-test="codigo"]').exists()).toBe(true)
  })

  it('embarca el codigo escrito y avisa que quedo embarcado', async () => {
    const { app, servicio } = await montar()

    await escribirYEnviar(app, '12', '7:14')

    expect(servicio.embarcar).toHaveBeenCalledWith(12, '7:14')
    expect(app.find('[data-test="embarque-resultado"]').text()).toBe('Embarcado: 7:14')
  })

  it('muestra por que se rechazo el boleto', async () => {
    const { app } = await montar(async () => {
      throw new EmbarqueRechazadoError('Este boleto ya se us\u00f3.')
    })

    await escribirYEnviar(app, '12', '7:14')

    expect(app.find('[role="alert"]').text()).toBe('Este boleto ya se us\u00f3.')
    expect(app.find('[data-test="embarque-resultado"]').exists()).toBe(false)
  })

  it('no llama a la API si faltan datos', async () => {
    const { app, servicio } = await montar()

    await escribirYEnviar(app, '', '')

    expect(servicio.embarcar).not.toHaveBeenCalled()
    expect(app.find('[role="alert"]').exists()).toBe(true)
  })
})