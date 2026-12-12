import type { Sesiones } from '../../viajes/aplicacion/puertos'
import type { VentaPorAnular } from '../dominio/anulacion'
import type { ApiAnulaciones } from './puertos'

export function crearAnulaciones({ api, sesiones }: { api: ApiAnulaciones; sesiones: Sesiones }) {
  return {
    buscar: (codigo: string) => sesiones.conSesion((token) => api.buscar(token, codigo.trim().toUpperCase())),
    anular: (venta: VentaPorAnular, motivo: string) => sesiones.conSesion((token) => api.anular(token, venta.id, motivo.trim())),
  }
}

export type Anulaciones = ReturnType<typeof crearAnulaciones>
