export type EstadoDeViaje = 'pagado' | 'embarcado' | 'anulado'

export type CualesViajes = 'proximos' | 'anteriores'

export interface Viaje {
  codigo: string
  origen: string
  destino: string
  saleEn: Date
  asientos: number[]
  totalCentimos: number
  estado: EstadoDeViaje
}

export interface PaginaDeViajes {
  viajes: Viaje[]
  hayMas: boolean
}
