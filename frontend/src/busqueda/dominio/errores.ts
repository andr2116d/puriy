// La API rechazó la búsqueda; trae el mensaje que la API escribió para el pasajero.
export class BusquedaRechazadaError extends Error {
  override name = 'BusquedaRechazadaError'
}
