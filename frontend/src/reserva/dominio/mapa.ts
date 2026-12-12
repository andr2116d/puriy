export type EstadoAsiento = 'libre' | 'vendido' | 'apartado' | 'tuyo'

export interface Asiento {
  numero: number
  piso: number
  fila: number
  columna: number
  tipoAsiento: string
  preferencial: boolean
  precioCentimos: number
  estado: EstadoAsiento
}

// TramoDeSalida es el viaje que se compra: la salida y las paradas donde sube y baja el pasajero.
export interface TramoDeSalida {
  salidaId: number
  origen: number
  destino: number
}

export interface Compra {
  id: string
  viaje: TramoDeSalida
  segundosRestantes: number
  asientos: number[]
}

export interface Piso {
  numero: number
  asientos: Asiento[]
}

export function pisosDe(asientos: Asiento[]): Piso[] {
  const numeros = [...new Set(asientos.map((a) => a.piso))].sort((a, b) => a - b)
  return numeros.map((numero) => ({ numero, asientos: asientos.filter((a) => a.piso === numero) }))
}

export function asientosTuyos(asientos: Asiento[]): Asiento[] {
  return asientos.filter((a) => a.estado === 'tuyo').sort((a, b) => a.numero - b.numero)
}

export function totalCentimos(asientos: Asiento[]): number {
  return asientosTuyos(asientos).reduce((total, a) => total + a.precioCentimos, 0)
}

export function formatearRestante(segundos: number): string {
  const restantes = Math.max(0, Math.floor(segundos))
  const dosCifras = (n: number) => String(n).padStart(2, '0')
  return `${dosCifras(Math.floor(restantes / 60))}:${dosCifras(restantes % 60)}`
}
