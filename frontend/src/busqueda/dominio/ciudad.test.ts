import { describe, expect, it } from 'vitest'

import { ciudadesQueCoinciden } from './ciudad'

const ciudades = ['Chiclayo', 'Chimbote', 'Huánuco', 'Lima', 'Máncora', 'Trujillo']

describe('ciudadesQueCoinciden', () => {
  it('encuentra una ciudad escrita sin tildes', () => {
    expect(ciudadesQueCoinciden(ciudades, 'huanuco')).toEqual(['Huánuco'])
  })

  it('no distingue mayúsculas ni espacios al borde', () => {
    expect(ciudadesQueCoinciden(ciudades, '  MANCORA ')).toEqual(['Máncora'])
  })

  it('pone primero las que empiezan con lo escrito', () => {
    expect(ciudadesQueCoinciden(ciudades, 'ma')).toEqual(['Máncora', 'Lima'])
  })

  it('con el texto vacío devuelve todas', () => {
    expect(ciudadesQueCoinciden(ciudades, '')).toEqual(ciudades)
  })

  it('sin coincidencias devuelve una lista vacía', () => {
    expect(ciudadesQueCoinciden(ciudades, 'Cusco')).toEqual([])
  })
})
