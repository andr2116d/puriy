import { normalizarConsulta, revisarConsulta, type CompraHecha, type Consulta } from '../dominio/consulta'
import { ReservaRechazadaError } from '../dominio/errores'
import type { ApiConsultas } from './puertos'

export interface DependenciasConsultas {
  api: ApiConsultas
}

export function crearConsultas({ api }: DependenciasConsultas) {
  return {
    // Una consulta mal escrita no llega a la API, porque la API igual la rechazaría como no encontrada.
    async buscarCompra(consulta: Consulta): Promise<CompraHecha> {
      const [campo, mensaje] = Object.entries(revisarConsulta(consulta))[0] ?? []
      if (campo !== undefined && mensaje !== undefined) throw new ReservaRechazadaError('consulta-invalida', mensaje, campo)
      return api.buscarCompra(normalizarConsulta(consulta))
    },
  }
}

export type Consultas = ReturnType<typeof crearConsultas>
