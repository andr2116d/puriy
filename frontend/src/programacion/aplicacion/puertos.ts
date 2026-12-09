import type { ResumenCarga, ResumenSalida } from '../dominio/salida'

export interface ApiProgramacion {
  cargarDatosIniciales(tokenAcceso: string): Promise<ResumenCarga>
  proximasSalidas(tokenAcceso: string): Promise<ResumenSalida[]>
}

export interface Sesiones {
  conSesion<T>(usar: (tokenAcceso: string) => Promise<T>): Promise<T>
}
