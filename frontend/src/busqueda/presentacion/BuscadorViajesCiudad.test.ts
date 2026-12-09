import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import BuscadorViajesCiudad from './BuscadorViajesCiudad.vue'

const ciudades = ['Chiclayo', 'Huánuco', 'Lima', 'Trujillo']

function montar(modelValue = '') {
  return mount(BuscadorViajesCiudad, {
    props: { modelValue, etiqueta: '¿De dónde sales?', ciudades, 'onUpdate:modelValue': () => {} },
    attachTo: document.body,
  })
}

describe('BuscadorViajesCiudad', () => {
  it('muestra la ciudad aunque se escriba sin tildes', async () => {
    const campo = montar()

    await campo.get('input').setValue('huanuco')

    expect(campo.findAll('[role="option"]').map((o) => o.text())).toEqual(['Huánuco'])
    expect(campo.get('input').attributes('aria-expanded')).toBe('true')
  })

  it('elige una ciudad con un clic', async () => {
    const campo = montar()
    await campo.get('input').setValue('tru')

    await campo.get('[role="option"]').trigger('mousedown')

    expect(campo.emitted('update:modelValue')?.at(-1)).toEqual(['Trujillo'])
    expect(campo.get('input').attributes('aria-expanded')).toBe('false')
  })

  it('elige con las flechas y Enter', async () => {
    const campo = montar()
    const entrada = campo.get('input')
    await entrada.setValue('')
    await entrada.trigger('keydown', { key: 'ArrowDown' })
    await entrada.trigger('keydown', { key: 'ArrowDown' })

    expect(entrada.attributes('aria-activedescendant')).toBe(campo.findAll('[role="option"]')[1]?.attributes('id'))

    await entrada.trigger('keydown', { key: 'Enter' })

    expect(campo.emitted('update:modelValue')?.at(-1)).toEqual(['Huánuco'])
  })

  it('con Enter elige la primera ciudad sugerida', async () => {
    const campo = montar()
    await campo.get('input').setValue('chi')

    await campo.get('input').trigger('keydown', { key: 'Enter' })

    expect(campo.emitted('update:modelValue')?.at(-1)).toEqual(['Chiclayo'])
  })

  it('cierra la lista con Escape', async () => {
    const campo = montar()
    await campo.get('input').setValue('l')

    await campo.get('input').trigger('keydown', { key: 'Escape' })

    expect(campo.find('[role="listbox"]').isVisible()).toBe(false)
  })

  it('al salir del campo vuelve a la ciudad elegida si lo escrito no es una ciudad', async () => {
    const campo = montar('Lima')
    await campo.get('input').setValue('xyz')

    await campo.get('input').trigger('blur')

    expect((campo.get('input').element as HTMLInputElement).value).toBe('Lima')
  })

  it('avisa cuando ninguna ciudad coincide', async () => {
    const campo = montar()

    await campo.get('input').setValue('cusco')

    expect(campo.text()).toContain('No tenemos terminal en esa ciudad.')
  })
})
