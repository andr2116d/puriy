import { afterEach, describe, expect, it, vi } from 'vitest'

import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import { EmbarqueRechazadoError } from '../dominio/errores'
import { crearApiEmbarque } from './apiEmbarque'

function responderCon(estado: number, cuerpo: unknown = {}) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiEmbarque.embarcar', () => {
  it('manda el código a la salida con el token', async () => {
    const fetchSimulado = responderCon(201, { estado: 'embarcado' })

    await crearApiEmbarque().embarcar('token-1', 12, '7:14')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/salidas/12/embarques', {
      method: 'POST',
      headers: { Authorization: 'Bearer token-1', 'Content-Type': 'application/json' },
      body: JSON.stringify({ codigo: '7:14' }),
    })
  })

  it.each([
    ['codigo-invalido', 400],
    ['boleto-no-existe', 404],
    ['otra-salida', 409],
    ['boleto-anulado', 409],
    ['boleto-usado', 409],
    ['embarque-cerrado', 409],
  ])('rechaza con el motivo %s que manda la API', async (motivo, estado) => {
    responderCon(estado, { error: 'Texto de la API.', codigo: motivo })

    const intento = crearApiEmbarque().embarcar('token-1', 12, '7:14')

    await expect(intento).rejects.toBeInstanceOf(EmbarqueRechazadoError)
    await expect(intento).rejects.toMatchObject({ motivo })
  })

  it('falla con un error común si la API manda un motivo que la pantalla no conoce', async () => {
    responderCon(409, { error: 'Algo nuevo.', codigo: 'algo-nuevo' })

    const intento = crearApiEmbarque().embarcar('token-1', 12, '7:14')

    await expect(intento).rejects.not.toBeInstanceOf(EmbarqueRechazadoError)
    await expect(intento).rejects.toThrow('409')
  })

  it('falla con un error común si el rechazo no trae motivo', async () => {
    responderCon(400, {})

    const intento = crearApiEmbarque().embarcar('token-1', 12, '7:14')

    await expect(intento).rejects.not.toBeInstanceOf(EmbarqueRechazadoError)
    await expect(intento).rejects.toThrow('400')
  })

  it('pide volver a entrar si la sesión venció', async () => {
    responderCon(401)

    await expect(crearApiEmbarque().embarcar('token-1', 12, '7:14')).rejects.toBeInstanceOf(SesionVencidaError)
  })

  it('avisa si el rol no es del agente de embarque', async () => {
    responderCon(403)

    await expect(crearApiEmbarque().embarcar('token-1', 12, '7:14')).rejects.toBeInstanceOf(SinPermisoError)
  })
})