import { hoyEnLima, revisarBusqueda, type PedidoBusqueda } from '../dominio/busqueda'
import { BusquedaInvalidaError } from '../dominio/errores'
import type { Oferta } from '../dominio/viaje'
import type { ApiBusqueda } from './puertos'

export interface Resultado {
  ida: Oferta
  vuelta?: Oferta
}

interface Dependencias {
  api: ApiBusqueda
  ahora: () => Date
}

export function crearBusqueda({ api, ahora }: Dependencias) {
  return {
    async buscar(pedido: PedidoBusqueda): Promise<Resultado> {
      const motivo = revisarBusqueda(pedido, hoyEnLima(ahora()))
      if (motivo) throw new BusquedaInvalidaError(motivo)
      const { origen, destino, fecha, regreso } = pedido
      if (regreso === undefined) return { ida: await api.viajes(origen, destino, fecha) }
      const [ida, vuelta] = await Promise.all([api.viajes(origen, destino, fecha), api.viajes(destino, origen, regreso)])
      return { ida, vuelta }
    },

    ciudades: () => api.ciudades(),

    // El precio se pide de nuevo al elegir, así el pasajero ve el vigente antes de seguir.
    servicios: (salidaId: number, sube: number, baja: number) => api.servicios(salidaId, sube, baja),

    // La ficha describe el viaje: recorrido, terminal, pisos y fotos del bus.
    ficha: (salidaId: number, sube: number, baja: number) => api.ficha(salidaId, sube, baja),

    hoy: () => hoyEnLima(ahora()),
  }
}

export type Busqueda = ReturnType<typeof crearBusqueda>
