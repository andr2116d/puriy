import { describe, expect, it, vi } from 'vitest'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import type { ResumenDeViajes } from '../dominio/resumen'
import type { Sesiones } from './puertos'
import type { ApiResumen } from './puertosResumen'
import { crearResumen } from './resumen'

const resumen: ResumenDeViajes = {
  viajes: 3,
  totalCentimos: 13500,
  rutaFrecuente: { origen: 'Lima', destino: 'Trujillo', veces: 2 },
  tipoMasUsado: 'Cama 160°',
}

function armar(sesiones?: Sesiones) {
  const api: ApiResumen = { miResumen: vi.fn<ApiResumen['miResumen']>(async () => resumen) }
  const conSesion: Sesiones = sesiones ?? { conSesion: (usar) => usar('token-1') }
  return { api, servicio: crearResumen({ api, sesiones: conSesion }) }
}

describe('resumen.miResumen', () => {
  it('pide el resumen con el token de la sesión', async () => {
    const { api, servicio } = armar()

    expect(await servicio.miResumen()).toBe(resumen)
    expect(api.miResumen).toHaveBeenCalledWith('token-1')
  })

  it('no pide nada si no hay sesión', async () => {
    const { api, servicio } = armar({
      conSesion: async () => {
        throw new SesionVencidaError()
      },
    })

    await expect(servicio.miResumen()).rejects.toBeInstanceOf(SesionVencidaError)
    expect(api.miResumen).not.toHaveBeenCalled()
  })
})