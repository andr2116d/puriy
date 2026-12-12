import { describe, expect, it, vi } from 'vitest'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import type { PaginaDeViajes } from '../dominio/viaje'
import type { ApiViajes, Sesiones } from './puertos'
import { crearViajes } from './viajes'

const pagina: PaginaDeViajes = {
  viajes: [
    {
      codigo: 'venta-1',
      origen: 'Lima',
      destino: 'Trujillo',
      saleEn: new Date('2027-01-12T20:00:00Z'),
      terminal: 'Terminal Plaza Norte',
      asientos: [{ numero: 2, piso: 1, tipo: 'Cama 160°' }, { numero: 3, piso: 1, tipo: 'Cama 160°' }],
      totalCentimos: 9000,
      estado: 'pagado',
      documentos: { boletosListos: [], comprobanteListo: false },
    },
  ],
  hayMas: false,
}

function armar(sesiones?: Sesiones) {
  const api: ApiViajes = {
    misViajes: vi.fn<ApiViajes['misViajes']>(async () => pagina),
    unViaje: vi.fn<ApiViajes['unViaje']>(async () => pagina.viajes[0]!),
    descargar: vi.fn<ApiViajes['descargar']>(async () => 'https://s3/boleto'),
  }
  const conSesion: Sesiones = sesiones ?? { conSesion: (usar) => usar('token-1') }
  return { api, viajes: crearViajes({ api, sesiones: conSesion }) }
}

describe('viajes.misViajes', () => {
  it('pide la página con el token de la sesión', async () => {
    const { api, viajes } = armar()

    expect(await viajes.misViajes('anteriores', 2)).toBe(pagina)
    expect(api.misViajes).toHaveBeenCalledWith('token-1', 'anteriores', 2)
  })

  it('no pide nada si no hay sesión', async () => {
    const { api, viajes } = armar({
      conSesion: async () => {
        throw new SesionVencidaError()
      },
    })

    await expect(viajes.misViajes('proximos', 1)).rejects.toBeInstanceOf(SesionVencidaError)
    expect(api.misViajes).not.toHaveBeenCalled()
  })
})
describe('viajes con un solo viaje', () => {
  it('lee de nuevo un viaje con el token de la sesión', async () => {
    const { api, viajes } = armar()

    expect(await viajes.unViaje('venta-1')).toBe(pagina.viajes[0])
    expect(api.unViaje).toHaveBeenCalledWith('token-1', 'venta-1')
  })

  it('pide el enlace de un archivo con el token de la sesión', async () => {
    const { api, viajes } = armar()

    expect(await viajes.descargar('venta-1', { archivo: 'boleto', asiento: 2 })).toBe('https://s3/boleto')
    expect(api.descargar).toHaveBeenCalledWith('token-1', 'venta-1', { archivo: 'boleto', asiento: 2 })
  })
})
