// ReservaRechazadaError es una regla que la API no dejó pasar. La pantalla decide qué hacer por su
// código y muestra su mensaje.
export class ReservaRechazadaError extends Error {
  readonly codigo: string
  readonly campo: string | undefined

  constructor(codigo: string, mensaje: string, campo?: string) {
    super(mensaje)
    this.name = 'ReservaRechazadaError'
    this.codigo = codigo
    this.campo = campo
  }
}
