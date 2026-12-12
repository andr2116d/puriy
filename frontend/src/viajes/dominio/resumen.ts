export interface RutaFrecuente {
  origen: string
  destino: string
  veces: number
}

// Lo que una cuenta compró desde hace 12 meses. Sin viajes, la ruta y el tipo de asiento son null.
export interface ResumenDeViajes {
  viajes: number
  totalCentimos: number
  rutaFrecuente: RutaFrecuente | null
  tipoMasUsado: string | null
}