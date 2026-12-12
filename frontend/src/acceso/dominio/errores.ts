export class CredencialesInvalidasError extends Error {
  override name = 'CredencialesInvalidasError'
}

export class DemasiadosIntentosError extends Error {
  override name = 'DemasiadosIntentosError'
}

export class CodigoInvalidoError extends Error {
  override name = 'CodigoInvalidoError'
}

export class CodigoVencidoError extends Error {
  override name = 'CodigoVencidoError'
}

export class ContrasenaDebilError extends Error {
  override name = 'ContrasenaDebilError'
}

export class SesionVencidaError extends Error {
  override name = 'SesionVencidaError'
}

export class SinPermisoError extends Error {
  override name = 'SinPermisoError'
}

export class CorreoSinConfirmarError extends Error {
  override name = 'CorreoSinConfirmarError'
}

export class CuentaSinActivarError extends Error {
  override name = 'CuentaSinActivarError'
}
