import type { Persona } from '../dominio/viajeros'
import type { SesionesDeCompra } from './puertos'

export interface ApiPasajeros {
  misPasajeros(tokenAcceso: string): Promise<Persona[]>
}

export function crearPasajeros({ api, sesiones }: { api: ApiPasajeros; sesiones: SesionesDeCompra }) {
  return {
    // Quien compra sin cuenta no tiene pasajeros frecuentes: ni siquiera se preguntan.
    async frecuentes(): Promise<Persona[]> {
      const sesion = await sesiones.sesionVigente()
      return sesion === null ? [] : api.misPasajeros(sesion.acceso)
    },
  }
}

export type Pasajeros = ReturnType<typeof crearPasajeros>
