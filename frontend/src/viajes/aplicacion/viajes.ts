import type { Sesiones, ApiViajes } from './puertos'
import type { Descarga } from '../../reserva/dominio/documentos'
import type { CualesViajes } from '../dominio/viaje'

export function crearViajes({ api, sesiones }: { api: ApiViajes; sesiones: Sesiones }) {
  return {
    misViajes: (cuales: CualesViajes, pagina: number) =>
      sesiones.conSesion((token) => api.misViajes(token, cuales, pagina)),
    unViaje: (codigo: string) => sesiones.conSesion((token) => api.unViaje(token, codigo)),
    descargar: (codigo: string, descarga: Descarga) => sesiones.conSesion((token) => api.descargar(token, codigo, descarga)),
  }
}

export type Viajes = ReturnType<typeof crearViajes>
