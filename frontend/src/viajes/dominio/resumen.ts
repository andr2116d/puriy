export interface RutaFrecuente {
  origen: string
  destino: string
  veces: number
}

// Lo que una cuenta hizo en los últimos 12 meses. Sin viajes, la ruta y el asiento son null.
export interface ResumenDeViajes {
  viajes: number
  totalCentimos: number
  rutaFrecuente: RutaFrecuente | null
  asientoMasUsado: number | null
}