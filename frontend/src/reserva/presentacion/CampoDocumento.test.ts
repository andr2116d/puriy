import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import type { TipoDocumento } from '@/persona/dominio/persona'
import CampoDocumento from './CampoDocumento.vue'

function montar(error = '') {
  const valores: { tipo?: TipoDocumento; numero?: string } = {}
  const vista = mount(CampoDocumento, {
    props: {
      tipo: 'DNI',
      numero: '',
      campo: 'contacto',
      error,
      'onUpdate:tipo': (tipo: TipoDocumento) => (valores.tipo = tipo),
      'onUpdate:numero': (numero: string) => (valores.numero = numero),
    },
  })
  return { vista, valores }
}

describe('CampoDocumento', () => {
  it('cambia el tipo y el número con los nombres que usa la API', async () => {
    const { vista, valores } = montar()

    await vista.get('[name="contacto.tipoDocumento"]').setValue('CE')
    await vista.get('[name="contacto.numeroDocumento"]').setValue('X1234567')

    expect(valores.tipo).toBe('CE')
    expect(valores.numero).toBe('X1234567')
  })

  it('pide solo números para un DNI', () => {
    const { vista } = montar()

    expect(vista.get('[name="contacto.numeroDocumento"]').attributes('inputmode')).toBe('numeric')
  })

  it('muestra el error del número', () => {
    const { vista } = montar('El DNI debe tener 8 dígitos.')

    expect(vista.text()).toContain('El DNI debe tener 8 dígitos.')
  })
})
