import { describe, expect, it } from 'vitest'
import {
  ConfirmForgotPasswordCommand,
  ForgotPasswordCommand,
  GlobalSignOutCommand,
  InitiateAuthCommand,
  RespondToAuthChallengeCommand,
} from '@aws-sdk/client-cognito-identity-provider'

import {
  CodigoInvalidoError,
  CodigoVencidoError,
  ContrasenaDebilError,
  CorreoSinConfirmarError,
  CredencialesInvalidasError,
  CuentaSinActivarError,
  DemasiadosIntentosError,
  SesionVencidaError,
} from '../dominio/errores'
import { crearProveedorCognito, type ClienteCognito } from './proveedorCognito'

const ahora = Date.parse('2026-12-08T10:00:00Z')

function errorDeCognito(nombre: string, mensaje = '') {
  return Object.assign(new Error(mensaje), { name: nombre })
}

function proveedorQueResponde(respuesta: unknown | (() => never)) {
  const enviados: object[] = []
  const cliente: ClienteCognito = {
    async send(comando) {
      enviados.push(comando)
      if (typeof respuesta === 'function') return respuesta()
      return respuesta
    },
  }
  const proveedor = crearProveedorCognito({ cliente, clienteId: 'pasajeroslocal', ahora: () => ahora })
  return { proveedor, enviados }
}

function proveedorQueFalla(nombre: string, mensaje = '') {
  return proveedorQueResponde(() => {
    throw errorDeCognito(nombre, mensaje)
  }).proveedor
}

const resultadoAutenticacion = {
  AuthenticationResult: { AccessToken: 'acceso', RefreshToken: 'renovacion', ExpiresIn: 3600 },
}

describe('proveedorCognito.iniciar', () => {
  it('inicia con correo y contraseña en el cliente del grupo', async () => {
    const { proveedor, enviados } = proveedorQueResponde(resultadoAutenticacion)

    const paso = await proveedor.iniciar('ana@correo.pe', 'Viaje2026')

    expect(paso).toEqual({ tipo: 'listo', tokens: { acceso: 'acceso', renovacion: 'renovacion', venceEn: ahora + 3_600_000 } })
    expect(enviados[0]).toBeInstanceOf(InitiateAuthCommand)
    expect((enviados[0] as InitiateAuthCommand).input).toEqual({
      ClientId: 'pasajeroslocal',
      AuthFlow: 'USER_PASSWORD_AUTH',
      AuthParameters: { USERNAME: 'ana@correo.pe', PASSWORD: 'Viaje2026' },
    })
  })

  it('devuelve el desafío cuando Cognito pide el código del autenticador', async () => {
    const { proveedor } = proveedorQueResponde({
      ChallengeName: 'SOFTWARE_TOKEN_MFA',
      Session: 'sesion-desafio',
      ChallengeParameters: { USER_ID_FOR_SRP: 'usuario-1' },
    })

    expect(await proveedor.iniciar('sofia@puriy.pe', 'Turno2026')).toEqual({
      tipo: 'pideCodigo',
      desafio: { sesion: 'sesion-desafio', usuario: 'usuario-1' },
    })
  })

  it.each([['MFA_SETUP'], ['NEW_PASSWORD_REQUIRED']])('avisa que la cuenta no está activa ante %s', async (desafio) => {
    const { proveedor } = proveedorQueResponde({ ChallengeName: desafio, Session: 's' })

    await expect(proveedor.iniciar('nuevo@puriy.pe', 'Temporal1')).rejects.toThrow(CuentaSinActivarError)
  })

  it.each([
    ['NotAuthorizedException', 'Incorrect username or password.', CredencialesInvalidasError],
    ['UserNotFoundException', 'User does not exist.', CredencialesInvalidasError],
    ['NotAuthorizedException', 'Password attempts exceeded', DemasiadosIntentosError],
    ['TooManyRequestsException', '', DemasiadosIntentosError],
    ['UserNotConfirmedException', 'User is not confirmed.', CorreoSinConfirmarError],
  ])('traduce %s «%s»', async (nombre, mensaje, error) => {
    await expect(proveedorQueFalla(nombre, mensaje).iniciar('ana@correo.pe', 'mala')).rejects.toThrow(error)
  })

  it('deja pasar un error que no sabe traducir', async () => {
    await expect(proveedorQueFalla('InternalErrorException').iniciar('ana@correo.pe', 'x')).rejects.toMatchObject({
      name: 'InternalErrorException',
    })
  })
})

describe('proveedorCognito.confirmarCodigo', () => {
  it('responde el desafío con el código', async () => {
    const { proveedor, enviados } = proveedorQueResponde(resultadoAutenticacion)

    await proveedor.confirmarCodigo({ sesion: 'sesion-desafio', usuario: 'usuario-1' }, '482913')

    expect(enviados[0]).toBeInstanceOf(RespondToAuthChallengeCommand)
    expect((enviados[0] as RespondToAuthChallengeCommand).input).toEqual({
      ClientId: 'pasajeroslocal',
      ChallengeName: 'SOFTWARE_TOKEN_MFA',
      Session: 'sesion-desafio',
      ChallengeResponses: { USERNAME: 'usuario-1', SOFTWARE_TOKEN_MFA_CODE: '482913' },
    })
  })

  it.each([
    ['CodeMismatchException', CodigoInvalidoError],
    ['NotAuthorizedException', CodigoVencidoError],
    ['ExpiredCodeException', CodigoVencidoError],
  ])('traduce %s', async (nombre, error) => {
    await expect(proveedorQueFalla(nombre).confirmarCodigo({ sesion: 's', usuario: 'u' }, '1')).rejects.toThrow(error)
  })
})

describe('proveedorCognito.renovar', () => {
  it('conserva el token de renovación cuando Cognito no manda otro', async () => {
    const { proveedor, enviados } = proveedorQueResponde({
      AuthenticationResult: { AccessToken: 'nuevo', ExpiresIn: 3600 },
    })

    expect(await proveedor.renovar('renovacion')).toEqual({ acceso: 'nuevo', renovacion: 'renovacion', venceEn: ahora + 3_600_000 })
    expect((enviados[0] as InitiateAuthCommand).input).toEqual({
      ClientId: 'pasajeroslocal',
      AuthFlow: 'REFRESH_TOKEN_AUTH',
      AuthParameters: { REFRESH_TOKEN: 'renovacion' },
    })
  })

  it('da la sesión por vencida si Cognito ya no la acepta', async () => {
    await expect(proveedorQueFalla('NotAuthorizedException').renovar('revocada')).rejects.toThrow(SesionVencidaError)
  })
})

describe('proveedorCognito.cerrarEnTodosLados', () => {
  it('revoca todas las sesiones de la persona', async () => {
    const { proveedor, enviados } = proveedorQueResponde({})

    await proveedor.cerrarEnTodosLados('acceso')

    expect(enviados[0]).toBeInstanceOf(GlobalSignOutCommand)
    expect((enviados[0] as GlobalSignOutCommand).input).toEqual({ AccessToken: 'acceso' })
  })
})

describe('proveedorCognito.recuperacion', () => {
  it('pide el código al correo', async () => {
    const { proveedor, enviados } = proveedorQueResponde({})

    await proveedor.enviarCodigoRecuperacion('ana@correo.pe')

    expect(enviados[0]).toBeInstanceOf(ForgotPasswordCommand)
    expect((enviados[0] as ForgotPasswordCommand).input).toEqual({ ClientId: 'pasajeroslocal', Username: 'ana@correo.pe' })
  })

  it('cambia la contraseña con el código', async () => {
    const { proveedor, enviados } = proveedorQueResponde({})

    await proveedor.cambiarContrasena('ana@correo.pe', '111111', 'NuevoViaje1')

    expect(enviados[0]).toBeInstanceOf(ConfirmForgotPasswordCommand)
    expect((enviados[0] as ConfirmForgotPasswordCommand).input).toEqual({
      ClientId: 'pasajeroslocal',
      Username: 'ana@correo.pe',
      ConfirmationCode: '111111',
      Password: 'NuevoViaje1',
    })
  })

  it.each([
    ['CodeMismatchException', CodigoInvalidoError],
    ['ExpiredCodeException', CodigoVencidoError],
    ['InvalidPasswordException', ContrasenaDebilError],
    ['LimitExceededException', DemasiadosIntentosError],
  ])('traduce %s', async (nombre, error) => {
    await expect(proveedorQueFalla(nombre).cambiarContrasena('a@b.pe', '1', 'x')).rejects.toThrow(error)
  })
})
