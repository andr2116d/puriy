import { beforeEach, describe, expect, it, vi } from 'vitest'

import { crearAlmacenCompra } from './almacenCompra'

beforeEach(() => localStorage.clear())

describe('almacenCompra', () => {
  it('crea la sesión del navegador una sola vez', () => {
    const nueva = vi.fn<() => string>(() => 'sesion-1')
    const almacen = crearAlmacenCompra(localStorage, nueva)

    expect([almacen.sesion(), crearAlmacenCompra(localStorage, nueva).sesion()]).toEqual(['sesion-1', 'sesion-1'])
    expect(nueva).toHaveBeenCalledOnce()
  })

  it('guarda y borra la compra de cada viaje', () => {
    const almacen = crearAlmacenCompra(localStorage, () => 's')
    almacen.guardar('7:1-2', 'c-1')

    expect(almacen.leer('7:1-2')).toBe('c-1')
    almacen.borrar('7:1-2')
    expect(almacen.leer('7:1-2')).toBeNull()
  })
})
