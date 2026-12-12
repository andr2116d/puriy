import type { TramoDeSalida } from '../../reserva/dominio/mapa'
import type { Reserva } from '../../reserva/aplicacion/reserva'
import type { Sesiones } from '../../viajes/aplicacion/puertos'
import type { Contado, MedioDeCaja } from '../dominio/caja'
import type { ApiVenta } from './puertos'

export interface DependenciasVenta {
  api: ApiVenta
  sesiones: Sesiones
  reserva: Pick<Reserva, 'entregar'>
}

// El agente elige los asientos y escribe los pasajeros como cualquier comprador; aquí solo cambia
// cómo se cobra y de qué caja sale.
export function crearVenta({ api, sesiones, reserva }: DependenciasVenta) {
  return {
    caja: () => sesiones.conSesion((token) => api.caja(token)),
    terminales: () => sesiones.conSesion((token) => api.terminales(token)),
    abrir: (terminalId: number, inicialCentimos: number) => sesiones.conSesion((token) => api.abrir(token, terminalId, inicialCentimos)),
    cerrar: (contado: Contado) => sesiones.conSesion((token) => api.cerrar(token, contado)),
    vender: (viaje: TramoDeSalida, medio: MedioDeCaja, montoCentimos: number) =>
      reserva.entregar(viaje, (compra) => sesiones.conSesion((token) => api.vender(token, compra, medio, montoCentimos))),
    enlazar: (viaje: TramoDeSalida) =>
      reserva.entregar(viaje, (compra) => sesiones.conSesion((token) => api.enlazar(token, compra))),
  }
}

export type Venta = ReturnType<typeof crearVenta>
