import { normalizarConsulta, revisarConsulta, type CompraHecha, type Consulta } from '../dominio/consulta'
import type { Descarga } from '../dominio/documentos'
import { ReservaRechazadaError } from '../dominio/errores'
import type { ApiConsultas } from './puertos'

export interface DependenciasConsultas {
  api: ApiConsultas
}

// Una consulta mal escrita no llega a la API, porque la API igual la rechazaría como no encontrada
// y contaría un intento fallido.
function consultaRevisada(consulta: Consulta): Consulta {
  const [campo, mensaje] = Object.entries(revisarConsulta(consulta))[0] ?? []
  if (campo !== undefined && mensaje !== undefined) throw new ReservaRechazadaError('consulta-invalida', mensaje, campo)
  return normalizarConsulta(consulta)
}

export function crearConsultas({ api }: DependenciasConsultas) {
  return {
    async buscarCompra(consulta: Consulta): Promise<CompraHecha> {
      return api.buscarCompra(consultaRevisada(consulta))
    },

    async descargar(consulta: Consulta, descarga: Descarga): Promise<string> {
      return api.descargar(consultaRevisada(consulta), descarga)
    },
  }
}

export type Consultas = ReturnType<typeof crearConsultas>
