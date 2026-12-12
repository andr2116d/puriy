import { afterEach, describe, expect, it, vi } from 'vitest'

import { SinPermisoError } from '../../acceso/dominio/errores'
import { crearApiAnulaciones } from './apiAnulaciones'

function responder(estado: number, cuerpo: unknown) {
  const pedir = vi.fn<(ruta: string, opciones?: RequestInit) => Promise<Response>>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', pedir)
  return pedir
}

const venta = {
  id: 'v-1',
  codigo: 'K7Q2MP',
  origen: 'Lima',
  destino: 'Trujillo',
  saleEn: '2027-01-11T01:00:00Z',
  asientos: [7, 8],
  totalCentimos: 9000,
  vendidaEn: '2027-01-10T13:00:00Z',
  canal: 'web',
  medio: 'en_linea',
  embarcada: false,
}

afterEach(() => vi.unstubAllGlobals())

describe('apiAnulaciones', () => {
  it('lee la venta por su código', async () => {
    const pedir = responder(200, venta)

    const leida = await crearApiAnulaciones().buscar('t', 'K7Q2MP')

    expect(pedir.mock.calls[0]?.[0]).toBe('/api/ventas/K7Q2MP')
    expect(leida).toEqual({ ...venta, saleEn: new Date(venta.saleEn), vendidaEn: new Date(venta.vendidaEn) })
  })

  it('lee el registro de una venta ya anulada', async () => {
    responder(200, { ...venta, anulacion: { motivo: 'no viaja', hechaEn: '2027-01-10T14:00:00Z', devolucion: 'pendiente' } })

    expect((await crearApiAnulaciones().buscar('t', 'K7Q2MP')).anulacion).toEqual({
      motivo: 'no viaja',
      hechaEn: new Date('2027-01-10T14:00:00Z'),
      devolucion: 'pendiente',
    })
  })

  it.each([{ totalCentimos: undefined }, { asientos: ['7'] }, { embarcada: undefined }, { medio: 'cheque' }])('no inventa lo que falta: %o', async (cambio) => {
    responder(200, { ...venta, ...cambio })

    await expect(crearApiAnulaciones().buscar('t', 'K7Q2MP')).rejects.toThrow('incompletos')
  })

  it('anula con el motivo y dice en qué quedó el dinero', async () => {
    const pedir = responder(200, { devolucion: 'en_caja' })

    expect(await crearApiAnulaciones().anular('t', 'v-1', 'no viaja')).toBe('en_caja')
    expect(pedir.mock.calls[0]?.[0]).toBe('/api/ventas/v-1/anulacion')
    expect(pedir.mock.calls[0]?.[1]).toMatchObject({ method: 'POST', body: '{"motivo":"no viaja"}' })
  })

  it('convierte un rechazo en un error con su código', async () => {
    responder(409, { error: 'El pasajero ya embarcó.', codigo: 'ya-embarco' })

    await expect(crearApiAnulaciones().anular('t', 'v-1', 'x')).rejects.toMatchObject({ codigo: 'ya-embarco', message: 'El pasajero ya embarcó.' })
  })

  it('quien no es supervisor no tiene permiso', async () => {
    responder(403, {})

    await expect(crearApiAnulaciones().buscar('t', 'K7Q2MP')).rejects.toBeInstanceOf(SinPermisoError)
  })
})
