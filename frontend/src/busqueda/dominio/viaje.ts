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

// Conexion es un viaje con un cambio de bus en una ciudad intermedia.
export interface Conexion {
  primero: Viaje
  segundo: Viaje
  esperaMinutos: number
  duracionMinutos: number
  precioDesdeCentimos: number
}

// Oferta trae los viajes directos o, si no hay ninguno, las conexiones con un cambio.
export interface Oferta {
  viajes: Viaje[]
  conexiones: Conexion[]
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

const formatoHora = new Intl.DateTimeFormat('es-PE', {
  timeZone: 'America/Lima',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})
const formatoDia = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Lima' })

export function formatearHora(hora: Date): string {
  return formatoHora.format(hora)
}

export function formatearDuracion(minutos: number): string {
  const horas = Math.floor(minutos / 60)
  const resto = minutos % 60
  if (horas === 0) return `${resto} min`
  return resto === 0 ? `${horas} h` : `${horas} h ${resto} min`
}

// Cuántos días de calendario de Lima pasan entre la salida y la llegada, para avisar el "+1 día".
export function diasDespues(sale: Date, llega: Date): number {
  const [desde, hasta] = [sale, llega].map((hora) => Date.parse(formatoDia.format(hora)))
  return Math.round(((hasta ?? 0) - (desde ?? 0)) / 86_400_000)
}

export function textoDiasDespues(dias: number): string {
  if (dias <= 0) return ''
  return dias === 1 ? '+1 día' : `+${dias} días`
}
