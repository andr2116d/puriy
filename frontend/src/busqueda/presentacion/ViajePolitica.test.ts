import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import ViajePolitica from './ViajePolitica.vue'

describe('ViajePolitica', () => {
  const politica = mount(ViajePolitica)

  it('resume la postergación y la anulación en dos partes que se abren', () => {
    expect(politica.findAll('details summary').map((titulo) => titulo.text())).toEqual(['Postergar o cambiar de nombre', 'Anular'])
  })

  it('muestra cada punto de la política', () => {
    const puntos = politica.findAll('details li').map((punto) => punto.text())

    expect(puntos).toHaveLength(8)
    expect(puntos[0]).toContain('24 horas antes de la salida')
    expect(puntos.at(-1)).toBe('La devolución sigue la política de Puriy.')
  })

  it('deja abierta la primera parte y cerrada la segunda', () => {
    const [postergar, anular] = politica.findAll('details')

    expect(postergar?.attributes('open')).toBeDefined()
    expect(anular?.attributes('open')).toBeUndefined()
  })
})
