import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import type { PedidoBusqueda } from '../dominio/busqueda'
import BuscadorViajes from './BuscadorViajes.vue'

const ciudades = ['Chiclayo', 'Lima', 'Trujillo']

function montar(inicial: PedidoBusqueda = { origen: 'Trujillo', destino: 'Lima', fecha: '2026-12-10' }) {
  return mount(BuscadorViajes, { props: { ciudades, hoy: '2026-12-09', inicial }, attachTo: document.body })
}

describe('BuscadorViajes', () => {
  it('busca solo la ida con lo elegido', async () => {
    const buscador = montar()

    await buscador.get('form').trigger('submit')

    expect(buscador.emitted('buscar')).toEqual([[{ origen: 'Trujillo', destino: 'Lima', fecha: '2026-12-10' }]])
  })

  it('intercambia el origen y el destino', async () => {
    const buscador = montar()

    await buscador.get('[data-test="intercambiar"]').trigger('click')
    await buscador.get('form').trigger('submit')

    expect(buscador.emitted('buscar')?.[0]).toEqual([{ origen: 'Lima', destino: 'Trujillo', fecha: '2026-12-10' }])
  })

  it('con ida y vuelta pide también la fecha de regreso', async () => {
    const buscador = montar()

    await buscador.get('[data-test="ida-y-vuelta"]').setValue(true)
    await buscador.get('[data-test="regreso"]').setValue('2026-12-14')
    await buscador.get('form').trigger('submit')

    expect(buscador.emitted('buscar')?.[0]).toEqual([{ origen: 'Trujillo', destino: 'Lima', fecha: '2026-12-10', regreso: '2026-12-14' }])
  })

  it('no busca y lo explica si el origen y el destino son iguales', async () => {
    const buscador = montar({ origen: 'Lima', destino: 'Lima', fecha: '2026-12-10' })

    await buscador.get('form').trigger('submit')

    expect(buscador.emitted('buscar')).toBeUndefined()
    expect(buscador.get('[role="alert"]').text()).toBe('El origen y el destino deben ser distintos.')
  })

  it('solo deja elegir fechas desde hoy hasta 90 días después', () => {
    const fecha = montar().get('[data-test="fecha"]')

    expect(fecha.attributes('min')).toBe('2026-12-09')
    expect(fecha.attributes('max')).toBe('2027-03-09')
  })
})
