import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory } from 'vue-router'

import App from '../../App.vue'
import type { Acceso } from '../../acceso/aplicacion/acceso'
import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import type { Reserva } from '../../reserva/aplicacion/reserva'
import { llavePasajeros } from '../../reserva/presentacion/llavePasajeros'
import { llaveReserva } from '../../reserva/presentacion/llaveReserva'
import { crearRuteador } from '../../router'
import type { Busqueda } from '../aplicacion/busqueda'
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
    ficha: vi.fn<Busqueda['ficha']>(),
    hoy: () => '2026-12-09',
    ...cambios,
  }
}

const acceso = { sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => null) } as unknown as Acceso
const reserva = {
  mapa: vi.fn<Reserva['mapa']>(async () => []),
  compraEnCurso: vi.fn<Reserva['compraEnCurso']>(async () => null),
  apartar: vi.fn<Reserva['apartar']>(),
  soltar: vi.fn<Reserva['soltar']>(),
  guardarViajeros: vi.fn<Reserva['guardarViajeros']>(),
  resumenPago: vi.fn<Reserva['resumenPago']>(),
  pagar: vi.fn<Reserva['pagar']>(),
  escuchar: vi.fn<Reserva['escuchar']>(async () => () => {}),
}
const busquedaDeIda = 'origen=Trujillo&destino=Chiclayo&fecha=2026-12-11'

async function montar(ruta: string, busqueda: Busqueda) {
  const ruteador = crearRuteador({ acceso, historial: createMemoryHistory() })
  await ruteador.push(ruta)
  const app = mount(App, {
    global: {
      plugins: [ruteador, createPinia()],
      provide: { [llaveAcceso as symbol]: acceso, [llaveBusqueda as symbol]: busqueda, [llavePasajeros as symbol]: { frecuentes: async () => [] }, [llaveReserva as symbol]: reserva },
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

const vuelta = detalle([servicio('Cama 160°', 5000, 9)])
const deIdaYVuelta = `origen=Trujillo&destino=Chiclayo&fecha=2026-12-11&regreso=2026-12-14`

describe('VistaAsientos', () => {
  it('muestra el servicio elegido con su precio vigente', async () => {
    const busqueda = busquedaCon()

    const { app } = await montar(`/viajes/7/asientos?${busquedaDeIda}&tramo=ida&sube=2&baja=3&elegido=Cama%20160%C2%B0`, busqueda)

    expect(busqueda.servicios).toHaveBeenCalledWith(7, 2, 3)
    const resumen = sinEspacios(app.get('[data-test="eleccion"]').text())
    expect(resumen).toContain('Cama 160°')
    expect(resumen).toContain('Trujillo')
    expect(sinEspacios(app.get('[data-test="total"]').text())).toContain('S/ 45.00')
  })

  it('en ida y vuelta el total suma la ida de S/ 45.00 y la vuelta de S/ 50.00', async () => {
    const servicios = vi.fn<Busqueda['servicios']>(async (salidaId) => (salidaId === 7 ? normal : { ...vuelta, salidaId: 9 }))

    const { app } = await montar(
      `/viajes/9/asientos?${deIdaYVuelta}&ida=7-2-3&ida_servicio=Cama%20160%C2%B0&tramo=vuelta&sube=2&baja=3&elegido=Cama%20160%C2%B0`,
      busquedaCon({ servicios }),
    )

    expect(servicios).toHaveBeenCalledWith(7, 2, 3)
    expect(servicios).toHaveBeenCalledWith(9, 2, 3)
    expect(app.findAll('[data-test="eleccion"]')).toHaveLength(2)
    expect(sinEspacios(app.get('[data-test="total"]').text())).toContain('S/ 95.00')
  })

  it('si el servicio se agotó mientras tanto, lo dice y no muestra total', async () => {
    const { app } = await montar(`/viajes/7/asientos?${busquedaDeIda}&tramo=ida&sube=2&baja=3&elegido=Cama%20140%C2%B0`, busquedaCon())

    expect(app.get('[role="alert"]').text()).toContain('Cama 140° ya no tiene asientos libres')
    expect(app.find('[data-test="total"]').exists()).toBe(false)
  })

  it('en ida y vuelta muestra el mapa de cada tramo', async () => {
    reserva.mapa.mockClear()

    await montar(
      `/viajes/9/asientos?${deIdaYVuelta}&ida=7-2-3&ida_servicio=Cama%20160%C2%B0&tramo=vuelta&sube=1&baja=2&elegido=Cama%20160%C2%B0`,
      busquedaCon(),
    )

    expect(reserva.mapa.mock.calls.map(([viaje]) => viaje)).toEqual([
      { salidaId: 7, origen: 2, destino: 3 },
      { salidaId: 9, origen: 1, destino: 2 },
    ])
  })

  it('continúa con los datos solo cuando hay un asiento elegido', async () => {
    const ruta = `/viajes/7/asientos?${busquedaDeIda}&tramo=ida&sube=2&baja=3&elegido=Cama%20160%C2%B0`
    const sin = await montar(ruta, busquedaCon())
    expect(sin.app.find('[data-test="continuar"]').exists()).toBe(false)
    sin.app.unmount()
    reserva.mapa.mockResolvedValueOnce([
      { numero: 3, piso: 1, fila: 1, columna: 1, tipoAsiento: 'Cama 160°', preferencial: false, precioCentimos: 4500, estado: 'tuyo' },
    ])

    const con = await montar(ruta, busquedaCon())
    await con.app.get('[data-test="continuar"]').trigger('click')

    // La página siguiente se carga al navegar.
    await vi.waitFor(() => expect(con.ruteador.currentRoute.value.name).toBe('pasajeros'))
    expect(con.ruteador.currentRoute.value.query.elegido).toBe('Cama 160°')
  })

  it('deja volver al viaje para elegir otro servicio', async () => {
    const { app } = await montar(`/viajes/7/asientos?${busquedaDeIda}&tramo=ida&sube=2&baja=3&elegido=Cama%20160%C2%B0`, busquedaCon())

    expect(app.get('[data-test="volver"]').attributes('href')).toBe(`/viajes/7?${busquedaDeIda}&tramo=ida&sube=2&baja=3`)
  })
})
