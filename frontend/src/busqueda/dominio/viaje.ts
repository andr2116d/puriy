export interface Parada {
  orden: number
  ciudad: string
  terminal: string
  hora: Date
}

export interface Servicio {
  tipoAsiento: string
  precioCentimos: number
}

export interface Viaje {
  salidaId: number
  sube: Parada
  baja: Parada
  duracionMinutos: number
  precioDesdeCentimos: number
  servicios: Servicio[]
  asientosLibres: number
}

export type Orden = 'hora' | 'precio' | 'duracion'
export type Franja = 'dia' | 'noche'
export interface Filtros {
  tipoAsiento?: string
  franja?: Franja
}

const inicioDeLaNoche = 18
const horaEnLima = new Intl.DateTimeFormat('en-US', { timeZone: 'America/Lima', hour: 'numeric', hourCycle: 'h23' })
const soles = new Intl.NumberFormat('es-PE', { style: 'currency', currency: 'PEN' })

const comparar: Record<Orden, (a: Viaje, b: Viaje) => number> = {
  hora: (a, b) => a.sube.hora.getTime() - b.sube.hora.getTime(),
  precio: (a, b) => a.precioDesdeCentimos - b.precioDesdeCentimos,
  duracion: (a, b) => a.duracionMinutos - b.duracionMinutos,
}

export function ordenarViajes(viajes: Viaje[], orden: Orden): Viaje[] {
  return [...viajes].sort((a, b) => comparar[orden](a, b) || comparar.hora(a, b))
}

function franjaDe(viaje: Viaje): Franja {
  return Number(horaEnLima.format(viaje.sube.hora)) >= inicioDeLaNoche ? 'noche' : 'dia'
}

export function filtrarViajes(viajes: Viaje[], { tipoAsiento, franja }: Filtros): Viaje[] {
  return viajes.filter(
    (viaje) =>
      (!tipoAsiento || viaje.servicios.some((s) => s.tipoAsiento === tipoAsiento)) && (!franja || franjaDe(viaje) === franja),
  )
}

export function tiposDeAsiento(viajes: Viaje[]): string[] {
  return [...new Set(viajes.flatMap((viaje) => viaje.servicios.map((s) => s.tipoAsiento)))].sort((a, b) =>
    a.localeCompare(b, 'es-PE'),
  )
}

export function formatearSoles(centimos: number): string {
  return soles.format(centimos / 100)
}
