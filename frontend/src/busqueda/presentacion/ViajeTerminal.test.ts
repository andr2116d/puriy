import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import type { TerminalDeEmbarque } from '../dominio/ficha'
import ViajeTerminal from './ViajeTerminal.vue'

const trujillo: TerminalDeEmbarque = {
  nombre: 'Terminal Trujillo',
  ciudad: 'Trujillo',
  direccion: 'Av. España 2650',
  referencia: 'Frente al óvalo Larco',
}

function montar(embarque: TerminalDeEmbarque = trujillo) {
  return mount(ViajeTerminal, { props: { embarque, presentarse: new Date('2026-12-11T04:30:00-05:00') } })
}

describe('ViajeTerminal', () => {
  it('muestra la terminal con su dirección y referencia', () => {
    const texto = montar().text()

    expect(texto).toContain('Terminal Trujillo')
    expect(texto).toContain('Av. España 2650, Trujillo')
    expect(texto).toContain('Frente al óvalo Larco')
  })

  it('dice a qué hora presentarse, 30 minutos antes', () => {
    const presentarse = montar().find('[data-test="presentarse"]')

    expect(presentarse.text()).toContain('Preséntate a las 04:30')
    expect(presentarse.text()).toContain('30 minutos antes')
  })

  it('lleva al mapa en otra pestaña sin dar acceso a la página', () => {
    const mapa = montar().find('a[data-test="mapa"]')

    expect(mapa.text()).toContain('Ver en el mapa')
    expect(mapa.attributes('href')).toContain('https://www.google.com/maps/search/?api=1&query=')
    expect(mapa.attributes('target')).toBe('_blank')
    expect(mapa.attributes('rel')).toBe('noopener noreferrer')
  })

  it('sin dirección no ofrece el mapa ni una línea vacía', () => {
    const terminal = montar({ ...trujillo, direccion: '', referencia: '' })

    expect(terminal.find('[data-test="mapa"]').exists()).toBe(false)
    expect(terminal.find('[data-test="direccion"]').exists()).toBe(false)
    expect(terminal.find('[data-test="referencia"]').exists()).toBe(false)
  })
})
