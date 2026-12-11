import { describe, expect, it } from 'vitest'

import { celularValido, correoValido, revisarDocumento } from './persona'

describe('reglas de una persona', () => {
  it.each([
    ['DNI', '45678912'],
    ['CE', 'X12345678'],
    ['CE', '123456789012'],
    ['PAS', 'ab1234'],
  ] as const)('acepta el %s %s', (tipo, numero) => {
    expect(revisarDocumento(tipo, numero)).toBeUndefined()
  })

  it.each([
    ['DNI', '4567', 'El DNI debe tener 8 dígitos.'],
    ['DNI', '4567891A', 'El DNI debe tener 8 dígitos.'],
    ['CE', '12345678', 'El carné de extranjería debe tener de 9 a 12 letras o números.'],
    ['PAS', '12345', 'El pasaporte debe tener de 6 a 12 letras o números.'],
    ['PAS', '1234567890123', 'El pasaporte debe tener de 6 a 12 letras o números.'],
  ] as const)('explica por qué el %s %s no sirve', (tipo, numero, mensaje) => {
    expect(revisarDocumento(tipo, numero)).toBe(mensaje)
  })

  it('ignora los espacios de los lados del documento', () => {
    expect(revisarDocumento('DNI', ' 45678912 ')).toBeUndefined()
  })

  it.each([
    ['987654321', true],
    ['044123456', false],
    ['98765432', false],
  ])('el celular %s es válido: %s', (celular, quiere) => {
    expect(celularValido(celular)).toBe(quiere)
  })

  it.each([
    ['ana@correo.pe', true],
    ['ana', false],
    ['ana @correo.pe', false],
  ])('el correo %s es válido: %s', (correo, quiere) => {
    expect(correoValido(correo)).toBe(quiere)
  })
})
