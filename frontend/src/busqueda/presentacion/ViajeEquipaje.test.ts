import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import ViajeEquipaje from './ViajeEquipaje.vue'

describe('ViajeEquipaje', () => {
  const equipaje = mount(ViajeEquipaje)

  it('dice cuánto equipaje está incluido', () => {
    expect(equipaje.get('[data-test="incluido"]').text()).toBe('20 kg en bodega y 5 kg de mano')
  })

  it('lista lo que no se puede llevar', () => {
    expect(equipaje.findAll('[data-test="prohibido"] strong').map((prohibido) => prohibido.text())).toEqual([
      'Inflamables',
      'Armas',
      'Animales sin jaula',
      'Perecibles',
    ])
  })

  it('dice dónde se paga el exceso', () => {
    expect(equipaje.get('[data-test="exceso"]').text()).toBe('El exceso se paga en la terminal según el peso, antes de embarcar.')
  })
})
