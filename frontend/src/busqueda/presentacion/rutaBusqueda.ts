import type { LocationQuery, LocationQueryRaw } from 'vue-router'

import type { PedidoBusqueda } from '../dominio/busqueda'
import type { Franja, Orden } from '../dominio/viaje'

function texto(valor: LocationQuery[string] | undefined): string {
  return typeof valor === 'string' ? valor : ''
}

// La búsqueda vive en la dirección para que se pueda compartir y volver atrás sin perderla.
export function pedidoDeConsulta(consulta: LocationQuery): PedidoBusqueda {
  const pedido: PedidoBusqueda = {
    origen: texto(consulta.origen),
    destino: texto(consulta.destino),
    fecha: texto(consulta.fecha),
  }
  if (consulta.regreso !== undefined) pedido.regreso = texto(consulta.regreso)
  return pedido
}

export function consultaDePedido({ origen, destino, fecha, regreso }: PedidoBusqueda): Record<string, string> {
  return regreso === undefined ? { origen, destino, fecha } : { origen, destino, fecha, regreso }
}

// La clave cambia solo si cambia la búsqueda, no si cambian el orden o los filtros.
export function claveDePedido(pedido: PedidoBusqueda): string {
  return JSON.stringify(consultaDePedido(pedido))
}

export type ClaveTramo = 'ida' | 'vuelta'

export interface FiltrosVista {
  orden: Orden
  tipoAsiento: string
  franja: Franja | ''
}

const llaves: Record<ClaveTramo, Record<keyof FiltrosVista, string>> = {
  ida: { orden: 'orden', tipoAsiento: 'servicio', franja: 'franja' },
  vuelta: { orden: 'orden_vuelta', tipoAsiento: 'servicio_vuelta', franja: 'franja_vuelta' },
}
const ordenes: Orden[] = ['hora', 'precio', 'duracion']
const franjas: Franja[] = ['dia', 'noche']
const inicial: FiltrosVista = { orden: 'hora', tipoAsiento: '', franja: '' }

// El orden y los filtros también viven en la dirección, así volver desde un viaje no los pierde.
export function filtrosDeConsulta(consulta: LocationQuery, tramo: ClaveTramo): FiltrosVista {
  const llave = llaves[tramo]
  const orden = ordenes.find((valor) => valor === consulta[llave.orden]) ?? inicial.orden
  const franja = franjas.find((valor) => valor === consulta[llave.franja]) ?? inicial.franja
  return { orden, tipoAsiento: texto(consulta[llave.tipoAsiento]), franja }
}

export function consultaConFiltros(consulta: LocationQuery, tramo: ClaveTramo, filtros: FiltrosVista): LocationQueryRaw {
  const nueva: LocationQueryRaw = { ...consulta }
  for (const campo of Object.keys(llaves[tramo]) as (keyof FiltrosVista)[]) {
    const llave = llaves[tramo][campo]
    if (filtros[campo] === inicial[campo]) delete nueva[llave]
    else nueva[llave] = filtros[campo]
  }
  return nueva
}

export interface TramoElegido {
  tramo: ClaveTramo
  sube: number
  baja: number
}

const delViaje = ['tramo', 'sube', 'baja', 'elegido']

function entero(valor: LocationQuery[string] | undefined): number | null {
  return typeof valor === 'string' && /^\d+$/.test(valor) ? Number(valor) : null
}

// La página del viaje lleva la búsqueda y los filtros para que "Volver" deje todo como estaba.
export function consultaDelViaje(consulta: LocationQuery, tramo: ClaveTramo, { sube, baja }: { sube: number; baja: number }) {
  return { ...consulta, tramo, sube: String(sube), baja: String(baja) }
}

export function tramoDeConsulta(consulta: LocationQuery): TramoElegido | null {
  const tramo = consulta.tramo === 'ida' || consulta.tramo === 'vuelta' ? consulta.tramo : null
  const sube = entero(consulta.sube)
  const baja = entero(consulta.baja)
  if (tramo === null || sube === null || baja === null || sube >= baja) return null
  return { tramo, sube, baja }
}

export function consultaDeResultados(consulta: LocationQuery): LocationQueryRaw {
  return Object.fromEntries(Object.entries(consulta).filter(([llave]) => !delViaje.includes(llave)))
}

export interface IdaElegida {
  salidaId: number
  sube: number
  baja: number
  tipoAsiento: string
}

export function idaDeConsulta(consulta: LocationQuery): IdaElegida | null {
  const partes = /^(\d+)-(\d+)-(\d+)$/.exec(texto(consulta.ida))
  const tipoAsiento = texto(consulta.ida_servicio)
  if (!partes || !tipoAsiento) return null
  const [salidaId, sube, baja] = partes.slice(1).map(Number) as [number, number, number]
  return sube < baja ? { salidaId, sube, baja, tipoAsiento } : null
}

export function consultaSinIda(consulta: LocationQuery): LocationQueryRaw {
  return Object.fromEntries(Object.entries(consulta).filter(([llave]) => llave !== 'ida' && llave !== 'ida_servicio'))
}

export function elegidoDeConsulta(consulta: LocationQuery): string {
  return texto(consulta.elegido)
}

export function consultaSinElegido(consulta: LocationQuery): LocationQueryRaw {
  return Object.fromEntries(Object.entries(consulta).filter(([llave]) => llave !== 'elegido'))
}
