import type { Descarga } from '../../reserva/dominio/documentos'
import type { CualesViajes, PaginaDeViajes, Viaje } from '../dominio/viaje'

export interface ApiViajes {
  misViajes(tokenAcceso: string, cuales: CualesViajes, pagina: number): Promise<PaginaDeViajes>
  unViaje(tokenAcceso: string, codigo: string): Promise<Viaje>
  descargar(tokenAcceso: string, codigo: string, descarga: Descarga): Promise<string>
}

export interface Sesiones {
  conSesion<T>(usar: (tokenAcceso: string) => Promise<T>): Promise<T>
}
