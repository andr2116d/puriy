import { describe, expect, it } from 'vitest'

import { asientosPreferenciales, equipaje } from './condiciones'

describe('equipaje', () => {
  it('incluye 20 kg en bodega y 5 kg de mano', () => {
    expect(equipaje.bodegaKg).toBe(20)
    expect(equipaje.manoKg).toBe(5)
  })

  it('nombra lo que no se puede llevar', () => {
    expect(equipaje.prohibidos.map(({ nombre }) => nombre)).toEqual([
      'Inflamables',
      'Armas',
      'Animales sin jaula',
      'Perecibles',
    ])
  })

  it('dice dónde se paga el exceso sin inventar un monto', () => {
    expect(equipaje.exceso).toBe('El exceso se paga en la terminal según el peso, antes de embarcar.')
    expect(equipaje.exceso).not.toMatch(/S\/|\d/)
  })
})

describe('asientosPreferenciales', () => {
  it('dice quiénes pueden usarlos', () => {
    expect(asientosPreferenciales.para).toEqual([
      'Personas con discapacidad',
      'Mujeres embarazadas',
      'Adultos mayores',
    ])
  })

  it('dice dónde se ven y cuándo se confirman', () => {
    expect(asientosPreferenciales.donde).toMatch(/mapa de asientos/)
    expect(asientosPreferenciales.confirmacion).toMatch(/embarque/)
  })
})
