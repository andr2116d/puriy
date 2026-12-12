import { sinTildes } from './ciudad'
import type { Parada } from './viaje'

// ServicioDelViaje es un tipo de asiento del bus en el tramo del pasajero, con el precio vigente.
export interface ServicioDelViaje {
  tipoAsiento: string
  pisos: number[]
  precioCentimos: number
  asientosLibres: number
  agotado: boolean
}

export interface DetalleViaje {
  salidaId: number
  sube: Parada
  baja: Parada
  duracionMinutos: number
  comodidades: string[]
  servicios: ServicioDelViaje[]
}

// Es el mismo en todos los servicios.
export const equipajeIncluido = { bodegaKg: 20, manoKg: 5 } as const

export type ClaveComodidad = 'bano' | 'wifi' | 'enchufes' | 'pantalla' | 'mantas' | 'alimentos' | 'otra'

export interface Comodidad {
  clave: ClaveComodidad
  nombre: string
}

// Administración escribe las comodidades a mano, así que se reconocen por palabras y no por el texto
// exacto; lo que no se reconoce se muestra igual, con un ícono genérico.
const palabras: [ClaveComodidad, RegExp][] = [
  ['bano', /\b(bano|wc|servicios higienicos)\b/],
  ['wifi', /\bwi-?fi\b|internet/],
  ['enchufes', /enchufe|cargador|usb|tomacorriente/],
  ['pantalla', /pantalla|\btv\b|televis/],
  ['mantas', /manta|frazada|cobija/],
  ['alimentos', /aliment|comida|refrigerio|snack|desayuno|cena|almuerzo/],
]

export function reconocerComodidad(texto: string): Comodidad {
  const simple = sinTildes(texto)
  const clave = palabras.find(([, patron]) => patron.test(simple))?.[0] ?? 'otra'
  const limpio = texto.trim().replace(/\bwi-?fi\b/i, 'Wi-Fi')
  return { clave, nombre: limpio.charAt(0).toLocaleUpperCase('es-PE') + limpio.slice(1) }
}

export interface CambioDePrecio {
  antes: number
  ahora: number
  subio: boolean
}

// Compara el precio que el pasajero vio al buscar con el vigente al elegir.
export function cambioDePrecio(buscado: number | undefined, vigente: number): CambioDePrecio | null {
  if (buscado === undefined || buscado === vigente) return null
  return { antes: buscado, ahora: vigente, subio: vigente > buscado }
}

export function totalDeLaCompra(precios: number[]): number {
  return precios.reduce((total, precio) => total + precio, 0)
}

export function textoDePisos(pisos: number[]): string {
  if (pisos.length === 1) return `Piso ${pisos[0]}`
  return `Pisos ${pisos.slice(0, -1).join(', ')} y ${pisos.at(-1)}`
}
