import { describe, expect, it } from 'vitest'

import { aCentimos, hayEnlacesPorPagar, revisarMonto, type Caja, type EstadoEnlace } from './caja'

describe('aCentimos', () => {
  it.each([
    ['120', 12000],
    ['120.5', 12050],
    ['120,50', 12050],
    [' 0 ', 0],
    ['0.05', 5],
  ])('lee %s', (escrito, centimos) => {
    expect(aCentimos(escrito)).toBe(centimos)
  })

  it.each(['', '-5', '12.345', '1,200.00', 'S/ 10', '1e3', '9999999'])('no adivina %s', (escrito) => {
    expect(aCentimos(escrito)).toBeNull()
  })
})

describe('revisarMonto', () => {
  it('en efectivo resta el total de lo que entregó el cliente', () => {
    expect(revisarMonto('efectivo', '100', 9000)).toEqual({ vueltoCentimos: 1000, error: '' })
    expect(revisarMonto('efectivo', '90', 9000)).toEqual({ vueltoCentimos: 0, error: '' })
  })

  it('no deja cobrar menos del total ni un monto mal escrito', () => {
    expect(revisarMonto('efectivo', '89.99', 9000).error).toContain('no alcanza')
    expect(revisarMonto('efectivo', '', 9000).error).toContain('Escribe el monto')
  })

  it.each(['tarjeta', 'yape'] as const)('con %s el monto tiene que ser justo', (medio) => {
    expect(revisarMonto(medio, '90', 9000)).toEqual({ vueltoCentimos: 0, error: '' })
    expect(revisarMonto(medio, '100', 9000).error).toContain('igual al total')
    expect(revisarMonto(medio, '80', 9000).error).toContain('igual al total')
  })
})

describe('hayEnlacesPorPagar', () => {
  const con = (estado: EstadoEnlace) => ({ enlaces: [{ estado, montoCentimos: 1, segundosRestantes: 0 }] }) as unknown as Caja

  it('cuenta los pendientes y los que el banco no resolvió', () => {
    expect(['pendiente', 'en_revision', 'pagado', 'vencido'].map((e) => hayEnlacesPorPagar(con(e as EstadoEnlace)))).toEqual([true, true, false, false])
  })
})
