// La API rechazó la búsqueda; trae el mensaje que la API escribió para el pasajero.
export class BusquedaRechazadaError extends Error {
  override name = 'BusquedaRechazadaError'
}

import type { MotivoRechazo } from './busqueda'

// La búsqueda no llegó a la API porque el formulario no es válido.
export class BusquedaInvalidaError extends Error {
  override name = 'BusquedaInvalidaError'

  constructor(readonly motivo: MotivoRechazo) {
    super(`búsqueda inválida: ${motivo}`)
  }
}
