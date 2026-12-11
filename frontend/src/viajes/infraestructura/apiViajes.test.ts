import { afterEach, describe, expect, it, vi } from 'vitest'

import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import { crearApiViajes } from './apiViajes'

const viajeDeLaApi = {
  codigo: 'venta-1',
  origen: 'Lima',
  destino: 'Trujillo',
  saleEn: '2027-01-12T20:00:00Z',
  asientos: [2, 3],
  totalCentimos: 9000,
  estado: 'pagado',
  documentos: { boletosListos: [2], comprobanteListo: true },
}

function responderCon(estado: number, cuerpo: unknown = {}) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiViajes.misViajes', () => {
  it('pide la página con el token y devuelve los viajes', async () => {
    const fetchSimulado = responderCon(200, { viajes: [viajeDeLaApi], hayMas: true })

    const pagina = await crearApiViajes().misViajes('token-1', 'anteriores', 2)

    expect(fetchSimulado).toHaveBeenCalledWith('/api/mis-viajes?tipo=anteriores&pagina=2', {
      headers: { Authorization: 'Bearer token-1' },
    })
    expect(pagina).toEqual({
      viajes: [{ ...viajeDeLaApi, saleEn: new Date('2027-01-12T20:00:00Z') }],
      hayMas: true,
    })
  })

  it('devuelve una lista vacía cuando no hay viajes', async () => {
    responderCon(200, { viajes: [], hayMas: false })

    expect(await crearApiViajes().misViajes('token-1', 'proximos', 1)).toEqual({ viajes: [], hayMas: false })
  })

  it.each([
    ['no trae la lista', { hayMas: false }, 'la lista de viajes'],
    ['no dice si hay más', { viajes: [] }, 'la lista de viajes'],
    ['trae un viaje sin origen', { viajes: [{ ...viajeDeLaApi, origen: undefined }], hayMas: false }, 'viaje incompleto'],
    ['trae un estado desconocido', { viajes: [{ ...viajeDeLaApi, estado: 'raro' }], hayMas: false }, 'viaje incompleto'],
    ['no dice qué archivos están listos', { viajes: [{ ...viajeDeLaApi, documentos: undefined }], hayMas: false }, 'viaje incompleto'],
    ['trae asientos que no son números', { viajes: [{ ...viajeDeLaApi, asientos: ['2'] }], hayMas: false }, 'viaje incompleto'],
  ])('rechaza una respuesta que %s', async (_caso, cuerpo, mensaje) => {
    responderCon(200, cuerpo)

    await expect(crearApiViajes().misViajes('token-1', 'proximos', 1)).rejects.toThrow(mensaje)
  })

  it.each([
    [401, SesionVencidaError],
    [403, SinPermisoError],
  ])('con %i falla con el error que la pantalla entiende', async (estado, error) => {
    responderCon(estado)

    await expect(crearApiViajes().misViajes('token-1', 'proximos', 1)).rejects.toBeInstanceOf(error)
  })

  it('falla si la API rechaza la consulta', async () => {
    responderCon(400, { error: 'Esa lista de viajes no existe.', codigo: 'consulta-invalida' })

    await expect(crearApiViajes().misViajes('token-1', 'proximos', 0)).rejects.toThrow('400')
  })
})