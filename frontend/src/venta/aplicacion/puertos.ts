import type { Caja, Cierre, Contado, EnlaceMandado, MedioDeCaja, Terminal } from '../dominio/caja'
import type { Pago } from '../../reserva/dominio/pago'

export interface ApiVenta {
  // Devuelve null si el agente no tiene una caja abierta.
  caja(tokenAcceso: string): Promise<Caja | null>
  terminales(tokenAcceso: string): Promise<Terminal[]>
  abrir(tokenAcceso: string, terminalId: number, inicialCentimos: number): Promise<Caja>
  cerrar(tokenAcceso: string, contado: Contado): Promise<Cierre>
  vender(tokenAcceso: string, compra: string, medio: MedioDeCaja, montoCentimos: number): Promise<Pago>
  enlazar(tokenAcceso: string, compra: string): Promise<EnlaceMandado>
}
