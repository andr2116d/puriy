import { beforeEach, describe, expect, it } from 'vitest'
import { createPinia, setActivePinia } from 'pinia'

import type { Viaje } from '../dominio/viaje'
import { usePreciosVistos } from './preciosVistos'

function viaje(salidaId: number, sube: number, baja: number, servicios: Viaje['servicios']): Viaje {
  const hora = new Date('2026-12-11T10:00:00Z')
  return {
    salidaId,
    sube: { orden: sube, ciudad: 'Trujillo', terminal: 'Terminal Trujillo', hora },
    baja: { orden: baja, ciudad: 'Chiclayo', terminal: 'Terminal Chiclayo', hora },
    duracionMinutos: 240,
    precioDesdeCentimos: 4500,
    servicios,
    asientosLibres: 10,
  }
}

beforeEach(() => {
  setActivePinia(createPinia())
})

describe('usePreciosVistos', () => {
  it('recuerda el precio de cada servicio de un viaje en su tramo', () => {
    const precios = usePreciosVistos()

    precios.recordar([viaje(7, 2, 3, [{ tipoAsiento: 'Cama 160°', precioCentimos: 4500 }])])

    expect(precios.visto(7, 2, 3, 'Cama 160°')).toBe(4500)
    expect(precios.visto(7, 1, 3, 'Cama 160°')).toBeUndefined()
    expect(precios.visto(7, 2, 3, 'Semicama')).toBeUndefined()
  })

  it('la búsqueda más reciente reemplaza el precio visto antes', () => {
    const precios = usePreciosVistos()

    precios.recordar([viaje(7, 2, 3, [{ tipoAsiento: 'Cama 160°', precioCentimos: 4500 }])])
    precios.recordar([viaje(7, 2, 3, [{ tipoAsiento: 'Cama 160°', precioCentimos: 5000 }])])

    expect(precios.visto(7, 2, 3, 'Cama 160°')).toBe(5000)
  })
})
