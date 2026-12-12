import { describe, expect, it, vi } from 'vitest'

import type { VentaPorAnular } from '../dominio/anulacion'
import { crearAnulaciones } from './anulaciones'
import type { ApiAnulaciones } from './puertos'

describe('anulaciones', () => {
  it('busca y anula con la sesión del supervisor, sin espacios de más', async () => {
    const api = {
      buscar: vi.fn<ApiAnulaciones['buscar']>(async () => ({ id: 'v-1' }) as VentaPorAnular),
      anular: vi.fn<ApiAnulaciones['anular']>(async () => 'devuelta'),
    }
    const anulaciones = crearAnulaciones({ api, sesiones: { conSesion: (usar) => usar('token') } })

    const venta = await anulaciones.buscar(' k7q2mp ')

    expect(await anulaciones.anular(venta, ' no viaja ')).toBe('devuelta')
    expect(api.buscar).toHaveBeenCalledWith('token', 'K7Q2MP')
    expect(api.anular).toHaveBeenCalledWith('token', 'v-1', 'no viaja')
  })
})
