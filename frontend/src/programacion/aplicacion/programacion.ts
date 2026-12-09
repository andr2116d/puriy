import type { ResumenCarga, ResumenSalida } from '../dominio/salida'
import type { ApiProgramacion, Sesiones } from './puertos'

export interface DependenciasProgramacion {
  api: ApiProgramacion
  sesiones: Sesiones
}

export interface ResultadoCarga {
  resumen: ResumenCarga
  salidas: ResumenSalida[]
}

export function crearProgramacion({ api, sesiones }: DependenciasProgramacion) {
  function proximasSalidas(): Promise<ResumenSalida[]> {
    return sesiones.conSesion((tokenAcceso) => api.proximasSalidas(tokenAcceso))
  }

  function cargarDatosIniciales(): Promise<ResultadoCarga> {
    return sesiones.conSesion(async (tokenAcceso) => {
      const resumen = await api.cargarDatosIniciales(tokenAcceso)
      return { resumen, salidas: await api.proximasSalidas(tokenAcceso) }
    })
  }

  return { proximasSalidas, cargarDatosIniciales }
}

export type Programacion = ReturnType<typeof crearProgramacion>
