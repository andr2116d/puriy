import type { Sesiones, ApiViajes } from './puertos'
import type { CualesViajes } from '../dominio/viaje'

export function crearViajes({ api, sesiones }: { api: ApiViajes; sesiones: Sesiones }) {
  return {
    misViajes: (cuales: CualesViajes, pagina: number) =>
      sesiones.conSesion((token) => api.misViajes(token, cuales, pagina)),
  }
}

export type Viajes = ReturnType<typeof crearViajes>
