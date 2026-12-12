import { describe, expect, it } from 'vitest'

import { campo, fecha, lista, monto, numero, texto, unoDe } from './leerJson'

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

  it('lee montos, opciones y listas solo si vienen completos', () => {
    const caja = { total: 0, medio: 'yape', ventas: [{ total: 1 }] }

    expect(monto(caja, 'total')).toBe(0)
    expect(unoDe(['efectivo', 'yape'], caja, 'medio')).toBe('yape')
    expect(lista(caja, 'ventas', (venta) => monto(venta, 'total'))).toEqual([1])
    for (const leer of [() => monto(caja, 'falta'), () => unoDe(['efectivo'], caja, 'medio'), () => lista(caja, 'total', String)]) {
      expect(leer).toThrow('incompletos')
    }
  })

  it('no falla si la respuesta no es un objeto', () => {
    expect(campo(null, 'ciudad')).toBeUndefined()
    expect(campo('Lima', 'ciudad')).toBeUndefined()
    expect(numero(undefined, 'precio')).toBeUndefined()
  })
})
