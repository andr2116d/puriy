import { afterEach, describe, expect, it, vi } from 'vitest'

import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import { crearApiResumen } from './apiResumen'

function responderCon(estado: number, cuerpo: unknown = {}) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiResumen.miResumen', () => {
  it('pide el resumen con el token y lo devuelve', async () => {
    const fetchSimulado = responderCon(200, {
      viajes: 3,
      totalCentimos: 13500,
      rutaFrecuente: { origen: 'Lima', destino: 'Trujillo', veces: 2 },
      tipoMasUsado: 'Cama 160°',
    })

    const resumen = await crearApiResumen().miResumen('token-1')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/mis-viajes/resumen', {
      headers: { Authorization: 'Bearer token-1' },
    })
    expect(resumen).toEqual({
      viajes: 3,
      totalCentimos: 13500,
      rutaFrecuente: { origen: 'Lima', destino: 'Trujillo', veces: 2 },
      tipoMasUsado: 'Cama 160°',
    })
  })

  it('acepta un resumen sin viajes, con la ruta y el tipo de asiento en null', async () => {
    responderCon(200, { viajes: 0, totalCentimos: 0, rutaFrecuente: null, tipoMasUsado: null })

    expect(await crearApiResumen().miResumen('token-1')).toEqual({
      viajes: 0,
      totalCentimos: 0,
      rutaFrecuente: null,
      tipoMasUsado: null,
    })
  })

  it.each([
    ['no trae el numero de viajes', { totalCentimos: 0, rutaFrecuente: null, tipoMasUsado: null }],
    ['no trae lo gastado', { viajes: 0, rutaFrecuente: null, tipoMasUsado: null }],
    ['trae una ruta sin destino', { viajes: 1, totalCentimos: 1, rutaFrecuente: { origen: 'Lima', veces: 1 }, tipoMasUsado: 'Cama 160°' }],
    ['trae un tipo de asiento que no es un texto', { viajes: 1, totalCentimos: 1, rutaFrecuente: null, tipoMasUsado: 7 }],
  ])('rechaza una respuesta que %s', async (_caso, cuerpo) => {
    responderCon(200, cuerpo)

    await expect(crearApiResumen().miResumen('token-1')).rejects.toThrow('resumen')
  })

  it.each([
    [401, SesionVencidaError],
    [403, SinPermisoError],
  ])('avisa con el error propio cuando la API responde %i', async (estado, error) => {
    responderCon(estado)

    await expect(crearApiResumen().miResumen('token-1')).rejects.toBeInstanceOf(error)
  })

  it('rechaza cualquier otro estado', async () => {
    responderCon(500)

    await expect(crearApiResumen().miResumen('token-1')).rejects.toThrow('500')
  })
})