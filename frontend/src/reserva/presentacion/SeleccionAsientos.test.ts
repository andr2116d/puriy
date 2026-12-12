import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia } from 'pinia'

import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import type { Reserva } from '../aplicacion/reserva'
import { ReservaRechazadaError } from '../dominio/errores'
import type { Asiento, TramoDeSalida } from '../dominio/mapa'
import type { Oyente } from '../aplicacion/puertos'
import { llaveReserva } from './llaveReserva'
import SeleccionAsientos from './SeleccionAsientos.vue'

const asiento = (numero: number, cambios: Partial<Asiento> = {}): Asiento => ({
  numero,
  piso: 1,
  fila: numero,
  columna: 1,
  tipoAsiento: 'Cama 160°',
  preferencial: false,
  precioCentimos: 4500,
  estado: 'libre',
  ...cambios,
})

// Un bus falso que cambia como la API: apartar y soltar se ven en el mapa siguiente.
function busFalso(inicial: Asiento[]) {
  let asientos = inicial
  const marcar = (numero: number, estado: Asiento['estado']) =>
    (asientos = asientos.map((a) => (a.numero === numero ? { ...a, estado } : a)))
  const enVivo: { oyente?: Oyente } = {}
  return {
    marcar,
    enVivo,
    reserva: {
      mapa: vi.fn<Reserva['mapa']>(async () => asientos),
      compraEnCurso: vi.fn<Reserva['compraEnCurso']>(async () => null),
      apartar: vi.fn<Reserva['apartar']>(async (_viaje, numero) => {
        marcar(numero, 'tuyo')
        return { id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 600, asientos: [numero] }
      }),
      guardarViajeros: vi.fn<Reserva['guardarViajeros']>(),
      resumenPago: vi.fn<Reserva['resumenPago']>(),
      pagar: vi.fn<Reserva['pagar']>(),
      entregar: async <T>(_viaje: TramoDeSalida, operacion: (compra: string) => Promise<T>) => operacion('c-1'),
      soltar: vi.fn<Reserva['soltar']>(async (_viaje, numero) => void marcar(numero, 'libre')),
      escuchar: vi.fn<Reserva['escuchar']>(async (_viaje, oyente) => {
        enVivo.oyente = oyente
        return () => {}
      }),
    },
  }
}

async function montar(reserva: Reserva, tipoAsiento?: string) {
  const vista = mount(SeleccionAsientos, {
    props: { viaje: { salidaId: 7, origen: 1, destino: 2 }, ...(tipoAsiento ? { tipoAsiento } : {}) },
    global: {
      plugins: [createPinia()],
      provide: { [llaveReserva as symbol]: reserva, [llaveAcceso as symbol]: {} },
    },
  })
  await flushPromises()
  return vista
}

const boton = (vista: Awaited<ReturnType<typeof montar>>, numero: number) => vista.get(`[data-test="asiento-${numero}"]`)
const texto = (vista: Awaited<ReturnType<typeof montar>>) => vista.text().replace(/\s+/g, ' ')

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('SeleccionAsientos', () => {
  it('muestra el estado de cada asiento y deja elegir solo los libres', async () => {
    const { reserva } = busFalso([asiento(1), asiento(2, { estado: 'vendido' }), asiento(3, { estado: 'apartado' })])

    const vista = await montar(reserva)

    expect(boton(vista, 1).attributes('aria-label')?.replace(/\s+/g, ' ')).toBe('Asiento 1, Cama 160°, S/ 45.00, libre')
    expect(boton(vista, 2).attributes('disabled')).toBeDefined()
    expect(boton(vista, 3).attributes('aria-label')).toContain('apartado por otra persona')
  })

  it('se abre en el piso del servicio elegido', async () => {
    const { reserva } = busFalso([asiento(1), asiento(21, { piso: 2, tipoAsiento: 'Semicama 140°' })])

    const vista = await montar(reserva, 'Semicama 140°')

    expect(vista.find('[data-test="asiento-21"]').exists()).toBe(true)
  })

  it('al elegir un asiento muestra el total y cuenta los 10 minutos', async () => {
    const { reserva } = busFalso([asiento(1)])
    const vista = await montar(reserva)

    await boton(vista, 1).trigger('click')
    await flushPromises()
    await vi.advanceTimersByTimeAsync(1000)

    expect(reserva.apartar).toHaveBeenCalledWith({ salidaId: 7, origen: 1, destino: 2 }, 1, false)
    expect(texto(vista)).toContain('09:59')
    expect(texto(vista)).toContain('Total S/ 45.00')
  })

  it('suelta el asiento al elegirlo otra vez', async () => {
    const { reserva } = busFalso([asiento(1, { estado: 'tuyo' })])
    const vista = await montar(reserva)

    await boton(vista, 1).trigger('click')
    await flushPromises()

    expect(reserva.soltar).toHaveBeenCalledWith({ salidaId: 7, origen: 1, destino: 2 }, 1, 0)
  })

  it('pide confirmar que el pasajero necesita un asiento preferencial', async () => {
    const { reserva } = busFalso([asiento(1, { preferencial: true })])
    const vista = await montar(reserva)

    await boton(vista, 1).trigger('click')
    expect(reserva.apartar).not.toHaveBeenCalled()
    expect(texto(vista)).toContain('personas con discapacidad, mujeres embarazadas y adultos mayores')
    await vista.get('[data-test="confirmar-preferencial"]').trigger('click')
    await flushPromises()

    expect(reserva.apartar).toHaveBeenCalledWith(expect.anything(), 1, true)
  })

  it('avisa si otra persona tomó el asiento y actualiza el mapa', async () => {
    const bus = busFalso([asiento(1)])
    bus.reserva.apartar.mockImplementation(async () => {
      bus.marcar(1, 'apartado')
      throw new ReservaRechazadaError('asiento-ocupado', 'Ese asiento acaba de ocuparse. Elige otro.')
    })
    const vista = await montar(bus.reserva)

    await boton(vista, 1).trigger('click')
    await flushPromises()

    expect(vista.get('[role="alert"]').text()).toBe('Ese asiento acaba de ocuparse. Elige otro.')
    expect(boton(vista, 1).attributes('disabled')).toBeDefined()
  })

  it('al vencer los 10 minutos avisa y vuelve a mostrar el mapa', async () => {
    const bus = busFalso([asiento(1, { estado: 'tuyo' })])
    bus.reserva.compraEnCurso.mockResolvedValue({ id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 2, asientos: [1] })
    const vista = await montar(bus.reserva)
    bus.marcar(1, 'libre')

    await vi.advanceTimersByTimeAsync(2000)

    expect(texto(vista)).toContain('tus asientos se liberaron')
    expect(boton(vista, 1).attributes('aria-label')).toContain('libre')
  })

  it('actualiza el mapa solo cada 5 segundos', async () => {
    const bus = busFalso([asiento(1)])
    const vista = await montar(bus.reserva)
    bus.marcar(1, 'vendido')

    await vi.advanceTimersByTimeAsync(5000)

    expect(boton(vista, 1).attributes('aria-label')).toContain('vendido')
  })

  it('en vivo muestra el cambio apenas llega el aviso', async () => {
    const bus = busFalso([asiento(1)])
    const vista = await montar(bus.reserva)
    bus.enVivo.oyente?.conectar()
    await flushPromises()
    bus.marcar(1, 'apartado')

    bus.enVivo.oyente?.cambiar()
    await vi.advanceTimersByTimeAsync(300)

    expect(boton(vista, 1).attributes('aria-label')).toContain('apartado por otra persona')
    expect(texto(vista)).toContain('Mapa en vivo')
  })

  it('en vivo consulta menos, y vuelve a consultar seguido si se corta', async () => {
    const bus = busFalso([asiento(1)])
    await montar(bus.reserva)
    bus.enVivo.oyente?.conectar()
    await flushPromises()
    bus.reserva.mapa.mockClear()

    await vi.advanceTimersByTimeAsync(25000)
    expect(bus.reserva.mapa).not.toHaveBeenCalled()

    bus.enVivo.oyente?.cortarse()
    await vi.advanceTimersByTimeAsync(5000)
    expect(bus.reserva.mapa).toHaveBeenCalledOnce()
  })

  it('deja volver a intentar si el mapa no carga', async () => {
    const { reserva } = busFalso([asiento(1)])
    reserva.mapa.mockRejectedValueOnce(new Error('sin red'))
    const vista = await montar(reserva)

    await vista.get('[data-test="reintentar"]').trigger('click')
    await flushPromises()

    expect(vista.find('[data-test="asiento-1"]').exists()).toBe(true)
  })
})
