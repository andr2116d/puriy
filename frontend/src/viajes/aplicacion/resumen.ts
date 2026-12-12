import type { Sesiones } from './puertos'
import type { ApiResumen } from './puertosResumen'

export function crearResumen({ api, sesiones }: { api: ApiResumen; sesiones: Sesiones }) {
  return {
    miResumen: () => sesiones.conSesion((token) => api.miResumen(token)),
  }
}

export type Resumen = ReturnType<typeof crearResumen>