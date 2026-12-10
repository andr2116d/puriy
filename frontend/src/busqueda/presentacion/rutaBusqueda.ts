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
