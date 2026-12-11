import { describe, expect, it } from 'vitest'

import { registroVacio, revisarRegistro, versionTerminos, type Registro } from './registro'

const valido = (): Registro => ({
  ...registroVacio(),
  nombres: 'Ana María',
  apellidos: 'Quispe Rojas',
  numeroDocumento: '45678912',
  celular: '987654321',
  correo: 'ana@correo.pe',
  contrasena: 'viajes2026',
  terminos: versionTerminos,
})

describe('datos de una cuenta nueva', () => {
  it('no marca nada cuando están completos', () => {
    expect(revisarRegistro(valido())).toEqual({})
  })

  it('marca cada campo que no cumple a la vez', () => {
    const registro = { ...valido(), numeroDocumento: '4567891A', celular: '044123456' }

    expect(revisarRegistro(registro)).toEqual({
      numeroDocumento: 'El DNI debe tener 8 dígitos.',
      celular: 'El celular debe tener 9 dígitos y empezar con 9.',
    })
  })

  it.each<[string, Partial<Registro>, string, string]>([
    ['sin nombres', { nombres: ' ' }, 'nombres', 'Escribe tus nombres, hasta 50 letras.'],
    ['apellidos de más de 50 letras', { apellidos: 'a'.repeat(51) }, 'apellidos', 'Escribe tus apellidos, hasta 50 letras.'],
    ['un pasaporte corto', { tipoDocumento: 'PAS', numeroDocumento: '12345' }, 'numeroDocumento', 'El pasaporte debe tener de 6 a 12 letras o números.'],
    ['un correo sin arroba', { correo: 'ana' }, 'correo', 'Revisa el correo.'],
    ['una contraseña de 7', { contrasena: 'viajes1' }, 'contrasena', 'La contraseña debe tener de 8 a 64 caracteres, con al menos una letra y un número.'],
    ['una contraseña sin número', { contrasena: 'viajesviajes' }, 'contrasena', 'La contraseña debe tener de 8 a 64 caracteres, con al menos una letra y un número.'],
    ['una contraseña sin letra', { contrasena: '12345678' }, 'contrasena', 'La contraseña debe tener de 8 a 64 caracteres, con al menos una letra y un número.'],
    ['una contraseña de 65', { contrasena: 'a1'.repeat(32) + 'b' }, 'contrasena', 'La contraseña debe tener de 8 a 64 caracteres, con al menos una letra y un número.'],
    ['sin aceptar los términos', { terminos: '' }, 'terminos', 'Acepta los términos y la política de privacidad.'],
  ])('avisa %s', (_caso, cambio, campo, mensaje) => {
    expect(revisarRegistro({ ...valido(), ...cambio })).toEqual({ [campo]: mensaje })
  })

  it('acepta una contraseña de 64 con letras y números', () => {
    expect(revisarRegistro({ ...valido(), contrasena: 'a1'.repeat(32) })).toEqual({})
  })
})
