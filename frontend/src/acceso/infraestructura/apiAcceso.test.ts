import { afterEach, describe, expect, it, vi } from 'vitest'

import { SesionVencidaError, SinPermisoError } from '../dominio/errores'
import { crearApiAcceso } from './apiAcceso'

function responderCon(estado: number, cuerpo: unknown = {}) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiAcceso.rolDe', () => {
  it('pide la sesión con el token y devuelve el rol', async () => {
    const fetchSimulado = responderCon(200, { usuarioId: 'u-1', rol: 'agente-ventas' })

    expect(await crearApiAcceso().rolDe('token-1')).toBe('agente-ventas')
    expect(fetchSimulado).toHaveBeenCalledWith('/api/sesion', { headers: { Authorization: 'Bearer token-1' } })
  })

  it('rechaza un rol que no conoce', async () => {
    responderCon(200, { rol: 'jefe' })

    await expect(crearApiAcceso().rolDe('token-1')).rejects.toThrow('rol desconocido')
  })

  it.each([
    [401, SesionVencidaError],
    [403, SinPermisoError],
  ])('traduce la respuesta %i', async (estado, error) => {
    responderCon(estado)

    await expect(crearApiAcceso().rolDe('token-1')).rejects.toThrow(error)
  })

  it('avisa si la API falla', async () => {
    responderCon(503)

    await expect(crearApiAcceso().rolDe('token-1')).rejects.toThrow('503')
  })
})

describe('apiAcceso.nombrePanel', () => {
  it('pide el panel con el token', async () => {
    const fetchSimulado = responderCon(200, { panel: 'Venta en terminal' })

    expect(await crearApiAcceso().nombrePanel('venta-terminal', 'token-1')).toBe('Venta en terminal')
    expect(fetchSimulado).toHaveBeenCalledWith('/api/paneles/venta-terminal', {
      headers: { Authorization: 'Bearer token-1' },
    })
  })

  it('traduce el 403 de un panel ajeno', async () => {
    responderCon(403)

    await expect(crearApiAcceso().nombrePanel('resumen', 'token-1')).rejects.toThrow(SinPermisoError)
  })
})
