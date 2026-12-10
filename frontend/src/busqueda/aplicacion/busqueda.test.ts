import { describe, expect, it, vi } from 'vitest'

import { BusquedaInvalidaError } from '../dominio/errores'
import type { Oferta, Viaje } from '../dominio/viaje'
import { crearBusqueda } from './busqueda'
import type { ApiBusqueda } from './puertos'

function viaje(salidaId: number): Viaje {
  const hora = new Date('2026-12-11T10:00:00Z')
  return {
    salidaId,
    sube: { orden: 1, ciudad: 'Lima', terminal: 'Terminal Lima', hora },
    baja: { orden: 2, ciudad: 'Trujillo', terminal: 'Terminal Trujillo', hora },
    duracionMinutos: 540,
    precioDesdeCentimos: 4500,
    servicios: [{ tipoAsiento: 'Semicama', precioCentimos: 4500 }],
    asientosLibres: 30,
  }
}

function oferta(salidaId: number): Oferta {
  return { viajes: [viaje(salidaId)], conexiones: [] }
}

function apiEnMemoria(): ApiBusqueda & { pedidos: string[] } {
  const pedidos: string[] = []
  return {
    pedidos,
    ciudades: async () => ['Lima', 'Trujillo'],
    viajes: async (origen, destino, fecha) => {
      pedidos.push(`${origen}-${destino}-${fecha}`)
      return oferta(pedidos.length)
    },
    ficha: async (salidaId, sube, baja) => {
      pedidos.push(`ficha ${salidaId} de ${sube} a ${baja}`)
      return { salidaId, recorrido: [], embarque: { nombre: 'Terminal Trujillo', ciudad: 'Trujillo', direccion: '', referencia: '' }, presentarse: new Date(0), pisos: [], fotos: [] }
    },
    servicios: async (salidaId, sube, baja) => {
      pedidos.push(`servicios ${salidaId} de ${sube} a ${baja}`)
      const { servicios: _, asientosLibres: __, precioDesdeCentimos: ___, ...resto } = viaje(salidaId)
      return { ...resto, comodidades: ['wifi'], servicios: [{ tipoAsiento: 'Semicama', pisos: [1], precioCentimos: 4500, asientosLibres: 30, agotado: false }] }
    },
  }
}

const ahora = () => new Date('2026-12-09T15:00:00Z')

describe('busqueda.buscar', () => {
  it('busca solo la ida si no hay regreso', async () => {
    const api = apiEnMemoria()

    const resultado = await crearBusqueda({ api, ahora }).buscar({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-11' })

    expect(api.pedidos).toEqual(['Lima-Trujillo-2026-12-11'])
    expect(resultado).toEqual({ ida: oferta(1) })
  })

  it('con regreso busca también la vuelta en sentido contrario', async () => {
    const api = apiEnMemoria()

    const resultado = await crearBusqueda({ api, ahora }).buscar({
      origen: 'Lima',
      destino: 'Trujillo',
      fecha: '2026-12-11',
      regreso: '2026-12-14',
    })

    expect(api.pedidos).toEqual(['Lima-Trujillo-2026-12-11', 'Trujillo-Lima-2026-12-14'])
    expect(resultado).toEqual({ ida: oferta(1), vuelta: oferta(2) })
  })

  it('pide la ida y la vuelta a la vez, sin esperar una para pedir la otra', async () => {
    const api = apiEnMemoria()
    const viajes = vi.fn<ApiBusqueda['viajes']>(() => new Promise(() => {}))
    api.viajes = viajes

    void crearBusqueda({ api, ahora }).buscar({ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-11', regreso: '2026-12-14' })

    expect(viajes).toHaveBeenCalledTimes(2)
  })

  it('no llama a la API si la búsqueda no es válida', async () => {
    const api = apiEnMemoria()

    const busqueda = crearBusqueda({ api, ahora }).buscar({ origen: 'Lima', destino: 'Lima', fecha: '2026-12-11' })

    await expect(busqueda).rejects.toThrow(BusquedaInvalidaError)
    await expect(busqueda).rejects.toMatchObject({ motivo: 'misma-ciudad' })
    expect(api.pedidos).toEqual([])
  })
})

describe('busqueda.ciudades', () => {
  it('devuelve las ciudades de la API', async () => {
    expect(await crearBusqueda({ api: apiEnMemoria(), ahora }).ciudades()).toEqual(['Lima', 'Trujillo'])
  })
})

describe('busqueda.hoy', () => {
  it('es la fecha de Lima aunque en UTC ya sea el día siguiente', () => {
    const tarde = () => new Date('2026-12-10T03:00:00Z')

    expect(crearBusqueda({ api: apiEnMemoria(), ahora: tarde }).hoy()).toBe('2026-12-09')
  })
})

describe('busqueda.servicios', () => {
  it('pide a la API los servicios del tramo elegido', async () => {
    const api = apiEnMemoria()

    const detalle = await crearBusqueda({ api, ahora }).servicios(7, 2, 3)

    expect(api.pedidos).toEqual(['servicios 7 de 2 a 3'])
    expect(detalle.servicios.map((s) => s.tipoAsiento)).toEqual(['Semicama'])
  })
})

describe('busqueda.ficha', () => {
  it('pide a la API la ficha del tramo elegido', async () => {
    const api = apiEnMemoria()

    const ficha = await crearBusqueda({ api, ahora }).ficha(7, 2, 3)

    expect(api.pedidos).toEqual(['ficha 7 de 2 a 3'])
    expect(ficha.embarque.nombre).toBe('Terminal Trujillo')
  })
})
