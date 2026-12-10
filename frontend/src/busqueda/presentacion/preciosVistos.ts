import { defineStore } from 'pinia'

import type { Viaje } from '../dominio/viaje'

function clave(salidaId: number, sube: number, baja: number, tipoAsiento: string): string {
  return `${salidaId}|${sube}|${baja}|${tipoAsiento}`
}

// Guarda en memoria los precios que el pasajero vio al buscar, para avisarle si cambiaron al elegir.
// Si entra directo al viaje no hay nada que comparar, y no se avisa.
export const usePreciosVistos = defineStore('preciosVistos', () => {
  const precios = new Map<string, number>()

  function recordar(viajes: Viaje[]) {
    for (const viaje of viajes) {
      for (const servicio of viaje.servicios) {
        precios.set(clave(viaje.salidaId, viaje.sube.orden, viaje.baja.orden, servicio.tipoAsiento), servicio.precioCentimos)
      }
    }
  }

  function visto(salidaId: number, sube: number, baja: number, tipoAsiento: string): number | undefined {
    return precios.get(clave(salidaId, sube, baja, tipoAsiento))
  }

  return { recordar, visto }
})
