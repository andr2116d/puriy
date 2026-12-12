import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { SinPermisoError } from '../../acceso/dominio/errores'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import { crearRuteador } from '../../router'
import type { Resumen } from '../aplicacion/resumen'
import type { Viajes } from '../aplicacion/viajes'
import type { PaginaDeViajes, Viaje } from '../dominio/viaje'
import type { Persona } from '../../reserva/dominio/viajeros'
import { llavePasajeros } from '../../reserva/presentacion/llavePasajeros'
import { llaveResumen } from './llaveResumen'
import { llaveViajes } from './llaveViajes'

function viaje(codigo: string): Viaje {
  return {
    codigo,
    origen: 'Lima',
    destino: 'Cusco',
    saleEn: new Date('2026-12-12T13:00:00Z'),
    terminal: 'Terminal Plaza Norte',
    asientos: [{ numero: 1, piso: 1, tipo: 'Cama 160°' }],
    totalCentimos: 5000,
    estado: 'pagado',
    documentos: { boletosListos: [], comprobanteListo: false },
  }
}

const sinViajes = async (): Promise<PaginaDeViajes> => ({ viajes: [], hayMas: false })

const sinResumen: Resumen['miResumen'] = async () => ({
  viajes: 0,
  totalCentimos: 0,
  rutaFrecuente: null,
  tipoMasUsado: null,
})

async function montar(
  abrirPanel: Acceso['abrirPanel'] = async () => 'Mis viajes',
  misViajes: Viajes['misViajes'] = sinViajes,
  miResumen: Resumen['miResumen'] = sinResumen,
  frecuentes: () => Promise<Persona[]> = async () => [],
) {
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
  const servicio = { misViajes: vi.fn<Viajes['misViajes']>(misViajes) } as unknown as Viajes
  const servicioResumen = { miResumen: vi.fn<Resumen['miResumen']>(miResumen) } as unknown as Resumen
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push('/mis-viajes')
  const app = mount(App, {
    global: {
      plugins: [ruteador],
      provide: {
        [llaveAcceso as symbol]: acceso,
        [llaveViajes as symbol]: servicio,
        [llaveResumen as symbol]: servicioResumen,
        [llavePasajeros as symbol]: { frecuentes },
      },
    },
  })
  await flushPromises()
  return { app, servicio }
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaMisViajes', () => {
  it('muestra el resumen de los ultimos 12 meses de la pasajera', async () => {
    const { app } = await montar(undefined, undefined, async () => ({
      viajes: 3,
      totalCentimos: 13500,
      rutaFrecuente: { origen: 'Lima', destino: 'Trujillo', veces: 2 },
      tipoMasUsado: 'Cama 160°',
    }))

    expect(app.find('[data-test="resumen-viajes"]').text()).toBe('3')
  })

  it('avisa si el resumen no carga, sin tapar la lista de viajes', async () => {
    const { app } = await montar(
      undefined,
      async () => ({ viajes: [viaje('A1')], hayMas: false }),
      async () => {
        throw new Error('caida')
      },
    )

    expect(app.find('[data-test="resumen-error"]').exists()).toBe(true)
    expect(app.find('[data-test="viaje"]').exists()).toBe(true)
  })

  it('muestra los pasajeros frecuentes con su documento tapado', async () => {
    const ana: Persona = { tipoDocumento: 'DNI', numeroDocumento: '45678912', nombres: 'Ana', apellidos: 'Torres', fechaNacimiento: '1990-03-02' }
    const { app } = await montar(undefined, undefined, undefined, async () => [ana])

    const seccion = app.find('[data-test="pasajeros-frecuentes"]').text()
    expect(seccion).toContain('Ana Torres')
    expect(seccion).toContain('•••• 8912')
    expect(seccion).not.toContain('45678912')
  })

  it('sin pasajeros frecuentes no muestra la sección', async () => {
    const { app } = await montar()

    expect(app.find('[data-test="pasajeros-frecuentes"]').exists()).toBe(false)
  })

  it('un viaje con el pago en revisión no ofrece descargas', async () => {
    const { app } = await montar(undefined, async () => ({ viajes: [{ ...viaje(''), estado: 'en_revision' }], hayMas: false }))

    expect(app.find('[data-test="en-revision"]').exists()).toBe(true)
    expect(app.text()).not.toContain('Comprobante de pago')
  })

  it('recibe a la pasajera con su historial', async () => {
    const { app } = await montar()

    expect(app.find('h1').text()).toBe('Tus próximos buenos recuerdos.')
  })

  it('invita a buscar el primer viaje cuando aún no hay boletos', async () => {
    const { app } = await montar()

    expect(app.text()).toContain('El próximo recuerdo empieza aquí.')
    expect(app.find('[data-test="buscar-pasaje"]').attributes('href')).toBe('/')
  })

  it('marca la pestaña elegida', async () => {
    const { app } = await montar()

    await app.find('[data-test="pestana-anteriores"]').trigger('click')
    await flushPromises()

    expect(app.find('[data-test="pestana-anteriores"]').attributes('aria-pressed')).toBe('true')
    expect(app.find('[data-test="pestana-proximos"]').attributes('aria-pressed')).toBe('false')
  })

  it('no muestra el historial si la API no lo permite', async () => {
    const { app } = await montar(async () => {
      throw new SinPermisoError()
    })

    expect(app.find('[role="alert"]').text()).toBe('Esta sección no es parte de tu panel.')
    expect(app.text()).not.toContain('El próximo recuerdo empieza aquí.')
  })

  it('muestra una tarjeta por cada viaje de la cuenta y no el vacío', async () => {
    const { app, servicio } = await montar(undefined, async () => ({
      viajes: [viaje('ABC123'), viaje('DEF456')],
      hayMas: false,
    }))

    expect(servicio.misViajes).toHaveBeenCalledWith('proximos', 1)
    expect(app.findAll('[data-test="viaje"]')).toHaveLength(2)
    expect(app.text()).toContain('ABC123')
    expect(app.get('[data-test="viaje"]').text()).toContain('Tu boleto se está preparando')
    expect(app.text()).not.toContain('El próximo recuerdo empieza aquí.')
    expect(app.find('[data-test="cargar-mas"]').exists()).toBe(false)
  })

  it('carga la página siguiente y la suma a la lista', async () => {
    const { app, servicio } = await montar(undefined, async (_cuales, pagina) =>
      pagina === 1
        ? { viajes: [viaje('ABC123'), viaje('DEF456')], hayMas: true }
        : { viajes: [viaje('GHI789')], hayMas: false },
    )

    await app.find('[data-test="cargar-mas"]').trigger('click')
    await flushPromises()

    expect(servicio.misViajes).toHaveBeenLastCalledWith('proximos', 2)
    expect(app.findAll('[data-test="viaje"]')).toHaveLength(3)
    expect(app.find('[data-test="cargar-mas"]').exists()).toBe(false)
  })

  it('pide los viajes anteriores al cambiar de pestaña', async () => {
    const { app, servicio } = await montar()

    await app.find('[data-test="pestana-anteriores"]').trigger('click')
    await flushPromises()

    expect(servicio.misViajes).toHaveBeenLastCalledWith('anteriores', 1)
  })

  it('muestra en pantalla el error al pedir los viajes', async () => {
    const { app } = await montar(undefined, async () => {
      throw new SinPermisoError()
    })

    expect(app.find('[role="alert"]').text()).toBe('Esta sección no es parte de tu panel.')
    expect(app.findAll('[data-test="viaje"]')).toHaveLength(0)
  })
})