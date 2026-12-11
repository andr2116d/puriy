import type { CampoRegistro } from './registro'

// CuentaRechazadaError lleva el código que manda la API; la pantalla decide qué hacer por él y
// muestra el texto que ya viene escrito para la persona.
export class CuentaRechazadaError extends Error {
  override name = 'CuentaRechazadaError'

  constructor(
    readonly codigo: string,
    mensaje: string,
    readonly campos: Partial<Record<CampoRegistro, string>> = {},
  ) {
    super(mensaje)
  }
}
