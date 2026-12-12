import { describe, expect, it, vi } from 'vitest'

import type { ApiVenta } from './puertos'
import { crearVenta } from './venta'

const viaje = { salidaId: 7, origen: 1, destino: 2 }

function preparar() {
  const api = {
    vender: vi.fn<ApiVenta['vender']>(async () => ({ estado: 'aprobado', codigo: 'K7Q2MP', totalCentimos: 9000, asientos: [] })),
    enlazar: vi.fn<ApiVenta['enlazar']>(async () => ({ direccion: 'https://puriy.pe/pagar/c-1#s', segundosRestantes: 900, correoEnviado: true })),
    caja: vi.fn<ApiVenta['caja']>(async () => null),
  }
  const entregados: unknown[] = []
  const venta = crearVenta({
    api: api as unknown as ApiVenta,
    sesiones: { conSesion: (usar) => usar('token-del-agente') },
    reserva: {
      entregar: async (deQueViaje, operacion) => {
        entregados.push(deQueViaje)
        return operacion('c-1')
      },
    },
  })
  return { api, entregados, venta }
}

describe('venta', () => {
  it('cobra la compra del viaje con la sesión del agente', async () => {
    const { api, entregados, venta } = preparar()

    const pago = await venta.vender(viaje, 'efectivo', 9000)

    expect(pago.codigo).toBe('K7Q2MP')
    expect(api.vender).toHaveBeenCalledWith('token-del-agente', 'c-1', 'efectivo', 9000)
    expect(entregados).toEqual([viaje])
  })

  it('manda el enlace de pago de la compra del viaje', async () => {
    const { api, venta } = preparar()

    await venta.enlazar(viaje)

    expect(api.enlazar).toHaveBeenCalledWith('token-del-agente', 'c-1')
  })

  it('dice que no hay caja sin tratarlo como un error', async () => {
    expect(await preparar().venta.caja()).toBeNull()
  })
})
