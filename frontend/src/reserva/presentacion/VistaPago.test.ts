import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import { createPinia } from 'pinia'

import { llaveAcceso } from '../../acceso/presentacion/llaveAcceso'
import type { Reserva } from '../aplicacion/reserva'
import { ReservaRechazadaError } from '../dominio/errores'
import type { Pago } from '../dominio/pago'
import { llaveReserva } from './llaveReserva'
import VistaPago from './VistaPago.vue'

const porPagar: Pago = {
  estado: 'pendiente',
  totalCentimos: 9000,
  asientos: [
    { numero: 3, precioCentimos: 4500 },
    { numero: 4, precioCentimos: 4500 },
  ],
}

function reservaFalsa(resumen: Pago = porPagar) {
  return {
    compraEnCurso: vi.fn<Reserva['compraEnCurso']>(async () => ({ id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 600, asientos: [3, 4] })),
    resumenPago: vi.fn<Reserva['resumenPago']>(async () => resumen),
    pagar: vi.fn<Reserva['pagar']>(async () => ({ ...porPagar, estado: 'aprobado', codigo: 'K7Q2MP' })),
  }
}

async function montar(reserva: ReturnType<typeof reservaFalsa>) {
  const vacia = { template: '<div />' }
  const ruteador = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: '/', name: 'inicio', component: vacia },
      { path: '/viajes/:salida/asientos', name: 'asientos', component: vacia },
      { path: '/viajes/:salida/pasajeros', name: 'pasajeros', component: vacia },
      { path: '/viajes/:salida/pago', name: 'pago', component: vacia },
      { path: '/mis-compras', name: 'mis-compras', component: vacia },
    ],
  })
  await ruteador.push('/viajes/7/pago?tramo=ida&sube=1&baja=2&elegido=Cama')
  const vista = mount(VistaPago, {
    global: {
      plugins: [ruteador, createPinia()],
      provide: { [llaveReserva as symbol]: reserva, [llaveAcceso as symbol]: {} },
      stubs: { EncabezadoSitio: true },
    },
  })
  await flushPromises()
  return vista
}

type Vista = Awaited<ReturnType<typeof montar>>
const texto = (vista: Vista) => vista.text().replace(/\s+/g, ' ')
const pagar = async (vista: Vista) => {
  await vista.get('form').trigger('submit')
  await flushPromises()
}

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

describe('VistaPago', () => {
  it('muestra el precio de cada asiento y el total, sin pedir datos de tarjeta', async () => {
    const vista = await montar(reservaFalsa())

    expect(texto(vista)).toMatch(/Asiento 3\s*S\/ 45\.00/)
    expect(texto(vista)).toContain('Total S/ 90.00')
    expect(vista.findAll('input[type="text"], input[type="tel"], input[type="number"]')).toHaveLength(0)
  })

  it('paga con la tarjeta elegida y muestra el código de reserva', async () => {
    const reserva = reservaFalsa()
    const vista = await montar(reserva)

    await vista.get('input[value="tkn_prueba_aprobada"]').setValue()
    await pagar(vista)

    expect(reserva.pagar).toHaveBeenCalledWith({ salidaId: 7, origen: 1, destino: 2 }, 'tkn_prueba_aprobada')
    expect(vista.get('[data-test="codigo"]').text()).toBe('K7Q2MP')
    expect(vista.get('[data-test="ver-en-mis-compras"]').attributes('href')).toBe('/mis-compras')
  })

  it('pulsar pagar dos veces cobra una sola', async () => {
    const reserva = reservaFalsa()
    // El banco todavía no responde cuando llega el segundo clic.
    reserva.pagar.mockImplementation(() => new Promise<Pago>(() => {}))
    const vista = await montar(reserva)

    await vista.get('form').trigger('submit')
    await pagar(vista)

    expect(reserva.pagar).toHaveBeenCalledOnce()
  })

  it('explica el rechazo del banco y el contador sigue', async () => {
    const reserva = reservaFalsa()
    reserva.pagar.mockRejectedValue(new ReservaRechazadaError('pago-rechazado', 'Fondos insuficientes'))
    const vista = await montar(reserva)

    await pagar(vista)
    await vi.advanceTimersByTimeAsync(1000)

    expect(vista.get('[role="alert"]').text()).toBe('Fondos insuficientes')
    expect(texto(vista)).toContain('09:59')
  })

  it('avisa que el pago quedó en revisión, sin ofrecer pagar otra vez', async () => {
    const vista = await montar(reservaFalsa({ ...porPagar, estado: 'en_revision' }))

    expect(texto(vista)).toContain('Pago en revisión')
    expect(vista.find('form').exists()).toBe(false)
  })

  it('si los asientos se liberaron manda a elegirlos sin cobrar', async () => {
    const reserva = reservaFalsa()
    reserva.pagar.mockRejectedValue(new ReservaRechazadaError('compra-vencida', 'Tus asientos se liberaron. Elígelos de nuevo.'))
    const vista = await montar(reserva)

    await pagar(vista)

    expect(texto(vista)).toContain('Tus asientos se liberaron')
    expect(vista.find('form').exists()).toBe(false)
  })
})
