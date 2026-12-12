import { describe, expect, it, vi } from 'vitest'

import { ReservaRechazadaError } from '../dominio/errores'
import { contactoVacio } from '../dominio/viajeros'
import { crearReserva } from './reserva'
import type { AlmacenCompra, ApiReserva, AvisosDeAsientos } from './puertos'

const viaje = { salidaId: 7, origen: 1, destino: 2 }

function preparar(cambios: Partial<ApiReserva> = {}) {
  const api: ApiReserva = {
    mapa: vi.fn<ApiReserva['mapa']>(async () => []),
    apartar: vi.fn<ApiReserva['apartar']>(async () => ({ id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 600, asientos: [12] })),
    soltar: vi.fn<ApiReserva['soltar']>(async () => {}),
    compra: vi.fn<ApiReserva['compra']>(async () => ({ id: 'c-1', viaje: { salidaId: 7, origen: 1, destino: 2 }, segundosRestantes: 300, asientos: [12] })),
    guardarViajeros: vi.fn<ApiReserva['guardarViajeros']>(async () => {}),
    resumenPago: vi.fn<ApiReserva['resumenPago']>(async () => ({ estado: 'pendiente', totalCentimos: 4500, asientos: [] })),
    pagar: vi.fn<ApiReserva['pagar']>(async () => ({ estado: 'aprobado', codigo: 'K7Q2MP', totalCentimos: 4500, asientos: [] })),
    ...cambios,
  }
  const compras = new Map<string, string>()
  const almacen: AlmacenCompra = {
    sesion: () => 'navegador',
    leer: (clave) => compras.get(clave) ?? null,
    guardar: (clave, id) => void compras.set(clave, id),
    borrar: (clave) => void compras.delete(clave),
  }
  const reserva = crearReserva({ api, almacen, sesiones: { sesionVigente: async () => null } })
  return { api, compras, reserva }
}

describe('reserva', () => {
  it('recuerda la compra del viaje y la manda en lo que sigue', async () => {
    const { api, reserva } = preparar()

    await reserva.apartar(viaje, 12, false)
    await reserva.mapa(viaje)

    expect(api.mapa).toHaveBeenCalledWith(viaje, { sesion: 'navegador' }, 'c-1')
  })

  it('no consulta ninguna compra si todavía no hay', async () => {
    const { api, reserva } = preparar()

    expect(await reserva.compraEnCurso(viaje)).toBeNull()
    expect(api.compra).not.toHaveBeenCalled()
  })

  it('entrega la compra del viaje y la olvida solo si salió bien', async () => {
    const { compras, reserva } = preparar()
    await reserva.apartar(viaje, 12, false)

    await expect(reserva.entregar(viaje, async () => Promise.reject(new ReservaRechazadaError('sin-caja', 'Abre tu caja.')))).rejects.toThrow('Abre tu caja.')
    expect(compras.size).toBe(1)

    expect(await reserva.entregar(viaje, async (compra) => `vendida ${compra}`)).toBe('vendida c-1')
    expect(compras.size).toBe(0)
    await expect(reserva.entregar(viaje, async () => 'otra vez')).rejects.toMatchObject({ codigo: 'compra-vencida' })
  })

  it('olvida la compra que ya venció', async () => {
    const { compras, reserva } = preparar({
      compra: async () => Promise.reject(new ReservaRechazadaError('compra-vencida', 'Tus asientos se liberaron.')),
    })
    await reserva.apartar(viaje, 12, false)

    expect(await reserva.compraEnCurso(viaje)).toBeNull()
    expect(compras.size).toBe(0)
  })

  it('guarda los pasajeros en la compra del viaje', async () => {
    const { api, reserva } = preparar()
    const viajeros = { pasajeros: [], contacto: contactoVacio(), factura: false, ruc: '' }
    await expect(reserva.guardarViajeros(viaje, viajeros)).rejects.toMatchObject({ codigo: 'compra-vencida' })

    await reserva.apartar(viaje, 12, false)
    await reserva.guardarViajeros(viaje, viajeros)

    expect(api.guardarViajeros).toHaveBeenCalledWith('c-1', { sesion: 'navegador' }, viajeros)
  })

  it('olvida la compra al soltar su último asiento', async () => {
    const { compras, reserva } = preparar()
    await reserva.apartar(viaje, 12, false)

    await reserva.soltar(viaje, 12, 0)

    expect(compras.size).toBe(0)
  })
})

describe('reserva en vivo', () => {
  const oyente = { conectar: () => {}, cambiar: () => {}, cortarse: () => {} }
  const dependencias = (token: string | null, escuchar: AvisosDeAsientos['escuchar']) => ({
    api: preparar().api,
    almacen: { sesion: () => 's', leer: () => null, guardar: () => {}, borrar: () => {} },
    sesiones: { sesionVigente: async () => (token === null ? null : { acceso: token }) },
    avisos: { escuchar },
  })

  it('escucha la salida con el token de la sesión', async () => {
    const escuchar = vi.fn<AvisosDeAsientos['escuchar']>(() => () => {})

    await crearReserva(dependencias('t', escuchar)).escuchar(viaje, oyente)

    expect(escuchar).toHaveBeenCalledWith(7, 't', oyente)
  })

  it('sin cuenta no escucha, porque el canal pide un token', async () => {
    const escuchar = vi.fn<AvisosDeAsientos['escuchar']>(() => () => {})

    await crearReserva(dependencias(null, escuchar)).escuchar(viaje, oyente)

    expect(escuchar).not.toHaveBeenCalled()
  })
})

describe('reserva pagos', () => {
  it('paga la compra del viaje y después sigue mostrando su código', async () => {
    const { api, compras, reserva } = preparar()
    await reserva.apartar(viaje, 12, false)

    await reserva.pagar(viaje, 'tkn_prueba_aprobada')
    await reserva.resumenPago(viaje)

    expect(api.pagar).toHaveBeenCalledWith('c-1', 'tkn_prueba_aprobada', { sesion: 'navegador' })
    expect(api.resumenPago).toHaveBeenCalledWith('c-1', { sesion: 'navegador' })
    // La compra ya no existe: elegir otro asiento empieza una nueva.
    expect(compras.has('7:1-2')).toBe(false)
  })

  it('sin compra no hay nada que pagar', async () => {
    const { api, reserva } = preparar()

    await expect(reserva.pagar(viaje, 'tkn_prueba_aprobada')).rejects.toMatchObject({ codigo: 'compra-vencida' })
    expect(api.pagar).not.toHaveBeenCalled()
  })
})
