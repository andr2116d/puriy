import {
  CodigoInvalidoError,
  CodigoVencidoError,
  ContrasenaDebilError,
  CorreoSinConfirmarError,
  CredencialesInvalidasError,
  CuentaSinActivarError,
  DemasiadosIntentosError,
  SesionVencidaError,
  SinPermisoError,
} from '../dominio/errores'

const mensajes: [new () => Error, string][] = [
  [CredencialesInvalidasError, 'Correo o contraseña incorrectos.'],
  [DemasiadosIntentosError, 'Hiciste varios intentos seguidos. Espera unos minutos y vuelve a probar.'],
  [CuentaSinActivarError, 'Tu cuenta aún no está activa. Pide ayuda a administración.'],
  [CorreoSinConfirmarError, 'Confirma tu correo para entrar.'],
  [CodigoInvalidoError, 'El código no coincide. Revisa el que muestra tu aplicación o tu correo.'],
  [CodigoVencidoError, 'El código venció. Vuelve a empezar para recibir uno nuevo.'],
  [ContrasenaDebilError, 'La contraseña necesita al menos 8 caracteres y un número.'],
  [SesionVencidaError, 'Tu sesión terminó. Vuelve a iniciar sesión.'],
  [SinPermisoError, 'Esta sección no es parte de tu panel.'],
]

export function mensajeDeError(error: unknown): string {
  const encontrado = mensajes.find(([tipo]) => error instanceof tipo)
  return encontrado ? encontrado[1] : 'No pudimos conectarnos. Inténtalo de nuevo en un momento.'
}
