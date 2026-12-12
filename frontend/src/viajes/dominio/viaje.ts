import type { Documentos } from '../../reserva/dominio/documentos'

export type EstadoDeViaje = 'pagado' | 'en_revision' | 'embarcado' | 'anulado'

export type CualesViajes = 'proximos' | 'anteriores'

// El piso es 0 y el tipo queda vacío si el bus de la salida ya no tiene ese asiento.
export interface AsientoDeViaje {
  numero: number
  piso: number
  tipo: string
}

// Con el pago en revisión todavía no hay venta, así que el código llega vacío.
export interface Viaje {
  codigo: string
  origen: string
  destino: string
  saleEn: Date
  terminal: string
  asientos: AsientoDeViaje[]
  totalCentimos: number
  estado: EstadoDeViaje
  documentos: Documentos
}

export interface PaginaDeViajes {
  viajes: Viaje[]
  hayMas: boolean
}
