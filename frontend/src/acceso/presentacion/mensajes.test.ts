import { describe, expect, it } from 'vitest'

import {
  CodigoInvalidoError,
  CodigoVencidoError,
  ContrasenaDebilError,
  CredencialesInvalidasError,
  CuentaSinActivarError,
  DemasiadosIntentosError,
  SesionVencidaError,
  SinPermisoError,
} from '../dominio/errores'
import { mensajeDeError } from './mensajes'

describe('mensajeDeError', () => {
  it.each([
    [new CredencialesInvalidasError(), 'Correo o contraseña incorrectos.'],
    [new DemasiadosIntentosError(), 'Hiciste varios intentos seguidos. Espera unos minutos y vuelve a probar.'],
    [new CuentaSinActivarError(), 'Tu cuenta aún no está activa. Pide ayuda a administración.'],
    [new CodigoInvalidoError(), 'El código no coincide. Revisa el que muestra tu aplicación o tu correo.'],
    [new CodigoVencidoError(), 'El código venció. Vuelve a empezar para recibir uno nuevo.'],
    [new ContrasenaDebilError(), 'La contraseña necesita al menos 8 caracteres y un número.'],
    [new SesionVencidaError(), 'Tu sesión terminó. Vuelve a iniciar sesión.'],
    [new SinPermisoError(), 'Esta sección no es parte de tu panel.'],
  ])('traduce %s', (error, mensaje) => {
    expect(mensajeDeError(error)).toBe(mensaje)
  })

  it('no muestra el detalle de un error desconocido', () => {
    expect(mensajeDeError(new Error('Failed to fetch http://localhost:4566'))).toBe(
      'No pudimos conectarnos. Inténtalo de nuevo en un momento.',
    )
  })
})
