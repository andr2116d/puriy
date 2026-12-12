import type { Sesiones } from '../../viajes/aplicacion/puertos'
import type { ApiEmbarque } from './puertos'

export function crearEmbarque({ api, sesiones }: { api: ApiEmbarque; sesiones: Sesiones }) {
  return {
    embarcar: (salida: number, codigo: string) => sesiones.conSesion((token) => api.embarcar(token, salida, codigo)),
  }
}

export type Embarque = ReturnType<typeof crearEmbarque>