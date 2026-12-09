import type { LocationQuery } from 'vue-router'

import type { PedidoBusqueda } from '../dominio/busqueda'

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
