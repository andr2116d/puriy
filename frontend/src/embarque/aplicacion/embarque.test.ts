import { describe, expect, it, vi } from 'vitest'

import { SesionVencidaError } from '../../acceso/dominio/errores'
import type { Sesiones } from '../../viajes/aplicacion/puertos'
import { crearEmbarque } from './embarque'
import type { ApiEmbarque } from './puertos'

function armar(sesiones?: Sesiones) {
  const api: ApiEmbarque = { embarcar: vi.fn<ApiEmbarque['embarcar']>(async () => undefined) }
  const conSesion: Sesiones = sesiones ?? { conSesion: (usar) => usar('token-1') }
  return { api, servicio: crearEmbarque({ api, sesiones: conSesion }) }
}

describe('embarque.embarcar', () => {
  it('embarca el codigo en la salida con el token de la sesion', async () => {
    const { api, servicio } = armar()

    await servicio.embarcar(12, '7:14')

    expect(api.embarcar).toHaveBeenCalledWith('token-1', 12, '7:14')
  })

  it('no embarca nada si no hay sesion', async () => {
    const { api, servicio } = armar({
      conSesion: async () => {
        throw new SesionVencidaError()
      },
    })

    await expect(servicio.embarcar(12, '7:14')).rejects.toBeInstanceOf(SesionVencidaError)
    expect(api.embarcar).not.toHaveBeenCalled()
  })
})