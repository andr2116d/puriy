import { afterEach, describe, expect, it, vi } from 'vitest'

import { BusquedaRechazadaError } from '../dominio/errores'
import { crearApiBusqueda } from './apiBusqueda'

function responderCon(estado: number, cuerpo: unknown) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

const viajeDeLaApi = {
  salidaId: 7,
  sube: { orden: 2, ciudad: 'Trujillo', terminal: 'Terminal Trujillo', hora: '2026-12-11T05:00:00-05:00' },
  baja: { orden: 3, ciudad: 'Chiclayo', terminal: 'Terminal Chiclayo', hora: '2026-12-11T09:00:00-05:00' },
  duracionMinutos: 240,
  precioDesdeCentimos: 3400,
  servicios: [{ tipoAsiento: 'Cama 140°', precioCentimos: 3400 }],
  asientosLibres: 13,
}

describe('apiBusqueda.viajes', () => {
  it('pide los viajes sin token y convierte las horas', async () => {
    const fetchSimulado = responderCon(200, [viajeDeLaApi])

    const viajes = await crearApiBusqueda().viajes('Trujillo', 'Chiclayo', '2026-12-11')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11')
    expect(viajes).toEqual([
      {
        ...viajeDeLaApi,
        sube: { ...viajeDeLaApi.sube, hora: new Date('2026-12-11T10:00:00Z') },
        baja: { ...viajeDeLaApi.baja, hora: new Date('2026-12-11T14:00:00Z') },
      },
    ])
  })

  it('codifica las ciudades con tildes y espacios', async () => {
    const fetchSimulado = responderCon(200, [])

    await crearApiBusqueda().viajes('Tingo María', 'Huánuco', '2026-12-11')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/viajes?origen=Tingo+Mar%C3%ADa&destino=Hu%C3%A1nuco&fecha=2026-12-11')
  })

  it('rechaza un viaje incompleto', async () => {
    responderCon(200, [{ ...viajeDeLaApi, servicios: undefined }])

    await expect(crearApiBusqueda().viajes('Trujillo', 'Chiclayo', '2026-12-11')).rejects.toThrow('viaje incompleto')
  })

  it('traduce el rechazo de la API con su mensaje', async () => {
    responderCon(400, { error: 'Elige una fecha desde hoy.' })

    const pedido = crearApiBusqueda().viajes('Trujillo', 'Chiclayo', '2026-12-08')

    await expect(pedido).rejects.toThrow(BusquedaRechazadaError)
    await expect(pedido).rejects.toThrow('Elige una fecha desde hoy.')
  })

  it('falla si la API se cae', async () => {
    responderCon(500, { error: 'Internal Server Error' })

    await expect(crearApiBusqueda().viajes('Trujillo', 'Chiclayo', '2026-12-11')).rejects.toThrow('500')
  })
})

describe('apiBusqueda.ciudades', () => {
  it('devuelve la lista de ciudades', async () => {
    const fetchSimulado = responderCon(200, ['Chiclayo', 'Lima'])

    expect(await crearApiBusqueda().ciudades()).toEqual(['Chiclayo', 'Lima'])
    expect(fetchSimulado).toHaveBeenCalledWith('/api/ciudades')
  })

  it('rechaza una lista que no es de textos', async () => {
    responderCon(200, [1, 2])

    await expect(crearApiBusqueda().ciudades()).rejects.toThrow('ciudades')
  })
})
