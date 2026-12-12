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
  it('manda el codigo a la salida con el token', async () => {
    const fetchSimulado = responderCon(201, { estado: 'embarcado' })

    await crearApiEmbarque().embarcar('token-1', 12, '7:14')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/salidas/12/embarques', {
      method: 'POST',
      headers: { Authorization: 'Bearer token-1', 'Content-Type': 'application/json' },
      body: JSON.stringify({ codigo: '7:14' }),
    })
  })

  it('rechaza con el mensaje de la API cuando el boleto no puede embarcar', async () => {
    responderCon(409, { error: 'Este boleto ya se us\u00f3.', codigo: 'boleto-usado' })

    const intento = crearApiEmbarque().embarcar('token-1', 12, '7:14')

    await expect(intento).rejects.toBeInstanceOf(EmbarqueRechazadoError)
    await expect(intento).rejects.toThrow('Este boleto ya se us\u00f3.')
  })

  it('falla con un error comun si el rechazo no trae mensaje', async () => {
    responderCon(400, {})

    const intento = crearApiEmbarque().embarcar('token-1', 12, '7:14')

    await expect(intento).rejects.not.toBeInstanceOf(EmbarqueRechazadoError)
    await expect(intento).rejects.toThrow('400')
  })

  it('pide volver a entrar si la sesion vencio', async () => {
    responderCon(401)

    await expect(crearApiEmbarque().embarcar('token-1', 12, '7:14')).rejects.toBeInstanceOf(SesionVencidaError)
  })

  it('avisa si el rol no es del agente de embarque', async () => {
    responderCon(403)

    await expect(crearApiEmbarque().embarcar('token-1', 12, '7:14')).rejects.toBeInstanceOf(SinPermisoError)
  })
})