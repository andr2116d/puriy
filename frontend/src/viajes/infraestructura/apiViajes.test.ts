import { afterEach, describe, expect, it, vi } from 'vitest'

import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import { crearApiViajes } from './apiViajes'

const viajeDeLaApi = {
  codigo: 'venta-1',
  origen: 'Lima',
  destino: 'Trujillo',
  saleEn: '2027-01-12T20:00:00Z',
  terminal: 'Terminal Plaza Norte',
  asientos: [{ numero: 2, piso: 1, tipo: 'Cama 160°' }, { numero: 3, piso: 1, tipo: 'Cama 160°' }],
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
    ['no dice la terminal', { viajes: [{ ...viajeDeLaApi, terminal: undefined }], hayMas: false }, 'viaje incompleto'],
    ['trae un estado desconocido', { viajes: [{ ...viajeDeLaApi, estado: 'raro' }], hayMas: false }, 'viaje incompleto'],
    ['no dice qué archivos están listos', { viajes: [{ ...viajeDeLaApi, documentos: undefined }], hayMas: false }, 'viaje incompleto'],
    ['trae un asiento sin piso', { viajes: [{ ...viajeDeLaApi, asientos: [{ numero: 2, tipo: 'Cama 160°' }] }], hayMas: false }, 'viaje incompleto'],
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
describe('apiViajes.unViaje', () => {
  it('pide el viaje por su código con el token', async () => {
    const fetchSimulado = responderCon(200, viajeDeLaApi)

    const viaje = await crearApiViajes().unViaje('token-1', 'K7Q2/MP')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/mis-viajes/K7Q2%2FMP', { headers: { Authorization: 'Bearer token-1' } })
    expect(viaje).toEqual({ ...viajeDeLaApi, saleEn: new Date('2027-01-12T20:00:00Z') })
  })

  it('avisa el viaje que no es de la cuenta', async () => {
    responderCon(404, { codigo: 'boleto-no-existe', error: 'No encontramos ese boleto.' })

    await expect(crearApiViajes().unViaje('token-1', 'venta-9')).rejects.toMatchObject({ codigo: 'boleto-no-existe' })
  })
})

describe('apiViajes.descargar', () => {
  it('pide el enlace del boleto de un asiento con el token', async () => {
    const fetchSimulado = responderCon(200, { enlace: 'https://documentos.s3/boleto?firma' })

    const enlace = await crearApiViajes().descargar('token-1', 'K7Q2MP', { archivo: 'boleto', asiento: 3 })

    expect(enlace).toBe('https://documentos.s3/boleto?firma')
    expect(fetchSimulado).toHaveBeenCalledWith('/api/mis-viajes/K7Q2MP/descarga?archivo=boleto&asiento=3', {
      headers: { Authorization: 'Bearer token-1' },
    })
  })

  it('pide el comprobante sin asiento', async () => {
    const fetchSimulado = responderCon(200, { enlace: 'https://documentos.s3/comprobante?firma' })

    await crearApiViajes().descargar('token-1', 'K7Q2MP', { archivo: 'comprobante' })

    expect(fetchSimulado.mock.calls[0]?.[0]).toBe('/api/mis-viajes/K7Q2MP/descarga?archivo=comprobante')
  })

  it.each([
    [404, 'archivo-no-existe'],
    [409, 'archivo-en-preparacion'],
  ])('con %i falla con el código que la pantalla entiende', async (estado, codigo) => {
    responderCon(estado, { codigo, error: 'mensaje de la API' })

    await expect(crearApiViajes().descargar('token-1', 'K7Q2MP', { archivo: 'comprobante' })).rejects.toMatchObject({ codigo, message: 'mensaje de la API' })
  })

  it('rechaza un enlace que no es una dirección web', async () => {
    responderCon(200, { enlace: 'javascript:alert(1)' })

    await expect(crearApiViajes().descargar('token-1', 'K7Q2MP', { archivo: 'comprobante' })).rejects.toThrow('enlace de descarga')
  })
})
