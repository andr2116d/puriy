import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import ViajePisos from './ViajePisos.vue'

const texto = (pisos: { numero: number; tipoAsiento: string; asientos: number }[]) =>
  mount(ViajePisos, { props: { pisos } })
    .text()
    .replace(/\s+/g, ' ')

describe('ViajePisos', () => {
  it('dice cuántos pisos tiene el bus y el tipo de asiento de cada uno', () => {
    const pisos = mount(ViajePisos, {
      props: {
        pisos: [
          { numero: 1, tipoAsiento: 'Cama 160°', asientos: 12 },
          { numero: 2, tipoAsiento: 'Cama 140°', asientos: 40 },
        ],
      },
    })

    expect(pisos.get('[data-test="cuantos"]').text()).toBe('Bus de 2 pisos')
    const partes = (campo: string) => pisos.findAll(`[data-test="${campo}"]`).map((parte) => parte.text())
    expect(partes('numero')).toEqual(['Piso 1', 'Piso 2'])
    expect(partes('tipo')).toEqual(['Cama 160°', 'Cama 140°'])
    expect(partes('asientos')).toEqual(['12 asientos', '40 asientos'])
  })

  it('nombra en singular un bus de un piso y un piso de un asiento', () => {
    expect(texto([{ numero: 1, tipoAsiento: 'Semicama', asientos: 1 }])).toContain('Bus de 1 piso')
    expect(texto([{ numero: 1, tipoAsiento: 'Semicama', asientos: 1 }])).toContain('1 asiento')
  })
})
