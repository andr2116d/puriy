import { describe, expect, it } from 'vitest'

import { debeRenovarse } from './sesion'

const ahora = Date.parse('2026-12-08T10:00:00Z')

function tokensQueVencenEn(minutos: number) {
  return { acceso: 'a', renovacion: 'r', venceEn: ahora + minutos * 60_000 }
}

describe('debeRenovarse', () => {
  it('no renueva un acceso al que le quedan varios minutos', () => {
    expect(debeRenovarse(tokensQueVencenEn(30), ahora)).toBe(false)
  })

  it('renueva un acceso que vence en menos de un minuto', () => {
    expect(debeRenovarse(tokensQueVencenEn(0.5), ahora)).toBe(true)
  })

  it('renueva un acceso que ya venció', () => {
    expect(debeRenovarse(tokensQueVencenEn(-61), ahora)).toBe(true)
  })
})
