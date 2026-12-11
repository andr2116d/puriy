import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import BasePortada from './BasePortada.vue'

describe('BasePortada', () => {
  it('muestra el antetítulo, el título y el detalle', () => {
    const portada = mount(BasePortada, {
      props: { antetitulo: 'CADA BOLETO, UNA HISTORIA' },
      slots: { default: 'Tus próximos viajes', detalle: 'Tus boletos viven aquí.' },
    })

    expect(portada.get('h1').text()).toBe('Tus próximos viajes')
    expect(portada.text()).toContain('CADA BOLETO, UNA HISTORIA')
    expect(portada.text()).toContain('Tus boletos viven aquí.')
  })

  it('sin detalle no deja un párrafo vacío', () => {
    const portada = mount(BasePortada, { props: { antetitulo: 'A' }, slots: { default: 'B' } })

    expect(portada.find('[data-test="detalle"]').exists()).toBe(false)
  })
})
