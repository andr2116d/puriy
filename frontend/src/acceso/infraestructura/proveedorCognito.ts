import {
  ConfirmForgotPasswordCommand,
  ForgotPasswordCommand,
  GlobalSignOutCommand,
  InitiateAuthCommand,
  RespondToAuthChallengeCommand,
  type InitiateAuthCommandOutput,
} from '@aws-sdk/client-cognito-identity-provider'

import type { Desafio, PasoInicio, ProveedorIdentidad } from '../aplicacion/puertos'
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
import type { Tokens } from '../dominio/sesion'

export interface ClienteCognito {
  send(comando: object): Promise<unknown>
}

interface OpcionesProveedorCognito {
  cliente: ClienteCognito
  clienteId: string
  ahora: () => number
}

type Traducciones = Record<string, (mensaje: string) => Error>

const demasiadosIntentos = () => new DemasiadosIntentosError()

const erroresAlIniciar: Traducciones = {
  // Cognito usa el mismo tipo de error para la contraseña mala y para la cuenta que espera tras varios intentos.
  NotAuthorizedException: (mensaje) =>
    /attempts exceeded/i.test(mensaje) ? new DemasiadosIntentosError() : new CredencialesInvalidasError(),
  UserNotFoundException: () => new CredencialesInvalidasError(),
  // Cognito solo lo dice con la contraseña correcta, así que no revela qué correos tienen cuenta.
  UserNotConfirmedException: () => new CorreoSinConfirmarError(),
  TooManyRequestsException: demasiadosIntentos,
}

const erroresDelCodigo: Traducciones = {
  CodeMismatchException: () => new CodigoInvalidoError(),
  ExpiredCodeException: () => new CodigoVencidoError(),
  NotAuthorizedException: () => new CodigoVencidoError(),
  TooManyRequestsException: demasiadosIntentos,
  TooManyFailedAttemptsException: demasiadosIntentos,
}

const erroresAlRenovar: Traducciones = {
  NotAuthorizedException: () => new SesionVencidaError(),
}

const erroresDeRecuperacion: Traducciones = {
  CodeMismatchException: () => new CodigoInvalidoError(),
  ExpiredCodeException: () => new CodigoVencidoError(),
  InvalidPasswordException: () => new ContrasenaDebilError(),
  LimitExceededException: demasiadosIntentos,
  TooManyRequestsException: demasiadosIntentos,
  TooManyFailedAttemptsException: demasiadosIntentos,
}

export function crearProveedorCognito({ cliente, clienteId, ahora }: OpcionesProveedorCognito): ProveedorIdentidad {
  async function enviar<T>(comando: object, traducciones: Traducciones): Promise<T> {
    try {
      return (await cliente.send(comando)) as T
    } catch (error) {
      const traducir = error instanceof Error ? traducciones[error.name] : undefined
      throw traducir ? traducir((error as Error).message) : error
    }
  }

  function tokensDe(respuesta: InitiateAuthCommandOutput, renovacionAnterior = ''): Tokens {
    const resultado = respuesta.AuthenticationResult
    if (!resultado?.AccessToken || !resultado.ExpiresIn) {
      throw new Error('Cognito no devolvió el acceso')
    }
    return {
      acceso: resultado.AccessToken,
      renovacion: resultado.RefreshToken ?? renovacionAnterior,
      venceEn: ahora() + resultado.ExpiresIn * 1000,
    }
  }

  return {
    async iniciar(correo, contrasena): Promise<PasoInicio> {
      const respuesta = await enviar<InitiateAuthCommandOutput>(
        new InitiateAuthCommand({
          ClientId: clienteId,
          AuthFlow: 'USER_PASSWORD_AUTH',
          AuthParameters: { USERNAME: correo, PASSWORD: contrasena },
        }),
        erroresAlIniciar,
      )
      if (respuesta.ChallengeName === 'SOFTWARE_TOKEN_MFA' && respuesta.Session) {
        const usuario = respuesta.ChallengeParameters?.USER_ID_FOR_SRP ?? correo
        return { tipo: 'pideCodigo', desafio: { sesion: respuesta.Session, usuario } }
      }
      if (respuesta.ChallengeName) {
        throw new CuentaSinActivarError(respuesta.ChallengeName)
      }
      return { tipo: 'listo', tokens: tokensDe(respuesta) }
    },

    async confirmarCodigo(desafio: Desafio, codigo) {
      const respuesta = await enviar<InitiateAuthCommandOutput>(
        new RespondToAuthChallengeCommand({
          ClientId: clienteId,
          ChallengeName: 'SOFTWARE_TOKEN_MFA',
          Session: desafio.sesion,
          ChallengeResponses: { USERNAME: desafio.usuario, SOFTWARE_TOKEN_MFA_CODE: codigo },
        }),
        erroresDelCodigo,
      )
      return tokensDe(respuesta)
    },

    async renovar(tokenRenovacion) {
      const respuesta = await enviar<InitiateAuthCommandOutput>(
        new InitiateAuthCommand({
          ClientId: clienteId,
          AuthFlow: 'REFRESH_TOKEN_AUTH',
          AuthParameters: { REFRESH_TOKEN: tokenRenovacion },
        }),
        erroresAlRenovar,
      )
      return tokensDe(respuesta, tokenRenovacion)
    },

    async cerrarEnTodosLados(tokenAcceso) {
      await enviar(new GlobalSignOutCommand({ AccessToken: tokenAcceso }), {})
    },

    async enviarCodigoRecuperacion(correo) {
      await enviar(new ForgotPasswordCommand({ ClientId: clienteId, Username: correo }), erroresDeRecuperacion)
    },

    async cambiarContrasena(correo, codigo, nueva) {
      await enviar(
        new ConfirmForgotPasswordCommand({
          ClientId: clienteId,
          Username: correo,
          ConfirmationCode: codigo,
          Password: nueva,
        }),
        erroresDeRecuperacion,
      )
    },
  }
}
