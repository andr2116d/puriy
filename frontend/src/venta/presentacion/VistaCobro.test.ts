import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { enableAutoUnmount, flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { createMemoryHistory, createRouter } from 'vue-router'

import type { Consultas } from '../../reserva/aplicacion/consultas'
import type { Reserva } from '../../reserva/aplicacion/reserva'
import { ReservaRechazadaError } from '../../reserva/dominio/errores'
import type { Pago } from '../../reserva/dominio/pago'
import { useBorradorStore } from '../../reserva/presentacion/borradorStore'
import { llaveConsultas } from '../../reserva/presentacion/llaveConsultas'
import { llaveReserva } from '../../reserva/presentacion/llaveReserva'
import type { Venta } from '../aplicacion/venta'
import { llaveVenta } from './llaveVenta'
import VistaCobro from './VistaCobro.vue'

const viaje = { salidaId: 7, origen: 1, destino: 2 }
const porPagar: Pago = { estado: 'pendiente', totalCentimos: 9000, asientos: [{ numero: 3, precioCentimos: 9000 }] }
const soloIda = '/viajes/7/cobro?tramo=ida&sube=1&baja=2'

function servicios() {
  const reserva = {
    compraEnCurso: vi.fn<Reserva['compraEnCurso']>(async () => ({ id: 'c-1', viaje, segundosRestantes: 600, asientos: [3] })),
    resumenPago: vi.fn<Reserva['resumenPago']>(async () => porPagar),
    pagar: vi.fn<Reserva['pagar']>(),
  }
  const venta = {
    vender: vi.fn<Venta['vender']>(async () => ({ ...porPagar, estado: 'aprobado', codigo: 'K7Q2MP' })),
    enlazar: vi.fn<Venta['enlazar']>(async () => ({ direccion: 'https://puriy.pe/pagar/c-1#s', segundosRestantes: 900, correoEnviado: true })),
  }
  const consultas = {
    buscarCompra: vi.fn<Consultas['buscarCompra']>(async ({ codigo }) => ({
      codigo,
      origen: 'Lima',
      destino: 'Trujillo',
      saleEn: new Date('2027-01-10T13:00:00Z'),
      asientos: [3],
      totalCentimos: 9000,
      anulada: false,
      documentos: { boletosListos: [3], comprobanteListo: true },
    })),
    descargar: vi.fn<Consultas['descargar']>(async () => 'https://bucket/boleto.pdf'),
  }
  return { reserva, venta, consultas }
}

async function montar({ reserva, venta, consultas }: ReturnType<typeof servicios>, direccion = soloIda) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'inicio', component: vacia },
      { path: '/venta-terminal', name: 'venta-terminal', component: vacia },
      { path: '/viajes/:salida/pasajeros', name: 'pasajeros', component: vacia },
      { path: '/viajes/:salida/cobro', name: 'cobro', component: vacia },
    ],
  })
  await ruteador.push(direccion)
  const vista = mount(VistaCobro, {
    global: {
      plugins: [ruteador],
      provide: { [llaveReserva as symbol]: reserva, [llaveVenta as symbol]: venta, [llaveConsultas as symbol]: consultas },
      stubs: { EncabezadoSitio: true },
    },
  })
  await flushPromises()
  return vista
}

type Vista = Awaited<ReturnType<typeof montar>>
async function registrar(vista: Vista) {
  await vista.get('[data-test="cobro"]').trigger('submit')
  await flushPromises()
}
const texto = (vista: Vista, selector: string) => vista.get(selector).text().replace(/\s+/g, ' ')

beforeEach(() => {
  vi.useFakeTimers()
  setActivePinia(createPinia())
  useBorradorStore().contacto = { correo: 'ana@example.com', celular: '987654321', tipoDocumento: 'DNI', numeroDocumento: '45678912' }
})
enableAutoUnmount(afterEach)
afterEach(() => {
  vi.useRealTimers()
  vi.unstubAllGlobals()
})

describe('VistaCobro en la terminal', () => {
  it('cobra en efectivo, dice el vuelto y deja bajar el boleto para imprimirlo', async () => {
    const todo = servicios()
    const abrir = vi.spyOn(window.location, 'assign').mockImplementation(() => {})
    const vista = await montar(todo)

    await vista.get('[data-test="recibido"]').setValue('100')
    expect(texto(vista, '[data-test="vuelto"]')).toContain('S/ 10.00')
    await registrar(vista)

    expect(todo.venta.vender).toHaveBeenCalledWith(viaje, 'efectivo', 9000)
    expect(texto(vista, '[data-test="codigo"]')).toBe('K7Q2MP')
    expect(texto(vista, '[data-test="entregar-vuelto"]')).toContain('S/ 10.00')

    await vista.get('[data-test="descargar-boleto-3"]').trigger('click')
    await flushPromises()
    expect(todo.consultas.descargar).toHaveBeenCalledWith(
      { codigo: 'K7Q2MP', tipoDocumento: 'DNI', numeroDocumento: '45678912' },
      { archivo: 'boleto', asiento: 3 },
    )
    expect(abrir).toHaveBeenCalledWith('https://bucket/boleto.pdf')
  })

  it.each([
    ['efectivo', '80', 'no alcanza'],
    ['tarjeta', '100', 'igual al total'],
    ['yape', '', 'Escribe el monto'],
  ])('con %s y %s no registra la venta', async (medio, monto, aviso) => {
    const todo = servicios()
    const vista = await montar(todo)

    await vista.get(`[data-test="medio-${medio}"]`).setValue()
    await vista.get('[data-test="recibido"]').setValue(monto)
    await registrar(vista)

    expect(todo.venta.vender).not.toHaveBeenCalled()
    expect(vista.text()).toContain(aviso)
  })

  it('un doble clic registra una sola venta', async () => {
    const todo = servicios()
    todo.venta.vender.mockImplementation(() => new Promise<Pago>(() => {}))
    const vista = await montar(todo)

    await vista.get('[data-test="recibido"]').setValue('90')
    await registrar(vista)
    await registrar(vista)

    expect(todo.venta.vender).toHaveBeenCalledOnce()
  })

  it('sin caja abierta lo explica y lleva a abrirla, sin perder la venta', async () => {
    const todo = servicios()
    todo.venta.vender.mockRejectedValue(new ReservaRechazadaError('sin-caja', 'Abre tu caja para empezar a vender.'))
    const vista = await montar(todo)

    await vista.get('[data-test="recibido"]').setValue('90')
    await registrar(vista)

    expect(texto(vista, '[role="alert"]')).toBe('Abre tu caja para empezar a vender.')
    expect(vista.find('a[href="/venta-terminal"]').exists()).toBe(true)
    expect(vista.find('[data-test="cobro"]').exists()).toBe(true)
  })

  it('de ida y vuelta registra una venta por tramo y cobra solo lo que falta si una falla', async () => {
    const todo = servicios()
    todo.venta.vender
      .mockResolvedValueOnce({ ...porPagar, estado: 'aprobado', codigo: 'K7Q2MP' })
      .mockRejectedValueOnce(new Error('sin conexión'))
      .mockResolvedValueOnce({ ...porPagar, estado: 'aprobado', codigo: 'W3X4YZ' })
    const vista = await montar(todo, '/viajes/8/cobro?tramo=vuelta&sube=1&baja=2&ida=7-1-2&ida_servicio=Cama')
    expect(texto(vista, '[data-test="cobro"] button')).toContain('S/ 180.00')

    await vista.get('[data-test="recibido"]').setValue('180')
    await registrar(vista)
    expect(texto(vista, '[data-test="cobro"] button')).toContain('S/ 90.00')

    await vista.get('[data-test="recibido"]').setValue('90')
    await registrar(vista)
    expect(vista.findAll('[data-test="codigo"]').map((codigo) => codigo.text())).toEqual(['K7Q2MP', 'W3X4YZ'])
  })

  it('al terminar borra los datos del cliente para que no aparezcan en la siguiente venta', async () => {
    const vista = await montar(servicios())
    await vista.get('[data-test="recibido"]').setValue('90')
    await registrar(vista)

    vista.unmount()

    expect(useBorradorStore().contacto.numeroDocumento).toBe('')
  })

  it('si vuelve atrás sin cobrar conserva lo que escribió', async () => {
    const vista = await montar(servicios())

    vista.unmount()

    expect(useBorradorStore().contacto.numeroDocumento).toBe('45678912')
  })
})

describe('VistaCobro por teléfono', () => {
  async function enlazar(todo: ReturnType<typeof servicios>) {
    const vista = await montar(todo)
    await vista.get('[data-test="por-telefono"]').setValue()
    await registrar(vista)
    return vista
  }

  it('manda el enlace sin cobrar nada', async () => {
    const todo = servicios()
    const vista = await enlazar(todo)

    expect(todo.venta.enlazar).toHaveBeenCalledWith(viaje)
    expect(todo.venta.vender).not.toHaveBeenCalled()
    expect(texto(vista, 'h1')).toBe('Enlace enviado')
    expect(texto(vista, '[data-test="enlace-mandado"]')).toContain('15 minutos para pagar')
    expect(vista.find('[data-test="cobro"]').exists()).toBe(false)
  })

  it('si el correo no salió pide pasarle el enlace al cliente', async () => {
    const todo = servicios()
    todo.venta.enlazar.mockResolvedValue({ direccion: 'https://puriy.pe/pagar/c-1#s', segundosRestantes: 900, correoEnviado: false })
    const escribir = vi.fn<(texto: string) => Promise<void>>(async () => {})
    vi.stubGlobal('navigator', { clipboard: { writeText: escribir } })
    const vista = await enlazar(todo)

    expect(texto(vista, '[data-test="enlace-mandado"]')).toContain('No se pudo mandar el correo')
    await vista.get('[data-test="copiar-enlace"]').trigger('click')
    await flushPromises()
    expect(escribir).toHaveBeenCalledWith('https://puriy.pe/pagar/c-1#s')
  })
})
