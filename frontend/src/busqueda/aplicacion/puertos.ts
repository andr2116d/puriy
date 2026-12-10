import type { FichaDelViaje } from '../dominio/ficha'
import type { DetalleViaje } from '../dominio/servicio'
import type { Oferta } from '../dominio/viaje'

export interface ApiBusqueda {
  ciudades(): Promise<string[]>
  viajes(origen: string, destino: string, fecha: string): Promise<Oferta>
  servicios(salidaId: number, sube: number, baja: number): Promise<DetalleViaje>
  ficha(salidaId: number, sube: number, baja: number): Promise<FichaDelViaje>
}
