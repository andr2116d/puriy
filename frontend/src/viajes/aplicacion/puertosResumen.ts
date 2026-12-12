import type { ResumenDeViajes } from '../dominio/resumen'

export interface ApiResumen {
  miResumen(tokenAcceso: string): Promise<ResumenDeViajes>
}