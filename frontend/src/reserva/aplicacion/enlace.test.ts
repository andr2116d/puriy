import { describe, expect, it, vi } from 'vitest'

import { ReservaRechazadaError } from '../dominio/errores'
import { crearEnlaces } from './enlace'
import type { ApiReserva } from './puertos'

const enlace = { compra: 'c-1', secreto: 'secreto-del-correo' }
const compra = { id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 900, asientos: [3] }

function preparar(leerCompra: ApiReserva['compra'] = async () => compra) {
  const api = {
    compra: vi.fn<ApiReserva['compra']>(leerCompra),
    resumenPago: vi.fn<ApiReserva['resumenPago']>(async () => ({ estado: 'pendiente', totalCentimos: 4500, asientos: [] })),
    pagar: vi.fn<ApiReserva['pagar']>(async () => ({ estado: 'aprobado', codigo: 'K7Q2MP', totalCentimos: 4500, asientos: [] })),
  }
  return { api, enlaces: crearEnlaces({ api }) }
}

describe('enlaces de pago', () => {
  it('paga con el secreto del enlace y nunca con una cuenta', async () => {
    const { api, enlaces } = preparar()

    expect(await enlaces.compraEnCurso(enlace)).toEqual(compra)
    await enlaces.resumenPago(enlace)
    await enlaces.pagar(enlace, 'tkn')

    expect(api.compra).toHaveBeenCalledWith('c-1', { sesion: 'secreto-del-correo' })
    expect(api.resumenPago).toHaveBeenCalledWith('c-1', { sesion: 'secreto-del-correo' })
    expect(api.pagar).toHaveBeenCalledWith('c-1', 'tkn', { sesion: 'secreto-del-correo' })
  })

  it('una compra vencida ya no está en curso, pero un fallo de conexión sí es un error', async () => {
    const vencida = preparar(async () => Promise.reject(new ReservaRechazadaError('compra-vencida', 'Se liberaron.')))
    const caida = preparar(async () => Promise.reject(new Error('sin conexión')))

    expect(await vencida.enlaces.compraEnCurso(enlace)).toBeNull()
    await expect(caida.enlaces.compraEnCurso(enlace)).rejects.toThrow('sin conexión')
  })
})
