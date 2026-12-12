import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import ViajePreferenciales from './ViajePreferenciales.vue'

describe('ViajePreferenciales', () => {
  const preferenciales = mount(ViajePreferenciales)

  it('dice quiénes pueden usar los asientos preferenciales', () => {
    expect(preferenciales.findAll('li').map((persona) => persona.text())).toEqual([
      'Personas con discapacidad',
      'Mujeres embarazadas',
      'Adultos mayores',
    ])
  })

  it('dice dónde se ven y que se confirman en el embarque', () => {
    expect(preferenciales.text()).toContain('mapa de asientos')
    expect(preferenciales.text()).toContain('El personal los confirma en el embarque.')
  })
})
