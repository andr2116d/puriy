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
import type { FichaDelViaje } from '../dominio/ficha'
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
    ficha: vi.fn<Busqueda['ficha']>(async () => ficha),
    hoy: () => '2026-12-09',
    ...cambios,
  }
}

const origenFotos = 'https://d123.cloudfront.net/fotos'

const ficha: FichaDelViaje = {
  salidaId: 7,
  recorrido: ['Lima', 'Trujillo', 'Chiclayo', 'Piura'].map((ciudad, indice) => ({
    orden: indice + 1,
    ciudad,
    terminal: `Terminal ${ciudad}`,
    hora: new Date(sale.getTime() + (indice - 1) * 4 * 3_600_000),
    sube: ciudad === 'Trujillo',
    baja: ciudad === 'Chiclayo',
  })),
  embarque: { nombre: 'Terminal Trujillo', ciudad: 'Trujillo', direccion: 'Av. España 2650', referencia: 'Frente al óvalo' },
  presentarse: new Date('2026-12-11T19:30:00-05:00'),
  pisos: [
    { numero: 1, tipoAsiento: 'Cama 160°', asientos: 12 },
    { numero: 2, tipoAsiento: 'Cama 140°', asientos: 40 },
  ],
  fotos: [{ versiones: [{ ancho: 400, url: `${origenFotos}/400/buses/1/a.jpg` }, { ancho: 800, url: `${origenFotos}/800/buses/1/a.jpg` }] }],
}

const acceso = { sesionVigente: vi.fn<Acceso['sesionVigente']>(async () => null) } as unknown as Acceso
const busquedaDeIda = 'origen=Trujillo&destino=Chiclayo&fecha=2026-12-11'
const deIda = `/viajes/7?${busquedaDeIda}&tramo=ida&sube=2&baja=3`

// Estas pruebas llegan hasta la pantalla de asientos, que pide el mapa al abrirse.
const reserva: Reserva = {
  mapa: async () => [],
  compraEnCurso: async () => null,
  apartar: async () => ({ id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 600, asientos: [] }),
  soltar: async () => {},
  guardarViajeros: async () => {},
  resumenPago: async () => ({ estado: 'pendiente', totalCentimos: 0, asientos: [] }),
  entregar: async (_viaje, operacion) => operacion('c-1'),
  pagar: async () => ({ estado: 'pendiente', totalCentimos: 0, asientos: [] }),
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

  it('un servicio sin asientos libres en el tramo sale «Agotado» y no se puede elegir', async () => {
    const { app } = await montar(deIda, busquedaCon())

    const agotado = app.get('[data-servicio="Cama 140°"]')

    expect(agotado.text()).toContain('Agotado')
    expect(agotado.get('button').attributes('disabled')).toBeDefined()
    expect(app.get('[data-servicio="Cama 160°"] button').attributes('disabled')).toBeUndefined()
  })

  it('si la tarifa subió después de buscar, muestra el precio nuevo antes de los asientos', async () => {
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

  it('al entrar a un servicio y volver siguen la ruta, la fecha y los filtros', async () => {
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

describe('VistaViaje con la ficha del bus y del viaje', () => {
  it('pide la ficha del mismo tramo y muestra el recorrido, la terminal, los pisos y las fotos', async () => {
    const busqueda = busquedaCon()

    const { app } = await montar(deIda, busqueda)

    expect(busqueda.ficha).toHaveBeenCalledWith(7, 2, 3)
    expect(app.get('[data-etapa="sube"]').text()).toContain('Subes aquí')
    expect(app.get('[data-etapa="baja"]').text()).toContain('Bajas aquí')
    expect(sinEspacios(app.get('[data-test="presentarse"]').text())).toContain('Preséntate a las 19:30')
    expect(app.get('[data-test="mapa"]').attributes('href')).toContain('Av.+Espa%C3%B1a+2650%2C+Trujillo')
    expect(app.get('[data-test="cuantos"]').text()).toBe('Bus de 2 pisos')
    expect(app.get('img[srcset]').attributes('srcset')).toContain('/800/buses/1/a.jpg 800w')
  })

  it('explica el equipaje, los asientos preferenciales y la política antes de elegir asientos', async () => {
    const { app } = await montar(deIda, busquedaCon())

    const texto = sinEspacios(app.text())
    expect(texto).toContain('No puedes llevar')
    expect(texto).toContain('El exceso se paga en la terminal')
    expect(texto).toContain('Asientos preferenciales')
    expect(texto).toContain('Postergar o cambiar de nombre')
  })

  it('pide la ficha y los servicios a la vez', async () => {
    const busqueda = busquedaCon({ servicios: vi.fn<Busqueda['servicios']>(() => new Promise(() => {})) })

    await montar(deIda, busqueda)

    expect(busqueda.ficha).toHaveBeenCalledWith(7, 2, 3)
  })

  it('si la ficha no carga, igual se puede elegir un servicio y reintentar la ficha', async () => {
    const fichaQueFalla = vi.fn<Busqueda['ficha']>().mockRejectedValueOnce(new Error('sin red')).mockResolvedValue(ficha)
    const { app } = await montar(deIda, busquedaCon({ ficha: fichaQueFalla }))

    expect(app.find('[data-servicio="Cama 160°"]').exists()).toBe(true)
    expect(app.get('[data-test="ficha-error"]').text()).toContain('No pudimos cargar el recorrido')

    await app.get('[data-test="ficha-reintentar"]').trigger('click')
    await flushPromises()

    expect(fichaQueFalla).toHaveBeenCalledTimes(2)
    expect(app.find('[data-test="ficha-error"]').exists()).toBe(false)
    expect(app.get('[data-etapa="sube"]').text()).toContain('Trujillo')
  })

  it('sin el tramo en la dirección tampoco pide la ficha', async () => {
    const busqueda = busquedaCon()

    await montar(`/viajes/7?${busquedaDeIda}&tramo=ida`, busqueda)

    expect(busqueda.ficha).not.toHaveBeenCalled()
  })
})

describe('VistaViaje mientras carga la ficha', () => {
  it('reserva el espacio de la ficha sin que un lector de pantalla lea el relleno', async () => {
    const { app } = await montar(deIda, busquedaCon({ ficha: vi.fn<Busqueda['ficha']>(() => new Promise(() => {})) }))

    const cargando = app.get('[data-test="ficha-cargando"]')
    expect(cargando.attributes('aria-busy')).toBe('true')
    expect(cargando.attributes('aria-hidden')).toBe('true')
    expect(cargando.attributes('inert')).toBeDefined()
    expect(app.text()).toContain('Cargando el recorrido y las fotos del bus…')
  })
})
