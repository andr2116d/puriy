import { describe, expect, it } from 'vitest'

import { anulacion, asientosPreferenciales, equipaje, postergacion } from './condiciones'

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

describe('postergacion', () => {
  const texto = postergacion.puntos.join(' ')

  it('resume cuándo y cómo se posterga un pasaje', () => {
    expect(texto).toMatch(/24 horas antes/)
    expect(texto).toMatch(/misma ruta/)
    expect(texto).toMatch(/90 días/)
    expect(texto).toMatch(/diferencia/)
  })

  it('dice que el pasaje se puede pasar a otro nombre en el mismo plazo', () => {
    expect(texto).toMatch(/otro nombre/)
  })

  it('dice qué pasa si la empresa cancela o cambia la salida', () => {
    expect(texto).toMatch(/sin costo/)
    expect(texto).toMatch(/devolución completa/)
  })

  it('no inventa porcentajes', () => {
    expect(texto).not.toMatch(/%/)
  })
})

describe('anulacion', () => {
  const texto = anulacion.puntos.join(' ')

  it('resume quién anula y qué pasajes no se pueden anular', () => {
    expect(texto).toMatch(/supervisor/)
    expect(texto).toMatch(/ya embarcó/)
  })

  it('remite la devolución a la política de Puriy sin inventar porcentajes', () => {
    expect(texto).toMatch(/política de Puriy/)
    expect(texto).not.toMatch(/%/)
  })
})
