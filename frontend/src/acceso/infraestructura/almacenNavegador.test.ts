import { afterEach, describe, expect, it } from 'vitest'

import type { Sesion } from '../dominio/sesion'
import { crearAlmacenNavegador } from './almacenNavegador'

const sesion: Sesion = {
  grupo: 'personal',
  rol: 'supervisor',
  acceso: 'acceso',
  renovacion: 'renovacion',
  venceEn: 1_796_769_350_000,
}

afterEach(() => {
  localStorage.clear()
})

describe('almacenNavegador', () => {
  it('recuerda la sesión entre pestañas', () => {
    crearAlmacenNavegador(localStorage).guardar(sesion)

    expect(crearAlmacenNavegador(localStorage).leer()).toEqual(sesion)
  })

  it('olvida la sesión al borrarla', () => {
    const almacen = crearAlmacenNavegador(localStorage)
    almacen.guardar(sesion)

    almacen.borrar()

    expect(almacen.leer()).toBeNull()
  })

  it.each([
    ['texto que no es JSON', '{roto'],
    ['rol inventado', JSON.stringify({ ...sesion, rol: 'jefe' })],
    ['grupo inventado', JSON.stringify({ ...sesion, grupo: 'otros' })],
    ['sin token', JSON.stringify({ ...sesion, acceso: undefined })],
    ['vencimiento como texto', JSON.stringify({ ...sesion, venceEn: 'mañana' })],
  ])('descarta una sesión guardada con %s', (_caso, guardado) => {
    localStorage.setItem('puriy.sesion', guardado)

    expect(crearAlmacenNavegador(localStorage).leer()).toBeNull()
    expect(localStorage.getItem('puriy.sesion')).toBeNull()
  })
})
