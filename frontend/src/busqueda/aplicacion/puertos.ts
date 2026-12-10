import type { Oferta } from '../dominio/viaje'

export interface ApiBusqueda {
  ciudades(): Promise<string[]>
  viajes(origen: string, destino: string, fecha: string): Promise<Oferta>
}
