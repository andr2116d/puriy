import { describe, expect, it } from 'vitest'

import { asientoDelBoleto } from './boleto'

const firma = 'MEUCIQDx9k2v4n7r1b3h5j8l0p2s4u6w8y0a2c4e6g8i0k2m4o6q8sIgYz'

describe('asientoDelBoleto', () => {
  it('lee el asiento del código que deja el lector de QR', () => {
    expect(asientoDelBoleto(`0193a1b2-7c4d-7e8f-9a0b-1c2d3e4f5a6b:14.${firma}`)).toBe(14)
  })

  it.each([
    ['vacío', ''],
    ['sin firma', '0193a1b2-7c4d-7e8f-9a0b-1c2d3e4f5a6b:14'],
    ['sin asiento', `0193a1b2-7c4d-7e8f-9a0b-1c2d3e4f5a6b.${firma}`],
    ['con un asiento que no es número', `0193a1b2:catorce.${firma}`],
    ['con el asiento cero', `0193a1b2:0.${firma}`],
  ])('no inventa un asiento cuando el código está %s', (_caso, codigo) => {
    expect(asientoDelBoleto(codigo)).toBeUndefined()
  })
})
