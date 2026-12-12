import { describe, expect, it } from 'vitest'

import { asientosTuyos, formatearRestante, pisosDe, totalCentimos, type Asiento } from './mapa'

const asiento = (cambios: Partial<Asiento>): Asiento => ({
  numero: 1,
  piso: 1,
  fila: 1,
  columna: 1,
  tipoAsiento: 'Cama 160°',
  preferencial: false,
  precioCentimos: 4500,
  estado: 'libre',
  ...cambios,
})

const asientos = [
  asiento({ numero: 21, piso: 2, tipoAsiento: 'Semicama 140°', precioCentimos: 3500, estado: 'tuyo' }),
  asiento({ numero: 1, estado: 'tuyo' }),
  asiento({ numero: 2, estado: 'apartado' }),
]

describe('mapa de asientos', () => {
  it('separa los asientos por piso, de abajo hacia arriba', () => {
    expect(pisosDe(asientos).map(({ numero, asientos }) => [numero, asientos.length])).toEqual([
      [1, 2],
      [2, 1],
    ])
  })

  it('suma el precio de cada asiento elegido, en orden de número', () => {
    expect(asientosTuyos(asientos).map((a) => a.numero)).toEqual([1, 21])
    expect(totalCentimos(asientos)).toBe(8000)
  })

  it.each([
    [600, '10:00'],
    [61, '01:01'],
    [0, '00:00'],
    [-3, '00:00'],
  ])('muestra %i segundos como %s', (segundos, texto) => {
    expect(formatearRestante(segundos)).toBe(texto)
  })
})
