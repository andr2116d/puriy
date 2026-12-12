import type { Devolucion, VentaPorAnular } from '../dominio/anulacion'

export interface ApiAnulaciones {
  buscar(tokenAcceso: string, codigo: string): Promise<VentaPorAnular>
  anular(tokenAcceso: string, ventaId: string, motivo: string): Promise<Devolucion>
}
