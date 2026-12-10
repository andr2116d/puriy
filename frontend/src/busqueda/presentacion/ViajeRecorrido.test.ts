import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import type { ParadaDelRecorrido } from '../dominio/ficha'
import ViajeRecorrido from './ViajeRecorrido.vue'

const ciudades = ['Lima', 'Chimbote', 'Trujillo', 'Pacasmayo', 'Chiclayo', 'Piura', 'Tumbes']

// Lima–Tumbes con una parada cada dos horas desde las 20:00.
function limaTumbes(sube: string, baja: string): ParadaDelRecorrido[] {
  return ciudades.map((ciudad, indice) => ({
    orden: indice + 1,
    ciudad,
    terminal: `Terminal ${ciudad}`,
    hora: new Date(Date.parse('2026-12-10T20:00:00-05:00') + indice * 2 * 3_600_000),
    sube: ciudad === sube,
    baja: ciudad === baja,
  }))
}

function paradas(sube: string, baja: string) {
  return mount(ViajeRecorrido, { props: { recorrido: limaTumbes(sube, baja) } }).findAll('li')
}

describe('ViajeRecorrido', () => {
  it('CP01: en un Trujillo–Chiclayo dentro de Lima–Tumbes, Trujillo dice «Subes aquí» y Chiclayo «Bajas aquí»', () => {
    const items = paradas('Trujillo', 'Chiclayo')

    expect(items.map((item) => item.find('[data-test="marca"]').exists() ? item.find('[data-test="marca"]').text() : '')).toEqual([
      '',
      '',
      'Subes aquí',
      '',
      'Bajas aquí',
      '',
      '',
    ])
  })

  it('muestra todas las paradas con su hora estimada en la hora de Lima', () => {
    const items = paradas('Trujillo', 'Chiclayo')

    expect(items).toHaveLength(7)
    expect(items[0]?.text()).toContain('20:00')
    expect(items[0]?.text()).toContain('Terminal Lima')
    expect(items[6]?.text()).toContain('08:00')
    expect(items[6]?.text()).toContain('Tumbes')
  })

  it('distingue las paradas fuera del tramo del pasajero', () => {
    const items = paradas('Trujillo', 'Chiclayo')

    expect(items.map((item) => item.attributes('data-etapa'))).toEqual(['antes', 'antes', 'sube', 'viaja', 'baja', 'despues', 'despues'])
  })

  it('anuncia la marca a un lector de pantalla junto con la ciudad', () => {
    const trujillo = paradas('Trujillo', 'Chiclayo')[2]

    expect(trujillo?.find('[data-test="marca"]').element.tagName).toBe('STRONG')
  })
})
