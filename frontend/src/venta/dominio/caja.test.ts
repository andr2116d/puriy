import { describe, expect, it } from 'vitest'

import { aCentimos, hayEnlacesPorPagar, vueltoDe, type Caja, type EstadoEnlace } from './caja'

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

describe('vueltoDe', () => {
  it('resta el total de lo que entregó el cliente', () => {
    expect(vueltoDe('100', 9000)).toEqual({ centimos: 1000, error: '' })
    expect(vueltoDe('90', 9000)).toEqual({ centimos: 0, error: '' })
  })

  it('explica por qué no se puede cobrar', () => {
    expect(vueltoDe('89.99', 9000).error).toContain('no alcanza')
    expect(vueltoDe('', 9000).error).toContain('Escribe cuánto')
  })
})

describe('hayEnlacesPorPagar', () => {
  const con = (estado: EstadoEnlace) => ({ enlaces: [{ estado, montoCentimos: 1, segundosRestantes: 0 }] }) as unknown as Caja

  it('cuenta los pendientes y los que el banco no resolvió', () => {
    expect(['pendiente', 'en_revision', 'pagado', 'vencido'].map((e) => hayEnlacesPorPagar(con(e as EstadoEnlace)))).toEqual([true, true, false, false])
  })
})
