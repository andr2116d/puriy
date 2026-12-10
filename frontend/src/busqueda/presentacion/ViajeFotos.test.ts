import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'

import type { FotoDelBus } from '../dominio/ficha'
import ViajeFotos from './ViajeFotos.vue'

const origen = 'https://d123.cloudfront.net/fotos'

function foto(nombre: string): FotoDelBus {
  return {
    versiones: [
      { ancho: 400, url: `${origen}/400/buses/1/${nombre}.jpg` },
      { ancho: 800, url: `${origen}/800/buses/1/${nombre}.jpg` },
    ],
  }
}

describe('ViajeFotos', () => {
  it('muestra cada foto del bus con sus versiones y nunca la original', () => {
    const imagenes = mount(ViajeFotos, { props: { fotos: [foto('a'), foto('b')] } }).findAll('img')

    expect(imagenes).toHaveLength(2)
    expect(imagenes[0]?.attributes('srcset')).toBe(`${origen}/400/buses/1/a.jpg 400w, ${origen}/800/buses/1/a.jpg 800w`)
    expect(imagenes[0]?.attributes('src')).toBe(`${origen}/800/buses/1/a.jpg`)
    for (const imagen of imagenes) {
      expect(imagen.html()).not.toContain('originales')
    }
  })

  it('CP03: en un celular el navegador elige la versión de 800 px por el ancho que ocupa la foto', () => {
    const imagen = mount(ViajeFotos, { props: { fotos: [foto('a')] } }).get('img')

    // En un celular la foto ocupa el 85 % de la pantalla: 375 px a 2x piden 638 px y toca la de 800.
    expect(imagen.attributes('sizes')).toBe('(min-width: 768px) 340px, 85vw')
  })

  it('carga las fotos cuando se acercan a la pantalla y reserva su espacio', () => {
    const imagen = mount(ViajeFotos, { props: { fotos: [foto('a')] } }).get('img')

    expect(imagen.attributes('loading')).toBe('lazy')
    expect(imagen.attributes('decoding')).toBe('async')
    expect(imagen.attributes('width')).toBe('800')
    expect(imagen.attributes('height')).toBe('600')
    expect(imagen.attributes('alt')).toBe('Foto 1 de 1 del bus')
  })

  it('quita una foto que no carga sin romper las demás', async () => {
    const galeria = mount(ViajeFotos, { props: { fotos: [foto('a'), foto('b')] } })

    await galeria.findAll('img')[0]?.trigger('error')

    expect(galeria.findAll('img')).toHaveLength(1)
    expect(galeria.get('img').attributes('src')).toContain('/b.jpg')
  })

  it('avisa si el bus todavía no tiene fotos', () => {
    const galeria = mount(ViajeFotos, { props: { fotos: [] } })

    expect(galeria.find('img').exists()).toBe(false)
    expect(galeria.text()).toContain('Este bus todavía no tiene fotos.')
  })
})
