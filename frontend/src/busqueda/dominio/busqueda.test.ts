import { describe, expect, it } from 'vitest'

import { hoyEnLima, revisarBusqueda, sumarDias } from './busqueda'

describe('hoyEnLima', () => {
  it('cuenta el día en la hora de Lima aunque en UTC ya sea mañana', () => {
    expect(hoyEnLima(new Date('2026-12-10T03:30:00Z'))).toBe('2026-12-09')
  })
})

describe('sumarDias', () => {
  it('pasa de mes y de año', () => {
    expect(sumarDias('2026-12-30', 3)).toBe('2027-01-02')
  })
})

describe('revisarBusqueda', () => {
  const hoy = '2026-12-09'
  const valida = { origen: 'Trujillo', destino: 'Chiclayo', fecha: '2026-12-10' }

  it('acepta una búsqueda de solo ida', () => {
    expect(revisarBusqueda(valida, hoy)).toBeNull()
  })

  it.each([
    ['falta-ciudad', { ...valida, origen: '' }],
    ['misma-ciudad', { ...valida, destino: 'trujillo' }],
    ['fecha-invalida', { ...valida, fecha: '' }],
    ['fecha-pasada', { ...valida, fecha: '2026-12-08' }],
    ['fecha-lejana', { ...valida, fecha: '2027-03-10' }],
    ['regreso-antes', { ...valida, regreso: '2026-12-09' }],
    ['regreso-lejano', { ...valida, regreso: '2027-03-10' }],
  ])('rechaza con %s', (motivo, pedido) => {
    expect(revisarBusqueda(pedido, hoy)).toBe(motivo)
  })

  it('acepta hoy y el último de los 90 días', () => {
    expect(revisarBusqueda({ ...valida, fecha: hoy }, hoy)).toBeNull()
    expect(revisarBusqueda({ ...valida, fecha: '2027-03-09' }, hoy)).toBeNull()
  })

  it('acepta volver el mismo día de la ida', () => {
    expect(revisarBusqueda({ ...valida, regreso: valida.fecha }, hoy)).toBeNull()
  })
})
