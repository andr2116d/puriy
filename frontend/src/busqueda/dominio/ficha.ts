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

export type Etapa = 'antes' | 'sube' | 'viaja' | 'baja' | 'despues'

export interface ParadaConEtapa extends ParadaDelRecorrido {
  etapa: Etapa
  marca: string
}

const marcas: Partial<Record<Etapa, string>> = { sube: 'Subes aquí', baja: 'Bajas aquí' }

// Ubica cada parada respecto del tramo del pasajero: antes de subir, a bordo o después de bajar.
export function etapasDelRecorrido(recorrido: ParadaDelRecorrido[]): ParadaConEtapa[] {
  let etapa: Etapa = 'antes'
  return recorrido.map((parada) => {
    if (parada.sube) etapa = 'sube'
    else if (parada.baja) etapa = 'baja'
    else if (etapa === 'sube') etapa = 'viaja'
    else if (etapa === 'baja') etapa = 'despues'
    return { ...parada, etapa, marca: marcas[etapa] ?? '' }
  })
}

// Sin coordenadas, el mapa busca la dirección con su ciudad. Abre la aplicación de mapas en el celular.
export function enlaceAlMapa({ direccion, ciudad }: TerminalDeEmbarque): string | null {
  if (direccion.trim() === '') return null
  const consulta = new URLSearchParams({ api: '1', query: `${direccion.trim()}, ${ciudad}` })
  return `https://www.google.com/maps/search/?${consulta}`
}

export interface FuentesDeFoto {
  srcset: string
  src: string
}

// Solo hay versiones de 400 y 800 px: la original nunca se publica. src es la más grande, para el
// navegador que no entiende srcset.
export function fuentesDeFoto({ versiones }: FotoDelBus): FuentesDeFoto | null {
  const ordenadas = [...versiones].sort((a, b) => a.ancho - b.ancho)
  const mayor = ordenadas.at(-1)
  if (!mayor) return null
  return { srcset: ordenadas.map(({ ancho, url }) => `${url} ${ancho}w`).join(', '), src: mayor.url }
}
