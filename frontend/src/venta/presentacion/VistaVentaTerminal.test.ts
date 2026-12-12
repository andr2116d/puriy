import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import { ReservaRechazadaError } from '../../reserva/dominio/errores'
import type { Venta } from '../aplicacion/venta'
import type { Caja, Cierre } from '../dominio/caja'
import { llaveVenta } from './llaveVenta'
import { esperaEntreLecturas } from './useCaja'
import VistaVentaTerminal from './VistaVentaTerminal.vue'

const terminal = { id: 3, nombre: 'Terminal Trujillo', ciudad: 'Trujillo' }
const abierta: Caja = {
  terminal,
  inicialCentimos: 10000,
  abiertaEn: new Date('2027-01-10T13:00:00Z'),
  vendido: { efectivo: 30000, tarjeta: 15000, yape: 0, en_linea: 4500 },
  ventas: [
    { codigo: 'K7Q2MP', canal: 'terminal', medio: 'efectivo', montoCentimos: 30000, hechaEn: new Date('2027-01-10T14:00:00Z'), anulada: false },
    { codigo: 'W3X4YZ', canal: 'telefono', medio: 'en_linea', montoCentimos: 4500, hechaEn: new Date('2027-01-10T15:00:00Z'), anulada: true },
  ],
  enlaces: [{ estado: 'pendiente', montoCentimos: 4500, segundosRestantes: 600, direccion: 'https://puriy.pe/pagar/c-1#s' }],
  devoluciones: [],
}
const cierre: Cierre = {
  cerradaEn: new Date('2027-01-10T22:00:00Z'),
  diferenciaCentimos: -500,
  cuentas: [
    { medio: 'efectivo', vendidoCentimos: 30000, devueltoCentimos: 0, esperadoCentimos: 40000, contadoCentimos: 39500, diferenciaCentimos: -500 },
    { medio: 'tarjeta', vendidoCentimos: 15000, devueltoCentimos: 0, esperadoCentimos: 15000, contadoCentimos: 15000, diferenciaCentimos: 0 },
    { medio: 'yape', vendidoCentimos: 0, devueltoCentimos: 0, esperadoCentimos: 0, contadoCentimos: 0, diferenciaCentimos: 0 },
  ],
}

function ventaFalsa(caja: Caja | null) {
  return {
    caja: vi.fn<Venta['caja']>(async () => caja),
    terminales: vi.fn<Venta['terminales']>(async () => [terminal]),
    abrir: vi.fn<Venta['abrir']>(async () => abierta),
    cerrar: vi.fn<Venta['cerrar']>(async () => cierre),
  }
}

async function montar(venta: ReturnType<typeof ventaFalsa>) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'inicio', component: vacia },
      { path: '/iniciar-sesion', name: 'iniciar-sesion', component: vacia },
      { path: '/venta-terminal', name: 'venta-terminal', component: vacia },
    ],
  })
  await ruteador.push('/venta-terminal')
  const vista = mount(VistaVentaTerminal, {
    global: { plugins: [ruteador], provide: { [llaveVenta as symbol]: venta }, stubs: { EncabezadoSitio: true } },
  })
  await flushPromises()
  return { vista, ruteador }
}

type Vista = Awaited<ReturnType<typeof montar>>['vista']
const texto = (vista: Vista, selector: string) => vista.get(selector).text().replace(/\s+/g, ' ')
async function enviar(vista: Vista, formulario: string) {
  await vista.get(`[data-test="${formulario}"]`).trigger('submit')
  await flushPromises()
}

beforeEach(() => vi.useFakeTimers())
enableAutoUnmount(afterEach)
afterEach(() => vi.useRealTimers())

describe('VistaVentaTerminal sin caja abierta', () => {
  it('abre la caja con la terminal y el efectivo inicial', async () => {
    const venta = ventaFalsa(null)
    const { vista } = await montar(venta)

    await vista.get('[data-test="terminal"]').setValue('3')
    await vista.get('[data-test="inicial"]').setValue('100,50')
    await enviar(vista, 'abrir-caja')

    expect(venta.abrir).toHaveBeenCalledWith(3, 10050)
    expect(texto(vista, 'h1')).toBe('Trujillo')
  })

  it('no abre la caja con datos incompletos y dice qué falta', async () => {
    const venta = ventaFalsa(null)
    const { vista } = await montar(venta)

    await vista.get('[data-test="inicial"]').setValue('cien')
    await enviar(vista, 'abrir-caja')

    expect(venta.abrir).not.toHaveBeenCalled()
    expect(vista.text()).toContain('Elige la terminal')
    expect(vista.text()).toContain('Escribe un monto')
  })

  it('muestra por qué no se pudo abrir', async () => {
    const venta = ventaFalsa(null)
    venta.abrir.mockRejectedValue(new ReservaRechazadaError('caja-abierta', 'Ya tienes una caja abierta.'))
    const { vista } = await montar(venta)

    await vista.get('[data-test="terminal"]').setValue('3')
    await vista.get('[data-test="inicial"]').setValue('0')
    await enviar(vista, 'abrir-caja')

    expect(texto(vista, '[role="alert"]')).toBe('Ya tienes una caja abierta.')
  })
})

describe('VistaVentaTerminal con la caja abierta', () => {
  it('muestra lo vendido por medio, las ventas y los enlaces', async () => {
    const { vista } = await montar(ventaFalsa(abierta))

    expect(texto(vista, '[data-test="total-vendido"]')).toBe('S/ 495.00')
    expect(texto(vista, '[data-test="vendido-efectivo"]')).toContain('S/ 300.00')
    const ventas = vista.findAll('[data-test="venta"]').map((fila) => fila.text())
    expect(ventas[0]).toContain('K7Q2MP')
    expect(ventas[1]).toContain('Anulada')
    expect(texto(vista, '[data-test="enlace"]')).toContain('Vence en 10:00')
  })

  it('dice qué efectivo salió por ventas anuladas de otros turnos', async () => {
    const devoluciones = [{ codigo: 'H5J6KL', montoCentimos: 4500, hechaEn: new Date('2027-01-10T16:00:00Z') }]
    const { vista } = await montar(ventaFalsa({ ...abierta, devoluciones }))

    expect(texto(vista, '[data-test="devolucion"]')).toContain('H5J6KL')
    expect(texto(vista, '[data-test="devolucion"]')).toContain('−S/ 45.00')
    expect((await montar(ventaFalsa(abierta))).vista.find('[data-test="devolucion"]').exists()).toBe(false)
  })

  it('el cuadre muestra lo devuelto solo donde hubo', async () => {
    const venta = ventaFalsa(abierta)
    venta.cerrar.mockResolvedValue({ ...cierre, cuentas: cierre.cuentas.map((cuenta, i) => ({ ...cuenta, devueltoCentimos: i === 0 ? 4500 : 0 })) })
    const { vista } = await montar(venta)

    await vista.get('[data-test="ir-a-cerrar"]').trigger('click')
    for (const medio of ['efectivo', 'tarjeta', 'yape']) await vista.get(`[data-test="contado-${medio}"]`).setValue('1')
    await enviar(vista, 'cerrar-caja')

    expect(texto(vista, '[data-test="cuenta-efectivo"]')).toContain('Devuelto de otros turnos −S/ 45.00')
    expect(texto(vista, '[data-test="cuenta-tarjeta"]')).not.toContain('Devuelto')
  })

  it('vuelve a leer la caja mientras un cliente todavía puede pagar', async () => {
    const venta = ventaFalsa(abierta)
    const { vista } = await montar(venta)
    venta.caja.mockResolvedValue({ ...abierta, enlaces: [{ estado: 'pagado', montoCentimos: 4500, segundosRestantes: 0, codigo: 'H5J6KL' }] })

    await vi.advanceTimersByTimeAsync(esperaEntreLecturas)
    expect(texto(vista, '[data-test="enlace"]')).toContain('H5J6KL')

    await vi.advanceTimersByTimeAsync(esperaEntreLecturas * 3)
    expect(venta.caja).toHaveBeenCalledTimes(2)
  })

  it('un enlace deja de poder copiarse cuando vence', async () => {
    const venta = ventaFalsa(abierta)
    const { vista } = await montar(venta)
    venta.caja.mockRejectedValue(new Error('sin conexión'))

    await vi.advanceTimersByTimeAsync(601_000)

    expect(texto(vista, '[data-test="enlace"]')).toContain('Venció sin pagarse')
    expect(vista.find('[data-test="copiar-enlace"]').exists()).toBe(false)
  })

  it('cierra con lo contado y muestra la diferencia de cada medio', async () => {
    const venta = ventaFalsa(abierta)
    const { vista } = await montar(venta)

    await vista.get('[data-test="ir-a-cerrar"]').trigger('click')
    expect(vista.find('[data-test="pendientes"]').exists()).toBe(true)
    await vista.get('[data-test="contado-efectivo"]').setValue('395')
    await vista.get('[data-test="contado-tarjeta"]').setValue('150')
    await vista.get('[data-test="contado-yape"]').setValue('0')
    await enviar(vista, 'cerrar-caja')

    expect(venta.cerrar).toHaveBeenCalledWith({ efectivo: 39500, tarjeta: 15000, yape: 0 })
    expect(texto(vista, '[data-test="cuadre"]')).toBe('Faltan S/ 5.00.')
    expect(texto(vista, '[data-test="cuenta-efectivo"]')).toContain('Faltan S/ 5.00')
    expect(texto(vista, '[data-test="cuenta-tarjeta"]')).toContain('Cuadra')
  })

  it('no cierra si falta contar un medio', async () => {
    const venta = ventaFalsa(abierta)
    const { vista } = await montar(venta)

    await vista.get('[data-test="ir-a-cerrar"]').trigger('click')
    await vista.get('[data-test="contado-efectivo"]').setValue('395')
    await enviar(vista, 'cerrar-caja')

    expect(venta.cerrar).not.toHaveBeenCalled()
    expect(vista.text()).toContain('Escribe el monto, aunque sea 0.')
  })

  it('un sobrante que tapa un faltante no se muestra como caja cuadrada', async () => {
    const venta = ventaFalsa(abierta)
    const cuentas = cierre.cuentas.map((cuenta, i) => ({ ...cuenta, diferenciaCentimos: [-500, 500, 0][i] ?? 0 }))
    venta.cerrar.mockResolvedValue({ ...cierre, diferenciaCentimos: 0, cuentas })
    const { vista } = await montar(venta)

    await vista.get('[data-test="ir-a-cerrar"]').trigger('click')
    for (const medio of ['efectivo', 'tarjeta', 'yape']) await vista.get(`[data-test="contado-${medio}"]`).setValue('1')
    await enviar(vista, 'cerrar-caja')

    expect(texto(vista, '[data-test="cuadre"]')).toBe('Revisa tu caja.')
  })
})

describe('VistaVentaTerminal cuando algo falla', () => {
  it('deja volver a intentar si no hay conexión', async () => {
    const venta = ventaFalsa(abierta)
    venta.caja.mockRejectedValueOnce(new Error('sin conexión'))
    const { vista } = await montar(venta)

    await vista.get('[data-test="reintentar"]').trigger('click')
    await flushPromises()

    expect(texto(vista, 'h1')).toBe('Trujillo')
  })

  it('pide iniciar sesión de nuevo si la sesión terminó', async () => {
    const venta = ventaFalsa(abierta)
    venta.caja.mockRejectedValue(new SesionVencidaError())
    const { ruteador } = await montar(venta)

    expect(ruteador.currentRoute.value.fullPath).toBe('/iniciar-sesion?volver=/venta-terminal')
  })
})
