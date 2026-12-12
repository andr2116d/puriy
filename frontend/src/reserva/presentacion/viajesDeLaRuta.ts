import type { RouteLocationNormalizedLoaded } from 'vue-router'

import { idaDeConsulta, tramoDeConsulta } from '../../busqueda/presentacion/rutaBusqueda'
import type { TramoDeSalida } from '../dominio/mapa'

// Los tramos que se están comprando según la dirección: uno solo, o la ida y la vuelta.
export function viajesDeLaRuta({ params, query }: RouteLocationNormalizedLoaded): TramoDeSalida[] {
  const actual = tramoDeConsulta(query)
  if (!actual) return []
  const este = { salidaId: Number(params.salida), origen: actual.sube, destino: actual.baja }
  const ida = actual.tramo === 'vuelta' ? idaDeConsulta(query) : null
  return ida ? [{ salidaId: ida.salidaId, origen: ida.sube, destino: ida.baja }, este] : [este]
}

export const nombreDeTramo = (indice: number, cuantos: number): string => (cuantos === 1 ? 'Tu viaje' : indice === 0 ? 'Ida' : 'Vuelta')
