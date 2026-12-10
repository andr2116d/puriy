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

const viajeConvertido = {
  ...viajeDeLaApi,
  sube: { ...viajeDeLaApi.sube, hora: new Date('2026-12-11T10:00:00Z') },
  baja: { ...viajeDeLaApi.baja, hora: new Date('2026-12-11T14:00:00Z') },
}

describe('apiBusqueda.viajes', () => {
  it('pide los viajes sin token y convierte las horas', async () => {
    const fetchSimulado = responderCon(200, { viajes: [viajeDeLaApi], conexiones: [] })

    const oferta = await crearApiBusqueda().viajes('Trujillo', 'Chiclayo', '2026-12-11')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/viajes?origen=Trujillo&destino=Chiclayo&fecha=2026-12-11')
    expect(oferta).toEqual({ viajes: [viajeConvertido], conexiones: [] })
  })

  it('trae las conexiones con sus dos viajes', async () => {
    const conexion = { primero: viajeDeLaApi, segundo: viajeDeLaApi, esperaMinutos: 90, duracionMinutos: 570, precioDesdeCentimos: 6800 }
    responderCon(200, { viajes: [], conexiones: [conexion] })

    const oferta = await crearApiBusqueda().viajes('Trujillo', 'Piura', '2026-12-11')

    expect(oferta.conexiones).toEqual([
      { primero: viajeConvertido, segundo: viajeConvertido, esperaMinutos: 90, duracionMinutos: 570, precioDesdeCentimos: 6800 },
    ])
  })

  it('rechaza una conexión incompleta', async () => {
    responderCon(200, { viajes: [], conexiones: [{ primero: viajeDeLaApi, segundo: viajeDeLaApi }] })

    await expect(crearApiBusqueda().viajes('Trujillo', 'Piura', '2026-12-11')).rejects.toThrow('conexión incompleta')
  })

  it('codifica las ciudades con tildes y espacios', async () => {
    const fetchSimulado = responderCon(200, { viajes: [], conexiones: [] })

    await crearApiBusqueda().viajes('Tingo María', 'Huánuco', '2026-12-11')

    expect(fetchSimulado).toHaveBeenCalledWith('/api/viajes?origen=Tingo+Mar%C3%ADa&destino=Hu%C3%A1nuco&fecha=2026-12-11')
  })

  it('rechaza un viaje incompleto', async () => {
    responderCon(200, { viajes: [{ ...viajeDeLaApi, servicios: undefined }], conexiones: [] })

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

describe('apiBusqueda.servicios', () => {
  const detalleDeLaApi = {
    salidaId: 7,
    sube: viajeDeLaApi.sube,
    baja: viajeDeLaApi.baja,
    duracionMinutos: 240,
    comodidades: ['wifi', 'baño'],
    servicios: [
      { tipoAsiento: 'Cama 140°', pisos: [2], precioCentimos: 3400, asientosLibres: 0, agotado: true },
      { tipoAsiento: 'Cama 160°', pisos: [1], precioCentimos: 4500, asientosLibres: 11, agotado: false },
    ],
  }

  it('pide los servicios del tramo sin token y convierte las horas', async () => {
    const fetchSimulado = responderCon(200, detalleDeLaApi)

    const detalle = await crearApiBusqueda().servicios(7, 2, 3)

    expect(fetchSimulado).toHaveBeenCalledWith('/api/viajes/7/servicios?sube=2&baja=3')
    expect(detalle).toEqual({ ...detalleDeLaApi, sube: viajeConvertido.sube, baja: viajeConvertido.baja })
  })

  it.each([
    [404, 'No encontramos ese viaje. Vuelve a buscar.'],
    [409, 'Este viaje ya no está a la venta. Elige otro horario.'],
  ])('con %i trae el mensaje de la API para el pasajero', async (estado, mensaje) => {
    responderCon(estado, { error: mensaje })

    await expect(crearApiBusqueda().servicios(7, 2, 3)).rejects.toEqual(new BusquedaRechazadaError(mensaje))
  })

  it('rechaza un servicio incompleto', async () => {
    responderCon(200, { ...detalleDeLaApi, servicios: [{ tipoAsiento: 'Cama 160°' }] })

    await expect(crearApiBusqueda().servicios(7, 2, 3)).rejects.toThrow('incompleto')
  })
})
