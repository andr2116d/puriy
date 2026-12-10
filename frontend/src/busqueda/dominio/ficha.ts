import { formatearHora, type Parada } from './viaje'

// La ficha es lo que el pasajero revisa antes de elegir sus asientos: por dónde pasa el bus, dónde y
// a qué hora se presenta, cómo es el bus y sus fotos.
export interface ParadaDelRecorrido extends Parada {
  sube: boolean
  baja: boolean
}

export interface TerminalDeEmbarque {
  nombre: string
  ciudad: string
  direccion: string
  referencia: string
}

export interface PisoDelBus {
  numero: number
  tipoAsiento: string
  asientos: number
}

export interface VersionDeFoto {
  ancho: number
  url: string
}

export interface FotoDelBus {
  versiones: VersionDeFoto[]
}

export interface FichaDelViaje {
  salidaId: number
  recorrido: ParadaDelRecorrido[]
  embarque: TerminalDeEmbarque
  presentarse: Date
  pisos: PisoDelBus[]
  fotos: FotoDelBus[]
}

// La API ya da la hora de presentarse, 30 minutos antes de que el bus pase por donde sube el pasajero.
export function textoParaPresentarse(presentarse: Date): string {
  return `Preséntate a las ${formatearHora(presentarse)}`
}
