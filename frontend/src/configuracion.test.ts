import { afterEach, describe, expect, it, vi } from 'vitest'

import { cargarConfiguracion } from './configuracion'

const enAWS = {
  cognito: {
    region: 'sa-east-1',
    clientePasajeros: 'cliente-pasajeros',
    clientePersonal: 'cliente-personal',
  },
}

function responderCon(estado: number, cuerpo: unknown) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('cargarConfiguracion', () => {
  it('lee la configuración del entorno sin guardarla en caché', async () => {
    const fetchSimulado = responderCon(200, enAWS)

    expect(await cargarConfiguracion()).toEqual(enAWS)
    expect(fetchSimulado).toHaveBeenCalledWith('/config.json', { cache: 'no-store' })
  })

  it('acepta un endpoint propio de Cognito, como el de LocalStack', async () => {
    responderCon(200, { cognito: { ...enAWS.cognito, endpoint: 'http://localhost:4566' } })

    expect((await cargarConfiguracion()).cognito.endpoint).toBe('http://localhost:4566')
  })

  it('falla si el archivo no existe', async () => {
    responderCon(404, {})

    await expect(cargarConfiguracion()).rejects.toThrow('config.json')
  })

  it.each([
    ['sin cognito', {}],
    ['sin región', { cognito: { ...enAWS.cognito, region: undefined } }],
    ['sin cliente de pasajeros', { cognito: { ...enAWS.cognito, clientePasajeros: '' } }],
    ['con un cliente que no es texto', { cognito: { ...enAWS.cognito, clientePersonal: 42 } }],
    ['con un endpoint que no es texto', { cognito: { ...enAWS.cognito, endpoint: true } }],
  ])('rechaza una configuración %s', async (_caso, cuerpo) => {
    responderCon(200, cuerpo)

    await expect(cargarConfiguracion()).rejects.toThrow('configuración')
  })
})

describe('cargarConfiguracion con tiempo real', () => {
  const tiempoReal = { host: 'api.appsync-api.ejemplo.test', url: 'wss://api.appsync-realtime-api.ejemplo.test/event/realtime' }

  it('lee las direcciones del tiempo real', async () => {
    responderCon(200, { ...enAWS, tiempoReal })

    expect((await cargarConfiguracion()).tiempoReal).toEqual(tiempoReal)
  })

  it('rechaza un tiempo real incompleto', async () => {
    responderCon(200, { ...enAWS, tiempoReal: { host: tiempoReal.host } })

    await expect(cargarConfiguracion()).rejects.toThrow('tiempo real')
  })
})
