import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import type { Reserva } from '../../reserva/aplicacion/reserva'
import { llaveReserva } from '../../reserva/presentacion/llaveReserva'
import { crearRuteador } from '../../router'
import type { Busqueda } from '../aplicacion/busqueda'
import { BusquedaRechazadaError } from '../dominio/errores'
import type { DetalleViaje, ServicioDelViaje } from '../dominio/servicio'
import type { Viaje } from '../dominio/viaje'
import { llaveBusqueda } from './llaveBusqueda'

const sale = new Date('2026-12-11T20:00:00-05:00')
const llega = new Date('2026-12-12T00:00:00-05:00')

function servicio(tipoAsiento: string, precioCentimos: number, asientosLibres: number, pisos = [1]): ServicioDelViaje {
  return { tipoAsiento, pisos, precioCentimos, asientosLibres, agotado: asientosLibres === 0 }
}

function detalle(servicios: ServicioDelViaje[]): DetalleViaje {
  return {
    salidaId: 7,
    sube: { orden: 2, ciudad: 'Trujillo', terminal: 'Terminal Trujillo', hora: sale },
    baja: { orden: 3, ciudad: 'Chiclayo', terminal: 'Terminal Chiclayo', hora: llega },
    duracionMinutos: 240,
    comodidades: ['wifi', 'baño', 'cargador USB', 'aire acondicionado'],
    servicios,
  }
}

const normal = detalle([servicio('Cama 140°', 3400, 0, [2]), servicio('Cama 160°', 4500, 11)])

function viaje(servicios: Viaje['servicios']): Viaje {
  return {
    salidaId: 7,
    sube: normal.sube,
    baja: normal.baja,
    duracionMinutos: 240,
    precioDesdeCentimos: Math.min(...servicios.map((s) => s.precioCentimos)),
    servicios,
    asientosLibres: 11,
  }
}

function busquedaCon(cambios: Partial<Busqueda> = {}): Busqueda {
  return {
    buscar: vi.fn<Busqueda['buscar']>(async () => ({ ida: { viajes: [viaje([{ tipoAsiento: 'Cama 160°', precioCentimos: 4500 }])], conexiones: [] } })),
    ciudades: vi.fn<Busqueda['ciudades']>(async () => ['Chiclayo', 'Lima', 'Trujillo']),
    servicios: vi.fn<Busqueda['servicios']>(async () => normal),
    hoy: () => '2026-12-09',
    ...cambios,
  }
}

const acceso = { sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => null) } as unknown as Acceso
const busquedaDeIda = 'origen=Trujillo&destino=Chiclayo&fecha=2026-12-11'
const deIda = `/viajes/7?${busquedaDeIda}&tramo=ida&sube=2&baja=3`

// Estas pruebas llegan hasta la pantalla de asientos, que pide el mapa al abrirse.
const reserva: Reserva = {
  mapa: async () => [],
  compraEnCurso: async () => null,
  apartar: async () => ({ id: 'c-1', segundosRestantes: 600, asientos: [] }),
  soltar: async () => {},
  escuchar: async () => () => {},
}

async function montar(ruta: string, busqueda: Busqueda) {
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push(ruta)
  const app = mount(App, {
    global: {
      plugins: [ruteador, createPinia()],
      provide: { [llaveAcceso as symbol]: acceso, [llaveBusqueda as symbol]: busqueda, [llaveReserva as symbol]: reserva },
    },
    attachTo: document.body,
  })
  await flushPromises()
  return { app, ruteador }
}

const sinEspacios = (texto: string) => texto.replace(/\s+/g, ' ')

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('VistaViaje', () => {
  it('pide los servicios del tramo y muestra tipo, piso, precio, asientos libres y equipaje', async () => {
    const busqueda = busquedaCon()

    const { app } = await montar(deIda, busqueda)

    expect(busqueda.servicios).toHaveBeenCalledWith(7, 2, 3)
    const cama = sinEspacios(app.get('[data-servicio="Cama 160°"]').text())
    expect(cama).toContain('Cama 160°')
    expect(cama).toContain('Piso 1')
    expect(cama).toContain('S/ 45.00')
    expect(cama).toContain('11 asientos libres')
    expect(sinEspacios(app.text())).toContain('20 kg en bodega')
    expect(sinEspacios(app.text())).toContain('5 kg de mano')
  })

  it('muestra las comodidades con ícono y texto, también las que no reconoce', async () => {
    const { app } = await montar(deIda, busquedaCon())

    const comodidades = app.findAll('[data-comodidad]').map((c) => [c.attributes('data-comodidad'), c.text()])

    expect(comodidades).toEqual([
      ['wifi', 'Wi-Fi'],
      ['bano', 'Baño'],
      ['enchufes', 'Cargador USB'],
      ['otra', 'Aire acondicionado'],
    ])
    expect(app.findAll('[data-comodidad] svg')).toHaveLength(4)
  })

  it('CP01: un servicio sin asientos libres en el tramo sale «Agotado» y no se puede elegir', async () => {
    const { app } = await montar(deIda, busquedaCon())

    const agotado = app.get('[data-servicio="Cama 140°"]')

    expect(agotado.text()).toContain('Agotado')
    expect(agotado.get('button').attributes('disabled')).toBeDefined()
    expect(app.get('[data-servicio="Cama 160°"] button').attributes('disabled')).toBeUndefined()
  })

  it('CP02: si la tarifa subió después de buscar, muestra el precio nuevo antes de los asientos', async () => {
    const busqueda = busquedaCon({ servicios: vi.fn<Busqueda['servicios']>(async () => detalle([servicio('Cama 160°', 5000, 11)])) })
    const { app, ruteador } = await montar(`/viajes?${busquedaDeIda}`, busqueda)

    await app.get('[data-salida="7"] a').trigger('click')

    await vi.waitFor(() => expect(app.find('[data-servicio="Cama 160°"]').exists()).toBe(true))
    expect(ruteador.currentRoute.value.name).toBe('viaje')
    const cama = sinEspacios(app.get('[data-servicio="Cama 160°"]').text())
    expect(cama).toContain('S/ 50.00')
    expect(sinEspacios(app.get('[data-test="precio-cambio"]').text())).toContain('Cama 160° subió de S/ 45.00 a S/ 50.00')
  })

  it('vuelve a leer el precio al elegir y, si cambió, lo muestra antes de seguir', async () => {
    const servicios = vi
      .fn<Busqueda['servicios']>()
      .mockResolvedValueOnce(normal)
      .mockResolvedValue(detalle([servicio('Cama 140°', 3400, 0, [2]), servicio('Cama 160°', 5000, 11)]))
    const { app, ruteador } = await montar(deIda, busquedaCon({ servicios }))

    await app.get('[data-servicio="Cama 160°"] button').trigger('click')
    await flushPromises()

    expect(servicios).toHaveBeenCalledTimes(2)
    expect(ruteador.currentRoute.value.name).toBe('viaje')
    expect(sinEspacios(app.get('[role="alert"]').text())).toContain('S/ 50.00')

    await app.get('[data-servicio="Cama 160°"] button').trigger('click')
    await flushPromises()

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('asientos'))
  })

  it('al elegir un servicio de un viaje solo de ida va a su mapa de asientos', async () => {
    const { app, ruteador } = await montar(deIda, busquedaCon())

    await app.get('[data-servicio="Cama 160°"] button').trigger('click')
    await flushPromises()

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('asientos'))
    expect(ruteador.currentRoute.value.params.salida).toBe('7')
    expect(ruteador.currentRoute.value.query).toMatchObject({ sube: '2', baja: '3', elegido: 'Cama 160°', origen: 'Trujillo' })
  })

  it('en ida y vuelta, elegir la ida vuelve a los resultados para elegir la vuelta', async () => {
    const { app, ruteador } = await montar(`/viajes/7?${busquedaDeIda}&regreso=2026-12-14&tramo=ida&sube=2&baja=3`, busquedaCon())

    await app.get('[data-servicio="Cama 160°"] button').trigger('click')

    await vi.waitFor(() => expect(ruteador.currentRoute.value.name).toBe('viajes'))
    expect(ruteador.currentRoute.value.query).toEqual({
      origen: 'Trujillo',
      destino: 'Chiclayo',
      fecha: '2026-12-11',
      regreso: '2026-12-14',
      ida: '7-2-3',
      ida_servicio: 'Cama 160°',
    })
  })

  it('si el viaje ya no se vende, lo explica y deja volver a los resultados', async () => {
    const busqueda = busquedaCon({
      servicios: vi.fn<Busqueda['servicios']>(async () => {
        throw new BusquedaRechazadaError('Este viaje ya no está a la venta. Elige otro horario.')
      }),
    })

    const { app } = await montar(deIda, busqueda)

    expect(app.get('[role="alert"]').text()).toBe('Este viaje ya no está a la venta. Elige otro horario.')
    expect(app.get('[data-test="volver"]').attributes('href')).toBe(`/viajes?${busquedaDeIda}`)
  })

  it('sin el tramo en la dirección no pide nada y avisa', async () => {
    const busqueda = busquedaCon()

    const { app } = await montar(`/viajes/7?${busquedaDeIda}`, busqueda)

    expect(busqueda.servicios).not.toHaveBeenCalled()
    expect(app.get('[role="alert"]').text()).toContain('Vuelve a buscar')
  })

  it('CP04: al entrar a un servicio y volver siguen la ruta, la fecha y los filtros', async () => {
    const busqueda = busquedaCon({
      buscar: vi.fn<Busqueda['buscar']>(async () => ({
        ida: {
          viajes: [viaje([{ tipoAsiento: 'Cama 160°', precioCentimos: 4500 }]), { ...viaje([{ tipoAsiento: 'Semicama', precioCentimos: 3000 }]), salidaId: 8 }],
          conexiones: [],
        },
      })),
    })
    const { app, ruteador } = await montar(`/viajes?${busquedaDeIda}&orden=precio&servicio=Cama%20160%C2%B0`, busqueda)
    expect(app.findAll('[data-salida]')).toHaveLength(1)

    await app.get('[data-salida="7"] a').trigger('click')
    await vi.waitFor(() => expect(app.find('[data-test="volver"]').exists()).toBe(true))
    await app.get('[data-test="volver"]').trigger('click')
    await vi.waitFor(() => expect(app.find('[data-salida="7"]').exists()).toBe(true))

    expect(ruteador.currentRoute.value.name).toBe('viajes')
    expect(ruteador.currentRoute.value.query).toEqual({
      origen: 'Trujillo',
      destino: 'Chiclayo',
      fecha: '2026-12-11',
      orden: 'precio',
      servicio: 'Cama 160°',
    })
    expect(app.findAll('[data-salida]').map((t) => t.attributes('data-salida'))).toEqual(['7'])
    expect((app.get('input[value="Cama 160°"]').element as HTMLInputElement).checked).toBe(true)
  })
})
