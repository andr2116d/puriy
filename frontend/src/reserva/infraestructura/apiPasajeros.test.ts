import { afterEach, describe, expect, it, vi } from 'vitest'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import { crearApiPasajeros } from './apiPasajeros'

const ana = { tipoDocumento: 'DNI', numeroDocumento: '45678912', nombres: 'Ana', apellidos: 'Torres', fechaNacimiento: '1990-03-02' }

function responderCon(estado: number, cuerpo: unknown = {}) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiPasajeros.misPasajeros', () => {
  it('pide los pasajeros frecuentes con el token', async () => {
    const fetchSimulado = responderCon(200, { pasajeros: [ana] })

    expect(await crearApiPasajeros().misPasajeros('token-1')).toEqual([ana])
    expect(fetchSimulado).toHaveBeenCalledWith('/api/mis-pasajeros', { headers: { Authorization: 'Bearer token-1' } })
  })

  it.each([
    ['no trae la lista', {}],
    ['trae uno sin documento', { pasajeros: [{ ...ana, numeroDocumento: undefined }] }],
    ['trae un tipo de documento desconocido', { pasajeros: [{ ...ana, tipoDocumento: 'RUC' }] }],
  ])('rechaza una respuesta que %s', async (_caso, cuerpo) => {
    responderCon(200, cuerpo)

    await expect(crearApiPasajeros().misPasajeros('token-1')).rejects.toThrow('pasajero')
  })

  it('avisa la sesión vencida', async () => {
    responderCon(401)

    await expect(crearApiPasajeros().misPasajeros('token-1')).rejects.toBeInstanceOf(SesionVencidaError)
  })
})
