import { describe, expect, it } from 'vitest'

import { destinoSeguro } from './destino'

describe('destinoSeguro', () => {
  it('conserva la dirección completa con su consulta', () => {
    expect(destinoSeguro('/compra/K7Q2MP?paso=asientos')).toBe('/compra/K7Q2MP?paso=asientos')
  })

  it('conserva el fragmento', () => {
    expect(destinoSeguro('/viaje/12#asientos')).toBe('/viaje/12#asientos')
  })

  it.each([
    ['otro sitio con dos barras', '//malo.example/robar'],
    ['otro sitio con barra invertida', '/\\malo.example'],
    ['dirección absoluta', 'https://malo.example'],
    ['javascript', 'javascript:alert(1)'],
    ['ruta relativa', 'compra/K7Q2MP'],
    ['vacío', ''],
    ['varias veces en la consulta', ['/a', '/b']],
    ['sin valor', undefined],
  ])('descarta %s', (_caso, valor) => {
    expect(destinoSeguro(valor)).toBeNull()
  })

  it('no vuelve a la pantalla de inicio de sesión', () => {
    expect(destinoSeguro('/iniciar-sesion?volver=/mis-viajes')).toBeNull()
  })
})
