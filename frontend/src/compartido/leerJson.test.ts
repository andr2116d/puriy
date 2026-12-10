import { describe, expect, it } from 'vitest'

import { campo, fecha, numero, texto } from './leerJson'

describe('leerJson', () => {
  const cuerpo = { precio: 4500, ciudad: 'Lima', sale: '2026-12-10T08:00:00-05:00', vacio: null }

  it('lee cada campo con su tipo', () => {
    expect(campo(cuerpo, 'ciudad')).toBe('Lima')
    expect(numero(cuerpo, 'precio')).toBe(4500)
    expect(texto(cuerpo, 'ciudad')).toBe('Lima')
    expect(fecha(cuerpo, 'sale')).toEqual(new Date('2026-12-10T13:00:00Z'))
  })

  it('devuelve undefined si el campo falta o es de otro tipo', () => {
    expect(numero(cuerpo, 'ciudad')).toBeUndefined()
    expect(texto(cuerpo, 'precio')).toBeUndefined()
    expect(fecha(cuerpo, 'ciudad')).toBeUndefined()
    expect(fecha(cuerpo, 'falta')).toBeUndefined()
  })

  it('no falla si la respuesta no es un objeto', () => {
    expect(campo(null, 'ciudad')).toBeUndefined()
    expect(campo('Lima', 'ciudad')).toBeUndefined()
    expect(numero(undefined, 'precio')).toBeUndefined()
  })
})
