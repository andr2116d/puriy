import { describe, expect, it } from 'vitest'

import { esRol, panelDe, type Rol } from './rol'

describe('panelDe', () => {
  it.each<[Rol, string]>([
    ['pasajero', 'mis-viajes'],
    ['agente-ventas', 'venta-terminal'],
    ['agente-embarque', 'embarque'],
    ['supervisor', 'resumen'],
    ['administracion', 'resumen'],
  ])('lleva a %s a su panel %s', (rol, panel) => {
    expect(panelDe(rol)).toBe(panel)
  })
})

describe('esRol', () => {
  it('acepta un rol conocido', () => {
    expect(esRol('supervisor')).toBe(true)
  })

  it.each([['jefe'], [''], [7], [null], [undefined]])('rechaza %j', (valor) => {
    expect(esRol(valor)).toBe(false)
  })
})
