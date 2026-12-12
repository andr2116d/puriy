import { describe, expect, it } from 'vitest'

import { cambioDePrecio, equipajeIncluido, reconocerComodidad, textoDePisos, totalDeLaCompra } from './servicio'
import { formatearSoles } from './viaje'

describe('reconocerComodidad', () => {
  it.each([
    ['baño', 'bano', 'Baño'],
    ['wifi', 'wifi', 'Wi-Fi'],
    ['Wi-Fi gratis', 'wifi', 'Wi-Fi gratis'],
    ['cargador USB', 'enchufes', 'Cargador USB'],
    ['enchufes', 'enchufes', 'Enchufes'],
    ['pantalla individual', 'pantalla', 'Pantalla individual'],
    ['mantas', 'mantas', 'Mantas'],
    ['alimentos a bordo', 'alimentos', 'Alimentos a bordo'],
    ['refrigerio', 'alimentos', 'Refrigerio'],
  ])('reconoce «%s» como %s', (texto, clave, nombre) => {
    expect(reconocerComodidad(texto)).toEqual({ clave, nombre })
  })

  it('deja con un ícono genérico lo que no reconoce, con su texto', () => {
    expect(reconocerComodidad('aire acondicionado')).toEqual({ clave: 'otra', nombre: 'Aire acondicionado' })
  })

  it('reconoce aunque esté escrito sin tilde', () => {
    expect(reconocerComodidad('bano').clave).toBe('bano')
  })
})

describe('cambioDePrecio', () => {
  it('avisa cuando la tarifa subió después de buscar', () => {
    expect(cambioDePrecio(4500, 5000)).toEqual({ antes: 4500, ahora: 5000, subio: true })
  })

  it('avisa también cuando bajó', () => {
    expect(cambioDePrecio(5000, 4500)).toEqual({ antes: 5000, ahora: 4500, subio: false })
  })

  it('no avisa si el precio es el mismo o no se sabe cuál se vio', () => {
    expect(cambioDePrecio(4500, 4500)).toBeNull()
    expect(cambioDePrecio(undefined, 4500)).toBeNull()
  })
})

describe('totalDeLaCompra', () => {
  it('suma la ida y la vuelta', () => {
    expect(formatearSoles(totalDeLaCompra([4500, 5000])).replace(/\s/g, ' ')).toBe('S/ 95.00')
  })

  it('es el precio del único viaje si es solo de ida', () => {
    expect(totalDeLaCompra([4500])).toBe(4500)
  })
})

describe('textoDePisos', () => {
  it('nombra el piso o los pisos de un servicio', () => {
    expect(textoDePisos([1])).toBe('Piso 1')
    expect(textoDePisos([1, 2])).toBe('Pisos 1 y 2')
  })
})

it('incluye 20 kg en bodega y 5 kg de mano', () => {
  expect(equipajeIncluido).toEqual({ bodegaKg: 20, manoKg: 5 })
})
