import { afterEach, describe, expect, it, vi } from 'vitest'

import { SesionVencidaError, SinPermisoError } from '../../acceso/dominio/errores'
import { CargaNoDisponibleError } from '../dominio/errores'
import { crearApiProgramacion } from './apiProgramacion'

function responderCon(estado: number, cuerpo: unknown = {}) {
  const fetchSimulado = vi.fn<typeof fetch>(async () => new Response(JSON.stringify(cuerpo), { status: estado }))
  vi.stubGlobal('fetch', fetchSimulado)
  return fetchSimulado
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('apiProgramacion.cargarDatosIniciales', () => {
  it('pide la carga con el token y devuelve lo que se creó', async () => {
    const fetchSimulado = responderCon(200, { rutas: 50, buses: 50, salidas: 350, yaEstaban: false })

    expect(await crearApiProgramacion().cargarDatosIniciales('token-1')).toEqual({
      rutas: 50,
      buses: 50,
      salidas: 350,
      yaEstaban: false,
    })
    expect(fetchSimulado).toHaveBeenCalledWith('/api/admin/datos-iniciales', {
      method: 'POST',
      headers: { Authorization: 'Bearer token-1' },
    })
  })

  it('rechaza una respuesta que no trae los números', async () => {
    responderCon(200, { rutas: '50' })

    await expect(crearApiProgramacion().cargarDatosIniciales('token-1')).rejects.toThrow('resumen de la carga')
  })

  it.each([
    [401, SesionVencidaError],
    [403, SinPermisoError],
    [404, CargaNoDisponibleError],
  ])('traduce la respuesta %i', async (estado, error) => {
    responderCon(estado)

    await expect(crearApiProgramacion().cargarDatosIniciales('token-1')).rejects.toThrow(error)
  })
})

describe('apiProgramacion.proximasSalidas', () => {
  it('pide las salidas con el token y convierte las fechas', async () => {
    const fetchSimulado = responderCon(200, [
      {
        id: 7,
        ruta: 'Lima - Tumbes',
        placa: 'PRY-001',
        saleEn: '2027-01-11T01:00:00Z',
        llegaEn: '2027-01-11T22:00:00Z',
        cancelada: false,
        vendidos: 3,
      },
    ])

    expect(await crearApiProgramacion().proximasSalidas('token-1')).toEqual([
      {
        id: 7,
        ruta: 'Lima - Tumbes',
        placa: 'PRY-001',
        saleEn: new Date('2027-01-11T01:00:00Z'),
        llegaEn: new Date('2027-01-11T22:00:00Z'),
        cancelada: false,
        vendidos: 3,
      },
    ])
    expect(fetchSimulado).toHaveBeenCalledWith('/api/admin/salidas', { headers: { Authorization: 'Bearer token-1' } })
  })

  it('devuelve una lista vacía si no hay salidas', async () => {
    responderCon(200, [])

    expect(await crearApiProgramacion().proximasSalidas('token-1')).toEqual([])
  })

  it('rechaza una salida con una fecha que no se entiende', async () => {
    responderCon(200, [{ id: 7, ruta: 'Lima - Tumbes', placa: 'PRY-001', saleEn: 'mañana', llegaEn: 'luego', cancelada: false, vendidos: 0 }])

    await expect(crearApiProgramacion().proximasSalidas('token-1')).rejects.toThrow('salida')
  })

  it('avisa si la API falla', async () => {
    responderCon(503)

    await expect(crearApiProgramacion().proximasSalidas('token-1')).rejects.toThrow('503')
  })
})
