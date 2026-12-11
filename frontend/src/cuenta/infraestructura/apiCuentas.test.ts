import { afterEach, describe, expect, it, vi } from 'vitest'

import { CuentaRechazadaError } from '../dominio/errores'
import { registroVacio } from '../dominio/registro'
import { crearApiCuentas } from './apiCuentas'

function responder(estado: number, cuerpo?: unknown) {
  const fetch = vi.fn<typeof globalThis.fetch>().mockResolvedValue(
    new Response(cuerpo === undefined ? null : JSON.stringify(cuerpo), { status: estado }),
  )
  vi.stubGlobal('fetch', fetch)
  return fetch
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('API de cuentas', () => {
  it('manda el registro en JSON a /api/cuentas', async () => {
    const fetch = responder(201)

    await crearApiCuentas().crear({ ...registroVacio(), correo: 'ana@correo.pe' })

    const [ruta, opciones] = fetch.mock.calls[0]!
    expect(ruta).toBe('/api/cuentas')
    expect(opciones?.method).toBe('POST')
    expect(JSON.parse(String(opciones?.body))).toMatchObject({ correo: 'ana@correo.pe', tipoDocumento: 'DNI' })
  })

  it('trae el mensaje de cada campo que la API marca', async () => {
    responder(400, { codigo: 'datos-invalidos', error: 'Revisa los datos marcados.', campos: { celular: 'El celular debe tener 9 dígitos y empezar con 9.' } })

    await expect(crearApiCuentas().crear(registroVacio())).rejects.toMatchObject({
      codigo: 'datos-invalidos',
      campos: { celular: 'El celular debe tener 9 dígitos y empezar con 9.' },
    })
  })

  it('dice qué dato ya tiene cuenta', async () => {
    responder(409, { codigo: 'documento-registrado', error: 'Ya existe una cuenta con este documento.' })

    const error = await crearApiCuentas().crear(registroVacio()).catch((e: unknown) => e)

    expect(error).toBeInstanceOf(CuentaRechazadaError)
    expect(error).toMatchObject({ codigo: 'documento-registrado', message: 'Ya existe una cuenta con este documento.' })
  })

  it('el corte del WAF sin cuerpo también es demasiados intentos', async () => {
    responder(429)

    await expect(crearApiCuentas().crear(registroVacio())).rejects.toMatchObject({ codigo: 'demasiados-intentos' })
  })

  it('confirma y reenvía el código en sus rutas', async () => {
    const fetch = responder(204)

    await crearApiCuentas().confirmar('ana@correo.pe', '000007')
    await crearApiCuentas().reenviarCodigo('ana@correo.pe')

    expect(fetch.mock.calls.map(([ruta, o]) => [ruta, JSON.parse(String(o?.body))])).toEqual([
      ['/api/cuentas/confirmacion', { correo: 'ana@correo.pe', codigo: '000007' }],
      ['/api/cuentas/codigo', { correo: 'ana@correo.pe' }],
    ])
  })

  it('un error sin código es una falla de conexión', async () => {
    responder(502)

    await expect(crearApiCuentas().crear(registroVacio())).rejects.not.toBeInstanceOf(CuentaRechazadaError)
  })
})
