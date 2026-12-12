import type { CualesViajes, PaginaDeViajes } from '../dominio/viaje'

export interface ApiViajes {
  misViajes(tokenAcceso: string, cuales: CualesViajes, pagina: number): Promise<PaginaDeViajes>
}

export interface Sesiones {
  conSesion<T>(usar: (tokenAcceso: string) => Promise<T>): Promise<T>
}
