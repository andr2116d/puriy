import { hoyEnLima, revisarBusqueda, type PedidoBusqueda } from '../dominio/busqueda'
import { BusquedaInvalidaError } from '../dominio/errores'
import type { Viaje } from '../dominio/viaje'
import type { ApiBusqueda } from './puertos'

export interface Resultado {
  ida: Viaje[]
  vuelta?: Viaje[]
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

    hoy: () => hoyEnLima(ahora()),
  }
}

export type Busqueda = ReturnType<typeof crearBusqueda>
