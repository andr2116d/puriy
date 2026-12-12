import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import { crearRuteador } from '../../router'
import type { Embarque } from '../aplicacion/embarque'
import { EmbarqueRechazadoError } from '../dominio/errores'
import { llaveEmbarque } from './llaveEmbarque'

const escaneado = '0193a1b2-7c4d-7e8f-9a0b-1c2d3e4f5a6b:14.MEUCIQDx9k2v'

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
    attachTo: document.body,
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

enableAutoUnmount(afterEach)

describe('VistaEmbarque', () => {
  it('muestra el panel del agente con los campos para embarcar', async () => {
    const { app } = await montar()

    expect(app.text()).toContain('Embarque')
    expect(app.find('[data-test="salida"]').exists()).toBe(true)
    expect(app.find('[data-test="codigo"]').exists()).toBe(true)
  })

  it('embarca el código escaneado y avisa en qué asiento quedó embarcado', async () => {
    const { app, servicio } = await montar()

    await escribirYEnviar(app, '12', escaneado)

    expect(servicio.embarcar).toHaveBeenCalledWith(12, escaneado)
    expect(app.find('[data-test="embarque-resultado"]').text()).toBe('Embarcó el pasajero del asiento 14.')
  })

  it('muestra por qué se rechazó el boleto', async () => {
    const { app } = await montar(async () => {
      throw new EmbarqueRechazadoError('boleto-usado')
    })

    await escribirYEnviar(app, '12', escaneado)

    expect(app.find('[role="alert"]').text()).toBe('Este boleto ya se usó.')
    expect(app.find('[data-test="embarque-resultado"]').exists()).toBe(false)
  })

  it('no llama a la API si faltan datos', async () => {
    const { app, servicio } = await montar()

    await escribirYEnviar(app, '', '')

    expect(servicio.embarcar).not.toHaveBeenCalled()
    expect(app.find('[role="alert"]').exists()).toBe(true)
  })
})
describe('VistaEmbarque con el lector de QR', () => {
  it('explica que el código se escanea y no acepta más de lo que cabe en un QR', async () => {
    const { app } = await montar()

    expect(app.text()).toContain('Escanea el QR del boleto con el lector')
    expect(app.text()).not.toContain('7:14')
    expect(app.find('[data-test="codigo"]').attributes('maxlength')).toBe('256')
  })

  it.each([
    ['embarca', async () => undefined],
    [
      'rechaza',
      async () => {
        throw new EmbarqueRechazadoError('boleto-usado')
      },
    ],
  ])('cuando %s, deja el cursor en el código para el siguiente escaneo', async (_caso, embarcar) => {
    const { app } = await montar(embarcar)

    await escribirYEnviar(app, '12', escaneado)

    expect(document.activeElement).toBe(app.find('[data-test="codigo"]').element)
  })
})
